package game

import (
	"math"
	"math/rand/v2"
)

type EnemyKind int

const (
	Melee EnemyKind = iota
	Ranged
	Elite  // holds the key to the next room; see elite.go
	Bomber // lobs bombs; see hazard.go
	Beamer // fires a laser beam; see hazard.go
)

type enemyState int

const (
	stChase enemyState = iota
	stWindup
	stStrike
)

type Enemy struct {
	Entity
	Kind      EnemyKind
	HP, MaxHP float64

	state  enemyState
	timer  float64
	cd     float64
	atkDir Vec3
	want   Vec3 // velocity the AI is asking for this frame (flat)

	stun, bound, flash, fireVis float64
	tell                        float64 // brief body pulse as a wind-up begins
	pulled                      float64 // seconds left of being caught in a gravity field
	aim                         Vec3    // where a ranged enemy is aiming; locks shortly before it fires
	airborne                    bool
	dead                        bool
	shovedBy                    *Shield
	el                          *elite    // set for an Elite: its moves and defences
	beam                        beamState // a Beamer's current line

	// Dimension shift: pressed into surf for phaseLeft seconds, then ejected.
	// inVel is the momentum along the surface it carries while inside, and
	// inNormal the speed it had into the surface, which comes back out.
	surf      Surface
	phaseT    float64
	phaseLeft float64
	ghost     Vec3
	surfPos   Vec3
	inVel     Vec3
	inNormal  float64
	ejected   bool
	ejectLeft float64
	victims   map[*Enemy]bool

	// Thrown by a momentum shift: it slides away and slows down on its own, and
	// is only hurt (and only hurts others) if it crashes into something.
	thrown    bool
	crashMult float64 // how much harder its crashes hit while Momentum is what threw it (0 is normal)

	Walk   float64
	strafe float64

	animT  float64 // clip seconds of the walk or run cycle, advanced by the speed it moves at
	hitAge float64 // seconds since it was last hit (plays the hit reaction)

	bobPhase float64 // where this drone is in its hover bob, so a group does not bob in step
}

func newEnemy(k EnemyKind, at Vec3, hpScale float64) *Enemy {
	e := &Enemy{hitAge: 99, bobPhase: rand.Float64() * 2 * math.Pi, Kind: k, cd: bal.Enemies.Melee.FirstCooldown + rand.Float64()*bal.Enemies.Melee.FirstCooldownSpread, strafe: 1}
	if rand.IntN(2) == 0 {
		e.strafe = -1
	}
	e.Pos = at
	e.ghost = at
	switch k {
	case Melee:
		m := bal.Enemies.Melee
		e.HP, e.Radius, e.Height = m.HP*hpScale, m.Radius, m.Height
	case Ranged:
		r := bal.Enemies.Ranged
		e.HP, e.Radius, e.Height = r.HP*hpScale, r.Radius, r.Height
		e.cd = r.FirstCooldown + rand.Float64()*r.FirstCooldownSpread
	case Bomber:
		b := bal.Enemies.Bomber
		e.HP, e.Radius, e.Height = b.HP*hpScale, b.Radius, b.Height
		e.cd = b.FirstCooldown + rand.Float64()*b.FirstCooldownSpread
	case Beamer:
		b := bal.Enemies.Beamer
		e.HP, e.Radius, e.Height = b.HP*hpScale, b.Radius, b.Height
		e.cd = b.FirstCooldown + rand.Float64()*b.FirstCooldownSpread
	}
	e.MaxHP = e.HP
	return e
}

// Disabled reports whether the enemy is unable to act.
func (e *Enemy) Disabled() bool { return e.airborne || e.stun > 0 || e.bound > 0 || e.pulled > 0 }

// inWall reports whether the enemy is pressed into a surface and untouchable.
func (e *Enemy) inWall() bool { return e.surf != SurfNone }

// Speed is the enemy's current speed, used for damage and effects.
func (e *Enemy) Speed() float64 { return e.Vel.Len() }

// drawPos is where the body is drawn, blending toward the surface while sucked in.
func (e *Enemy) drawPos() Vec3 {
	if e.surf == SurfNone {
		return e.Pos
	}
	return e.ghost.Lerp(e.surfPos, e.phaseT)
}

