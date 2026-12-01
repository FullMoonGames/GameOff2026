package game

import (
	"math"
	"math/rand/v2"
)

// Elites hold the key to the next room. Each kind (see balance.toml) carries a
// different set of moves, and all of them can block and dodge:
//
//   - Dodge: a quick sidestep that makes it untouchable for a moment. It is used
//     when a thrown item is about to hit it, and now and then to reposition, so
//     it is on a cooldown.
//   - Block: a guard stance that takes a fraction of the damage.
//   - Slash: a sword swing after a wind-up.
//   - Dodge attack: a crouch that shows the dash is coming, a dash to where the
//     hero stood, a second short warning, then a slash.
//   - Jump attack: a long crouch, a leap and a shockwave. Slow, and it cannot
//     block or dodge for the whole move, so it is the moment to hit back.
//   - Gun: a burst of fast bullets.
//   - Missiles: a barrage of slow homing missiles, on a long cooldown.
//
// Every attack is announced by a wind-up of at least min_windup.

type eliteMove int

const (
	mvSlash eliteMove = iota
	mvDodgeAttack
	mvJump
	mvGun
	mvMissiles
	mvGap     // boss only: the unannounced dash that closes the distance
	mvHole    // boss only: a black or white hole
	mvPush    // boss only: a Momentum push or pull
	mvNullify // boss only: the pulse that switches the hero's powers off
	mvUlt     // boss only: his 4D shift
	mvCount
)

var eliteMoveNames = [mvCount]string{"slash", "dodge_attack", "jump", "gun", "missiles", "gap_close", "hole", "push", "nullify", "ult"}

type elPhase int

const (
	epChase       elPhase = iota // walking and deciding
	epWindup                     // announcing the chosen move
	epAct                        // the strike, the burst or the barrage
	epRecover                    // open to attack
	epDodge                      // a reactive sidestep, untouchable
	epBlock                      // guarding
	epDash                       // the dash of a dodge attack, untouchable
	epFollow                     // the short warning after the dash
	epJumpWind                   // crouching for the jump
	epAir                        // in the air
	epJumpRecover                // landed and stuck
)

type elite struct {
	key string
	cfg *EliteCfg
	has [mvCount]bool

	phase        elPhase
	move         eliteMove
	timer, total float64 // time left in the phase, and how long it lasts

	cd                            [mvCount]float64
	gap, dodgeCD, blockCD, immune float64
	textCD                        float64 // keeps the DODGED / BLOCKED labels from flooding

	dir, from, to Vec3 // attack direction; path of a dash or jump (to is the landing mark)
	aim           Vec3 // where a gun is aimed; locks shortly before it fires
	shots         int
	shotT         float64
	locked        bool // the dash or landing spot is fixed
	sawKick       bool
	landT         float64 // seconds since a jump landed (animation)
	hasKey        bool
	rolled        map[*Projectile]bool
	boss          *bossAI // set for the boss: his plans and cooldowns (boss.go)
}

// newElite builds the elite kind named key ("duelist", "rocketeer", "gunner").
func newElite(key string, at Vec3, hpScale float64) *Enemy {
	c := bal.Elite(key)
	e := &Enemy{Kind: Elite, strafe: 1, hitAge: 99}
	if rand.IntN(2) == 0 {
		e.strafe = -1
	}
	e.Pos, e.ghost = at, at
	e.HP, e.Radius, e.Height = c.HP*hpScale, c.Radius, c.Height
	e.MaxHP = e.HP
	el := &elite{key: key, cfg: c, rolled: map[*Projectile]bool{}, hasKey: true, gap: 1.0}
	for mv, n := range eliteMoveNames {
		for _, m := range c.Moves {
			el.has[mv] = el.has[mv] || m == n
		}
		// The big moves are not ready the instant the fight starts.
		_, _, _, cd := el.spec(eliteMove(mv))
		el.cd[mv] = min(cd, 2.5) * 0.6
	}
	e.el = el
	return e
}

