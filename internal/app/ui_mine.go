package app

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/netease"
)

// The kinds the page lists, by the keys their opening is kept under.
const (
	mineMade    = "made"
	mineSaved   = "saved"
	mineAlbums  = "albums"
	mineArtists = "artists"
)

// playlistSorts are the orders the page may list playlists in.
var playlistSorts = []struct{ id, label string }{
	{"", "默认顺序"},
	{"name", "按名称"},
	{"songs", "按歌曲数"},
}

// sidebarShown is how many of each group the sidebar lists, unless it is
// set to list all of them.
const sidebarShown = 8

// sideShown is how many of n rows the sidebar lists.
func (a *app) sideShown(n int) int {
	if a.settings.SidebarAll {
		return n
	}
	return min(n, sidebarShown)
}

func (a *app) sideMoreButton(c *ui.Context, key, label, words string, icon *ui.SVG) ui.Element {
	p := a.pal
	b := ui.ButtonBase(c.Key(key)).Height(30).PaddingX(10).Gap(6).Radius(8).AlignItems(ui.Center).FocusRing(false).Label(label)
	color := p.muted
	bg := ui.Transparent
	if b.Hovered() {
		bg = p.hover
		color = p.text
	}
	b.Background(b.AnimateColor("bg", bg, motionHover))
	b.Children(func() {
		ui.Text(c, words).FontSize(12).TextColor(color).Grow(1).MinWidth(0).SingleLine()
		if icon != nil {
			ui.Icon(c, icon).Size(11, 11).TextColor(color).Shrink(0)
		}
	})
	return b
}

// mineQuery is what a search matches, in lower case.
func mineQuery(q string) string {
	return strings.ToLower(strings.TrimSpace(q))
}

// filterPlaylists returns the playlists whose name or creator has q in it.
func filterPlaylists(lists []netease.Playlist, q string) []netease.Playlist {
	if q == "" {
		return lists
	}
	var out []netease.Playlist
	for _, pl := range lists {
		if strings.Contains(strings.ToLower(pl.Name), q) || strings.Contains(strings.ToLower(pl.Creator.Nickname), q) {
			out = append(out, pl)
		}
	}
	return out
}

// sortPlaylists returns the playlists in the order by, the liked songs
// first whatever it is, as NetEase lists them.
func sortPlaylists(lists []netease.Playlist, by string) []netease.Playlist {
	if by == "" {
		return lists
	}
	out := slices.Clone(lists)
	slices.SortStableFunc(out, func(x, y netease.Playlist) int {
		if lx, ly := x.SpecialType == 5, y.SpecialType == 5; lx != ly {
			if lx {
				return -1
			}
			return 1
		}
		if by == "songs" {
			return y.TrackCount - x.TrackCount
		}
		return strings.Compare(strings.ToLower(x.Name), strings.ToLower(y.Name))
	})
	return out
}

// filterAlbums returns the albums q is in: those of an artist it is in
// first, as one searching an artist looks for theirs, then those by their
// own name, each in the order they come.
func filterAlbums(albums []netease.AlbumProfile, q string) []netease.AlbumProfile {
	if q == "" {
		return albums
	}
	var byArtist, byName []netease.AlbumProfile
	for _, al := range albums {
		switch {
		case slices.ContainsFunc(al.Artists, func(ar netease.Artist) bool { return strings.Contains(strings.ToLower(ar.Name), q) }):
			byArtist = append(byArtist, al)
		case strings.Contains(strings.ToLower(al.Name), q):
			byName = append(byName, al)
		}
	}
	return append(byArtist, byName...)
}

// filterArtists returns the artists whose name, or a name they go by, has
// q in it.
func filterArtists(artists []netease.ArtistProfile, q string) []netease.ArtistProfile {
	if q == "" {
		return artists
	}
	var out []netease.ArtistProfile
	for _, ar := range artists {
		names := append([]string{ar.Name, ar.Trans}, ar.Alias...)
		if slices.ContainsFunc(names, func(n string) bool { return n != "" && strings.Contains(strings.ToLower(n), q) }) {
			out = append(out, ar)
		}
	}
	return out
}

// foldGrid lays n things out as grid does, the first row of them, and the
// rest under it while open, opening and closing as the sidebar's groups do.
func (a *app) foldGrid(c *ui.Context, kind string, open bool, n, perRow int, gapY float32, grid func(c *ui.Context) ui.Element, item func(c *ui.Context, i int)) {
	first := min(n, perRow)
	grid(c.Key(kind + "-first")).Children(func() {
		for i := range first {
			item(c, i)
		}
	})
	if n <= first || !open {
		return
	}
	rest := ui.Column(c.Key(kind+"-rest")).Margin(gapY, 0, 0, 0)
	if a.motion > motionOff {
		rest.Transition(ui.ElementTransition{Animation: &motionPane, Enter: &ui.Motion{Collapse: true}, Exit: &ui.Motion{Collapse: true}})
	}
	rest.Children(func() {
		grid(c).Children(func() {
			for i := first; i < n; i++ {
				item(c, i)
			}
		})
	})
}

// playlistOrder is the control of how the page lists playlists.
func (a *app) playlistOrder(c *ui.Context) {
	label := playlistSorts[0].label
	var acts []menuAction
	for _, s := range playlistSorts {
		id := s.id
		if id == a.settings.PlaylistSort {
			label = s.label
		}
		acts = append(acts, menuAction{label: s.label, checked: id == a.settings.PlaylistSort, do: func() {
			a.settings.PlaylistSort = id
			a.changed()
		}})
	}
	a.orderChip(c, label, [][]menuAction{acts})
}

// albumOrder is the control of how the page lists albums, which the
// sidebar keeps to too.
func (a *app) albumOrder(c *ui.Context) {
	label := albumSorts[0].label
	for _, s := range albumSorts {
		if s.id == a.albumSort() {
			label = s.label
		}
	}
	a.orderChip(c, label, a.albumSortMenu())
}

// orderChip is the button of an order, which opens the menu of the others.
func (a *app) orderChip(c *ui.Context, label string, menu [][]menuAction) {
	p := a.pal
	b := ui.ButtonBase(c.Key("order")).Height(28).PaddingX(10).Gap(5).Radius(999).AlignItems(ui.Center).FocusRing(false).Label("排序：" + label)
	color := p.muted
	if b.Hovered() {
		b.Background(p.hover)
		color = p.text
	}
	b.Children(func() {
		ui.Icon(c, iconUpDown).Size(12, 12).TextColor(color)
		ui.Text(c, label).FontSize(12.5).TextColor(color).SingleLine()
	})
	if b.Clicked() {
		a.menuBelow(b, false, menu, nil)
	}
}
