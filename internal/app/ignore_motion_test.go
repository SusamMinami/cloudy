package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// The app moves as its own Motion setting says: what the desktop asks for
// does not still it, and the app's own 关闭 still does.
func TestSystemMotionIsIgnored(t *testing.T) {
	defer ui.SetIgnoreReduceMotion(false)
	ui.SetIgnoreReduceMotion(true)
	a := newTestApp()
	a.settings = defaultSettings()
	tt := ui.NewTester(a.view, 1100, 760)
	tt.SetPreferences(ui.Preferences{ReduceMotion: true})
	tt.Frame()
	if a.motion != motionFull {
		t.Fatalf("the desktop asks for less motion, motion is %d, want full", a.motion)
	}
	a.settings.Motion = "off"
	a.changed()
	tt.Frame()
	if a.motion != motionOff {
		t.Fatalf("the app's own 关闭, motion is %d, want off", a.motion)
	}
	a.settingsView.open, a.settingsView.tab = true, settingsAppearance
	tt.Frame()
	if _, ok := tt.Find("无视系统动效设置"); ok {
		t.Error("无视系统动效设置 is still offered")
	}
}
