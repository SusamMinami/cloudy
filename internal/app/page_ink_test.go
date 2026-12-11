package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// A cover dark enough to keep the page dark takes white ink, and is laid
// down as it is; a pale one is lifted to a pastel and keeps the dark ink.
func TestPageInkFollowsTheCover(t *testing.T) {
	a := newTestApp()
	for _, c := range []ui.Color{ui.RGB(12, 14, 26), ui.RGB(60, 62, 90), ui.RGB(120, 122, 156)} {
		if !pageDark(c) {
			t.Fatalf("a cover at %v was taken for pale", c)
		}
		if got := a.pageInk(c); got != c {
			t.Fatalf("a dark cover was laid down as %v, not itself", got)
		}
	}
	if pageDark(ui.RGB(230, 226, 246)) {
		t.Fatalf("a pale cover was taken for dark")
	}
	// A pastel is lifted to the least the light page holds, and ink on it
	// stays dark.
	pale := ui.RGB(150, 152, 178)
	if pageDark(pale) {
		t.Fatalf("a pastel was taken for dark")
	}
	if got := a.pageInk(pale); luminance(got) <= luminance(pale) {
		t.Fatalf("a pastel was not lifted: %v", got)
	}
}
