package game

import (
	"math"
	"strconv"
)

// Shield is the oversized coin raised by Size Shift. It is a real disc with a
// facing: Normal is the way its flat face points, so the shape alone shows which
// way the coin is turned (a face-on disc, a thin sliver edge-on, or a flat ellipse
// when it lies down).
type Shield struct {
	Pos       Vec3 // X and Y of the coin's centre; its height follows from its facing
	Normal    Vec3 // unit vector the face points along
	Vel       Vec3 // set by a Momentum shift
	R         float64
	Age, Life float64
	hit       map[*Enemy]bool // enemies already struck by the current push
}

const (
	shieldMaxR      = 78.0
	shieldGrowT     = 0.28
	shieldLife      = 4.5
	shieldHalfThick = 7.0
	tissueRadius    = 230.0

	// A coin thrown by a Momentum shift slides on. It is not resisting, so it
	// slows far more gently than an enemy does (enemyDecel).
	shieldPushSpeed = 1000.0
	shieldFriction  = 260.0 // units/s^2
	shieldPushLife  = 3.6   // the shield lasts at least this long after a push
	shieldMoving    = 120.0 // below this speed it is just a wall again

	// Momentum shift reach: enemies and enemy bullets this close to the hero are
	// thrown (or, with Shift, pulled in). It reaches less far than it once did
	// and hits much harder.
	momentumRange = 210.0

	// A pulled enemy is brought to this far from the hero's edge and stops there,
	// stunned, within kicking reach.
	pullStop = 44.0
)

// newShield raises a coin facing n (a unit vector), at p.
func newShield(p, n Vec3) *Shield {
	return &Shield{Pos: p, Normal: n, R: 8, Life: shieldLife}
}

// lying reports whether the coin lies flat (facing up or down) rather than standing.
func (s *Shield) lying() bool { return abs(s.Normal.Z) > 0.5 }

// centerZ is the height of the coin's centre: standing coins rest on the floor,
// a coin facing down hangs near the ceiling, one facing up lies on the floor.
func (s *Shield) centerZ() float64 {
	switch {
	case s.Normal.Z > 0.5:
		return 8
	case s.Normal.Z < -0.5:
		return RoomH - 10
	}
	return s.R
}

func (s *Shield) center() Vec3 { return Vec3{s.Pos.X, s.Pos.Y, s.centerZ()} }

// basis returns two unit vectors spanning the coin's face.
func (s *Shield) basis() (u, v Vec3) {
	if s.lying() {
		return Vec3{X: 1}, Vec3{Y: 1}
	}
	return Vec3{X: -s.Normal.Y, Y: s.Normal.X}, Vec3{Z: 1}
}

// overlaps reports whether a body meets the coin, and on which side of its face
// (the sign of d). The body is a vertical capsule at x,y with radius r spanning
// z0 to z1; a bullet is the same with z0 == z1.
func (s *Shield) overlaps(x, y, z0, z1, r float64) (d float64, ok bool) {
	c := s.center()
	rel := Vec3{x - c.X, y - c.Y, max(z0, min(z1, c.Z)) - c.Z}
	d = rel.Dot(s.Normal)
	q := rel.Sub(s.Normal.Scale(d))
	return d, abs(d) < shieldHalfThick+r && q.Len() < s.R+r
}

// pushShield throws the coin along dir. It slides on, slowing gently, and
// hurts what it runs into in proportion to its speed.
func (w *World) pushShield(dir Vec3) {
	s := w.Shield
	s.Vel = dir.Scale(shieldPushSpeed)
	s.hit = map[*Enemy]bool{}
	s.Life = max(s.Life, shieldPushLife)
	w.ring(s.center(), 14, colTeal, 240, 3)
}

// pullShield drags the coin in to just in front of the hero. It is given exactly
// the speed that friction brings to a stop there.
func (w *World) pullShield() {
	s, h := w.Shield, w.Hero
	to := h.Pos.Sub(s.Pos)
	travel := to.FlatLen() - (s.R + h.Radius + 10)
	if travel <= 0 {
		return
	}
	v := min(shieldPushSpeed, max(shieldMoving*1.5, math.Sqrt(2*shieldFriction*travel)))
	s.Vel = to.FlatNorm().Scale(v)
	s.hit = map[*Enemy]bool{}
	s.Life = max(s.Life, shieldPushLife)
	w.ring(s.center(), 14, colTeal, 240, 3)
}

