package app

import (
	"encoding/json"
	"testing"
	"time"
)

// What 歌曲过渡 was set to before 关闭 stays as it was.
func TestTransitionSettings(t *testing.T) {
	var s settings
	if err := json.Unmarshal([]byte(`{"crossfade":true,"crossfadeSec":5}`), &s); err != nil {
		t.Fatal(err)
	}
	a := &app{settings: s}
	if a.settings.transition() != transitionFade || a.crossfade() != 5*time.Second {
		t.Fatalf("kept as %d, %v", a.settings.transition(), a.crossfade())
	}
	a.settings.setTransition(transitionOff)
	if a.crossfade() != 0 {
		t.Fatal("off, and still fading")
	}
	a.settings.setTransition(transitionFade)
	if a.crossfade() != 5*time.Second {
		t.Fatal("fading, and not by a set length")
	}
}
