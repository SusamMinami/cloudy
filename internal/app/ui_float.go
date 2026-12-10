package app

import (
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/netease"
)

// The player in small, for when the main window is out of the way.
const (
	miniW, miniH = 420, 116
	miniDisc     = 72 // the cover in the mini window
)

// miniSpot returns where the mini window goes: where it was left, on the
// screen the main window is on, or else in that screen's corner.
func (a *app) miniSpot(x, y int) (int, int) {
	if !mygo.App.IsReady() {
		return x, y // no screens to ask about (tests)
	}
	w, h := a.miniSize()
	wa := a.mainWorkArea()
	areas := []mygo.Rectangle{wa}
	if a.win == nil || !a.win.IsVisible() {
		areas = workAreas() // no main window to follow
	}
	if x != 0 || y != 0 {
		if fx, fy, ok := fitIn(areas, x, y, w, h); ok {
			return fx, fy
		}
	}
	return wa.X + wa.Width - w - 24, wa.Y + wa.Height - h - 24
}

// floatWindow opens a window of the app's that floats over the others, on
// nothing, its corners its content's. On the tray's icon if it has one, as a
// flyout: on Windows only those show what is behind what native UI leaves
// clear, and they never take the keyboard from the app in use. Closing it
// goes as off says; destruction waits until its current frame has ended.
func (a *app) floatWindow(title string, x, y, w, h int, view func(*ui.Context), off func()) *mygo.Window {
	var win *mygo.Window
	if a.tray != nil {
		win = mygo.NewFlyout(mygo.FlyoutOptions{Tray: a.tray, Hidden: true, Width: w, Height: h, Content: ui.View(view)})
	} else {
		win = mygo.NewWindow(mygo.WindowOptions{
			Title: mygo.App.Name() + title, Panel: true, Hidden: true, Frameless: true, Transparent: true,
			DisableShadow: true, DisableResize: true, X: x, Y: y, Width: w, Height: h, Content: ui.View(view),
		})
	}
	win.OnClose(func(e *mygo.CloseEvent) {
		if !a.quitting {
			e.PreventDefault()
			off()
			a.redraw()
		}
	})
	return win
}

// dropFloat releases a closed player's renderer after any frame building
// its close button. A later opening gets a fresh window at the saved spot.
func (a *app) dropFloat(slot **mygo.Window) {
	win := *slot
	if win == nil {
		return
	}
	*slot = nil
	win.Hide()
	a.post(win.Destroy)
	a.releaseSoon()
}

// floatTheme gives a floating window the app's font, on nothing.
func (a *app) floatTheme(c *ui.Context) {
	t := *c.Theme()
	t.Font = a.fontFamily()
	c.SetTheme(&t)
	c.Root().Background(ui.Transparent)
}

// miniSurface is what the mini window is made of: dark, in the cover's color.
func (a *app) miniSurface() ui.Color {
	tint := ui.RGB(70, 70, 78)
	if art := a.npArt; art != nil && !art.failed {
		tint = art.tint
	}
	return ui.Hex("#141418").Mix(tint, 0.3)
}

// How the player goes between the bar of the main window and the mini window.
const morphTime = 460 * time.Millisecond

// A floatMorph is the player on its way: the bar's capsule and its cover, going
// over the screen, which is what shows the small window is the bar of the large
// one. It is drawn on a clear window as large as its way.
type floatMorph struct {
	win       *mygo.Window
	toMini    bool
	box, disc [2]ui.Rect // from and to, in that window
	corner    [2]float32 // the capsule's, from and to
	round     [2]float32 // the cover's corners, from and to
	square    bool       // the mini window is the square, the cover filling it
	artPx     int        // the size of the cover asked, the mini window's
	placed    bool       // the mini window is there, not yet shown
	at        time.Time
	handed    bool // the mini window has come in, or gone
	ending    int  // frames since it arrived, to leave the mini window showing
}

// barOnScreen returns where the bar of the main window and its cover are, on
// the screen.
func (a *app) barOnScreen() (bar, cover ui.Rect) {
	cb := a.win.ContentBounds()
	at := func(r ui.Rect) ui.Rect {
		return ui.Rect{X: float32(cb.X) + r.X, Y: float32(cb.Y) + r.Y, W: r.W, H: r.H}
	}
	return at(a.barBox), at(a.barSpot.cover)
}

