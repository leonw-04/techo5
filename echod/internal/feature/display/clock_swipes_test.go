//go:build !dot && !spot

package display

import (
	"testing"
	"time"

	"github.com/HuskerMinion/techo5/echod/internal/config"
	"github.com/HuskerMinion/techo5/echod/internal/hardware/touch"
)

func TestClockSwipeZones(t *testing.T) {
	d := &Display{r: testRenderer()}
	v := config.ClockSwipes{
		Left: "l", Right: "r", Up: "u", Down: "d",
		FromLeft: "west", FromRight: "east", FromTop: "north", FromBottom: "south",
		TopLeft: "nw", TopRight: "ne", BottomLeft: "sw", BottomRight: "se",
	}
	for _, c := range []struct {
		k    touch.Kind
		x, y int
		want config.SwipeAction
	}{
		{touch.SwipeLeft, 480, 240, "l"}, {touch.SwipeRight, 480, 240, "r"},
		{touch.SwipeUp, 480, 240, "u"}, {touch.SwipeDown, 480, 240, "d"},
		{touch.SwipeRight, 5, 240, "west"}, {touch.SwipeLeft, 955, 240, "east"},
		{touch.SwipeDown, 480, 5, "north"}, {touch.SwipeUp, 480, 475, "south"},
		{touch.SwipeRight, 5, 5, "nw"}, {touch.SwipeDown, 955, 5, "ne"},
		{touch.SwipeUp, 5, 475, "sw"}, {touch.SwipeLeft, 955, 475, "se"},
		{touch.SwipeDiagonal, 5, 5, "nw"}, {touch.SwipeDiagonal, 480, 240, ""},
	} {
		g := touch.Gesture{Kind: c.k, X: c.x, Y: c.y}
		if got := d.swipeAction(v, g); got != c.want {
			t.Errorf("%v: got %q, want %q", g, got, c.want)
		}
	}
	v.TopLeft = config.SwipeDefault
	if got := d.swipeAction(v, touch.Gesture{Kind: touch.SwipeDown, X: 1, Y: 1}); got != "north" {
		t.Errorf("default corner: %q", got)
	}
}

func TestClockSwipeLibraryWithoutDashboard(t *testing.T) {
	for _, mode := range []config.DashboardMode{config.DashboardOff, config.DashboardStreamed, config.DashboardDrawn, config.DashboardTessera} {
		t.Run(mode.Label(), func(t *testing.T) {
			d, steps := volumeSwipeDisplay(t)
			noLibrary(t)
			libFindPlayer = func(entity string) string {
				if entity != "" {
					t.Errorf("looked up %q instead of this device", entity)
				}
				return "local"
			}
			if err := config.Set().Dashboard().Mode(mode); err != nil {
				t.Fatal(err)
			}
			if err := config.Set().Dashboard().Idle(mode != config.DashboardOff); err != nil {
				t.Fatal(err)
			}
			d.dashAwayUntil = time.Now().Add(time.Minute)
			if err := config.Set().Screen().ClockSwipes(config.ClockSwipes{Left: config.SwipeLibrary}); err != nil {
				t.Fatal(err)
			}
			d.gesture(touch.Gesture{Kind: touch.SwipeLeft, X: 480, Y: 240})
			waitUntil(t, "the local player", func() bool { v := d.libraryViewNow(); return v != nil && !v.sheet.finding })
			s := evalDashScene(d)
			if !s.showDash || s.dashMode != libraryOnly || s.dashLibrary == nil || s.dashLibrary.sheet.target != "local" || !d.dashFollow {
				t.Fatal("swipe did not open an interactive standalone library")
			}
			// Supply a page of artists in memory. A drag belongs to the library,
			// even when the saved dashboard would forward touches to a stream.
			artists := libEntries("artist", 36)
			for i := range artists {
				artists[i].Image = nil
			}
			d.editLibrary(func(l *librarySheet) {
				l.set = true
				l.roots[libArtists] = libSheetWith(libArtists, artists, l.target).roots[libArtists]
			})
			s = evalDashScene(d)
			s.now = time.Now()
			d.r.draw(s)
			d.gesture(touch.Gesture{Kind: touch.Hold, X: 480, Y: 370, Moved: true})
			d.gesture(touch.Gesture{Kind: touch.Drag, X: 480, Y: 220})
			d.gesture(touch.Gesture{Kind: touch.Release, X: 480, Y: 220})
			if d.libraryViewNow().sheet.current().scroll == 0 {
				t.Fatal("swipe did not scroll the library")
			}
			// Even if the idle dashboard would now be due, Done returns to the clock.
			d.dashAwayUntil = time.Time{}
			x, y := libMiddle(libFind(t, d.r.libZones, libPartDone, -1))
			d.gesture(touch.Gesture{Kind: touch.Tap, X: x, Y: y})
			if evalDashScene(d).showDash || d.libraryUp() || d.dashFollow || len(*steps) != 0 || config.Get().Dashboard.Mode != mode {
				t.Fatal("Done did not return to the clock with the dashboard setting intact")
			}
		})
	}
}

