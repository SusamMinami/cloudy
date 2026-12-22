package app

import (
	"time"

	"github.com/egoist/mygo/ui"

	"netease-music-mygo/internal/netease"
)

// These load a page of a thread's comments, and like a comment or unlike
// it, with NetEase; tests replace them.
var (
	threadComments = netease.ThreadComments
	likeComment    = netease.LikeComment
)

// commentState is the comments of a thread, the song's or episode's Now
// Playing shows, or those of what a page is about (ui_social.go): the hot
// ones, and the latest, loaded a page at a time as they scroll.
type commentState struct {
	track   int64  // the song, for Now Playing's
	thread  string // whose comments they are, as NetEase names it
	hot     []netease.Comment
	latest  []netease.Comment
	total   int
	more    bool
	loaded  bool
	loading bool
	err     string
	scroll  ui.ScrollState
	draft   commentDraft // the comment being written
	// newest shows the latest comments in place of the best: the
	// drawer's 精彩 / 最新. A thread with no best ones shows the latest.
	newest    bool
	swapped   bool           // the listener chose one or the other, which comes in
	scrollNew ui.ScrollState // where the latest are scrolled to
}

// commentViews are the drawer's two lists of comments.
var commentViews = []string{"精彩", "最新"}

// showsNewest reports whether the latest comments show, rather than the best.
func (cs *commentState) showsNewest() bool { return cs.newest || cs.loaded && len(cs.hot) == 0 }

// choosable reports whether there is a choice of best or latest to make.
func (cs *commentState) choosable() bool { return len(cs.hot) > 0 }

// showNewest shows the latest comments, or the best.
func (cs *commentState) showNewest(on bool) {
	if cs.newest != on {
		cs.newest, cs.swapped = on, true
	}
}

// commentPage is how many comments a page loads.
const commentPage = 30

// commentsFor makes the comments those of tr, loading their first page
// once it changed: Now Playing does it as it shows, for the count on the
// pane's tab.
func (a *app) commentsFor(tr *netease.Track) *commentState {
	cs := &a.comments
	if cs.track != tr.ID {
		*cs = commentState{track: tr.ID, thread: tr.Thread()}
		a.loadComments(cs)
	}
	return cs
}

// loadComments loads the next page of comments of cs.
func (a *app) loadComments(cs *commentState) {
	if cs.loading {
		return
	}
	thread, offset := cs.thread, len(cs.latest)
	cs.loading, cs.err = true, ""
	go func() {
		page, err := threadComments(thread, offset, commentPage)
		a.post(func() {
			if cs.thread != thread {
				return
			}
			cs.loading = false
			if err != nil {
				cs.err = "评论加载失败"
				return
			}
			cs.loaded = true
			if offset == 0 {
				cs.hot = page.Hot
			}
			// New comments shift the pages: those already shown come again.
			seen := make(map[int64]bool, len(cs.latest))
			for _, cm := range cs.latest {
				seen[cm.ID] = true
			}
			for _, cm := range page.Latest {
				if !seen[cm.ID] {
					cs.latest = append(cs.latest, cm)
				}
			}
			cs.total, cs.more = page.Total, page.More && len(page.Latest) > 0
		})
	}()
}

// commentsTab names the comments' pane, with how many there are.
func (a *app) commentsTab() string {
	if n := a.commentCount(); n > 0 {
		return "评论 " + count(n)
	}
	return "评论"
}

// commentCount is the count the comments' tab shows: the last song's
// while the next one's loads, so that it rolls from one to the other.
func (a *app) commentCount() int {
	switch cs := &a.comments; {
	case cs.loaded:
		return cs.total
	case cs.err != "":
		return 0
	}
	return a.tabCount.n
}

// rollCount is rollText in the size of the comments' count.
func rollCount(c *ui.Context, st *rollState, n int, text string, fg ui.Color) {
	rollText(c, st, n, text, fg, 13)
}

type commentKey struct {
	hot bool
	id  int64
}

// commentsPane lists the comments of cs: the hot ones, then the latest,
// which load on as they scroll into view, with the field to write a
// comment in under them.
// It is on the drawer, a pane that takes the theme (the user, 1.3.7-test.6),
// in the drawer's ink.
func (a *app) commentsPane(c *ui.Context, cs *commentState) {
	a.commentList(c, cs)
	// The field to write a comment in sits under the comments: at the top
	// it pushed down what the listener came to read.
	a.commentComposer(c, cs)
}

