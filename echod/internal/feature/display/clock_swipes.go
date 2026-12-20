//go:build !dot && !spot

package display

import (
	"image"
	"time"

	"github.com/HuskerMinion/techo5/echod/internal/config"
	"github.com/HuskerMinion/techo5/echod/internal/hardware/touch"
)

// A corner is the overlap of the two existing edge bands. Only a configured
// corner takes precedence over a swipe in from either edge.
func (d *Display) cornerAction(v config.ClockSwipes, x, y int) config.SwipeAction {
	left, right := x < d.r.drawerEdge(), x >= d.r.w-d.r.drawerEdge()
	switch {
	case left && y < topEdge:
		return v.TopLeft
	case right && y < topEdge:
		return v.TopRight
	case left && d.fromBottomEdge(y):
		return v.BottomLeft
	case right && d.fromBottomEdge(y):
		return v.BottomRight
	}
	return config.SwipeDefault
}

// A slanted swipe normally does nothing. Opt in only at a bound corner of the clock.
func (d *Display) clockSwipeLanded(p touch.Point) {
	d.mu.Lock()
	up := d.clockUp && d.on && !d.drawer && !d.sheet
	d.mu.Unlock()
	if up && d.r != nil && d.cornerAction(config.Get().Screen.ClockSwipes, p.X, p.Y) != config.SwipeDefault {
		touch.Get().AllowDiagonal()
	}
}

func (d *Display) swipeAction(v config.ClockSwipes, g touch.Gesture) config.SwipeAction {
	if a := d.cornerAction(v, g.X, g.Y); a != config.SwipeDefault {
		return a
	}
	switch g.Kind {
	case touch.SwipeLeft:
		if g.X >= d.r.w-d.r.drawerEdge() {
			return v.FromRight
		}
		return v.Left
	case touch.SwipeRight:
		if g.X < d.r.drawerEdge() {
			return v.FromLeft
		}
		return v.Right
	case touch.SwipeUp:
		if d.fromBottomEdge(g.Y) {
			return v.FromBottom
		}
		return v.Up
	case touch.SwipeDown:
		if g.Y < topEdge {
			return v.FromTop
		}
		return v.Down
	}
	return config.SwipeDefault
}

// clockSwipe runs before the usual clock and add-on face bindings, after other
// pages have taken their gestures. Default leaves the existing switches in charge.
func (d *Display) clockSwipe(g touch.Gesture) bool {
	switch g.Kind {
	case touch.SwipeLeft, touch.SwipeRight, touch.SwipeUp, touch.SwipeDown, touch.SwipeDiagonal:
	default:
		return false
	}
	d.mu.Lock()
	up := d.clockUp && pageIdle(d.view.Phase)
	d.mu.Unlock()
	if !up || d.r == nil || !d.onClock() || d.answerUp(time.Now()) {
		return false
	}
	action := d.swipeAction(config.Get().Screen.ClockSwipes, g)
	switch action {
	case config.SwipeLibrary:
		d.openClockLibrary()
	case config.SwipeDashboard:
		d.openDashboard()
	case config.SwipeDrawer:
		d.openDrawerOver()
	case config.SwipeDeck:
		d.openDeck()
	case config.SwipeSettings:
		d.swipeSettings(g)
	case config.SwipeOff: // Consume the gesture even though nothing opens.
	default:
		return false
	}
	if g.Kind == touch.SwipeUp || g.Kind == touch.SwipeDown {
		d.mu.Lock()
		d.swipeTaken = true
		d.mu.Unlock()
	}
	return true
}

func (d *Display) swipeSettings(g touch.Gesture) {
	d.mu.Lock()
	d.openedBy = image.Pt(g.X, g.Y)
	d.mu.Unlock()
	d.askFirst(func() { d.showSheet(true) })
}
