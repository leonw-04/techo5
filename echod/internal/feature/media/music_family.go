package media

import (
	"context"
	"log/slog"
	"time"

	"github.com/HuskerMinion/techo5/echod/internal/config"
	"github.com/HuskerMinion/techo5/echod/internal/lib/musicassistant"
)

// MusicProfileAction handles a local MA control when profiles are configured. True
// means handled, even if the user was not selected or a command was refused.
// Never retry a rejected command with Home Assistant's service credentials.
func MusicProfileAction(action func(context.Context, musicassistant.Client, string) error) bool {
	cfg := config.Get()
	if !cfg.MusicFamily.Enabled {
		return false
	}
	m := cfg.MusicAssistant
	if !m.Set() || cfg.MusicFamily.ActiveID == "" {
		return true
	}
	go func() {
		ids, err := LibraryPlayerIDs()
		if err != nil {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
		defer cancel()
		c := musicassistant.Client{URL: m.URL, Token: m.Token}
		p, err := c.Player(ctx, ids...)
		now := config.Get()
		if now.MusicAssistant != m || now.MusicFamily.ActiveID != cfg.MusicFamily.ActiveID {
			return
		}
		if err == nil && p.Available {
			err = action(ctx, c, p.ID)
		}
		if err != nil {
			slog.Warn("music profile action refused", "reason", musicassistant.ErrorKind(err))
		}
	}()
	return true
}
