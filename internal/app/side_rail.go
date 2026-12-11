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
	// sideRailKeep is how long a panel stays out after the pointer leaves it,
	// enough to come back from a control at its edge.
	sideRailKeep = 380 * time.Millisecond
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
func (a *app) sideKOut(c *ui.Context, rail ui.Element, open bool) float32 {
	if !a.sideRailed() {
		return 1
	}
	// The pointer over the panel keeps it out, as one over the rail brings
	// it there: the panel lies beyond the rail's own column, so its hover
	// is the rail's, one frame behind.
	want := open || a.sideOutHover || c.Now().Before(a.sideForce)
	if !want && !a.sideLeft.IsZero() {
		want = c.Now().Sub(a.sideLeft) < sideRailKeep
	}
	if open {
		a.sideLeft = time.Time{}
	} else if a.sideLeft.IsZero() {
		a.sideLeft = c.Now()
	}
	target := float32(0)
	if want {
		target = 1
	}
	return rail.AnimateTo("side-rail", target, motionHover)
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
	items := ui.Column(c.Key("rail-items")).Fill().Gap(4).AlignItems(ui.Center).Children(func() {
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
			ui.Icon(c, icon).Size(19, 19).TextColor(color)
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
	b := ui.ButtonBase(c.Key("rail-search")).Height(height).Width(sideRailWidth - 12).Radius(8).FocusRing(false).Label("搜索")
	bg := ui.Transparent
	if b.Hovered() {
		bg = p.hover
	}
	b.Background(b.AnimateColor("bg", bg, motionHover))
	b.Children(func() {
		ui.Row(c).Fill().AlignItems(ui.Center).Justify(ui.Center).Children(func() {
			ui.Icon(c, iconSearch).Size(19, 19).TextColor(p.text)
		})
	})
	if b.Clicked() {
		a.focusSearch = true
	}
}

// railGroup is a group of playlists in the rail: its icon, which opens the
// panel unfolded rather than a page of its own.
func (a *app) railGroup(c *ui.Context, it sideItem, height float32) {
	p := a.pal
	b := ui.ButtonBase(c.Key("rail-" + it.label)).Height(height).Width(sideRailWidth - 12).Radius(8).FocusRing(false).Label(it.label)
	bg := ui.Transparent
	if b.Hovered() {
		bg = p.hover
	}
	b.Background(b.AnimateColor("bg", bg, motionHover))
	b.Children(func() {
		ui.Row(c).Fill().AlignItems(ui.Center).Justify(ui.Center).Children(func() {
			ui.Icon(c, it.icon).Size(19, 19).TextColor(p.text)
		})
	})
	// Its playlists show in the panel, out and unfolded.
	if b.Clicked() {
		a.sideForce = c.Now().Add(6 * time.Second)
		switch it.id {
		case "mine":
			a.mineCollapsed = false
		case "saved":
			a.savedCollapsed = false
		case "albums":
			a.albumsCollapsed = false
		}
	}
}

// sideOverlay draws the sidebar out over the page, above its foot.
func (a *app) sideOverlay(c *ui.Context, foreground, winW, k float32) {
	if k <= 0.01 || !a.sideRailed() {
		return
	}
	w := a.sideWidth(winW)
	p := a.pal
	box := ui.Box(c.Key("side-out")).Absolute().Left(-w*(1-k)).Top(0).Bottom(playerBarHeight).Width(w).
		Opacity(foreground*min(1, k*1.2)).Shadow(12, 0, 28, -8, ui.RGBA(0, 0, 0, 0.28))
	if a.settings.mainGlass() || a.settings.sidebarGlass() {
		box.Background(p.bg.Alpha(0.62))
	} else {
		box.Background(a.sidebarColor())
	}
	box.Children(func() {
		a.sidebar(c, foreground)
		a.sidebarResizer(c, winW)
	})
	a.sideOutHover = box.Hovered()
}
