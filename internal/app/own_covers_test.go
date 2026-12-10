package app

import (
	"bytes"
	"image"
	"image/png"
	"path/filepath"
	"testing"

	"netease-music-mygo/internal/netease"
)

func testPNG(t *testing.T) []byte {
	var b bytes.Buffer
	png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 4, 4)))
	return b.Bytes()
}

// A playlist's chosen cover is the one it shows everywhere.
func TestOwnCoverForPlaylist(t *testing.T) {
	a := newTestApp()
	a.settings = defaultSettings()
	a.settings.path = filepath.Join(t.TempDir(), "settings.json")
	a.useOwnCovers()
	defer func() { netease.PlaylistCover = nil }()
	pl := &netease.Playlist{ID: 42, CoverURL: "https://p1.music.126.net/x.jpg"}
	if err := a.setOwnCover(ownPlaylistKey(42), testPNG(t), ".png"); err != nil {
		t.Fatal(err)
	}
	if got := pl.Cover(); filepath.Dir(got) != a.ownCoversDir() {
		t.Fatalf("playlist shows %q", got)
	}
	a.resetOwnCover(ownPlaylistKey(42))
	if pl.Cover() != pl.CoverURL {
		t.Fatal("not back to NetEase's")
	}
}
