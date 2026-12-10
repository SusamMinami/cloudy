package app

import (
	"time"

	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/lyrics"
)

// lyricDotsState is what the dots through a long break came to this frame: the
// line they stand before, and the room they took in the frame before.
type lyricDotsState struct {
	on      bool
	next    int
	was     bool
	wasNext int
	laid    float32
}

// lyricDotsHere decides whether the dots show, over the line to come.
func (a *app) lyricDotsHere(c *ui.Context, lines []lyrics.Line, pos time.Duration, cur int, st linesStyle) lyricDotsState {
	// Through a long break, three dots where the next line will come (#428).
	d := &a.lyricDots
	dotsOn := false
	if st.dots {
		if next, from, to := interludeAfterLine(lines, cur); next >= 0 && pos >= from && pos < to {
			if !d.shown || d.next != next {
				*d = lyricDots{shown: true, fresh: true, next: next}
			}
			d.from, d.to, dotsOn = from, to, true
		} else if next >= 0 && pos < from && a.pl.Playing() {
			c.After(from - pos + 20*time.Millisecond)
		}
	} else {
		d.shown = false
	}
	// The room they took in the layout the lines were placed by, and
	// where: they may close up at once this frame.
	dotsLaid, dotsWere, dotsNext := d.space, d.shown, d.next
	return lyricDotsState{on: dotsOn, next: d.next, was: dotsWere, wasNext: dotsNext, laid: dotsLaid}
}

// lyricLineOf builds the i-th line, and the dots over the line to come through
// a break: what it drew, and what the view follows, if anything.
func (a *app) lyricLineOf(c *ui.Context, i int, l lyrics.Line, cur int, dotsOn bool, pos time.Duration, st linesStyle, view ui.Rect, lag float32) (ui.Element, ui.Element) {
	d := &a.lyricDots
	active := ui.Element{}
	if d.shown && i == d.next {
		if dots := a.interludeDots(c, d, dotsOn, pos, st, view, lag); dotsOn {
			active = dots
		}
	}
	l = a.npLine(l)
	align := ui.Start
	if st.center {
		align = ui.Center
	}
	line := ui.ButtonBase(c.Key(i)).Column().AlignItems(align).Padding(10, 12).Radius(14).Gap(6).FocusRing(false).Label(l.Text)
	// Through a break the line before is sung: the dots stand
	// for the one to come.
	on := i == cur && !dotsOn
	hovered := line.Hovered()
	alpha := float32(0.28)
	if on {
		alpha = 1
	} else if hovered {
		alpha = 0.55
	}
	blur := float32(0)
	if st.blur && cur >= 0 && !on && !hovered && !line.FocusVisible() {
		distance := abs32(float32(i - cur))
		alpha *= 1 - 0.5*clamp01((distance-1)/4)
		k := 2 * st.blurLevel
		blur = min(4*k, 0.9*distance*k)
	}
	if hovered {
		line.Background(white.Alpha(0.06))
	}
	// The line sung stands up out of the rest (#354): they are
	// drawn smaller, it at its size, 1.25 times theirs,
	// so that it wraps where it is laid out. On the drum the
	// drum sizes them, and they keep near it.
	scale := float32(npLineRest)
	if st.drumR > 0 {
		scale = 0.94
	}
	if on {
		scale = 1
	}
	if st.center {
		line.TransformOrigin(0.5, 0.5)
	} else {
		line.TransformOrigin(0, 0.5)
	}
	a.placeLine(line, st, view, lag)
	line.AnimatePose(ui.Pose{Scale: scale}, a.npLineMotion())
	glows := on && a.settings.NpLight
	line.Children(func() {
		// The line fades as a pose, in frames that only paint, rather
		// than building the view at the display's rate as it does.
		text := ui.Column(c).AlignItems(align).Gap(6)
		text.AnimatePose(ui.Pose{Fade: 1 - alpha}, ui.Animation{Duration: 380 * time.Millisecond})
		if st.blur {
			text.Blur(text.AnimateTo("depth", blur, ui.Animation{Duration: 300 * time.Millisecond}))
		}
		var sungAt ui.Element
		hasSung := false
		text.Children(func() {
			sung := ui.Box(c.Key("sung"))
			sungAt, hasSung = sung, true
			sung.Children(func() {
				if len(l.Words) > 0 {
					// Every line of words is built the same, lit or not:
					// the line coming in turned from one text into
					// a run per word, laid out anew, and the
					// lyrics hitched as they moved on (a viewer, 1.3.1).
					// The line sung keeps it for its room, unseen,
					// and is painted over it lit as far as it is
					// sung, through and across its words (跟唱高亮).
					words := ui.RichText(c.Key("words")).FontSize(st.size).FontWeight(st.weight).LineHeight(st.lineHeight).LetterSpacing(npLyricSpacing)
					if st.center {
						words.TextAlign(ui.Center)
					}
					words.Children(func() {
						for wi, wd := range l.Words {
							ui.Text(c.Key(wi), wd.Text).TextColor(white)
						}
					})
					if on {
						words.Opacity(0)
						sung.Draw(func(p *ui.Painter, r ui.Rect) { a.paintLineSung(p, r, l, st) })
					}
				} else {
					t := ui.Text(c, l.Text).FontSize(st.size).FontWeight(st.weight).LineHeight(st.lineHeight).LetterSpacing(npLyricSpacing).TextColor(white)
					if st.center {
						t.TextAlign(ui.Center)
					}
				}
			})
			if l.Translation != "" && a.settings.LyricTrans {
				t := ui.Text(c, l.Translation).FontSize(17).FontWeight(600).TextColor(white.Alpha(0.7))
				if st.center {
					t.TextAlign(ui.Center)
				}
			} else if l.Roman != "" && a.settings.LyricRoman {
				// How it reads, where the translation goes (1.4.0).
				t := ui.Text(c.Key("roman"), l.Roman).FontSize(17).FontWeight(600).TextColor(white.Alpha(0.7))
				if st.center {
					t.TextAlign(ui.Center)
				}
			}
		})
		// The glow over the line sung, where it was laid out, outside
		// the text: in it, the depth blur clearing as the line came on
		// cut the glow to the text's box, a hard-edged block for the
		// first 0.3 s of each line (test.41).
		if glows && hasSung {
			if sb, lb := sungAt.LayoutBounds(), line.LayoutBounds(); sb.W > 0 && sb.H > 0 {
				ui.Box(c.Key("glow-at")).Absolute().Left(sb.X-lb.X).Top(sb.Y-lb.Y).Size(sb.W, sb.H).PassThrough().Children(func() {
					a.lineGlow(c, l, st)
				})
			}
		}
	})
	if line.Clicked() {
		a.pl.Seek(l.At - st.shift)
	}
	if on {
		return line, line
	}
	return line, active
}

