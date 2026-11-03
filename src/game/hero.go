package game

import (
	"math"
)

const (
	heroSpeed     = 230.0
	phaseDuration = 3.0
	phaseBlend    = 0.18
)

// The hero fights with whatever is lying around the lab.
var heroItems = []struct {
	kind ProjKind
	dmg  float64
}{
	{ProjPen, 6}, {ProjCoin, 8}, {ProjTissue, 4},
}

type Hero struct {
	Entity
	HP, Energy, Ult float64
	Facing          Vec3

	kickCD, throwCD, invuln float64
	kickVis, comboWin       float64
	kickStep                int

	// Dimension shift. Pos stays the "real" 3D position; PhaseT only drives
	// how far the drawn body has sunk into the back wall.
	Phased    bool
	PhaseT    float64
	phaseLeft float64

	MomentumT float64 // thrown items are fast and piercing while > 0
	itemIdx   int

	Walk, moveT float64
	Moving      bool

	strikeFrom, strikeTo Vec3
	strikeVis            float64
}

func newHero() *Hero {
	h := &Hero{HP: MaxHP, Energy: 3, Facing: Vec3{Y: 1}}
	h.Init(RoomW/2, RoomD*0.7, 0, 0, 0, 0)
	h.Radius, h.Height = 16, 80
	return h
}

func (h *Hero) Update(w *World, in Input) {
	h.kickCD = max(0, h.kickCD-Dt)
	h.throwCD = max(0, h.throwCD-Dt)
	h.invuln = max(0, h.invuln-Dt)
	h.kickVis = max(0, h.kickVis-Dt)
	h.strikeVis = max(0, h.strikeVis-Dt)
	h.MomentumT = max(0, h.MomentumT-Dt)
	if h.comboWin > 0 {
		h.comboWin -= Dt
	}
	h.Energy = min(MaxEnergy, h.Energy+0.1*Dt)

	mx, my := in.MoveX, in.MoveY
	if l := math.Hypot(mx, my); l > 1 {
		mx, my = mx/l, my/l
	}
	h.Moving = mx != 0 || my != 0
	if h.Moving {
		h.Walk += Dt * 12
	}

	if h.Phased {
		// Flattened into the back wall: slide along it, X and height only.
		h.Pos.X += mx * heroSpeed * 1.15 * Dt
		h.Pos.Z = max(0, min(RoomH-h.Height, h.Pos.Z-my*heroSpeed*Dt))
		h.Vel = Vec3{}
		if mx != 0 {
			h.Facing = Vec3{X: math.Copysign(1, mx)}
		}
		h.phaseLeft -= Dt
		h.PhaseT = min(1, h.PhaseT+Dt/phaseBlend)
		if h.phaseLeft <= 0 {
			h.exitPhase(w)
		}
	} else {
		h.Pos.X += mx * heroSpeed * Dt
		h.Pos.Y += my * heroSpeed * Dt
		if h.Moving {
			h.Facing = Vec3{X: mx, Y: my}.FlatNorm()
		}
		h.Vel.Z -= Gravity * Dt
		h.Pos.Z += h.Vel.Z * Dt
		if h.Pos.Z <= 0 {
			h.Pos.Z, h.Vel.Z = 0, 0
		}
		h.PhaseT = max(0, h.PhaseT-Dt/phaseBlend)
	}
	h.Pos.X = max(h.Radius, min(RoomW-h.Radius, h.Pos.X))
	h.Pos.Y = max(h.Radius, min(RoomD-h.Radius, h.Pos.Y))

	if in.Dimension {
		if h.Phased {
			h.exitPhase(w)
		} else if w.spend(CostDimension) {
			h.enterPhase(w)
		}
	}
	if in.Momentum && w.spend(CostMomentum) {
		w.castMomentum()
	}
	if in.Size && w.spend(CostSize) {
		w.castSize()
	}
	if in.Force && w.spend(CostForce) {
		w.castForce()
	}
	if in.Time {
		if h.Ult >= MaxUlt && w.TimeStop <= 0 {
			h.Ult = 0
			w.castTime()
		} else {
			w.floatText(h.Pos.Add(Vec3{0, 0, 100}), "ULT NOT READY", colRed)
		}
	}

	if h.Phased {
		return
	}
	if in.Kick && h.kickCD <= 0 {
		h.kick(w)
	}
	if in.Throw && h.throwCD <= 0 {
		h.throw(w)
	}
}

