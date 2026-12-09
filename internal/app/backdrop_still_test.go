package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// The backdrop is painted once a song, into a canvas an eighth of the
// window across, and stays as it was until another song.
func TestBackdropPaintsOnceASong(t *testing.T) {
	a := newTestApp()
	tint := ui.RGB(200, 60, 60)
	tt := ui.NewTester(func(c *ui.Context) { a.backdrop(c, nil, tint, 1) }, 1600, 1000)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	bd := &a.backdropCache
	if bd.canvas == nil {
		t.Fatal("no backdrop was painted")
	}
	if w, h := bd.canvas.Size(); w != 1600/8+1 || h != 1000/8+1 {
		t.Fatalf("canvas %d×%d, not an eighth of the window", w, h)
	}
	at := bd.at
	for range 3 {
		tt.Advance(500 * time.Millisecond)
		tt.Frame()
	}
	if bd.at != at {
		t.Fatal("it painted again with no other song")
	}
	if bd.before != nil {
		t.Fatal("a still backdrop keeps no canvas of the song before's")
	}
}

// Another song's backdrop fades in over the last one's, which is let go
// once it is gone.
func TestBackdropFadesTheLastSongOut(t *testing.T) {
	a := newTestApp()
	tint := ui.RGB(200, 60, 60)
	tt := ui.NewTester(func(c *ui.Context) { a.backdrop(c, nil, tint, 1) }, 900, 600)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	bd := &a.backdropCache
	last := bd.canvas
	if last == nil {
		t.Fatal("no backdrop was painted")
	}
	tint = ui.RGB(40, 60, 200) // another song, another cover
	tt.Frame()
	if bd.canvas == last {
		t.Fatal("the other song's backdrop did not paint")
	}
	if bd.before != last {
		t.Fatal("the last one is not the canvas fading out")
	}
	if !tt.FramePending() {
		t.Fatal("the fade asks for the frames it takes")
	}
	tt.Advance(2 * backdropFade)
	tt.Frame()
	if bd.before != nil {
		t.Fatal("the last one was not let go")
	}
}