// spec returns what the AI needs to know about a move.
func (el *elite) spec(mv eliteMove) (minR, maxR, windup, cooldown float64) {
	c := el.cfg
	switch mv {
	case mvSlash:
		if s := c.Slash; s != nil {
			return s.MinRange, s.MaxRange, s.Windup, s.Cooldown
		}
	case mvDodgeAttack:
		if d := c.DodgeAttack; d != nil {
			return d.MinRange, d.MaxRange, d.Windup, d.Cooldown
		}
	case mvJump:
		if j := c.Jump; j != nil {
			return j.MinRange, j.MaxRange, j.Windup, j.Cooldown
		}
	case mvGun:
		if g := c.Gun; g != nil {
			return g.MinRange, g.MaxRange, g.Windup, g.Cooldown
		}
	case mvMissiles:
		if m := c.Missiles; m != nil {
			return m.MinRange, m.MaxRange, m.Windup, m.Cooldown
		}
	}
	return 0, 0, 0, 0
}

// committed reports whether the elite is in the middle of a jump, which nothing
// short of damage can interrupt (it cannot block or dodge either).
func (el *elite) committed() bool {
	if el.boss != nil && el.move == mvUlt && (el.phase == epWindup || el.phase == epAct) {
		return true // nothing but the hero's own ultimate stops his
	}
	return el.phase == epJumpWind || el.phase == epAir || el.phase == epJumpRecover
}

// blocking reports whether the guard is up.
func (el *elite) blocking() bool { return el.phase == epBlock }

// progress is how far through its phase the elite is, 0 to 1 (for animation).
func (el *elite) progress() float64 {
	if el.total <= 0 {
		return 1
	}
	return 1 - max(0, min(1, el.timer/el.total))
}

func (el *elite) enter(p elPhase, secs float64) {
	el.phase, el.timer, el.total = p, secs, secs
}

func (el *elite) tick(dt float64) {
	for i := range el.cd {
		el.cd[i] = max(0, el.cd[i]-dt)
	}
	el.gap = max(0, el.gap-dt)
	el.dodgeCD = max(0, el.dodgeCD-dt)
	el.blockCD = max(0, el.blockCD-dt)
	el.immune = max(0, el.immune-dt)
	el.textCD = max(0, el.textCD-dt)
	el.landT += dt
}

// interrupt drops whatever the elite was doing (a stun, being pressed into a
// wall). A jump in progress is not interrupted.
func (el *elite) interrupt() {
	if el.committed() {
		return
	}
	if el.phase != epChase {
		el.gap = max(el.gap, 0.4)
	}
	el.phase, el.shots, el.locked = epChase, 0, false
	if el.boss != nil {
		el.boss.plan = nil
	}
}

// absorb applies the elite's defences to a hit. It reports false when the hit is
// avoided altogether (the elite is dodging).
func (el *elite) absorb(w *World, e *Enemy, dmg float64, knock Vec3, stun float64) (float64, Vec3, float64, bool) {
	c := bal.Elites.Common
	label := func(s string) {
		if el.textCD <= 0 {
			el.textCD = 0.35
			w.floatText(e.Pos.Add(Vec3{0, 0, e.Height + 24}), s, colWhite)
		}
	}
	switch {
	case el.immune > 0:
		label("DODGED")
		w.burst(e.Center(), 4, colWhite, 160, 2)
		return 0, Vec3{}, 0, false
	case el.blocking():
		label("BLOCKED")
		w.burst(e.Center(), 6, colSky, 220, 2)
		w.sound(SndBlock)
		return dmg * c.BlockDamageMult, knock.Scale(c.BlockKnockMult), 0, true
	case el.committed():
		return dmg, knock.Scale(c.PushScale), 0, true // heavy: it cannot be stunned out of a jump
	}
	stun *= c.StunScale
	if el.boss != nil && stun < el.boss.cfg.StunArmor*c.StunScale {
		stun = 0 // a kick does not stop the boss mid-plan
	}
	return dmg, knock.Scale(c.PushScale), stun, true
}

