package game

import (
	"math"
	"strconv"
)

// Shield is the oversized coin raised by Size Shift.
type Shield struct {
	Pos       Vec3
	R         float64
	Age, Life float64
}

const (
	shieldMaxR   = 78.0
	shieldGrowT  = 0.28
	shieldLife   = 4.5
	tissueRadius = 230.0
)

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
		if s.Age < shieldGrowT*1.5 && !e.shoved(s) {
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

// castTime: world time stops. Everything the hero does is free until it resumes.
func (w *World) castTime() {
	w.TimeStop = 4
	w.shake = 10
	w.flashWith(0.7, 255, 255, 255)
	w.banner("TIME SHIFT", 1.2)
	w.sound(SndTime)
}

func (w *World) endTimeStop() {
	w.TimeStop = 0
	for _, e := range w.Enemies {
		e.flushStored()
	}
	w.flashWith(0.35, colWhite.R, colWhite.G, colWhite.B)
	w.shake = 8
}

func easeOut(t float64) float64 { return 1 - math.Pow(1-t, 3) }
