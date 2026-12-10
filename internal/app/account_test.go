package app

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/netease"
)

func fakeSubscriptions(t *testing.T) chan struct{} {
	asked := make(chan struct{}, 8)
	ars := followedArtists
	t.Cleanup(func() { followedArtists = ars })
	followedArtists = func() ([]netease.ArtistProfile, error) { asked <- struct{}{}; return nil, nil }
	return asked
}

// ownPageApp is signed in as user 9, whose page has playlists and the artists
// they follow, as someone else's page would.
func ownPageApp() *app {
	a := newTestApp()
	a.settings = defaultSettings()
	a.profile = &netease.Profile{UserID: 9, Nickname: "听歌的人"}
	user := netease.User{UserID: 9, Nickname: "听歌的人", Signature: "在音乐里，寻找同路的人。", Follows: 12, Followeds: 24}
	a.users[9] = &userData{
		user:         &user,
		playlists:    []netease.Playlist{{ID: 30, Name: "通勤路上", TrackCount: 40}},
		artists:      []netease.ArtistProfile{{Artist: netease.Artist{ID: 7, Name: "MyGO!!!!!"}}, {Artist: netease.Artist{ID: 10, Name: "Ave Mujica"}}},
		artistsShown: true,
	}
	return a
}

// Someone else's page doesn't ask for what the listener follows, nor shows
// it.
func TestOthersPageHidesFollows(t *testing.T) {
	asked := fakeSubscriptions(t)
	a := ownPageApp()
	a.profile = &netease.Profile{UserID: 1}
	a.open(route{page: pageUser, id: 9})
	tt := ui.NewTester(a.view, 1200, 1200)
	tt.Frame()
	if len(asked) > 0 {
		t.Fatal("asked for what the listener follows")
	}
	if err := tt.Click("Ave Mujica"); err == nil {
		t.Fatal("the listener's artists showed on someone else's page")
	}
}
