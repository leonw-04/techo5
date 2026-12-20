package setup

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"github.com/HuskerMinion/techo5/echod/internal/config"
)

// The form as the page sends it carries the page's own token too, named "token": the Music Assistant
// token is its own field, and the page's is never taken for it.
func TestMusicAssistantSavesItsOwnToken(t *testing.T) {
	config.Use(filepath.Join(t.TempDir(), "state.json"))
	post := func(v url.Values) string {
		v.Set("token", "the-pages-own-token")
		v.Set("what", "music")
		return saveMusic(form(v))
	}
	if p := post(url.Values{"url": {"http://192.168.1.20:8095/"}, "matoken": {"ma-secret"}}); p != "" {
		t.Fatal(p)
	}
	if m := config.Get().MusicAssistant; m.URL != "http://192.168.1.20:8095" || m.Token != "ma-secret" {
		t.Errorf("saved %+v", m)
	}
	// Saved again with the token field left empty: the saved token stays.
	if p := post(url.Values{"url": {"http://192.168.1.20:8095"}}); p != "" {
		t.Fatal(p)
	}
	if got := config.Get().MusicAssistant.Token; got != "ma-secret" {
		t.Errorf("an empty field changed the token to %q", got)
	}
	if p := post(url.Values{"url": {"http://192.168.1.20:8095"}, "notoken": {"yes"}}); p != "" || config.Get().MusicAssistant.Token != "" {
		t.Errorf("remove left %q (%s)", config.Get().MusicAssistant.Token, p)
	}
	for _, bad := range []url.Values{
		{"url": {"http://user:pw@192.168.1.20:8095"}},
		{"url": {"ftp://192.168.1.20"}},
		{"url": {"http://192.168.1.20:8095"}, "matoken": {"two\twords"}},
	} {
		if post(bad) == "" {
			t.Errorf("%v was saved", bad)
		}
	}
}

// The Music source is saved from a form that showed it, checked for the shape of a Music Assistant id,
// and left alone by one that did not show it.
func TestMusicSourceSaved(t *testing.T) {
	config.Use(filepath.Join(t.TempDir(), "state.json"))
	post := func(v url.Values) string {
		v.Set("token", "the-pages-own-token")
		v.Set("what", "music")
		v.Set("url", "http://192.168.1.20:8095")
		return saveMusic(form(v))
	}
	if p := post(url.Values{"source": {"ytmusic--a1b2"}}); p != "" || config.Get().MusicAssistant.Source != "ytmusic--a1b2" {
		t.Fatalf("saved %q (%s)", config.Get().MusicAssistant.Source, p)
	}
	if p := post(url.Values{}); p != "" || config.Get().MusicAssistant.Source != "ytmusic--a1b2" {
		t.Errorf("a form without the choice changed it to %q (%s)", config.Get().MusicAssistant.Source, p)
	}
	if p := post(url.Values{"source": {""}}); p != "" || config.Get().MusicAssistant.Source != "" {
		t.Errorf("Any left %q (%s)", config.Get().MusicAssistant.Source, p)
	}
	for _, bad := range []string{"<script>", "a b", "yt/music", string(make([]byte, 65))} {
		if post(url.Values{"source": {bad}}) == "" {
			t.Errorf("%q was saved", bad)
		}
	}
	// A refused source saves nothing else from the form either.
	before := config.Get().MusicAssistant.URL
	if post(url.Values{"url": {"http://192.168.1.20:8096"}, "source": {"a b"}}) == "" || config.Get().MusicAssistant.URL != before {
		t.Errorf("a refused form changed the address to %q", config.Get().MusicAssistant.URL)
	}
}

// The playback delay is saved from the form that shows it, refused outside 0 to the maximum before
// anything is saved, and left alone by a form that does not carry it.
func TestSendspinDelaySaved(t *testing.T) {
	config.Use(filepath.Join(t.TempDir(), "state.json"))
	post := func(v url.Values) string {
		v.Set("token", "the-pages-own-token")
		return saveMusic(form(v))
	}
	if p := post(url.Values{"sendspin_delay": {"250"}}); p != "" || config.Get().Sendspin.DelayMs != 250 {
		t.Errorf("saved %d (%s), want 250", config.Get().Sendspin.DelayMs, p)
	}
	if p := post(url.Values{"url": {"http://192.168.1.20:8095"}}); p != "" || config.Get().Sendspin.DelayMs != 250 {
		t.Errorf("a form without it changed the delay to %d (%s)", config.Get().Sendspin.DelayMs, p)
	}
	for _, bad := range []string{"-1", "1001", "slow", "1.5"} {
		if post(url.Values{"sendspin_delay": {bad}}) == "" || config.Get().Sendspin.DelayMs != 250 {
			t.Errorf("%q was saved, delay %d", bad, config.Get().Sendspin.DelayMs)
		}
	}
	if p := post(url.Values{"sendspin_delay": {"0"}}); p != "" || config.Get().Sendspin.DelayMs != 0 {
		t.Errorf("0 saved %d (%s)", config.Get().Sendspin.DelayMs, p)
	}
}

