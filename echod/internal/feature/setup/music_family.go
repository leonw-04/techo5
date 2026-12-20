package setup

import (
	"context"
	"fmt"
	"html"
	"net/http"
	"strings"
	"time"

	"github.com/HuskerMinion/techo5/echod/internal/config"
	"github.com/HuskerMinion/techo5/echod/internal/feature/media"
	"github.com/HuskerMinion/techo5/echod/internal/lib/locale"
	"github.com/HuskerMinion/techo5/echod/internal/lib/musicassistant"
)

func musicFamilyWord(key string) string { return locale.MusicFamilyText(pageLang(), key) }

// Each profile has its own protected setup form. The saved token is never rendered.
// Reuse matoken, which the existing rejected-form stash excludes.
func musicFamilySection(w http.ResponseWriter, session string, cfg config.Config) {
	f := cfg.MusicFamily
	fmt.Fprintf(w, `<h3 style="margin-top:0">%s</h3><p class="note">%s</p>`, musicFamilyWord("profiles"), musicFamilyWord("intro"))
	if len(f.Profiles) > 0 {
		fmt.Fprintf(w, `<p class="note"><b>%s:</b> <span style="overflow-wrap:anywhere">%s</span></p>`, musicFamilyWord("server"), html.EscapeString(cfg.MusicAssistant.URL))
	}
	form := func(p config.MusicProfile, i int) {
		name, id := html.EscapeString(p.Name), html.EscapeString(p.ID)
		if p.ID != "" {
			// All profile rows use identical styling. Only the currently selected
			// profile carries an activity indicator, not any special privilege.
			color := map[string]string{"blue": "#2563eb", "green": "#15803d", "purple": "#7e22ce", "orange": "#b45309", "pink": "#be185d"}[p.Color]
			if color == "" {
				color = "#64748b"
			}
			initial := "?"
			if r := []rune(strings.TrimSpace(p.Name)); len(r) > 0 {
				initial = strings.ToUpper(string(r[0]))
			}
			fmt.Fprintf(w, `<details><summary><span style="display:inline-flex;align-items:center;gap:10px;min-width:0"><span aria-hidden="true" style="display:inline-flex;align-items:center;justify-content:center;flex:none;width:32px;height:32px;border-radius:50%%;background:%s;color:white;font-weight:600">%s</span><span style="overflow-wrap:anywhere">%s</span></span>`, color, html.EscapeString(initial), name)
			if p.ID == f.ActiveID {
				fmt.Fprintf(w, ` <small class="note">%s</small>`, musicFamilyWord("active"))
			}
			fmt.Fprint(w, `</summary><div class="body">`)
		} else {
			open := ""
			if len(f.Profiles) == 0 {
				open = " open"
			}
			fmt.Fprintf(w, `<details%s><summary><b>+ %s</b></summary><div class="body">`, open, musicFamilyWord("new"))
		}
		fmt.Fprint(w, `<form method="post" action="/setup/save" data-music-profile>`)
		hidden(w, session, "music")
		fmt.Fprint(w, `<input type="hidden" name="music_form" value="profile">`)
		fmt.Fprintf(w, `<input type="hidden" name="profile_id" value="%s">`, id)
		// The first profile can set up the server in the very same request.
		// Subsequent forms are explicitly bound to the server they were drawn for.
		if len(f.Profiles) == 0 {
			fmt.Fprintf(w, `<label for="profile-server">%s</label><input id="profile-server" name="profile_server" type="url" inputmode="url" value="%s" placeholder="http://192.168.1.20:8095" autocomplete="off" required><p class="note">%s</p>`, musicFamilyWord("server"), html.EscapeString(cfg.MusicAssistant.URL), musicFamilyWord("shared"))
		} else {
			fmt.Fprintf(w, `<input type="hidden" name="profile_server" value="%s">`, html.EscapeString(cfg.MusicAssistant.URL))
		}
		fmt.Fprintf(w, `<label>%s<input name="profile_name" maxlength="40" value="%s" autocomplete="off" required></label>`, musicFamilyWord("name"), name)
		label := musicFamilyWord("token")
		if p.ID == "" {
			// Neither account nor token exists outside a profile.
			fmt.Fprint(w, onceField(fmt.Sprintf("profiletoken%d", i), label, "matoken", "required"))
		} else {
			fmt.Fprint(w, secretField(fmt.Sprintf("profiletoken%d", i), label, "matoken", p.Token != "", ""))
		}
		fmt.Fprintf(w, `<label>%s<select name="profile_color">`, musicFamilyWord("color"))
		for _, color := range []string{"", "blue", "green", "purple", "orange", "pink"} {
			selected := ""
			if p.Color == color {
				selected = " selected"
			}
			fmt.Fprintf(w, `<option value="%s"%s>%s</option>`, color, selected, musicFamilyWord("color_"+color))
		}
		fmt.Fprint(w, "</select></label>")
		fmt.Fprintf(w, `<p><button name="profile_op" value="save">%s</button> <button class="quiet" name="profile_op" value="test" formnovalidate data-testing="%s" data-failed="%s">%s</button></p><p class="note" role="status" aria-live="polite" data-profile-status hidden></p>`, musicFamilyWord("save"), html.EscapeString(musicFamilyWord("testing")), html.EscapeString(musicFamilyWord("test_failed")), musicFamilyWord("test"))
		if p.ID != "" {
			fmt.Fprintf(w, `<label><input type="checkbox" name="profile_confirm" value="yes"> %s</label><p><button class="quiet" name="profile_op" value="delete" formnovalidate>%s</button></p>`, musicFamilyWord("confirm"), musicFamilyWord("delete"))
		}
		fmt.Fprint(w, "</form></div></details>")
	}
	for i, p := range f.Profiles {
		form(p, i)
	}
	form(config.MusicProfile{}, len(f.Profiles))
	if len(f.Profiles) > 0 {
		fmt.Fprintf(w, `<details><summary>%s</summary><div class="body"><form method="post" action="/setup/save">`, musicFamilyWord("opening"))
		hidden(w, session, "music")
		fmt.Fprint(w, `<input type="hidden" name="music_form" value="policy">`)
		checked := func(b bool) string {
			if b {
				return " checked"
			}
			return ""
		}
		fmt.Fprintf(w, `<label><input type="radio" name="profile_remember" value="no"%s> %s</label><label><input type="radio" name="profile_remember" value="yes"%s> %s</label>`, checked(!f.Remember), musicFamilyWord("ask"), checked(f.Remember), musicFamilyWord("remember"))
		fmt.Fprintf(w, `<label>%s<select name="profile_default"><option value="">%s</option>`, musicFamilyWord("default"), musicFamilyWord("none"))
		for _, p := range f.Public() {
			selected := ""
			if p.ID == f.DefaultID {
				selected = " selected"
			}
			fmt.Fprintf(w, `<option value="%s"%s>%s</option>`, html.EscapeString(p.ID), selected, html.EscapeString(p.Name))
		}
		fmt.Fprintf(w, `</select></label><p class="note">%s</p><p><button name="profile_op" value="policy">%s</button></p></form></div></details>`, musicFamilyWord("default_note"), tr("web_save"))
	}
}

