package game

import (
	"math"
	"math/rand/v2"
)

type EnemyKind int

const (
	Melee EnemyKind = iota
	Ranged
)

type enemyState int

const (
	stChase enemyState = iota
	stWindup
	stStrike
)

const (
	meleeWindup  = 0.32
	meleeStrike  = 0.10
	rangedWindup = 0.38

	// Speed below which a landing does no damage.
	impactThreshold = 250.0

	// Dimension shift on an enemy: sucked in, held briefly, then fired out.
	enemyPhaseBlend = 0.25
	enemyPhaseHold  = 0.55
	ejectSpeed      = 980.0
	ejectTime       = 1.2
)

type Enemy struct {
	Entity
	Kind      EnemyKind
	HP, MaxHP float64

	state  enemyState
	timer  float64
	cd     float64
	atkDir Vec3

	stun, bound, flash, fireVis float64
	stored                      Vec3 // knockback received while time was stopped
	airborne                    bool
	dead                        bool
	shovedBy                    *Shield

	// Dimension shift: pressed into surf for phaseLeft seconds, then ejected.
	surf      Surface
	phaseT    float64
	phaseLeft float64
	ghost     Vec3
	surfPos   Vec3
	ejected   bool
	ejectLeft float64
	victims   map[*Enemy]bool

	Walk   float64
	strafe float64
}

func newEnemy(k EnemyKind, at Vec3, hpScale float64) *Enemy {
	e := &Enemy{Kind: k, cd: 0.3 + rand.Float64()*0.5, strafe: 1}
	if rand.IntN(2) == 0 {
		e.strafe = -1
	}
	e.Pos = at
	e.ghost = at
	switch k {
	case Melee:
		e.HP, e.Radius, e.Height = 40*hpScale, 18, 78
	case Ranged:
		e.HP, e.Radius, e.Height = 26*hpScale, 16, 72
		e.cd = 0.6 + rand.Float64()*0.6
	}
	e.MaxHP = e.HP
	return e
}

// Disabled reports whether the enemy is unable to act.
func (e *Enemy) Disabled() bool { return e.airborne || e.stun > 0 || e.bound > 0 }

// inWall reports whether the enemy is pressed into a surface and untouchable.
func (e *Enemy) inWall() bool { return e.surf != SurfNone }

// drawPos is where the body is drawn, blending toward the surface while sucked in.
func (e *Enemy) drawPos() Vec3 {
	if e.surf == SurfNone {
		return e.Pos
	}
	return e.ghost.Lerp(e.surfPos, e.phaseT)
}

func (e *Enemy) Update(w *World, dt float64) {
	if dt == 0 {
		return
	}
	e.flash = max(0, e.flash-dt)
	e.fireVis = max(0, e.fireVis-dt)
	e.stun = max(0, e.stun-dt)
	e.bound = max(0, e.bound-dt)
	if e.inWall() {
		e.updateInWall(w, dt)
		return
	}
	if e.ejected {
		e.updateEjected(w, dt)
		return
	}
	e.ghost = e.Pos
	e.physics(w, dt)
	if e.dead {
		return
	}
	if e.Disabled() {
		if e.state != stChase {
			e.state, e.cd = stChase, 0.4
		}
		return
	}
	switch e.Kind {
	case Melee:
		e.meleeAI(w, dt)
	case Ranged:
		e.rangedAI(w, dt)
	}
}

func (e *Enemy) physics(w *World, dt float64) {
	e.Vel.Z -= Gravity * w.gravDir * dt
	e.Pos.Z += e.Vel.Z * dt

	impact := math.Abs(e.Vel.Z)
	top := RoomH - e.Height
	switch {
	case e.Pos.Z <= 0:
		e.Pos.Z = 0
		if e.airborne && e.Vel.Z < 0 && impact > impactThreshold {
			dmg := impact * 0.06
			e.stun = max(e.stun, 1.0)
			w.shake = max(w.shake, 7)
			w.ring(e.Pos, 12, colPeach, 200, 3)
			w.sound(SndSlam)
			w.hitEnemy(e, dmg, Vec3{}, 1.0)
		}
		e.Vel.Z = 0
	case e.Pos.Z >= top:
		e.Pos.Z = top
		if e.Vel.Z > impactThreshold {
			w.shake = max(w.shake, 6)
			w.ring(e.Pos.Add(Vec3{0, 0, e.Height}), 10, colMauve, 180, 3)
			w.sound(SndSlam)
			w.hitEnemy(e, 8, Vec3{}, 0.8)
		}
		e.Vel.Z = 0
	}
	e.airborne = e.Pos.Z > 2

	e.Pos.X += e.Vel.X * dt
	e.Pos.Y += e.Vel.Y * dt
	f := math.Max(0, 1-8*dt)
	e.Vel.X *= f
	e.Vel.Y *= f
	e.Pos.X = max(e.Radius, min(RoomW-e.Radius, e.Pos.X))
	e.Pos.Y = max(e.Radius, min(RoomD-e.Radius, e.Pos.Y))
}