// untouchable reports whether the enemy is in the untouchable part of a dodge.
func (e *Enemy) untouchable() bool { return e.el != nil && e.el.immune > 0 }

// pushScale is how hard throws, pulls and gravity act on the enemy.
func (e *Enemy) pushScale() float64 {
	if e.el != nil {
		return bal.Elites.Common.PushScale
	}
	return 1
}

// stunScale is how long stun and binding last on the enemy.
func (e *Enemy) stunScale() float64 {
	if e.el != nil {
		return bal.Elites.Common.StunScale
	}
	return 1
}

// bind holds the enemy still for secs seconds (less for an elite).
func (e *Enemy) bind(secs float64) {
	if e.isBoss() {
		if e.el.phase != epChase {
			return // a binding cannot stop the boss mid-plan
		}
		secs *= 0.3
	}
	e.bound = max(e.bound, secs*e.stunScale())
}

// heldDown reports whether an elite is stopped by what was done to it. The boss is
// armoured: being bound or pulled never interrupts him, only a real stun does.
func (e *Enemy) heldDown() bool {
	if e.isBoss() {
		return e.stun > 0 || (e.bound > 0 && e.el.phase == epChase)
	}
	return e.Disabled()
}

// eliteUpdate runs one frame of an elite.
func (e *Enemy) eliteUpdate(w *World, dt float64) {
	el := e.el
	e.ghost = e.Pos
	el.tick(dt)
	if el.boss != nil {
		e.bossTick(w, dt)
	}
	e.want = Vec3{}
	if e.heldDown() && !el.committed() {
		el.interrupt()
	} else {
		e.eliteThink(w, dt)
	}
	if el.phase == epAir {
		return // the leap sets the position itself
	}
	e.physics(w, dt)
	if e.thrown {
		e.updateThrown(w)
	}
}

func (e *Enemy) eliteThink(w *World, dt float64) {
	el, h := e.el, w.Hero
	to := h.Pos.Sub(e.Pos)
	dist := to.FlatLen()
	dir := to.FlatNorm()
	if dir == (Vec3{}) {
		dir = Vec3{Y: -1}
	}

	switch el.phase {
	case epChase:
		e.atkDir = dir
		if el.boss != nil {
			e.bossChase(w, dt, dist, dir)
		} else {
			e.eliteChase(w, dt, dist, dir)
		}
	case epWindup:
		if el.boss != nil {
			e.bossWindupFX(w)
		}
		e.eliteWindup(w, dt, dir)
	case epAct:
		e.eliteAct(w, dt)
	case epRecover:
		e.atkDir = el.dir
		if el.timer -= dt; el.timer <= 0 {
			if el.boss != nil {
				e.bossNext(w)
			} else {
				el.phase, el.gap = epChase, bal.Elites.Common.AttackPause
			}
		}
	case epDodge:
		c := bal.Elites.Common
		e.Vel.X, e.Vel.Y = el.dir.X*c.DodgeDistance/c.DodgeTime, el.dir.Y*c.DodgeDistance/c.DodgeTime
		e.Walk += dt * 24
		if el.timer -= dt; el.timer <= 0 {
			el.phase = epChase
		}
	case epBlock:
		e.atkDir = dir
		if el.timer -= dt; el.timer <= 0 {
			el.phase, el.blockCD = epChase, bal.Elites.Common.BlockCooldown
		}
	case epDash:
		d := el.cfg.DodgeAttack
		e.Vel.X, e.Vel.Y = el.dir.X*d.DashSpeed, el.dir.Y*d.DashSpeed
		e.Walk += dt * 30
		if el.timer -= dt; el.timer <= 0 {
			e.Vel = Vec3{}
			el.enter(epFollow, d.FollowWindup)
			e.tell = 0.12
			w.sound(SndTell)
		}
	case epFollow:
		el.dir = dir
		e.atkDir = dir
		if el.timer -= dt; el.timer <= 0 {
			d := el.cfg.DodgeAttack
			e.eliteSwing(w, d.Damage, d.Reach, d.ArcDot, 0)
			el.enter(epAct, d.StrikeTime)
		}
	case epJumpWind:
		if !el.locked {
			el.to = h.Pos
		}
		el.dir = dir
		e.atkDir = dir
		j := el.cfg.Jump
		if el.timer <= j.LockTime {
			el.locked = true
		}
		if el.timer -= dt; el.timer <= 0 {
			el.from = e.Pos
			el.to.X = max(e.Radius, min(RoomW-e.Radius, el.to.X))
			el.to.Y = max(e.Radius, min(RoomD-e.Radius, el.to.Y))
			el.enter(epAir, j.AirTime)
			w.sound(SndThrow)
		}
	case epAir:
		e.eliteAir(w, dt)
	case epJumpRecover:
		if el.timer -= dt; el.timer <= 0 {
			el.phase, el.gap = epChase, bal.Elites.Common.AttackPause
		}
	}
}

