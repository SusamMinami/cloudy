package app

import "github.com/egoist/mygo/ui"

// The parts of the bar's tools: an icon in a round button, and how they sit.
const (
	toolIcon   = 18
	toolGap    = 4
	toolButton = toolIcon + 16 // icon and the padding of roundButton
	// What the tools draw in their room: 16 in a 2-point stroke (crisp),
	// sharp on a screen at 150 %, as heavy as 18 in 1.75.
	toolGlyph = 16
)

// barRoom is the room the bar's parts get: the width inside it, and what
// the song, the middle and the tools take of that.
type barRoom struct {
	available float32
	compact   bool
	noMode    bool
	gap       float32
	tools     float32
	songMin   float32
	middle    float32
	centered  bool
	sideGrow  float32
}

// barRoomOf budgets the room INSIDE the bar, not the window (whose sidebar
// can grow): the title gets its own share before progress takes the rest.
func (a *app) barRoomOf(c *ui.Context, floats bool) barRoom {
	ww, _ := c.Size()
	available := ww - 40
	if floats {
		available = ww - 2*glassBarSide - glassBarInset - 20
	}
	compact := available < 840
	// The play mode goes into the menu only well under that.
	noMode := available < barNoModeWidth
	// The controls and the progress keep the middle, between sides that
	// share what is left, as up to 1.2.12: in 1.3.0 the song took a fixed
	// share with the counts beside its heart, which squeezed the progress
	// and pushed the controls off center. The counts sit in notches of the
	// icons now, and a compact bar keeps them in the tooltips.
	// The song side keeps its cover, a readable title (96) and the heart.
	// The queue always sits with the tools on the other side.
	gap := float32(20)
	tools := float32(6*toolButton + 5*toolGap)
	songMin := 48 + 12 + 96 + 2*(countSlot(16, true)+4)
	if compact {
		gap = 12
		tools = 4*toolButton + 3*toolGap // translation, the queue, the speaker, the details
		songMin = 48 + 12 + 96 + 2*(countSlot(16, false)+4)
	}
	// Sides of one width keep the controls centered when that leaves the
	// middle a long progress; short of it, the sides keep only what they
	// need and the middle takes the rest, off center but longest.
	middle := min(float32(600), max(available*0.45, barCenteredMiddle))
	centered := available-2*gap-2*max(songMin, tools) >= barCenteredMiddle
	sideGrow := float32(1)
	if centered {
		middle = min(middle, available-2*gap-2*max(songMin, tools))
	} else {
		middle, sideGrow = 160, 0
	}
	return barRoom{available, compact, noMode, gap, tools, songMin, middle, centered, sideGrow}
}