func (e *Enemy) Update(w *World, dt float64) {
	if dt == 0 || e.dead {
		return
	}
	e.flash = max(0, e.flash-dt)
	e.fireVis = max(0, e.fireVis-dt)
	e.stun = max(0, e.stun-dt)
	e.bound = max(0, e.bound-dt)
	e.tell = max(0, e.tell-dt)
	e.pulled = max(0, e.pulled-dt)
	e.advanceGait(dt)
	e.hitAge += dt
	if e.inWall() {
		e.updateInWall(w, dt)
		return
	}
	if e.ejected {
		e.updateEjected(w, dt)
		return
	}
	if e.Kind == Elite {
		e.eliteUpdate(w, dt)
		return
	}
	e.ghost = e.Pos

	e.want = Vec3{}
	if e.Disabled() {
		if e.state != stChase {
			e.state, e.cd = stChase, 0.4
		}
	} else {
		switch e.Kind {
		case Melee:
			e.meleeAI(w, dt)
		case Ranged:
			e.rangedAI(w, dt)
		case Bomber:
			e.bomberAI(w, dt)
		case Beamer:
			e.beamerAI(w, dt)
		}
	}
	e.physics(w, dt)
	if e.thrown {
		e.updateThrown(w)
	}
	if !e.thrown {
		e.crashMult = 0
	}
}

func (e *Enemy) physics(w *World, dt float64) {
	e.Vel.Z -= bal.World.Gravity * dt
	e.Pos.Z += e.Vel.Z * dt

	impact := math.Abs(e.Vel.Z)
	top := RoomH - e.Height
	switch {
	case e.Pos.Z <= 0:
		e.Pos.Z = 0
		if e.airborne && e.Vel.Z < 0 && impact > bal.Enemies.Common.ImpactThreshold {
			dmg := impact * bal.Enemies.Common.FallDamagePerSpd
			e.stun = max(e.stun, 1.0)
			w.shake = max(w.shake, 7)
			w.ring(e.Pos, 12, colPeach, 200, 3)
			w.sound(SndSlam)
			w.hitEnemy(e, dmg, Vec3{}, 1.0)
		}
		e.Vel.Z = 0
	case e.Pos.Z >= top:
		e.Pos.Z = top
		if e.Vel.Z > bal.Enemies.Common.ImpactThreshold {
			w.shake = max(w.shake, 6)
			w.ring(e.Pos.Add(Vec3{0, 0, e.Height}), 10, colMauve, 180, 3)
			w.sound(SndSlam)
			w.hitEnemy(e, bal.Enemies.Common.CeilingDamage, Vec3{}, 0.8)
		}
		e.Vel.Z = 0
	}
	e.airborne = e.Pos.Z > 2

	// Ramp the flat velocity toward what the AI wants. Slowing (or being over
	// the wanted speed after a knockback) uses the deceleration.
	cur := Vec3{e.Vel.X, e.Vel.Y, 0}
	if e.pulled > 0 {
		// Caught in a gravity field: it has no say in where it goes, and only
		// drag slows it, so it settles at the centre instead of fighting the pull.
		cur = cur.Scale(max(0, 1-bal.Powers.Gravity.Drag*dt))
	} else {
		rate := bal.Enemies.Common.Accel
		if e.want.FlatLen() < cur.FlatLen() {
			rate = bal.Enemies.Common.Decel
		}
		dv := e.want.Sub(cur)
		if l := dv.FlatLen(); l <= rate*dt {
			cur = e.want
		} else {
			cur = cur.Add(dv.Scale(rate * dt / l))
		}
	}
	e.Vel.X, e.Vel.Y = cur.X, cur.Y

	e.Pos.X += e.Vel.X * dt
	e.Pos.Y += e.Vel.Y * dt
	vx, vy := e.Vel.X, e.Vel.Y
	if e.Pos.X < e.Radius {
		e.Pos.X, e.Vel.X = e.Radius, max(0, e.Vel.X)
	} else if e.Pos.X > RoomW-e.Radius {
		e.Pos.X, e.Vel.X = RoomW-e.Radius, min(0, e.Vel.X)
	}
	if e.Pos.Y < e.Radius {
		e.Pos.Y, e.Vel.Y = e.Radius, max(0, e.Vel.Y)
	} else if e.Pos.Y > RoomD-e.Radius {
		e.Pos.Y, e.Vel.Y = RoomD-e.Radius, min(0, e.Vel.Y)
	}
	// A thrown enemy that runs into the room crashes: that is the only way it takes damage.
	if e.thrown {
		if hit := math.Hypot(vx-e.Vel.X, vy-e.Vel.Y); hit >= bal.Enemies.Common.CrashMin {
			e.crash(w, hit, "WALL")
			e.thrown, e.victims = false, nil
		}
	}
}

// walk asks the physics for a flat velocity this frame; it does not move the body.
func (e *Enemy) walk(dir Vec3, speed, dt float64) {
	e.want = e.want.Add(dir.Scale(speed))
	e.Walk += dt * 11
}

