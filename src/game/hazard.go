package game

import "math/rand/v2"

// Two regular enemies that attack from range with something other than a bullet:
//
//   - the Bomber lobs bombs in an arc. A bomb glows brighter as its fuse burns
//     down and then blows up whatever is near it. Momentum throws it away (and it
//     goes off on the first enemy it touches), the coin stops it, a gravity field
//     drags it around, and a black hole sets it off in the middle of its prey.
//   - the Beamer fires a laser. The beam blinks along its line first, tracks the
//     hero until just before it fires, and then burns for a moment. Momentum does
//     nothing to a beam. The coin stops it (and wears down while it does), and a
//     gravity field bends it: a black hole swallows what reaches its centre.

// beamEnd is what stopped a beam.
type beamEnd int

const (
	beamWall beamEnd = iota // it reached a wall
	beamCoin                // the coin stopped it
	beamHole                // a black hole swallowed it
)

// beamState is a Beamer's current line.
type beamState struct {
	dir     Vec3    // flat unit vector the beam leaves along (it bends after that)
	pts     []Vec3  // the beam's path, from the emitter to where it stops
	end     beamEnd // what stopped it
	hitDone bool    // the hero has been hit (or has dodged) by this beam
	paid    bool    // the coin or the hole has been credited for stopping it
}

// beamStep is how far apart the points of a beam's path are.
const beamStep = 12.0

// beamOrigin is where the beam leaves the emitter: its chest, a little ahead.
func (e *Enemy) beamOrigin(dir Vec3) Vec3 {
	return Vec3{e.Pos.X, e.Pos.Y, e.Pos.Z + e.Height*0.68}.Add(dir.Scale(e.Radius + 6))
}

// beamPath traces a beam from `from` along the flat direction dir. A gravity field
// bends it toward (or, white, away from) its centre; the coin stops it; a black
// hole swallows it; otherwise it runs on to the wall.
func (w *World) beamPath(from, dir Vec3) ([]Vec3, beamEnd) {
	l := bal.Projectiles.Laser
	pts := []Vec3{from}
	p, d := from, dir
	g := w.Grav
	for travelled := 0.0; travelled < l.Range; travelled += beamStep {
		if g.open() {
			to := Vec3{g.Pos.X - p.X, g.Pos.Y - p.Y, 0}
			dist := to.FlatLen()
			if !g.Push && dist < l.AbsorbRadius {
				return append(pts, Vec3{g.Pos.X, g.Pos.Y, p.Z}), beamHole
			}
			if a := g.accel(dist) / bal.Powers.Gravity.PeakAccel; a > 0 {
				want := to.FlatNorm()
				if g.Push {
					want = want.Scale(-1)
				}
				d = d.Add(want.Scale(l.Bend * a)).FlatNorm()
			}
		}
		p = p.Add(d.Scale(beamStep))
		if p.X < 0 || p.X > RoomW || p.Y < 0 || p.Y > RoomD {
			p.X, p.Y = max(0, min(RoomW, p.X)), max(0, min(RoomD, p.Y))
			return append(pts, p), beamWall
		}
		if s := w.Shield; s != nil {
			if _, ok := s.overlaps(p.X, p.Y, p.Z, p.Z, l.Width/2); ok {
				return append(pts, p), beamCoin
			}
		}
		pts = append(pts, p)
	}
	return pts, beamWall
}

// segDist is the flat distance from point q to the segment a-b.
func segDist(a, b, q Vec3) float64 {
	ab := Vec3{b.X - a.X, b.Y - a.Y, 0}
	aq := Vec3{q.X - a.X, q.Y - a.Y, 0}
	l2 := ab.X*ab.X + ab.Y*ab.Y
	t := 0.0
	if l2 > 0 {
		t = max(0, min(1, (aq.X*ab.X+aq.Y*ab.Y)/l2))
	}
	return Vec3{aq.X - ab.X*t, aq.Y - ab.Y*t, 0}.FlatLen()
}

// beamTouches reports whether a beam passes through a body standing at tgt.
func beamTouches(pts []Vec3, tgt Vec3, radius, height float64) bool {
	half := bal.Projectiles.Laser.Width / 2
	for i := 0; i+1 < len(pts); i++ {
		if z := pts[i].Z; z < tgt.Z-4 || z > tgt.Z+height+4 {
			continue
		}
		if segDist(pts[i], pts[i+1], tgt) <= radius+half {
			return true
		}
	}
	return false
}

// liveBombs counts the bombs in the room.
func (w *World) liveBombs() int {
	n := 0
	for _, p := range w.Projs {
		if p.Kind == ProjBomb && p.Life > 0 {
			n++
		}
	}
	return n
}

// ranger moves a ranged enemy: back off when the hero is close, close in when
// he is far, strafe in between.
func (e *Enemy) ranger(dir Vec3, dist, retreat, approach, speed, strafe, dt float64) {
	switch {
	case dist < retreat:
		e.walk(dir.Scale(-1), speed, dt)
	case dist > approach:
		e.walk(dir, speed, dt)
	default:
		e.walk(Vec3{-dir.Y * e.strafe, dir.X * e.strafe, 0}, strafe, dt)
	}
}

