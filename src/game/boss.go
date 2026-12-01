package game

import (
	"image/color"
	"math"
	"math/rand/v2"
)

// The boss (D-059): a cybernetic human who has the hero's own powers. He is built
// on the elite's state machine (elite.go) and adds a plan queue, so moves chain
// into combos, plus the moves only he has. Everything he does is announced by a
// wind-up, except the gap close that ends a gun rush or answers a hero who keeps
// away, and every power of his has an opposite that cancels it:
//
//	black hole / white hole  the hero's opposite hole, put onto it
//	push / pull              the hero's opposite Momentum, cast just before it lands
//	nullify pulse            slipping into a surface (Dimension) as the ring passes
//	his ultimate             the hero's own ultimate, cast during his wind-up
//
// Plans: "blade" is two sword hits then a missile swarm; "gun rush" is a burst of
// bullets, a gap close, then one to three sword hits.

type bossAI struct {
	cfg  *BossCfg
	plan []eliteMove // what follows the move in progress, without a pause

	age                                  float64
	farT                                 float64 // how long the hero has been out of reach
	gapCD, holeCD, pushCD, nullCD, ultCD float64
	ultsDone                             int
	pull, white                          bool // the polarity of the cast in progress
	phase2                               bool
}

// newBoss builds the boss at a spot on the floor.
func newBoss(at Vec3) *Enemy {
	c := &bal.Boss
	g := c.GapClose
	cfg := &EliteCfg{
		Name: c.Name, HP: c.HP, Radius: c.Radius, Height: c.Height, MoveSpeed: c.MoveSpeed,
		KeepMin: c.KeepMin, KeepMax: c.KeepMax, CanBlock: false, CanDodge: true,
		Moves: []string{"slash", "dodge_attack", "gun", "missiles"},
		Slash: &c.Slash, Gun: &c.Gun, Missiles: &c.Missiles,
		// The gap close reuses the dodge attack's dash, follow-up and strike.
		DodgeAttack: &DodgeAttackCfg{Windup: bal.Enemies.Common.MinWindup, DashSpeed: g.DashSpeed, DashStop: g.DashStop,
			FollowWindup: g.FollowWindup, StrikeTime: g.StrikeTime, Damage: g.Damage, Reach: g.Reach,
			ArcDot: g.ArcDot, Recovery: g.Recovery, Cooldown: g.Cooldown},
	}
	e := &Enemy{Kind: Elite, strafe: 1, hitAge: 99}
	e.Pos, e.ghost = at, at
	e.HP, e.Radius, e.Height = c.HP, c.Radius, c.Height
	e.MaxHP = e.HP
	el := &elite{key: "boss", cfg: cfg, rolled: map[*Projectile]bool{}, hasKey: true, gap: 1.6}
	el.has[mvSlash], el.has[mvGun], el.has[mvMissiles] = true, true, true
	el.boss = &bossAI{cfg: c, nullCD: c.Nullify.FirstDelay}
	e.el = el
	return e
}

// isBoss reports whether this enemy is the boss.
func (e *Enemy) isBoss() bool { return e.el != nil && e.el.boss != nil }

// mult scales his pauses and cooldowns: shorter once he is below half health.
func (b *bossAI) mult() float64 {
	if b.phase2 {
		return b.cfg.Phase2Speed
	}
	return 1
}

func (el *elite) rec(secs float64) float64 {
	if el.boss != nil && len(el.boss.plan) > 0 {
		return el.boss.cfg.ChainGap
	}
	return secs
}

// bossTick runs his cooldowns every frame.
func (e *Enemy) bossTick(w *World, dt float64) {
	b := e.el.boss
	b.age += dt
	for _, c := range []*float64{&b.gapCD, &b.holeCD, &b.pushCD, &b.nullCD, &b.ultCD} {
		*c = max(0, *c-dt)
	}
	if !b.phase2 && e.HP < e.MaxHP*b.cfg.Phase2HP {
		b.phase2 = true
		w.floatText(e.Pos.Add(Vec3{0, 0, e.Height + 40}), "ENRAGED", colRed)
		w.ring(e.Center(), 20, colRed, 300, 3)
		w.shake = max(w.shake, 8)
		w.sound(SndTell)
	}
}