// enterSurface presses the enemy into a surface. The part of its velocity along
// the surface is kept and carries it across while inside; the part heading into
// the surface is remembered and comes back out on release.
func (e *Enemy) enterSurface(w *World, s Surface) {
	n := s.Normal()
	v := e.Vel
	e.inNormal = max(0, -v.Dot(n))
	e.inVel = v.Sub(n.Scale(v.Dot(n)))

	if e.el != nil {
		e.el.interrupt()
	}
	e.surf = s
	e.ghost = e.Pos
	e.Pos = s.Snap(e.Pos, e.Radius, e.Height)
	e.surfPos = e.Pos
	e.phaseT = 0
	e.phaseLeft = bal.Enemies.Common.PhaseHold
	e.Vel = Vec3{}
	e.state, e.airborne = stChase, false
	w.ring(s.center(e.Pos, e.Height), 12, colPeach, 160, 3)
	w.floatText(e.ghost.Add(Vec3{0, 0, e.Height + 24}), "SUCKED IN", colPeach)
}

func (e *Enemy) updateInWall(w *World, dt float64) {
	e.phaseT = min(1, e.phaseT+dt/bal.Enemies.Common.PhaseBlend)

	// Slide across the surface with the momentum it went in with.
	e.inVel = e.inVel.Scale(max(0, 1-bal.Enemies.Common.InSurfaceDrag*dt))
	step := e.inVel.Scale(dt)
	want := e.Pos.Add(step)
	np := e.surf.Snap(want, e.Radius, e.Height)
	if np.X != want.X {
		e.inVel.X = 0
	}
	if np.Y != want.Y {
		e.inVel.Y = 0
	}
	if np.Z != want.Z {
		e.inVel.Z = 0
	}
	e.Pos, e.surfPos = np, np

	e.phaseLeft -= dt
	if e.phaseLeft > 0 {
		return
	}
	e.exitSurface(w)
}

// exitSurface fires the enemy back into the room. It leaves with the momentum it
// carried along the surface, the speed it had into the surface now pointing out,
// and a boost aimed at the nearest other enemy.
func (e *Enemy) exitSurface(w *World) {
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
	vel := e.inVel.Add(n.Scale(e.inNormal)).Add(dir.Scale(bal.Enemies.Common.EjectBoost))
	switch e.surf {
	case SurfFloor:
		vel.Z = max(vel.Z, 0.15*vel.Len())
	case SurfCeiling:
		vel.Z = min(vel.Z, -0.15*vel.Len())
	}

	e.surf, e.phaseT = SurfNone, 0
	e.inVel, e.inNormal = Vec3{}, 0
	e.ghost = e.Pos
	e.ejected, e.ejectLeft = true, bal.Enemies.Common.EjectTime
	e.victims = map[*Enemy]bool{}
	e.Vel = vel
	w.burst(e.Center(), 14, colPeach, 260, 3)
	w.shake = max(w.shake, 5)
	w.sound(SndEject)
}

// updateEjected flies the enemy on its momentum until it hits another enemy
// (damaging and scoring for each) or slams into the room. Faster hits hurt more.
func (e *Enemy) updateEjected(w *World, dt float64) {
	c := bal.Enemies.Common
	e.ghost = e.Pos
	e.ejectLeft -= dt
	e.Pos = e.Pos.Add(e.Vel.Scale(dt))
	e.Walk += dt * 20
	speed := e.Vel.Len()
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
		dmg := min(c.EjectHitCap, c.EjectHitBase+c.EjectHitPerSpd*speed)
		w.hitEnemy(o, dmg, Vec3{dir.X * 560, dir.Y * 560, 160}, 0.9)
		n := w.addAura(bal.Scoring.ChainCrashAura)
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
		e.victims = nil
		if slam {
			e.Vel = Vec3{}
			e.stun = max(e.stun, 1.1)
			w.shake = max(w.shake, 7)
			w.ring(e.Pos, 10, colPeach, 200, 3)
			w.sound(SndSlam)
			w.hitEnemy(e, min(c.EjectSlamCap, c.EjectSlamBase+c.EjectSlamPerSpd*speed), Vec3{}, 1.1)
		}
		// Out of time without hitting anything: keep the momentum and let
		// the normal deceleration bleed it off.
	}
}

