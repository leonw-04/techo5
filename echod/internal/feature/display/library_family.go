//go:build !dot && !spot

package display

import (
	"context"
	"image"
	"image/color"
	"time"

	"github.com/HuskerMinion/techo5/echod/internal/config"
	"github.com/HuskerMinion/techo5/echod/internal/feature/dashboard"
	"github.com/HuskerMinion/techo5/echod/internal/feature/media"
	"github.com/HuskerMinion/techo5/echod/internal/lib/locale"
	"github.com/HuskerMinion/techo5/echod/internal/lib/musicassistant"
)

// The sheet is bound to the credentials of the opening, rather than looking the
// current token up again after a tap. Each profile change creates entirely new page IDs.
type familyLibrary struct {
	picking           bool
	page              int
	people            []config.MusicProfileInfo
	id, name, problem string
	client            musicassistant.Client
}

const (
	libPartFamily = 100 + iota
	libPartPerson
	libPartFamilyPrev
	libPartFamilyNext
	libPartFamilyHome
)
const familyPageSize = 4

func familyWord(k string) string { return locale.MusicFamilyText(screenLang(), k) }

func familyConfigured() bool {
	c := config.Get()
	return c.MusicFamily.Enabled && c.MusicAssistant.URL != ""
}

func familyMatch(f *familyLibrary) bool {
	if f == nil {
		return true
	}
	c := config.Get()
	return c.MusicFamily.Enabled && c.MusicFamily.ActiveID == f.id &&
		c.MusicAssistant.URL == f.client.URL && c.MusicAssistant.Token == f.client.Token &&
		f.client.Token != ""
}

func (d *Display) familyPicker(tab int) {
	home := tab == libFamilyHome
	if home {
		tab = libArtists
	}
	c := config.Get()
	l := &librarySheet{opening: libOpenings.Add(1), set: true, tab: tab, lit: -1,
		family: &familyLibrary{picking: true, people: c.MusicFamily.Public()}}
	for i := range l.roots {
		l.roots[i] = newLibPage(i, musicassistant.Entry{})
	}
	l.familyHome, l.familyHomeOn = newLibPage(libFamilyHome, musicassistant.Entry{}), home
	libLast.Store(nil)
	libPics.setChanged(d.wake)
	d.mu.Lock()
	d.dashMedia, d.dashLibrary = nil, l
	d.mu.Unlock()
	d.wake()
}

var familyPlayerIDs = media.LibraryPlayerIDs

func (d *Display) familyOpen(tab int) {
	home := tab == libFamilyHome
	if home {
		tab = libArtists
	}
	c := config.Get()
	p, ok := c.MusicFamily.Profile(c.MusicFamily.ActiveID)
	if !ok || p.Token == "" {
		if home {
			tab = libFamilyHome
		}
		d.familyPicker(tab)
		return
	}
	client := musicassistant.Client{URL: c.MusicAssistant.URL, Token: p.Token}
	l := &librarySheet{opening: libOpenings.Add(1), set: true, tab: tab, lit: -1, base: client.URL, finding: true,
		family: &familyLibrary{id: p.ID, name: p.Name, client: client}}
	for i := range l.roots {
		l.roots[i] = newLibPage(i, musicassistant.Entry{})
	}
	l.familyHome, l.familyHomeOn = newLibPage(libFamilyHome, musicassistant.Entry{}), home
	libLast.Store(nil)
	libPics.setChanged(d.wake)
	d.mu.Lock()
	d.dashMedia, d.dashLibrary = nil, l
	d.mu.Unlock()
	d.wake()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
		defer cancel()
		ids, err := familyPlayerIDs()
		var target, problem string
		if err == nil && familyMatch(l.family) {
			p, err := client.Player(ctx, ids...)
			switch {
			case err != nil:
				problem = familyWord(musicassistant.ErrorKind(err))
			case !p.Available:
				problem = familyWord("no_player")
			default:
				target = p.ID
			}
		} else {
			problem = familyWord("no_player")
		}
		d.editLibrary(func(n *librarySheet) {
			if n.opening == l.opening {
				n.target, n.finding = target, false
				f := *n.family
				f.problem = problem
				n.family = &f
			}
		})
		d.mu.Lock()
		queue := d.dashLibrary != nil && d.dashLibrary.opening == l.opening && d.dashLibrary.tab == libQueue
		d.mu.Unlock()
		if queue {
			d.libReload(l.roots[libQueue].id)
		}
		d.wake()
	}()
	if tab != libQueue && tab != libSearch {
		d.libLoad(l.current().id)
	}
}

