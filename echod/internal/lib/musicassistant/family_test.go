package musicassistant

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

type familyRoundTripper func(*http.Request) (*http.Response, error)

func (f familyRoundTripper) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestFamilyAuthorizationIsolation(t *testing.T) {
	old := hc
	t.Cleanup(func() { hc = old })
	var requests []string
	hc = &http.Client{Transport: familyRoundTripper(func(r *http.Request) (*http.Response, error) {
		var msg struct {
			Command string         `json:"command"`
			Args    map[string]any `json:"args"`
		}
		if err := json.NewDecoder(r.Body).Decode(&msg); err != nil {
			t.Fatal(err)
		}
		token := r.Header.Get("Authorization")
		requests = append(requests, token+" "+msg.Command)
		status, body := 200, "null"
		switch token {
		case "Bearer parent":
			if msg.Command == "players/all" {
				body = `[{"player_id":"echo","available":true}]`
			}
			if msg.Command == "music/search" {
				body = `{"tracks":[{"name":"Parent library","uri":"library://track/1"}]}`
			}
		case "Bearer child":
			if msg.Command == "players/all" {
				body = `[{"player_id":"another-room","available":true}]`
			}
			if msg.Command == "music/search" {
				body = `{"tracks":[{"name":"Child library","uri":"library://track/2"}]}`
			}
			if strings.HasPrefix(msg.Command, "player_queues/") || strings.HasPrefix(msg.Command, "players/cmd/") {
				status = 403
			}
		case "Bearer offline":
			return nil, errors.New("connection failed")
		default:
			status = 401
		}
		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
	})}
	ctx := context.Background()
	parent := Client{URL: "https://ma.invalid", Token: "parent"}
	child := Client{URL: parent.URL, Token: "child"}
	for _, tc := range []struct {
		c    Client
		name string
	}{{parent, "Parent library"}, {child, "Child library"}} {
		got, err := tc.c.Search(ctx, "music", nil, 2)
		if err != nil || len(got.Tracks) != 1 || got.Tracks[0].Name != tc.name {
			t.Fatalf("incorrect user result: %v", err)
		}
	}
	if p, err := parent.Player(ctx, "echo"); err != nil || p.ID != "echo" {
		t.Fatalf("parent player: %v", err)
	}
	if _, err := child.Player(ctx, "echo"); !errors.Is(err, ErrNoPlayer) {
		t.Fatalf("restricted player: %v", err)
	}
	if err := parent.PlayMedia(ctx, "echo", []string{"library://track/1"}, "replace", false, false); err != nil {
		t.Fatal(err)
	}
	if err := child.PlayMedia(ctx, "echo", []string{"library://track/2"}, "replace", false, false); !IsForbidden(err) {
		t.Fatalf("expected forbidden, got %v", err)
	}
	if err := child.PlayerCommand(ctx, "echo", "pause"); !IsForbidden(err) {
		t.Fatalf("expected forbidden, got %v", err)
	}
	if err := child.PlayerVolume(ctx, "echo", 40); !IsForbidden(err) {
		t.Fatalf("restricted volume: %v", err)
	}
	if len(requests) != 8 {
		t.Fatalf("unexpected retry or fallback: %v", requests)
	}
	for _, tc := range []struct{ token, kind string }{{"invalid", "auth"}, {"offline", "offline"}} {
		_, err := (Client{URL: parent.URL, Token: tc.token}).Player(ctx, "echo")
		if err == nil || ErrorKind(err) != tc.kind {
			t.Fatalf("unexpected error classification: %v", err)
		}
	}
}