// bossChase is what he does between plans: walk to the hero, dodge a thrown
// item, close the gap if the hero keeps away, and pick the next plan.
func (e *Enemy) bossChase(w *World, dt, dist float64, dir Vec3) {
	el, b, h := e.el, e.el.boss, w.Hero
	c := b.cfg
	e.atkDir = dir
	if e.eliteReact(w, dt, dist) {
		return
	}
	speed := c.MoveSpeed
	if b.phase2 {
		speed *= 1.15
	}
	switch {
	case dist > c.KeepMax:
		e.walk(dir, speed, dt)
	case dist < c.KeepMin:
		e.walk(dir.Scale(-1), speed, dt)
	}
	if dist > c.GapClose.TriggerDistance {
		b.farT += dt
	} else {
		b.farT = max(0, b.farT-2*dt)
	}
	if el.gap > 0 {
		return
	}
	// Running away does not work: he closes the gap, and hits.
	if b.farT >= c.GapClose.TriggerTime && b.gapCD <= 0 {
		b.farT = 0
		b.plan = bossSlashes(rand.IntN(2)) // the gap close itself carries the first hit
		e.bossGap(w)
		return
	}
	e.bossPick(w, dist, h)
}

// bossSlashes is n sword hits to follow a move.
func bossSlashes(n int) []eliteMove {
	p := make([]eliteMove, n)
	for i := range p {
		p[i] = mvSlash
	}
	return p
}

// bossPick chooses what to do next from what is available, by weight.
func (e *Enemy) bossPick(w *World, dist float64, h *Hero) {
	b := e.el.boss
	c := b.cfg
	frac := e.HP / e.MaxHP
	// His ultimate comes first, each time his health crosses a mark. It waits while
	// the hero's powers are nullified, so the hero always has his own ultimate to answer.
	if b.ultsDone < len(c.UltHP) && frac < c.UltHP[b.ultsDone] && b.ultCD <= 0 && h.nullT <= 0 {
		b.ultsDone++
		e.bossStartUlt(w)
		return
	}
	type option struct {
		weight float64
		start  func()
	}
	var opts []option
	add := func(weight float64, start func()) {
		if weight > 0 {
			opts = append(opts, option{weight, start})
		}
	}
	switch {
	case dist <= c.Slash.MaxRange+50:
		add(c.Weights.Blade, func() {
			b.plan = []eliteMove{mvSlash, mvMissiles}
			e.bossBegin(w, mvSlash, c.Slash.Windup, true)
		})
	case dist <= c.Gun.MaxRange && b.gapCD <= 0:
		// Out of sword range: close the gap first (its hit is the first of the two).
		add(c.Weights.Blade, func() {
			b.plan = []eliteMove{mvSlash, mvMissiles}
			e.bossGap(w)
		})
	}
	if dist >= c.Gun.MinRange && dist <= c.Gun.MaxRange {
		add(c.Weights.GunRush, func() {
			b.plan = append([]eliteMove{mvGap}, bossSlashes(rand.IntN(3))...) // one to three hits in all
			e.bossBegin(w, mvGun, c.Gun.Windup, true)
		})
	}
	if b.holeCD <= 0 && dist >= c.Hole.MinRange && dist <= c.Hole.MaxRange {
		add(c.Weights.Hole, func() {
			b.white = rand.Float64() >= c.Hole.BlackChance
			e.bossBegin(w, mvHole, c.Hole.Windup, true)
		})
	}
	if b.pushCD <= 0 && dist <= c.Push.Range {
		add(c.Weights.Push, func() {
			b.pull = dist > c.Push.PullFrom && rand.Float64() < c.Push.PullChance
			e.bossBegin(w, mvPush, c.Push.Windup, true)
		})
	}
	if b.nullCD <= 0 && h.nullT <= 0 && !h.Phased {
		add(c.Weights.Nullify, func() { e.bossBegin(w, mvNullify, c.Nullify.Windup, true) })
	}
	if len(opts) == 0 {
		return
	}
	total := 0.0
	for _, o := range opts {
		total += o.weight
	}
	r := rand.Float64() * total
	for _, o := range opts {
		if r -= o.weight; r <= 0 {
			o.start()
			return
		}
	}
	opts[len(opts)-1].start()
}