func (d *Display) familyPickerTap(l *librarySheet, z mediaZone) {
	switch z.kind {
	case libPartDone:
		d.mu.Lock()
		if d.dashLibrary == l {
			d.dashLibrary = nil
		}
		d.mu.Unlock()
	case libPartFamilyPrev, libPartFamilyNext:
		d.editLibrary(func(n *librarySheet) {
			if n.opening != l.opening {
				return
			}
			f := *n.family
			if z.kind == libPartFamilyPrev {
				f.page--
			} else {
				f.page++
			}
			f.page = min(max(f.page, 0), max(0, (len(f.people)-1)/familyPageSize))
			n.family = &f
		})
	case libPartPerson:
		if z.index < 0 || z.index >= len(l.family.people) {
			return
		}
		if err := config.Set().MusicAssistant().SelectProfile(l.family.people[z.index].ID); err != nil {
			d.editLibrary(func(n *librarySheet) {
				if n.opening != l.opening {
					return
				}
				f := *n.family
				f.problem = familyWord("failed")
				n.family = &f
			})
			break
		}
		d.familyOpen(l.familyTab())
	}
	d.wake()
}

// The picker uses the same framebuffer palette, typography and touch hit zones as
// the library, with two rows of large cards and accessible paging for any family size.
func (r *renderer) familyPickerDraw(l librarySheet, th dashboard.Theme) {
	pal, fc, g := r.palette(th), r.faces(), r.libGeometry()
	washOver(r.dst, r.dst.Rect, color.RGBA{0, 0, 0, 150})
	r.card(g.card, pal.rad, pal.card)
	var zones []mediaZone
	btn := func(b image.Rectangle, label string, kind, i int, accent bool) {
		fill, fg := lerp(pal.card, pal.text, .10), pal.text
		if accent {
			fill, fg = pal.accent, pal.bg
		}
		r.roundFill(b, float64(b.Dy())/5, fill, fill)
		s := r.fit(fc.navBold, label, b.Dx()-r.s(16))
		r.text(fc.navBold, s, b.Min.X+(b.Dx()-r.width(fc.navBold, s))/2, b.Min.Y+b.Dy()/2+r.s(8), fg)
		zones = append(zones, mediaZone{r: b, kind: kind, index: i})
	}
	bar := g.bar
	closeW := max(r.s(94), r.width(fc.navBold, libWord(libWordDone))+r.s(28))
	btn(image.Rect(bar.Max.X-closeW, bar.Min.Y, bar.Max.X, bar.Max.Y), libWord(libWordDone), libPartDone, 0, false)
	title := r.fit(fc.labelBold, familyWord("choose"), bar.Dx()-closeW-r.s(14))
	r.text(fc.labelBold, title, bar.Min.X, bar.Min.Y+r.s(31), pal.text)
	f := l.family
	footer := image.Rect(g.x0, g.card.Max.Y-r.s(60), g.x1, g.card.Max.Y-r.s(12))
	space := image.Rect(g.x0, bar.Max.Y+r.s(12), g.x1, footer.Min.Y-r.s(10))
	gap := r.s(12)
	tw, thh := (space.Dx()-gap)/2, (space.Dy()-gap)/2
	if tw > 0 && thh > 0 {
		for i := 0; i < familyPageSize; i++ {
			idx := f.page*familyPageSize + i
			if idx >= len(f.people) {
				break
			}
			p := f.people[idx]
			x, y := space.Min.X+(i%2)*(tw+gap), space.Min.Y+(i/2)*(thh+gap)
			b := image.Rect(x, y, x+tw, y+thh)
			fill := lerp(pal.card, pal.text, .08)
			r.roundFill(b, float64(r.s(16)), fill, fill)
			side := min(b.Dy()*2/5, r.s(64))
			avatar := image.Rect(b.Min.X+r.s(14), b.Min.Y+(b.Dy()-side)/2, b.Min.X+r.s(14)+side, b.Min.Y+(b.Dy()+side)/2)
			hue := libHue(p.ID)
			switch p.Color {
			case "blue":
				hue = color.RGBA{55, 112, 190, 255}
			case "green":
				hue = color.RGBA{36, 132, 88, 255}
			case "purple":
				hue = color.RGBA{120, 73, 170, 255}
			case "orange":
				hue = color.RGBA{172, 91, 36, 255}
			case "pink":
				hue = color.RGBA{174, 65, 112, 255}
			}
			r.roundFill(avatar, float64(side)/2, hue, hue)
			r.mdiIconIn("account", avatar, 32, color.RGBA{255, 255, 255, 255})
			xText := avatar.Max.X + r.s(12)
			name := r.fit(fc.labelBold, p.Name, b.Max.X-xText-r.s(12))
			r.text(fc.labelBold, name, xText, b.Min.Y+b.Dy()/2+r.s(10), pal.text)
			zones = append(zones, mediaZone{r: b, kind: libPartPerson, index: idx})
		}
	}
	msg := f.problem
	if len(f.people) == 0 {
		msg = familyWord("setup")
	}
	if msg != "" {
		r.text(fc.sub, r.fit(fc.sub, msg, footer.Dx()), footer.Min.X, footer.Min.Y+r.s(30), pal.sub)
	} else {
		bw := r.s(112)
		if f.page > 0 {
			btn(image.Rect(footer.Min.X, footer.Min.Y, footer.Min.X+bw, footer.Max.Y), "‹", libPartFamilyPrev, 0, false)
		}
		if (f.page+1)*familyPageSize < len(f.people) {
			btn(image.Rect(footer.Max.X-bw, footer.Min.Y, footer.Max.X, footer.Max.Y), "›", libPartFamilyNext, 0, false)
		}
	}
	r.setLibrary(zones, r.dst.Rect)
	r.setLibraryScroll(0, 0, 0, 0, nil)
}

