package app

import (
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/netease"
	"netease-music-mygo/internal/player"
)

type pageKind int

const (
	pageHome pageKind = iota
	pageDaily
	pageCharts
	pagePlaylist
	pageSearch
	pageFM
	pageArtist
	pageAlbum
	pageUser
	pageRecent
	pageStyle // the day's songs in the styles picked
	// pageHistoryDaily shows the past daily recommendations NetEase keeps.
	pageHistoryDaily
	// pageMyLists, pageSavedLists and pageAlbumShelf show what the sidebar's
	// groups hold, in the page rather than unfolded over it.
	pageMyLists
	pageSavedLists
	pageAlbumShelf
)

type route struct {
	page pageKind
	// id is the playlist, artist, album or user the page shows.
	id int64
	// query and kind are what a search page searched for.
	query string
	kind  netease.SearchType
}

// app is the state both windows show. Everything in it is read and changed
// on the main thread: by the views, and by goroutines through post.
type app struct {
	opening    *artwork // the color the pages open in, before anything plays
	flowBroken bool     // a shader the card would not take: the still backdrop
	railHover  bool     // the pointer was over an icon of the rail, last frame
	// scrobbleStart is the song whose start NetEase was told, for its end
	// to follow (scrobble.go); zero when none.
	scrobbleStart netease.ScrobblePlay

	savingCover bool // a cover fetch or save dialog is already in progress

	win  *mygo.Window
	tray *mygo.Tray // the icon in the menu bar or notification area, while it shows
	art  *artCache
	pl   *player.Player
	pal  palette

	trayPopup trayPopupWindow // Windows' independent, short-lived tray menu
	// trayPopupGlass is whether it is glass, over trayBackdrop, the desktop
	// under it; trayPopupDone stops watching for a press outside it, and
	// trayPopupClosed is when a press outside last closed it.
	trayPopupGlass  bool
	trayPopupEnter  bool
	trayPopupOrigin ui.Point
	trayBackdrop    *ui.Bitmap
	trayPopupDone   chan struct{}
	trayPopupClosed time.Time

	// thumbsAt is what the taskbar thumbnail shows (thumbbar.go),
	// thumbDark whether the taskbar is dark, and altTab whether Alt+Tab is
	// open (thumbswitch_windows.go).
	thumbsAt  *thumbState
	thumbDark bool
	altTab    bool

	route   route
	history []route
	forward []route // the pages gone back from, the last first to go to

	profile    *netease.Profile
	accountGen int // rejects results from an earlier login, including the same account
	// loginDone is closed as another login takes the place of the one in
	// accountGen: work sent in steps stops, not to go on as another account.
	loginDone chan struct{}
	// privAsked is when NetEase was last asked what may be played of a
	// song, and queueRechecked when the queue was (playable_recheck.go).
	privAsked map[int64]time.Time
	// privKnown is what NetEase last said may be played of songs, by ID,
	// for lists kept without it (the listening ledger).
	privKnown map[int64]netease.Privilege
	// vip is the memberships of who is signed in, the highest first
	// (vip_tags.go).
	vip []netease.Membership
	// vipKnown is whether vip is what NetEase said for this sign-in, rather
	// than not asked yet or not answered: only then are levels locked.
	vipKnown       bool
	queueRechecked time.Time
	mine, saved    []netease.Playlist // the listener's playlists: made, and saved
	savingPl       map[int64]bool     // the playlists whose saving or its end is on its way
	recPlaylists   []netease.Playlist // the day's playlists picked for the listener
	recOpen        bool               // 今日为你推荐 shows all of them
	featuredOpen   bool               // 推荐歌单 shows all of them
	featuredBusy   bool               // the rest of them are being asked for
	myAlbums       []netease.AlbumProfile
	myAlbumsErr    string
	myAlbumsBusy   bool
	login          loginState
	accountMenuH   float32        // the account menu's full height, as last laid out
	naming         nameDialog     // the name of a playlist asked for
	deleting       deleteDialog   // whether to delete a playlist, asked
	signingOut     bool           // whether to sign out, asked
	liked          map[int64]bool // the songs the listener likes
	likeEdits      map[int64]*likeEdit
	likeNext       time.Time            // earliest next individual song request
	hearts         []madeHeart          // given here lately, nil until read
	likeRevision   int                  // local edits newer than a personal-data request
	likeBatches    int                  // bulk requests still being sent
	orderEdits     map[int64]*orderEdit // the moves of songs in playlists on their way
	songDrag       songDrag
	orderGlide     int // frames until the list glides to its songs, to be ordered
	orderRevision  int // counts the moves of songs
	librarySync    librarySync
	playlistAt     map[int64]time.Time
	redCounts      map[int64]*redCountState
	leaves         map[string][]*rowLeave // rows on their way out of lists (list_leave.go)
	queueTakeOut   []netease.Track        // songs to take out of the queue as it is built next
	queueRowsBuilt bool                   // a queue's rows were built this frame, to take them out with
	trackSeen      trackSeen              // what the list of songs showed last (track_leave.go)
	tracksLeaving  bool                   // songs are leaving the list of songs
	seen           map[string]*keyedSeen  // what keyed lists showed last (list_leave.go)
	chorus         chorusState            // where songs' choruses are (chorus.go)
	toast          string                 // a message to show once
	toastAs        string                 // what the toast says the state of, to take the place of the last
	picked         pickedUp               // the song a login picked up, waiting to play

	daily             []netease.Track
	dailySpin         spinState // the record on the daily card
	dailyBars         barState  // the bars on its play button
	pickBars          barState  // the bars by the song playing on it, or on the style card
	featured          []netease.Playlist
	playlistFilter    int
	playlistPill      ui.Rect
	filteredPlaylists [len(playlistFilters)]*playlistBrowseData
	charts            []netease.Playlist
	homeErr           string
	homeLoading       bool
	homeGen           int       // counts loads of the home page, to drop what an old one gives
	homeAt            time.Time // when what the home page shows was asked for

	playlists   map[int64]*netease.Playlist
	loadingPl   map[int64]bool
	plErr       map[int64]string
	artists     map[int64]*artistData
	artistTab   int // what an artist's page lists: artistHot, artistLatest, artistAlbums or artistEvents
	albums      map[int64]*albumData
	users       map[int64]*userData
	trackList   ui.ListState
	trackLayout trackRowLayout
	trackRow    []int // the row of trackList each song shown is at
	groupRow    []int // the row of trackList each album's title is at, sorted by album
	batch       batchSelection
	// Where the page and the sidebar are scrolled, kept while Now Playing
	// covers them, unbuilt.
	pageScroll ui.ScrollState
	// listScroll is where the list of songs is scrolled, which its floating
	// buttons glide (listFloats); listBox is where it shows, and listLocate
	// the row it glides to, to be set right where the glide fell short, or
	// -1.
	listScroll ui.ScrollState
	listBox    ui.Rect
	listLocate int
	listAim    int // the row a glide is to head for, once it knows where it starts, or 0
	listWait   int // frames until then
	navScroll  ui.ScrollState
	scrolled   route // the page trackList and pageScroll are of

	mineCollapsed, savedCollapsed bool
	mineSidebar                   mineSidebar
	albumsCollapsed               bool

	query        string
	searchBox    ui.Handle
	filterBox    ui.Handle             // the search among a playlist's songs
	searches     map[route]*searchData // the results of each search, by its page
	pageSeen     map[route]time.Time   // when each page kept loaded last showed (trimPageCaches)
	searched     route                 // the search last shown, which the sidebar goes back to
	suggestions  suggestState          // what the search field's query may be after
	suggestShown suggestShown          // what the search field's popup showed last, as it goes

	nowPlaying  bool
	npFull      bool             // Now Playing taking the whole screen
	fullHintAt  time.Time        // when the bubble telling of F11 first showed in this run
	sysAccent   string           // the desktop's accent as #RRGGBB, "" where it has none
	sysOpaque   bool             // the desktop asks for opaque surfaces: Windows's transparency effects off
	npOpen      bool             // Now Playing as it last showed: open or not
	winButtons  mygo.ThemeSource // the window's controls, as last asked for
	npChangedAt time.Time        // when it last opened or closed
	mem         memRelease       // memory given back when the app is quiet (releaseSoon)
	npPane      int              // paneLyrics, paneQueue, paneComments or paneWiki
	// npComments is whether the comments are out, in their drawer at
	// the right of Now Playing (ui_comment_drawer.go).
	npComments   bool
	npDrawer     float32 // how far out the drawer is, eased, 0 to 1
	npPaneTop    float32 // how far the cover beside the pane starts below its top
	lyricScroll  ui.ScrollState
	lyricGlide   lyricGlide
	lyricWheel   float32   // the wheel over a lyric value, short of a step
	lyricWheelAt time.Time // when it last turned, its value not kept yet
	lyricAt      int
	lyricDots    lyricDots // the dots through a break in the lyrics (#428)
	lyricTrack   int64
	// lyricClock follows where the music is as the line sung is lit, and
	// sweepLaid are the lines lit so laid out to be, the latest first
	// (lyric_sweep.go).
	lyricClock lyricClock
	sweepLaid  [4]*sweepLayout
	// sweepPosFixed is where the music is, for lyricNow, in tests without a player.
	sweepPosFixed time.Duration
	queueList     ui.ListState
	queueAt       int             // the row of the queue pane last scrolled to, -1 while it is hidden
	more          moreState       // what 1.2.13's additions keep (more_state.go)
	loginKnown    *bool           // whether the app starts at login, once asked
	sideDragging  bool            // the sidebar's edge is being dragged
	sideHoverAt   time.Time       // when the pointer began resting over the rail
	sideK         float32         // how far the rail's panel is out
	sideOutHover  bool            // whether the pointer is over the panel out
	focusSearch   bool            // the rail's magnifier asked for the search field
	shownTracks   []netease.Track // the songs the page lists now, for choosing among them
	recent        recentState     // the songs played on this computer
	outputList    outputList      // the audio outputs, as last listed
	comments      commentState
	tabCount      rollState // the count on the comments' tab, as it rolls

	fmMode        int // the FM mode chosen, in fmModes
	fmCoversState fmCoverStack
	radioStarting string        // the radio asked for its first songs, or ""
	playGen       int           // counts what was asked to play once loaded (play_request.go)
	playlistPlay  *playlistPlay // the playlist to play once it has loaded, if one is

	volume      float64
	volumeOpen  bool      // the volume popover of the player bar shows
	volumeHover hoverOpen // how the pointer opened it, and when it last was over it
	mutedFrom   float64
	volumeSave  *time.Timer // keeps the volume a moment after it last moved

	rowBars barState
	// underTop and underBottom say whether the page has content under its
	// bars, which show their scroll edges then.
	underTop, underBottom bool
	barScrub              scrubState
	npScrub               scrubState
	glowColor             ui.Color     // the color of Now Playing's glow, from the cover's
	menu                  paneMenu     // the menu open, if one is (ui_pane.go)
	npPill                ui.Rect      // where the tab chosen is, in the row of tabs
	barBox                ui.Rect      // where the player bar is, which Now Playing grows from
	barSpot, npSpot       flightSpot   // what stays as it grows, in the bar and in the view
	npK                   float32      // how far Now Playing has opened, from 0 to 1
	npCoverScale          float32      // how its cover stands, which the flight lands at
	motion                int          // how much the app moves, in this frame
	mk                    motionKit    // what the motion of the app keeps from frame to frame (motion_kit.go)
	reveal                *themeReveal // light turning dark or back, revealed from the control (theme_reveal.go)
	dialogScaling         bool         // the dialog being built grows in (scalingBody)
	dialogsUp             int          // how many dialogs this frame built so far
	dialogFlying          bool         // the dialog being built flies out of what opened it, dialogFlyK of the way
	dialogFlyK            float32
	playFlies             func(ui.Element) // what hides the play button being built as it flies
	pageDir               int              // the way the page last changed: 1 in, -1 back, 0 across
	roam                  *roamer          // what deals the songs of styles
	miniWin               *mygo.Window     // the window that floats, once opened
	miniScrub             scrubState       // the progress of the mini window
	morph                 floatMorph       // the player on its way to or from it
	pageImg               pageImageState   // the main window's own background picture, as loaded
	pageImgOut            pageImageState   // the picture that was the background, fading out as none is chosen
	pageGallery           pageGallery      // the pictures kept for it, in a gallery (page_gallery.go)
	sleep                 sleepState       // the timer that pauses the music
	spin                  discState        // how far the bar's cover has turned
	npPointer             bool             // the pointer is over Now Playing
	headAt                ui.Rect          // where the cover of the page's header is
	cameFrom              cardOrigin       // the card this page was opened from
	restoreY              float32          // how far to scroll the page coming back
	keeps                 []pageKeep       // how the pages back and forward were left (nav_keep.go)
	keepRow               int              // the row of trackList to show at the top, coming back, or 0
	selectPlain           bool             // paneSelect is a value and its ⌄, as the settings' rows have it
	segPlain              bool             // a segmented control on a plain surface: its capsule is a fill, not a lens
	plView                plView           // how the playlist open is searched and sorted
	headGone              float32          // how far the page's header has scrolled away
	rowsRoute             route            // the page whose list last came in
	rowsAt                time.Time        // when it started to
	rowsPending           bool             // waiting for trackList's first layout
	rowsWaited            time.Time        // since when
	rowsStart, rowsCount  int              // the first song and count in the entrance batch
	sideColor             ui.Color         // what the sidebar shows, as it eases
	flight                coverFlight      // a cover on its way to the page it opens
	heldRoute             route            // the page opened from a card
	heldURL               string           // and the cover the card gave it
	playSpot              ui.Rect          // where the play button last built is
	backdropCache         backdropCache    // the backdrop of Now Playing, as last painted
	pageGlass             pageGlass        // the cover the cover backgrounds show, as it changes
	windowMaterial        mygo.Vibrancy
	npArt                 *artwork   // the cover whose colors Now Playing shows
	npCoverState          coverState // the cover of Now Playing, as it is tilted and flicked
	quitting              bool

	settings     settings
	settingsView settingsView    // the settings panel
	shownLines   shownCache      // the lyrics shown, without credits if hidden
	update       updateState     // the update pane, and the update it found
	channel      channelAsk      // which channel updates come from, asked once
	whatsNew     whatsNewState   // what the version updated to brought, said once
	cacheUsed    int64           // the bytes the song cache takes, -1 until measured
	otherUsed    int64           // and the pictures' (art_disk.go)
	updates      bool            // the update plugin is used (useUpdater)
	fontList     []uiFont        // the fonts on offer here (fontChoices)
	fontsLoaded  map[string]bool // the fonts of files registered, by id (loadFont)

	// The covers the listener chose for their playlists and songs.
	ownCovers ownCovers

	restored     bool        // playback picked up where it was left
	savedSession string      // the session as last kept
	sessionDue   bool        // a save of the session is due
	resume       resumeState // where playlists were left (#145)

	style         styleState   // the day's songs in the styles picked
	deck          deckState    // the home page's calendar of the daily and style cards
	hist          historyDaily // the past daily recommendations NetEase keeps
	deckDrawer    bool         // the settings' drawer of what the calendar holds is open
	deckSort      deckSort     // a page dragged to a new place in that drawer
	deckSwap      deckSwap     // a page on its way between its lists there
	sideDrawer    bool         // the settings' drawer of what the sidebar shows is open
	sideSort      sideSort     // an item dragged to a new place in it
	homeDrawer    bool         // the settings' drawer of the home page's sections is open
	homeSort      sideSort     // a section dragged to a new place in it
	queueAdding   bool         // the queue's drawer of playlists to add it to is open
	radar         radarState   // NetEase's radars on the home page
	lyricDownload lyricDownloadState
	progressAt    progressShown // what the taskbar button last showed of the song
}

