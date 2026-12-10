package app

import (
	"testing"

	"netease-music-mygo/internal/netease"
)

// The badge under the progress names what plays as the file is, not only
// as NetEase's level says: its "lossless" 24-bit or 96 kHz is Hi-Res.
func TestQualityTier(t *testing.T) {
	for _, tc := range []struct {
		level      string
		rate, bits int
		want       string
	}{
		{"exhigh", 44100, 0, ""},
		{"lossless", 0, 0, ""}, // not decoded yet
		{"lossless", 44100, 16, "无损"},
		{"lossless", 48000, 16, "无损"},
		{"lossless", 44100, 24, "Hi-Res"},
		{"lossless", 96000, 24, "Hi-Res"},
		{"hires", 0, 0, "Hi-Res"},
		{"hires", 44100, 16, "Hi-Res"},
		{"jymaster", 44100, 16, "超清母带"},
		{"hires", 2822400, 1, "Hi-Res"}, // DSD
	} {
		got, ink := qualityTier(&netease.Stream{Level: tc.level}, tc.rate, tc.bits)
		if got != tc.want {
			t.Errorf("%s %d Hz %d bit: %q, want %q", tc.level, tc.rate, tc.bits, got, tc.want)
		}
		if got != "" && ink.A == 0 {
			t.Errorf("%s: no color", got)
		}
	}
	if got, _ := qualityTier(nil, 44100, 16); got != "" {
		t.Errorf("no stream: %q", got)
	}
	_, li := qualityTier(&netease.Stream{Level: "lossless"}, 44100, 16)
	_, hi := qualityTier(&netease.Stream{Level: "hires"}, 0, 0)
	_, mi := qualityTier(&netease.Stream{Level: "jymaster"}, 0, 0)
	if li == hi || hi == mi || li == mi {
		t.Error("无损, Hi-Res and 超清母带 share a color")
	}
}

// Back to a playlist searched, it is as left: its search, its sort and
// where it was scrolled; a page not to be gone back to keeps nothing
// (#100).
func TestBackKeepsPlaylistSearch(t *testing.T) {
	a := newTestApp()
	pl := route{page: pagePlaylist, id: 1}
	ar := route{page: pageArtist, id: 42}
	a.route = pl
	a.plView = plView{route: pl, query: "周杰伦", sort: 2}
	a.pageScroll.Y = 120
	a.pushHistory(a.route)
	a.keepPage()
	a.route = ar
	a.plView = plView{route: ar}
	a.restorePage(pl)
	if a.plView.route != pl || a.plView.query != "周杰伦" || a.plView.sort != 2 {
		t.Fatalf("back: %+v, want the search kept", a.plView)
	}
	if a.restoreY != 120 {
		t.Errorf("back: page at %v, want 120", a.restoreY)
	}
	// Gone from the history, its keep goes too.
	a.history = nil
	a.route = ar
	a.keepPage()
	if len(a.keeps) != 1 || a.keeps[0].route != ar {
		t.Errorf("keeps %+v, want only the page open", a.keeps)
	}
	a.plView = plView{}
	a.restorePage(pl)
	if a.plView.query != "" {
		t.Errorf("a page not to go back to kept its search %q", a.plView.query)
	}
}

// NetEase marks a song, and an album, explicit in a bit of mark; an album
// without its own mark is explicit as a song of it is (#87).
func TestExplicitMark(t *testing.T) {
	if !(&netease.Track{Mark: 17181188096}).Explicit() || (&netease.Track{Mark: 17180139520}).Explicit() {
		t.Error("song mark")
	}
	al := netease.AlbumProfile{Album: netease.Album{Mark: 8192}}
	if al.Explicit() {
		t.Error("clean album explicit")
	}
	al.Songs = []netease.Track{{Mark: 0}, {Mark: 1 << 20}}
	if !al.Explicit() {
		t.Error("album of an explicit song not explicit")
	}
	if !(&netease.AlbumProfile{Album: netease.Album{Mark: 1056768}}).Explicit() {
		t.Error("album mark")
	}
}