func saveMusicFamily(r *http.Request) string {
	id := r.PostFormValue("profile_id")
	token := strings.TrimSpace(r.PostFormValue("matoken"))
	w := config.Set().MusicAssistant()
	var err error
	switch r.PostFormValue("profile_op") {
	case "save":
		server, problem := musicAddress(r.PostFormValue("profile_server"))
		if problem != "" {
			return problem
		}
		err = w.SaveProfileAt(id, r.PostFormValue("profile_name"), r.PostFormValue("profile_color"), token, server)
	case "delete":
		if r.PostFormValue("profile_confirm") != "yes" {
			return musicFamilyWord("confirm")
		}
		err = w.DeleteProfile(id)
	case "policy":
		err = w.FamilyPolicy(r.PostFormValue("profile_default"), r.PostFormValue("profile_remember") == "yes")
	case "test":
		cfg := config.Get()
		server, problem := musicAddress(r.PostFormValue("profile_server"))
		if problem != "" {
			return problem
		}
		if server == "" {
			server = cfg.MusicAssistant.URL
		}
		// Never send a saved credential (or a new credential drawn for another
		// server) to a different address, including on an unsaved access test.
		if server != cfg.MusicAssistant.URL && (id != "" || len(cfg.MusicFamily.Profiles) > 0 || cfg.MusicAssistant.Token != "") {
			return musicFamilyWord("server_changed")
		}
		if token == "" {
			p, ok := cfg.MusicFamily.Profile(id)
			if !ok {
				return musicFamilyWord("failed")
			}
			token = p.Token
		}
		if token == "" || server == "" || strings.ContainsAny(token, " \r\n\t") {
			return musicFamilyWord("failed")
		}
		ids, err := media.LibraryPlayerIDs()
		if err != nil {
			return musicFamilyWord("no_player")
		}
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		p, err := (musicassistant.Client{URL: server, Token: token}).Player(ctx, ids...)
		if err != nil {
			return musicFamilyWord(musicassistant.ErrorKind(err))
		}
		if !p.Available {
			return musicFamilyWord("no_player")
		}
	default:
		return musicFamilyWord("failed")
	}
	if err != nil {
		return musicFamilyWord("failed")
	}
	musicLookup.forget()
	return ""
}
