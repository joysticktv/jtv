package events

import (
	"encoding/json"
	"testing"
)

// obj parses a JSON literal into the envelope map Decode expects (numbers become
// float64, matching what the gateway decoder sees off the wire).
func obj(t *testing.T, s string) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal([]byte(s), &m); err != nil {
		t.Fatalf("bad fixture: %v", err)
	}
	return m
}

func one(t *testing.T, evs []Event) Event {
	t.Helper()
	if len(evs) != 1 {
		t.Fatalf("expected 1 event, got %d", len(evs))
	}
	return evs[0]
}

func TestV1ChatMessage(t *testing.T) {
	e := one(t, Decode(obj(t, `{"event":"ChatMessage","text":"hello bot","messageId":"msg-42","author":{"username":"nightowl"}}`)))
	if e.Type != "chat" || e.Text != "hello bot" || e.Username != "nightowl" || e.MessageID != "msg-42" {
		t.Fatalf("got %+v", e)
	}
}

func TestV1TippedWithStringMetadata(t *testing.T) {
	e := one(t, Decode(obj(t, `{"event":"StreamEvent","type":"Tipped","metadata":"{\"who\":\"bigtipper\",\"how_much\":100,\"tip_menu_item\":\"keep it up!\"}"}`)))
	if e.Type != "tip" || e.Username != "bigtipper" || deref(e.Amount) != 100 || e.Note != "keep it up!" {
		t.Fatalf("got %+v", e)
	}
}

func TestV2Tipped(t *testing.T) {
	e := one(t, Decode(obj(t, `{"v":2,"type":"tipped","channel_id":"abc","text":"BusTester tipped 50 tokens","data":{"who":"BusTester","how_much":50,"tip_menu_item":"Hydrate"}}`)))
	if e.Type != "tip" || e.Username != "BusTester" || deref(e.Amount) != 50 || e.Note != "Hydrate" {
		t.Fatalf("got %+v", e)
	}
}

func TestV2ChatMessageIDFromData(t *testing.T) {
	// Real captured v2 chat: an explicit data.message_id (added in acf6ae69e).
	e := one(t, Decode(obj(t, `{"v":2,"type":"new_message","text":"test frame","data":{"id":"f982f5cc","message_id":"f982f5cc","text":"test frame","author":{"username":"Streamer13"}}}`)))
	if e.Type != "chat" || e.Username != "Streamer13" || e.MessageID != "f982f5cc" {
		t.Fatalf("got %+v", e)
	}
}

func TestV2FollowerCountEmptyText(t *testing.T) {
	e := one(t, Decode(obj(t, `{"v":2,"type":"follower_count_updated","text":"","data":{"number_of_followers":101}}`)))
	if e.Type != "follower_count" || deref(e.Count) != 101 {
		t.Fatalf("got %+v", e)
	}
}

func TestV2FollowedNoWhat(t *testing.T) {
	e := one(t, Decode(obj(t, `{"v":2,"type":"followed","data":{"who":"BusTester","number_of_followers":101}}`)))
	if e.Type != "follow" || e.Username != "BusTester" {
		t.Fatalf("got %+v", e)
	}
}

func TestV2TipGoalMetEmitsGoalAndCelebration(t *testing.T) {
	evs := Decode(obj(t, `{"v":2,"type":"tip_goal_met","data":{"amount":500,"title":"New toy"}}`))
	if len(evs) != 2 || evs[0].Type != "tip_goal" || evs[1].Type != "celebration" {
		t.Fatalf("got %+v", evs)
	}
	if deref(evs[0].Count) != 500 || evs[0].Title != "New toy" {
		t.Fatalf("got %+v", evs[0])
	}
}

func TestV2SubathonStarted(t *testing.T) {
	e := one(t, Decode(obj(t, `{"v":2,"type":"subathon_started","data":{"expires_at":"2026-07-07T21:00:00Z"}}`)))
	if e.Type != "subathon" || e.ExpiresAt != "2026-07-07T21:00:00Z" {
		t.Fatalf("got %+v", e)
	}
}

func TestUnknownTypesDecodeToNothing(t *testing.T) {
	if got := Decode(obj(t, `{"v":2,"type":"totally_new_event","data":{}}`)); got != nil {
		t.Fatalf("expected nil, got %+v", got)
	}
	if got := Decode(obj(t, `{"event":"StreamEvent","type":"Whatever","metadata":"{}"}`)); got != nil {
		t.Fatalf("expected nil, got %+v", got)
	}
}