// eliteChase walks to the distance the elite likes, reacts to danger and starts
// attacks.
func (e *Enemy) eliteChase(w *World, dt, dist float64, dir Vec3) {
	el, h := e.el, w.Hero
	if e.eliteReact(w, dt, dist) {
		return
	}
	c := el.cfg
	switch {
	case dist > c.KeepMax:
		e.walk(dir, c.MoveSpeed, dt)
	case dist < c.KeepMin:
		e.walk(dir.Scale(-1), c.MoveSpeed, dt)
	case c.KeepMin > 0:
		if rand.Float64() < dt*0.25 {
			e.strafe = -e.strafe
		}
		e.walk(Vec3{-dir.Y * e.strafe, dir.X * e.strafe, 0}, c.MoveSpeed*0.55, dt)
	}
	if el.gap > 0 {
		return
	}
	var ready []eliteMove
	for mv := range mvCount {
		lo, hi, _, _ := el.spec(mv)
		if el.has[mv] && el.cd[mv] <= 0 && dist >= lo && dist <= hi {
			ready = append(ready, mv)
		}
	}
	if len(ready) == 0 {
		return
	}
	e.startMove(w, ready[rand.IntN(len(ready))], dir, h)
}

// startMove begins the wind-up of a move: the part the hero can react to.
func (e *Enemy) startMove(w *World, mv eliteMove, dir Vec3, h *Hero) {
	el := e.el
	_, _, windup, cooldown := el.spec(mv)
	el.move, el.dir, el.locked = mv, dir, false
	el.aim, el.to = h.Center(), h.Pos
	el.cd[mv] = cooldown
	secs := max(bal.Enemies.Common.MinWindup, windup)
	if mv == mvJump {
		el.enter(epJumpWind, secs)
	} else {
		el.enter(epWindup, secs)
	}
	e.tell = 0.12
	w.sound(SndTell)
}

// eliteWindup is the telegraph. The elite keeps facing the hero until the last
// moment, then commits.
func (e *Enemy) eliteWindup(w *World, dt float64, dir Vec3) {
	el, h := e.el, w.Hero
	e.atkDir = el.dir
	lock := 0.12
	switch el.move {
	case mvGun:
		lock = el.cfg.Gun.AimLock
	case mvDodgeAttack:
		lock = el.cfg.DodgeAttack.LockTime
	}
	if el.timer > lock {
		el.dir = dir
		el.aim = h.Center()
		el.to = h.Pos
	} else {
		el.locked = true
	}
	if el.timer -= dt; el.timer > 0 {
		return
	}
	switch el.move {
	case mvSlash:
		s := el.cfg.Slash
		e.eliteSwing(w, s.Damage, s.Reach, s.ArcDot, s.LungeSpeed)
		el.enter(epAct, s.StrikeTime)
	case mvDodgeAttack:
		d := el.cfg.DodgeAttack
		to := el.to.Sub(el.dir.Scale(e.Radius + h.Radius + d.DashStop))
		to.X = max(e.Radius, min(RoomW-e.Radius, to.X))
		to.Y = max(e.Radius, min(RoomD-e.Radius, to.Y))
		el.from, el.to = e.Pos, to
		path := to.Sub(e.Pos)
		path.Z = 0
		if dd := path.FlatNorm(); dd != (Vec3{}) {
			el.dir = dd
		}
		secs := max(0.08, path.FlatLen()/d.DashSpeed)
		el.enter(epDash, secs)
		el.immune = max(el.immune, secs+0.1)
		w.burst(e.Center(), 8, colWhite, 220, 2)
		w.sound(SndPhaseIn)
	case mvGun:
		el.shots, el.shotT = el.cfg.Gun.Burst, 0
		el.enter(epAct, float64(el.cfg.Gun.Burst)*el.cfg.Gun.Interval)
	case mvMissiles:
		// The whole salvo leaves the launcher on the same frame.
		el.shots = 1
		el.enter(epAct, el.cfg.Missiles.SalvoTime)
	case mvHole:
		e.bossThrowHole(w)
		el.enter(epAct, 0.3)
	case mvPush:
		e.bossShove(w)
		if el.phase == epWindup { // not countered
			el.enter(epAct, 0.3)
		}
	case mvNullify:
		e.bossPulse(w)
		el.enter(epAct, 0.4)
	case mvUlt:
		e.bossUltStrike(w)
		el.enter(epAct, 0.3)
	}
}

