package game

import (
	"math"
)

const (
	heroSpeed  = 320.0
	phaseBlend = 0.12
	kickDur    = 0.18
	throwDur   = 0.14

	// Dimension shift has no fixed timer. The hero stays in the surface for
	// at least phaseMinStay, then is drained of phaseDrain bars per second
	// and pops out when the energy runs dry (or the player leaves early).
	phaseMinStay = 0.5
	phaseDrain   = 0.35

	// The space-shift cone is small: only what is close in front of the hero.
	shiftRange = 190.0 // how far ahead it reaches
	shiftNear  = -30.0 // and a little behind his feet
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
	kickVis, throwVis       float64
	comboWin                float64
	kickStep                int
	throwDir                Vec3

	// Dimension shift. While Phased, Pos is the hero's real position on
	// Surf. ghost and surfPos only drive the sink-in / pop-out animation.
	Phased   bool
	Surf     Surface
	PhaseT   float64
	phaseAge float64
	ghost    Vec3
	surfPos  Vec3

	MomentumT float64 // thrown items are fast and piercing while > 0
	itemIdx   int

	Walk   float64
	Moving bool

	strikeFrom, strikeTo Vec3
	strikeVis            float64
}

func newHero() *Hero {
	h := &Hero{HP: MaxHP, Energy: 3, Facing: Vec3{Y: 1}}
	h.Init(RoomW/2, RoomD*0.7, 0, 0, 0, 0)
	h.Radius, h.Height = 16, 80
	h.ghost = h.Pos
	return h
}

// drawPos is where the body is drawn, blending between free space and the surface.
func (h *Hero) drawPos() Vec3 {
	if h.PhaseT <= 0 {
		return h.Pos
	}
	return h.ghost.Lerp(h.surfPos, h.PhaseT)
}