// post runs fn on the main thread and redraws both windows. Without a
// window, as in tests, it drops fn.
func (a *app) post(fn func()) {
	if a.win == nil {
		return
	}
	a.win.Update(func() {
		fn()
		a.syncThumbs()
		a.redraw()
	})
}

// afterBoot runs fn once the window has had its first frames: the work
// whose pictures would otherwise fill the memory the first ones are
// painted out of.
func (a *app) afterBoot(d time.Duration, fn func()) {
	time.AfterFunc(d, func() { a.post(fn) })
}

// postQuiet returns a post that runs fn on the main thread but redraws
// only if shown, asked there, says what fn changed is on screen: progress
// every tenth of a second that nothing shows wakes no window.
func (a *app) postQuiet(shown func() bool) func(func()) {
	return func(fn func()) {
		if a.win == nil {
			return
		}
		mygo.RunOnMain(func() {
			fn()
			if shown() {
				a.redraw()
			}
		})
	}
}

func (a *app) redraw() {
	if a.trayPopup != nil {
		a.trayPopup.Invalidate()
	}
	if a.win != nil {
		a.win.Invalidate()
	}
	if a.miniWin != nil {
		a.miniWin.Invalidate()
	}
	if a.more.miniMore.win != nil {
		// Its queue lights the song playing.
		a.more.miniMore.win.Invalidate()
	}
}

