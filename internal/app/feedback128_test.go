package app

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/lyrics"
	"netease-music-mygo/internal/netease"
)

// Credits leave the lyrics shown once hidden, and come back when shown.
func TestShownLyricsHideCredits(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	lines := []lyrics.Line{
		{At: 0, Text: "作词 : 林夕"},
		{At: time.Second, Text: "作曲：陈小霞"},
		{At: 5 * time.Second, Text: "第一句"},
		{At: 9 * time.Second, Text: "制作人: 某某"},
		{At: 12 * time.Second, Text: "第二句"},
	}
	a.pl.SetLyrics(lines)
	if got, _ := a.shownLyrics(); len(got) != 5 {
		t.Fatalf("credits hidden by default: %d lines", len(got))
	}
	a.settings.HideCredits = true
	got, _ := a.shownLyrics()
	if len(got) != 2 || got[0].Text != "第一句" || got[1].Text != "第二句" {
		t.Fatalf("shown %v", got)
	}
	// The same lines are sifted once.
	if again, _ := a.shownLyrics(); &again[0] != &got[0] {
		t.Fatal("sifted again for the same lyrics")
	}
	// Lyrics of credits alone stay.
	a.pl.SetLyrics(lines[:2])
	if got, _ := a.shownLyrics(); len(got) != 2 {
		t.Fatalf("only credits: %d lines", len(got))
	}
}

// Ctrl+= and Ctrl+- zoom the window by tens, within bounds, and Ctrl+0
// zooms it back; the zoom is kept in the settings.
func TestZoomShortcuts(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	tt := ui.NewTester(a.view, 1000, 700)
	tt.Frame()
	tt.Key(ui.Cmd, ui.KeyEqual)
	tt.Frame()
	if a.settings.UIZoom != 1.1 || a.uiZoom() != 1.1 {
		t.Fatalf("zoom %v after Ctrl+=", a.settings.UIZoom)
	}
	for range 20 {
		tt.Key(ui.Cmd, ui.KeyEqual)
	}
	if a.uiZoom() != maxUIZoom {
		t.Fatalf("zoom %v past the most", a.uiZoom())
	}
	for range 30 {
		tt.Key(ui.Cmd, ui.KeyMinus)
	}
	if a.uiZoom() != minUIZoom {
		t.Fatalf("zoom %v past the least", a.uiZoom())
	}
	tt.Key(ui.Cmd, ui.Key0)
	if a.settings.UIZoom != 0 || a.uiZoom() != 1 {
		t.Fatalf("zoom %v after Ctrl+0", a.settings.UIZoom)
	}
}

// With 整行亮起 on, the line sung in Now Playing lights whole, as one with
// no words; and so does one whose words have no times of their own.
func TestNowPlayingWordsSwitch(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	spread := lyrics.Line{Text: "谁知道这份渴望", Words: []lyrics.Word{{Text: "谁知道"}, {Text: "这份渴望"}}}
	if got := a.npLine(spread); len(got.Words) != 0 || got.Text != spread.Text {
		t.Fatalf("words timed only by line lit word by word: %+v", got)
	}
	l := lyrics.Line{Text: "谁知道这份渴望", Timed: true, Words: []lyrics.Word{{Text: "谁知道"}, {Text: "这份渴望"}}}
	if len(a.npLine(l).Words) != 2 {
		t.Fatal("not word by word by default")
	}
	a.settings.NpWholeLines = true
	if got := a.npLine(l); len(got.Words) != 0 || got.Text != l.Text {
		t.Fatalf("off: %+v", got)
	}
	if len(l.Words) != 2 {
		t.Fatal("the lyrics themselves lost their words")
	}
}

