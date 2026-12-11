package app

import (
	"testing"
	"time"
)

// Closing Now Playing must not start the pages' light over: their clock is
// kept, and only Now Playing's own canvas goes.
func TestStopFlowKeepsThePagesClock(t *testing.T) {
	a := newTestApp()
	start := time.Unix(1700000000, 0)
	a.backdropCache.pageAt = start
	a.backdropCache.flowAt = start.Add(2 * time.Second)
	a.backdropCache.stopFlow()
	if !a.backdropCache.pageAt.Equal(start) {
		t.Fatalf("the pages' clock went with the canvas: %v", a.backdropCache.pageAt)
	}
	if !a.backdropCache.flowAt.IsZero() {
		t.Fatalf("Now Playing's own clock stayed: %v", a.backdropCache.flowAt)
	}
}
