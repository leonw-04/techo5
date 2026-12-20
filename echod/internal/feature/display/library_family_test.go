//go:build !dot && !spot

package display

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/HuskerMinion/techo5/echod/internal/config"
	"github.com/HuskerMinion/techo5/echod/internal/lib/musicassistant"
)

// Selecting a user only reads the library and finds the existing player. A
// playing stream is never stopped or replaced as a side effect of selection.
func TestFamilySwitchDoesNotPlayOrStop(t *testing.T) {
	useConfig(t, filepath.Join(t.TempDir(), "state.json"))
	var mu sync.Mutex
	var calls []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			Command string `json:"command"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			w.WriteHeader(400)
			return
		}
		token := r.Header.Get("Authorization")
		mu.Lock()
		calls = append(calls, token+" "+req.Command)
		mu.Unlock()
		switch req.Command {
		case "players/all":
			_, _ = w.Write([]byte(`[{"player_id":"echo","available":true,"playback_state":"playing"}]`))
		case "music/artists/library_items":
			_, _ = w.Write([]byte(`[{"name":"Artist","uri":"library://artist/1","media_type":"artist"}]`))
		default:
			_, _ = w.Write([]byte(`[]`))
		}
	}))
	t.Cleanup(server.Close)
	old := familyPlayerIDs
	familyPlayerIDs = func() ([]string, error) { return []string{"echo"}, nil }
	t.Cleanup(func() { familyPlayerIDs = old })
	w := config.Set().MusicAssistant()
	if err := w.Server(server.URL, nil); err != nil {
		t.Fatal(err)
	}
	if err := w.SaveProfile("", "Papa", "blue", "parent-secret"); err != nil {
		t.Fatal(err)
	}
	if err := w.SaveProfile("", "Kind", "green", "child-secret"); err != nil {
		t.Fatal(err)
	}
	d := &Display{poke: make(chan struct{}, 1)}
	d.familyPicker(libArtists)
	sheet := func() *librarySheet { d.mu.Lock(); defer d.mu.Unlock(); return d.dashLibrary }
	d.familyPickerTap(sheet(), mediaZone{kind: libPartPerson, index: 0})
	libraryShowSettled(t, d)
	parent := sheet()
	if parent.family == nil || parent.family.client.Token != "parent-secret" || parent.target != "echo" {
		t.Fatal("parent sheet not scoped")
	}
	d.familyPicker(libArtists)
	d.familyPickerTap(sheet(), mediaZone{kind: libPartPerson, index: 1})
	libraryShowSettled(t, d)
	child := sheet()
	if child.family == nil || child.family.client.Token != "child-secret" || child.target != "echo" {
		t.Fatal("child sheet not scoped")
	}
	if familyMatch(parent.family) || child.byID(parent.current().id) != nil {
		t.Fatal("old user session survived switch")
	}
	if !familyMatch(child.family) {
		t.Fatal("active user session invalid")
	}
	// An old sheet cannot submit a playback request using the next user's credentials.
	d.familyPlay(parent, musicassistant.Entry{URI: "library://track/1"}, false, libEnqueueReplace)
	mu.Lock()
	defer mu.Unlock()
	gotParent, gotChild := false, false
	for _, c := range calls {
		gotParent = gotParent || strings.HasPrefix(c, "Bearer parent-secret ")
		gotChild = gotChild || strings.HasPrefix(c, "Bearer child-secret ")
		if strings.Contains(c, "players/cmd/") || strings.Contains(c, "player_queues/") {
			t.Fatal("profile switch sent a playback mutation")
		}
	}
	if !gotParent || !gotChild {
		t.Fatal("did not read as both users")
	}
}