// bossBegin starts the wind-up of a move: the part the hero reacts to.
func (e *Enemy) bossBegin(w *World, mv eliteMove, secs float64, tell bool) {
	el, h := e.el, w.Hero
	dir := h.Pos.Sub(e.Pos).FlatNorm()
	if dir == (Vec3{}) {
		dir = Vec3{Y: -1}
	}
	el.move, el.dir, el.locked = mv, dir, false
	el.aim, el.to = h.Center(), h.Pos
	el.enter(epWindup, max(bal.Enemies.Common.MinWindup, secs))
	if tell {
		e.tell = 0.12
		w.sound(SndTell)
	}
	if label, c := e.bossLabel(mv); label != "" {
		w.floatText(e.Pos.Add(Vec3{0, 0, e.Height + 36}), label, c)
	}
}

// bossLabel names a move's wind-up for the player: what it is, in its colour.
func (e *Enemy) bossLabel(mv eliteMove) (string, color.RGBA) {
	b := e.el.boss
	switch mv {
	case mvHole:
		if b.white {
			return "WHITE HOLE", colSky
		}
		return "BLACK HOLE", colMauve
	case mvPush:
		if b.pull {
			return "PULL", colTeal
		}
		return "PUSH", colTeal
	case mvNullify:
		return "NULLIFY", colRed
	case mvUlt:
		return "4D SHIFT", colWhite
	}
	return "", colWhite
}

// bossNext runs when a move's recovery ends: the next move of the plan at once,
// or a pause, and back to deciding.
func (e *Enemy) bossNext(w *World) {
	el, b := e.el, e.el.boss
	c := b.cfg
	if len(b.plan) == 0 {
		el.phase, el.gap = epChase, c.PlanPause*b.mult()
		return
	}
	mv := b.plan[0]
	b.plan = b.plan[1:]
	switch mv {
	case mvSlash:
		e.bossBegin(w, mv, c.ChainWindup, true)
	case mvGun:
		e.bossBegin(w, mv, c.Gun.Windup, true)
	case mvMissiles:
		e.bossBegin(w, mv, c.Missiles.Windup, true)
	case mvGap:
		e.bossGap(w)
	default:
		el.phase, el.gap = epChase, c.PlanPause*b.mult()
	}
}

// bossGap is the gap close: a dash to the hero with no warning (a streak and a
// whoosh only), landing in front of him and followed by a sword hit.
func (e *Enemy) bossGap(w *World) {
	el, b, h := e.el, e.el.boss, w.Hero
	d := el.cfg.DodgeAttack
	dir := h.Pos.Sub(e.Pos).FlatNorm()
	if dir == (Vec3{}) {
		dir = Vec3{Y: -1}
	}
	to := h.Pos.Sub(dir.Scale(e.Radius + h.Radius + d.DashStop))
	to.X = max(e.Radius, min(RoomW-e.Radius, to.X))
	to.Y = max(e.Radius, min(RoomD-e.Radius, to.Y))
	path := to.Sub(e.Pos)
	path.Z = 0
	if dd := path.FlatNorm(); dd != (Vec3{}) {
		dir = dd
	}
	el.move, el.dir, el.from, el.to, el.locked = mvGap, dir, e.Pos, to, true
	secs := max(0.05, path.FlatLen()/d.DashSpeed)
	el.enter(epDash, secs)
	el.immune = max(el.immune, secs+0.05)
	b.gapCD = b.cfg.GapClose.Cooldown * b.mult()
	e.Vel = Vec3{}
	w.burst(e.Center(), 6, colWhite, 260, 2)
	w.sound(SndPhaseIn)
}

