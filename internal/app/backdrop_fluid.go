package app

import (
	"log"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
)

// The backdrop of Now Playing can flow rather than stay still: the cover's
// colors as lights on slow orbits, the light itself carried by a noise of
// its own so that it billows instead of sliding, the whole of it painted on
// the GPU in one pass (backdrop_fluid.txt is the shader), at the pace the
// listener chose. Software rendering keeps the still backdrop, as a shader
// is a pass of the GPU's.

// flowShader is the backdrop's shader, compiled the first time a backdrop
// flows; nil if it did not.
var flowShader = sync.OnceValue(func() *shader.Shader {
	s, err := shader.Compile(flowSource)
	if err != nil {
		log.Println("backdrop:", err)
		return nil
	}
	return s
})

const flowSource = `package main

var Time float
var Speed float
var Amount float
var Deep vec4
var A vec4
var B vec4
var C vec4

func hash(p vec2) float {
	return fract(sin(dot(p, vec2(127.1, 311.7))) * 43758.5453)
}

func noise(p vec2) float {
	i := floor(p)
	f := fract(p)
	u := f * f * (3.0 - 2.0*f)
	a := hash(i)
	b := hash(i + vec2(1, 0))
	c := hash(i + vec2(0, 1))
	d := hash(i + vec2(1, 1))
	return mix(mix(a, b, u.x), mix(c, d, u.x), u.y)
}

func fbm(p vec2) float {
	v := 0.0
	amp := 0.5
	for i := 0; i < 4; i++ {
		v += amp * noise(p)
		p = p*2.03 + vec2(1.7, 9.2)
		amp *= 0.5
	}
	return v
}

func spark(p vec2, c vec2, s float) float {
	return exp(-dot(p-c, p-c) * s)
}

func Fragment(dst vec4, pos vec2) vec4 {
	size := rectSize()
	uv := pos / size
	aspect := size.x / size.y
	q := vec2(uv.x*aspect, uv.y)
	rate := 0.05 + 0.13*Speed
	t := Time * rate
	w := q * vec2(1.15, 1.5)
	n1 := fbm(w*1.25 + vec2(t*1.6, -t))
	n2 := fbm(w*1.05 + vec2(5.2, 1.3) + vec2(-t*0.9, t*0.7))
	p := w + (vec2(n1, n2) - vec2(0.5, 0.5)) * 0.85
	base := Deep.rgb * (1.1 - 0.4*uv.y)
	l1 := vec2(0.30 + 0.16*sin(t*2.1), 0.34 + 0.13*cos(t*1.7))
	l2 := vec2(0.74 + 0.15*cos(t*1.3), 0.24 + 0.16*sin(t*1.1))
	l3 := vec2(0.55 + 0.22*sin(t*0.9+1.7), 0.66 + 0.15*cos(t*1.5))
	light := Amount
	c := base
	c += A.rgb * spark(p, l1, 1.5) * (0.06 + 0.30*light)
	c += B.rgb * spark(p, l2, 2.4) * (0.05 + 0.22*light)
	c += C.rgb * spark(p, l3, 3.4) * (0.03 + 0.14*light)
	c += A.rgb * max(fbm(p*2.6 + vec2(t*2.2, 0.0)) - 0.55, 0.0) * (0.05 + 0.18*light)
	g := (hash(pos*1.31 + vec2(0.7, 3.3)) - 0.5) * 0.006
	c += vec3(g, g, g)
	c *= 1.0 - 0.18*uv.y
	return vec4(c, 1.0)
}
`

// catchesUp takes the song's color in over the one before's, which fades
// out over backdropFade, and says what the backdrop paints now.
func (bd *backdropCache) catchesUp(now time.Time, tint ui.Color) ui.Color {
	if bd.tint != tint {
		// Another song: its colors come in over the last one's, as the
		// still backdrop's did.
		bd.flowFrom, bd.fadeAt = bd.tint, now
		bd.flowAt, bd.tint = now, tint
	}
	if bd.flowAt.IsZero() {
		bd.flowAt, bd.tint = now, tint
	}
	k := float32(now.Sub(bd.fadeAt)) / float32(backdropFade)
	if bd.fadeAt.IsZero() || k >= 1 {
		return tint
	}
	k = 1 - (1-k)*(1-k)*(1-k)
	return bd.flowFrom.Mix(tint, k)
}

// fluidBackdrop paints the backdrop as it flows, of the cover's color tint.
func (a *app) fluidBackdrop(c *ui.Context, tint ui.Color, opacity float32) {
	sh := flowShader()
	if sh == nil || a.flowBroken {
		a.stillBackdrop(c, nil, tint, opacity)
		return
	}
	// A shader the card would not take shows the still backdrop from then
	// on, rather than a window that paints nothing.
	defer func() {
		if r := recover(); r != nil {
			a.flowBroken = true
			log.Println("backdrop:", r)
		}
	}()
	ui.Box(c).Absolute().Top(0).Left(0).Right(0).Bottom(0).PassThrough().Opacity(opacity).Draw(func(p *ui.Painter, r ui.Rect) {
		bd := &a.backdropCache
		now := p.Now()
		brought := bd.catchesUp(now, tint)
		top, foot := backdropColors(brought)
		drift := float32(now.Sub(bd.flowAt).Seconds())
		sh.Draw(p, r, shader.Options{Uniforms: map[string]any{
			"Time":   drift,
			"Speed":  float32(a.settings.FluidSpeed),
			"Amount": float32(a.settings.FluidAmount),
			"Deep":   foot,
			"A":      brought,
			"B":      top,
			"C":      brought.Mix(ui.Hex("#ffffff"), 0.7),
		}})
		p.AnimationFrame()
	})
}

// pageFlow paints a page's backdrop as it flows, in the colors of what is
// playing, so that every page shows the same light rather than a still wash.
// Slower than Now Playing's own: a page is read, not watched.
func (a *app) pageFlow(p *ui.Painter, r ui.Rect, tint ui.Color) {
	sh := flowShader()
	if sh == nil {
		return
	}
	bd := &a.backdropCache
	now := p.Now()
	if bd.pageAt.IsZero() {
		bd.pageAt = now
	}
	if f := flowLog(); f != nil {
		// The clock the shader is given goes with the line: a flow that
		// starts over shows in it as a fall back to nought.
		f.WriteString(now.Format("15:04:05.000") + " t=" + strconv.FormatFloat(now.Sub(bd.pageAt).Seconds(), 'f', 3, 64) + "\n")
	}
	top, foot := backdropColors(tint)
	sh.Draw(p, r, shader.Options{Uniforms: map[string]any{
		"Time":   float32(now.Sub(bd.pageAt).Seconds()),
		"Speed":  float32(a.settings.FluidSpeed),
		"Amount": float32(a.settings.FluidAmount),
		"Deep":   foot,
		"A":      tint,
		"B":      top,
		"C":      tint.Mix(ui.Hex("#ffffff"), 0.7),
	}})
	p.AnimationFrameRate(30)
}

// flowLog is where every frame of the page's light is written, with NM_FLOWLOG.
var flowLogOnce sync.Once
var flowLogFile *os.File

func flowLog() *os.File {
	flowLogOnce.Do(func() {
		name := os.Getenv("NM_FLOWLOG")
		if name == "" {
			return
		}
		f, err := os.OpenFile(name, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
		if err == nil {
			flowLogFile = f
		}
	})
	return flowLogFile
}
