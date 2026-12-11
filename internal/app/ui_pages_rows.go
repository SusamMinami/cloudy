package app

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/netease"
)

// rowList is a list of songs as the pages lay it out: what each row is, the
// columns a row shows, and what tapping one does (ui_pages.go). Its pieces are
// shared by the list itself, the ghost of a song leaving it, and the card a
// song is dragged by.
type rowList struct {
	a          *app
	tracks     []netease.Track
	groups     []albumGroup
	covers     bool
	header     func(c *ui.Context)
	footer     []func(c *ui.Context)
	items      []int
	batch      bool
	cur        *netease.Track
	pid        int64
	wide       bool
	actsFit    bool
	ordering   bool
	own        *netease.Playlist
	moveRows   bool
	positions  []float32
	rows       int
	lines      int
	cols       int
	grid       bool
	leaving    []*rowLeave
	top        float32
	bottom     float32
	listBottom float32
}

// cells are the columns of a song's row, the at-th of the list, which its card
// shows too as it is dragged.
func (r *rowList) cells(c *ui.Context, row ui.Element, tr *netease.Track, at int, hovered bool) {
	a := r.a
	p := a.pal
	d := &a.songDrag
	playing := r.cur != nil && r.cur.ID == tr.ID
	selected := r.batch && a.batch.selected[tr.ID]
	length, faint := clock(tr.Length()), p.faint
	if d.moving() && tr.ID == d.id && len(d.ids) > 1 {
		// How many its card stands for.
		length, faint = fmt.Sprintf("%d 首", len(d.ids)), p.accent
	}
	ui.Box(c).Width(26).Center().Children(func() {
		if r.ordering && !selected && !hovered {
			ui.Textf(c, "%d", at+1).FontSize(13).FontFeatures("tnum").TextColor(p.faint)
			return
		}
		if r.batch {
			a.batchCheck(c, selected)
			return
		}
		if playing {
			a.nowPlayingBars(c)
			return
		}
		a.indexOrPlay(c, row, at+1, hovered && tr.Playable(), p.text, p.faint)
	})
	if r.covers {
		// The cover keeps its size: a row's art that swells under the pointer
		// reads as a wobble down the list. Pointed at, it only casts a deeper
		// shadow.
		cov := a.trackCover(c, tr, 96, 38, 8)
		if hovered {
			cov.Shadow(0, 8, 18, -4, a.artShade(true))
		} else {
			cov.Shadow(0, 2, 6, -2, a.artShade(false))
		}
	}
	ui.Column(c).Grow(3).Basis(0).MinWidth(0).Gap(3).Children(func() {
		name := p.text
		if playing {
			name = p.accent
		}
		spans := []ui.Span{{Text: tr.Name, Weight: 600, Color: name}}
		if len(tr.Alias) > 0 {
			spans = append(spans, ui.Span{Text: "（" + tr.Alias[0] + "）", Color: p.faint})
		}
		ui.RichText(c, spans...).FontSize(14).SingleLine()
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			if tr.Explicit() {
				explicitBadge(c, p.muted, p.bg, 13)
			}
			if !tr.Playable() {
				ui.Text(c, "VIP").FontSize(9).FontWeight(800).TextColor(p.accent).Padding(0, 4).Radius(3).Border(1, p.accent.Alpha(0.6))
			}
			if r.batch {
				ui.Text(c, tr.ArtistNames()).FontSize(12.5).TextColor(p.muted).SingleLine().Shrink(1).MinWidth(0)
			} else {
				a.artistLinks(c, tr, p.muted, p.text).FontSize(12.5).SingleLine().Shrink(1).MinWidth(0)
			}
			if tr.Reason != "" {
				ui.Text(c, tr.Reason).FontSize(10.5).FontWeight(600).TextColor(p.accent).Padding(1, 6).Radius(999).Background(p.accent.Alpha(0.1)).SingleLine()
			}
		})
	})
	if r.actsFit {
		a.rowActs(c, row, tr, r.pid, hovered || a.rowActsHeld(tr))
	}
	if r.wide {
		// As quiet as the artists under the title, a column of the
		// list rather than a word floating in it; brighter as the row
		// is looked at.
		shade := p.muted.Alpha(0.85)
		if hovered {
			shade = p.text.Alpha(0.85)
		}
		album := ui.RichText(c.Key("album-column")).Grow(2).Basis(0).MinWidth(0).FontSize(12.5).TextColor(shade).SingleLine()
		if a.motion != motionOff {
			// Coming and going as the drawer takes its room.
			album.Transition(ui.ElementTransition{Animation: &motionFade, Colors: true, Enter: &ui.Motion{}, Exit: &ui.Motion{}})
		}
		album.Children(func() {
			if r.batch || tr.Album.ID == 0 {
				ui.Text(c, tr.Album.Name)
			} else {
				a.link(c.Key("album"), tr.Album.Name, shade, p.text, route{page: pageAlbum, id: tr.Album.ID})
			}
		})
	}
	// A liked song's heart shows; the others' as the pointer is on them.
	if !r.batch {
		ui.Box(c).Size(32, 32).Center().Children(func() {
			if a.liked[tr.ID] || hovered {
				a.likeButton(c.Key("like"), tr, 15, p.muted)
			}
		})
	}
	ui.Text(c, length).FontSize(12.5).FontFeatures("tnum").TextColor(faint).Width(44).TextAlign(ui.End)
	if r.ordering {
		songGrip(c, p, hovered || d.moving() && tr.ID == d.id)
	}
}

