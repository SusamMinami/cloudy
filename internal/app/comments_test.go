package app

import (
	"testing"
	"time"

	"netease-music-mygo/internal/netease"
)

// The count over the comments' drawer holds the last song's while the
// next one's loads, for it to roll from one to the other, and goes once
// the next song turns out to have none.
func TestCommentCountHoldsWhileLoading(t *testing.T) {
	a, tt, _ := coverApp(t)
	a.npComments = true
	a.comments = commentState{track: 2, loaded: true, total: 128}
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	a.pl.Next()
	a.comments = commentState{track: 3, loading: true}
	tt.Frame()
	if _, ok := tt.Find("评论 128"); !ok {
		t.Fatal("the count went as the next song's loads")
	}
	a.comments.loading, a.comments.loaded, a.comments.total = false, true, 96
	tt.Frame()
	if _, ok := tt.Find("评论 96"); !ok {
		t.Error("the count did not change once loaded")
	}
	a.pl.Next()
	a.comments = commentState{track: 1, loaded: true}
	tt.Advance(time.Second)
	tt.Frame()
	if _, ok := tt.Find("评论"); !ok {
		t.Error("a song without comments shows a count")
	}
}

// 赞 on a comment likes it at once, counting the listener in where it is
// hot and where it is latest, and asks NetEase to; again, it unlikes it.
func TestLikeComment(t *testing.T) {
	type call struct {
		thread string
		id     int64
		like   bool
	}
	calls := make(chan call, 4)
	likeComment = func(thread string, id int64, like bool) error { calls <- call{thread, id, like}; return nil }
	defer func() { likeComment = netease.LikeComment }()
	a, tt, _ := coverApp(t)
	a.profile = &netease.Profile{UserID: 1}
	cm := netease.Comment{ID: 9, Content: "好听", LikedCount: 41}
	a.comments = commentState{track: 2, thread: "R_SO_4_2", loaded: true, total: 1, hot: []netease.Comment{cm}, latest: []netease.Comment{cm}}
	a.npComments = true
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	if err := tt.Click("赞"); err != nil {
		t.Fatal(err)
	}
	if c := wait(t, calls, "the like"); c != (call{"R_SO_4_2", 9, true}) {
		t.Errorf("asked NetEase for %+v", c)
	}
	for _, cm := range []netease.Comment{a.comments.hot[0], a.comments.latest[0]} {
		if !cm.Liked || cm.LikedCount != 42 {
			t.Fatalf("liked %v by %d", cm.Liked, cm.LikedCount)
		}
	}
	tt.Frame()
	if err := tt.Click("取消赞"); err != nil {
		t.Fatal(err)
	}
	if c := wait(t, calls, "the unlike"); c.like {
		t.Error("liked again")
	}
	for _, cm := range []netease.Comment{a.comments.hot[0], a.comments.latest[0]} {
		if cm.Liked || cm.LikedCount != 41 {
			t.Errorf("unliked: liked %v by %d", cm.Liked, cm.LikedCount)
		}
	}
}

// The comments' drawer comes out over the lyrics only: over another pane
// it goes, and it comes back with the lyrics; its button there brings the
// lyrics with it (the owner, 2026-12-01: it stayed out over the queue).
func TestCommentsDrawerOnlyOverLyrics(t *testing.T) {
	a, tt, _ := coverApp(t)
	a.comments = commentState{track: 2, loaded: true, total: 3}
	a.npComments, a.npPane = true, paneLyrics
	tt.Advance(time.Second)
	tt.Frame()
	if _, ok := tt.Find("收起评论"); !ok {
		t.Fatal("the drawer is not out over the lyrics")
	}
	a.npPane = paneQueue
	tt.Advance(time.Second)
	tt.Frame()
	if a.npCommentsOut() || a.npDrawer > 0.01 {
		t.Errorf("over the queue the drawer is out (%.2f)", a.npDrawer)
	}
	a.npPane = paneLyrics
	if !a.npCommentsOut() {
		t.Error("back on the lyrics, the drawer stays away")
	}
}

// The field to write a comment in sits under the comments, at the bottom of
// the pane, not over the top of them.
func TestCommentComposerUnderTheComments(t *testing.T) {
	a, tt, _ := coverApp(t)
	a.profile = &netease.Profile{UserID: 1}
	best := netease.Comment{ID: 8, Content: "精彩的一条"}
	best.User.Nickname = "甲"
	a.comments = commentState{track: 2, thread: "R_SO_4_2", loaded: true, total: 1, hot: []netease.Comment{best}}
	a.npComments = true
	tt.Advance(time.Second)
	tt.Frame()
	row, ok := tt.Find("精彩的一条")
	if !ok {
		t.Fatal("the comment does not show")
	}
	in, ok := tt.Find("发表评论")
	if !ok {
		t.Fatal("no field to write a comment in")
	}
	if in.Y < row.Y+row.H {
		t.Errorf("the field is over the comment: field at %.0f, comment at %.0f–%.0f", in.Y, row.Y, row.Y+row.H)
	}
}

// The drawer shows the best comments, or, chosen, the latest; a thread
// with no best ones shows the latest without a choice, and a comment
// written shows among the latest.
func TestCommentsBestOrLatest(t *testing.T) {
	a, tt, _ := coverApp(t)
	best := netease.Comment{ID: 8, Content: "精彩的一条"}
	best.User.Nickname = "甲"
	late := netease.Comment{ID: 9, Content: "刚写的一条"}
	late.User.Nickname = "乙"
	a.comments = commentState{track: 2, thread: "R_SO_4_2", loaded: true, total: 2,
		hot: []netease.Comment{best}, latest: []netease.Comment{late}}
	a.npComments = true
	tt.Advance(time.Second)
	tt.Frame()
	if _, ok := tt.Find("精彩的一条"); !ok {
		t.Fatal("the best do not show first")
	}
	if _, ok := tt.Find("刚写的一条"); ok {
		t.Error("the latest show among the best")
	}
	if err := tt.Click("最新"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	tt.Frame()
	if _, ok := tt.Find("刚写的一条"); !ok {
		t.Fatal("最新 does not show the latest")
	}
	if _, ok := tt.Find("精彩的一条"); ok {
		t.Error("the best show among the latest")
	}

	none := commentState{loaded: true, latest: []netease.Comment{late}}
	if !none.showsNewest() || none.choosable() {
		t.Error("a thread without best comments offers a choice")
	}
}
