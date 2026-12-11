package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"netease-music-mygo/internal/netease"
)

func TestScrollEdgesFollowContent(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.SideAlwaysOpen = true // the tests draw the sidebar out
	// A page long enough to scroll: a playlist of songs, not the home page,
	// whose recommendations now show four at a time.
	var tracks []netease.Track
	for i := range 200 {
		tracks = append(tracks, netease.Track{ID: int64(i + 1), Name: "歌", Duration: 200000})
	}
	pl := &netease.Playlist{ID: 1, Name: "长歌单", Tracks: tracks}
	a.playlists[pl.ID] = pl
	a.route = route{page: pagePlaylist, id: pl.ID}
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()
	if a.underTop {
		t.Error("top edge shows before scrolling")
	}
	if !a.underBottom {
		t.Error("no bottom edge over a long page")
	}
	tt.Scroll(800, 400, 0, 100000)
	tt.Advance(time.Second)
	tt.Frame()
	tt.Frame()
	if !a.underTop {
		t.Error("no top edge after scrolling")
	}
	if a.underBottom {
		t.Error("bottom edge shows at the end of the page")
	}
}

func TestShortPageHasNoEdges(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.SideAlwaysOpen = true // the tests draw the sidebar out
	a.featured = []netease.Playlist{{ID: 1, Name: "歌单"}}
	tt := ui.NewTester(a.view, 1200, 1400)
	tt.Frame()
	if a.underTop || a.underBottom {
		t.Errorf("edges on a page that fits: top %v bottom %v", a.underTop, a.underBottom)
	}
}
