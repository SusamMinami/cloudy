package app

import (
	"image"
	"image/color"
	"os"
	"time"

	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/netease"
	"netease-music-mygo/internal/player"
)

// The tests measure the sidebar itself, so it is out in them, not a rail.
func init() { sideRailByDefault = false }

func newTestApp() *app {
	a := &app{
		playlists: map[int64]*netease.Playlist{}, loadingPl: map[int64]bool{}, plErr: map[int64]string{},
		artists: map[int64]*artistData{}, albums: map[int64]*albumData{}, users: map[int64]*userData{},
		searches: map[route]*searchData{},
		lyricAt:  -1, queueAt: -1,
		// The F11 bubble showed long ago, not to count in what tests see.
		fullHintAt: time.Unix(1, 0),
	}
	a.art = newArtCache(func(func()) {})
	albumCounts = func(int64) (netease.Counts, error) { return netease.Counts{}, os.ErrNotExist }
	// No chorus is asked of NetEase.
	songChoruses = func([]int64) (map[int64]netease.Chorus, error) { return nil, os.ErrNotExist }
	a.pl = player.New(func(func()) {})
	a.pl.SetVolume(0.5)
	// The songs played on this computer are none, not the developer's.
	a.recent.loaded = true
	// The system is not asked, as no app runs: starting at login is off,
	// and the outputs are none.
	off := false
	a.loginKnown = &off
	a.outputList.at = time.Now().Add(24 * time.Hour)
	return a
}

// chooseItem clicks through the rows of the menu open, each after the last
// has shown what it opens.
// settle lets what is opening grow out of what opened it, as a menu, to
// where its rows take the pointer.
func settle(tt *ui.Tester) {
	tt.Frame()
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
}

func chooseItem(tt *ui.Tester, path ...string) error {
	for i, label := range path {
		// What the label before opened grows first. The first opens:
		// it goes at once, as on Now Playing, whose controls rest.
		if i > 0 {
			settle(tt)
		} else {
			tt.Frame()
		}
		if err := tt.Click(label); err != nil {
			return err
		}
	}
	tt.Frame()
	return nil
}

// coverTestImage is a small picture for the covers tests show.
func coverTestImage() *image.RGBA {
	im := image.NewRGBA(image.Rect(0, 0, 64, 64))
	for y := range 64 {
		for x := range 64 {
			im.SetRGBA(x, y, color.RGBA{uint8(50 + x*2), uint8(90 + y), uint8(150 + x), 255})
		}
	}
	return im
}

// coverMenuApp is an app playing a song with a cover, for the cover menus.
func coverMenuApp(nowPlaying bool) (*app, *ui.Tester) {
	a := newTestApp()
	a.settings = defaultSettings()
	tr := netease.Track{ID: 7, Name: "雨后的岛屿", Artists: []netease.Artist{{Name: "测试歌手"}}, Album: netease.Album{Name: "海边来信", PicURL: "cover-fixture"}, Duration: 240000}
	for _, key := range []string{"cover-fixture", "cover-fixture#backdrop"} {
		a.art.add(key, &artwork{bmp: ui.NewBitmap(coverTestImage()), tint: ui.RGB(70, 120, 180), used: time.Now(), size: 1})
	}
	a.pl.Cue([]netease.Track{tr})
	a.pl.SetLyrics(nil)
	a.nowPlaying = nowPlaying
	tt := ui.NewTester(a.view, 1180, 780)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Advance(time.Second)
	tt.Frame()
	return a, tt
}
