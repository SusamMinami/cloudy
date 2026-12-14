package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// The preview's corner asks how it is hovered while it is built, not from
// inside its painter: mygo refuses an element touched a pass later, which
// took the app down when the mini window's page was open and a frame came
// in of its own (a repaint from the system, after the build had gone).
func TestMiniPreviewCornerPaints(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.SidebarGlass, a.settings.MainGlass = true, true
	a.settingsView.open, a.settingsView.tab = true, settingsMini
	tt := ui.NewTester(a.view, 1100, 760)
	tt.Frame()
	corner, ok := tt.Find("拖动改变迷你窗大小")
	if !ok {
		t.Fatal("no corner to drag on the preview")
	}
	tt.Move(corner.X+5, corner.Y+5)
	for i := 0; i < 3; i++ {
		tt.Frame()
	}
}
