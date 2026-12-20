package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestMusicFamilyMigrationAndLifecycle(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	if err := os.WriteFile(path, []byte(`{"music_assistant":{"url":"https://ma.example","token":"legacy-test-secret"}}`), 0600); err != nil {
		t.Fatal(err)
	}
	st, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	w := st.Set().MusicAssistant()
	c := st.Get()
	if len(c.MusicFamily.Profiles) != 1 || c.MusicFamily.ActiveID != "legacy" || c.MusicAssistant.Token != "legacy-test-secret" {
		t.Fatal("legacy configuration lost")
	}
	if err := w.SaveProfile("", "Mama", "purple", "mama-test-secret"); err != nil {
		t.Fatal(err)
	}
	if err := w.SaveProfile("", "Kind", "green", "child-test-secret"); err != nil {
		t.Fatal(err)
	}
	c = st.Get()
	if len(c.MusicFamily.Profiles) != 3 || !c.MusicFamily.Remember || c.MusicFamily.DefaultID != "" {
		t.Fatal("profile list or policy incorrect")
	}
	mama, child := c.MusicFamily.Profiles[1].ID, c.MusicFamily.Profiles[2].ID
	if mama == child || mama == "" || child == "" {
		t.Fatal("profile identifiers not unique")
	}
	if err := w.SaveProfile(mama, "Mutter", "blue", ""); err != nil {
		t.Fatal(err)
	}
	if err := w.SelectProfile(mama); err != nil {
		t.Fatal(err)
	}
	if st.Get().MusicAssistant.Token != "mama-test-secret" {
		t.Fatal("incorrect active token")
	}
	if err := w.SelectProfile(child); err != nil {
		t.Fatal(err)
	}
	if st.Get().MusicAssistant.Token != "child-test-secret" {
		t.Fatal("incorrect switched token")
	}
	if err := w.FamilyPolicy(mama, true); err != nil {
		t.Fatal(err)
	}
	st2, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	c = st2.Get()
	if c.MusicFamily.ActiveID != child || c.MusicFamily.DefaultID != mama || !c.MusicFamily.Remember || c.MusicAssistant.Token != "child-test-secret" {
		t.Fatal("profile choice did not survive reboot")
	}
	if c.MusicFamily.Profiles[1].Name != "Mutter" || c.MusicFamily.Profiles[1].Color != "blue" {
		t.Fatal("profile edit lost")
	}
	exported, err := Export(c, "test", "test")
	if err != nil {
		t.Fatal(err)
	}
	for _, tok := range []string{"legacy-test-secret", "mama-test-secret", "child-test-secret"} {
		if strings.Contains(string(exported), tok) {
			t.Fatal("token leaked into export")
		}
	}
	w = st2.Set().MusicAssistant()
	if err := w.Server("https://other.example", nil); err == nil {
		t.Fatal("retargeted stored credentials")
	}
	if err := w.DeleteProfile(child); err != nil {
		t.Fatal(err)
	}
	if c := st2.Get(); c.MusicFamily.ActiveID != "" || c.MusicAssistant.Token != "" || len(c.MusicFamily.Profiles) != 2 {
		t.Fatal("active deletion did not fail closed")
	}
	if err := w.SelectProfile(child); err == nil {
		t.Fatal("deleted profile selectable")
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatal("configuration is not owner-only")
	}
}

func TestMusicProfilesFirstSetupAndEqualPeers(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	st, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	w := st.Set().MusicAssistant()
	const server = "https://ma.example"
	if err := w.SaveProfileAt("", "Alex", "blue", "", server); err == nil {
		t.Fatal("accepted a first profile without credentials")
	}
	if c := st.Get(); c.MusicAssistant.URL != "" || len(c.MusicFamily.Profiles) != 0 {
		t.Fatal("failed profile creation changed settings")
	}
	if err := w.SaveProfileAt("", "Alex", "blue", "first-token", server); err != nil {
		t.Fatal(err)
	}
	c := st.Get()
	if c.MusicAssistant.URL != server || c.MusicAssistant.Token != "" || c.MusicFamily.ActiveID != "" || c.MusicFamily.DefaultID != "" || c.MusicFamily.Remember || len(c.MusicFamily.Profiles) != 1 {
		t.Fatal("first profile received special treatment")
	}
	first := c.MusicFamily.Profiles[0].ID
	if err := w.SaveProfileAt("", "Sam", "green", "second-token", server); err != nil {
		t.Fatal(err)
	}
	c = st.Get()
	if len(c.MusicFamily.Profiles) != 2 || c.MusicFamily.DefaultID != "" || c.MusicFamily.ActiveID != "" {
		t.Fatal("profiles are not peers")
	}
	second := c.MusicFamily.Profiles[1].ID
	if err := w.SelectProfile(second); err != nil {
		t.Fatal(err)
	}
	if err := w.FamilyPolicy("", true); err != nil {
		t.Fatal(err)
	}
	if err := w.SaveProfileAt("", "Robin", "", "third-token", server); err != nil {
		t.Fatal(err)
	}
	c = st.Get()
	if !c.MusicFamily.Remember || c.MusicFamily.ActiveID != second || c.MusicAssistant.Token != "second-token" || c.MusicFamily.DefaultID != "" {
		t.Fatal("adding a profile changed the selection policy")
	}
	if err := w.SaveProfileAt(first, "Alex", "blue", "", "https://other.example"); err == nil {
		t.Fatal("retargeted an existing profile")
	}
	if err := w.SaveProfileAt("", "Another", "", "new-token", "https://other.example"); err == nil {
		t.Fatal("changed the server while profiles exist")
	}
	if err := w.SaveProfileAt(first, "Alex updated", "", "", server); err != nil {
		t.Fatal(err)
	}
	if p, _ := st.Get().MusicFamily.Profile(first); p.Name != "Alex updated" || p.Token != "first-token" {
		t.Fatal("profile edit lost credentials")
	}
	st, err = Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if c := st.Get(); c.MusicFamily.ActiveID != second || len(c.MusicFamily.Profiles) != 3 || !c.MusicFamily.Remember {
		t.Fatal("profile setup did not persist")
	}
}
