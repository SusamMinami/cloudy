package app

import (
	"os"
	"runtime"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/netease"
	"netease-music-mygo/internal/player"
)

// makePlayer builds the cache and the player, and tells it what this listener
// wants of the sound. It comes before the window: on Windows the window lays
// its content out as it is made, and the view asks the player what plays.
func (a *app) makePlayer() {
	// Before the window: on Windows it lays out its content as it is
	// made, and the view asks the player what plays.
	a.art = newArtCache(a.post)
	if dir := otherCacheDir(a.settings.CacheFolder); dir != "" {
		a.art.disk = newArtDisk(dir, int64(a.settings.OtherCacheMB)<<20)
	}
	a.pl = player.New(a.post)
	a.pl.Quality = func() string { return a.settings.Quality }
	a.useMoreWords()
	a.useOwnLyrics()
	a.useMediaCover(false)
	a.useOwnCovers()
	a.pl.Normalize = func() bool { return a.settings.Normalize }
	a.pl.Crossfade = a.crossfade
	a.pl.Cache = newSongCache(a.settings.CacheFolder, a.settings.CacheMB)
	a.pl.Loud = openLoudness()
	go player.DropStreamSpools()
	a.pl.Listened = func(t netease.Track, played time.Duration, ended bool) {
		a.remember(t, played, ended)
	}
	a.pl.Leaving = a.noteSpot
	a.pl.SongStopped = func() {
		a.sleep.minutes = 0
		a.toast = "定时结束，本首播完后已暂停"
	}
	a.pl.Changed = func() {
		a.keepSession()
		a.followResume()
		a.syncThumbs()
		a.scrobbleStarted()
		// 恢复播放后，各窗口都要重画。
		a.redraw()
	}
	a.volume = a.settings.Volume
	a.pl.SetVolume(a.volume)
}

// makeWindow makes the window of the app, as the listener has the app look.
func (a *app) makeWindow() {
	a.windowMaterial = a.settings.mainWindowMaterial()
	if a.settings.SoftwareRender {
		// The renderer reads it as the window is made (mygo's ui/window.go),
		// so it comes before NewWindow and takes effect at the next start.
		os.Setenv("MYGO_GPU", "0")
	}
	startHidden := a.startsHidden()
	a.art.setHidden(startHidden)
	a.win = mygo.NewWindow(mygo.WindowOptions{
		Title:         mygo.App.Name(),
		Width:         1180,
		Height:        780,
		MinWidth:      880,
		MinHeight:     580,
		StateKey:      "main",
		TitleBarStyle: mygo.TitleBarHidden,
		// As tall as the edge over a page (Linux, Windows).
		TitleBarHeight: buttonsHeight,
		// Inset from the corner, within the sidebar, as macOS 26's
		// apps with a sidebar place them.
		TrafficLightPosition: &mygo.Point{X: 20, Y: 20},
		Vibrancy:             a.windowMaterial,
		BackgroundColor:      "light-dark(#ffffff, #141416)",
		Content:              ui.View(a.view),
		// Started at login, as the listener asked: to the tray.
		Hidden: startHidden,
	})
	a.setMenu()
	a.boot()
	a.watchAltTab()
	// From the menu bar alone, the Dock icon shows while the window
	// does.
	a.syncDock()
}

// wireWindow runs from the window being there to its closing: the menu, the
// boot, and what a show, a blur, a minimize and a close come to.
func (a *app) wireWindow() {
	a.win.OnShow(func() {
		a.art.setHidden(false)
		a.syncDock()
	})
	a.win.OnHide(func() {
		a.syncDock()
		a.releaseHidden(true)
	})
	// Shown or switched to the morning after, it shows the new day's.
	a.win.OnFocus(func() {
		a.freshenPersonal()
		a.recheckQueue(false)
	})
	a.win.OnBlur(func() {
		a.releaseAfter(blurDelay, eventWorth)
	})
	a.win.OnMinimize(func() {
		a.releaseHidden(false)
	})
	a.watchQuiet()
	a.applyTray()
	mygo.Screen.OnDisplaysChanged(func() { a.post(a.refitFloats) })
	// The thumbnail's buttons, and their glyphs as the taskbar turns
	// light or dark.
	a.readTaskbarDark()
	a.readSysAccent()
	mygo.Theme.OnUpdated(func() {
		a.post(func() {
			a.readTaskbarDark()
			a.readSysAccent()
		})
	})
	// A version that came out since the app last ran shows soon after
	// it opens, and one a day after that, if the listener asks for it.
	a.noteVersion(mygo.App.Version())
	go a.autoCheckUpdates()
	if shotHook != nil {
		shotHook(a)
	}
	// Closing the window hides it: music plays on, and the Dock icon
	// or the tray's brings it back. A Linux desktop without a tray
	// has neither, so there closing it quits, as it does wherever the
	// listener asked for that (settings.CloseQuits).
	a.win.OnClose(func(e *mygo.CloseEvent) {
		if a.quitting {
			return
		}
		e.PreventDefault()
		if !a.settings.CloseQuits && (runtime.GOOS == "darwin" || a.tray != nil) {
			a.hideMain()
		} else {
			mygo.App.Quit()
		}
	})
}

// wireQuit keeps what the listener wants kept, before and after the app quits.
func (a *app) wireQuit() {
	keep := func() {
		a.settings.Volume = a.volume
		a.settings.save()
		a.saveSession()
	}
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) {
		a.quitting = true
		keep()
	})
	// Windows ending the session (shutting down, signing out) ends the app
	// without a quit: what was kept would be lost, the volume back at 80%
	// at every start (a viewer, 1.3.2).
	mygo.App.OnQuit(func() {
		if !a.quitting {
			a.quitting = true
			keep()
		}
	})
	// Windows leaves an icon in the notification area after its app until
	// the pointer passes over it.
	mygo.App.OnWillQuit(func(*mygo.QuitEvent) {
		a.closeTrayPopup()
		if a.tray != nil {
			a.tray.Destroy()
		}
	})
	mygo.App.OnWindowAllClosed(func() {})
	mygo.App.OnActivate(func(bool) { a.showMain() })
}
