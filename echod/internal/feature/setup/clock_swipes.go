package setup

import (
	"fmt"
	"io"
	"net/http"
	"slices"

	"github.com/HuskerMinion/techo5/echod/internal/config"
)

// The form and its reader use the same fields and choices. Labels are translated at render time.
type swipeField struct {
	name, label string
	action      *config.SwipeAction
}

func swipeFields(v *config.ClockSwipes) []swipeField {
	return []swipeField{
		{"left", "web_swipe_left", &v.Left},
		{"right", "web_swipe_right", &v.Right},
		{"up", "web_swipe_up", &v.Up},
		{"down", "web_swipe_down", &v.Down},
		{"from_left", "web_swipe_from_left", &v.FromLeft},
		{"from_right", "web_swipe_from_right", &v.FromRight},
		{"from_top", "web_swipe_from_top", &v.FromTop},
		{"from_bottom", "web_swipe_from_bottom", &v.FromBottom},
		{"top_left", "option_top_left", &v.TopLeft},
		{"top_right", "option_top_right", &v.TopRight},
		{"bottom_left", "option_bottom_left", &v.BottomLeft},
		{"bottom_right", "option_bottom_right", &v.BottomRight},
	}
}

type swipeChoice struct {
	value config.SwipeAction
	label string
}

var swipeActions = []swipeChoice{
	{config.SwipeDefault, "default_option"},
	{config.SwipeLibrary, "web_swipe_library"},
	{config.SwipeDashboard, "web_dashboard_title"},
	{config.SwipeDrawer, "web_swipe_drawer"},
	{config.SwipeDeck, "web_deck_title"},
	{config.SwipeSettings, "settings"},
	{config.SwipeOff, "web_off"},
}

func clockSwipeControls(w io.Writer) {
	v := config.Get().Screen.ClockSwipes
	fmt.Fprintf(w, `<details><summary>%s</summary><div class="body"><p class="note">%s</p>`, tr("web_swipe_title"), tr("web_swipe_note"))
	for _, f := range swipeFields(&v) {
		if f.name == "top_left" {
			fmt.Fprintf(w, `<p class="note">%s</p>`, tr("web_swipe_corners"))
		}
		fmt.Fprintf(w, `<label for="swipe_%[1]s">%[2]s</label><select id="swipe_%[1]s" name="swipe_%[1]s">`, f.name, tr(f.label))
		for _, a := range swipeActions {
			fmt.Fprintf(w, `<option value="%s"%s>%s</option>`, a.value, selected(a.value == *f.action), tr(a.label))
		}
		fmt.Fprint(w, "</select>")
	}
	fmt.Fprint(w, "</div></details>")
}

func saveClockSwipes(r *http.Request) string {
	old := config.Get().Screen.ClockSwipes
	v := old
	for _, f := range swipeFields(&v) {
		values, ok := r.PostForm["swipe_"+f.name]
		if !ok {
			continue // An older form leaves the binding alone.
		}
		if len(values) != 1 || !slices.ContainsFunc(swipeActions, func(i swipeChoice) bool { return string(i.value) == values[0] }) {
			return tr("web_screen_swipe_not_saved")
		}
		*f.action = config.SwipeAction(values[0])
	}
	if v != old {
		if err := config.Set().Screen().ClockSwipes(v); err != nil {
			return tr("web_screen_swipe_not_saved")
		}
	}
	return ""
}