// bossWindupFX is the glow around him while a power winds up, in the colour of the
// power, so it can be read before the label is.
func (e *Enemy) bossWindupFX(w *World) {
	el := e.el
	mv := el.move
	if mv < mvHole || mv > mvUlt {
		return
	}
	_, c := e.bossLabel(mv)
	p := el.progress()
	if int(el.total*p*60)%9 == 0 {
		w.ring(e.Center(), 8, c, 120+260*p, 2)
	}
	w.Parts = append(w.Parts, &Particle{
		Pos:  e.Pos.Add(Vec3{math.Cos(w.T*14) * e.Radius * 1.4, math.Sin(w.T*14) * e.Radius * 1.4, 10 + 70*p}),
		Vel:  Vec3{0, 0, 90},
		Life: 0.4, Max: 0.4, Size: 3, C: c,
	})
}

// --- the gravity holes ---------------------------------------------------------

// BossHole is his gravity shift: a ball that opens into a black hole (drags the
// hero in) or a white hole (throws him away). It is drawn and shaped like the
// hero's own, and the hero's opposite hole cancels it.
type BossHole struct {
	GravBall
	from, to Vec3
	total    float64 // flight time
	left     float64
	tick     float64 // time to the next tick of core damage
}

func (e *Enemy) bossThrowHole(w *World) {
	el, b := e.el, e.el.boss
	c := b.cfg.Hole
	h := w.Hero
	from := e.Pos.Add(Vec3{0, 0, e.Height * 0.7}).Add(el.dir.Scale(e.Radius))
	to := Vec3{max(30, min(RoomW-30, el.to.X)), max(30, min(RoomD-30, el.to.Y)), bal.Powers.Gravity.Height}
	bh := &BossHole{from: from, to: to, total: c.FlightTime, left: c.FlightTime, tick: c.CoreTick}
	bh.Pos, bh.Push, bh.Life, bh.dir = from, b.white, c.Life, to.Sub(from).FlatNorm()
	bh.fly = bal.Powers.Gravity.FlightTime
	w.BossHole = bh
	b.holeCD = c.Cooldown * b.mult()
	w.ring(from, 10, bh.color(), 200, 2)
	w.sound(SndForce)
	_ = h
}

func (bh *BossHole) Update(w *World) {
	c := bal.Boss.Hole
	if bh.left > 0 {
		bh.left -= Dt
		u := 1 - max(0, bh.left)/bh.total
		bh.Pos = bh.from.Lerp(bh.to, u)
		bh.fly = bal.Powers.Gravity.FlightTime * max(0, bh.left) / bh.total
		if bh.left <= 0 {
			bh.fly = 0
			w.ring(Vec3{bh.Pos.X, bh.Pos.Y, 4}, 24, bh.color(), bal.Powers.Gravity.Radius*2, 3)
			w.shake = max(w.shake, 5)
			w.sound(SndSlam)
		}
		return
	}
	bh.Age += Dt
	bh.Life -= Dt
	bh.emit(w)
	h := w.Hero
	if h.Phased {
		return
	}
	to := Vec3{bh.Pos.X - h.Pos.X, bh.Pos.Y - h.Pos.Y, 0}
	d := to.FlatLen()
	if s := 1 - d/bal.Powers.Gravity.Radius; s > 0 {
		sign := 1.0
		if bh.Push {
			sign = -1
		}
		h.Pos = h.Pos.Add(to.FlatNorm().Scale(sign * c.PullSpeed * s * s * bh.ramp() * Dt))
		h.Pos.X = max(h.Radius, min(RoomW-h.Radius, h.Pos.X))
		h.Pos.Y = max(h.Radius, min(RoomD-h.Radius, h.Pos.Y))
	}
	if d <= c.CoreRadius {
		if bh.tick -= Dt; bh.tick <= 0 {
			bh.tick = c.CoreTick
			w.damageHero(c.CoreDamage, bh.Pos)
		}
	}
}