func (h *Hero) Update(w *World, in Input) {
	h.kickCD = max(0, h.kickCD-Dt)
	h.throwCD = max(0, h.throwCD-Dt)
	h.invuln = max(0, h.invuln-Dt)
	h.kickVis = max(0, h.kickVis-Dt)
	h.throwVis = max(0, h.throwVis-Dt)
	h.strikeVis = max(0, h.strikeVis-Dt)
	h.MomentumT = max(0, h.MomentumT-Dt)
	if h.comboWin > 0 {
		h.comboWin -= Dt
	}
	h.Energy = min(MaxEnergy, h.Energy+0.2*Dt)

	// In the 4D shift the hero is not in the room: his copies are doing the work.
	if w.TimeStop > 0 {
		h.Moving = false
		return
	}

	mx, my := in.MoveX, in.MoveY
	if l := math.Hypot(mx, my); l > 1 {
		mx, my = mx/l, my/l
	}
	h.Moving = mx != 0 || my != 0
	if h.Moving {
		h.Walk += Dt * 14
	}

	if h.Phased {
		h.slide(w, mx, my)
	} else {
		h.Pos.X += mx * heroSpeed * Dt
		h.Pos.Y += my * heroSpeed * Dt
		// While shifting the space ahead the direction keys pick the surface, not the aim.
		if h.Moving && !in.Modifier {
			h.Facing = Vec3{X: mx, Y: my}.FlatNorm()
		}
		h.Vel.Z -= Gravity * Dt
		h.Pos.Z += h.Vel.Z * Dt
		if h.Pos.Z <= 0 {
			h.Pos.Z, h.Vel.Z = 0, 0
		}
		h.Pos.X = max(h.Radius, min(RoomW-h.Radius, h.Pos.X))
		h.Pos.Y = max(h.Radius, min(RoomD-h.Radius, h.Pos.Y))
		h.ghost = h.Pos
		h.PhaseT = max(0, h.PhaseT-Dt/phaseBlend)
	}

	if in.Dimension {
		switch {
		case in.Modifier:
			h.shiftSpace(w, in)
		case h.Phased:
			h.exitPhase(w)
		case w.spend(CostDimension):
			h.enterPhase(w, chooseSurface(in, h.Pos))
		}
	}
	if in.Momentum {
		if w.spend(CostMomentum) {
			w.castMomentum(Vec3{X: mx, Y: my}.FlatNorm(), in.Modifier)
		}
	}
	if in.Size && w.spend(CostSize) {
		w.castSize(in)
	}
	if in.Force && w.spend(CostForce) {
		// The held direction aims the ball; with none held it flies the way the hero faces.
		w.castGravity(Vec3{X: mx, Y: my}.FlatNorm(), in.Modifier)
	}
	if in.Time {
		switch {
		case h.Ult < MaxUlt:
			w.floatText(h.Pos.Add(Vec3{0, 0, 100}), "ULT NOT READY", colRed)
		case !w.hasBlitzTargets():
			w.floatText(h.Pos.Add(Vec3{0, 0, 100}), "NO TARGETS", colRed)
		default:
			h.Ult = 0
			w.castTime()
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

// slide moves the hero inside the surface they are pressed into. Only the two
// in-plane axes ever change, so there is no moving "into" or "out of" the wall.
func (h *Hero) slide(w *World, mx, my float64) {
	step := h.Surf.Slide(mx, my, heroSpeed*1.2*Dt)
	h.Pos = h.Surf.Snap(h.Pos.Add(step), h.Radius, h.Height)
	h.Vel = Vec3{}
	h.surfPos = h.Pos
	if d := (Vec3{step.X, step.Y, 0}).FlatNorm(); d != (Vec3{}) {
		h.Facing = d
	}
	h.PhaseT = min(1, h.PhaseT+Dt/phaseBlend)

	h.phaseAge += Dt
	h.Energy = max(0, h.Energy-phaseDrain*Dt)
	if h.phaseAge >= phaseMinStay && h.Energy <= 0 {
		h.exitPhase(w)
	}
}

func (h *Hero) enterPhase(w *World, s Surface) {
	h.Phased = true
	h.Surf = s
	h.phaseAge = 0
	h.ghost = h.Pos
	h.Pos = s.Snap(h.Pos, h.Radius, h.Height)
	h.surfPos = h.Pos
	h.Vel = Vec3{}
	w.ring(s.center(h.Pos, h.Height), 14, colSky, 160, 3)
	w.flashWith(0.1, colSky.R, colSky.G, colSky.B)
	w.sound(SndPhaseIn)
}

// popOut puts the hero back into the room, just outside the surface.
func (h *Hero) popOut(w *World) {
	h.Phased = false
	h.surfPos = h.Pos
	w.ring(h.Surf.center(h.Pos, h.Height), 14, colSky, 160, 3)
	w.sound(SndPhaseOut)

	// Step out of the surface into the room.
	h.Pos = h.Pos.Add(h.Surf.Normal().Scale(h.Radius + 4))
	h.Pos.X = max(h.Radius, min(RoomW-h.Radius, h.Pos.X))
	h.Pos.Y = max(h.Radius, min(RoomD-h.Radius, h.Pos.Y))
	h.Pos.Z = max(0, h.Pos.Z)
	h.ghost = h.Pos
	h.Vel = Vec3{}
}

// exitPhase pops the hero back into 3D. If an enemy is nearby the hero
// lands on it with a chained strike.
func (h *Hero) exitPhase(w *World) {
	h.popOut(w)
	e := w.nearestEnemy(h.Pos, 420)
	if e == nil {
		return
	}
	dir := e.Pos.Sub(h.Pos).FlatNorm()
	if dir == (Vec3{}) {
		dir = h.Facing
	}
	h.strikeFrom = h.surfPos.Add(Vec3{0, 0, h.Height / 2})
	h.Pos = Vec3{e.Pos.X - dir.X*(e.Radius+h.Radius+18), e.Pos.Y - dir.Y*(e.Radius+h.Radius+18), e.Pos.Z}
	h.Pos.X = max(h.Radius, min(RoomW-h.Radius, h.Pos.X))
	h.Pos.Y = max(h.Radius, min(RoomD-h.Radius, h.Pos.Y))
	h.ghost = h.Pos
	h.Facing = dir
	h.strikeTo = h.Center()
	h.strikeVis = 0.25
	w.hitEnemy(e, 26, Vec3{dir.X * 520, dir.Y * 520, 200}, 0.5)
	w.gain(0.5, 8)
	w.hitstop = max(w.hitstop, 0.06)
	w.shake = max(w.shake, 9)
	w.burst(e.Center(), 16, colSky, 300, 3)
	w.floatText(h.Pos.Add(Vec3{0, 0, 100}), "CHAIN!", colSky)
	w.sound(SndFinisher)
}

// inShiftCone reports whether p is in the space the hero is facing: a cone that
// opens ahead of them. It is a little wider than the hero near their feet.
func (h *Hero) inShiftCone(p Vec3) bool {
	d := p.Sub(h.Pos)
	f := d.X*h.Facing.X + d.Y*h.Facing.Y
	if f < shiftNear || f > shiftRange {
		return false
	}
	lateral := abs(d.X*-h.Facing.Y + d.Y*h.Facing.X)
	return lateral <= shiftHalfWidth(f)
}

// shiftHalfWidth is how far to either side of the facing line the cone reaches
// at distance f ahead: a little wider than the hero near his feet, opening out.
func shiftHalfWidth(f float64) float64 { return 50 + 0.35*max(f, 0) }

// shiftSpace is dimension shift aimed at the space in front of the hero
// instead of the hero. Every enemy and projectile in that space is pressed into
// the surface the held direction names (facing direction if none is held), and
// each keeps the momentum it already had.
func (h *Hero) shiftSpace(w *World, in Input) {
	s := heldSurface(in)
	if s == SurfNone {
		s = facingSurface(h.Facing)
	}
	var enemies []*Enemy
	for _, e := range w.Enemies {
		if !e.dead && !e.inWall() && h.inShiftCone(e.Pos) {
			enemies = append(enemies, e)
		}
	}
	var projs []*Projectile
	for _, p := range w.Projs {
		if !p.inWall() && p.Life > 0 && h.inShiftCone(p.Pos) {
			projs = append(projs, p)
		}
	}
	if len(enemies)+len(projs) == 0 {
		w.floatText(h.Pos.Add(Vec3{0, 0, 100}), "NOTHING THERE", colRed)
		return
	}
	if !w.spend(CostDimension) {
		return
	}
	for _, e := range enemies {
		e.enterSurface(w, s)
	}
	for _, p := range projs {
		p.enterSurface(s)
	}
	w.shiftFx = shiftFx{pos: h.Pos, facing: h.Facing, surf: s, t: shiftFxTime}
	w.shake = max(w.shake, 4)
	w.flashWith(0.1, colSky.R, colSky.G, colSky.B)
	w.floatText(h.Pos.Add(Vec3{0, 0, 100}), "SPACE -> "+s.String(), colSky)
	w.sound(SndPhaseIn)
}

func (h *Hero) kick(w *World) {
	if e := w.nearestEnemy(h.Pos, 220); e != nil {
		if d := e.Pos.Sub(h.Pos).FlatNorm(); d != (Vec3{}) {
			h.Facing = d
		}
	}
	h.kickCD = kickDur
	if h.comboWin > 0 {
		h.kickStep = (h.kickStep + 1) % 3
	} else {
		h.kickStep = 0
	}
	h.comboWin = 0.6
	h.kickVis = kickDur
	h.Pos = h.Pos.Add(h.Facing.Scale(16))

	dmg, kb, up := 11.0, 260.0, 0.0
	finisher := h.kickStep == 2
	if finisher {
		dmg, kb, up = 20, 560, 240
	}
	hit := false
	for _, e := range w.Enemies {
		if e.inWall() {
			continue
		}
		d := e.Pos.Sub(h.Pos)
		fl := d.FlatLen()
		if fl > 84+e.Radius || math.Abs(e.Pos.Z-h.Pos.Z) > 90 {
			continue
		}
		dir := d.FlatNorm()
		if dir == (Vec3{}) {
			dir = h.Facing
		} else if dir.X*h.Facing.X+dir.Y*h.Facing.Y < 0.2 {
			continue
		}
		w.hitEnemy(e, dmg, Vec3{dir.X * kb, dir.Y * kb, up}, 0.3)
		w.gain(0.35, 5)
		hit = true
	}
	if finisher {
		w.sound(SndFinisher)
	} else {
		w.sound(SndKick)
	}
	if hit {
		w.sound(SndHit)
		w.hitstop = max(w.hitstop, 0.035)
		w.shake = max(w.shake, 4)
		if finisher {
			w.hitstop = max(w.hitstop, 0.07)
			w.shake = max(w.shake, 9)
		}
	}
}

func (h *Hero) throw(w *World) {
	item := heroItems[h.itemIdx%len(heroItems)]
	h.itemIdx++
	h.throwCD = 0.15

	from := h.Pos.Add(Vec3{0, 0, 52}).Add(h.Facing.Scale(18))
	dir := h.Facing
	if e := w.nearestEnemy(h.Pos, 700); e != nil {
		dir = e.Center().Sub(from).Norm()
	}
	h.throwDir = dir
	h.throwVis = throwDur
	speed, dmg, fast := ThrowSpeed, item.dmg, false
	if h.MomentumT > 0 {
		speed, dmg, fast = speed*2.2, dmg*4, true
	}
	w.Projs = append(w.Projs, newHeroProjectile(item.kind, from, dir, speed, dmg, fast))
	w.sound(SndThrow)
}
