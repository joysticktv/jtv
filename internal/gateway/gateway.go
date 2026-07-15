// Package gateway is the realtime client for JoystickTV's ActionCable gateway
// (wss://<host>/cable). It authenticates with the bot's bearer JWT as the
// ?token= query param — the same access token the REST API uses, no client
// secret — and MUST offer the actioncable-v1-json subprotocol or the server
// rejects the handshake. Subscribing with event_version:"v2" opts into the v2
// envelope (PR #6706); the decoder understands v1 and v2 either way.
package gateway

import (
	"context"
	"encoding/json"
	"time"

	"github.com/gorilla/websocket"
	"github.com/joysticktv/jtv/internal/config"
	"github.com/joysticktv/jtv/internal/events"
)

const maxBackoff = 30 * time.Second

// Client streams gateway events. Set OnEvent to receive them; OnStatus is
// optional connection-status logging.
type Client struct {
	CableURL     string
	Token        string
	EventVersion string
	Insecure     bool // skip TLS verification (self-signed dev cert)
	OnEvent      func(events.Event)
	OnStatus     func(string)

	raw func(map[string]any) // optional: receive the raw envelope (for --raw)
}

// SetRaw registers a callback that receives the raw message envelope in addition
// to decoded events (used by `events tail --raw`).
func (c *Client) SetRaw(fn func(map[string]any)) { c.raw = fn }

func (c *Client) status(msg string) {
	if c.OnStatus != nil {
		c.OnStatus(msg)
	}
}

func (c *Client) identifier() string {
	m := map[string]string{"channel": "GatewayChannel"}
	if c.EventVersion != "" {
		m["event_version"] = c.EventVersion
	}
	b, _ := json.Marshal(m)
	return string(b)
}

// Run connects and dispatches events until ctx is cancelled, reconnecting with
// exponential backoff across drops.
func (c *Client) Run(ctx context.Context) error {
	backoff := time.Second
	for ctx.Err() == nil {
		healthy := c.runOnce(ctx)
		if ctx.Err() != nil {
			break
		}
		if healthy {
			backoff = time.Second
		}
		c.status("reconnecting in " + backoff.String() + "…")
		select {
		case <-time.After(backoff):
		case <-ctx.Done():
			return nil
		}
		if !healthy {
			if backoff *= 2; backoff > maxBackoff {
				backoff = maxBackoff
			}
		}
	}
	return nil
}

// runOnce is one socket lifetime; returns true if it confirmed a subscription.
func (c *Client) runOnce(ctx context.Context) bool {
	dialer := websocket.Dialer{
		Subprotocols:     []string{"actioncable-v1-json"},
		HandshakeTimeout: 30 * time.Second,
		TLSClientConfig:  config.TLSConfig(c.Insecure),
	}
	conn, _, err := dialer.DialContext(ctx, c.CableURL+"?token="+c.Token, nil)
	if err != nil {
		c.status("connect failed: " + err.Error())
		return false
	}
	// Cancel the blocking ReadMessage when the context is cancelled (Ctrl-C).
	go func() {
		<-ctx.Done()
		conn.Close()
	}()
	defer conn.Close()

	healthy := false
	for {
		_, raw, err := conn.ReadMessage()
		if err != nil {
			if ctx.Err() == nil {
				c.status("disconnected: " + err.Error())
			}
			return healthy
		}
		var frame map[string]any
		if json.Unmarshal(raw, &frame) != nil {
			continue
		}
		if c.handle(conn, frame) {
			healthy = true
		}
	}
}

func (c *Client) handle(conn *websocket.Conn, frame map[string]any) bool {
	if t, ok := frame["type"].(string); ok {
		switch t {
		case "welcome":
			_ = conn.WriteJSON(map[string]any{"command": "subscribe", "identifier": c.identifier()})
		case "confirm_subscription":
			c.status("connected")
			return true
		case "reject_subscription":
			c.status("subscription rejected")
		}
		return false // ping / disconnect / etc.
	}
	if envelope, ok := frame["message"].(map[string]any); ok {
		if c.raw != nil {
			c.raw(envelope)
		}
		for _, e := range events.Decode(envelope) {
			if c.OnEvent != nil {
				c.OnEvent(e)
			}
		}
	}
	return false
}
