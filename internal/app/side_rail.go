package app

import (
	"time"

	"github.com/egoist/mygo/ui"
)

// The sidebar is a rail of icons until the pointer comes over it, then a
// panel over the page: the page keeps the rail's width, so nothing reflows
// as it opens, and it goes as the pointer leaves it.
const (
	sideRailWidth = 58
	// sideOpenDelay is how long the pointer rests on the rail before the
	// panel comes out, so that passing over it on the way somewhere else
	// does not open one over the page.
	sideOpenDelay = 220 * time.Millisecond
)

// sideRailed reports whether the sidebar shows as a rail at all.
func (a *app) sideRailed() bool { return !a.settings.SideAlwaysOpen }

// sideSpan is how much of the window's width the page gives up to the
// sidebar, which is the rail's while it opens and closes over the page.
func (a *app) sideSpan(w float32) float32 {
	if !a.sideRailed() {
		return a.sideWidth(w)
	}
	return sideRailWidth
}

// sideKOut is how far the rail's panel is out: the whole way on a sidebar
// that is always out, else in as the pointer comes over the rail and out
// once it has left it and kept away for sideRailKeep.
func (a *app) sideKOut(c *ui.Context, rail ui.Element) float32 {
	if !a.sideRailed() {
		return 1
	}
	// Only the icons take the panel out, not the column they sit in: the
	// rail is mostly air, and the pointer crossing it on its way to the
	// page should not open anything. Once out, the panel keeps itself out
	// while the pointer is over it, which is sideOverlay's to say.
	target := float32(0)
	if a.sideOutHover || a.railHover {
		target = 1
	}
	return rail.AnimateTo("side-rail", target, motionPane)
}

// sideRoute is where a sidebar entry opens.
func sideRoute(id string) route {
	switch id {
	case "fm":
		return route{page: pageFM}
	case "charts":
		return route{page: pageCharts}
	case "recent":
		return route{page: pageRecent}
	}
	return route{page: pageHome}
}

// sideRail draws the icons the sidebar shows while it is closed.
func (a *app) sideRail(c *ui.Context, foreground float32) {
	d := a.side()
	// The pointer over an icon, not the column: the rail is mostly air,
	// and hovering it anywhere would take the panel out for nothing.
	a.railHover = false
	// The rail's rows sit where the sidebar's do when it is out: its
	// search field on the page's line, then the same gap to the list.
	top := (topBar(c) - searchFieldHeight) / 2
	items := ui.Column(c.Key("rail-items")).Fill().Padding(top, 0, 0, 0).Gap(4).AlignItems(ui.Center).Children(func() {
		a.railSearch(c, d.row)
		if a.searched.query != "" {
			a.railItem(c, iconSearch, "搜索结果", a.searched, d.row)
		}
		for _, id := range a.settings.sideOrder() {
			if !a.settings.sideOn(id) {
				continue
			}
			it, ok := sideItemOf(id)
			if !ok {
				continue
			}
			if it.group {
				a.railGroup(c, it, d.row)
				continue
			}
			a.railItem(c, it.icon, it.label, sideRoute(id), d.row)
		}
	})
	items.Opacity(foreground)
}

// railItem is an entry of the rail: its icon, centered, its label on hover.
func (a *app) railItem(c *ui.Context, icon *ui.SVG, label string, r route, height float32) {
	p := a.pal
	selected := a.route.page == r.page && !a.nowPlaying
	b := ui.ButtonBase(c.Key("rail-" + label)).Height(height).Width(sideRailWidth - 12).Radius(8).FocusRing(false).Label(label)
	bg := ui.Transparent
	if b.Hovered() {
		a.railHover = true
	}
	if b.Hovered() && !selected {
		bg = p.hover
	}
	b.Background(b.AnimateColor("bg", bg, motionHover))
	color := p.text
	if selected {
		color = p.accent
	}
	color = b.AnimateColor("ink", color, navMotion(a.motion))
	b.Children(func() {
		ui.Row(c).Fill().AlignItems(ui.Center).Justify(ui.Center).Children(func() {
			ui.Icon(c, icon).Size(navIcon, navIcon).TextColor(color)
		})
	})
	if b.Clicked() {
		a.open(r)
	}
}