// bossHoleClash cancels his hole against the hero's opposite one, if they meet.
func (w *World) bossHoleClash() {
	bh, g := w.BossHole, w.Grav
	if bh == nil || g == nil || bh.Push == g.Push {
		return
	}
	if bh.Pos.Sub(g.Pos).FlatLen() > bal.Powers.Gravity.Radius*0.8 {
		return
	}
	at := bh.Pos.Lerp(g.Pos, 0.5)
	w.ring(at, 28, colWhite, bal.Powers.Gravity.Radius*2.4, 4)
	w.ring(at, 18, colMauve, bal.Powers.Gravity.Radius*1.6, 3)
	w.burst(at, 24, colWhite, 380, 3)
	w.shake = max(w.shake, 8)
	w.flashWith(0.3, colWhite.R, colWhite.G, colWhite.B)
	n := w.addAura(bal.Scoring.BlockAura * 2)
	w.floatText(at.Add(Vec3{0, 0, 60}), "ANNIHILATED +"+itoa(n), colWhite)
	w.gain(1, 12)
	w.sound(SndBlock)
	w.BossHole, w.Grav = nil, nil
}

// --- the shove -------------------------------------------------------------------

func (e *Enemy) bossShove(w *World) {
	el, b := e.el, e.el.boss
	c := b.cfg.Push
	h := w.Hero
	b.pushCD = c.Cooldown * b.mult()
	at := e.Center()
	col := colTeal
	w.ring(at, 24, col, c.Range*2, 4)
	w.shake = max(w.shake, 6)
	w.sound(SndMomentum)

	// The hero's opposite Momentum, cast shortly before it lands, cancels it.
	if w.T-h.momAt <= c.CounterWindow && h.momPull != b.pull {
		w.ring(h.Center(), 20, colWhite, 340, 4)
		w.burst(h.Center(), 16, colTeal, 320, 3)
		n := w.addAura(bal.Scoring.BlockAura * 2)
		w.floatText(h.Pos.Add(Vec3{0, 0, 110}), "COUNTERED +"+itoa(n), colTeal)
		w.gain(1, 12)
		w.sound(SndBlock)
		b.plan = nil
		el.enter(epRecover, c.Stagger)
		return
	}
	dist := h.Pos.Sub(e.Pos).FlatLen()
	if dist > c.Range {
		return
	}
	if h.Phased {
		w.dodged(h.Pos)
		return
	}
	dir := h.Pos.Sub(e.Pos).FlatNorm()
	if dir == (Vec3{}) {
		dir = el.dir
	}
	if b.pull {
		// Dragged in just far enough to land next to him, and the blade follows.
		gap := max(0, dist-(e.Radius+h.Radius+16))
		h.shove = dir.Scale(-min(c.Speed, gap*c.Decay*1.05))
		b.plan = bossSlashes(1)
	} else {
		h.shove = dir.Scale(c.Speed)
	}
	w.damageHero(c.Damage, e.Pos)
}

// --- the nullify pulse -----------------------------------------------------------

// NullPulse is the ring that switches the hero's powers off where it passes him.
type NullPulse struct {
	Pos  Vec3
	R    float64
	hit  bool
	seen bool // the hero was already past it
}

func (e *Enemy) bossPulse(w *World) {
	b := e.el.boss
	w.BossPulse = &NullPulse{Pos: Vec3{e.Pos.X, e.Pos.Y, 0}, R: e.Radius}
	b.nullCD = b.cfg.Nullify.Cooldown * b.mult()
	w.ring(e.Center(), 30, colRed, b.cfg.Nullify.RingSpeed, 4)
	w.flashWith(0.2, colRed.R, colRed.G, colRed.B)
	w.shake = max(w.shake, 6)
	w.sound(SndTime)
}