// startMorph sends the player between the bar and the mini window at x and y,
// and reports whether it could: otherwise it is there at once.
func (a *app) startMorph(x, y int, toMini bool) bool {
	bar, cover := a.barOnScreen()
	if a.motion != motionFull || a.tray == nil || a.morph.win != nil || bar.W == 0 || automationQuiet() {
		return false
	}
	mw, mh := a.miniSize()
	mini := ui.Rect{X: float32(x), Y: float32(y), W: float32(mw), H: float32(mh)}
	disc := ui.Rect{X: mini.X + 14, Y: mini.Y + 12, W: miniDisc, H: miniDisc}
	if at := a.more.miniCoverAt; at.W > 0 && at.X+at.W <= mini.W && at.Y+at.H <= mini.H {
		disc = ui.Rect{X: mini.X + at.X, Y: mini.Y + at.Y, W: at.W, H: at.H}
	}
	left := int(min(bar.X, mini.X)) - 8
	top := int(min(bar.Y, mini.Y)) - 8
	w := int(max(bar.X+bar.W, mini.X+mini.W)) + 8 - left
	h := int(max(bar.Y+bar.H, mini.Y+mini.H)) + 8 - top
	in := func(r ui.Rect) ui.Rect {
		return ui.Rect{X: r.X - float32(left), Y: r.Y - float32(top), W: r.W, H: r.H}
	}
	m := &a.morph
	*m = floatMorph{toMini: toMini}
	// The cover keeps its corners at either end: round on a turning disc,
	// square on a card, as large as the window's on the square.
	barRound := min(a.barSpot.radius, cover.W/2)
	miniRound := disc.W / 2
	if r := a.more.miniCoverRound; r > 0 && a.more.miniCoverAt.W > 0 {
		miniRound = min(r, disc.W/2)
	}
	m.box, m.disc, m.corner = [2]ui.Rect{in(bar), in(mini)}, [2]ui.Rect{in(cover), in(disc)}, [2]float32{bar.H / 2, 26}
	m.round = [2]float32{barRound, miniRound}
	m.square = miniRound >= 26 && disc.W >= mini.W-0.5
	m.artPx = miniArtPx(disc.W, disc.H)
	if tr := a.pl.Current(); tr != nil {
		a.art.get(netease.Sized(tr.Album.PicURL, m.artPx), false) // asked now, there when it lands
	}
	if !toMini {
		m.box[0], m.box[1] = m.box[1], m.box[0]
		m.disc[0], m.disc[1] = m.disc[1], m.disc[0]
		m.corner[0], m.corner[1] = m.corner[1], m.corner[0]
		m.round[0], m.round[1] = m.round[1], m.round[0]
	}
	m.win = mygo.NewFlyout(mygo.FlyoutOptions{Tray: a.tray, Hidden: true, Width: w, Height: h, Content: ui.View(a.morphView)})
	// Placed before it shows: shown first, it shows a frame where a new
	// window goes before it moves.
	m.win.SetPosition(left, top)
	m.win.SetAlwaysOnTop(true)
	m.win.SetIgnoreMouseEvents(true)
	m.win.Show()
	return true
}

// morphView draws the player on its way, and fades the main window as it
// goes from it or comes back to it.
func (a *app) morphView(c *ui.Context) {
	a.floatTheme(c)
	m := &a.morph
	if m.win == nil {
		return
	}
	now := c.Now()
	if m.at.IsZero() {
		m.at = now
	}
	t := clamp01(float32(now.Sub(m.at)) / float32(morphTime))
	// The window comes in over the capsule as that arrives, or goes off it
	// before that leaves: what is on it doesn't pop in, or out.
	const handOver = 0.62
	var move float32
	if m.toMini {
		move = t
		a.win.SetOpacity(float64(1 - easeRange(t, 0, 0.75)))
		// The window is made at the start, but shown only as the capsule
		// arrives, as before: made as it should show, its making is a
		// stall the capsule waits on; shown unseen, it draws nothing until
		// it is seen, and pops in whole at the end of its fade.
		if !m.placed {
			m.placed = true
			a.makeMini()
		}
		if t >= handOver {
			if !m.handed {
				m.handed = true
				a.placeMini()
			}
			a.miniWin.SetOpacity(float64(easeRange(t, handOver, 1)))
		}
	} else {
		move = clamp01((t - 0.14) / 0.86)
		// The window is all there before the capsule lands, for the bar's
		// glass to be there to melt into.
		a.win.SetOpacity(float64(easeRange(t, 0.2, 0.72)))
		if !m.handed {
			a.miniWin.SetOpacity(float64(1 - easeRange(t, 0, 0.2)))
			if t >= 0.2 {
				m.handed = true
				a.miniWin.Hide()
				a.miniWin.SetOpacity(1)
			}
		}
	}
	k := 1 - (1-move)*(1-move)*(1-move)
	box, disc := lerpRect(m.box[0], m.box[1], k), lerpRect(m.disc[0], m.disc[1], k)
	if m.square {
		// The cover is to fill the capsule, clipped to it: going out it
		// grows a little ahead of it, and coming back stays filling it a
		// little longer, so the two meet gently rather than at the last
		// frame.
		kc := 1 - (1-move)*(1-move)*(1-move)*(1-move)*(1-move)
		if !m.toMini {
			kc = k * k
		}
		disc = lerpRect(m.disc[0], m.disc[1], kc)
	}
	// Back on the bar, the solid capsule clears into the bar's glass under
	// it: its fill thins first, its edge and shadow after, and its cover
	// last, onto the bar's own.
	fill, edge, cover := float32(1), float32(1), float32(1)
	if !m.toMini {
		fill = 1 - easeRange(move, 0.5, 0.92)
		edge = 1 - easeRange(move, 0.7, 1)
		cover = 1 - easeRange(move, 0.8, 1)
	}
	corner := lerp(m.corner[0], m.corner[1], k)
	capsule := ui.Box(c.Key("capsule")).Absolute().Left(box.X).Top(box.Y).Size(box.W, box.H).Radius(corner).
		Background(a.miniSurface().Alpha(fill)).Border(1, white.Alpha((0.14+0.12*(1-fill))*edge)).
		Shadow(0, 12, 30, -10, ui.RGBA(0, 0, 0, 0.45*fill))
	tr := a.pl.Current()
	discs := m.round[0] >= m.disc[0].W/2-0.5 && m.round[1] >= m.disc[1].W/2-0.5
	switch {
	case tr == nil || cover <= 0:
	case discs && a.spins():
		a.barDisc(c, tr, disc.W, discSmooth).Absolute().Left(disc.X).Top(disc.Y).Opacity(cover)
	default:
		// Its corners go from the one end's to the other's, rather than a
		// disc that turns square as the mini window takes over; inside the
		// capsule, which clips it to its own.
		r := lerp(m.round[0], m.round[1], k)
		if m.square {
			capsule.Clip()
		}
		capsule.Children(func() {
			ui.Box(c.Key("morph-cover")).Absolute().Left(disc.X-box.X).Top(disc.Y-box.Y).Size(disc.W, disc.H).Radius(r).Opacity(cover).
				Shadow(0, 6, 18, -6, ui.RGBA(0, 0, 0, 0.4*cover*(1-b2f(m.square)))).Children(func() {
				a.coverFill(c, tr.Album.PicURL, m.artPx, r)
				if m.square {
					// The square's shade, coming as the cover grows into it.
					near := easeRange(k, 0.45, 1)
					if !m.toMini {
						near = 1 - easeRange(k, 0, 0.55)
					}
					ui.Box(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).Opacity(near).PassThrough().
						Draw(func(p *ui.Painter, rr ui.Rect) { drawSquareShade(p, rr, 0) })
				}
			})
		})
	}
	c.AnimationFrame()
	if t < 1 {
		return
	}
	if m.ending++; m.ending < 3 {
		return
	}
	win, toMini := m.win, m.toMini
	m.win = nil
	// Not from within its own frame.
	a.post(func() {
		win.Hide()
		win.Destroy()
		if toMini {
			a.hideMain()
		} else {
			a.dropFloat(&a.miniWin)
		}
		a.win.SetOpacity(1)
	})
}

