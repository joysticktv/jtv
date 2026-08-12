package auth

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"time"

	"github.com/joysticktv/jtv/internal/config"
)

type redirectResult struct {
	code  string
	state string
	err   string
}

// Login runs the full public-client (PKCE) flow: opens the browser to the
// consent page, catches the loopback redirect on a random port, and exchanges
// the code for tokens. On success the session is saved and returned.
func Login(ctx context.Context, cfg config.Config) (*Session, error) {
	if cfg.ClientID == "" {
		return nil, errors.New("no client id — set JTV_CLIENT_ID (or pass --client-id)")
	}

	p := newPKCE()
	state := randomState()

	// Bind a loopback listener on an OS-assigned free port (RFC 8252 §7.3).
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	port := listener.Addr().(*net.TCPAddr).Port
	redirectURI := fmt.Sprintf("http://127.0.0.1:%d%s", port, cfg.RedirectPath)

	results := make(chan redirectResult, 1)
	server := &http.Server{Handler: redirectHandler(cfg.RedirectPath, results)}
	go server.Serve(listener)
	defer server.Close()

	authorizeURL := config.AuthorizeURL(cfg.BaseURL) + "?" + url.Values{
		"client_id":             {cfg.ClientID},
		"scope":                 {cfg.Scope},
		"state":                 {state},
		"response_type":         {"code"},
		"code_challenge":        {p.challenge},
		"code_challenge_method": {"S256"},
		"redirect_uri":          {redirectURI},
	}.Encode()

	fmt.Println("Opening your browser to authorize…")
	fmt.Printf("  %s\n\n", authorizeURL)
	fmt.Printf("Listening for the redirect on %s …\n", redirectURI)
	openBrowser(authorizeURL)

	timeout, cancel := context.WithTimeout(ctx, 5*time.Minute)
	defer cancel()

	var res redirectResult
	select {
	case res = <-results:
	case <-timeout.Done():
		return nil, errors.New("timed out waiting for the authorization redirect")
	}

	if res.err != "" {
		return nil, fmt.Errorf("authorization failed: %s", res.err)
	}
	if res.state != state {
		return nil, errors.New("state mismatch — possible CSRF; aborting")
	}
	if res.code == "" {
		return nil, errors.New("no authorization code in the redirect")
	}

	tr, err := exchange(timeout, cfg, res.code, p.verifier, redirectURI)
	if err != nil {
		return nil, err
	}

	session := &Session{
		BaseURL:      cfg.BaseURL,
		ClientID:     cfg.ClientID,
		AccessToken:  tr.AccessToken,
		RefreshToken: tr.RefreshToken,
		EventVersion: cfg.EventVersion,
		Insecure:     cfg.Insecure,
	}
	if err := session.Save(); err != nil {
		return nil, err
	}
	return session, nil
}

func redirectHandler(path string, results chan<- redirectResult) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != path {
			http.NotFound(w, r)
			return
		}
		q := r.URL.Query()
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, "<html><body style='font-family:sans-serif'><h3>Authorization received.</h3>"+
			"<p>You can close this window and return to the terminal.</p></body></html>")
		// Deliver once; ignore any duplicate hits (e.g. favicon).
		select {
		case results <- redirectResult{code: q.Get("code"), state: q.Get("state"), err: q.Get("error")}:
		default:
		}
	}
}
