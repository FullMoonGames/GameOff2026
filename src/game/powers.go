package game

import (
	"math"
	"strconv"
)

// Shield is the oversized coin raised by Size Shift.
type Shield struct {
	Pos       Vec3
	Vel       Vec3 // set by a Momentum shift while a direction is held
	R         float64
	Age, Life float64
	hit       map[*Enemy]bool // enemies already struck by the current push
}

const (
	shieldMaxR   = 78.0
	shieldGrowT  = 0.28
	shieldLife   = 4.5
	tissueRadius = 230.0

	// A shield pushed with Momentum shift slides, hurting what it runs into.
	shieldPushSpeed = 780.0
	shieldFriction  = 640.0 // units/s^2
	shieldPushLife  = 2.5   // the shield lasts at least this long after a push
	shieldMoving    = 120.0 // below this speed it is just a wall again
)

// pushShield gives the coin shield momentum in dir (Momentum shift + a direction).
// Enemies it hits while it travels take damage that grows with its speed, and
// each one raises the aura meter.
func (w *World) pushShield(dir Vec3) {
	s := w.Shield
	s.Vel = dir.Scale(shieldPushSpeed)
	s.hit = map[*Enemy]bool{}
	s.Life = max(s.Life, shieldPushLife)
	w.ring(Vec3{s.Pos.X, s.Pos.Y, 6}, 14, colTeal, 240, 3)
	w.flashWith(0.1, colTeal.R, colTeal.G, colTeal.B)
	w.floatText(w.Hero.Pos.Add(Vec3{0, 0, 100}), "PUSH", colTeal)
	w.sound(SndMomentum)
}

// castMomentum: incoming shots stall and drop, thrown items turn lethal.
func (w *World) castMomentum() {
	h := w.Hero
	h.MomentumT = 3
	for _, p := range w.Projs {
		p.momentumShift()
	}
	w.ring(h.Center(), 20, colTeal, 260, 3)
	w.flashWith(0.1, colTeal.R, colTeal.G, colTeal.B)
	w.floatText(h.Pos.Add(Vec3{0, 0, 100}), "MOMENTUM", colTeal)
	w.sound(SndMomentum)
}

// castSize: a pocket coin balloons into a shield, loose tissue binds nearby enemies.
func (w *World) castSize() {
	h := w.Hero
	w.Shield = &Shield{Pos: h.Pos.Add(h.Facing.Scale(92)), R: 8, Life: shieldLife}
	w.Shield.Pos.X = max(shieldMaxR, min(RoomW-shieldMaxR, w.Shield.Pos.X))
	w.Shield.Pos.Y = max(30, min(RoomD-30, w.Shield.Pos.Y))
	for _, e := range w.Enemies {
		if !e.inWall() && e.Pos.Sub(h.Pos).FlatLen() < tissueRadius {
			e.bound = 2.5
			w.floatText(e.Pos.Add(Vec3{0, 0, e.Height + 30}), "BOUND", colWhite)
		}
	}
	w.ring(h.Center(), 20, colYellow, 240, 3)
	w.shake = max(w.shake, 5)
	w.floatText(h.Pos.Add(Vec3{0, 0, 100}), "SIZE", colYellow)
	w.sound(SndSize)
}

func (s *Shield) Update(w *World) {
	s.Age += Dt
	s.Life -= Dt
	s.R = 8 + (shieldMaxR-8)*easeOut(min(1, s.Age/shieldGrowT))
	cy := s.R * 1.2

	speed := s.Vel.FlatLen()
	if speed > 0 {
		s.Pos = s.Pos.Add(s.Vel.Scale(Dt))
		speed = max(0, speed-shieldFriction*Dt)
		s.Vel = s.Vel.FlatNorm().Scale(speed)
		// Stops dead against the room.
		x, y := max(s.R, min(RoomW-s.R, s.Pos.X)), max(s.R, min(RoomD-s.R, s.Pos.Y))
		if x != s.Pos.X || y != s.Pos.Y {
			s.Pos.X, s.Pos.Y, s.Vel = x, y, Vec3{}
			speed = 0
			w.shake = max(w.shake, 5)
			w.sound(SndSlam)
		}
	}

	for _, e := range w.Enemies {
		if e.inWall() || e.ejected {
			continue
		}
		d := e.Pos.Sub(s.Pos)
		d.Z = 0
		l := d.FlatLen()
		if l >= s.R+e.Radius || e.Pos.Z > cy+s.R {
			continue
		}
		dir := d.FlatNorm()
		if dir == (Vec3{}) {
			dir = Vec3{X: 1}
		}
		switch {
		case speed >= shieldMoving && !s.hit[e]:
			// A moving shield is a battering ram: harder the faster it goes.
			s.hit[e] = true
			fwd := s.Vel.FlatNorm()
			w.hitEnemy(e, min(45, 10+0.035*speed), Vec3{fwd.X * (260 + 0.6*speed), fwd.Y * (260 + 0.6*speed), 140}, 0.9)
			n := w.addAura(50)
			w.floatText(e.Pos.Add(Vec3{0, 0, e.Height + 36}), "SHIELD +"+itoa(n), colYellow)
			w.gain(0.3, 6)
			w.hitstop = max(w.hitstop, 0.05)
			w.shake = max(w.shake, 7)
			w.sound(SndSlam)
		case s.Age < shieldGrowT*1.5 && !e.shoved(s):
			w.hitEnemy(e, 18, Vec3{dir.X * 560, dir.Y * 560, 120}, 0.6)
			w.hitstop = max(w.hitstop, 0.05)
		}
		e.Pos = e.Pos.Add(dir.Scale(s.R + e.Radius - l))
	}
	for _, p := range w.Projs {
		if p.FromHero || p.Inert || p.inWall() || p.Life <= 0 {
			continue
		}
		if p.Pos.Sub(s.Pos).FlatLen() < s.R && p.Pos.Z < cy+s.R {
			p.Life = 0
			w.gain(0.3, 6)
			n := w.addAura(20)
			w.floatText(p.Pos, "BLOCK +"+strconv.Itoa(n), colYellow)
			w.burst(p.Pos, 8, colYellow, 200, 3)
			w.sound(SndBlock)
		}
	}
}