func TestClockSwipeOffAndOtherPages(t *testing.T) {
	d, steps := volumeSwipeDisplay(t)
	if err := config.Set().Screen().ClockSwipes(config.ClockSwipes{Up: config.SwipeOff, Down: config.SwipeSettings}); err != nil {
		t.Fatal(err)
	}
	up := touch.Gesture{Kind: touch.SwipeUp, X: 480, Y: 240}
	d.clockUp = false
	d.gesture(up)
	if len(*steps) != 1 {
		t.Fatal("clock binding consumed another page's volume gesture")
	}
	d.clockUp = true
	d.gesture(up)
	d.gesture(touch.Gesture{Kind: touch.SwipeDown, X: 480, Y: 240})
	if d.sheet || len(*steps) != 1 {
		t.Fatal("a disabled swipe or its later notches performed an action")
	}
}

func TestClockSwipeCornerOpensSettings(t *testing.T) {
	d, _ := volumeSwipeDisplay(t)
	if err := config.Set().Screen().ClockSwipes(config.ClockSwipes{BottomLeft: config.SwipeSettings, FromLeft: config.SwipeOff}); err != nil {
		t.Fatal(err)
	}
	d.gesture(touch.Gesture{Kind: touch.SwipeDiagonal, X: 1, Y: 479})
	if !d.sheet {
		t.Fatal("diagonal from the bound corner did not open Settings")
	}
}

func TestClockSwipePageActions(t *testing.T) {
	d, _ := volumeSwipeDisplay(t)
	if err := config.Set().Screen().ClockSwipes(config.ClockSwipes{
		FromRight: config.SwipeDashboard, FromTop: config.SwipeDeck, Right: config.SwipeDrawer,
	}); err != nil {
		t.Fatal(err)
	}
	if err := config.Set().Dashboard().Mode(config.DashboardDrawn); err != nil {
		t.Fatal(err)
	}
	if err := config.Set().Deck().Button(0, 0, config.DeckButton{Action: config.DeckOBSStream}); err != nil {
		t.Fatal(err)
	}
	d.gesture(touch.Gesture{Kind: touch.SwipeLeft, X: 955, Y: 240})
	if !d.dash || d.drawer {
		t.Fatal("right edge did not replace the drawer with the dashboard")
	}
	d.closeDashboard()
	d.gesture(touch.Gesture{Kind: touch.SwipeRight, X: 480, Y: 240})
	if !d.drawer {
		t.Fatal("swipe right did not open the drawer")
	}
	d.closeDrawer()
	d.gesture(touch.Gesture{Kind: touch.SwipeDown, X: 480, Y: 5})
	if !d.deckUp || d.sheet {
		t.Fatal("top edge did not replace settings with the deck")
	}
}
