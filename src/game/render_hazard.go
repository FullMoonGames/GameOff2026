package game

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2/vector"
)

// bombWarnTime is how long before the blast the floor shows how far it reaches.
const bombWarnTime = 0.9

// bomb draws a bomb in the air or on the floor: a dark round shell with a hot
// core that blinks faster and brighter as the fuse burns down, and, for the last
// moments, the ground the blast will cover.
func (pn *painter) bomb(p *Projectile) {
	b := bal.Projectiles.Bomb
	g := p.glow()
	if p.Pos.Z > 4 {
		pn.shadow(p.Pos, 8)
	}
	if p.fuse > 0 && p.fuse < bombWarnTime {
		k := 1 - p.fuse/bombWarnTime
		at := Vec3{p.Pos.X, p.Pos.Y, 1}
		pn.floorCircle(at, b.BlastRadius, alpha(colRed, 0.05+0.1*k))
		const n = 32
		for i := range n {
			t0, t1 := float64(i)/n*2*math.Pi, float64(i+1)/n*2*math.Pi
			pn.line(Vec3{at.X + math.Cos(t0)*b.BlastRadius, at.Y + math.Sin(t0)*b.BlastRadius, 1},
				Vec3{at.X + math.Cos(t1)*b.BlastRadius, at.Y + math.Sin(t1)*b.BlastRadius, 1}, 2, alpha(colRed, 0.25+0.5*k))
		}
	}

	x, y, s := pn.cam.project(p.Pos)
	sf := float32(s)
	rate := 2 + 16*g*g
	on := math.Sin(pn.clock*2*math.Pi*rate) > 0
	hot := mix(colRed, colYellow, g)
	if p.Reflected {
		hot = mix(colTeal, colWhite, g)
	}
	hot = pn.drain(hot)

	halo := float32(0.12 + 0.4*g)
	if on {
		halo += 0.25
	}
	vector.FillCircle(pn.dst, x, y, (15+12*float32(g))*sf, alpha(hot, float64(halo)), true)
	vector.FillCircle(pn.dst, x, y, 10*sf, pn.drain(colSurface), true)
	vector.StrokeCircle(pn.dst, x, y, 10*sf, 2, pn.drain(colGrid), true)
	core := 0.55
	if on {
		core = 1
	}
	vector.FillCircle(pn.dst, x, y, (3.5+3*float32(g))*sf, alpha(hot, core), true)
	// The fuse: a short stub with a spark that gets brighter as it burns down.
	vector.StrokeLine(pn.dst, x, y-10*sf, x+4*sf, y-17*sf, 2*sf, pn.drain(colPeach), true)
	vector.FillCircle(pn.dst, x+4*sf, y-17*sf, (2+2*float32(g))*sf, alpha(colYellow, 0.6+0.4*float64(g)), true)
}

// bomberProps draws what a Bomber carries: a bomb in its hand, held back and up
// as it winds up to throw.
func (pn *painter) bomberProps(e *Enemy, pos, atk Vec3) {
	r := bal.Enemies.Bomber
	hold := pos.Add(Vec3{atk.Y * 16, -atk.X * 16, e.Height * 0.42}) // at the hip
	if e.state == stWindup {
		p := 1 - e.timer/max(bal.Enemies.Common.MinWindup, r.Windup)
		hold = pos.Add(Vec3{-atk.X * 12 * p, -atk.Y * 12 * p, e.Height + 6 + 22*p}) // over the head
	} else if e.fireVis > 0 {
		return // it just left the hand
	}
	x, y, s := pn.cam.project(hold)
	sf := float32(s)
	vector.FillCircle(pn.dst, x, y, 9*sf, pn.drain(colSurface), true)
	vector.StrokeCircle(pn.dst, x, y, 9*sf, 2, pn.drain(colPeach), true)
	vector.FillCircle(pn.dst, x, y, 3*sf, alpha(colRed, 0.6+0.4*math.Abs(math.Sin(pn.clock*8))), true)
	vector.StrokeLine(pn.dst, x, y-9*sf, x+3*sf, y-15*sf, 2*sf, pn.drain(colPeach), true)
}

// beamerProps draws a Beamer's lens: a ring on its chest that is dark between
// shots, blinks along with the warning line, and glares while the beam is on.
func (pn *painter) beamerProps(e *Enemy, pos, aim Vec3) {
	r := bal.Enemies.Beamer
	at := pos.Add(Vec3{0, 0, e.Height * 0.68}).Add(aim.Scale(e.Radius))
	x, y, s := pn.cam.project(at)
	sf := float32(s)
	rad, a, c := float32(5), 0.5, pn.drain(colRed)
	switch e.state {
	case stWindup:
		k := 1 - e.timer/max(bal.Enemies.Common.MinWindup, r.BlinkTime)
		rad = float32(5 + 5*k)
		a = 0.4 + 0.6*blink(pn.clock, e.timer, r.LockTime)
	case stStrike:
		rad, a, c = 14, 1, colWhite
		vector.FillCircle(pn.dst, x, y, 22*sf, alpha(colRed, 0.35), true)
	}
	vector.FillCircle(pn.dst, x, y, rad*sf, alpha(c, a), true)
	vector.StrokeCircle(pn.dst, x, y, (rad+3)*sf, 2, pn.drain(colSurface), true)
}

// blink is the on/off flash of a beam's warning line: slow while it is still
// following the hero, much faster once the line has locked.
func blink(clock, left, lock float64) float64 {
	rate := 3.0
	if left <= lock {
		rate = 14
	}
	if math.Sin(clock*2*math.Pi*rate) > 0 {
		return 1
	}
	return 0
}

// beams draws every beam: a blinking thin line while it is being aimed, and a
// bright thick one while it fires. The line is the real path, so a gravity field
// visibly bends it and the coin visibly cuts it short.
func (pn *painter) beams(w *World) {
	l := bal.Projectiles.Laser
	r := bal.Enemies.Beamer
	for _, e := range w.Enemies {
		if e.Kind != Beamer || e.dead || e.inWall() || len(e.beam.pts) < 2 {
			continue
		}
		pts := e.beam.pts
		switch e.state {
		case stWindup:
			on := blink(pn.clock, e.timer, r.LockTime)
			if on == 0 {
				continue
			}
			wd := float32(2.5)
			a := 0.55
			if e.timer <= r.LockTime {
				wd, a = 4, 0.95
			}
			for i := 0; i+1 < len(pts); i++ {
				pn.line(pts[i], pts[i+1], wd*float32(persp(pts[i].Y)), alpha(pn.drain(colRed), a))
			}
		case stStrike:
			k := float32(min(1, e.timer/0.1))
			for i := 0; i+1 < len(pts); i++ {
				sc := float32(persp(pts[i].Y))
				pn.line(pts[i], pts[i+1], float32(l.Width*2.6)*sc, alpha(pn.drain(colRed), 0.28*float64(k)))
				pn.line(pts[i], pts[i+1], float32(l.Width*1.4)*sc, alpha(pn.drain(colPeach), 0.7))
				pn.line(pts[i], pts[i+1], float32(l.Width*0.55)*sc, colWhite)
			}
			end := pts[len(pts)-1]
			x, y, s := pn.cam.project(end)
			vector.FillCircle(pn.dst, x, y, float32(16*s), alpha(colWhite, 0.55), true)
			vector.FillCircle(pn.dst, x, y, float32(8*s), colWhite, true)
		}
	}
}
