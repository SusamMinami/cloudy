package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

func TestFlowShaderCompiles(t *testing.T) {
	if _, err := shader.Compile(flowSource); err != nil {
		t.Fatal(err)
	}
}

// The flowing backdrop takes a song's colors in over the last one's, over
// backdropFade, and keeps the song's own after that.
func TestFluidBackdropFadesASong(t *testing.T) {
	var bd backdropCache
	faded := ui.RGB(200, 40, 40)
	song := ui.RGB(40, 40, 200)
	at := time.Unix(1000, 0)
	bd.catchesUp(at, faded)
	if got := bd.catchesUp(at.Add(backdropFade/2), song); got == song {
		t.Fatal("the song before's color did not fade in between the two")
	}
	if got := bd.catchesUp(at.Add(backdropFade*2), song); got != song {
		t.Fatal("the color of the song before's still paints after the fade")
	}
}