// throwAway is a momentum shift on an enemy: it is flung opposite to the way it
// faces (it faces the hero), cancelling whatever it was doing. It then slows by
// the usual deceleration; it is only damaged if it crashes into something.
func (e *Enemy) throwAway(w *World, from Vec3) {
	w.gain(bal.Powers.Momentum.EnergyPerTarget, bal.Powers.Momentum.UltPerTarget)
	dir := e.Pos.Sub(from).FlatNorm()
	if dir == (Vec3{}) {
		dir = w.Hero.Facing
	}
	e.state, e.cd = stChase, 0.5
	mo := bal.Powers.Momentum
	v := mo.ThrowSpeed * e.pushScale()
	e.Vel = Vec3{dir.X * v, dir.Y * v, mo.ThrowLift}
	e.stun = max(e.stun, mo.ThrowStun*e.stunScale())
	e.crashMult = mo.CrashMult
	e.thrown = true
	e.victims = map[*Enemy]bool{}
	w.floatText(e.Pos.Add(Vec3{0, 0, e.Height + 24}), "THROWN", colTeal)
}

// pullIn is a momentum shift with Shift held: the enemy is dragged to the hero
// and stops, stunned, just in front of him. It is given exactly the speed that
// its deceleration brings to a stop there; anything in the way is crashed into.
func (e *Enemy) pullIn(w *World, h *Hero) {
	w.gain(bal.Powers.Momentum.EnergyPerTarget, bal.Powers.Momentum.UltPerTarget)
	to := h.Pos.Sub(e.Pos)
	travel := to.FlatLen() - (e.Radius + h.Radius + bal.Powers.Momentum.PullStop)
	dir := to.FlatNorm()
	e.state, e.cd = stChase, 0.5
	e.stun = max(e.stun, bal.Powers.Momentum.ThrowStun*e.stunScale())
	if travel <= 0 || dir == (Vec3{}) {
		return
	}
	v := min(bal.Powers.Momentum.ThrowSpeed, max(bal.Powers.Momentum.PullMinSpeed, math.Sqrt(2*bal.Enemies.Common.Decel*travel)))
	e.Vel = Vec3{dir.X * v, dir.Y * v, 0}
	e.thrown = true
	e.crashMult = bal.Powers.Momentum.CrashMult
	e.victims = map[*Enemy]bool{}
	w.floatText(e.Pos.Add(Vec3{0, 0, e.Height + 24}), "PULLED", colTeal)
}

// crashScale is the factor on the damage of this enemy's crashes.
func (e *Enemy) crashScale() float64 { return max(1, e.crashMult) }

// crash hurts an enemy that ran into something at speed.
func (e *Enemy) crash(w *World, speed float64, what string) {
	e.stun = max(e.stun, bal.Enemies.Common.CrashStun)
	w.shake = max(w.shake, 7)
	w.ring(e.Pos, 10, colPeach, 200, 3)
	w.sound(SndSlam)
	c := bal.Enemies.Common
	w.hitEnemy(e, e.crashScale()*min(c.CrashWallCap, c.CrashWallBase+c.CrashWallPerSpd*speed), Vec3{}, c.CrashStun)
	w.gain(c.CrashEnergyGain, c.CrashUltGain)
	n := w.addAura(bal.Scoring.CrashAura)
	w.floatText(e.Pos.Add(Vec3{0, 0, e.Height + 36}), what+" +"+itoa(n), colPeach)
}

// updateThrown watches a thrown enemy for crashes with other enemies. The ones
// it hits become thrown bodies themselves, so a throw can chain through a crowd.
func (e *Enemy) updateThrown(w *World) {
	speed := e.Vel.FlatLen()
	if speed < bal.Enemies.Common.ThrownMin {
		e.thrown, e.victims = false, nil
		return
	}
	dir := e.Vel.FlatNorm()
	for _, o := range w.Enemies {
		if o == e || o.dead || o.inWall() || o.ejected || e.victims[o] {
			continue
		}
		d := o.Pos.Sub(e.Pos)
		if d.FlatLen() > e.Radius+o.Radius+8 || math.Abs(d.Z) > 80 {
			continue
		}
		e.victims[o] = true
		c := bal.Enemies.Common
		w.hitEnemy(o, e.crashScale()*min(c.CrashEnemyCap, c.CrashEnemyBase+c.CrashEnemyPerSpd*speed), Vec3{dir.X * speed * 0.7, dir.Y * speed * 0.7, 80}, 0.9)
		o.thrown = true
		o.victims = map[*Enemy]bool{e: true}
		n := w.addAura(bal.Scoring.ChainCrashAura)
		w.floatText(o.Pos.Add(Vec3{0, 0, o.Height + 36}), "CRASH +"+itoa(n), colPeach)
		w.gain(c.CrashEnergyGain, c.CrashUltGain)
		w.hitEnemy(e, c.CrashSelfDamage, Vec3{}, 0.9) // the thrower is hurt too, and stopped short
		e.Vel = e.Vel.Scale(0.35)
		w.hitstop = max(w.hitstop, 0.06)
		w.shake = max(w.shake, 8)
		w.sound(SndSlam)
		if e.dead {
			return
		}
	}
}

