package app

import (
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/netease"
)

// A playlist's three dots hold its batch actions and share links.
func TestPlaylistDetailsMenu(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.profile = &netease.Profile{UserID: 1, Nickname: "nya"}
	pl := &netease.Playlist{
		ID: 42, Name: "热歌榜", TrackCount: 2,
		Tracks: []netease.Track{{ID: 1, Name: "一"}, {ID: 2, Name: "二"}},
	}
	pl.Creator.UserID, pl.Creator.Nickname = 99, "网易云音乐"
	a.playlists[42] = pl
	a.route = route{page: pagePlaylist, id: 42}
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()
	if err := tt.Click("歌单详情"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("批量操作") || !tt.HasText("分享") {
		t.Fatalf("details menu: %q", tt.Texts())
	}
	settle(tt)
	if err := chooseItem(tt, "批量操作"); err != nil {
		t.Fatal(err)
	}
	if !a.batch.on || a.batch.playlist != 42 {
		t.Fatalf("batch did not start: %+v", a.batch)
	}
	a.cancelBatch()
	settle(tt)
	// Beside the dots, with how many shared it.
	if err := chooseItem(tt, "分享"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("复制歌单链接") || !tt.HasText("在浏览器中打开") {
		t.Fatalf("share menu: %q", tt.Texts())
	}
}

// Batch selection happens in the playlist's own rows, starts with none
// chosen, and can choose all or none.
func TestPlaylistBatchInPage(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.profile = &netease.Profile{UserID: 1}
	pl := &netease.Playlist{ID: 42, Name: "热歌榜", TrackCount: 2, Tracks: []netease.Track{{ID: 1, Name: "一"}, {ID: 2, Name: "二"}}}
	pl.Creator.UserID, pl.Creator.Nickname = 99, "网易云音乐"
	a.playlists[42] = pl
	a.route = route{page: pagePlaylist, id: 42}
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()
	if err := tt.Click("歌单详情"); err != nil {
		t.Fatal(err)
	}
	settle(tt)
	if err := chooseItem(tt, "批量操作"); err != nil {
		t.Fatal(err)
	}
	if !a.batch.on || a.batchCount(pl) != 0 {
		t.Fatalf("batch on %v, chosen %d", a.batch.on, a.batchCount(pl))
	}
	if !tt.HasText("全选") {
		t.Fatalf("batch bar texts %q", tt.Texts())
	}
	if err := tt.Click("一"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.batch.selected[1] || a.batchCount(pl) != 1 {
		t.Fatalf("row selection: %+v", a.batch.selected)
	}
	if err := tt.Click("全选"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !a.batchAll(pl) || a.batchCount(pl) != 2 {
		t.Fatalf("select all: chosen %d", a.batchCount(pl))
	}
	if err := tt.Click("取消全选"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.batchCount(pl) != 0 {
		t.Fatalf("clear all: chosen %d", a.batchCount(pl))
	}
	if err := tt.Click("取消"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.batch.on {
		t.Fatal("batch stayed on")
	}
}

// A Shift-click chooses every song from the one last clicked to it, either
// way up the list, and takes the state of the first: from a song unchosen it
// unchooses them.
func TestPlaylistBatchShiftRange(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.profile = &netease.Profile{UserID: 1}
	names := []string{"一", "二", "三", "四", "五", "六"}
	pl := &netease.Playlist{ID: 42, Name: "热歌榜", TrackCount: len(names)}
	for i, n := range names {
		pl.Tracks = append(pl.Tracks, netease.Track{ID: int64(i + 1), Name: n})
	}
	pl.Creator.UserID = 99
	a.playlists[42] = pl
	a.route = route{page: pagePlaylist, id: 42}
	tt := ui.NewTester(a.view, 1200, 900)
	tt.Frame()
	a.startBatch(pl)
	settle(tt)
	click := func(mods ui.Modifiers, name string) {
		t.Helper()
		if err := tt.ClickWith(mods, name); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
	}
	chosen := func() string {
		var s string
		for _, tr := range pl.Tracks {
			if a.batch.selected[tr.ID] {
				s += tr.Name
			}
		}
		return s
	}
	click(0, "二")
	click(ui.Shift, "五")
	if got := chosen(); got != "二三四五" {
		t.Fatalf("shift down: chosen %q", got)
	}
	// The anchor stays: a second Shift-click above it chooses from it up.
	click(ui.Shift, "一")
	if got := chosen(); got != "一二三四五" {
		t.Fatalf("shift up: chosen %q", got)
	}
	// From a song unchosen, the range is unchosen.
	click(0, "三")
	click(ui.Shift, "四")
	if got := chosen(); got != "一二五" {
		t.Fatalf("shift unchoose: chosen %q", got)
	}
	// Without an anchor, Shift-click chooses the song alone.
	a.cancelBatch()
	a.startBatch(pl)
	settle(tt)
	click(ui.Shift, "六")
	if got := chosen(); got != "六" {
		t.Fatalf("shift without anchor: chosen %q", got)
	}
}

// A batch like sends one request per unliked song and fills their hearts:
// a downloaded one too, NetEase's song still (1.3.10); a file of the
// listener's own, which NetEase knows nothing of, not.
func TestPlaylistBatchLikes(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.profile = &netease.Profile{UserID: 1}
	a.liked = map[int64]bool{1: true}
	oldPause, oldLike := batchLikePause, likeSong
	batchLikePause = 0
	calls := make(chan int64, 4)
	likeSong = func(id int64, like bool) error { calls <- id; return nil }
	defer func() {
		batchLikePause, likeSong = oldPause, oldLike
	}()
	a.likeAll([]netease.Track{{ID: 1}, {ID: 2}, {ID: 2}, {ID: 3}, {ID: 4, LocalPath: `C:\4.mp3`}, {ID: -5, LocalPath: `C:\5.mp3`}})
	got := make([]int64, 0, 3)
	for len(got) < 3 {
		select {
		case id := <-calls:
			got = append(got, id)
		case <-time.After(time.Second):
			t.Fatalf("liked %v, want 2, 3 and 4", got)
		}
	}
	if got[0] != 2 || got[1] != 3 || got[2] != 4 {
		t.Fatalf("liked %v, want 2, 3 and 4", got)
	}
	select {
	case id := <-calls:
		t.Fatalf("liked %d too", id)
	case <-time.After(50 * time.Millisecond):
	}
	if !a.liked[2] || !a.liked[3] || !a.liked[4] || a.liked[-5] {
		t.Fatalf("liked map %v", a.liked)
	}
}

// The liked songs page has the details button, and its batch bar can unlike.
func TestLikedPlaylistBatch(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.profile = &netease.Profile{UserID: 1}
	pl := &netease.Playlist{ID: 99, Name: "我喜欢的音乐", SpecialType: 5, TrackCount: 2,
		Tracks: []netease.Track{{ID: 1, Name: "一"}, {ID: 2, Name: "二"}}}
	pl.Creator.UserID = 1
	a.playlists[99] = pl
	a.liked = map[int64]bool{1: true, 2: true}
	a.route = route{page: pagePlaylist, id: 99}
	tt := ui.NewTester(a.view, 1200, 800)
	tt.Frame()
	if err := tt.Click("歌单详情"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	settle(tt)
	if err := chooseItem(tt, "批量操作"); err != nil {
		t.Fatal(err)
	}
	if !a.batch.on {
		t.Fatal("liked songs did not enter batch")
	}
	if !tt.HasText("取消喜欢") {
		t.Fatalf("batch bar %q", tt.Texts())
	}
	a.cancelBatch()
}

// A batch unlike sends one request per liked song and clears their hearts.
func TestPlaylistBatchUnlike(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.profile = &netease.Profile{UserID: 1}
	a.liked = map[int64]bool{1: true, 2: true}
	oldPause, oldLike := batchLikePause, likeSong
	batchLikePause = 0
	calls := make(chan bool, 2)
	likeSong = func(id int64, like bool) error { calls <- like; return nil }
	defer func() { batchLikePause, likeSong = oldPause, oldLike }()
	a.unlikeAll([]netease.Track{{ID: 1}, {ID: 2}, {ID: 3}})
	for i := 0; i < 2; i++ {
		select {
		case like := <-calls:
			if like {
				t.Fatal("unlike sent a like")
			}
		case <-time.After(time.Second):
			t.Fatal("unlike did not run")
		}
	}
	if a.liked[1] || a.liked[2] || a.liked[3] {
		t.Fatalf("liked map %v", a.liked)
	}
}

// With NM_FRAMES set, saves a playlist while its songs are being chosen.
func TestPlaylistBatchFrames(t *testing.T) {
	dir := os.Getenv("NM_FRAMES")
	if dir == "" {
		t.Skip("set NM_FRAMES to a directory to save frames")
	}
	a := newTestApp()
	a.settings = defaultSettings()
	a.profile = &netease.Profile{UserID: 1}
	pl := &netease.Playlist{ID: 42, Name: "热歌榜", TrackCount: 3, Tracks: []netease.Track{
		{ID: 1, Name: "Hong Kong", Artists: []netease.Artist{{Name: "The Weeknd"}}, Album: netease.Album{Name: "Hong Kong"}, Duration: 217000},
		{ID: 2, Name: "我不难过", Artists: []netease.Artist{{Name: "孙燕姿"}}, Album: netease.Album{Name: "未完成"}, Duration: 320000},
		{ID: 3, Name: "明知故犯", Artists: []netease.Artist{{Name: "Max李玄"}}, Album: netease.Album{Name: "失温"}, Duration: 166000},
	}}
	pl.Creator.UserID, pl.Creator.Nickname = 99, "网易云音乐"
	a.playlists[42] = pl
	a.open(route{page: pagePlaylist, id: 42})
	a.startBatch(pl)
	a.batch.selected[2] = true
	for _, dark := range []bool{false, true} {
		for _, width := range []int{1180, 880} {
			tt := ui.NewTester(a.view, width, 780)
			tt.SetDark(dark)
			tt.Advance(500 * time.Millisecond)
			tt.Frame()
			appearance := "light"
			if dark {
				appearance = "dark"
			}
			f, err := os.Create(filepath.Join(dir, fmt.Sprintf("batch-%s-%d.png", appearance, width)))
			if err != nil {
				t.Fatal(err)
			}
			if err := png.Encode(f, tt.Image()); err != nil {
				f.Close()
				t.Fatal(err)
			}
			f.Close()
		}
	}
}
