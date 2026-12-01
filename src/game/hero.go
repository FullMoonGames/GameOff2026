package game

import (
	"math"
)

// The hero fights with whatever is lying around the lab.
var heroItems = []ProjKind{ProjPen, ProjCoin, ProjTissue}

// itemDamage is what a thrown item of that kind does.
func itemDamage(k ProjKind) float64 {
	t := bal.Hero.Throw
	switch k {
	case ProjCoin:
		return t.CoinDamage
	case ProjTissue:
		return t.TissueDamage
	}
	return t.PenDamage
}

// throwVisTime is how long the throwing arm stays out (animation only).
const throwVisTime = 0.14

type Hero struct {
	Entity
	HP, Energy, Ult float64
	Facing          Vec3

	kickCD, throwCD, invuln float64
	missileAt               float64 // when a missile last hit him: a salvo shoves him once, not once per missile
	hadMissile              bool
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

	// The boss (boss.go).
	nullT   float64 // powers 1 to 4 are switched off while > 0 (the ultimate stays)
	shove   Vec3    // a push or pull: velocity that fades on its own
	momAt   float64 // when the hero last cast Momentum, and whether it was a pull: what answers a shove
	momPull bool
	ChargeT float64 // kicks and throws hit harder for a while after leaving a surface

	// The dash: a short lunge with no invulnerability, for repositioning.
	dashT, dashCD, dashVis float64
	dashDir, dashFrom      Vec3
	itemIdx                int

	Walk   float64
	Moving bool

	strikeFrom, strikeTo Vec3
	strikeVis            float64

	// Sprite animation (animation only; never read by the simulation).
	animT float64 // seconds alive, drives the idle clip
	act   action  // the one-shot animation playing, if any
	actT  float64 // seconds into it
}

