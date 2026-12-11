package app

import (
	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/netease"
)

// listsPage shows what a group of the sidebar holds — the playlists the
// listener made, those they saved, and the albums they saved — as cards in
// the page itself, rather than unfolded over the sidebar.
func (a *app) listsPage(c *ui.Context) {
	var (
		title, sub string
		lists      []netease.Playlist
		albums     []netease.AlbumProfile
		empty      string
	)
	switch a.route.page {
	case pageMyLists:
		title, sub, empty = "我的歌单", "自己建的", "还没有建过歌单"
		lists = a.mine
	case pageSavedLists:
		title, sub, empty = "收藏的歌单", "从别处收下的", "还没有收藏歌单"
		lists = a.saved
	default:
		title, sub, empty = "我的专辑", "收下的专辑", "还没有收藏专辑"
		albums = a.myAlbums
	}
	a.scrollPage(c, func() {
		a.heading(c, title, sub)
		if a.route.page == pageAlbumShelf {
			if len(albums) == 0 {
				a.empty(c, empty)
				return
			}
			a.albumGrid(c, albums)
			return
		}
		if len(lists) == 0 {
			a.empty(c, empty)
			return
		}
		ui.Grid(c).Columns(a.columns(c, 168)).GapX(20).GapY(28).Children(func() {
			for i := range lists {
				a.playlistCard(c.Key(lists[i].ID), &lists[i])
			}
		})
	})
}
