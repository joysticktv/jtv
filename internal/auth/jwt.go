package auth

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"time"
)

// Claims is the subset of the bot access token's JWT payload we read locally.
// JoystickTV bakes the bot identity and granted scopes into the token, so we can
// show them (and know when to refresh) without an introspection call. The
// signature is NOT verified — the server validates the token on every request.
type Claims struct {
	BotID     string
	ChannelID string
	Scopes    []string
	ExpiresAt time.Time
}

// DecodeClaims parses a JWT payload, or returns ok=false if it isn't readable.
func DecodeClaims(jwt string) (Claims, bool) {
	parts := strings.Split(jwt, ".")
	if len(parts) < 2 {
		return Claims{}, false
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return Claims{}, false
	}
	var raw struct {
		BotID     string  `json:"bot_id"`
		ChannelID string  `json:"channel_id"`
		Scope     string  `json:"scope"`
		Exp       float64 `json:"exp"`
	}
	if err := json.Unmarshal(payload, &raw); err != nil {
		return Claims{}, false
	}
	c := Claims{BotID: raw.BotID, ChannelID: raw.ChannelID}
	if raw.Scope != "" {
		c.Scopes = strings.Fields(raw.Scope)
	}
	if raw.Exp > 0 {
		c.ExpiresAt = time.Unix(int64(raw.Exp), 0)
	}
	return c, true
}

func (c Claims) HasScope(scope string) bool {
	for _, s := range c.Scopes {
		if s == scope {
			return true
		}
	}
	return false
}