func (e *Enemy) bomberAI(w *World, dt float64) {
	h := w.Hero
	to := h.Pos.Sub(e.Pos)
	dist := to.FlatLen()
	dir := to.FlatNorm()
	r := bal.Enemies.Bomber

	switch e.state {
	case stChase:
		e.cd -= dt
		e.ranger(dir, dist, r.RetreatDistance, r.ApproachDistance, r.MoveSpeed, r.StrafeSpeed, dt)
		if e.cd <= 0 && dist < r.AttackRange && dist >= r.MinRange &&
			w.liveBombs() < r.MaxLive && w.attackers(Bomber) < bal.Enemies.Common.MaxAttackers {
			e.state, e.timer = stWindup, max(bal.Enemies.Common.MinWindup, r.Windup)
			e.tell = 0.12
			e.aim = h.Pos
			w.sound(SndTell)
		}
	case stWindup:
		e.atkDir = dir
		e.timer -= dt
		// The throw is aimed at where the hero stands, and locks just before it
		// leaves the hand; the bomb still takes a moment to land, so he can move.
		if e.timer > r.AimLock {
			e.aim = h.Pos
		}
		if e.timer <= 0 {
			if w.liveBombs() >= r.MaxLive { // another bomber got there first
				e.state, e.cd = stChase, 0.5
				return
			}
			from := e.Pos.Add(Vec3{0, 0, e.Height * 0.85}).Add(dir.Scale(e.Radius))
			at := e.aim
			at.X, at.Y = max(20, min(RoomW-20, at.X)), max(20, min(RoomD-20, at.Y))
			w.Projs = append(w.Projs, newBomb(from, at))
			e.fireVis = 0.15
			w.sound(SndShoot)
			e.state, e.cd = stChase, r.Cooldown+rand.Float64()*r.CooldownSpread
			if rand.Float64() < r.StrafeFlipChance {
				e.strafe = -e.strafe
			}
		}
	}
}

func (e *Enemy) beamerAI(w *World, dt float64) {
	h := w.Hero
	to := h.Pos.Sub(e.Pos)
	dist := to.FlatLen()
	dir := to.FlatNorm()
	r := bal.Enemies.Beamer

	switch e.state {
	case stChase:
		e.cd -= dt
		e.ranger(dir, dist, r.RetreatDistance, r.ApproachDistance, r.MoveSpeed, r.StrafeSpeed, dt)
		if e.cd <= 0 && dist < r.AttackRange && w.attackers(Beamer) < bal.Enemies.Common.MaxAttackers {
			e.state, e.timer = stWindup, max(bal.Enemies.Common.MinWindup, r.BlinkTime)
			e.tell = 0.12
			e.beam = beamState{dir: dir}
			e.beam.pts, e.beam.end = w.beamPath(e.beamOrigin(dir), dir)
			w.sound(SndTell)
		}
	case stWindup:
		// The line blinks and follows the hero, then locks: a sidestep or a dodge
		// in the last moments leaves it pointing at nothing.
		e.timer -= dt
		if e.timer > r.LockTime {
			e.beam.dir = dir
		}
		e.atkDir = e.beam.dir
		e.beam.pts, e.beam.end = w.beamPath(e.beamOrigin(e.beam.dir), e.beam.dir)
		if e.timer <= 0 {
			e.state, e.timer = stStrike, r.BeamTime
			e.fireVis = r.BeamTime
			w.shake = max(w.shake, 3)
			w.sound(SndShoot)
		}
	case stStrike:
		e.timer -= dt
		e.atkDir = e.beam.dir
		e.beam.pts, e.beam.end = w.beamPath(e.beamOrigin(e.beam.dir), e.beam.dir)
		e.beamBurn(w, dt)
		if e.timer <= 0 {
			e.state, e.cd = stChase, r.Cooldown+rand.Float64()*r.CooldownSpread
			e.beam = beamState{}
			if rand.Float64() < r.StrafeFlipChance {
				e.strafe = -e.strafe
			}
		}
	}
}

// beamBurn is a beam that is on: it hurts the hero once if it crosses him (or
// counts as dodged if he is inside a surface), and pays the hero for stopping it.
func (e *Enemy) beamBurn(w *World, dt float64) {
	l := bal.Projectiles.Laser
	b := &e.beam
	h := w.Hero

	switch b.end {
	case beamCoin:
		if s := w.Shield; s != nil {
			s.Life -= l.CoinDrain * dt
		}
		if !b.paid {
			b.paid = true
			n := w.addAura(bal.Scoring.LaserAura)
			w.gain(bal.Powers.Size.EnergyGain, bal.Powers.Size.UltGain)
			at := b.pts[len(b.pts)-1]
			w.floatText(at.Add(Vec3{0, 0, 20}), "BLOCK +"+itoa(n), colYellow)
			w.burst(at, 10, colYellow, 220, 3)
			w.sound(SndBlock)
		}
	case beamHole:
		if !b.paid {
			b.paid = true
			n := w.addAura(bal.Scoring.LaserAura)
			at := b.pts[len(b.pts)-1]
			w.floatText(at.Add(Vec3{0, 0, 20}), "SWALLOWED +"+itoa(n), colMauve)
			w.burst(at, 10, colMauve, 200, 2)
		}
	}

	if b.hitDone || len(b.pts) < 2 {
		return
	}
	tgt := h.dodgeTarget(b.pts[0])
	if !beamTouches(b.pts, tgt, h.Radius, h.Height) {
		return
	}
	b.hitDone = true
	if h.Phased {
		w.dodged(tgt)
		return
	}
	w.damageHero(l.Damage, b.pts[0])
}