// castMomentum is a momentum shift. Everything close to the hero is thrown the
// opposite way to the way it faces:
//   - enemies are flung away from him and slow down on their own; they are only
//     hurt if they crash into the room, another enemy or the coin,
//   - enemy bullets are thrown back along their path and can hit their shooters,
//   - the coin is thrown too: in the held direction if there is one, otherwise
//     away from the hero. It slows far more gently than an enemy.
//
// With pull set (Shift held) the enemies and the coin are dragged to the hero
// instead, and bullets are left alone: pulling them in would only hit him.
//
// Anything inside an open gravity field is boosted instead (see GravBall): that is
// how the two powers combine.
//
// For a few seconds the hero's own thrown items are also fast and piercing.
func (w *World) castMomentum(dir Vec3, pull bool) {
	h := w.Hero
	h.MomentumT = 3
	g := w.Grav
	for _, e := range w.Enemies {
		if e.dead || e.inWall() || e.ejected {
			continue
		}
		switch {
		case g.covers(e.Pos):
			e.boost(w, g, h.Pos)
		case e.Pos.Sub(h.Pos).FlatLen() > momentumRange:
		case pull:
			e.pullIn(w, h)
		default:
			e.throwAway(w, h.Pos)
		}
	}
	for _, p := range w.Projs {
		if p.inWall() || p.Life <= 0 {
			continue
		}
		if g.open() && p.Pos.Sub(g.Pos).Len() <= gravRadius {
			p.Vel = p.Vel.Scale(gravBoost)
			if sp := p.Vel.Len(); sp > gravBoostMax {
				p.Vel = p.Vel.Scale(gravBoostMax / sp)
			}
			p.reflect()
			w.burst(p.Pos, 6, colMauve, 200, 2)
		} else if !pull && p.Pos.Sub(h.Pos).FlatLen() <= momentumRange && p.reflect() {
			w.burst(p.Pos, 6, colTeal, 200, 2)
		}
	}
	if s := w.Shield; s != nil {
		switch {
		case pull:
			if s.Pos.Sub(h.Pos).FlatLen() <= momentumRange+s.R {
				w.pullShield()
			}
		default:
			if dir == (Vec3{}) {
				dir = s.Pos.Sub(h.Pos).FlatNorm()
			}
			if dir == (Vec3{}) {
				dir = h.Facing
			}
			w.pushShield(dir)
		}
	}
	w.ring(h.Center(), 24, colTeal, 330, 3)
	w.flashWith(0.1, colTeal.R, colTeal.G, colTeal.B)
	w.shake = max(w.shake, 8)
	label := "MOMENTUM"
	if pull {
		label = "MOMENTUM: PULL"
	}
	w.floatText(h.Pos.Add(Vec3{0, 0, 100}), label, colTeal)
	w.sound(SndMomentum)
}

// castSize: a pocket coin balloons into a shield, loose tissue binds nearby
// enemies. The coin faces the way the dodge would go: the held direction names
// the surface it lies parallel to (Q or E lays it flat), and with nothing held
// it faces the hero's facing, like a shield.
func (w *World) castSize(in Input) {
	h := w.Hero
	n := h.Facing
	if s := heldSurface(in); s != SurfNone {
		n = s.Normal()
	}
	w.Shield = newShield(h.Pos.Add(h.Facing.Scale(92)), n)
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
		d, ok := s.overlaps(e.Pos.X, e.Pos.Y, e.Pos.Z, e.Pos.Z+e.Height, e.Radius)
		if !ok {
			continue
		}
		side := 1.0
		if d < 0 {
			side = -1
		}
		out := Vec3{s.Normal.X, s.Normal.Y, 0}.FlatNorm().Scale(side)
		switch crash := e.Vel.FlatLen(); {
		case e.thrown && crash >= crashMin:
			// A thrown enemy smashing into the coin: the coin is what hurts it.
			e.thrown = false
			w.hitEnemy(e, min(55, 10+0.04*crash), Vec3{}, 1.0)
			n := w.addAura(50)
			w.floatText(e.Pos.Add(Vec3{0, 0, e.Height + 36}), "SMASH +"+itoa(n), colYellow)
			e.Vel = e.Vel.Scale(-0.25)
			w.gain(0.3, 6)
			w.hitstop = max(w.hitstop, 0.06)
			w.shake = max(w.shake, 8)
			w.sound(SndSlam)
		case speed >= shieldMoving && !s.hit[e]:
			// A moving coin is a battering ram: harder the faster it goes.
			s.hit[e] = true
			fwd := s.Vel.FlatNorm()
			w.hitEnemy(e, min(55, 10+0.045*speed), Vec3{fwd.X * (260 + 0.6*speed), fwd.Y * (260 + 0.6*speed), 140}, 0.9)
			n := w.addAura(50)
			w.floatText(e.Pos.Add(Vec3{0, 0, e.Height + 36}), "SHIELD +"+itoa(n), colYellow)
			w.gain(0.3, 6)
			w.hitstop = max(w.hitstop, 0.05)
			w.shake = max(w.shake, 7)
			w.sound(SndSlam)
		case s.Age < shieldGrowT*1.5 && !s.lying() && !e.shoved(s):
			w.hitEnemy(e, 18, Vec3{out.X * 560, out.Y * 560, 120}, 0.6)
			w.hitstop = max(w.hitstop, 0.05)
		}
		if !s.lying() {
			// A standing coin is a wall: nothing walks through it.
			e.Pos = e.Pos.Add(out.Scale(shieldHalfThick + e.Radius - abs(d)))
		}
	}
	for _, p := range w.Projs {
		if p.FromHero || p.inWall() || p.Life <= 0 {
			continue
		}
		if _, ok := s.overlaps(p.Pos.X, p.Pos.Y, p.Pos.Z, p.Pos.Z, p.Radius*0.5); ok {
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
