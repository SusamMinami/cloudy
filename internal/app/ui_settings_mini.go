package app

import (
	"fmt"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// The mini window's page of the settings: what it is in small, drawn at
// the size it is left, and the buttons that show there.
const (
	previewMiniH = 200 // how tall it may be drawn
	previewMiniW = 520 // and how wide
)

// settingsMiniPage is 迷你窗: its preview, its buttons, and its size.
func (a *app) settingsMiniPage(k *settingsKit) {
	s := &a.settings
	k.group("预览", func() {
		k.block("迷你窗 大小 按钮", func() { a.miniPreview(k.c) })
	})
	k.group("按钮", func() {
		// The buttons of the transport are always there: the heart, the
		// volume, the lock and the panel's gear, as chosen.
		button := func(key, label, desc string, hidden *bool) {
			shown := !*hidden
			k.row(label, desc, func() {
				k.toggle(key, label, &shown, false, func() { *hidden = !shown })
			})
		}
		button("mini-like", "爱心", "和播放页的爱心一样，点在歌上", &s.MiniNoLike)
		button("mini-volume", "音量", "窗口够宽时，声道下面的一条滑杆", &s.MiniNoVolume)
		button("mini-lock", "锁定", "锁住位置和大小，按钮照用", &s.MiniNoLock)
		button("mini-gear", "面板", "齿轮，打开旁边的面板", &s.MiniNoGear)
	})
	k.group("大小", func() {
		w, h := a.miniSize()
		k.row("宽度", "迷你窗的宽；也可以拖住预览右下角的把手", func() {
			labels, values := miniSizes(miniWidthChoices)
			k.choose("mini-width", "宽度", labels[miniAt(values, w)], labels, func(i int) { a.setMiniSize(values[i], h) })
		})
		k.row("高度", "迷你窗的高；高度小到 132 以下时，歌名和按钮改排成一行", func() {
			labels, values := miniSizes(miniHeightChoices)
			k.choose("mini-height", "高度", labels[miniAt(values, h)], labels, func(i int) { a.setMiniSize(w, values[i]) })
		})
		k.row("回到默认", "260 × 64", func() {
			if k.button("mini-default", "回到默认", nil, w == miniW && h == miniH, false).Clicked() {
				a.setMiniSize(miniW, miniH)
			}
		})
	})
}

// The sizes the settings offer, a step wide enough to tell at a glance and
// fine enough for the layouts the mini window switches between at 132 tall.
var (
	miniWidthChoices  = []int{260, 300, 340, 380, 420, 460, 520, 600, 720}
	miniHeightChoices = []int{64, 80, 100, 116, 140, 170, 200, 260, 320, 440}
)

// miniSizes names the sizes the settings offer, in the words of the menu.
func miniSizes(values []int) ([]string, []int) {
	labels := make([]string, len(values))
	for i, v := range values {
		labels[i] = fmt.Sprint(v)
	}
	return labels, values
}

// miniAt is the place of v among the sizes, or the nearest one below it.
func miniAt(values []int, v int) int {
	at := 0
	for i, s := range values {
		if s > v {
			break
		}
		at = i
	}
	return at
}

// miniPreviewGrab is the corner of the preview the pointer drags to size the
// mini window: the size the drag began at is kept, and the pointer's travel
// at the preview's scale grows it.
func (a *app) miniPreviewGrab(c *ui.Context, w, h int, k float32) {
	grab := ui.Box(c.Key("mini-preview-grab")).Absolute().Right(0).Bottom(0).Size(18, 18).
		Cursor(ui.CursorResizeNWSE).Label("拖动改变迷你窗大小")
	// Asked once, here: the element is not to be touched again from inside
	// the painter, which runs a pass later (mygo's Element.expired).
	hover := grab.Hovered()
	grab.Draw(func(p *ui.Painter, r ui.Rect) {
		ink := white.Alpha(0.3)
		if hover {
			ink = white.Alpha(0.8)
		}
		for i := 0; i < 3; i++ {
			u := r.X + r.W - 5 - float32(i)*4
			v := r.Y + r.H - 5 - float32(i)*4
			p.Fill(ui.Rect{X: u, Y: r.Y + r.H - 5, W: 2.5, H: 2.5}, ink, 1.25)
			p.Fill(ui.Rect{X: r.X + r.W - 5, Y: v, W: 2.5, H: 2.5}, ink, 1.25)
		}
	})
	drag := &a.more.previewDrag
	if dx, dy, ok := grab.Dragged(); ok {
		if !drag.active {
			drag.active, drag.w, drag.h, drag.k = true, w, h, k
		}
		if drag.k > 0 {
			a.setMiniSize(drag.w+int(dx/drag.k), drag.h+int(dy/drag.k))
		}
	} else if drag.active {
		drag.active = false
		a.settings.save()
	}
	if grab.DoubleClicked() {
		a.setMiniSize(miniW, miniH)
	}
}

// setMiniSize sets how large the mini window is, here and, where it is
// open, its size there and then.
func (a *app) setMiniSize(w, h int) {
	s := &a.settings
	s.MiniW, s.MiniH = min(max(w, miniMinW), miniMaxW), min(max(h, miniMinH), miniMaxH)
	a.changed()
	if a.miniWin == nil || !a.miniWin.IsVisible() {
		return
	}
	b := a.miniWin.Bounds()
	a.miniWin.SetBounds(mygo.Rectangle{X: b.X, Y: b.Y, Width: s.MiniW, Height: s.MiniH})
	a.miniWin.Invalidate()
}

// previewMiniScale is how much smaller than its own size the mini window
// is drawn in the settings: as much as fits, and no smaller than 1.
func previewMiniScale(w, h int) float32 {
	if w < 1 || h < 1 {
		return 1
	}
	return min(1, min(float32(previewMiniW)/float32(w), float32(previewMiniH-32)/float32(h)))
}

// miniPreview shows the mini window in the settings as it stands, at the
// size it is left, and what its buttons are.
func (a *app) miniPreview(c *ui.Context) {
	w, h := a.miniSize()
	k := previewMiniScale(w, h)
	slot := ui.Box(c.Key("mini-preview")).Height(previewMiniH).Margin(0, 18).Radius(20).
		Background(white.Alpha(0.05)).Border(0.5, white.Alpha(0.09)).Label("迷你窗预览")
	slot.Children(func() {
		ui.Column(c).Fill().AlignItems(ui.Center).Justify(ui.Center).Children(func() {
			layout := miniLayoutOf(float32(w), float32(h))
			frame := ui.Box(c.Key("mini-preview-window")).Size(float32(w)*k, float32(h)*k).
				Radius(miniRadius(layout, float32(h))*k).
				Background(a.miniSurface()).Border(1, white.Alpha(0.14))
			frame.Children(func() {
				a.miniPreviewBody(c, w, h, k)
				a.miniPreviewGrab(c, w, h, k)
			})
		})
	})
}

// miniPreviewBody draws what the mini window holds: the disc, the title,
// the controls, the bar from where the title starts, and the buttons
// chosen.
func (a *app) miniPreviewBody(c *ui.Context, w, h int, k float32) {
	s := &a.settings
	tr := a.pl.Current()
	name, artists := "未在播放", ""
	if tr != nil {
		name, artists = tr.Name, firstArtist(tr)
	}
	pad := 10 * k
	ui.Row(c.Key("mini-preview-row")).Absolute().Top(pad).Left(pad).Right(pad).Bottom(pad).
		Gap(10 * k).AlignItems(ui.Center).PassThrough().Children(func() {
		disc := min(float32(h)*k-20*k, miniDisc*k)
		if disc < 16*k {
			disc = 16 * k
		}
		cover := ui.Box(c.Key("mini-preview-cover")).Size(disc, disc).Radius(disc / 2).
			Background(white.Alpha(0.08)).Shrink(0).PassThrough()
		if tr != nil && tr.Album.PicURL != "" {
			cover.Children(func() { a.coverFill(c, tr.Album.PicURL, miniArtPx(disc, disc), disc/2) })
		}
		ui.Column(c.Key("mini-preview-text")).Grow(1).Shrink(1).MinWidth(0).Gap(2 * k).PassThrough().Children(func() {
			ui.Text(c, name).FontSize(max(9, 13.5*k)).FontWeight(700).TextColor(white).SingleLine()
			ui.Text(c, artists).FontSize(max(8, 11.6*k)).TextColor(white.Alpha(0.62)).SingleLine()
			ui.Row(c).Gap(2).AlignItems(ui.Center).Children(func() {
				ui.Icon(c, iconPrev).Size(12*k, 12*k).TextColor(white.Alpha(0.85))
				ui.Icon(c, iconPlay).Size(15*k, 15*k).TextColor(white)
				ui.Icon(c, iconNext).Size(12*k, 12*k).TextColor(white.Alpha(0.85))
				if !s.MiniNoLike && tr != nil {
					ui.Icon(c, iconHeart).Size(12*k, 12*k).TextColor(white.Alpha(0.85))
				}
			})
			a.miniPreviewBar(c, k)
			if !s.MiniNoVolume {
				ui.Box(c).Height(3 * k).Radius(1.5 * k).Background(white.Alpha(0.18))
			}
		})
		ui.Row(c).Gap(4 * k).AlignItems(ui.Center).Shrink(0).PassThrough().Children(func() {
			if !s.MiniNoLock {
				ui.Icon(c, iconLock).Size(11*k, 11*k).TextColor(white.Alpha(0.55))
			}
			if !s.MiniNoGear {
				ui.Icon(c, iconSettings).Size(11*k, 11*k).TextColor(white.Alpha(0.55))
			}
			ui.Icon(c, iconExpand).Size(11*k, 11*k).TextColor(white.Alpha(0.55))
		})
	})
}

// miniPreviewBar is the bar of the preview: from where the title starts.
func (a *app) miniPreviewBar(c *ui.Context, k float32) {
	ui.Box(c).Height(6 * k).Draw(func(p *ui.Painter, r ui.Rect) {
		y := r.Y + r.H/2
		p.Fill(ui.Rect{X: r.X, Y: y - 1.5*k, W: r.W, H: 3 * k}, white.Alpha(0.18), 1.5*k)
		p.Fill(ui.Rect{X: r.X, Y: y - 1.5*k, W: r.W * 0.42, H: 3 * k}, white.Alpha(0.85), 1.5*k)
	})
}
