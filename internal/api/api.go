// Package api is the REST half of the Bot API v1. Every call is authenticated
// with the bot's bearer JWT; the server resolves the bot + streamer from the
// token and gates each route on the granted scope. Methods are intentionally
// thin so the file doubles as a worked example of each endpoint.
package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/joysticktv/jtv/internal/config"
)

const userAgent = "jtv/0.1"

// Client talks to one host with one access token.
type Client struct {
	BaseURL     string
	AccessToken string
	HTTP        *http.Client
}

func New(baseURL, accessToken string, insecure bool) *Client {
	return &Client{BaseURL: baseURL, AccessToken: accessToken, HTTP: config.HTTPClient(insecure)}
}

// Error carries the HTTP status and a human message pulled from the body.
type Error struct {
	Status  int
	Message string
}

func (e *Error) Error() string {
	if e.Message == "" {
		return fmt.Sprintf("HTTP %d", e.Status)
	}
	return fmt.Sprintf("HTTP %d: %s", e.Status, e.Message)
}

// Do issues a request and returns the raw status + body without interpreting
// it — the primitive behind `jtv api`. Path may be "api/v1/..." or "/api/v1/...".
func (c *Client) Do(ctx context.Context, method, path string, body []byte) (int, []byte, error) {
	var reader io.Reader
	if len(body) > 0 {
		reader = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, config.APIURL(c.BaseURL, path), reader)
	if err != nil {
		return 0, nil, err
	}
	req.Header.Set("Authorization", "Bearer "+c.AccessToken)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", userAgent)
	if len(body) > 0 {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	respBody, err := io.ReadAll(resp.Body)
	return resp.StatusCode, respBody, err
}

// call is Do plus status checking + JSON decoding, for the typed helpers.
func (c *Client) call(ctx context.Context, method, path string, payload any) (map[string]any, error) {
	var body []byte
	if payload != nil {
		var err error
		if body, err = json.Marshal(payload); err != nil {
			return nil, err
		}
	}
	status, respBody, err := c.Do(ctx, method, path, body)
	if err != nil {
		return nil, err
	}
	if status < 200 || status >= 300 {
		return nil, &Error{Status: status, Message: errorMessage(respBody)}
	}
	if len(respBody) == 0 {
		return map[string]any{}, nil
	}
	var out map[string]any
	if err := json.Unmarshal(respBody, &out); err != nil {
		return map[string]any{}, nil // non-object body is fine for void endpoints
	}
	return out, nil
}

// -- Reads --

func (c *Client) Identity(ctx context.Context) (map[string]any, error) {
	return c.call(ctx, http.MethodGet, "api/v1/me/identity", nil)
}

func (c *Client) Stream(ctx context.Context) (map[string]any, error) {
	return c.call(ctx, http.MethodGet, "api/v1/me/stream", nil)
}

// Username-only lists (followers:read / moderators:read / subscribers:read).
func (c *Client) Followers(ctx context.Context, perPage int) ([]string, error) {
	return c.usernameList(ctx, "api/v1/followers", perPage)
}

func (c *Client) Moderators(ctx context.Context, perPage int) ([]string, error) {
	return c.usernameList(ctx, "api/v1/moderators", perPage)
}

func (c *Client) Subscribers(ctx context.Context, perPage int) ([]string, error) {
	return c.usernameList(ctx, "api/v1/subscribers", perPage)
}

func (c *Client) usernameList(ctx context.Context, path string, perPage int) ([]string, error) {
	out, err := c.call(ctx, http.MethodGet, path+"?per_page="+itoa(perPage), nil)
	if err != nil {
		return nil, err
	}
	items, _ := out["items"].([]any)
	names := make([]string, 0, len(items))
	for _, it := range items {
		if m, ok := it.(map[string]any); ok {
			if u, ok := m["username"].(string); ok {
				names = append(names, u)
			}
		}
	}
	return names, nil
}

// -- Writes --

// UpdateStream (stream:manage) — PUT /api/v1/me/stream with any of title /
// welcome / tags. Tags run the moderation pipeline (land as "Needs Review").
func (c *Client) UpdateStream(ctx context.Context, fields map[string]any) (map[string]any, error) {
	return c.call(ctx, http.MethodPut, "api/v1/me/stream", fields)
}

// Whisper (chat:whisper:write) — POST /api/v1/chat/whispers, sent as the streamer.
func (c *Client) Whisper(ctx context.Context, username, text string) error {
	_, err := c.call(ctx, http.MethodPost, "api/v1/chat/whispers",
		map[string]string{"username": username, "text": text})
	return err
}

// Unban (chat:moderate) — DELETE /api/v1/chat/users/:username/ban.
func (c *Client) Unban(ctx context.Context, username string) error {
	_, err := c.call(ctx, http.MethodDelete, "api/v1/chat/users/"+username+"/ban", nil)
	return err
}

// AddModerator (moderators:manage) — POST /api/v1/moderators {username}.
func (c *Client) AddModerator(ctx context.Context, username string) error {
	_, err := c.call(ctx, http.MethodPost, "api/v1/moderators", map[string]string{"username": username})
	return err
}

// RemoveModerator (moderators:manage) — DELETE /api/v1/moderators/:username.
func (c *Client) RemoveModerator(ctx context.Context, username string) error {
	_, err := c.call(ctx, http.MethodDelete, "api/v1/moderators/"+username, nil)
	return err
}

func (c *Client) SendMessage(ctx context.Context, text string) error {
	_, err := c.call(ctx, http.MethodPost, "api/v1/chat/messages", map[string]string{"text": text})
	return err
}

func (c *Client) DeleteMessage(ctx context.Context, id string) error {
	_, err := c.call(ctx, http.MethodDelete, "api/v1/chat/messages/"+id, nil)
	return err
}

func (c *Client) MuteAuthor(ctx context.Context, id string) error {
	_, err := c.call(ctx, http.MethodPost, "api/v1/chat/messages/"+id+"/mute", nil)
	return err
}

func (c *Client) BanAuthor(ctx context.Context, id string) error {
	_, err := c.call(ctx, http.MethodPost, "api/v1/chat/messages/"+id+"/ban", nil)
	return err
}

func (c *Client) BannedWords(ctx context.Context) ([]string, error) {
	out, err := c.call(ctx, http.MethodGet, "api/v1/banned-words", nil)
	return words(out), err
}

func (c *Client) AddBannedWord(ctx context.Context, word string) ([]string, error) {
	out, err := c.call(ctx, http.MethodPost, "api/v1/banned-words", map[string]string{"word": word})
	return words(out), err
}

func (c *Client) RemoveBannedWord(ctx context.Context, word string) ([]string, error) {
	out, err := c.call(ctx, http.MethodDelete, "api/v1/banned-words", map[string]string{"word": word})
	return words(out), err
}

func itoa(n int) string { return fmt.Sprintf("%d", n) }

func words(out map[string]any) []string {
	raw, _ := out["banned_words"].([]any)
	list := make([]string, 0, len(raw))
	for _, w := range raw {
		if s, ok := w.(string); ok {
			list = append(list, s)
		}
	}
	return list
}

// errorMessage pulls a readable message from the API's error bodies, e.g.
// {"message":"Not found"} or {"errors":{"bot":["not installed"]}}.
func errorMessage(body []byte) string {
	var obj map[string]any
	if json.Unmarshal(body, &obj) != nil {
		return ""
	}
	if m, ok := obj["message"].(string); ok {
		return m
	}
	if errs, ok := obj["errors"].(map[string]any); ok {
		for _, v := range errs {
			if list, ok := v.([]any); ok && len(list) > 0 {
				if s, ok := list[0].(string); ok {
					return s
				}
			}
			if s, ok := v.(string); ok {
				return s
			}
		}
	}
	return ""
}
