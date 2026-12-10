package app

import (
	"testing"
)

// The player bar's tools are 16 in a 2-point stroke: at 150 % the square
// of 添加到歌单 is two whole pixels, nothing half lit beside it, as at 18 in
// 1.75 it was three, soft at both sides (2026-12-01).
func TestBarToolsCrisp(t *testing.T) {
	if crisp(iconBarAdd) == iconBarAdd || crisp(iconBarAdd) != crisp(iconBarAdd) {
		t.Fatal("crisp does not make one icon of its own, once")
	}
	if crisp(iconMore) != iconMore {
		t.Error("a filled icon changed")
	}
	a := playerBarLayoutApp()
	tt := playerBarTester(a, 1280)
	tt.SetScale(1.5)
	tt.Frame()
	img := tt.Image()
	// 添加到歌单, the songs' rows' square and plus: along the middle row, the
	// square's sides are each two whole pixels, from either end inwards,
	// nothing half lit before them or after.
	add := barElement(t, tt, "添加到歌单")
	cx, cy := int((add.X+add.W/2)*1.5), int((add.Y+add.H/2)*1.5)
	bg := img.At(cx-16, cy)
	lit := func(x int) int {
		r, g, b, _ := img.At(x, cy).RGBA()
		br, bgG, bb, _ := bg.RGBA()
		d := int(r) - int(br) + int(g) - int(bgG) + int(b) - int(bb)
		if d < 0 {
			d = -d
		}
		switch {
		case d == 0:
			return 0
		case d > 3*0xffff/2:
			return 2
		}
		return 1
	}
	for _, step := range []int{1, -1} {
		x := cx - 15*step
		for lit(x) == 0 && x != cx {
			x += step
		}
		if lit(x) != 2 || lit(x+step) != 2 || lit(x+2*step) != 0 {
			t.Errorf("添加到歌单 side from %+d: %d %d %d, want 2 2 0", step, lit(x), lit(x+step), lit(x+2*step))
		}
	}
}