// eliteAct is the strike itself: a swing already resolved, a gun burst or a
// missile barrage being fired.
func (e *Enemy) eliteAct(w *World, dt float64) {
	el := e.el
	e.atkDir = el.dir
	switch el.move {
	case mvMissiles:
		if el.shots > 0 {
			el.shots = 0
			e.fireSalvo(w)
		}
		if el.timer -= dt; el.timer > 0 {
			return
		}
		el.enter(epRecover, el.rec(el.cfg.Missiles.Recovery))
	case mvGun:
		if el.shots > 0 {
			if el.shotT -= dt; el.shotT <= 0 {
				e.fireGun(w)
				el.shotT = el.cfg.Gun.Interval
				el.shots--
			}
			return
		}
		el.enter(epRecover, el.rec(el.cfg.Gun.Recovery))
	default:
		if el.timer -= dt; el.timer > 0 {
			return
		}
		rec := 0.4
		switch el.move {
		case mvSlash:
			rec = el.cfg.Slash.Recovery
		case mvDodgeAttack, mvGap:
			rec = el.cfg.DodgeAttack.Recovery
		case mvHole:
			rec = el.boss.cfg.Hole.Recovery
		case mvPush:
			rec = el.boss.cfg.Push.Recovery
		case mvNullify:
			rec = el.boss.cfg.Nullify.Recovery
		case mvUlt:
			rec = el.boss.cfg.Ult.Recovery
		}
		el.enter(epRecover, el.rec(rec))
	}
}

// eliteSwing resolves a sword swing along el.dir.
func (e *Enemy) eliteSwing(w *World, dmg, reach, arc, lunge float64) {
	el, h := e.el, w.Hero
	e.Vel.X, e.Vel.Y = el.dir.X*lunge, el.dir.Y*lunge
	lunged := e.Pos.Add(el.dir.Scale(34))
	tgt := h.dodgeTarget(e.Pos)
	d := tgt.Sub(e.Pos).FlatNorm()
	inArc := d.X*el.dir.X+d.Y*el.dir.Y > arc
	if inArc && tgt.Sub(lunged).FlatLen() < e.Radius+h.Radius+reach && math.Abs(tgt.Z-e.Pos.Z) < 90 {
		if h.Phased {
			w.dodged(tgt)
		} else {
			w.damageHero(dmg, lunged)
		}
	}
	w.burst(e.Pos.Add(el.dir.Scale(40)).Add(Vec3{0, 0, e.Height * 0.55}), 8, colRed, 240, 3)
	w.shake = max(w.shake, 4)
	w.sound(SndKick)
}

