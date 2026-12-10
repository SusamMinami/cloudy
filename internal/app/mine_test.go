package app

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/netease"
)

// madePlaylists are n playlists the listener made, the liked songs first.
func madePlaylists(n int) []netease.Playlist {
	lists := make([]netease.Playlist, n)
	for i := range lists {
		lists[i] = netease.Playlist{ID: int64(100 + i), Name: fmt.Sprintf("歌单 %d", i+1), TrackCount: i}
	}
	lists[0].Name, lists[0].SpecialType = "我喜欢的音乐", 5
	return lists
}

func playlistIDs(lists []netease.Playlist) []int64 {
	var out []int64
	for _, pl := range lists {
		out = append(out, pl.ID)
	}
	return out
}

// mineApp is the listener signed in on their own page, with what NetEase
// would send of it already there.
func mineApp(t *testing.T, made int) *app {
	ars := followedArtists
	t.Cleanup(func() { followedArtists = ars })
	followedArtists = func() ([]netease.ArtistProfile, error) {
		return []netease.ArtistProfile{{Artist: netease.Artist{ID: 7, Name: "Gamma"}}}, nil
	}
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.SideAlwaysOpen = true // the tests draw the sidebar out
	a.profile = &netease.Profile{UserID: 1, Nickname: "nya_owo"}
	a.mine = madePlaylists(made)
	a.saved = []netease.Playlist{{ID: 900, Name: "别人的歌单", TrackCount: 20}}
	a.saved[0].Creator.Nickname = "云音乐"
	a.myAlbums = savedAlbums()
	a.users[1] = &userData{user: &netease.User{UserID: 1, Nickname: "nya_owo"}}
	a.users[1].artists, _ = followedArtists()
	a.users[1].artistsShown = true
	return a
}

// Playlists are found by their name or their creator, in any case, and
// sorted with the liked songs kept first.
func TestFilterAndSortPlaylists(t *testing.T) {
	lists := []netease.Playlist{
		{ID: 1, Name: "我喜欢的音乐", SpecialType: 5, TrackCount: 3},
		{ID: 2, Name: "Night Drive", TrackCount: 40},
		{ID: 3, Name: "afternoon", TrackCount: 9},
		{ID: 4, Name: "杂", TrackCount: 12},
	}
	lists[3].Creator.Nickname = "Nightingale"
	if got := playlistIDs(filterPlaylists(lists, mineQuery("  NIGHT "))); !slices.Equal(got, []int64{2, 4}) {
		t.Errorf("searching night found %v", got)
	}
	if got := playlistIDs(filterPlaylists(lists, "")); len(got) != 4 {
		t.Errorf("no search kept %v", got)
	}
	if got := playlistIDs(sortPlaylists(lists, "name")); !slices.Equal(got, []int64{1, 3, 2, 4}) {
		t.Errorf("by name: %v", got)
	}
	if got := playlistIDs(sortPlaylists(lists, "songs")); !slices.Equal(got, []int64{1, 2, 4, 3}) {
		t.Errorf("by songs: %v", got)
	}
	if got := playlistIDs(sortPlaylists(lists, "")); !slices.Equal(got, []int64{1, 2, 3, 4}) {
		t.Errorf("NetEase's order: %v", got)
	}
}

// Searched, the albums of an artist found come first, then those found by
// their own name, each once.
func TestFilterAlbums(t *testing.T) {
	albums := []netease.AlbumProfile{
		{Album: netease.Album{ID: 1, Name: "Go Go"}, Artists: []netease.Artist{{Name: "Other"}}},
		{Album: netease.Album{ID: 2, Name: "Blue"}, Artists: []netease.Artist{{Name: "MyGO!!!!!"}}},
		{Album: netease.Album{ID: 3, Name: "Go"}, Artists: []netease.Artist{{Name: "Guest"}, {Name: "MyGO!!!!!"}}},
		{Album: netease.Album{ID: 4, Name: "Red"}, Artists: []netease.Artist{{Name: "Ave Mujica"}}},
	}
	var ids []int64
	for _, al := range filterAlbums(albums, mineQuery("go")) {
		ids = append(ids, al.ID)
	}
	if !slices.Equal(ids, []int64{2, 3, 1}) {
		t.Errorf("searching go found %v", ids)
	}
	if len(filterAlbums(albums, "")) != 4 {
		t.Error("no search left albums out")
	}
}

// Artists are found by a name they go by too.
func TestFilterArtists(t *testing.T) {
	artists := []netease.ArtistProfile{
		{Artist: netease.Artist{ID: 1, Name: "長崎そよ"}, Alias: []string{"Soyo"}},
		{Artist: netease.Artist{ID: 2, Name: "Other"}},
	}
	if got := filterArtists(artists, mineQuery("soyo")); len(got) != 1 || got[0].ID != 1 {
		t.Errorf("searching soyo found %+v", got)
	}
}

// The sidebar lists the first few of a group, with a row to the listener's
// page narrowed to that kind; set to, it lists them all.
func TestSidebarListsTheFirstFew(t *testing.T) {
	a := mineApp(t, 12)
	tt := ui.NewTester(a.view, 1280, 820)
	tt.Frame()
	if !tt.HasText(fmt.Sprintf("歌单 %d", sidebarShown)) || tt.HasText(fmt.Sprintf("歌单 %d", sidebarShown+1)) {
		t.Fatalf("the sidebar does not list just the first %d", sidebarShown)
	}
	if err := tt.Click("向下展开 12 个"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	tt.Frame()
	tt.Frame()
	if !tt.HasText("歌单 12") || !tt.HasText("收起") {
		t.Error("switching back to all does not keep the playlists opened")
	}

	b := mineApp(t, 12)
	b.settings.SidebarAll = true
	bt := ui.NewTester(b.view, 1280, 820)
	bt.Frame()
	if !bt.HasText("歌单 12") {
		t.Error("set to list them all, the sidebar still cuts the list short")
	}
}
