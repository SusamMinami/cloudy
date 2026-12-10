package app

import (
	"errors"
	"fmt"
	"testing"

	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/netease"
)

// socialAlbum shows the page of an album many saved, in a window w wide.
func socialAlbum(w int) (*app, *ui.Tester) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.profile = &netease.Profile{UserID: 1}
	al := &netease.AlbumProfile{Album: netease.Album{ID: 7, Name: "朔望凝待之庭 Where Roads Are Pledged to Cross"}, PublishTime: 1773100800000,
		Artists: []netease.Artist{{ID: 1, Name: "HOYO-MiX"}}, Description: "第二张挪德卡莱篇OST正式上线，专辑分为三张分碟，共收录73首原声音乐。"}
	for i := range 20 {
		al.Songs = append(al.Songs, netease.Track{ID: int64(100 + i), Name: fmt.Sprintf("泊船入梦 %d", i+1), Artists: al.Artists, Duration: 120000})
	}
	a.albums[7] = &albumData{album: al, counts: netease.Counts{Saved: 15381, Shares: 413}}
	a.route = route{page: pageAlbum, id: 7}
	tt := ui.NewTester(a.view, w, 800)
	tt.Frame()
	return a, tt
}

// Saving an album counts the listener in, unsaving it out, and numbers
// asked for before that do not undo it.
func TestAlbumSavedCounted(t *testing.T) {
	a, _ := socialAlbum(1200)
	d := a.albums[7]
	rev := d.countsRev
	a.setAlbumSaved(*d.album, true)
	if d.counts.Saved != 15382 {
		t.Errorf("saved by %d", d.counts.Saved)
	}
	d.countsCame(netease.Counts{Saved: 15381}, rev, nil)
	if d.counts.Saved != 15382 {
		t.Error("numbers from before the save took its place")
	}
	a.setAlbumSaved(*d.album, false)
	a.setAlbumSaved(*d.album, false)
	if d.counts.Saved != 15381 {
		t.Errorf("unsaved: saved by %d", d.counts.Saved)
	}
	d.countsCame(netease.Counts{}, d.countsRev, errors.New("offline"))
	if d.counts.Saved != 15381 {
		t.Error("a failure lost the numbers")
	}
}

// A playlist counts the listener in as they save it, and out again as
// NetEase refuses.
func TestPlaylistSavedCounted(t *testing.T) {
	a := editTestApp()
	pl := &netease.Playlist{ID: 30, SubscribedCount: 41010}
	a.playlists[30] = pl
	at := a.setSaved(*pl, true, 0)
	if pl.SubscribedCount != 41011 {
		t.Errorf("saved by %d", pl.SubscribedCount)
	}
	a.setSaved(*pl, false, max(at, 0))
	a.setSaved(*pl, false, 0)
	if pl.SubscribedCount != 41010 {
		t.Errorf("undone: saved by %d", pl.SubscribedCount)
	}
}

// 分享 on an album's page copies its link, and a private playlist, whose
// link nobody else can open, offers none.
func TestSharePage(t *testing.T) {
	var copied string
	old := copyText
	copyText = func(s string) error { copied = s; return nil }
	defer func() { copyText = old }()
	_, tt := socialAlbum(1200)
	if err := chooseItem(tt, "分享", "复制专辑链接"); err != nil {
		t.Fatal(err)
	}
	if copied != "https://music.163.com/album?id=7" {
		t.Errorf("copied %q", copied)
	}
	a := editTestApp()
	a.playlists[10].Creator.UserID, a.playlists[10].Privacy = a.profile.UserID, privatePlaylist
	tt = ui.NewTester(a.view, 1200, 800)
	tt.Frame()
	if _, ok := tt.Find("分享"); ok {
		t.Error("a private playlist offers its link")
	}
}

// 下载 on an album's page asks first, and queues its songs only once
// confirmed.
func TestAlbumDownloadAsks(t *testing.T) {
	a, tt := socialAlbum(1200)
	if err := tt.Click("下载"); err != nil {
		t.Fatal(err)
	}
	settle(tt)
	if !a.dl.confirm.open || a.dl.queue.running != nil {
		t.Fatalf("asked %v, job %+v", a.dl.confirm.open, a.dl.queue.running)
	}
	if err := tt.Click("取消"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.dl.confirm.open || a.dl.queue.running != nil || len(a.dl.queue.waiting) != 0 {
		t.Error("cancelling downloaded")
	}
}
