package player

import (
	"testing"

	"netease-music-mygo/internal/lyrics"
	"netease-music-mygo/internal/netease"
)

// A cloud drive song with no lyrics on NetEase is looked for elsewhere; a
// catalog song with none is not.
func TestCloudSongWithoutLyricsLooksElsewhere(t *testing.T) {
	old := MoreWords
	defer func() { MoreWords = old }()
	MoreWords = func(netease.Track) []lyrics.Line { return nil }
	cloud := netease.Track{ID: 9, Privilege: &netease.Privilege{Cs: true}}
	if !wantsFoundLyrics(cloud, nil) {
		t.Error("cloud song not looked for")
	}
	if wantsFoundLyrics(netease.Track{ID: 9}, nil) {
		t.Error("catalog song looked for")
	}
	if wantsFoundLyrics(cloud, []lyrics.Line{{Text: "x"}}) {
		t.Error("looked for though it has lyrics")
	}
}
