// Package events decodes a gateway `message` envelope into normalized events.
//
// Two wire formats are handled:
//
//   - v1 — {"event": "ChatMessage"|"StreamEvent"|"UserPresence", ...}, where a
//     StreamEvent's payload arrives as a JSON-encoded string in `metadata`.
//   - v2 (PR #6706) — {"v": 2, "type": <snake_case>, "id", "channel_id",
//     "occurred_at", "text", "data": {...}}: one flat `type`, `data` is a real
//     object.
//
// Decode returns a slice because one envelope can imply more than one event
// (e.g. a tip goal being met is both a goal update and a celebration). The
// package is pure and has no I/O so it is trivially unit-testable.
package events

import (
	"encoding/json"
	"fmt"
	"strconv"
)

// Event is a normalized gateway event. JSON tags define the `--json` line shape.
type Event struct {
	Type      string `json:"type"`
	Username  string `json:"username,omitempty"`
	Text      string `json:"text,omitempty"`
	Amount    *int   `json:"amount,omitempty"`
	Count     *int   `json:"count,omitempty"`
	Note      string `json:"note,omitempty"`
	Tier      string `json:"tier,omitempty"`
	MessageID string `json:"message_id,omitempty"`
	Title     string `json:"title,omitempty"`
	Detail    string `json:"detail,omitempty"`
	ExpiresAt string `json:"expires_at,omitempty"`
	Live      *bool  `json:"live,omitempty"`
}

var icons = map[string]string{
	"chat": "💬", "tip": "💰", "follow": "➕", "subscribe": "⭐",
	"enter": "→", "leave": "←", "viewer_count": "👀",
	"follower_count": "➕", "subscriber_count": "⭐", "live": "🔴",
	"tip_goal": "🎯", "subathon": "⏱️", "celebration": "🎉",
}

// Describe renders a one-line, human-readable summary for the default feed.
func (e Event) Describe() string {
	icon := icons[e.Type]
	if icon == "" {
		icon = "•"
	}
	switch e.Type {
	case "chat":
		return fmt.Sprintf("%s %s: %s", icon, e.Username, e.Text)
	case "tip":
		note := ""
		if e.Note != "" {
			note = " — " + e.Note
		}
		return fmt.Sprintf("%s %s tipped %d%s", icon, e.Username, deref(e.Amount), note)
	case "follow":
		return fmt.Sprintf("%s %s followed", icon, e.Username)
	case "subscribe":
		tier := ""
		if e.Tier != "" {
			tier = " (" + e.Tier + ")"
		}
		return fmt.Sprintf("%s %s subscribed%s", icon, e.Username, tier)
	case "enter", "leave":
		verb := "entered"
		if e.Type == "leave" {
			verb = "left"
		}
		return fmt.Sprintf("%s %s %s the stream", icon, e.Username, verb)
	case "viewer_count", "follower_count", "subscriber_count":
		label := map[string]string{"viewer_count": "viewers", "follower_count": "followers", "subscriber_count": "subscribers"}[e.Type]
		return fmt.Sprintf("%s %s: %d", icon, label, deref(e.Count))
	case "live":
		state := "ended"
		if e.Live != nil && *e.Live {
			state = "started"
		}
		return fmt.Sprintf("%s stream %s", icon, state)
	case "tip_goal":
		return fmt.Sprintf("%s tip goal: %d", icon, deref(e.Count))
	case "subathon":
		if e.ExpiresAt != "" {
			return fmt.Sprintf("%s subathon until %s", icon, e.ExpiresAt)
		}
		return fmt.Sprintf("%s subathon ended", icon)
	case "celebration":
		return fmt.Sprintf("%s %s — %s", icon, e.Title, e.Detail)
	}
	return fmt.Sprintf("%s %s", icon, e.Type)
}

// Decode normalizes one gateway envelope into zero or more Events.
func Decode(envelope map[string]any) []Event {
	if v, ok := envelope["v"].(float64); ok && v == 2 {
		return decodeV2(envelope)
	}
	return decodeV1(envelope)
}

func decodeV1(env map[string]any) []Event {
	switch str(env["event"]) {
	case "ChatMessage":
		text, ok := env["text"].(string)
		if !ok {
			return nil
		}
		return []Event{{Type: "chat", Username: username(env["author"]), Text: text, MessageID: str(env["messageId"])}}
	case "UserPresence":
		name, ok := env["text"].(string)
		if !ok {
			return nil
		}
		if str(env["type"]) == "enter_stream" {
			return []Event{{Type: "enter", Username: name}}
		}
		return []Event{{Type: "leave", Username: name}}
	case "StreamEvent":
		return decodeStreamEvent(str(env["type"]), metadata(env), str(env["text"]))
	}
	return nil
}

