package player

import (
	"os"
	"path/filepath"
	"testing"

	"netease-music-mygo/internal/netease"
)

// Moving the cache keeps songs in the new folder and drops those kept in
// the old one, leaving other files there alone.
func TestCacheMoves(t *testing.T) {
	old, to := t.TempDir(), t.TempDir()
	c := NewCache(old, 1<<30)
	for _, name := range []string{"1-exhigh.mp3", "1-exhigh.json"} {
		os.WriteFile(filepath.Join(old, name), []byte("x"), 0o600)
	}
	mine := filepath.Join(old, "notes.txt")
	os.WriteFile(mine, []byte("keep"), 0o600)
	c.SetDir(to)
	if c.Dir() != to {
		t.Fatalf("dir %q", c.Dir())
	}
	if _, err := os.Stat(filepath.Join(old, "1-exhigh.mp3")); err == nil {
		t.Error("the old cache's song stayed")
	}
	if _, err := os.Stat(mine); err != nil {
		t.Error("a file not the cache's was removed")
	}
	if f := c.part(&netease.Stream{Size: 10}); f == nil || filepath.Dir(f.Name()) != to {
		t.Fatalf("a song comes into %v", f)
	} else {
		f.Close()
	}
}