// placeMini shows the mini window where it goes.
func (a *app) placeMini() {
	s := &a.settings
	a.makeMini()
	x, y := a.miniSpot(s.MiniX, s.MiniY)
	w, h := a.miniSize()
	a.miniWin.SetOpacity(0)
	a.miniWin.SetBounds(mygo.Rectangle{X: x, Y: y, Width: w, Height: h})
	if automationQuiet() {
		// The AI's switch: behind what the listener works in.
		a.miniWin.ShowInactive()
	} else {
		a.miniWin.Show()
	}
	a.applyMiniLayer()
	if a.morph.win == nil {
		a.miniWin.SetOpacity(1)
	}
}

// makeMini makes the mini window, hidden, if it isn't made.
func (a *app) makeMini() {
	s := &a.settings
	if a.miniWin == nil {
		x, y := a.miniSpot(s.MiniX, s.MiniY)
		w, h := a.miniSize()
		a.miniWin = a.floatWindow(" 迷你窗口", x, y, w, h, a.miniView, a.closeMini)
		// Kept on the desktop, it goes back under the others once used.
		a.miniWin.OnFocus(func() { a.post(a.sinkMini) })
		a.miniWin.OnBlur(func() { a.post(a.sinkMini) })
		a.miniWin.OnMove(func() {
			if a.miniWin != nil && a.miniWin.IsVisible() {
				b := a.miniWin.Bounds()
				s.MiniX, s.MiniY = b.X, b.Y
			}
		})
	}
}

// onShowMini, when set, stands in for showMini, for the tests.
var onShowMini func(*app)

// showMini puts the player in its small window, in place of the main one: the
// bar goes there, and the window around it fades.
func (a *app) showMini() {
	if onShowMini != nil {
		onShowMini(a)
		return
	}
	if a.win == nil || a.morph.win != nil {
		return
	}
	s := &a.settings
	x, y := a.miniSpot(s.MiniX, s.MiniY)
	if !a.startMorph(x, y, true) {
		a.placeMini()
		a.hideMain()
	}
}

// closeMini goes back to the main window: the small one goes back into its bar.
func (a *app) closeMini() {
	if a.morph.win != nil {
		return
	}
	a.closeMiniMore()
	var x, y int
	if a.miniWin != nil {
		b := a.miniWin.Bounds()
		x, y = b.X, b.Y
	}
	if a.miniWin != nil && a.startMorph(x, y, false) {
		a.win.SetOpacity(0)
	} else if a.miniWin != nil {
		a.dropFloat(&a.miniWin)
	}
	if automationQuiet() && a.win != nil {
		// The main window takes the Mini window's place again, behind
		// what the listener works in: the AI's close takes no keyboard.
		if a.win.IsMinimized() {
			a.win.Restore()
		}
		a.win.ShowInactive()
		return
	}
	a.showMain()
}