// shotHook, when set, drives the app to check its design.
var shotHook func(a *app)

func (a *app) showMain() {
	if a.win != nil {
		if a.win.IsMinimized() {
			a.win.Restore()
		}
		a.win.Show()
		a.win.Focus()
		// From the menu bar alone the app may be inactive.
		mygo.App.Focus()
	}
}

// Run runs the app until it quits.
func Run() error {
	a := &app{
		playlists: map[int64]*netease.Playlist{},
		loadingPl: map[int64]bool{},
		plErr:     map[int64]string{},
		artists:   map[int64]*artistData{},
		albums:    map[int64]*albumData{},
		users:     map[int64]*userData{},
		searches:  map[route]*searchData{},
		lyricAt:   -1,
		queueAt:   -1,
		cacheUsed: -1,
		otherUsed: -1,
	}
	// One Cloudy at a time: launched again, it shows the window of the one
	// running, from the tray too, and goes. An update starts the new
	// version after the old one let go of the lock.
	if !mygo.App.RequestSingleInstanceLock() {
		return nil
	}
	mygo.App.OnSecondInstance(func([]string, string) {
		// Raised again: its window comes to the front.
		a.showMain()
	})
	moveOldData()
	copyFormerData()
	// After the lock, and in the data directory where it stays.
	startCrashLog()
	mygo.App.SetLanguages(appLanguage)
	a.useUpdater()
	mygo.App.WhenReady(func() {
		a.settings = loadSettings()
		a.sideFold()
		netease.StartDiagLog(mygo.App.Version())
		// The app moves as its own Motion setting says, whatever the desktop
		// asks for: Windows turns its animation effects off for its own speed
		// more often than to keep apps still.
		ui.SetIgnoreReduceMotion(true)
		a.applyUpdateSource()
		a.applyUpdateChannel()
		a.applyOutput()
		a.settings.applyAppearance()
		a.loadFont()
		a.npPane = a.lyricsPaneChosen()
		a.makePlayer()
		a.makeWindow()
		a.wireWindow()
	})
	a.followProgress()
	a.wireQuit()
	return mygo.App.Run()
}