// shoved tracks which enemies the shield already slammed while growing.
func (e *Enemy) shoved(s *Shield) bool {
	if e.shovedBy == s {
		return true
	}
	e.shovedBy = s
	return false
}

// castForce: gravity in the room inverts. Enemies are hauled to the ceiling,
// then everything drops when the shift ends.
func (w *World) castForce() {
	w.gravDir = -1
	w.FlipT = 3.2
	for _, e := range w.Enemies {
		if e.inWall() || e.ejected {
			continue
		}
		e.Vel.Z = max(e.Vel.Z, 260)
		e.airborne = true
	}
	w.shake = 16
	w.flashWith(0.3, colMauve.R, colMauve.G, colMauve.B)
	w.floatText(w.Hero.Pos.Add(Vec3{0, 0, 100}), "FORCE", colMauve)
	w.sound(SndForce)
}

// The time shift is a shift into four dimensions. Time stops and the hero steps
// out of it: a copy of him appears beside every enemy at once and hammers it
// while the world is frozen. When time resumes the copies are gone, the hero is
// standing exactly where he was, and every enemy is blasted away.
const (
	blitzDur    = 1.5  // seconds the world stays frozen
	blitzAppear = 0.25 // the copies fade in over this long
	blitzStrike = 0.09 // seconds between the copies' blows
	blitzDamage = 34.0
	blitzKnock  = 780.0
	blitzLift   = 300.0
)

// Blitz is the 4D shift in progress. The hero's real body never moves from
// origin; only the copies are in the room.
type Blitz struct {
	origin  Vec3
	facing  Vec3
	clones  []blitzClone
	age     float64
	nextHit float64
}

type blitzClone struct {
	target *Enemy
	at     Vec3 // where the copy stands, beside its enemy
	facing Vec3 // toward the enemy
}

// hasBlitzTargets reports whether the 4D shift has anything to hit.
func (w *World) hasBlitzTargets() bool {
	for _, e := range w.Enemies {
		if !e.dead && !e.inWall() {
			return true
		}
	}
	return false
}

// castTime: stop time and put a copy of the hero beside every enemy.
func (w *World) castTime() {
	h := w.Hero
	if h.Phased {
		h.popOut(w) // leave a surface without the chain strike
	}
	b := &Blitz{origin: h.Pos, facing: h.Facing, nextHit: blitzAppear}
	for _, e := range w.Enemies {
		if e.dead || e.inWall() {
			continue
		}
		dir := e.Pos.Sub(h.Pos).FlatNorm()
		if dir == (Vec3{}) {
			dir = h.Facing
		}
		off := e.Radius + h.Radius + 24
		at := Vec3{e.Pos.X - dir.X*off, e.Pos.Y - dir.Y*off, e.Pos.Z}
		at.X = max(h.Radius, min(RoomW-h.Radius, at.X))
		at.Y = max(h.Radius, min(RoomD-h.Radius, at.Y))
		b.clones = append(b.clones, blitzClone{target: e, at: at, facing: dir})
		w.ring(at, 12, colSky, 200, 3)
	}
	w.Blitz = b
	w.TimeStop = blitzDur
	w.shake = 10
	w.flashWith(0.7, 255, 255, 255)
	w.banner("4D SHIFT", blitzDur)
	w.sound(SndTime)
}

// updateBlitz runs while time is frozen: the copies pummel their enemies.
func (w *World) updateBlitz() {
	b := w.Blitz
	if b == nil {
		return
	}
	b.age += Dt
	if b.age < b.nextHit {
		return
	}
	b.nextHit += blitzStrike
	for _, c := range b.clones {
		w.burst(c.target.Center(), 3, colSky, 260, 3)
	}
	w.shake = max(w.shake, 3)
	w.sound(SndHit)
}

// endTimeStop resumes time: the copies vanish, the hero is back where he began,
// and every enemy that was hit is blasted off.
func (w *World) endTimeStop() {
	w.TimeStop = 0
	b := w.Blitz
	w.Blitz = nil
	if b == nil {
		return
	}
	h := w.Hero
	h.invuln = max(h.invuln, 0.5)
	for _, c := range b.clones {
		e := c.target
		if e.dead || e.inWall() {
			continue
		}
		dir := e.Pos.Sub(b.origin).FlatNorm()
		if dir == (Vec3{}) {
			dir = b.facing
		}
		w.hitEnemy(e, blitzDamage, Vec3{dir.X * blitzKnock, dir.Y * blitzKnock, blitzLift}, 1.2)
		n := w.addAura(40)
		w.floatText(e.Pos.Add(Vec3{0, 0, e.Height + 36}), "BLAST +"+itoa(n), colSky)
		w.burst(e.Center(), 14, colSky, 340, 3)
	}
	w.ring(h.Pos, 18, colSky, 280, 3)
	w.flashWith(0.5, colWhite.R, colWhite.G, colWhite.B)
	w.hitstop = max(w.hitstop, 0.08)
	w.shake = 16
	w.sound(SndFinisher)
	w.sound(SndSlam)
}

func easeOut(t float64) float64 { return 1 - math.Pow(1-t, 3) }
