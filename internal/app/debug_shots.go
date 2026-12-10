package app

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/netease"
)

// With NM_SHOTS set to a directory, the app walks through its views and
// saves what each window shows there, for checking the design.
func init() {
	dir := os.Getenv("NM_SHOTS")
	if dir == "" {
		return
	}
	shotHook = func(a *app) {
		// The scenes change settings to measure them: keep the
		// listener's own as they were.
		a.settings.path = ""
		go a.shotScenes(dir)
	}
}

// shotRun is one walk through the views: where the pictures go, and the app
// they are of.
type shotRun struct {
	a   *app
	dir string
}

// shot saves a window's face under the name.
func (s shotRun) shot(name string, w *mygo.Window) {
	png, err := w.CapturePage()
	if err == nil {
		os.WriteFile(filepath.Join(s.dir, name+".png"), png, 0o644)
	}
}

// step does something on the main thread after the wait, then redraws.
func (s shotRun) step(d time.Duration, fn func()) {
	time.Sleep(d)
	mygo.RunOnMain(func() { fn(); s.a.redraw() })
}

// shotScenes walks the scene NM_SCENE names, or the opening walk, with it unset.
func (a *app) shotScenes(dir string) {
	s := shotRun{a: a, dir: dir}
	switch os.Getenv("NM_SCENE") {
	case "perf":
		s.perf()
	case "mem":
		s.mem()
	case "browse":
		s.browse()
	case "np":
		s.np()
	case "artist":
		s.artist()
	case "profile":
		s.profile()
	default:
		s.walk()
	}
}

// mark says on stderr where each part begins, for the frame log of
// MYGO_FRAME_STATS, with the process's CPU time so far, in ms, all its threads.
func shotMark(s string) {
	println("mark", time.Now().Format("15:04:05.000"), s, "cpu", cpuTime())
}

// memMark says on stderr what the Go heap holds now, and what pages it keeps.
func (s shotRun) memMark(name string, browse bool) {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	var pages, released int
	if browse {
		mygo.RunOnMain(func() {
			pages = len(s.a.playlists) + len(s.a.artists) + len(s.a.albums) + len(s.a.searches)
			released = s.a.mem.count
		})
		println("mem", time.Now().Format("15:04:05"), name, "inuse", m.HeapInuse>>20, "idle", m.HeapIdle>>20, "released", m.HeapReleased>>20, "sys", m.Sys>>20, "gc", m.NumGC, "pages", pages, "freed", released)
		return
	}
	println("mem", time.Now().Format("15:04:05"), name, "inuse", m.HeapInuse>>20, "idle", m.HeapIdle>>20, "released", m.HeapReleased>>20, "sys", m.Sys>>20, "gc", m.NumGC)
}

// waitPlaying waits until something plays, or some rounds of 250 ms pass.
func (s shotRun) waitPlaying(rounds int) {
	for range rounds {
		var playing bool
		mygo.RunOnMain(func() { playing = s.a.pl.Current() != nil })
		if playing {
			return
		}
		time.Sleep(250 * time.Millisecond)
	}
}

// perf measures the opening and the pane, marks on stderr, then quits.
func (s shotRun) perf() {
	a := s.a
	mygo.RunOnMain(func() { a.win.Show(); a.win.Focus() })
	// Above other windows: a covered window draws no frames.
	mygo.RunOnMain(func() {
		a.win.SetAlwaysOnTop(true)
		a.win.Show()
	})
	s.waitPlayingDaily()
	s.step(0, func() { a.volume = 0; a.pl.SetVolume(0); a.pl.PlayQueue(a.daily, 0) })
	time.Sleep(4 * time.Second)
	if os.Getenv("NM_DAILY") != "" {
		s.perfDaily()
		return
	}
	if long := os.Getenv("NM_LONG"); long != "" {
		s.perfPanes()
		return
	}
	for round := range 2 {
		if round == 0 {
			// A CPU profile of the opening, for go tool pprof.
			if f, err := os.Create(filepath.Join(s.dir, "open.pprof")); err == nil {
				pprof.StartCPUProfile(f)
				go func() {
					time.Sleep(1500 * time.Millisecond)
					pprof.StopCPUProfile()
					f.Close()
				}()
			}
		}
		shotMark(fmt.Sprint("open", round))
		s.step(0, func() { a.nowPlaying, a.npPane = true, paneLyrics })
		time.Sleep(3 * time.Second)
		shotMark(fmt.Sprint("close", round))
		s.step(0, func() { a.nowPlaying = false })
		time.Sleep(2 * time.Second)
	}
	shotMark("end")
	mygo.RunOnMain(mygo.App.Quit)
}

// waitPlayingDaily waits until the daily songs are in.
func (s shotRun) waitPlayingDaily() {
	for range 40 {
		var n int
		mygo.RunOnMain(func() { n = len(s.a.daily) })
		if n > 0 {
			return
		}
		time.Sleep(250 * time.Millisecond)
	}
}