func decodeV2(env map[string]any) []Event {
	typ := str(env["type"])
	if typ == "" {
		return nil
	}
	data, _ := env["data"].(map[string]any)
	if data == nil {
		data = map[string]any{}
	}
	who := firstNonEmpty(str(data["who"]), str(env["text"]))

	switch typ {
	case "new_message", "bot_message":
		text := firstNonEmpty(str(data["text"]), str(env["text"]))
		id := firstNonEmpty(str(data["message_id"]), str(data["messageId"]), str(data["id"]))
		return []Event{{Type: "chat", Username: username(data["author"]), Text: text, MessageID: id}}
	case "enter_stream":
		return []Event{{Type: "enter", Username: firstNonEmpty(str(data["username"]), str(env["text"]))}}
	case "leave_stream":
		return []Event{{Type: "leave", Username: firstNonEmpty(str(data["username"]), str(env["text"]))}}
	}
	return fromCanonical(typ, data, who)
}

// v1 StreamEvent types map onto the same canonical set as v2.
var streamEventTypes = map[string]string{
	"Tipped": "tipped", "Followed": "followed",
	"Subscribed": "subscribed", "Resubscribed": "resubscribed",
	"GiftedSubscriptions":    "gifted_subscriptions",
	"ViewerCountUpdated":     "viewer_count_updated",
	"FollowerCountUpdated":   "follower_count_updated",
	"SubscriberCountUpdated": "subscriber_count_updated",
	"TipGoalIncreased":       "tip_goal_increased",
	"TipGoalMet":             "tip_goal_met",
	"SubathonStarted":        "subathon_started",
	"SubathonExtended":       "subathon_extended",
	"SubathonEnded":          "subathon_ended",
	"MilestoneCompleted":     "milestone_completed",
	"Started":                "started",
	"Ended":                  "ended",
}

func decodeStreamEvent(typ string, meta map[string]any, text string) []Event {
	canonical, ok := streamEventTypes[typ]
	if !ok {
		return nil
	}
	switch canonical {
	case "started":
		return []Event{{Type: "live", Live: boolPtr(true)}}
	case "ended":
		return []Event{{Type: "live", Live: boolPtr(false)}}
	}
	return fromCanonical(canonical, meta, firstNonEmpty(str(meta["who"]), text))
}

// fromCanonical handles the event types whose fields match between v1 metadata
// and v2 data.
func fromCanonical(typ string, data map[string]any, who string) []Event {
	switch typ {
	case "tipped":
		return []Event{{Type: "tip", Username: who, Amount: intPtr(atoi(data["how_much"])), Note: str(data["tip_menu_item"])}}
	case "followed":
		return []Event{{Type: "follow", Username: who}}
	case "subscribed", "resubscribed":
		return []Event{{Type: "subscribe", Username: who}}
	case "gifted_subscriptions":
		return []Event{{Type: "subscribe", Username: who, Tier: "gift"}}
	case "viewer_count_updated":
		return []Event{{Type: "viewer_count", Count: intPtr(atoi(data["number_of_viewers"]))}}
	case "follower_count_updated":
		return []Event{{Type: "follower_count", Count: intPtr(atoi(data["number_of_followers"]))}}
	case "subscriber_count_updated":
		return []Event{{Type: "subscriber_count", Count: intPtr(atoi(data["number_of_subscribers"]))}}
	case "tip_goal_increased":
		return []Event{{Type: "tip_goal", Count: intPtr(atoi(data["current"]))}}
	case "tip_goal_met":
		target := atoi(data["amount"])
		title := firstNonEmpty(str(data["title"]), "Goal met")
		return []Event{
			{Type: "tip_goal", Count: intPtr(target), Amount: intPtr(target), Title: title},
			{Type: "celebration", Title: "🎯 Tip goal reached!", Detail: title},
		}
	case "subathon_started", "subathon_extended":
		return []Event{{Type: "subathon", ExpiresAt: str(data["expires_at"])}}
	case "subathon_ended":
		return []Event{{Type: "subathon"}}
	case "milestone_completed":
		return []Event{{Type: "celebration", Title: "🏆 Milestone completed",
			Detail: firstNonEmpty(str(data["who"])+" — "+str(data["title"]), "Milestone")}}
	}
	return nil
}

// -- small helpers ------------------------------------------------------------

func metadata(env map[string]any) map[string]any {
	// v1 StreamEvent metadata is a JSON-encoded string; tolerate an object too.
	if s, ok := env["metadata"].(string); ok {
		var obj map[string]any
		if json.Unmarshal([]byte(s), &obj) == nil {
			return obj
		}
		return map[string]any{}
	}
	if obj, ok := env["metadata"].(map[string]any); ok {
		return obj
	}
	return map[string]any{}
}

func username(v any) string {
	if m, ok := v.(map[string]any); ok {
		if u := str(m["username"]); u != "" {
			return u
		}
	}
	return "unknown"
}

func str(v any) string {
	s, _ := v.(string)
	return s
}

func atoi(v any) int {
	switch n := v.(type) {
	case float64:
		return int(n)
	case int:
		return n
	case string:
		i, _ := strconv.Atoi(n)
		return i
	}
	return 0
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}

func intPtr(i int) *int    { return &i }
func boolPtr(b bool) *bool { return &b }
func deref(p *int) int {
	if p == nil {
		return 0
	}
	return *p
}
