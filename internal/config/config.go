// Package config resolves runtime settings and builds the JoystickTV endpoint
// URLs. Values come from the environment (and a build-time default client id);
// after `jtv auth login`, the chosen base URL and client id are persisted in the
// session store so later commands need no configuration.
package config

import (
	"crypto/tls"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// DefaultClientID can be set at build time with
// -ldflags "-X github.com/joysticktv/jtv/internal/config.DefaultClientID=<id>"
// so an official release ships with the jtv OAuth app baked in (like gh).
var DefaultClientID = ""

// Config is the login-time configuration, read from the environment.
type Config struct {
	BaseURL      string
	ClientID     string
	Scope        string
	RedirectPath string
	EventVersion string
	// Insecure skips TLS certificate verification — for a dev deploy behind a
	// self-signed cert. Never enable it against production.
	Insecure bool
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func envBool(key string) bool {
	switch strings.ToLower(os.Getenv(key)) {
	case "1", "true", "yes":
		return true
	}
	return false
}

// FromEnv builds a Config from JTV_* environment variables, falling back to
// sensible defaults (production host, the "bot" scope, the v2 event envelope).
func FromEnv() Config {
	return Config{
		BaseURL:      strings.TrimRight(env("JTV_BASE_URL", "https://api.joystick.tv"), "/"),
		ClientID:     env("JTV_CLIENT_ID", DefaultClientID),
		Scope:        env("JTV_SCOPE", "bot"),
		RedirectPath: env("JTV_REDIRECT_PATH", "/callback"),
		EventVersion: env("JTV_EVENT_VERSION", "v2"),
		Insecure:     envBool("JTV_INSECURE"),
	}
}

// HTTPClient returns an HTTP client, optionally skipping TLS verification for a
// self-signed dev deploy.
func HTTPClient(insecure bool) *http.Client {
	if !insecure {
		return &http.Client{Timeout: 30 * time.Second}
	}
	return &http.Client{
		Timeout: 30 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{InsecureSkipVerify: true}, //nolint:gosec // dev-only, opt-in
		},
	}
}

// TLSConfig returns the TLS config for the gateway dialer (nil unless insecure).
func TLSConfig(insecure bool) *tls.Config {
	if !insecure {
		return nil
	}
	return &tls.Config{InsecureSkipVerify: true} //nolint:gosec // dev-only, opt-in
}

// The consent page is a frontend route on the main site, not the API host, so
// the leading "api." label is dropped; the token/revoke endpoints are backend
// APIs under /api/.
func AuthorizeURL(base string) string {
	return strings.Replace(base, "://api.", "://", 1) + "/oauth/authorize"
}
func TokenURL(base string) string      { return base + "/api/oauth/token" }
func RevokeURL(base string) string     { return base + "/api/oauth/revoke" }
func IntrospectURL(base string) string { return base + "/api/oauth/introspect" }

// APIURL joins the base URL with a Bot API path, e.g. APIURL(b, "api/v1/me").
func APIURL(base, path string) string {
	return base + "/" + strings.TrimLeft(path, "/")
}

// CableURL returns the ActionCable endpoint (/cable) with the scheme swapped to
// ws/wss.
func CableURL(base string) string {
	u, err := url.Parse(base)
	if err != nil {
		return base + "/cable"
	}
	if u.Scheme == "https" {
		u.Scheme = "wss"
	} else {
		u.Scheme = "ws"
	}
	u.Path = "/cable"
	return u.String()
}
