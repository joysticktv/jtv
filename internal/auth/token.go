package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/joysticktv/jtv/internal/config"
)

const userAgent = "jtv/0.1"

type tokenResponse struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	TokenType    string `json:"token_type"`
	ExpiresIn    int    `json:"expires_in"`
}

func postForm(ctx context.Context, client *http.Client, endpoint string, form url.Values) (*http.Response, []byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", userAgent)

	resp, err := client.Do(req)
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	return resp, body, err
}

func exchange(ctx context.Context, cfg config.Config, code, verifier, redirectURI string) (tokenResponse, error) {
	resp, body, err := postForm(ctx, config.HTTPClient(cfg.Insecure), config.TokenURL(cfg.BaseURL), url.Values{
		"grant_type":    {"authorization_code"},
		"code":          {code},
		"redirect_uri":  {redirectURI},
		"client_id":     {cfg.ClientID},
		"code_verifier": {verifier},
	})
	if err != nil {
		return tokenResponse{}, err
	}
	if resp.StatusCode != http.StatusOK {
		return tokenResponse{}, fmt.Errorf("token exchange failed (%d): %s", resp.StatusCode, body)
	}
	var tr tokenResponse
	return tr, json.Unmarshal(body, &tr)
}

func refresh(ctx context.Context, baseURL, clientID, refreshToken string, insecure bool) (tokenResponse, error) {
	resp, body, err := postForm(ctx, config.HTTPClient(insecure), config.TokenURL(baseURL), url.Values{
		"grant_type":    {"refresh_token"},
		"refresh_token": {refreshToken},
		"client_id":     {clientID},
	})
	if err != nil {
		return tokenResponse{}, err
	}
	if resp.StatusCode != http.StatusOK {
		return tokenResponse{}, fmt.Errorf("token refresh failed (%d): %s", resp.StatusCode, body)
	}
	var tr tokenResponse
	return tr, json.Unmarshal(body, &tr)
}

// Revoke tears down the grant server-side (RFC 7009). Revoking the refresh token
// kills the installation's refresh grant; the short-lived access JWT then lapses
// on its own. Best-effort.
func Revoke(ctx context.Context, s *Session) {
	if s.RefreshToken == "" {
		return
	}
	_, _, _ = postForm(ctx, config.HTTPClient(s.Insecure), config.RevokeURL(s.BaseURL), url.Values{
		"token":           {s.RefreshToken},
		"token_type_hint": {"refresh_token"},
		"client_id":       {s.ClientID},
	})
}

// Introspect calls RFC 7662 introspection on the session's own access token.
// Public clients authenticate by passing client_id as a form param. Returns the
// decoded JSON (e.g. {active, bot_id, scopes, exp}); an inactive/foreign token
// comes back as {"active": false}.
func Introspect(ctx context.Context, s *Session) (map[string]any, error) {
	resp, body, err := postForm(ctx, config.HTTPClient(s.Insecure), config.IntrospectURL(s.BaseURL), url.Values{
		"token":     {s.AccessToken},
		"client_id": {s.ClientID},
	})
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("introspect failed (%d): %s", resp.StatusCode, body)
	}
	var out map[string]any
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// AccessToken returns a valid access token for the session, refreshing
// proactively if the JWT is within 60s of expiry. A refreshed pair is persisted,
// so a long-running `events tail` survives the ~4h token lifetime.
func AccessToken(ctx context.Context, s *Session) (string, error) {
	if claims, ok := DecodeClaims(s.AccessToken); ok {
		if time.Until(claims.ExpiresAt) > 60*time.Second {
			return s.AccessToken, nil
		}
	}
	if s.RefreshToken == "" {
		return s.AccessToken, nil // nothing to refresh with; let the server 401
	}
	tr, err := refresh(ctx, s.BaseURL, s.ClientID, s.RefreshToken, s.Insecure)
	if err != nil {
		return "", err
	}
	s.AccessToken = tr.AccessToken
	if tr.RefreshToken != "" {
		s.RefreshToken = tr.RefreshToken // tokens rotate — persist the new one
	}
	if err := s.Save(); err != nil {
		return "", err
	}
	return s.AccessToken, nil
}