// shoulder is where shots and missiles leave from.
func (e *Enemy) shoulder() Vec3 {
	el := e.el
	side := Vec3{-el.dir.Y, el.dir.X, 0}.Scale(e.Radius * 0.7)
	return e.Pos.Add(Vec3{0, 0, e.Height * 0.78}).Add(side).Add(el.dir.Scale(e.Radius * 0.5))
}

func (e *Enemy) fireGun(w *World) {
	el, g := e.el, e.el.cfg.Gun
	from := e.Pos.Add(Vec3{0, 0, e.Height * 0.65}).Add(el.dir.Scale(e.Radius))
	aim := el.aim.Sub(from).Norm()
	// Each bullet strays a little, so a burst fans out around the locked aim.
	a := (rand.Float64()*2 - 1) * g.Spread
	aim = Vec3{aim.X*math.Cos(a) - aim.Y*math.Sin(a), aim.X*math.Sin(a) + aim.Y*math.Cos(a), aim.Z}.Norm()
	w.Projs = append(w.Projs, newBullet(from, aim, bal.Projectiles.Bullet.Speed, g.Damage))
	e.fireVis = 0.1
	w.sound(SndShoot)
}

func (e *Enemy) fireSalvo(w *World) {
	el, m := e.el, e.el.cfg.Missiles
	n := float64(m.Count)
	from := e.shoulder()
	for i := range m.Count {
		f := 0.0 // position in the salvo, -1 to 1
		if m.Count > 1 {
			f = 2*float64(i)/(n-1) - 1
		}
		a := f * m.Fan / 2
		dir := Vec3{el.dir.X*math.Cos(a) - el.dir.Y*math.Sin(a), el.dir.X*math.Sin(a) + el.dir.Y*math.Cos(a), 0}
		ms := bal.Projectiles.Missile
		// They leave side by side but climb at different angles and start homing at
		// slightly different moments, so the volley arrives as a layered wave.
		climb := ms.LaunchClimb * (1 + ms.ClimbSpread*[]float64{-1, 1}[i%2]*(0.4+0.6*math.Abs(f)))
		p := newMissile(from.Add(Vec3{-el.dir.Y, el.dir.X, 0}.Scale(f*e.Radius*0.6)), dir)
		p.Vel = Vec3{dir.X * ms.LaunchSpeed * (1 - climb), dir.Y * ms.LaunchSpeed * (1 - climb), ms.LaunchSpeed * climb}
		p.age = -ms.ArmStagger * float64(i%3)
		w.Projs = append(w.Projs, p)
	}
	e.fireVis = 0.2
	w.burst(from, 12, colPeach, 180, 2)
	w.shake = max(w.shake, 5)
	w.sound(SndShoot)
}

// eliteAir moves the elite along its leap and lands it.
func (e *Enemy) eliteAir(w *World, dt float64) {
	el, j := e.el, e.el.cfg.Jump
	e.Vel = Vec3{}
	el.timer -= dt
	u := 1 - max(0, el.timer)/el.total
	p := el.from.Lerp(el.to, u)
	e.Pos.X, e.Pos.Y = p.X, p.Y
	e.Pos.Z = 4 * j.Apex * u * (1 - u)
	e.airborne = e.Pos.Z > 2
	e.Walk += dt * 6
	if el.timer > 0 {
		return
	}
	e.Pos.Z, e.airborne = 0, false
	el.landT = 0
	el.enter(epJumpRecover, j.Recovery)
	// The shockwave: it hurts what is standing near the landing and misses a hero
	// who is inside a surface.
	h := w.Hero
	if tgt := h.dodgeTarget(e.Pos); tgt.Sub(e.Pos).FlatLen() <= j.Radius+h.Radius && tgt.Z < 60 {
		if h.Phased {
			w.dodged(tgt)
		} else {
			w.damageHero(j.Damage, e.Pos)
		}
	}
	w.ring(Vec3{e.Pos.X, e.Pos.Y, 4}, 28, colPeach, j.Radius*2.4, 4)
	w.burst(e.Pos.Add(Vec3{0, 0, 6}), 18, colPeach, 320, 3)
	w.shake = max(w.shake, 14)
	w.hitstop = max(w.hitstop, 0.05)
	w.sound(SndSlam)
}