// commentList is the hot and the latest comments of cs: the skeleton while
// they load, what says there are none, or the scrolling lists.
func (a *app) commentList(c *ui.Context, cs *commentState) {
	ink := a.cmInk()
	if len(cs.hot) == 0 && len(cs.latest) == 0 {
		if cs.loading || !cs.loaded && cs.err == "" {
			a.mk.comments = time.Now() // what comes in place of the skeleton fades in
			ui.Column(c).Grow(1).Padding(4, 8, 0, 0).Gap(2).Children(func() {
				s := a.cmShimmer(c)
				s.text(c, 13, 1.3).Width(56).Margin(18, 12, 6, 12)
				commentSkeleton(c, s, 6)
			})
			return
		}
		ui.Column(c).Grow(1).Center().Gap(14).Children(func() {
			switch {
			case cs.err != "":
				ui.Text(c, cs.err).FontSize(15).TextColor(ink.Alpha(0.5))
				if pillButton(c.Key("retry"), iconComment, "重试", ink.Alpha(0.14), ink).Clicked() {
					a.loadComments(cs)
				}
			default:
				ui.Icon(c, iconComment).Size(40, 40).TextColor(ink.Alpha(0.3))
				ui.Text(c, "还没有评论，快来抢沙发").FontSize(17).FontWeight(600).TextColor(ink.Alpha(0.45))
			}
		})
		return
	}
	now := c.Now()
	// The best and the latest are lists of their own, each scrolled where
	// it was left: the one chosen fades in, what it holds rising a little,
	// as a settings category does.
	newest := cs.showsNewest()
	key, at := "comments", &cs.scroll
	if newest && cs.choosable() {
		key, at = "comments-new", &cs.scrollNew
	}
	scroll := ui.Scroll(c.Key(key)).Grow(1).TrackScroll(at).Padding(4, 8, 8, 0)
	if cs.swapped {
		a.enterAfterPaint(scroll, ui.Pose{Fade: 1}, motionSwap)
	}
	if !newest {
		scroll.Children(func() {
			col := ui.Column(c).Gap(2)
			if cs.swapped {
				a.enterAfterPaint(col, ui.Pose{Y: 8}, motionSwap)
			}
			col.Children(func() {
				// Over a copy: a row's delete takes its comment out of the
				// lists as the rows are built (removeComment), which read
				// past their new ends crashed the app.
				hot := cs.hot
				for i := range hot {
					a.commentRow(c.Key(commentKey{true, hot[i].ID}), cs, &hot[i], now)
				}
				ui.Row(c.Key("foot")).Height(56).Center().Children(func() {
					more := ui.ButtonBase(c.Key("to-newest")).Padding(6, 14).Radius(999).FocusRing(false).Label("查看最新评论")
					a.pressPose(more, 0.96)
					veil := a.inkOn(false).hover
					if !more.Hovered() {
						veil = veil.Alpha(0)
					}
					more.Background(more.AnimateColor("bg", veil, motionHover))
					more.Children(func() {
						ui.Text(c, "查看最新评论").FontSize(12.5).FontWeight(600).TextColor(ink.Alpha(0.6))
					})
					if more.Clicked() {
						cs.showNewest(true)
					}
				})
			})
		})
		return
	}
	var end ui.Rect
	scroll.Children(func() {
		col := ui.Column(c).Gap(2)
		if cs.swapped {
			a.enterAfterPaint(col, ui.Pose{Y: 8}, motionSwap)
		}
		col.Children(func() {
			latest := cs.latest
			// A comment deleted leaves where it was, those after it
			// closing up (list_leave.go).
			list := "comments:" + cs.thread
			keys := make([]any, len(latest))
			for i := range latest {
				keys[i] = latest[i].ID
			}
			leaving := a.keyedRowsLeaving(c, list, cs.thread, keys, func(i int) any { return latest[i] }, 10)
			for _, l := range leaving {
				cm := l.item.(netease.Comment)
				l.draw = func(c *ui.Context) { a.commentRow(c.Key("row"), cs, &cm, now) }
			}
			for r := range len(latest) + len(leaving) {
				i, gone := leaveRow(leaving, r)
				if gone != nil {
					a.leaveGhost(c, leaving, gone, 2)
					continue
				}
				id := latest[i].ID
				row := ui.Column(c.Key(commentKey{false, id}))
				if y := a.leaveShift(leaving, i, 2, now); y > 0 {
					row.Translate(0, y)
				}
				row.Children(func() { a.commentRow(c.Key("row"), cs, &latest[i], now) })
				a.keyedRowLaid(list, id, row.LayoutBounds().H)
			}
			if cs.loading {
				a.mk.comments = time.Now()
				commentSkeleton(c.Key("more"), a.cmShimmer(c), 2)
			}
			ui.Row(c.Key("foot")).Height(56).Center().Children(func() {
				switch {
				case cs.loading:
				case cs.err != "":
					retry := ui.ButtonBase(c.Key("retry")).Padding(6, 14).Radius(999).Background(ink.Alpha(0.1)).Label("重试")
					retry.Children(func() {
						ui.Text(c, "加载失败，点按重试").FontSize(12.5).TextColor(ink.Alpha(0.7))
					})
					if retry.Clicked() {
						a.loadComments(cs)
					}
				case !cs.more:
					ui.Text(c, "没有更多评论了").FontSize(12).TextColor(ink.Alpha(0.35))
				}
			})
			end = ui.Box(c.Key("end")).Height(0).Bounds()
		})
	})
	// The next page, once the foot is within a screen of coming into view.
	if box := scroll.Bounds(); cs.more && !cs.loading && cs.err == "" && end.W > 0 && end.Y < box.Y+box.H*2 {
		a.loadComments(cs)
	}
}