// rowAt draws the row at i: the header, the albums' titles, the songs, the
// footer under them, and what tapping a row does.
func (r *rowList) rowAt(c *ui.Context, i int) {
	a := r.a
	p := a.pal
	d := &a.songDrag
	if i == 0 {
		// An album opening or closing: the head comes in with the r.rows.
		head := ui.Column(c.Key(listView{album: a.plView.album}))
		a.albumHeadIn(c, head)
		head.Children(func() {
			a.startMark(c)
			r.header(c)
		})
		return
	}
	if i == r.rows-1 {
		defer a.endMark(c)
	}
	if i > len(r.items) {
		r.footer[i-len(r.items)-1](c)
		return
	}
	slot := i - 1
	i = r.items[slot]
	if i < 0 {
		a.albumTitle(c, r.groups[-1-i], -1-i == 0)
		return
	}
	tr := &r.tracks[i]
	playing := r.cur != nil && r.cur.ID == tr.ID
	selected := r.batch && a.batch.selected[tr.ID]
	row := ui.ButtonBase(c.Key(tr.ID)).Height(54).PaddingX(12).Gap(14).Radius(14).AlignItems(ui.Center).FocusRing(false).Label(tr.Name)
	shift := float32(0)
	if r.moveRows {
		shift = a.trackRowShift(row, r.positions[slot], float32(d.part(i)*songRowH))
	}
	if r.own != nil {
		d.noteRow(row, i)
	}
	if !r.batch {
		a.songContext(row, tr, r.pid)
	}
	hovered := row.Hovered() && !d.on
	switch {
	case d.moving():
		row.Cursor(ui.CursorGrabbing)
	case r.ordering:
		row.Cursor(ui.CursorGrab)
	}
	// Its menu open, the row keeps its hover, as on macOS.
	held := hovered || a.menuHeld(row) || a.rowActsHeld(tr)
	a.trackRowBuilt(tr, held)
	bg := ui.Transparent
	switch {
	case selected:
		bg = p.accent.Alpha(0.14)
	case playing:
		bg = p.accent.Alpha(0.09)
	case held:
		bg = p.hover
		if tint, ok := a.rowTint(tr.Album.PicURL); ok {
			bg = tint.Alpha(0.16)
		}
	}
	row.Background(row.AnimateColor("bg", bg, motionHover))
	if playing && !r.batch {
		a.rowGlow(row)
	}
	shown := a.rowIn(c, i)
	if shown < 1 {
		shift += 10 * (1 - shown)
	}
	row.Translate(0, shift)
	if !tr.Playable() {
		shown *= 0.42
	}
	if r.own != nil {
		along := b2f(d.goesAlong(tr.ID))
		if a.motion != motionOff {
			along = row.AnimateTo("along", along, motionHover)
		}
		shown *= 1 - 0.65*along
	}
	if d.on && r.own != nil && tr.ID == d.id {
		// Its card shows it.
		shown = 0
	}
	if shown < 1 {
		row.Opacity(shown)
	}
	a.pressPose(row, 0.99)
	row.Children(func() { r.cells(c, row, tr, i+d.part(i), hovered) })
	if row.Clicked() {
		switch {
		case r.batch:
			a.clickBatch(r.tracks, i, row.ClickModifiers())
		case tr.Playable() && a.route.page == pageSearch:
			// A song searched for joins what plays, after the one
			// playing, rather than the results replacing the queue.
			a.pl.PlayNow(*tr)
		case tr.Playable():
			a.playPicked(a.queueShown(r.tracks, i))
		default:
			// Grey, as it came: it may play now, a membership renewed.
			search := a.route.page == pageSearch
			queue, at := a.queueShown(r.tracks, i)
			a.playGrey(r.tracks, i, func() {
				if search {
					a.pl.PlayNow(r.tracks[i])
				} else {
					queue[at] = r.tracks[i] // as it is now
					a.playPicked(queue, at)
				}
			})
		}
	}
}