func (h *Hero) enterPhase(w *World) {
	h.Phased = true
	h.phaseLeft = phaseDuration
	w.ring(h.Center(), 14, colSky, 140, 3)
	w.flashWith(0.12, colSky.R, colSky.G, colSky.B)
}

// exitPhase pops the hero back into 3D. If an enemy is nearby the hero
// lands on it with a chained strike.
func (h *Hero) exitPhase(w *World) {
	h.Phased = false
	h.phaseLeft = 0
	w.ring(h.Center(), 14, colSky, 140, 3)
	e := w.nearestEnemy(h.Pos, 420)
	if e == nil {
		return
	}
	dir := e.Pos.Sub(h.Pos).FlatNorm()
	if dir == (Vec3{}) {
		dir = h.Facing
	}
	h.strikeFrom = h.Center()
	h.Pos = Vec3{e.Pos.X - dir.X*(e.Radius+h.Radius+18), e.Pos.Y - dir.Y*(e.Radius+h.Radius+18), e.Pos.Z}
	h.Pos.X = max(h.Radius, min(RoomW-h.Radius, h.Pos.X))
	h.Pos.Y = max(h.Radius, min(RoomD-h.Radius, h.Pos.Y))
	h.Vel = Vec3{}
	h.Facing = dir
	h.strikeTo = h.Center()
	h.strikeVis = 0.25
	w.hitEnemy(e, 24, Vec3{dir.X * 460, dir.Y * 460, 200}, 0.7)
	w.gain(0.5, 8)
	w.hitstop = max(w.hitstop, 0.08)
	w.shake = max(w.shake, 9)
	w.burst(e.Center(), 16, colSky, 300, 3)
	w.floatText(h.Pos.Add(Vec3{0, 0, 100}), "CHAIN!", colSky)
}

func (h *Hero) kick(w *World) {
	if e := w.nearestEnemy(h.Pos, 200); e != nil {
		if d := e.Pos.Sub(h.Pos).FlatNorm(); d != (Vec3{}) {
			h.Facing = d
		}
	}
	h.kickCD = 0.26
	if h.comboWin > 0 {
		h.kickStep = (h.kickStep + 1) % 3
	} else {
		h.kickStep = 0
	}
	h.comboWin = 0.7
	h.kickVis = 0.15
	h.Pos = h.Pos.Add(h.Facing.Scale(12))

	dmg, kb, up := 9.0, 240.0, 0.0
	finisher := h.kickStep == 2
	if finisher {
		dmg, kb, up = 16, 520, 220
	}
	hit := false
	for _, e := range w.Enemies {
		d := e.Pos.Sub(h.Pos)
		fl := d.FlatLen()
		if fl > 80+e.Radius || math.Abs(e.Pos.Z-h.Pos.Z) > 90 {
			continue
		}
		dir := d.FlatNorm()
		if dir == (Vec3{}) {
			dir = h.Facing
		} else if dir.X*h.Facing.X+dir.Y*h.Facing.Y < 0.2 {
			continue
		}
		w.hitEnemy(e, dmg, Vec3{dir.X * kb, dir.Y * kb, up}, 0.4)
		w.gain(0.25, 4)
		hit = true
	}
	if hit {
		w.hitstop = max(w.hitstop, 0.05)
		w.shake = max(w.shake, 4)
		if finisher {
			w.hitstop = max(w.hitstop, 0.1)
			w.shake = max(w.shake, 9)
		}
	}
}

func (h *Hero) throw(w *World) {
	item := heroItems[h.itemIdx%len(heroItems)]
	h.itemIdx++
	h.throwCD = 0.22

	from := h.Pos.Add(Vec3{0, 0, 52}).Add(h.Facing.Scale(18))
	dir := h.Facing
	if e := w.nearestEnemy(h.Pos, 700); e != nil {
		dir = e.Center().Sub(from).Norm()
	}
	speed, dmg, fast := 520.0, item.dmg, false
	if h.MomentumT > 0 {
		speed, dmg, fast = speed*2.5, dmg*4, true
	}
	w.Projs = append(w.Projs, newHeroProjectile(item.kind, from, dir, speed, dmg, fast))
}