// eliteReact decides whether to dodge or block. It reports whether it did.
func (e *Enemy) eliteReact(w *World, dt, dist float64) bool {
	el, c, h := e.el, bal.Elites.Common, w.Hero
	canDodge := el.cfg.CanDodge && el.dodgeCD <= 0
	canBlock := el.cfg.CanBlock && el.blockCD <= 0

	if len(el.rolled) > 64 {
		el.rolled = map[*Projectile]bool{}
	}
	if canDodge || canBlock {
		if p := el.threat(w, e); p != nil && !el.rolled[p] {
			el.rolled[p] = true // decide once per projectile
			switch {
			case canDodge && rand.Float64() < c.DodgeReactChance:
				e.startDodge(w, el.sidestep(e, p.Vel.FlatNorm()))
				return true
			case canBlock:
				e.startBlock(w)
				return true
			}
		}
	}
	// A hero in the middle of a kick combo is close and about to strike again: guard.
	kicking := h.comboWin > 0
	if kicking && !el.sawKick && canBlock && dist <= c.BlockRange && rand.Float64() < c.BlockChance {
		el.sawKick = true
		e.startBlock(w)
		return true
	}
	el.sawKick = kicking
	if canDodge && dist < 260 && rand.Float64() < c.DodgeIdleChance*dt {
		away := Vec3{-(h.Pos.Y - e.Pos.Y), h.Pos.X - e.Pos.X, 0}.FlatNorm()
		e.startDodge(w, el.sidestep(e, away))
		return true
	}
	return false
}

// threat finds a thrown item that is about to hit the elite.
func (el *elite) threat(w *World, e *Enemy) *Projectile {
	c := bal.Elites.Common
	var best *Projectile
	bt := c.DodgeReactTime
	for _, p := range w.Projs {
		if !p.FromHero || p.inWall() || p.Life <= 0 {
			continue
		}
		rel := e.Center().Sub(p.Pos)
		sp2 := p.Vel.Dot(p.Vel)
		if sp2 < 1 {
			continue
		}
		t := rel.Dot(p.Vel) / sp2
		if t <= 0 || t > bt {
			continue
		}
		if rel.Sub(p.Vel.Scale(t)).Len() < e.Radius+p.Radius+14 {
			best, bt = p, t
		}
	}
	return best
}

// sidestep picks the way to dodge, at right angles to the danger and toward the
// side with more room.
func (el *elite) sidestep(e *Enemy, danger Vec3) Vec3 {
	side := Vec3{-danger.Y, danger.X, 0}.FlatNorm()
	if side == (Vec3{}) {
		side = Vec3{X: 1}
	}
	room := func(d Vec3) float64 {
		p := e.Pos.Add(d.Scale(bal.Elites.Common.DodgeDistance))
		return min(p.X, RoomW-p.X, p.Y, RoomD-p.Y)
	}
	a, b := room(side), room(side.Scale(-1))
	if a < 0 && b < 0 && a != b {
		return Vec3{}.Sub(e.Pos.Sub(Vec3{RoomW / 2, RoomD / 2, 0})).FlatNorm()
	}
	if a >= b {
		return side
	}
	return side.Scale(-1)
}

func (e *Enemy) startDodge(w *World, dir Vec3) {
	el, c := e.el, bal.Elites.Common
	if dir == (Vec3{}) {
		dir = Vec3{X: 1}
	}
	el.dir = dir
	el.enter(epDodge, c.DodgeTime)
	el.immune = max(el.immune, c.DodgeImmuneTime)
	el.dodgeCD = c.DodgeCooldown
	e.thrown, e.victims = false, nil
	w.burst(e.Center(), 8, colWhite, 220, 2)
	w.sound(SndDodge)
}

func (e *Enemy) startBlock(w *World) {
	el := e.el
	el.enter(epBlock, bal.Elites.Common.BlockDuration)
	w.ring(e.Center(), 10, colSky, 160, 2)
	w.sound(SndTell)
}