// flushStored releases knockback saved up while time was stopped.
func (e *Enemy) flushStored() {
	e.Vel = e.Vel.Add(e.stored)
	e.stored = Vec3{}
}

func (e *Enemy) walk(dir Vec3, speed, dt float64) {
	e.Pos.X += dir.X * speed * dt
	e.Pos.Y += dir.Y * speed * dt
	e.Walk += dt * 11
}

// enterSurface sucks the enemy into a surface. They are untouchable until
// they are ejected back out toward the other enemies.
func (e *Enemy) enterSurface(w *World, s Surface) {
	e.surf = s
	e.ghost = e.Pos
	e.Pos = s.Snap(e.Pos, e.Radius, e.Height)
	e.surfPos = e.Pos
	e.phaseT = 0
	e.phaseLeft = enemyPhaseHold
	e.Vel, e.stored = Vec3{}, Vec3{}
	e.state, e.airborne = stChase, false
	w.ring(s.center(e.Pos, e.Height), 12, colPeach, 160, 3)
	w.sound(SndPhaseIn)
	w.floatText(e.ghost.Add(Vec3{0, 0, e.Height + 24}), "SUCKED IN", colPeach)
}

func (e *Enemy) updateInWall(w *World, dt float64) {
	e.phaseT = min(1, e.phaseT+dt/enemyPhaseBlend)
	e.phaseLeft -= dt
	if e.phaseLeft > 0 {
		return
	}

	// Fire out of the wall at the nearest other enemy, or straight off the
	// surface if nobody else is left.
	n := e.surf.Normal()
	e.Pos = e.surfPos.Add(n.Scale(e.Radius + 6))
	e.Pos.X = max(e.Radius, min(RoomW-e.Radius, e.Pos.X))
	e.Pos.Y = max(e.Radius, min(RoomD-e.Radius, e.Pos.Y))
	e.Pos.Z = max(0, min(RoomH-e.Height, e.Pos.Z))
	dir := n
	var best *Enemy
	bd := math.Inf(1)
	for _, o := range w.Enemies {
		if o == e || o.dead || o.inWall() || o.ejected {
			continue
		}
		if d := o.Pos.Sub(e.Pos).Len(); d < bd {
			best, bd = o, d
		}
	}
	if best != nil {
		dir = best.Center().Sub(e.Center()).Norm()
	}
	switch e.surf {
	case SurfFloor:
		dir.Z = max(dir.Z, 0.15)
	case SurfCeiling:
		dir.Z = min(dir.Z, -0.15)
	}
	dir = dir.Norm()

	e.surf, e.phaseT = SurfNone, 0
	e.ghost = e.Pos
	e.ejected, e.ejectLeft = true, ejectTime
	e.victims = map[*Enemy]bool{}
	e.Vel = dir.Scale(ejectSpeed)
	w.burst(e.Center(), 14, colPeach, 260, 3)
	w.shake = max(w.shake, 5)
	w.sound(SndEject)
}