func (p *NullPulse) Update(w *World) bool {
	c := bal.Boss.Nullify
	p.R += c.RingSpeed * Dt
	h := w.Hero
	if !p.hit {
		d := Vec3{h.Pos.X - p.Pos.X, h.Pos.Y - p.Pos.Y, 0}.FlatLen()
		if math.Abs(d-p.R) < 36 {
			p.hit = true
			if h.Phased {
				w.dodged(h.Pos)
				w.floatText(h.Pos.Add(Vec3{0, 0, 120}), "RESISTED", colSky)
			} else {
				h.nullT = c.Duration
				w.floatText(h.Pos.Add(Vec3{0, 0, 120}), "POWERS NULLIFIED", colRed)
				w.ring(h.Center(), 20, colRed, 300, 3)
				w.burst(h.Center(), 14, colRed, 260, 3)
				w.flashWith(0.3, colRed.R, colRed.G, colRed.B)
				w.shake = max(w.shake, 8)
				w.sound(SndHurt)
			}
		}
	}
	return p.R < c.RingRadius
}

// --- the ultimate ----------------------------------------------------------------

const (
	ultWindup = iota
	ultStrike
)

// BossUlt is his 4D shift. In its wind-up the world still runs and the hero can
// answer it with his own ultimate; if he does not, time freezes, his copies
// appear around the hero, and the blows land.
type BossUlt struct {
	phase  int
	age    float64
	struck bool
	clones []Vec3
}

func (e *Enemy) bossStartUlt(w *World) {
	b, h := e.el.boss, w.Hero
	c := b.cfg.Ult
	b.ultCD = c.Cooldown
	// His power rings the hero's: his own ultimate is always ready to answer.
	h.Ult = bal.Hero.MaxUlt
	w.BossUlt = &BossUlt{phase: ultWindup}
	e.bossBegin(w, mvUlt, c.Windup, true)
	w.banner("HIS 4D SHIFT: ANSWER WITH YOURS", c.Windup)
	w.flashWith(0.3, colWhite.R, colWhite.G, colWhite.B)
	w.shake = max(w.shake, 8)
	w.sound(SndTime)
}

// bossUltStrike is the end of the wind-up: nothing answered it.
func (e *Enemy) bossUltStrike(w *World) {
	u := w.BossUlt
	if u == nil {
		return
	}
	c := e.el.boss.cfg.Ult
	h := w.Hero
	u.phase, u.age = ultStrike, 0
	for i := range 4 {
		a := float64(i)/4*2*math.Pi + 0.6
		u.clones = append(u.clones, Vec3{h.Pos.X + math.Cos(a)*110, h.Pos.Y + math.Sin(a)*80, 0})
	}
	w.TimeStop = c.StrikeTime
	w.banner("4D SHIFT", c.StrikeTime)
	w.flashWith(0.7, 255, 255, 255)
	w.shake = max(w.shake, 10)
	w.sound(SndTime)
}

// updateBossUlt runs his ultimate: the wind-up's ring, and the strike's blows.
func (w *World) updateBossUlt() {
	u := w.BossUlt
	if u == nil {
		return
	}
	c := bal.Boss.Ult
	h := w.Hero
	switch u.phase {
	case ultWindup:
		if w.TimeStop > 0 {
			return
		}
		u.age += Dt
	case ultStrike:
		u.age += Dt
		if !u.struck && u.age >= c.ImpactAt {
			u.struck = true
			for _, at := range u.clones {
				w.burst(at.Add(Vec3{0, 0, 40}), 14, colWhite, 420, 4)
			}
			w.burst(h.Center(), 24, colWhite, 460, 4)
			w.ring(h.Center(), 20, colWhite, 340, 4)
			w.flashWith(0.55, 255, 255, 255)
			w.shake = max(w.shake, 16)
			w.sound(SndHit)
			w.sound(SndSlam)
			w.damageHeroTrue(c.Damage, u.clones[0])
		}
		if u.age >= c.StrikeTime {
			w.BossUlt = nil
		}
	}
}

