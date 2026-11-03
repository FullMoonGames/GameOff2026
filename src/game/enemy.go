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

// Speed below which a landing does no damage.
const impactThreshold = 250.0

type Enemy struct {
	Entity
	Kind      EnemyKind
	HP, MaxHP float64

	state  enemyState
	timer  float64
	cd     float64
	atkDir Vec3

	stun, bound, flash float64
	stored             Vec3 // knockback received while time was stopped
	airborne           bool
	dead               bool
	shovedBy           *Shield

	Walk   float64
	strafe float64
}

func newEnemy(k EnemyKind, at Vec3, hpScale float64) *Enemy {
	e := &Enemy{Kind: k, cd: 0.6 + rand.Float64(), strafe: 1}
	if rand.IntN(2) == 0 {
		e.strafe = -1
	}
	e.Pos = at
	switch k {
	case Melee:
		e.HP, e.Radius, e.Height = 45*hpScale, 18, 78
	case Ranged:
		e.HP, e.Radius, e.Height = 30*hpScale, 16, 72
		e.cd = 1.2 + rand.Float64()
	}
	e.MaxHP = e.HP
	return e
}

// Disabled reports whether the enemy is unable to act.
func (e *Enemy) Disabled() bool { return e.airborne || e.stun > 0 || e.bound > 0 }

// Telegraphing reports whether an attack is winding up.
func (e *Enemy) Telegraphing() bool { return e.state == stWindup }

func (e *Enemy) Update(w *World, dt float64) {
	if dt == 0 {
		return
	}
	e.flash = max(0, e.flash-dt)
	e.stun = max(0, e.stun-dt)
	e.bound = max(0, e.bound-dt)
	e.physics(w, dt)
	if e.dead {
		return
	}
	if e.Disabled() {
		if e.state != stChase {
			e.state, e.cd = stChase, 0.6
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
			e.stun = max(e.stun, 1.2)
			w.shake = max(w.shake, 7)
			w.ring(e.Pos, 12, colPeach, 200, 3)
			w.hitEnemy(e, dmg, Vec3{}, 1.2)
		}
		e.Vel.Z = 0
	case e.Pos.Z >= top:
		e.Pos.Z = top
		if e.Vel.Z > impactThreshold {
			w.shake = max(w.shake, 6)
			w.ring(e.Pos.Add(Vec3{0, 0, e.Height}), 10, colMauve, 180, 3)
			w.hitEnemy(e, 8, Vec3{}, 1.0)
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
	e.Walk += dt * 9
}

func (e *Enemy) meleeAI(w *World, dt float64) {
	h := w.Hero
	to := h.Pos.Sub(e.Pos)
	dist := to.FlatLen()
	dir := to.FlatNorm()

	switch e.state {
	case stChase:
		e.cd -= dt
		if dist > e.Radius+h.Radius+34 {
			e.walk(dir, 110, dt)
		}
		if dist <= 105 && e.cd <= 0 {
			e.state, e.timer, e.atkDir = stWindup, 0.6, dir
		}
	case stWindup:
		e.timer -= dt
		if e.timer <= 0 {
			e.state, e.timer = stStrike, 0.12
			e.Pos = e.Pos.Add(e.atkDir.Scale(28)) // lunge
			reach := e.Radius + h.Radius + 44
			if h.Pos.Sub(e.Pos).FlatLen() < reach && math.Abs(h.Pos.Z-e.Pos.Z) < 90 {
				if h.Phased {
					w.dodged(h.Pos)
				} else {
					w.damageHero(12, e.Pos)
				}
			}
			w.burst(e.Pos.Add(e.atkDir.Scale(30)).Add(Vec3{0, 0, 40}), 8, colRed, 200, 3)
		}
	case stStrike:
		e.timer -= dt
		if e.timer <= 0 {
			e.state, e.cd = stChase, 0.9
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
			e.walk(dir.Scale(-1), 95, dt)
		case dist > 340:
			e.walk(dir, 95, dt)
		default:
			e.walk(Vec3{-dir.Y * e.strafe, dir.X * e.strafe, 0}, 55, dt)
		}
		if e.cd <= 0 && dist < 560 {
			e.state, e.timer = stWindup, 0.7
		}
	case stWindup:
		e.atkDir = dir
		e.timer -= dt
		if e.timer <= 0 {
			from := e.Pos.Add(Vec3{0, 0, e.Height * 0.65})
			aim := Vec3{h.Pos.X, h.Pos.Y, h.Pos.Z + h.Height*0.5}.Sub(from).Norm()
			w.Projs = append(w.Projs, newBullet(from, aim, 330, 8))
			e.state, e.cd = stChase, 1.7+rand.Float64()*0.7
			if rand.IntN(3) == 0 {
				e.strafe = -e.strafe
			}
		}
	}
}