func (e *Enemy) meleeAI(w *World, dt float64) {
	h := w.Hero
	to := h.Pos.Sub(e.Pos)
	dist := to.FlatLen()
	dir := to.FlatNorm()

	m := bal.Enemies.Melee
	switch e.state {
	case stChase:
		e.cd -= dt
		if dist > e.Radius+h.Radius+m.StopDistance {
			// It runs when far away or ready to strike, and only walks while it waits its turn up close.
			speed := m.MoveSpeed
			if dist < bal.Enemies.Common.RunDistance && e.cd > 0 {
				speed *= bal.Enemies.Common.WalkMult
			}
			e.walk(dir, speed, dt)
		}
		if dist <= m.AttackRange && e.cd <= 0 && w.attackers(Melee) < bal.Enemies.Common.MaxAttackers {
			e.state, e.timer, e.atkDir = stWindup, max(bal.Enemies.Common.MinWindup, m.Windup), dir
			e.tell = 0.12
			w.sound(SndTell)
		}
	case stWindup:
		e.timer -= dt
		if e.timer <= 0 {
			e.state, e.timer = stStrike, m.StrikeTime
			// Lunge on momentum: the body surges forward and bleeds the speed off.
			e.Vel.X, e.Vel.Y = e.atkDir.X*m.LungeSpeed, e.atkDir.Y*m.LungeSpeed
			lunged := e.Pos.Add(e.atkDir.Scale(34))
			reach := e.Radius + h.Radius + m.Reach
			// The swing has a direction: sidestepping it makes the enemy whiff.
			tgt := h.dodgeTarget(e.Pos)
			td := tgt.Sub(e.Pos).FlatNorm()
			inArc := td.X*e.atkDir.X+td.Y*e.atkDir.Y > m.ArcDot
			if inArc && tgt.Sub(lunged).FlatLen() < reach && math.Abs(tgt.Z-e.Pos.Z) < 90 {
				if h.Phased {
					w.dodged(tgt)
				} else {
					w.damageHero(m.Damage, lunged)
				}
			}
			w.burst(e.Pos.Add(e.atkDir.Scale(30)).Add(Vec3{0, 0, 40}), 6, colRed, 200, 3)
		}
	case stStrike:
		e.timer -= dt
		if e.timer <= 0 {
			e.state, e.cd = stChase, m.Recovery
		}
	}
}

func (e *Enemy) rangedAI(w *World, dt float64) {
	h := w.Hero
	to := h.Pos.Sub(e.Pos)
	dist := to.FlatLen()
	dir := to.FlatNorm()

	r := bal.Enemies.Ranged
	switch e.state {
	case stChase:
		e.cd -= dt
		switch {
		case dist < r.RetreatDistance:
			e.walk(dir.Scale(-1), r.MoveSpeed, dt)
		case dist > r.ApproachDistance:
			e.walk(dir, r.MoveSpeed, dt)
		default:
			e.walk(Vec3{-dir.Y * e.strafe, dir.X * e.strafe, 0}, r.StrafeSpeed, dt)
		}
		if e.cd <= 0 && dist < r.AttackRange && w.attackers(Ranged) < bal.Enemies.Common.MaxAttackers {
			e.state, e.timer = stWindup, max(bal.Enemies.Common.MinWindup, r.Windup)
			e.tell = 0.12
			e.aim = h.Center()
			w.sound(SndTell)
		}
	case stWindup:
		e.atkDir = dir
		e.timer -= dt
		// Track the hero until just before the shot, then commit: a sidestep or
		// a dodge in the last moments makes the bullet miss.
		if e.timer > r.AimLock {
			e.aim = h.Center()
		}
		if e.timer <= 0 {
			from := e.Pos.Add(Vec3{0, 0, e.Height * 0.65})
			aim := e.aim.Sub(from).Norm()
			w.Projs = append(w.Projs, newBullet(from, aim, bal.Projectiles.Bullet.Speed, r.Damage))
			e.fireVis = 0.1
			w.sound(SndShoot)
			e.state, e.cd = stChase, r.Cooldown+rand.Float64()*r.CooldownSpread
			if rand.Float64() < r.StrafeFlipChance {
				e.strafe = -e.strafe
			}
		}
	}
}
