package app

import (
	"github.com/egoist/mygo/ui"
)

// npFrame is the room Now Playing lays its two columns out in: how large the
// cover is, awake and calm, whether it is the card, and how much room the
// lyrics have beside it. It is worked out from the window and the view's calm
// before anything is drawn (ui_nowplaying.go).
type npFrame struct {
	w, h    float32
	calm    float32
	accent  ui.Color
	coverA  float32
	coverC  float32
	cardA   bool
	cardC   bool
	cardS   float32
	side    float32
	inner   float32
	stacked bool
	lay     float32
	foot    float32
	padX    float32
	padR    float32
	infoH   float32
	under   float32
}

// npFrameOf works the frame out, keeping the sizes the awake layout measured
// (what plays and what goes under it) for the cover of the next frame.
func (a *app) npFrameOf(c *ui.Context, w, h float32, accent ui.Color, calm float32) npFrame {
	f := npFrame{w: w, h: h, calm: calm, accent: accent}
	cs := &a.more.npCalm
	f.infoH, f.under = cs.infoH, cs.under
	if f.infoH <= 0 {
		f.infoH = 52
	}
	if f.under <= 0 {
		f.under = npRestGuess - 80
	}
	bar := topBar(c)
	big := func(room, under float32) float32 {
		return min(npSideMax(w), room-npTitleGap-f.infoH-under)
	}
	f.coverA = big(h-bar-npRowFoot-2*(npTabsHeight+npTabsGap), f.under)
	f.coverC = f.coverA
	if a.settings.NpCalm {
		f.coverC = max(f.coverA, big(h-bar-npCalmFoot, f.under-cs.foldedTotal()))
	}
	// With some slack, for a window resized about the threshold not to
	// go between the two at every step.
	card := func(cover float32, was bool) bool {
		if was {
			return cover < npCardCover+npCardSlack
		}
		return cover < npCardCover
	}
	f.cardA, f.cardC = card(f.coverA, cs.cardA), card(f.coverC, cs.cardC)
	cs.cardA, cs.cardC = f.cardA, f.cardC
	f.cardS = max(72, min(112, (h-bar)*0.2))
	f.side = float32(npSideLeast)
	if !f.cardA {
		f.side = max(f.side, f.coverA)
	}
	if !f.cardC {
		f.side = max(f.side, f.coverC)
	}
	f.lay = npCalmLay(f.calm)
	// What is in the column is as wide as the cover as it is now, for the
	// progress and the controls to line up with it; the room the column
	// keeps past it, for the f.calm cover, stays empty.
	f.inner = float32(npSideLeast)
	switch {
	case f.cardA && !f.cardC:
		f.inner = max(f.inner, lerp(f.cardS, f.coverC, f.lay))
	case !f.cardA:
		f.inner = max(f.inner, lerp(f.coverA, f.coverC, f.lay))
	}
	// Narrow, the heart, comments and menu go f.under the artist: beside
	// the title they left it a few letters.
	// By the column awake, which calming does not change.
	f.stacked = f.cardA || max(npSideLeast, f.coverA) < npStackWidth
	// Calming, the controls first fade (npCalmFade), then the column
	// closes up and the cover grows, on one curve (npCalmLay).
	// Calm, the room f.under the column for the lyrics' tools is gone.
	f.foot = lerp(npRowFoot, npCalmFoot, f.lay)
	f.padX = npSideX(w)
	// The comments, out, lie over the lyrics' right: the words keep their
	// place, and the drawer covers the end of the longer ones.
	f.padR = f.padX
	a.more.npPaneW = w - f.padX - f.padR - f.side - npGapX(w)

	return f
}
