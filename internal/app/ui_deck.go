package app

import (
	"fmt"
	"math"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
)

// The home page leads with a desk calendar: the daily card and the style
// songs' page are its pages, bound at the top through a row of holes, the
// front one whole and the one under it showing a strip at its foot, named,
// over a board under them all. A page flips up and out, toward the
// listener, around its holes, till it is a line, and is gone; it comes
// back at the foot of the stack, fading in, and the next one rises into
// its place. A click on the strip flips, as does pulling the front page
// up, which follows the pointer, or the down key while it has the focus.
// Hovering the strip lifts the front page's foot, as a finger under it
// would; the first few times the calendar shows, it lifts by itself once,
// with a word on how to flip.

// deckPage is one of the calendar's pages.
type deckPage int8

const (
	deckDaily deckPage = iota
	deckStyle
	deckFM
	deckRadar
)

// deckState is which page of the calendar is in front, the page flipping
// away and the one coming back at the foot, and the front page pulled up.
type deckState struct {
	scroll ui.ScrollState // how far the row of cards has been swiped
	settle time.Time      // when it last moved, so the row settles once it rests
	lastX  float32        // where X was when the row was last seen
	front  deckPage
	chosen bool // front was picked, as the pages came

	leaving  deckPage
	flipping bool // leaving flips away
	arriving deckPage
	arrives  bool // arriving fades in at the foot, from the frame it starts
	arrived  bool // and it has started

	pulling bool
	lift    float32 // how far the front page is pulled up, 0 to 1
	// How far the front page is lifted, and the page flipping away, as
	// last built; and whether the strip was hovered.
	raised, gone float32
	stripHover   bool
	// The strip lifts the front page only once the pointer has left it
	// since the last flip.
	stripCool bool

	// The press on the front page: where the pointer was down the calendar
	// and how far the page was lifted then; the pointer now, and when it
	// last moved the page, and how fast the page lifts.
	pressed           bool
	pressY, pressLift float32
	pointer           func() float32
	pullAt            time.Time
	pullSpeed         float32

	// What a press or a key asked for, done once the calendar is built.
	flipNow, backNow bool
	// The front page was let go of, pulled: the release is no click.
	let bool

	// The lift by itself that shows the calendar flips, and the word with
	// it: asked for this launch, lifting, and the word showing.
	nudgeAsked, nudging, hint bool

	// The page a bookmark asked for, the pages before it flipping by in
	// turn; and whether the listener edits what the calendar holds.
	target             deckPage
	targeting, editing bool
}

// The calendar's measures.
const (
	deckSmallMin   = 400  // pages this wide, too narrow for what they show at the right, show a cover there
	deckSmallCover = 110  // this large
	deckPeek       = 16   // how much of the page under shows at the foot
	deckBoard      = 8    // and of the board under all the pages
	deckHoleY      = 12   // how far down the pages their holes are
	deckHoleR      = 3    // how big they are
	deckHoleGap    = 18   // and how far apart
	deckHover      = 0.16 // how far the front page lifts, the strip hovered
	deckNudge      = 0.26 // and by itself, to show it flips
	deckDepth      = 3200
	deckHints      = 3  // how many times it shows it flips
	deckTabW       = 26 // how far the bookmarks stand out at the right
	deckTabTop     = 14 // how far down the first is
	deckTabH       = 34 // how tall each is
	deckTabGap     = 3  // and how far apart
)

// deckSpring moves a page: it takes over from a pull at the pull's speed.
var deckSpring = ui.Animation{Spring: ui.SpringOptions{Duration: 680 * time.Millisecond}}

// deckRiffle moves a page flipping by on the way to a bookmark's.
var deckRiffle = ui.Animation{Spring: ui.SpringOptions{Duration: 300 * time.Millisecond}}

// deckPages is the calendar's pages, those the listener keeps in it that
// have what they show, in their order; the first time there are some,
// the one in front is what plays, the style songs or the FM, the first
// page otherwise.
func (a *app) deckPages() []deckPage {
	var pages []deckPage
	for _, pg := range a.settings.deckOrder() {
		if a.settings.deckOn(pg) && a.deckHas(pg) {
			pages = append(pages, pg)
		}
	}
	d := &a.deck
	if len(pages) > 0 && !d.chosen {
		d.chosen = true
		d.front = pages[0]
		switch {
		case slices.Contains(pages, deckStyle) && a.queueIs(a.style.songs.Songs):
			d.front = deckStyle
		case slices.Contains(pages, deckFM) && a.fmPlaying() != nil:
			d.front = deckFM
		}
	}
	return pages
}

// deckOrder is the pages from the one in front back.
func (a *app) deckOrder(pages []deckPage) []deckPage {
	if len(pages) == 0 {
		return nil
	}
	at := 0
	for i, pg := range pages {
		if pg == a.deck.front {
			at = i
		}
	}
	order := make([]deckPage, 0, len(pages))
	for i := range pages {
		order = append(order, pages[(at+i)%len(pages)])
	}
	a.deck.front = order[0]
	return order
}

// deckLearned notes that the listener flipped a page, who needs showing
// no more.
func (a *app) deckLearned() {
	a.deck.hint = false
	if a.settings.DeckHints < deckHints {
		a.settings.DeckHints = deckHints
		a.settings.save()
	}
}

// grip is what pulls a page of the calendar: the page's card.
type grip interface {
	Dragged() (dx, dy float32, ok bool)
	DragEnded() (vx, vy float32, ok bool)
	Shortcut(mods ui.Modifiers, key ui.Key) bool
}