func TestMusicSetupUsesOnlyPeerProfiles(t *testing.T) {
	config.Use(filepath.Join(t.TempDir(), "state.json"))
	draw := func() string {
		w := httptest.NewRecorder()
		musicSection(context.Background(), w, "session-test")
		return w.Body.String()
	}
	page := draw()
	if strings.Count(page, `name="matoken"`) != 1 || !strings.Contains(page, `<details open><summary><b>+ `) || !strings.Contains(page, `name="profile_server" type="url"`) || strings.Contains(page, `name="notoken"`) {
		t.Fatal("first setup must only contain the first profile's token and shared server")
	}
	post := func(v url.Values) string { return saveMusic(form(v)) }
	server := "http://192.168.1.20:8095"
	if p := post(url.Values{"profile_op": {"save"}, "profile_name": {"Alex"}, "profile_server": {server + "/"}, "matoken": {"first-secret"}}); p != "" {
		t.Fatal(p)
	}
	c := config.Get()
	if c.MusicAssistant.URL != server || c.MusicAssistant.Token != "" || c.MusicFamily.DefaultID != "" || c.MusicFamily.ActiveID != "" || len(c.MusicFamily.Profiles) != 1 {
		t.Fatal("first profile is not a peer")
	}
	if p := post(url.Values{"profile_op": {"save"}, "profile_name": {"Robin"}, "profile_server": {server}, "matoken": {"second-secret"}}); p != "" {
		t.Fatal(p)
	}
	page = draw()
	if strings.Count(page, `name="matoken"`) != 3 || strings.Contains(page, "first-secret") || strings.Contains(page, "second-secret") || strings.Contains(page, "Family profiles") || !strings.Contains(page, "Alex") || !strings.Contains(page, "Robin") {
		t.Fatal("setup must show two peer rows plus the add form without disclosing tokens")
	}
	// Device settings must not clear the server or select an account.
	if p := post(url.Values{"sendspin_delay": {"12"}}); p != "" || config.Get().MusicAssistant.URL != server {
		t.Fatalf("device-only form changed the server: %s", p)
	}
	id := config.Get().MusicFamily.Profiles[0].ID
	if problem := post(url.Values{"profile_op": {"test"}, "profile_id": {id}, "profile_server": {"https://different.example"}}); problem != musicFamilyWord("server_changed") {
		t.Fatal("access test allowed a credential to be redirected")
	}
	if err := config.Set().Screen().Language("de"); err != nil {
		t.Fatal(err)
	}
	page = draw()
	for _, want := range []string{"Profile", "Profil hinzufügen", "Profilauswahl", "Zugang testen", "Wiedergabe und Gerätekopplung"} {
		if !strings.Contains(page, want) {
			t.Fatalf("missing German label %q", want)
		}
	}
	if strings.Contains(page, "Familienprofile") || strings.Contains(page, "Hauptaccount") {
		t.Fatal("setup uses family or account hierarchy terminology")
	}
}

// The inline test is still a protected POST. It returns a result only, never
// the submitted credential, and doesn't save a first profile or server.
func TestMusicInlineAccessTestRequiresSessionAndCSRF(t *testing.T) {
	config.Use(filepath.Join(t.TempDir(), "state.json"))
	f, cookie := in(t)
	send := func(withCookie bool, session string) *httptest.ResponseRecorder {
		v := url.Values{
			"what": {"music"}, "profile_op": {"test"}, "profile_server": {"ftp://invalid"},
			"matoken": {"never-return-this-test-token"}, "token": {session},
		}
		r := httptest.NewRequest(http.MethodPost, "/setup/save", strings.NewReader(v.Encode()))
		r.Header.Set("Accept", "application/json")
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		if withCookie {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		f.serve(w, r)
		return w
	}
	for _, w := range []*httptest.ResponseRecorder{send(false, cookie.Value), send(true, "wrong")} {
		if w.Code != http.StatusForbidden {
			t.Fatalf("unprotected test: HTTP %d", w.Code)
		}
	}
	w := send(true, cookie.Value)
	if w.Code != http.StatusOK || !strings.Contains(w.Header().Get("Content-Type"), "application/json") || w.Header().Get("Cache-Control") != "no-store" {
		t.Fatalf("unexpected test response: HTTP %d", w.Code)
	}
	var result struct {
		OK      bool
		Message string
	}
	if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil || result.OK || result.Message == "" ||
		strings.Contains(w.Body.String(), "never-return-this-test-token") {
		t.Fatal("test response is not a safe failure")
	}
	if c := config.Get(); c.MusicAssistant.URL != "" || len(c.MusicFamily.Profiles) != 0 {
		t.Fatal("test request saved settings")
	}
}

func TestRejectedMusicProfileDoesNotStashCredentials(t *testing.T) {
	var rejected rejectedForms
	rejected.keep("session", "music", url.Values{
		"profile_id": {"second-id"}, "music_form": {"profile"},
		"profile_name": {"Robin"}, "matoken": {"secret"},
		"profile_server":  {"https://example.test?token=credential"},
		"profile_confirm": {"yes"},
	})
	form, ok := rejected.take("session", formTab("music"))
	if !ok || form.fields.Get("profile_id") != "second-id" || form.fields.Get("music_form") != "profile" {
		t.Fatal("profile identity was lost")
	}
	for _, key := range []string{"matoken", "profile_server", "profile_confirm"} {
		if _, ok := form.fields[key]; ok {
			t.Fatalf("retained protected field %s", key)
		}
	}
}
