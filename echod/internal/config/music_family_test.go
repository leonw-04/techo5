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
	if len(c.MusicFamily.Profiles) != 3 || c.MusicFamily.Remember {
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
