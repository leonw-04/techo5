package config

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"net/url"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// MusicFamily belongs to this device. The old MusicAssistant.Token field mirrors the
// selected profile for existing callers (voice, radio fallback, transport); it is empty
// when no user is selected. All credentials live in the existing owner-only config.
type MusicFamily struct {
	Enabled   bool           `json:"enabled,omitempty"`
	Profiles  []MusicProfile `json:"profiles,omitempty"`
	ActiveID  string         `json:"active_id,omitempty"`
	DefaultID string         `json:"default_id,omitempty"`
	Remember  bool           `json:"remember,omitempty"`
}

type MusicProfile struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color,omitempty"`
	Token string `json:"token,omitempty"`
}

// MusicProfileInfo is the only profile data needed by the screen.
type MusicProfileInfo struct {
	ID, Name, Color string
}

func (f MusicFamily) Profile(id string) (MusicProfile, bool) {
	for _, p := range f.Profiles {
		if p.ID == id && id != "" {
			return p, true
		}
	}
	return MusicProfile{}, false
}

func (f MusicFamily) Public() []MusicProfileInfo {
	out := make([]MusicProfileInfo, 0, len(f.Profiles))
	for _, p := range f.Profiles {
		out = append(out, MusicProfileInfo{p.ID, p.Name, p.Color})
	}
	return out
}

func (c *Config) migrateMusicFamily() {
	if !c.MusicFamily.Enabled && c.MusicAssistant.Token != "" {
		c.MusicFamily = MusicFamily{Enabled: true, Profiles: []MusicProfile{{
			ID: "legacy", Name: "Music Assistant", Token: c.MusicAssistant.Token,
		}}, ActiveID: "legacy", Remember: true}
	}
	c.syncMusicFamily()
}

func (c *Config) syncMusicFamily() {
	f := &c.MusicFamily
	if !f.Enabled {
		return
	}
	if _, ok := f.Profile(f.DefaultID); !ok {
		f.DefaultID = ""
	}
	p, ok := f.Profile(f.ActiveID)
	if !ok || p.Token == "" {
		f.ActiveID = ""
		c.MusicAssistant.Token = ""
		return
	}
	c.MusicAssistant.Token = p.Token
}

func validMusicToken(token string) bool {
	return token != "" && len(token) <= 8192 && !strings.ContainsFunc(token, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsControl(r)
	})
}

var musicProfileColors = []string{"", "blue", "green", "purple", "orange", "pink"}

// SaveProfile creates a profile when id is empty; a blank token on edit preserves its
// credential. Never include a token or a user-supplied value in a returned error.
func (w MusicAssistantWriter) SaveProfile(id, name, color, token string) error {
	return w.SaveProfileAt(id, name, color, token, "")
}

// SaveProfileAt can set the shared server together with the first profile in
// one atomic update. An existing profile's credentials must never be redirected.
func (w MusicAssistantWriter) SaveProfileAt(id, name, color, token, server string) error {
	if server != "" {
		u, err := url.Parse(server)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" ||
			u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.ForceQuery {
			return errors.New("invalid music server address")
		}
	}
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > 40 || strings.ContainsFunc(name, unicode.IsControl) {
		return errors.New("profile name must contain 1–40 characters")
	}
	if !slices.Contains(musicProfileColors, color) {
		return errors.New("invalid profile color")
	}
	if token != "" && !validMusicToken(token) {
		return errors.New("invalid access token")
	}
	return w.st.UpdateChecked(func(c *Config) error {
		c.migrateMusicFamily()
		f := &c.MusicFamily
		if server != "" && server != c.MusicAssistant.URL {
			if id != "" || len(f.Profiles) != 0 || c.MusicAssistant.Token != "" {
				return errors.New("delete the existing music profiles before changing the server address")
			}
			c.MusicAssistant.URL = server
		}
		if c.MusicAssistant.URL == "" {
			return errors.New("set the server first")
		}
		if id == "" {
			if !validMusicToken(token) {
				return errors.New("a new profile needs an access token")
			}
			var b [16]byte
			if _, err := rand.Read(b[:]); err != nil {
				return errors.New("could not create profile id")
			}
			id = hex.EncodeToString(b[:])
			f.Enabled = true
			f.Profiles = append(f.Profiles, MusicProfile{ID: id, Name: name, Color: color, Token: token})
			// All new profiles are peers. Adding one does not select it,
			// establish a default or overwrite the user's opening policy.
		} else {
			i := slices.IndexFunc(f.Profiles, func(p MusicProfile) bool { return p.ID == id })
			if i < 0 {
				return errors.New("profile no longer exists")
			}
			p := &f.Profiles[i]
			p.Name, p.Color = name, color
			if token != "" {
				p.Token = token
			}
		}
		c.syncMusicFamily()
		return nil
	})
}

func (w MusicAssistantWriter) DeleteProfile(id string) error {
	return w.st.UpdateChecked(func(c *Config) error {
		c.migrateMusicFamily()
		f := &c.MusicFamily
		i := slices.IndexFunc(f.Profiles, func(p MusicProfile) bool { return p.ID == id })
		if i < 0 {
			return errors.New("profile no longer exists")
		}
		f.Profiles = slices.Delete(f.Profiles, i, i+1)
		c.syncMusicFamily()
		return nil
	})
}

func (w MusicAssistantWriter) SelectProfile(id string) error {
	return w.st.UpdateChecked(func(c *Config) error {
		c.migrateMusicFamily()
		p, ok := c.MusicFamily.Profile(id)
		if !ok || !validMusicToken(p.Token) || c.MusicAssistant.URL == "" {
			return errors.New("profile is missing a server or access token")
		}
		if c.MusicFamily.ActiveID != id {
			c.MusicAssistant.Source = ""
		}
		c.MusicFamily.ActiveID = id
		c.syncMusicFamily()
		return nil
	})
}

func (w MusicAssistantWriter) FamilyPolicy(defaultID string, remember bool) error {
	return w.st.UpdateChecked(func(c *Config) error {
		c.migrateMusicFamily()
		if defaultID != "" {
			if _, ok := c.MusicFamily.Profile(defaultID); !ok {
				return errors.New("profile no longer exists")
			}
		}
		c.MusicFamily.DefaultID = defaultID
		c.MusicFamily.Remember = remember
		if remember && c.MusicFamily.ActiveID == "" {
			c.MusicFamily.ActiveID = defaultID
			c.syncMusicFamily()
		}
		return nil
	})
}