// clashBossUlt is the hero's ultimate meeting his: his is cancelled, and he pays.
func (w *World) clashBossUlt() {
	u := w.BossUlt
	if u == nil || u.phase != ultWindup {
		return
	}
	w.BossUlt = nil
	boss := w.Boss()
	if boss == nil {
		return
	}
	c := bal.Boss.Ult
	el := boss.el
	el.boss.plan = nil
	el.immune = 0
	el.enter(epRecover, c.ClashStagger)
	at := boss.Center()
	w.ring(at, 30, colWhite, 420, 5)
	w.ring(at, 18, colSky, 280, 4)
	w.burst(at, 30, colWhite, 480, 4)
	w.flashWith(0.6, 255, 255, 255)
	w.shake = max(w.shake, 16)
	w.hitstop = max(w.hitstop, 0.1)
	w.banner("ULTIMATE CLASH", 1.5)
	w.sound(SndFinisher)
	w.hitEnemy(boss, c.ClashDamage, Vec3{}, 0)
}

// damageHeroTrue hurts the hero through everything but death: no invulnerability
// frames and no hiding in a surface (he is pulled out of it).
func (w *World) damageHeroTrue(dmg float64, from Vec3) {
	h := w.Hero
	h.invuln = 0
	if h.Phased {
		h.popOut(w)
	}
	w.damageHero(dmg, from)
}

// Boss returns the boss, if he is in the room and alive.
func (w *World) Boss() *Enemy {
	for _, e := range w.Enemies {
		if e.isBoss() && !e.dead {
			return e
		}
	}
	return nil
}

// BossHint is the one-line answer to what the boss is doing now, shown while a
// power of his winds up or is in play.
func (w *World) BossHint() string {
	e := w.Boss()
	if e == nil {
		return ""
	}
	el, b := e.el, e.el.boss
	if w.BossUlt != nil && w.BossUlt.phase == ultWindup {
		return "HIS 4D SHIFT: use YOUR ultimate (5) now"
	}
	if el.phase == epWindup {
		switch el.move {
		case mvHole:
			if b.white {
				return "White hole: throw a BLACK hole onto it (4)"
			}
			return "Black hole: throw a WHITE hole onto it (4 + Shift)"
		case mvPush:
			if b.pull {
				return "Pull: answer with Momentum push (2)"
			}
			return "Push: answer with Momentum pull (2 + Shift)"
		case mvNullify:
			return "Nullify: slip into a surface (Space) as the ring reaches you"
		}
	}
	if bh := w.BossHole; bh != nil {
		if bh.Push {
			return "White hole: throw a BLACK hole onto it (4)"
		}
		return "Black hole: throw a WHITE hole onto it (4 + Shift)"
	}
	return ""
}

// updateBossPowers runs his hole and his pulse on world time.
func (w *World) updateBossPowers() {
	w.bossHoleClash()
	if bh := w.BossHole; bh != nil {
		bh.Update(w)
		w.bossHoleClash()
		if w.BossHole != nil && bh.Life <= 0 {
			w.BossHole = nil
		}
	}
	if p := w.BossPulse; p != nil && !p.Update(w) {
		w.BossPulse = nil
	}
}

// BossDo makes the boss start a move now (a developer hook for trying each of his
// moves without waiting for it): blade, gunrush, gap, hole, whitehole, push, pull,
// nullify, ult. It reports whether the move exists and the boss is there.
func (w *World) BossDo(name string) bool {
	e := w.Boss()
	if e == nil {
		return false
	}
	b := e.el.boss
	c := b.cfg
	b.plan = nil
	switch name {
	case "blade":
		b.plan = []eliteMove{mvSlash, mvMissiles}
		e.bossBegin(w, mvSlash, c.Slash.Windup, true)
	case "gunrush":
		b.plan = append([]eliteMove{mvGap}, bossSlashes(2)...)
		e.bossBegin(w, mvGun, c.Gun.Windup, true)
	case "gap":
		b.plan = bossSlashes(1)
		e.bossGap(w)
	case "hole", "whitehole":
		b.white = name == "whitehole"
		e.bossBegin(w, mvHole, c.Hole.Windup, true)
	case "push", "pull":
		b.pull = name == "pull"
		e.bossBegin(w, mvPush, c.Push.Windup, true)
	case "nullify":
		e.bossBegin(w, mvNullify, c.Nullify.Windup, true)
	case "ult":
		e.bossStartUlt(w)
	default:
		return false
	}
	return true
}