// deckGrip lets the front page, pg, be pulled up by its card g, its foot
// under the pointer: let go past two fifths of the way, or flung up, it
// flips away; short of that it falls back. The down key flips it and the
// up key brings the last page back.
func (a *app) deckGrip(g grip, pg deckPage) {
	d := &a.deck
	if pg != d.front || (d.flipping && d.leaving == pg) {
		return
	}
	// The foot follows the pointer as the window has it, read off the
	// calendar, which never turns: in the card's own axes, which turn
	// with it, the pointer runs off to nowhere once the foot passes it.
	reach := float32(dailyHeight - deckHoleY)
	if _, _, ok := g.Dragged(); ok && d.pointer != nil {
		y, now := d.pointer(), time.Now()
		if !d.pressed {
			d.pressed, d.pressY, d.pressLift = true, y, d.raised
		}
		moved := d.pressY - y
		if d.pulling || moved > 4 {
			l := clamp01(d.pressLift + moved/reach)
			if dt := float32(now.Sub(d.pullAt).Seconds()); d.pulling && dt > 0 && dt < 0.2 {
				d.pullSpeed = d.pullSpeed*0.4 + (l-d.lift)/dt*0.6
			}
			d.pulling, d.lift, d.pullAt = true, l, now
		}
	} else if d.pressed {
		// Let go without a drag that ended: a press that never moved.
		if _, _, ended := g.DragEnded(); !ended {
			d.pressed, d.pulling, d.pullSpeed = false, false, 0
		}
	}
	if _, _, ok := g.DragEnded(); ok {
		if d.pulling {
			d.let = true
			if d.lift > 0.4 || (d.pullSpeed > 1.5 && d.lift > 0.04) {
				d.flipNow = true
			}
		}
		d.pressed, d.pulling, d.pullSpeed = false, false, 0
	}
	if g.Shortcut(0, ui.KeyDown) {
		d.flipNow = true
	}
	if g.Shortcut(0, ui.KeyUp) {
		d.backNow = true
	}
}

// deckFlat reports whether the page pg lies flat, as its card's shadow
// does only then.
func (a *app) deckFlat(pg deckPage) bool {
	d := &a.deck
	if d.flipping && d.leaving == pg {
		return false
	}
	return pg != d.front || d.raised < 0.01
}

// homeDeck is the row of cards at the head of the home page: the daily card,
// 风格推荐 and whatever else the listener keeps under it, side by side on one
// line that swipes sideways -- a card is a page of the calendar, laid out
// where the whole calendar used to flip.
func (a *app) homeDeck(c *ui.Context, now time.Time) {
	pages := a.deckPages()
	if len(pages) == 0 {
		return
	}
	order := a.deckOrder(pages)
	w, _ := c.Size()
	cardW := w - a.sideWidth(w) - 2*pagePad
	// Which page the row rests on: the swipe lands between two of them, and
	// the row settles onto the one nearer its middle.
	page := func() int {
		if cardW <= 0 {
			return 0
		}
		i := int(math.Round(float64(a.deck.scroll.X / cardW)))
		return max(0, min(len(order)-1, i))
	}
	at := page()
	if now := c.Now(); a.deck.lastX != a.deck.scroll.X {
		a.deck.lastX, a.deck.settle = a.deck.scroll.X, now
	} else if !a.deck.scroll.Scrolling() && now.Sub(a.deck.settle) > 500*time.Millisecond {
		// Come to rest between two pages and it slides onto the nearer one.
		if want := float32(at) * cardW; math.Abs(float64(a.deck.scroll.X-want)) > 1 {
			a.deck.scroll.ScrollTo(want, 0, motionHover)
		}
	}
	ui.Column(c.Key("deck-head")).Shrink(0).Children(func() {
		ui.ScrollHorizontal(c.Key("deck-row")).Height(dailyHeight).TrackScroll(&a.deck.scroll).Children(func() {
			for _, pg := range order {
				sheet := ui.Box(c.Key(pg)).Width(cardW).Shrink(0).Margin(0, 0, 0, 18)
				sheet.Children(func() {
					switch pg {
					case deckDaily:
						a.dailyCard(c, now, false)
					case deckStyle:
						a.styleCard(c, false)
					case deckFM:
						a.fmSheet(c, false)
					case deckRadar:
						a.radarSheet(c, false)
					}
				})
			}
		})
		if len(order) > 1 {
			ui.Row(c.Key("deck-dots")).Height(16).Gap(6).AlignItems(ui.Center).Justify(ui.Center).Margin(0, 12, 0, 10).Children(func() {
				for i, pg := range order {
					dot := pg
					button := ui.ButtonBase(c.Key(fmt.Sprintf("deck-dot-%d", int(dot)))).Size(14, 14).Radius(13).Label(fmt.Sprintf("第 %d 页", i+1))
					button.Draw(func(p *ui.Painter, r ui.Rect) {
						ink := a.pal.text.Alpha(0.3)
						size := float32(5)
						if i == at {
							ink = a.pal.accent
							size = 7
						}
						p.Fill(ui.Rect{X: r.X + (r.W-size)/2, Y: r.Y + (r.H-size)/2, W: size, H: size}, ink, size/2)
					})
					if button.Clicked() {
						a.deck.scroll.ScrollTo(float32(i)*cardW, 0, motionHover)
					}
				}
			})
		}
	})
}

// deckClicked reports whether the card of a page of the calendar was
// clicked, and not let go of after a pull.
func (a *app) deckClicked(clicked bool) bool {
	return clicked && !a.deck.let
}