// perfDaily measures the home page with its daily card's record turning, then
// the charts without it, and quits.
func (s shotRun) perfDaily() {
	a := s.a
	s.step(0, func() { a.open(route{page: pageCharts}) })
	time.Sleep(6 * time.Second)
	s.step(0, func() { a.open(route{page: pageHome}) })
	time.Sleep(2 * time.Second)
	if f, err := os.Create(filepath.Join(s.dir, "daily.pprof")); err == nil {
		pprof.StartCPUProfile(f)
		go func() {
			time.Sleep(5 * time.Second)
			pprof.StopCPUProfile()
			f.Close()
		}()
	}
	shotMark("home")
	time.Sleep(10 * time.Second)
	shotMark("charts")
	s.step(0, func() { a.open(route{page: pageCharts}) })
	time.Sleep(10 * time.Second)
	shotMark("end")
	mygo.RunOnMain(mygo.App.Quit)
}

// perfPanes gives each pane a while, as one listens: a mark every 5 s.
func (s shotRun) perfPanes() {
	a := s.a
	for _, pane := range []int{paneLyrics} {
		s.step(0, func() { a.nowPlaying, a.npPane = true, pane })
		for i := range 4 {
			shotMark(fmt.Sprint("pane", pane, "-", i))
			time.Sleep(5 * time.Second)
		}
	}
	shotMark("end")
	mygo.RunOnMain(mygo.App.Quit)
}

// mem opens and closes Now Playing over what plays, then leaves it closed
// while it plays on, the Go heap marked every few seconds: what memory the
// closed view keeps, and for how long.
func (s shotRun) mem() {
	a := s.a
	window := os.Getenv("NM_WINDOW")
	mygo.RunOnMain(func() {
		a.win.SetAlwaysOnTop(true)
		a.win.Show()
		if window == "max" {
			a.win.Maximize()
		}
	})
	openNP := func() {
		a.nowPlaying, a.npPane = true, paneLyrics
		if window == "full" {
			a.setNpFull(true)
		}
	}
	closeNP := func() {
		a.setNpFull(false)
		a.nowPlaying = false
	}
	s.waitPlaying(80)
	time.Sleep(3 * time.Second)
	s.step(0, func() { a.volume = 0.02; a.pl.SetVolume(0.02) })
	s.memMark("start", false)
	for round := range 6 {
		s.step(0, openNP)
		time.Sleep(4 * time.Second)
		s.memMark(fmt.Sprint("open", round), false)
		s.step(0, closeNP)
		time.Sleep(3 * time.Second)
		s.memMark(fmt.Sprint("closed", round), false)
	}
	for round := range 6 {
		s.step(0, a.showMini)
		time.Sleep(3 * time.Second)
		s.step(0, a.closeMini)
		time.Sleep(3 * time.Second)
		s.memMark(fmt.Sprint("mini", round), false)
	}
	// All of them in quick turns, as a listener trying them does.
	for round := range 8 {
		s.step(0, openNP)
		time.Sleep(1500 * time.Millisecond)
		s.step(0, closeNP)
		time.Sleep(800 * time.Millisecond)
		s.step(0, a.showMini)
		time.Sleep(1500 * time.Millisecond)
		s.step(0, a.closeMini)
		time.Sleep(1500 * time.Millisecond)
		s.memMark(fmt.Sprint("mixed", round), false)
	}
	// Minimized with Now Playing open, as one leaves it playing.
	s.step(0, openNP)
	time.Sleep(3 * time.Second)
	s.memMark("npopen", false)
	mygo.RunOnMain(a.win.Minimize)
	for i := range 6 {
		time.Sleep(5 * time.Second)
		s.memMark(fmt.Sprint("npmin", i), false)
	}
	mygo.RunOnMain(a.win.Restore)
	time.Sleep(3 * time.Second)
	s.step(0, closeNP)
	time.Sleep(3 * time.Second)
	s.memMark("idle", false)
	for {
		time.Sleep(5 * time.Second)
		s.memMark("after", false)
	}
}