// lyricGo scrolls the lyrics to the line sung, once the layout has settled.
func (a *app) lyricGo(c *ui.Context, scroll, active ui.Element, cur int, ds lyricDotsState, st linesStyle) {
	box := scroll.LayoutBounds()
	// The pane narrows and widens, the lines wrap again, and the offset kept
	// would show lines not sung yet until the next one came (#56).
	focus := lyricFocus{st.focusY, box.W, box.H, st.size, st.tilt, a.lyricFamily(), a.settings.LyricTrans, a.settings.LyricRoman}
	// Wait for layout to take the new padding or type size before measuring the target.
	if focus != a.lyricGlide.focus {
		a.lyricGlide.focus = focus
		// The new layout may move the offset to keep it in range: not the
		// listener scrolling.
		a.lyricGlide.reflowed = true
		a.lyricAt = -2
		c.AnimationFrame()
		return
	}
	// Bring the line sung to the center of the arc, or a third of the way down.
	// Not while the listener looks through the lines.
	// The dots through a break are a place of their own to go to.
	at := cur
	if ds.on {
		at = -3 - ds.next
	}
	if at != a.lyricAt && !a.lyricGlide.holding(c, scroll) {
		if st.focusY == 0 {
			box = scroll.Bounds()
		}
		target := float32(0)
		if active.Valid() {
			// Where the glide is going, without where it still is.
			lb := active.LayoutBounds()
			laid := lb.H > 0
			if ds.on {
				// They grow from nothing: where they will be, open.
				laid, lb.H = lb.W > 0, interludeHeight(st)
			} else if ds.was && ds.wasNext <= cur {
				// The dots before it close up: it goes up by their room.
				lb.Y -= ds.laid
			}
			if laid && box.H > 0 {
				target = lb.Y - box.Y + a.lyricScroll.Y - box.H*0.3
				if st.focusY > 0 {
					target = lb.Y + lb.H/2 - box.Y + a.lyricScroll.Y - st.focusY
				}
			} else {
				return // not laid out yet: the next frame scrolls
			}
		}
		a.lyricAt = at
		a.lyricGlide.to(c, &a.lyricScroll, min(max(0, target), a.lyricScroll.MaxY), st.bounce)
		if a.npK < 0.5 {
			// Opening: they are there, rather than scrolling as the view grows.
			a.lyricGlide.on = false
		}
	}
}
