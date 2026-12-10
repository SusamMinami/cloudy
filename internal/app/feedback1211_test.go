package app

import (
	"fmt"
	"path/filepath"
	"slices"
	"testing"

	"netease-music-mygo/internal/netease"
)

// Under the cover background the page is translucent: the floating bars'
// glass takes what shows through as translucent, not as black.
func TestFloatGlassUnderCoverBackground(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	if !a.floatGlass(false).translucent {
		t.Error("the bar's glass reads the cover background as opaque")
	}
	a.settings.SidebarGlass, a.settings.MainGlass = false, false
	if a.floatGlass(false).translucent {
		t.Error("over the plain page, the bar's glass is translucent")
	}
}

// A long menu, as of many playlists, keeps in the window and scrolls.
func TestLongMenuKeepsInWindow(t *testing.T) {
	group := make([]menuAction, 60)
	m := paneMenu{groups: [][]menuAction{group}}
	if h := m.height(700); h > 700-16 {
		t.Errorf("a menu of 60 rows is %v tall in a window of 700", h)
	}
	short := paneMenu{groups: [][]menuAction{group[:3]}}
	if h := short.height(700); h != 12+3*menuRowHeight {
		t.Errorf("a short menu is %v tall", h)
	}
}

// Sorted by album, an album's songs keep together, and songs of none come
// last.
func TestSortByAlbum(t *testing.T) {
	song := func(name, album, artist string) netease.Track {
		return netease.Track{Name: name, Album: netease.Album{Name: album}, Artists: []netease.Artist{{Name: artist}}}
	}
	songs := []netease.Track{song("c", "B", "x"), song("z", "", "x"), song("a", "A", "y"), song("b", "B", "x"), song("d", "A", "x")}
	slices.SortStableFunc(songs, byAlbum)
	var got []string
	for _, s := range songs {
		got = append(got, s.Name)
	}
	if want := []string{"d", "a", "b", "c", "z"}; !slices.Equal(got, want) {
		t.Errorf("sorted %v, want %v", got, want)
	}
	if plSorts[4] != "按专辑" {
		t.Errorf("sorts %v", plSorts)
	}
}

// Signing out asks first.
func TestSignOutAsks(t *testing.T) {
	a := newTestApp()
	a.profile = &netease.Profile{UserID: 1, Nickname: "n"}
	a.askSignOut()
	if !a.signingOut || a.profile == nil {
		t.Fatal("signed out without asking")
	}
}

// The cache goes in a folder of its own inside the one chosen, which is
// never itself emptied of songs.
func TestCacheFolderOfItsOwn(t *testing.T) {
	dir := t.TempDir()
	if got := songCacheDir(dir); got != filepath.Join(dir, cacheFolderName) {
		t.Errorf("cache in %q", got)
	}
}

// Sorted by album, each album has a title over its songs, and the songs'
// rows are after them.
func TestAlbumGroups(t *testing.T) {
	song := func(name, album string, id int64, artist string) netease.Track {
		return netease.Track{Name: name, Album: netease.Album{Name: album, ID: id}, Artists: []netease.Artist{{Name: artist}}, Duration: 60000}
	}
	songs := []netease.Track{song("1", "X", 5, "p"), song("2", "X", 5, "q"), song("3", "X", 0, "r"), song("4", "Y", 0, "r")}
	slices.SortStableFunc(songs, byAlbum)
	g := albumGroups(songs)
	if len(g) != 3 || g[0].n+g[1].n != 3 || g[2].name != "Y" {
		t.Fatalf("groups %+v", g)
	}
	if g[1].id == 5 && g[1].artist != "多位歌手" || g[0].id == 5 && g[0].artist != "多位歌手" {
		t.Errorf("an album of two artists says %+v", g)
	}
}

// An album chosen in the album index opens, all the list shows; 全部专辑 shows
// them all again.
func TestAlbumChosenInIndex(t *testing.T) {
	var c0 = timeZero
	a := newTestApp()
	a.route = route{page: pageRecent}
	song := func(name, album string) netease.Track {
		return netease.Track{Name: name, Album: netease.Album{Name: album}, Artists: []netease.Artist{{Name: "r"}}}
	}
	tracks := []netease.Track{song("1", "X"), song("2", "Y"), song("3", "X")}
	a.listShown(tracks)
	v := &a.plView
	v.sort = sortAlbum
	if got := a.listShown(tracks); len(got) != 3 || len(v.all) != 2 {
		t.Fatalf("%d songs, %d albums", len(got), len(v.all))
	}
	a.chooseAlbum(v, v.all[0].key)
	a.albumMoved(c0) // as the next frame does
	got := a.listShown(tracks)
	if len(got) != 2 || got[0].Album.Name != "X" || len(v.groups) != 1 || v.groups[0].start != 0 || len(v.all) != 2 {
		t.Fatalf("kept to X: %d songs, groups %+v", len(got), v.groups)
	}
	a.chooseAlbum(v, "")
	a.albumMoved(c0)
	if got := a.listShown(tracks); len(got) != 3 {
		t.Fatalf("all again: %d", len(got))
	}
}

// A long list in a menu, as of playlists, has a search, which keeps what
// it finds.
func TestMenuSearch(t *testing.T) {
	var lists []menuAction
	for i := range 12 {
		lists = append(lists, menuAction{label: fmt.Sprint("list ", i), title: fmt.Sprintf("歌单%d", i)})
	}
	m := paneMenu{groups: [][]menuAction{{{label: "新建歌单…"}}, lists}}
	if !m.searchable() {
		t.Fatal("13 rows and no search")
	}
	if got := matching(m.groups, "歌单1"); len(got) != 1 || len(got[0]) != 3 {
		t.Fatalf("found %v", got)
	}
	if (&paneMenu{groups: [][]menuAction{lists[:3]}}).searchable() {
		t.Error("3 rows have a search")
	}
}

// Sorted by artist, each artist has a title over their songs.
func TestArtistGroups(t *testing.T) {
	a := newTestApp()
	a.route = route{page: pageRecent}
	song := func(name, artist, album string) netease.Track {
		return netease.Track{Name: name, Album: netease.Album{Name: album}, Artists: []netease.Artist{{Name: artist}}}
	}
	tracks := []netease.Track{song("1", "B", "x"), song("2", "A", "y"), song("3", "B", "z")}
	a.listShown(tracks)
	a.plView.sort = sortArtist
	a.listShown(tracks)
	g := a.plView.groups
	if len(g) != 2 || g[0].name != "A" || g[1].n != 2 || g[1].artist != "2 张专辑" {
		t.Fatalf("groups %+v", g)
	}
}
