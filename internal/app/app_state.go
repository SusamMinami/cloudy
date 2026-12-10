package app

import (
	"github.com/egoist/mygo"
	"time"

	"github.com/egoist/mygo/ui"
)

// The app's state, grouped by what it is for.

// sleepState is the timer that pauses the music once the time set is up.
type sleepState struct {
	timer   *time.Timer
	at      time.Time // when
	minutes int       // what the listener chose
}

// shortcutState is the global keys and the menu keys.
type shortcutState struct {
	bound  map[string]string // the global key registered for each action
	held   []string          // the global keys held, to let them go
	taken  int               // how many global keys other apps hold
	setup  shortcutEditor
	paused bool             // the global keys and menu keys are let go, for a recording
	items  []*mygo.MenuItem // the menu items with keys of their own
}

// settingsView is the state of the settings panel, apart from the settings.
type settingsView struct {
	// confirming is the key of the action that takes something away
	// asking again since confirmAt (settingsKit.confirm).
	confirming string
	confirmAt  time.Time
	open       bool
	// drawn is whether the pane was drawn last frame, its exit included:
	// its switches keep the cover's color until it is gone (#97).
	drawn  bool
	tab    settingsCategory
	scroll [settingsCategoryCount]ui.ScrollState
	// query is what is searched in the settings, searchBox its field, and
	// searchScroll how far what it found is scrolled.
	query        string
	searchBox    ui.Handle
	searchScroll ui.ScrollState
	dirty        bool       // a slider moved, and the settings are not kept yet
	accentDraft  accentPick // the color well open, and the color it shows
	fontPick     fontPicker // the dialog of the system's fonts
	fontLang     int        // the language of the fonts the settings show (fontLangs)
	confirmGlass bool       // asking before enabling global liquid glass
	materialOpen bool       // the parts of the material show, to set each
	preview      npPreview  // Now Playing in small, at the head of its page
	viewTop      float32    // the top of the page's view, as last laid out
	glassPv      npPreview  // the glass in small, over the two sliders that set it
}