// rowListOf sets up the list of songs a page shows: what each row of it is,
// the song each one stands for, and the columns a row has room for.
func (a *app) rowListOf(c *ui.Context, tracks []netease.Track, groups []albumGroup, covers bool, header func(c *ui.Context), footer []func(c *ui.Context)) *rowList {
	r := &rowList{a: a, tracks: tracks, groups: groups, covers: covers, header: header, footer: footer}
	// What each row of the list is, after the header: a song, by where it
	// is in tracks, or the title of an album, as -1 - which.
	items := make([]int, 0, len(tracks)+len(groups))
	a.trackRow = a.trackRow[:0]
	a.groupRow = a.groupRow[:0]
	for g, i := 0, 0; i < len(tracks); i++ {
		if g < len(groups) && groups[g].start == i {
			a.groupRow = append(a.groupRow, len(items)+1)
			items = append(items, -1-g)
			g++
		}
		a.trackRow = append(a.trackRow, len(items)+1)
		items = append(items, i)
	}
	a.shownTracks = tracks
	batch := a.rowsBatchActive()
	cur := a.pl.Current()
	// A song's menu can take it out of the playlist it is listed in.
	var pid int64
	if a.route.page == pagePlaylist {
		pid = a.route.id
	}
	// An album's page has no column of the album its songs are on.
	wide := a.pageWidth(c) > 820 && a.route.page != pageAlbum
	top, bottom := a.insets(c)
	listBottom := bottom
	if batch {
		listBottom += 64
	}
	// Rows out of view are not built, their marks with them: a list
	// scrolled away from its start or end has content under the bars.
	a.underTop, a.underBottom = true, true
	rows := len(items) + 1 + len(footer)
	// Sorted by album, the albums may show as a grid of covers in place of
	// the songs, under the same header (ui_album_grid.go).
	grid := a.albumGridShown() && len(groups) > 1
	a.listOpened(c, items, grid)
	// Songs gone since the frame before leave where they were (track_leave.go).
	leaving := a.trackRowsLeaving(c, tracks, items, grid)
	a.tracksLeaving = len(leaving) > 0
	cols, lines := 1, 0
	if grid {
		cols = a.columns(c, 156)
		a.more.gridCols = cols
		lines = (len(groups) + cols - 1) / cols
		rows = 1 + lines + len(footer)
	}
	// Stable song identities let a row carry its animation to a new slot.
	// Keep the viewport offset while neighboring rows close a removed gap.
	likedRows := !grid && a.route.page == pagePlaylist && a.isLikedPlaylist(a.route.id)
	// Songs of their own playlist are dragged to where they should be.
	own := a.orderable(tracks)
	if grid || len(groups) > 0 {
		own = nil
	}
	a.trackList.Reorder, a.trackList.Fixed, a.trackList.Lift = nil, nil, false
	if own != nil {
		a.trackList.Reorder = func([]int, int) { a.dropSongs(own) }
		a.trackList.Lift = true
		a.trackList.Fixed = func(row int) bool { return row == 0 || row > len(items) }
	}
	d := &a.songDrag
	_, h := c.Size()
	a.followSongDrag(own, h-listBottom)
	r.moveRows = likedRows || own != nil
	if r.moveRows {
		r.positions = a.movingTrackRows(tracks, items, groups, rows)
		// A song dragged away must not take what shows along.
		a.trackList.KeepOffset = likedRows && !d.on && time.Since(d.settleAt) > time.Second
	} else {
		a.trackList.Key = nil
		a.trackList.KeepOffset = false
		a.trackLayout = trackRowLayout{}
	}
	// The columns of a song's row, the at-th, which its card shows too as it
	// is dragged.
	r.ordering = own != nil && a.ordering(own.ID)
	// What can be done with a song, in its row as it is looked at (#245).
	r.actsFit = !batch && !r.ordering && rowActsFit(a.pageWidth(c))
	r.items, r.batch, r.cur, r.pid, r.wide = items, batch, cur, pid, wide
	r.rows, r.lines, r.cols, r.grid = rows, lines, cols, grid
	r.own, r.leaving = own, leaving
	r.top, r.bottom, r.listBottom = top, bottom, listBottom
	return r
}
