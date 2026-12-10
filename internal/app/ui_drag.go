package app

import (
	"math"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
)

// dragGlide is how the rows of a list move as one of them is dragged past.
var dragGlide = ui.Animation{Spring: ui.SpringOptions{Duration: 320 * time.Millisecond, Bounce: 0.15}}

// dragLift is how the dragged row keeps up with the pointer.
var dragLift = ui.Animation{Spring: ui.SpringOptions{Duration: 70 * time.Millisecond}}

// draggingRow is where the row dragged in shown sits, and where it would go:
// -1 where nothing is dragged.
func draggingRow[T comparable](shown []T, dragging bool, id T, dy, step float32) (from, to int) {
	if !dragging || !slices.Contains(shown, id) {
		return -1, -1
	}
	from = slices.Index(shown, id)
	to = max(0, min(len(shown)-1, from+int(math.Round(float64(dy/step)))))
	return from, to
}

// liftPose is where a dragged row shows: under the pointer, over the rows it
// passes, a little larger.
func liftPose(i, count int, dy, step float32) ui.Pose {
	lo, hi := -float32(i)*step-6, float32(count-1-i)*step+6
	return ui.Pose{Y: float32(i)*step + max(lo, min(hi, dy)), Scale: 1.02}
}

// liftRow lifts r as a dragged row: over the others, shaded off them.
func liftRow(r ui.Element, pal palette) {
	lifted := ui.Hex("#ffffff")
	if pal.dark {
		lifted = ui.Hex("#323238")
	}
	r.Cursor(ui.CursorGrabbing).Shadow(0, 10, 24, -8, ui.RGBA(0, 0, 0, 0.35)).Background(lifted)
}

// gripDots draws the two columns of dots a row is dragged by.
func gripDots(p *ui.Painter, b ui.Rect, ink ui.Color) {
	for x := range 2 {
		for y := range 3 {
			p.Fill(ui.Rect{X: b.X + 3 + float32(x)*6, Y: b.Y + 3 + float32(y)*6, W: 2.5, H: 2.5}, ink, 1.25)
		}
	}
}
