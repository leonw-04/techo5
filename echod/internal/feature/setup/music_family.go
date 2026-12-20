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

func musicLegacyToken(c config.Config) string {
	if c.MusicFamily.Enabled {
		return ""
	}
	return secretField("matoken", tr("web_music_token"), "matoken", c.MusicAssistant.Token != "", "notoken")
}

// Each profile has its own authenticated, CSRF protected setup form. The saved token
// is never rendered. Reuse matoken, which the existing rejected-form stash excludes.
func musicFamilySection(w http.ResponseWriter, session string, cfg config.Config) {
	f := cfg.MusicFamily
	fmt.Fprintf(w, "<h3>%s</h3>", musicFamilyWord("profiles"))
	form := func(p config.MusicProfile, i int) {
		name, id := html.EscapeString(p.Name), html.EscapeString(p.ID)
		if p.ID != "" {
			fmt.Fprintf(w, "<details><summary>%s", name)
			if p.ID == f.ActiveID {
				fmt.Fprintf(w, " · %s", musicFamilyWord("active"))
			}
			fmt.Fprint(w, "</summary><div class=\"body\">")
		} else {
			fmt.Fprintf(w, "<details><summary>%s</summary><div class=\"body\">", musicFamilyWord("new"))
		}
		fmt.Fprint(w, `<form method="post" action="/setup/save">`)
		hidden(w, session, "music")
		fmt.Fprintf(w, `<input type="hidden" name="profile_id" value="%s"><label>%s<input name="profile_name" maxlength="40" value="%s" autocomplete="off"></label>`, id, musicFamilyWord("name"), name)
		fmt.Fprintf(w, `<label>%s<select name="profile_color">`, musicFamilyWord("color"))
		for _, color := range []string{"", "blue", "green", "purple", "orange", "pink"} {
			selected := ""
			if p.Color == color {
				selected = " selected"
			}
			fmt.Fprintf(w, `<option value="%s"%s>%s</option>`, color, selected, color)
		}
		fmt.Fprint(w, "</select></label>")
		fmt.Fprint(w, secretField(fmt.Sprintf("familytoken%d", i), tr("web_music_token"), "matoken", p.Token != "", ""))
		fmt.Fprintf(w, `<p><button name="profile_op" value="save">%s</button> <button class="quiet" name="profile_op" value="test">%s</button></p>`, tr("web_save"), musicFamilyWord("test"))
		if p.ID != "" {
			fmt.Fprintf(w, `<label><input type="checkbox" name="profile_confirm" value="yes"> %s</label><p><button class="quiet" name="profile_op" value="delete">%s</button></p>`, musicFamilyWord("confirm"), musicFamilyWord("delete"))
		}
		fmt.Fprint(w, "</form></div></details>")
	}
	for i, p := range f.Profiles {
		form(p, i)
	}
	form(config.MusicProfile{}, len(f.Profiles))
	if f.Enabled {
		fmt.Fprint(w, `<form method="post" action="/setup/save">`)
		hidden(w, session, "music")
		fmt.Fprintf(w, `<label>%s<select name="profile_default"><option value="">%s</option>`, musicFamilyWord("default"), musicFamilyWord("none"))
		for _, p := range f.Public() {
			selected := ""
			if p.ID == f.DefaultID {
				selected = " selected"
			}
			fmt.Fprintf(w, `<option value="%s"%s>%s</option>`, html.EscapeString(p.ID), selected, html.EscapeString(p.Name))
		}
		fmt.Fprint(w, "</select></label>")
		checked := func(b bool) string {
			if b {
				return " checked"
			}
			return ""
		}
		fmt.Fprintf(w, `<label><input type="radio" name="profile_remember" value="no"%s> %s</label><label><input type="radio" name="profile_remember" value="yes"%s> %s</label><p><button name="profile_op" value="policy">%s</button></p></form>`, checked(!f.Remember), musicFamilyWord("ask"), checked(f.Remember), musicFamilyWord("remember"), tr("web_save"))
	}
}

func saveMusicFamily(r *http.Request) string {
	id := r.PostFormValue("profile_id")
	token := strings.TrimSpace(r.PostFormValue("matoken"))
	w := config.Set().MusicAssistant()
	var err error
	switch r.PostFormValue("profile_op") {
	case "save":
		err = w.SaveProfile(id, r.PostFormValue("profile_name"), r.PostFormValue("profile_color"), token)
	case "delete":
		if r.PostFormValue("profile_confirm") != "yes" {
			return musicFamilyWord("confirm")
		}
		err = w.DeleteProfile(id)
	case "policy":
		err = w.FamilyPolicy(r.PostFormValue("profile_default"), r.PostFormValue("profile_remember") == "yes")
	case "test":
		cfg := config.Get()
		if token == "" {
			p, ok := cfg.MusicFamily.Profile(id)
			if !ok {
				return musicFamilyWord("failed")
			}
			token = p.Token
		}
		if token == "" || cfg.MusicAssistant.URL == "" || strings.ContainsAny(token, " \r\n\t") {
			return musicFamilyWord("failed")
		}
		ids, err := media.LibraryPlayerIDs()
		if err != nil {
			return musicFamilyWord("no_player")
		}
		ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
		defer cancel()
		p, err := (musicassistant.Client{URL: cfg.MusicAssistant.URL, Token: token}).Player(ctx, ids...)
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
