package setup

import (
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/HuskerMinion/techo5/echod/internal/config"
)

func TestClockSwipeForm(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.json")
	t.Cleanup(config.UseWithRestore(path))
	s := &ScreenChoices{Styles: []string{"Classic"}, Current: func() int { return 0 }, Choose: func(int) {}}
	SetScreen(s)
	t.Cleanup(func() { SetScreen(nil) })
	render := func() string { w := httptest.NewRecorder(); screenSection(w, "tok"); return w.Body.String() }
	if strings.Contains(render(), `name="swipe_left"`) {
		t.Fatal("offered clock actions on an unsupported screen")
	}
	s.ClockSwipes = true
	v := screenForm("0", "", false)
	v.Set("swipe_left", "library")
	v.Set("swipe_from_top", "off")
	v.Set("swipe_bottom_right", "drawer")
	if problem := saveScreen(form(v)); problem != "" {
		t.Fatal(problem)
	}
	want := config.ClockSwipes{Left: config.SwipeLibrary, FromTop: config.SwipeOff, BottomRight: config.SwipeDrawer}
	store, err := config.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := store.Get().Screen.ClockSwipes; got != want {
		t.Fatalf("saved %+v, want %+v", got, want)
	}
	body := render()
	if strings.Count(body, `<select id="swipe_`) != 12 || !strings.Contains(body, `<option value="library" selected>Music library</option>`) {
		t.Fatal("missing clock swipe controls or selection")
	}
	v.Set("swipe_left", "deck")
	v.Set("swipe_bottom_right", "bad")
	if saveScreen(form(v)) == "" || config.Get().Screen.ClockSwipes != want {
		t.Fatal("invalid binding changed the settings")
	}
	if problem := saveScreen(form(screenForm("0", "", false))); problem != "" || config.Get().Screen.ClockSwipes != want {
		t.Fatal("an older form cleared the bindings")
	}
	v = screenForm("0", "", false)
	v.Set("swipe_left", "")
	want.Left = config.SwipeDefault
	if problem := saveScreen(form(v)); problem != "" || config.Get().Screen.ClockSwipes != want {
		t.Fatal("could not restore the default for just one gesture")
	}
}