// familyRequest only acts with the credentials of the sheet receiving the tap.
// A response belonging to a sheet since replaced never changes the new sheet.
func (d *Display) familyRequest(l *librarySheet, fn func(context.Context, musicassistant.Client) error, done func()) {
	if l.family == nil || !familyMatch(l.family) {
		return
	}
	go func() {
		if !familyMatch(l.family) {
			return
		}
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		err := fn(ctx, l.family.client)
		if !familyMatch(l.family) {
			return
		}
		if err != nil {
			d.editLibrary(func(n *librarySheet) {
				if n.opening != l.opening {
					return
				}
				f := *n.family
				f.problem = familyWord(musicassistant.ErrorKind(err))
				n.family = &f
			})
			d.wake()
			return
		}
		if done != nil {
			d.mu.Lock()
			same := d.dashLibrary != nil && d.dashLibrary.opening == l.opening
			d.mu.Unlock()
			if same {
				done()
			}
		}
	}()
}

func (d *Display) familyPlay(l *librarySheet, e musicassistant.Entry, shuffle bool, enqueue string, rest ...musicassistant.Entry) {
	if l.target == "" || e.URI == "" {
		return
	}
	uris := []string{e.URI}
	if enqueue == libEnqueueReplace {
		for _, r := range rest {
			uris = append(uris, r.URI)
		}
	}
	radio := enqueue == libEnqueueRadio
	if radio {
		enqueue = libEnqueueReplace
	}
	d.familyRequest(l, func(ctx context.Context, c musicassistant.Client) error {
		return c.PlayMedia(ctx, l.target, uris, enqueue, shuffle, radio)
	}, func() {
		if enqueue == libEnqueueReplace {
			d.familyLeave(l)
		}
	})
}

func (d *Display) familyLeave(l *librarySheet) {
	d.mu.Lock()
	if d.dashLibrary == nil || d.dashLibrary.opening != l.opening {
		d.mu.Unlock()
		return
	}
	d.dashLibrary = nil
	d.away, d.awayTrack, d.awayStation, d.awayPlaying = false, "", "", false
	d.musicQuiet.reopened(time.Now())
	d.mu.Unlock()
	d.musicPendingStart(true)
	d.closeDashboard()
	d.wake()
}

// familyTab preserves the overview on a profile switch without introducing a
// new index into the existing, translated tab arrays.
func (l *librarySheet) familyTab() int {
	if l.familyHomeOn {
		return libFamilyHome
	}
	return l.tab
}

func fetchFamilyHome(ctx context.Context, c musicassistant.Client) ([]libSection, bool, error) {
	var out []libSection
	var first error
	recent, err := c.RecentlyPlayed(ctx, 12)
	if err == nil {
		out = append(out, libSection{word: libRecent, show: libShowRow, entries: usable(recent)})
	} else {
		first = err
	}
	for _, k := range []struct {
		word      int
		kind, typ string
	}{
		{libFavorites, musicassistant.KindTracks, "track"},
		{libAlbums, musicassistant.KindAlbums, "album"},
		{libPlaylists, musicassistant.KindPlaylists, "playlist"},
	} {
		got, err := c.Favorites(ctx, k.kind, 12)
		if err != nil {
			if first == nil {
				first = err
			}
			continue
		}
		out = append(out, libSection{word: k.word, show: libShowRow, kind: k.typ, entries: usable(got)})
	}
	if len(out) == 0 {
		return nil, false, first
	}
	return out, false, nil
}
