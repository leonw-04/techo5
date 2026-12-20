package musicassistant

import (
	"context"
	"errors"
	"strings"
)

var ErrAuthentication = errors.New("music assistant refused the token")
var ErrNoPlayer = errors.New("music assistant has no player for this device that this token may use; in Music Assistant, add this device to the user's allowed players")

// ErrorKind is a safe, translatable message key, never a raw server response.
func ErrorKind(err error) string {
	switch {
	case errors.Is(err, ErrAuthentication):
		return "auth"
	case errors.Is(err, errForbidden):
		return "forbidden"
	case errors.Is(err, ErrNoPlayer):
		return "no_player"
	case errors.Is(err, context.DeadlineExceeded), strings.Contains(err.Error(), "did not answer"):
		return "offline"
	default:
		return "error"
	}
}

// PlayMedia uses the same server command as Play and PlayShuffled, but also supports
// enqueue and radio mode. There is deliberately no Home Assistant fallback.
func (c Client) PlayMedia(ctx context.Context, queueID string, uris []string, option string, shuffle, radio bool) error {
	if queueID == "" || len(uris) == 0 {
		return errors.New("missing queue or media")
	}
	switch option {
	case "replace", "next", "add":
	default:
		return errors.New("unsupported enqueue option")
	}
	var media any = uris
	if len(uris) == 1 {
		media = uris[0]
	}
	args := map[string]any{"queue_id": queueID, "media": media, "option": option, "radio_mode": radio}
	if option == "replace" {
		args["shuffle"] = shuffle
	}
	return c.do(ctx, "player_queues/play_media", args, nil)
}

// PlayerCommand uses the authenticated player command rather than a Sendspin controller
// message or Home Assistant's service identity.
func (c Client) PlayerCommand(ctx context.Context, id, command string) error {
	switch command {
	case "play", "pause", "play_pause", "next", "previous", "stop":
	default:
		return errors.New("unsupported player command")
	}
	return c.do(ctx, "players/cmd/"+command, map[string]any{"player_id": id}, nil)
}

func (c Client) PlayerSeek(ctx context.Context, id string, position int) error {
	return c.do(ctx, "players/cmd/seek", map[string]any{"player_id": id, "position": position}, nil)
}

func (c Client) PlayerShuffle(ctx context.Context, id string, on bool) error {
	return c.do(ctx, "players/cmd/shuffle", map[string]any{"player_id": id, "shuffle_enabled": on}, nil)
}

func (c Client) PlayerRepeat(ctx context.Context, id, mode string) error {
	switch mode {
	case "off", "one", "all":
	default:
		return errors.New("unsupported repeat mode")
	}
	return c.do(ctx, "players/cmd/repeat", map[string]any{"player_id": id, "repeat_mode": mode}, nil)
}

// PlayerVolume is Music Assistant's 0–100 volume level for the existing player.
func (c Client) PlayerVolume(ctx context.Context, id string, level int) error {
	return c.do(ctx, "players/cmd/volume_set", map[string]any{"player_id": id, "volume_level": min(max(level, 0), 100)}, nil)
}
