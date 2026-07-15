package auth

import (
	"encoding/base64"
	"encoding/json"
	"testing"
)

func makeJWT(payload map[string]any) string {
	body, _ := json.Marshal(payload)
	return "header." + base64.RawURLEncoding.EncodeToString(body) + ".sig"
}

func TestDecodeClaims(t *testing.T) {
	token := makeJWT(map[string]any{
		"bot_id": "bot-123", "channel_id": "chan-abc",
		"scope": "identity:read stream:read chat:write", "exp": 1783038674,
	})
	c, ok := DecodeClaims(token)
	if !ok {
		t.Fatal("expected claims to decode")
	}
	if c.BotID != "bot-123" || c.ChannelID != "chan-abc" {
		t.Fatalf("got %+v", c)
	}
	if len(c.Scopes) != 3 || !c.HasScope("chat:write") || c.HasScope("stream:manage") {
		t.Fatalf("scopes wrong: %+v", c.Scopes)
	}
	if c.ExpiresAt.IsZero() {
		t.Fatal("expected an expiry")
	}
}

func TestDecodeClaimsRejectsMalformed(t *testing.T) {
	if _, ok := DecodeClaims("not-a-jwt"); ok {
		t.Fatal("expected failure on a non-JWT")
	}
}