func newHero() *Hero {
	h := &Hero{HP: bal.Hero.MaxHP, Energy: bal.Hero.StartEnergy, Facing: Vec3{Y: 1}, momAt: -999}
	h.Init(RoomW/2, RoomD*0.7, 0, 0, 0, 0)
	h.Radius, h.Height = bal.Hero.Radius, bal.Hero.Height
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
	h.ChargeT = max(0, h.ChargeT-Dt)
	h.nullT = max(0, h.nullT-Dt)
	h.dashCD = max(0, h.dashCD-Dt)
	h.dashVis = max(0, h.dashVis-Dt)
	h.animT += Dt
	if h.act != actNone {
		h.actT += Dt
	}
	if h.comboWin > 0 {
		h.comboWin -= Dt
	}
	h.Energy = min(bal.Hero.MaxEnergy, h.Energy+bal.Hero.EnergyRegen*(1+bal.Aura.RegenBonus*w.auraFrac())*Dt)
	if w.TimeStop <= 0 {
		h.Ult = min(bal.Hero.MaxUlt, h.Ult+bal.Aura.UltRegenAtFull*w.auraFrac()*Dt)
	}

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

	if in.Dash && h.dashCD <= 0 && !h.Phased {
		h.startDash(w, mx, my)
	}
	if h.Phased {
		h.shove = Vec3{} // inside a surface nothing can throw him
		h.slide(w, mx, my)
	} else {
		if h.dashT > 0 {
			h.dashT -= Dt
			h.Pos = h.Pos.Add(h.dashDir.Scale(bal.Hero.Dash.Distance / bal.Hero.Dash.Duration * Dt))
		} else {
			h.Pos.X += mx * bal.Hero.MoveSpeed * Dt
			h.Pos.Y += my * bal.Hero.MoveSpeed * Dt
		}
		// While shifting the space ahead the direction keys pick the surface, not the aim.
		if h.Moving && !in.Modifier {
			h.Facing = Vec3{X: mx, Y: my}.FlatNorm()
		}
		h.Vel.Z -= bal.World.Gravity * Dt
		h.Pos.Z += h.Vel.Z * Dt
		if h.Pos.Z <= 0 {
			h.Pos.Z, h.Vel.Z = 0, 0
		}
		if sp := h.shove.FlatLen(); sp > 0 {
			h.Pos = h.Pos.Add(h.shove.Scale(Dt))
			h.shove = h.shove.Scale(max(0, 1-bal.Boss.Push.Decay*Dt))
			if h.shove.FlatLen() < 30 {
				h.shove = Vec3{}
			}
		}
		before := h.Pos
		h.Pos.X = max(h.Radius, min(RoomW-h.Radius, h.Pos.X))
		h.Pos.Y = max(h.Radius, min(RoomD-h.Radius, h.Pos.Y))
		if sp := h.shove.FlatLen(); sp > bal.Boss.Push.WallSpeed && (h.Pos.X != before.X || h.Pos.Y != before.Y) {
			// Thrown into the wall.
			h.shove = Vec3{}
			w.floatText(h.Pos.Add(Vec3{0, 0, 100}), "SLAMMED", colRed)
			w.damageHero(bal.Boss.Push.WallDamage, before)
		}
		h.ghost = h.Pos
		h.PhaseT = max(0, h.PhaseT-Dt/bal.Powers.Dimension.BlendTime)
	}

	if in.Dimension {
		switch {
		case h.Phased && !in.Modifier:
			h.exitPhase(w) // leaving a surface is always allowed
		case h.nulled(w):
		case in.Modifier:
			h.play(actSwipe)
			h.shiftSpace(w, in)
		case w.spend(bal.Powers.Dimension.Cost):
			h.play(actSwipe)
			h.enterPhase(w, chooseSurface(in, h.Pos))
		}
	}
	if in.Momentum && !h.nulled(w) {
		if w.spend(bal.Powers.Momentum.Cost) {
			h.play(actShove)
			h.momAt, h.momPull = w.T, in.Modifier // what answers a shove of the boss's
			w.castMomentum(Vec3{X: mx, Y: my}.FlatNorm(), in.Modifier)
		}
	}
	if in.Size && !h.nulled(w) && w.spend(bal.Powers.Size.Cost) {
		h.play(actCoin)
		w.castSize(in)
	}
	if in.Force && !h.nulled(w) && w.spend(bal.Powers.Gravity.Cost) {
		h.play(actPoint)
		// The held direction aims the ball; with none held it flies the way the hero faces.
		w.castGravity(Vec3{X: mx, Y: my}.FlatNorm(), in.Modifier)
	}
	if in.Time {
		switch {
		case h.Ult < bal.Hero.MaxUlt:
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
		h.play(actKick)
		h.kick(w)
	}
	if in.Throw && h.throwCD <= 0 {
		h.play(actThrow)
		h.throw(w)
	}
}

// slide moves the hero inside the surface they are pressed into. Only the two
// in-plane axes ever change, so there is no moving "into" or "out of" the wall.
func (h *Hero) slide(w *World, mx, my float64) {
	step := h.Surf.Slide(mx, my, bal.Hero.MoveSpeed*bal.Powers.Dimension.SlideSpeedMult*Dt)
	h.Pos = h.Surf.Snap(h.Pos.Add(step), h.Radius, h.Height)
	h.Vel = Vec3{}
	h.surfPos = h.Pos
	if d := (Vec3{step.X, step.Y, 0}).FlatNorm(); d != (Vec3{}) {
		h.Facing = d
	}
	h.PhaseT = min(1, h.PhaseT+Dt/bal.Powers.Dimension.BlendTime)

	h.phaseAge += Dt
	h.Energy = max(0, h.Energy-bal.Powers.Dimension.DrainPerSecond*Dt)
	if h.phaseAge >= bal.Powers.Dimension.MinStay && h.Energy <= 0 {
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
	h.ChargeT = bal.Powers.Dimension.ChargeWindow
	w.floatText(h.Pos.Add(Vec3{0, 0, 120}), "CHARGED", colSky)
	e := w.nearestEnemy(h.Pos, bal.Powers.Dimension.ChainRange)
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
	d := bal.Powers.Dimension
	w.heroHit(e, d.ChainDamage, Vec3{dir.X * d.ChainKnockback, dir.Y * d.ChainKnockback, d.ChainLift}, d.ChainStun)
	w.gain(d.ChainEnergyGain, d.ChainUltGain)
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
	if f < bal.Powers.Dimension.ShiftNear || f > bal.Powers.Dimension.ShiftRange {
		return false
	}
	lateral := abs(d.X*-h.Facing.Y + d.Y*h.Facing.X)
	return lateral <= shiftHalfWidth(f)
}

// shiftHalfWidth is how far to either side of the facing line the cone reaches
// at distance f ahead: a little wider than the hero near his feet, opening out.
func shiftHalfWidth(f float64) float64 {
	return bal.Powers.Dimension.ShiftHalfWidth + bal.Powers.Dimension.ShiftWiden*max(f, 0)
}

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
	if !w.spend(bal.Powers.Dimension.Cost) {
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
	k := bal.Hero.Kick
	if e := w.nearestEnemy(h.Pos, k.AutoAimRange); e != nil {
		if d := e.Pos.Sub(h.Pos).FlatNorm(); d != (Vec3{}) {
			h.Facing = d
		}
	}
	h.kickCD = bal.Hero.Kick.Cooldown
	if h.comboWin > 0 {
		h.kickStep = (h.kickStep + 1) % 3
	} else {
		h.kickStep = 0
	}
	h.comboWin = k.ComboWindow
	h.kickVis = bal.Hero.Kick.Cooldown
	h.Pos = h.Pos.Add(h.Facing.Scale(k.Lunge))

	dmg, kb, up := k.Damage, k.Knockback, 0.0
	finisher := h.kickStep == 2
	if finisher {
		dmg, kb, up = k.FinisherDamage, k.FinisherKnockback, k.FinisherLift
	}
	hit := false
	for _, e := range w.Enemies {
		if e.inWall() || e.untouchable() {
			continue
		}
		d := e.Pos.Sub(h.Pos)
		fl := d.FlatLen()
		if fl > k.Reach+e.Radius || math.Abs(e.Pos.Z-h.Pos.Z) > k.HeightTolerance {
			continue
		}
		dir := d.FlatNorm()
		if dir == (Vec3{}) {
			dir = h.Facing
		} else if dir.X*h.Facing.X+dir.Y*h.Facing.Y < k.FrontDot {
			continue
		}
		w.heroHit(e, dmg, Vec3{dir.X * kb, dir.Y * kb, up}, k.Stun)
		w.gain(k.EnergyGain, k.UltGain)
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
	h.throwCD = bal.Hero.Throw.Cooldown

	from := h.Pos.Add(Vec3{0, 0, 52}).Add(h.Facing.Scale(18))
	dir := h.Facing
	if e := w.nearestEnemy(h.Pos, bal.Hero.Throw.AutoAimRange); e != nil {
		dir = e.Center().Sub(from).Norm()
	}
	h.throwDir = dir
	h.throwVis = throwVisTime
	speed, dmg, fast := bal.Hero.Throw.Speed, itemDamage(item), false
	if h.MomentumT > 0 {
		m := bal.Powers.Momentum
		speed, dmg, fast = speed*m.ItemSpeedMult, dmg*m.ItemDamageMult, true
	}
	w.Projs = append(w.Projs, newHeroProjectile(item, from, dir, speed, dmg, fast))
	w.sound(SndThrow)
}

// dodgeTarget is where an attack coming from `from` lands on the hero. For a moment
// after he shifts into a surface he is also still where he stood, so an attack that
// was already coming counts as dodged instead of just missing: it is aimed at
// whichever of the two spots is closer to the attacker.
func (h *Hero) dodgeTarget(from Vec3) Vec3 {
	if h.Phased && h.phaseAge < bal.Powers.Dimension.DodgeWindow {
		if h.ghost.Sub(from).FlatLen() < h.Pos.Sub(from).FlatLen() {
			return h.ghost
		}
	}
	return h.Pos
}

// startDash is a short lunge in the held direction (or the way the hero faces).
// It is quick and carries him a fair way, but gives no invulnerability: it is for
// getting into range of the short powers, not for avoiding hits.
func (h *Hero) startDash(w *World, mx, my float64) {
	dir := Vec3{X: mx, Y: my}.FlatNorm()
	if dir == (Vec3{}) {
		dir = h.Facing
	}
	d := bal.Hero.Dash
	h.dashDir, h.dashFrom = dir, h.Pos
	h.dashT, h.dashCD, h.dashVis = d.Duration, d.Cooldown, d.Duration+0.12
	h.Facing = dir
	w.burst(h.Pos.Add(Vec3{0, 0, 20}), 5, colWhite, 160, 2)
	w.sound(SndDash)
}

// Fill tops up the energy bars and the ult gauge (a developer shortcut).
func (h *Hero) Fill() { h.Energy, h.Ult = bal.Hero.MaxEnergy, bal.Hero.MaxUlt }

// nulled reports whether the boss has switched the hero's powers off, saying so
// when a power is tried. The ultimate is not affected: it must always be there
// to answer his.
func (h *Hero) nulled(w *World) bool {
	if h.nullT <= 0 {
		return false
	}
	w.floatText(h.Pos.Add(Vec3{0, 0, 100}), "NULLIFIED", colRed)
	return true
}