func commentHeading(c *ui.Context, title string) { commentHeadingIn(c, title, white) }

// commentHeadingIn is commentHeading in ink.
func commentHeadingIn(c *ui.Context, title string, ink ui.Color) {
	ui.Text(c, title).FontSize(13).FontWeight(700).TextColor(ink.Alpha(0.55)).LetterSpacing(0.2).Padding(18, 12, 6, 12)
}

// commentRow is a comment: who wrote it, what, and what it replies to,
// when, from where, and how many liked it, with a thumb to like it too.
func (a *app) commentRow(c *ui.Context, cs *commentState, cm *netease.Comment, now time.Time) {
	ink := a.cmInk()
	row := ui.Row(c).Padding(12).Gap(12).Radius(14).AlignItems(ui.Start)
	a.commentIn(row)
	row.Children(func() {
		a.avatar(c, cm.User.AvatarURL, 34, ink.Alpha(0.1))
		ui.Column(c).Grow(1).Shrink(1).MinWidth(0).Gap(6).Children(func() {
			ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Text(c, cm.User.Nickname).FontSize(13).FontWeight(600).TextColor(ink.Alpha(0.6)).SingleLine().Shrink(1).MinWidth(0)
				ui.Spacer(c)
				a.commentDelete(c, cs, cm)
				a.commentLike(c.Key("like"), cs, cm)
			})
			ui.Text(c, cm.Content).FontSize(15).LineHeight(1.55).TextColor(ink.Alpha(0.92))
			if len(cm.BeReplied) > 0 {
				r := cm.BeReplied[0]
				if r.Content == "" {
					r.Content = "该评论已删除"
				}
				ui.Box(c).Padding(8, 12).Radius(14).Background(ink.Alpha(0.07)).Children(func() {
					ui.RichText(c,
						ui.Span{Text: "@" + r.User.Nickname + "：", Color: ink.Alpha(0.75), Weight: 600},
						ui.Span{Text: r.Content, Color: ink.Alpha(0.6)},
					).FontSize(13).LineHeight(1.5).MaxLines(3)
				})
			}
			meta := ago(time.UnixMilli(cm.Time), now)
			if loc := cm.IPLocation.Location; loc != "" {
				meta += " · " + loc
			}
			ui.Text(c, meta).FontSize(11.5).TextColor(ink.Alpha(0.38))
		})
	})
}

// commentLike is a comment's thumb, with how many liked it, which likes it
// or unlikes it: in red once liked.
func (a *app) commentLike(c *ui.Context, cs *commentState, cm *netease.Comment) {
	ink := a.cmInk()
	label, fg := "赞", ink.Alpha(0.42)
	if cm.Liked {
		label, fg = "取消赞", a.pal.accent
	}
	b := ui.ButtonBase(c).Gap(4).Padding(3, 6).Margin(-3, -6).Radius(999).AlignItems(ui.Center).FocusRing(false).Label(label)
	if b.Hovered() && !cm.Liked {
		fg = ink.Alpha(0.75)
	}
	b.TextColor(b.AnimateColor("fg", fg, motionHover))
	b.Children(func() {
		icon := iconThumb
		if cm.Liked {
			icon = iconThumbFill
		}
		ui.Icon(c, icon).Size(13, 13)
		if cm.LikedCount > 0 {
			ui.Text(c, count(cm.LikedCount)).FontSize(12).FontFeatures("tnum")
		}
	})
	if b.Clicked() {
		a.toggleCommentLike(cs, cm.ID)
	}
}

// toggleCommentLike likes a comment, or unlikes it, at once in the app and
// then with NetEase, which may refuse: it goes back then. Signed out, it
// asks the listener to sign in.
func (a *app) toggleCommentLike(cs *commentState, id int64) {
	if a.profile == nil {
		a.openLogin()
		return
	}
	thread, like := cs.thread, true
	if cm := cs.find(id); cm != nil {
		like = !cm.Liked
	}
	cs.setLiked(id, like)
	go func() {
		err := likeComment(thread, id, like)
		a.post(func() {
			if err != nil && cs.thread == thread {
				cs.setLiked(id, !like)
				a.toast = "操作失败，请稍后再试"
			}
		})
	}()
}

// find returns the comment id, hot or latest, or nil.
func (cs *commentState) find(id int64) *netease.Comment {
	for _, list := range [][]netease.Comment{cs.hot, cs.latest} {
		for i := range list {
			if list[i].ID == id {
				return &list[i]
			}
		}
	}
	return nil
}

// setLiked marks the comment id liked, or not, counting the listener in or
// out, both where it is hot and where it is latest.
func (cs *commentState) setLiked(id int64, like bool) {
	for _, list := range [][]netease.Comment{cs.hot, cs.latest} {
		for i := range list {
			if cm := &list[i]; cm.ID == id && cm.Liked != like {
				cm.Liked = like
				if like {
					cm.LikedCount++
				} else {
					cm.LikedCount = max(cm.LikedCount-1, 0)
				}
			}
		}
	}
}
