package main

import (
	"encoding/json"
	"testing"
)

func ownerPtr(s string) *string { return &s }

func TestOwnerActiveCall(t *testing.T) {
	b := NewBroker()
	b.upsertCall(CallRecord{SessionID: "s1", CallID: "c1", Owner: ownerPtr("op-A"), Status: StatusConnected})
	b.upsertCall(CallRecord{SessionID: "s1", CallID: "c2", Owner: ownerPtr("op-B"), Status: StatusRinging})

	if got := b.ownerActiveCall("op-A"); got != "c1" {
		t.Fatalf("op-A should own c1, got %q", got)
	}
	if got := b.ownerActiveCall("op-C"); got != "" {
		t.Fatalf("op-C owns nothing, got %q", got)
	}
	if got := b.ownerActiveCall(""); got != "" {
		t.Fatalf("empty owner must return empty, got %q", got)
	}

	b.endCall("c1", "done")
	if got := b.ownerActiveCall("op-A"); got != "" {
		t.Fatalf("op-A's call ended, expected empty, got %q", got)
	}
}

func TestEmitIncomingPayload(t *testing.T) {
	b := NewBroker()
	sub := b.subscribe("test-client")
	defer b.unsubscribe(sub)

	b.emitIncoming("s1", "c1", "123@lid", "5511999999999", "João")

	var ev map[string]any
	select {
	case data := <-sub.ch:
		if err := json.Unmarshal(data, &ev); err != nil {
			t.Fatal(err)
		}
	default:
		t.Fatal("expected broadcast event")
	}
	if ev["type"] != "incoming" {
		t.Fatalf("type=%v", ev["type"])
	}
	if ev["peer"] != "123@lid" {
		t.Fatalf("peer=%v", ev["peer"])
	}
	if ev["phone"] != "5511999999999" {
		t.Fatalf("phone=%v", ev["phone"])
	}
	if ev["name"] != "João" {
		t.Fatalf("name=%v", ev["name"])
	}
}

func TestEmitIncomingPayloadDegraded(t *testing.T) {
	b := NewBroker()
	sub := b.subscribe("test-client")
	defer b.unsubscribe(sub)

	b.emitIncoming("s1", "c1", "123@lid", "", "")

	data := <-sub.ch
	var ev map[string]any
	if err := json.Unmarshal(data, &ev); err != nil {
		t.Fatal(err)
	}
	if _, ok := ev["phone"]; ok {
		t.Fatal("phone should be omitted when empty")
	}
	if _, ok := ev["name"]; ok {
		t.Fatal("name should be omitted when empty")
	}
}

func TestCallStatusPayloadOptionalFields(t *testing.T) {
	payload := callStatusPayload(CallRecord{
		SessionID: "s1", CallID: "c1", Peer: "123@lid", Phone: "5511", Name: "Ana", Status: StatusRinging,
	})
	if payload["phone"] != "5511" || payload["name"] != "Ana" {
		t.Fatalf("unexpected payload: %#v", payload)
	}
	degraded := callStatusPayload(CallRecord{SessionID: "s1", CallID: "c1", Peer: "123@lid", Status: StatusRinging})
	if _, ok := degraded["phone"]; ok {
		t.Fatal("phone should be omitted")
	}
}
