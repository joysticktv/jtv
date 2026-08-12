package auth

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
)

// Session is the post-login source of truth: the tokens plus the base URL and
// client id they were minted against, so later commands need no environment.
// It's stored at ~/.config/jtv/session.json with 0600 permissions.
type Session struct {
	BaseURL      string `json:"base_url"`
	ClientID     string `json:"client_id"`
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	EventVersion string `json:"event_version,omitempty"`
	// Insecure records that this session's host uses a self-signed cert, so
	// later commands keep skipping TLS verification without re-passing a flag.
	Insecure bool `json:"insecure,omitempty"`
}

// ErrNoSession means the user hasn't run `jtv auth login` yet.
var ErrNoSession = errors.New("not logged in — run `jtv auth login`")

func dir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(base, "jtv"), nil
}

func sessionPath() (string, error) {
	d, err := dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "session.json"), nil
}

// Load reads the saved session, or returns ErrNoSession if there is none.
func Load() (*Session, error) {
	path, err := sessionPath()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, ErrNoSession
	}
	if err != nil {
		return nil, err
	}
	var s Session
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, err
	}
	// Sessions saved before the API host was corrected point at the main site,
	// where /cable does not exist.
	if s.BaseURL == "https://joystick.tv" {
		s.BaseURL = "https://api.joystick.tv"
	}
	return &s, nil
}

// Save writes the session with owner-only permissions (tokens are sensitive).
func (s *Session) Save() error {
	d, err := dir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(d, 0o700); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(d, "session.json"), data, 0o600)
}

// Clear removes the stored session (used by `jtv auth logout`).
func Clear() error {
	path, err := sessionPath()
	if err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}
