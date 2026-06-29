package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestIsGroupChatID(t *testing.T) {
	if !isGroupChatID("5511999999999-1531238647@g.us") {
		t.Fatal("expected group JID")
	}
	if isGroupChatID("5511999999999@s.whatsapp.net") {
		t.Fatal("expected individual JID")
	}
}

func TestEnsureContactSkipsWrongGroup(t *testing.T) {
	groupLegacy := map[string]any{"identifier": "5511999999999-1531238647@g.us"}
	chat1to1 := "5511999999999@s.whatsapp.net"
	ident := asStr(groupLegacy["identifier"])
	if !(isGroupChatID(ident) && ident != chat1to1) {
		t.Fatal("1:1 must skip legacy group on search")
	}
	groupChat := "5511999999999-1531238647@g.us"
	if isGroupChatID(ident) && ident != groupChat {
		t.Fatal("group message must not skip matching group contact")
	}
}

func TestPhoneImprovesPeer(t *testing.T) {
	if !phoneImprovesPeer("5511999999999@s.whatsapp.net", "5511999999999") {
		t.Fatal("PN should improve full JID display")
	}
	if phoneImprovesPeer("123456789012345@lid", "123456789012345") {
		t.Fatal("unresolved LID user should not improve peer")
	}
	if !phoneImprovesPeer("123456789012345@lid", "5511999999999") {
		t.Fatal("resolved PN should improve LID peer")
	}
	if phoneImprovesPeer("5511999999999@s.whatsapp.net", "") {
		t.Fatal("empty phone never improves")
	}
}

func TestLookupContactNameNotConfigured(t *testing.T) {
	cfg := ChatwootConfig{}
	if got := cfg.lookupContactName("5511999999999@s.whatsapp.net", "5511999999999", nil); got != "" {
		t.Fatalf("expected empty without config, got %q", got)
	}
}

func TestLookupContactNameSuccess(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/accounts/1/contacts/search" {
			t.Fatalf("unexpected path %s", r.URL.Path)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"payload": []any{
				map[string]any{"id": 42, "name": "João", "identifier": "5511999999999@s.whatsapp.net"},
			},
		})
	}))
	defer srv.Close()

	cfg := ChatwootConfig{
		URL:          srv.URL,
		AccountID:    1,
		AccountToken: "token",
		InboxID:      9,
	}
	if got := cfg.lookupContactName("5511999999999@s.whatsapp.net", "5511999999999", nil); got != "João" {
		t.Fatalf("expected João, got %q", got)
	}
}

func TestLookupContactNameSkipsLegacyGroup(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"payload": []any{
				map[string]any{
					"id": 1, "name": "Grupo Antigo",
					"identifier": "5511999999999-1531238647@g.us",
				},
				map[string]any{
					"id": 2, "name": "João",
					"identifier": "5511999999999@s.whatsapp.net",
				},
			},
		})
	}))
	defer srv.Close()

	cfg := ChatwootConfig{
		URL:          srv.URL,
		AccountID:    1,
		AccountToken: "token",
		InboxID:      9,
	}
	chatID := "5511999999999@s.whatsapp.net"
	if got := cfg.lookupContactName(chatID, "5511999999999", nil); got != "João" {
		t.Fatalf("expected João, got %q", got)
	}
}

func TestLookupContactNameHTTPError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer srv.Close()

	cfg := ChatwootConfig{
		URL:          srv.URL,
		AccountID:    1,
		AccountToken: "bad-token",
		InboxID:      9,
	}
	if got := cfg.lookupContactName("5511999999999@s.whatsapp.net", "5511999999999", nil); got != "" {
		t.Fatalf("expected empty on 401, got %q", got)
	}
}