// The login dialog turns to the cookie field and back.
func TestLoginDialogCookieFace(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.login = loginState{open: true, gen: 1}
	tt := ui.NewTester(a.view, 1000, 700)
	tt.Advance(time.Second)
	if err := tt.Click("没有手机 App？使用 Cookie 登录"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !a.login.cookie || !tt.HasText("Cookie 登录") {
		t.Fatal("no cookie face")
	}
	if _, ok := tt.Find("Cookie"); !ok {
		t.Fatal("no cookie field")
	}
	if err := tt.Click("返回扫码登录"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if a.login.cookie || !tt.HasText("扫码登录") {
		t.Fatal("did not go back to the QR code")
	}
}

// The radars have a section of their own on the home page, a row that
// unfolds to all of them, each opening its playlist; 私人雷达 leaves the
// day's playlists above it.
func TestRadarSection(t *testing.T) {
	a := newTestApp()
	accentHome(a)
	a.profile = &netease.Profile{UserID: 1, Nickname: "听众"}
	a.recPlaylists[1] = netease.Playlist{ID: radars[0].id, Name: "私人雷达"}
	a.radar.lists = map[int64]netease.Playlist{radars[0].id: {ID: radars[0].id, Name: "今天从《喵》听起|私人雷达"}}
	// The calendar's page of 私人雷达 names it too.
	a.settings.DeckOff = []string{"radar"}
	tt := ui.NewTester(a.view, 1200, 1500)
	tt.Advance(time.Second)
	if !tt.HasText("今天从《喵》听起") || tt.HasText("韩系私人雷达") {
		t.Fatal("want a row of radars, the day's title under 私人雷达")
	}
	n := 0
	for _, s := range tt.Texts() {
		if s == "私人雷达" {
			n++
		}
	}
	if n != 3 { // the section's title, and its card's label and name
		t.Fatalf("私人雷达 shows %d times", n)
	}
	if err := tt.Click(fmt.Sprintf("展开全部 %d", len(radars))); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !a.radar.open || !tt.HasText("韩系私人雷达") {
		t.Fatal("did not unfold")
	}
	if err := tt.Click("时光雷达"); err != nil {
		t.Fatal(err)
	}
	if a.route.page != pagePlaylist || a.route.id != 5320167908 {
		t.Fatalf("route %+v", a.route)
	}
}

// The daily card and 风格推荐 stand side by side on the row at the head of
// the home page: the style page's songs each play from there, its 换风格
// opens the dialog, and its card opens the songs' page.
func TestHomeCalendar(t *testing.T) {
	a := newTestApp()
	accentHome(a)
	a.profile = &netease.Profile{UserID: 1, Nickname: "听众"}
	// The two cards alone; the rest of the deck is tested elsewhere.
	a.settings.DeckOff = []string{"fm", "radar", "week"}
	var songs []netease.Track
	for i, name := range []string{"Best Part", "Location", "Japanese Denim", "第四首"} {
		songs = append(songs, netease.Track{ID: int64(100 + i), Name: name, Duration: 200000, Artists: []netease.Artist{{Name: "歌手"}}, Album: netease.Album{PicURL: fmt.Sprintf("cover-%d", i+1)}})
	}
	a.style.songs = netease.StyleSongs{Songs: songs, Picked: netease.StyleCategory{ID: 1000, Tags: []netease.StyleTag{{ID: 1, Name: "R&B"}, {ID: 2, Name: "欧美流行"}}}}
	a.style.loaded = true
	a.style.cats = []netease.StyleCategory{{ID: 1000, Name: "曲风"}}
	a.daily = songs
	tt := ui.NewTester(a.view, 1700, 1100)
	tt.Advance(time.Second)
	dir := os.Getenv("NM_FRAMES")
	shot := func(name string) {
		if dir != "" {
			f, _ := os.Create(filepath.Join(dir, name+".png"))
			png.Encode(f, tt.Image())
			f.Close()
		}
	}
	shot("deck-row")
	// Both cards are on the row, the style one beside the daily card.
	if _, ok := tt.Find("每日推荐"); !ok {
		t.Fatal("no daily card")
	}
	if !tt.HasText("R&B · 欧美流行") {
		t.Fatalf("the style card is not beside the daily one")
	}
	// Swiped to the style card, as the listener does.
	swipe := func(tt *ui.Tester) {
		t.Helper()
		tt.Wheel(600, 160, 900, 0)
		tt.Advance(400 * time.Millisecond)
	}
	swipe(tt)
	shot("deck-row-swiped")
	// The dots under the row name its pages, and take the row to one.
	if err := tt.Click("第 2 页"); err != nil {
		t.Fatalf("the dots under the row: %v", err)
	}
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	if r, ok := tt.Find("R&B · 欧美流行"); !ok || r.X > 600 {
		t.Fatalf("the second page after the dots: %v at %.0f", ok, r.X)
	}
	shot("deck-row-dotted")
	if err := tt.Click("第 1 页"); err != nil {
		t.Fatalf("the dots back: %v", err)
	}
	tt.Advance(500 * time.Millisecond)
	tt.Frame()
	if err := tt.Click("Location"); err != nil {
		t.Fatal(err)
	}
	if cur := a.pl.Current(); cur == nil || cur.ID != 101 || len(a.pl.Queue()) != 4 {
		t.Fatalf("playing %v", cur)
	}
	if a.route.page == pageStyle {
		t.Fatal("a song opened the page")
	}
	swipe(tt)
	if err := tt.Click("换风格"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	if !a.style.open || a.route.page == pageStyle {
		t.Fatalf("换风格: open %v, page %v", a.style.open, a.route.page)
	}

	b := newTestApp()
	accentHome(b)
	b.profile, b.style = a.profile, styleState{songs: a.style.songs, loaded: true}
	b.settings.DeckOff = a.settings.DeckOff
	tt = ui.NewTester(b.view, 1200, 1100)
	tt.Advance(time.Second)
	swipe(tt)
	if err := tt.Click("R&B · 欧美流行"); err != nil {
		t.Fatal(err)
	}
	if b.route.page != pageStyle {
		t.Fatal("the page did not open the songs' page")
	}
}

func TestCardPicksToggle(t *testing.T) {
	a := newTestApp()
	accentHome(a)
	a.profile = &netease.Profile{UserID: 1, Nickname: "听众"}
	var songs, day []netease.Track
	for i, name := range []string{"Best Part", "Location", "Japanese Denim", "第四首"} {
		songs = append(songs, netease.Track{ID: int64(100 + i), Name: name, Duration: 200000, Artists: []netease.Artist{{Name: "歌手"}}})
		day = append(day, netease.Track{ID: int64(200 + i), Name: "日" + name, Duration: 200000, Artists: []netease.Artist{{Name: "歌手"}}})
	}
	a.style.songs = netease.StyleSongs{Songs: songs, Picked: netease.StyleCategory{ID: 1000, Tags: []netease.StyleTag{{ID: 1, Name: "R&B"}}}}
	a.style.loaded = true
	a.daily = day
	a.settings.DeckOff = []string{"fm", "radar", "week"}
	tt := ui.NewTester(a.view, 1700, 1100)
	tt.Advance(time.Second)
	toggle := func(play, name string, id int64) {
		t.Helper()
		if err := tt.Click(play + name); err != nil {
			t.Fatal(err)
		}
		tt.Advance(time.Second)
		if cur := a.pl.Current(); cur == nil || cur.ID != id {
			t.Fatalf("%s: playing %v", name, cur)
		}
		was := a.pl.Playing()
		label := play + name
		if was {
			label = "暂停 " + name
		}
		if err := tt.Click(label); err != nil {
			t.Fatal(err)
		}
		tt.Advance(time.Second)
		if cur := a.pl.Current(); cur == nil || cur.ID != id || a.pl.Playing() == was {
			t.Fatalf("%s: clicked again, playing %v %v", name, cur, a.pl.Playing())
		}
	}
	// The rows are named by their songs; both cards are on the row.
	toggle("", "日Best Part", 200)
	// Swiped to the style card, as the listener does.
	tt.Wheel(600, 160, 900, 0)
	tt.Advance(400 * time.Millisecond)
	toggle("", "Location", 101)
	if dir := os.Getenv("NM_FRAMES"); dir != "" {
		r, _ := tt.Find("R&B")
		tt.Move(r.X+40, r.Y+60)
		tt.Advance(300 * time.Millisecond)
		f, _ := os.Create(filepath.Join(dir, "picks.png"))
		png.Encode(f, tt.Image())
		f.Close()
	}
}
