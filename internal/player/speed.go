package player

import "time"

// speed is how fast the track playing plays.
func (p *Player) speed() float64 {
	if p.curSpeed <= 0 {
		return 1
	}
	return p.curSpeed
}

// heard is where in what plays a moment t of the track is: sooner at a
// speed above one.
func (p *Player) heard(t time.Duration) time.Duration {
	return time.Duration(float64(t) / p.speed())
}

// Speed returns how fast the track playing plays.
func (p *Player) Speed() float64 { return p.speed() }

// tellListened tells Listened how long the track playing was listened to, once a
// load: as it ends, or as the listener moves on.
func (p *Player) tellListened(ended bool) {
	if p.Listened == nil || p.track == nil || p.out == nil || p.heardGen == p.gen {
		return
	}
	p.heardGen = p.gen
	p.Listened(*p.track, p.Position(), ended)
}