// browse browses only, Now Playing never opened, as the music plays: the
// listener's playlists, the charts, the artists of what plays and a few
// searches, each scrolled to its foot, then left on the home page for four
// minutes, the Go heap and the releases marked on stderr.
func (s shotRun) browse() {
	a := s.a
	mygo.RunOnMain(func() {
		a.win.SetAlwaysOnTop(true)
		a.win.Show()
	})
	for range 80 {
		var ready bool
		mygo.RunOnMain(func() { ready = a.pl.Current() != nil && a.profile != nil && len(a.mine) > 0 })
		if ready {
			break
		}
		time.Sleep(250 * time.Millisecond)
	}
	time.Sleep(3 * time.Second)
	s.step(0, func() { a.volume = 0.02; a.pl.SetVolume(0.02) })
	s.memMark("start", true)
	visit := func(r route) {
		s.step(0, func() { a.open(r) })
		time.Sleep(2500 * time.Millisecond)
		s.step(0, func() { a.pageScroll.ScrollTo(0, 100000, ui.Smooth) })
		time.Sleep(1500 * time.Millisecond)
	}
	var routes []route
	mygo.RunOnMain(func() {
		for _, pl := range a.mine {
			routes = append(routes, route{page: pagePlaylist, id: pl.ID})
		}
		for _, pl := range a.charts {
			routes = append(routes, route{page: pagePlaylist, id: pl.ID})
		}
		for _, t := range a.daily {
			if len(t.Artists) > 0 {
				routes = append(routes, route{page: pageArtist, id: t.Artists[0].ID})
			}
			if t.Album.ID != 0 {
				routes = append(routes, route{page: pageAlbum, id: t.Album.ID})
			}
		}
	})
	routes = routes[:min(len(routes), 70)]
	for i, r := range routes {
		visit(r)
		if i%10 == 9 {
			s.memMark(fmt.Sprint("pages", i+1), true)
		}
	}
	for i, q := range []string{"周杰伦", "陈奕迅", "林俊杰", "邓紫棋", "五月天", "钢琴", "lofi", "爵士"} {
		s.step(0, func() { a.searchFor(route{page: pageSearch, query: q, kind: netease.SearchSongs}) })
		time.Sleep(3 * time.Second)
		s.step(0, func() { a.pageScroll.ScrollTo(0, 100000, ui.Smooth) })
		time.Sleep(1500 * time.Millisecond)
		s.memMark(fmt.Sprint("search", i), true)
	}
	s.step(0, func() { a.open(route{page: pageHome}) })
	s.memMark("home", true)
	for {
		time.Sleep(5 * time.Second)
		s.memMark("idle", true)
	}
}

// np saves the home page, the daily page and Now Playing.
func (s shotRun) np() {
	a := s.a
	time.Sleep(5 * time.Second)
	s.shot("q-home", a.win)
	s.step(0, func() { a.open(route{page: pageDaily}) })
	time.Sleep(2 * time.Second)
	s.shot("q-daily", a.win)
	s.step(0, func() { a.pl.PlayQueue(a.daily, 0); a.volume = 0.15; a.pl.SetVolume(0.15) })
	time.Sleep(4 * time.Second)
	s.step(0, func() { a.nowPlaying = true })
	time.Sleep(4 * time.Second)
	s.shot("q-np", a.win)
	mygo.RunOnMain(mygo.App.Quit)
}

// artist saves Now Playing, then the page of the artist it credits first, as
// their name opens it, its songs the most popular and the newest.
func (s shotRun) artist() {
	a := s.a
	time.Sleep(5 * time.Second)
	s.step(0, func() { a.volume = 0; a.pl.SetVolume(0); a.pl.PlayQueue(a.daily, 0) })
	time.Sleep(3 * time.Second)
	s.step(0, func() { a.nowPlaying, a.npPane = true, paneLyrics })
	time.Sleep(3 * time.Second)
	s.shot("a-np", a.win)
	s.step(0, func() { a.openArtist(a.pl.Current().Artists[0].ID) })
	time.Sleep(150 * time.Millisecond)
	s.shot("a-loading", a.win)
	time.Sleep(4 * time.Second)
	s.shot("a-artist", a.win)
	s.step(0, func() { a.artistTab = artistLatest; a.loadLatest(a.route.id) })
	time.Sleep(3 * time.Second)
	s.shot("a-latest", a.win)
	mygo.RunOnMain(mygo.App.Quit)
}

// profile saves the listener's own page, and at its foot the artists they follow.
func (s shotRun) profile() {
	a := s.a
	time.Sleep(4 * time.Second)
	s.step(0, func() { a.open(route{page: pageUser, id: a.profile.UserID}) })
	time.Sleep(4 * time.Second)
	s.shot("p-profile", a.win)
	s.step(0, func() { a.pageScroll.ScrollTo(0, 100000, ui.Smooth) })
	time.Sleep(2 * time.Second)
	s.shot("p-follows", a.win)
	mygo.RunOnMain(mygo.App.Quit)
}

// walk saves the pages as the app opens them: home, charts, a playlist, what
// plays, Now Playing, its queue and a search.
func (s shotRun) walk() {
	a := s.a
	time.Sleep(5 * time.Second)
	s.shot("1-home", a.win)
	s.step(0, func() { a.open(route{page: pageCharts}) })
	time.Sleep(time.Second)
	s.shot("2-charts", a.win)
	s.step(0, func() { a.open(route{page: pagePlaylist, id: a.charts[1].ID}) })
	time.Sleep(4 * time.Second)
	s.shot("3-playlist", a.win)
	s.step(0, func() {
		pl := a.playlists[a.charts[1].ID]
		a.volume = 0.15
		a.pl.SetVolume(a.volume)
		a.pl.PlayQueue(pl.Tracks, firstPlayable(pl.Tracks))
	})
	time.Sleep(5 * time.Second)
	s.shot("4-playing", a.win)
	s.step(0, func() { a.nowPlaying = true })
	time.Sleep(4 * time.Second)
	s.shot("6-now-playing", a.win)
	s.step(0, func() { a.npPane = paneQueue })
	time.Sleep(2 * time.Second)
	s.shot("7-queue", a.win)
	s.step(0, func() { a.search("周杰伦") })
	time.Sleep(4 * time.Second)
	s.shot("8-search", a.win)
	mygo.RunOnMain(mygo.App.Quit)
}
