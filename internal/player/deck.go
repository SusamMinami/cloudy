package player

import (
	"math"
	"sync"
	"time"

	"github.com/egoist/mygo/audio"
)

// A deck is the last of a track's sound before the audio player: a gain
// that follows a curve set for frames of the track, so that a fade
// happens on the frame it was planned for however far ahead the track
// decodes, where a level set on the audio player as time goes by lands
// where a ticker happens to wake.
//
// Its frames are those of the audio player's source, which Position counts
// in: a track at speed 1, as every song that crosses another is.
type deck struct {
	audio.Decoder
	rate float64
	st   *stretch // what bends the track's speed, nil for none

	mu  sync.Mutex
	pos int64  // the frame read next
	env *curve // the gain, nil for 1
}

// A deckMix is how a deck is shaped through a fade: its gain over n frames
// from frame from, and played at speed from frame from on.
type deckMix struct {
	from, n int64
	gain    func(float64) float64
	speed   float64
}

// A curve is a value over the frames of a track: f at the share of the way
// from frame from to from+n, held at f(0) before and f(1) after.
type curve struct {
	from, n int64
	f       func(u float64) float64
}

func (c *curve) at(frame int64) float64 {
	if c.n <= 0 {
		if frame < c.from {
			return c.f(0)
		}
		return c.f(1)
	}
	u := float64(frame-c.from) / float64(c.n)
	return c.f(min(max(u, 0), 1))
}

// Equal-power halves of a crossing: the two together are as loud as
// either, at every moment, for two songs that do not cancel.
func powerOut(u float64) float64 { return math.Cos(u * math.Pi / 2) }
func powerIn(u float64) float64  { return math.Sin(u * math.Pi / 2) }

func newDeck(d audio.Decoder) *deck {
	return &deck{Decoder: d, rate: float64(d.SampleRate())}
}

// frame is the frame of the deck at t of its track.
func (d *deck) frame(t time.Duration) int64 { return int64(math.Round(t.Seconds() * d.rate)) }

// frames is how many frames of the deck d lasts.
func (d *deck) frames(t time.Duration) int64 { return max(int64(math.Round(t.Seconds()*d.rate)), 0) }

// shape has the gain follow f from frame from for n frames. A curve whose
// start was already read starts with the next frame read instead, whole,
// rather than jump into its middle: late, but without a step.
func (d *deck) shape(from, n int64, f func(float64) float64) {
	d.mu.Lock()
	defer d.mu.Unlock()
	from = max(from, d.pos)
	d.env = &curve{from: from, n: n, f: f}
}

// join shapes the deck as m says. A join whose start was already read
// starts with the next frame read instead, all of it later by as much.
func (d *deck) join(m deckMix) {
	d.mu.Lock()
	defer d.mu.Unlock()
	from := max(m.from, d.pos)
	d.env = &curve{from: from, n: m.n, f: m.gain}
	if d.st != nil && m.speed > 0 && m.speed != 1 {
		d.st.bend(from, m.speed)
	}
}

// unshape puts the gain back to 1 and the speed, if not yet bent, from the
// next frame read.
func (d *deck) unshape() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.env = nil
	if d.st != nil {
		d.st.unbend()
	}
}

// gainAt is the gain at frame, for tests and to tell where a curve stands.
func (d *deck) gainAt(frame int64) float64 {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.env == nil {
		return 1
	}
	return d.env.at(frame)
}

func (d *deck) Read(dst []float32) (int, error) {
	n, err := d.Decoder.Read(dst)
	d.mu.Lock()
	defer d.mu.Unlock()
	frames := n / 2
	if env := d.env; env != nil {
		for i := range frames {
			g := float32(env.at(d.pos + int64(i)))
			dst[2*i] *= g
			dst[2*i+1] *= g
		}
	}
	d.pos += int64(frames)
	return n, err
}

func (d *deck) SetPosition(frame int64) error {
	d.mu.Lock()
	d.pos = frame
	d.mu.Unlock()
	return d.Decoder.SetPosition(frame)
}

func (d *deck) Close() error {
	if c, ok := d.Decoder.(interface{ Close() error }); ok {
		return c.Close()
	}
	return nil
}