// railSearch is the magnifier the rail shows: the panel, out, where the
// field is.
func (a *app) railSearch(c *ui.Context, height float32) {
	p := a.pal
	b := ui.ButtonBase(c.Key("rail-search")).Height(height).Width(sideRailWidth-12).Radius(8).FocusRing(false).Label("搜索").Margin(0, 0, 14, 0)
	bg := ui.Transparent
	if b.Hovered() {
		a.railHover = true
		bg = p.hover
	}
	b.Background(b.AnimateColor("bg", bg, motionHover))
	b.Children(func() {
		ui.Row(c).Fill().AlignItems(ui.Center).Justify(ui.Center).Children(func() {
			ui.Icon(c, iconSearch).Size(navIcon, navIcon).TextColor(p.text)
		})
	})
	if b.Clicked() {
		a.focusSearch = true
	}
}

// railGroup is a group of playlists in the rail: its icon opens the page
// that holds the group, rather than unfolding it over the sidebar.
func (a *app) railGroup(c *ui.Context, it sideItem, height float32) {
	p := a.pal
	b := ui.ButtonBase(c.Key("rail-" + it.label)).Height(height).Width(sideRailWidth - 12).Radius(8).FocusRing(false).Label(it.label)
	bg := ui.Transparent
	if b.Hovered() {
		a.railHover = true
		bg = p.hover
	}
	b.Background(b.AnimateColor("bg", bg, motionHover))
	b.Children(func() {
		ui.Row(c).Fill().AlignItems(ui.Center).Justify(ui.Center).Children(func() {
			ui.Icon(c, it.icon).Size(navIcon, navIcon).TextColor(p.text)
		})
	})
	// Its playlists show in the page, laid out beside the rail.
	if b.Clicked() {
		switch it.id {
		case "mine":
			a.open(route{page: pageMyLists})
		case "saved":
			a.open(route{page: pageSavedLists})
		case "albums":
			a.open(route{page: pageAlbumShelf})
		}
	}
}

// sideOverlay draws the sidebar out over the page, above its foot. The zone
// it lies in is the rail's width while it is closed and the panel's as soon
// as it is out, so the pointer over either keeps it out: one over the panel
// is past the rail's own column, and a zone the width of the rail would let
// go of it there.
func (a *app) sideOverlay(c *ui.Context, foreground, winW, k float32) {
	if !a.sideRailed() {
		return
	}
	// Closed, it paints nothing at all: a zone over the rail, however faint,
	// takes the pointer from the icons, and nothing would open it then.
	if k <= 0.02 {
		a.sideOutHover = false
		return
	}
	w := a.sideWidth(winW)
	p := a.pal
	// A wash of nothing, so the zone paints and takes the pointer: a box
	// that paints nothing is no place for one.
	span := float32(sideRailWidth)
	if k > 0.01 {
		// Out, the panel is the pointer's over its whole width, however far
		// the slide has come: moving along it must not outrun the zone.
		span = w
	}
	zone := ui.Box(c.Key("side-out")).Absolute().Left(0).Top(0).Bottom(playerBarHeight).
		Width(span).
		Background(ui.RGBA(0, 0, 0, 0.002))
	zone.Children(func() {
		// The panel keeps the rail's place, so its icons sit where the rail's
		// do and only the names come in: no icon shows twice as it opens.
		panel := ui.Box(c.Key("side-panel")).Absolute().Left(0).Top(0).Bottom(0).Width(w).
			Opacity(foreground * k)
		// Its shadow comes with it, on the same curve, rather than
		// appearing at one frame and staying.
		if k > 0.01 {
			panel.Shadow(12, 0, 28, -8, ui.RGBA(0, 0, 0, 0.28*float32(k)))
		}
		// Its foot goes clear, so the last of the list fades into the page
		// instead of ending on a hard edge under the player bar; the rows
		// up top keep the pane's own fill under them.
		fill, alpha := a.sidebarColor(), float32(0.9)
		if a.settings.mainGlass() || a.settings.sidebarGlass() {
			fill, alpha = p.bg, 0.62
			// The panel is cut from the page's own glass: the color the
			// cover casts on the page, at the page's weight, so the two
			// read as one material rather than a panel over a page.
			if g := a.pageGlass.shown; g != nil {
				fill = p.bg.Mix(a.pageInk(g.tint), 0.28)
			}
		}
		shown := min(1, k*1.2)
		panel.LinearGradient(ui.LinearGradient{
			From: fill.Alpha(alpha * shown), To: fill.Alpha(0),
			Angle: 180, Start: 0.74, End: 1,
		})
		panel.Children(func() {
			if k > 0.01 {
				a.sidebar(c, foreground)
			}
			a.sidebarResizer(c, winW)
		})
	})
	// Only while it is out does the panel's own hover hold it: closed, the
	// zone is the rail's air, and the pointer crossing it should not open
	// anything.
	a.sideOutHover = k > 0.02 && zone.Hovered()
}