// updateEjected flies the enemy straight until it hits another enemy (damaging
// and scoring for each) or slams into the room.
func (e *Enemy) updateEjected(w *World, dt float64) {
	e.ghost = e.Pos
	e.ejectLeft -= dt
	e.Pos = e.Pos.Add(e.Vel.Scale(dt))
	e.Walk += dt * 20
	dir := e.Vel.Norm()

	for _, o := range w.Enemies {
		if o == e || o.dead || o.inWall() || o.ejected || e.victims[o] {
			continue
		}
		d := o.Pos.Sub(e.Pos)
		if d.FlatLen() > e.Radius+o.Radius+10 || math.Abs(d.Z) > 80 {
			continue
		}
		e.victims[o] = true
		w.hitEnemy(o, 28, Vec3{dir.X * 560, dir.Y * 560, 160}, 0.9)
		n := w.addAura(60)
		w.floatText(o.Pos.Add(Vec3{0, 0, o.Height + 36}), "SLAM +"+itoa(n), colPeach)
		w.gain(0.4, 8)
		w.hitstop = max(w.hitstop, 0.06)
		w.shake = max(w.shake, 8)
		w.sound(SndSlam)
	}

	top := RoomH - e.Height
	slam := (e.Pos.X <= e.Radius && e.Vel.X < 0) || (e.Pos.X >= RoomW-e.Radius && e.Vel.X > 0) ||
		(e.Pos.Y <= e.Radius && e.Vel.Y < 0) || (e.Pos.Y >= RoomD-e.Radius && e.Vel.Y > 0) ||
		(e.Pos.Z <= 0 && e.Vel.Z < 0) || (e.Pos.Z >= top && e.Vel.Z > 0)
	e.Pos.X = max(e.Radius, min(RoomW-e.Radius, e.Pos.X))
	e.Pos.Y = max(e.Radius, min(RoomD-e.Radius, e.Pos.Y))
	e.Pos.Z = max(0, min(top, e.Pos.Z))
	if slam || e.ejectLeft <= 0 {
		e.ejected = false
		e.Vel = Vec3{}
		e.victims = nil
		if slam {
			e.stun = max(e.stun, 1.1)
			w.shake = max(w.shake, 7)
			w.ring(e.Pos, 10, colPeach, 200, 3)
			w.sound(SndSlam)
			w.hitEnemy(e, 14, Vec3{}, 1.1)
		}
	}
}

func (e *Enemy) meleeAI(w *World, dt float64) {
	h := w.Hero
	to := h.Pos.Sub(e.Pos)
	dist := to.FlatLen()
	dir := to.FlatNorm()

	switch e.state {
	case stChase:
		e.cd -= dt
		if dist > e.Radius+h.Radius+30 {
			e.walk(dir, 175, dt)
		}
		if dist <= 125 && e.cd <= 0 {
			e.state, e.timer, e.atkDir = stWindup, meleeWindup, dir
		}
	case stWindup:
		e.timer -= dt
		if e.timer <= 0 {
			e.state, e.timer = stStrike, meleeStrike
			e.Pos = e.Pos.Add(e.atkDir.Scale(34)) // lunge
			reach := e.Radius + h.Radius + 46
			if h.Pos.Sub(e.Pos).FlatLen() < reach && math.Abs(h.Pos.Z-e.Pos.Z) < 90 {
				if h.Phased {
					w.dodged(h.Pos)
				} else {
					w.damageHero(10, e.Pos)
				}
			}
			w.burst(e.Pos.Add(e.atkDir.Scale(30)).Add(Vec3{0, 0, 40}), 6, colRed, 200, 3)
		}
	case stStrike:
		e.timer -= dt
		if e.timer <= 0 {
			e.state, e.cd = stChase, 0.5
		}
	}
}

func (e *Enemy) rangedAI(w *World, dt float64) {
	h := w.Hero
	to := h.Pos.Sub(e.Pos)
	dist := to.FlatLen()
	dir := to.FlatNorm()

	switch e.state {
	case stChase:
		e.cd -= dt
		switch {
		case dist < 230:
			e.walk(dir.Scale(-1), 150, dt)
		case dist > 340:
			e.walk(dir, 150, dt)
		default:
			e.walk(Vec3{-dir.Y * e.strafe, dir.X * e.strafe, 0}, 100, dt)
		}
		if e.cd <= 0 && dist < 580 {
			e.state, e.timer = stWindup, rangedWindup
		}
	case stWindup:
		e.atkDir = dir
		e.timer -= dt
		if e.timer <= 0 {
			from := e.Pos.Add(Vec3{0, 0, e.Height * 0.65})
			aim := Vec3{h.Pos.X, h.Pos.Y, h.Pos.Z + h.Height*0.5}.Sub(from).Norm()
			w.Projs = append(w.Projs, newBullet(from, aim, 500, 7))
			e.fireVis = 0.1
			w.sound(SndShoot)
			e.state, e.cd = stChase, 0.9+rand.Float64()*0.5
			if rand.IntN(3) == 0 {
				e.strafe = -e.strafe
			}
		}
	}
}
