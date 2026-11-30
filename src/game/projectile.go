package game

import (
	"image/color"
	"math"
)

type ProjKind int

const (
	ProjPen ProjKind = iota
	ProjCoin
	ProjTissue
	ProjBullet
	ProjMissile // slow and homing, fired by a Rocketeer elite
	ProjBomb    // lobbed in an arc by a Bomber: glows, then blows up
)

func (k ProjKind) color() color.RGBA {
	switch k {
	case ProjPen:
		return colBlue
	case ProjCoin:
		return colYellow
	case ProjTissue:
		return colWhite
	}
	return colRed
}

type Projectile struct {
	Entity
	Kind      ProjKind
	FromHero  bool
	Damage    float64
	Life      float64
	Pierce    bool
	Reflected bool // thrown back by a momentum shift
	dodged    bool
	hit       map[*Enemy]bool
	spin      float64
	age       float64 // seconds since launch (a missile flies straight until armed)
	fuse      float64 // a bomb: seconds left before it blows up

	// Dimension shift: pressed into surf for holdLeft seconds, then released.
	surf        Surface
	holdLeft    float64
	normalSpeed float64
}

func newHeroProjectile(kind ProjKind, from, dir Vec3, speed, dmg float64, fast bool) *Projectile {
	p := &Projectile{Kind: kind, FromHero: true, Damage: dmg, Life: bal.Hero.Throw.Life, Pierce: fast, hit: map[*Enemy]bool{}}
	p.Pos = from
	p.Vel = dir.Scale(speed)
	p.Radius = 7
	return p
}

// newMissile launches a homing missile from the launcher in the flat direction
// dir: it climbs first, then turns toward the hero (or, once reflected, an enemy).
func newMissile(from, dir Vec3) *Projectile {
	m := bal.Projectiles.Missile
	p := &Projectile{Kind: ProjMissile, Damage: m.Damage, Life: m.Life}
	p.Pos = from
	p.Vel = Vec3{dir.X * m.LaunchSpeed * (1 - m.LaunchClimb), dir.Y * m.LaunchSpeed * (1 - m.LaunchClimb), m.LaunchSpeed * m.LaunchClimb}
	p.Radius = m.Radius
	return p
}

// newBomb lobs a bomb from `from` so that it lands on `to` after the configured flight time.
func newBomb(from, to Vec3) *Projectile {
	b := bal.Projectiles.Bomb
	t := b.FlightTime
	p := &Projectile{Kind: ProjBomb, Damage: b.Damage, Life: b.Fuse + 30, fuse: b.Fuse}
	p.Pos, p.Radius = from, b.Radius
	d := Vec3{to.X, to.Y, b.Radius}.Sub(from)
	p.Vel = Vec3{d.X / t, d.Y / t, d.Z/t + 0.5*b.Gravity*t}
	return p
}

func newBullet(from, dir Vec3, speed, dmg float64) *Projectile {
	p := &Projectile{Kind: ProjBullet, Damage: dmg, Life: bal.Projectiles.Bullet.Life}
	p.Pos = from
	p.Vel = dir.Scale(speed)
	p.Radius = bal.Projectiles.Bullet.Radius
	return p
}

// inWall reports whether the projectile is pressed into a surface.
func (p *Projectile) inWall() bool { return p.surf != SurfNone }

// enterSurface presses the projectile into a surface. It keeps the part of its
// velocity along the surface and slides on it with no drag; the speed it had
// heading into the surface is remembered and comes back out on release.
func (p *Projectile) enterSurface(s Surface) bool {
	if p.Life <= 0 || p.inWall() {
		return false
	}
	n := s.Normal()
	p.normalSpeed = max(0, -p.Vel.Dot(n))
	p.Vel = p.Vel.Sub(n.Scale(p.Vel.Dot(n)))
	p.Pos = s.Snap(p.Pos, p.Radius, 0)
	p.surf = s
	p.holdLeft = bal.Powers.Dimension.ProjectileHold
	return true
}

func (p *Projectile) updateInWall(dt float64) {
	want := p.Pos.Add(p.Vel.Scale(dt))
	np := p.surf.Snap(want, p.Radius, 0)
	if np.X != want.X {
		p.Vel.X = 0
	}
	if np.Y != want.Y {
		p.Vel.Y = 0
	}
	if np.Z != want.Z {
		p.Vel.Z = 0
	}
	p.Pos = np

	p.holdLeft -= dt
	if p.holdLeft > 0 {
		return
	}
	// Re-emerge into the room: along-surface momentum kept, the speed that was
	// going into the surface now pointing out of it.
	n := p.surf.Normal()
	p.Pos = p.Pos.Add(n.Scale(p.Radius + 3))
	p.Vel = p.Vel.Add(n.Scale(p.normalSpeed))
	if p.Vel.Len() < 40 { // a bullet that had no momentum left is spat out gently
		p.Vel = n.Scale(260)
	}
	p.surf, p.normalSpeed = SurfNone, 0
}

func (p *Projectile) Update(w *World, dt float64) {
	if dt == 0 {
		return
	}
	p.spin += dt * 14
	if p.Kind == ProjBomb && !p.inWall() {
		p.updateBomb(w, dt)
		return
	}
	if p.inWall() {
		p.Life -= dt
		p.updateInWall(dt)
		return
	}
	p.Life -= dt
	p.steer(w, dt)
	p.Pos = p.Pos.Add(p.Vel.Scale(dt))
	if p.Kind == ProjMissile && p.Pos.Z < 4 {
		p.Pos.Z, p.Vel.Z = 4, max(0, p.Vel.Z)
	}

	if p.Pos.X < -40 || p.Pos.X > RoomW+40 || p.Pos.Y < -40 || p.Pos.Y > RoomD+40 || p.Pos.Z > RoomH+40 {
		p.Life = 0
		return
	}

	if p.FromHero {
		p.hitEnemies(w)
	} else {
		p.hitHero(w)
	}
}

// steer homes a missile in on its target. It turns at a limited rate, so a hero who
// keeps moving can make it overshoot, and it settles back to its cruising speed
// (so a missile sped up by a gravity field slows down again).
func (p *Projectile) steer(w *World, dt float64) {
	if p.Kind != ProjMissile {
		return
	}
	m := bal.Projectiles.Missile
	p.age += dt
	sp := p.Vel.Len()
	if sp > m.CruiseSpeed {
		sp = max(m.CruiseSpeed, sp-m.Accel*dt)
	} else {
		sp = min(m.CruiseSpeed, sp+m.Accel*dt)
	}
	if p.age >= m.ArmTime {
		if at, ok := p.homeTarget(w); ok {
			want := at.Sub(p.Pos).Norm()
			cur := p.Vel.Norm()
			cos := max(-1, min(1, cur.Dot(want)))
			step := min(math.Acos(cos), m.TurnRate*dt)
			if perp := want.Sub(cur.Scale(cos)).Norm(); perp != (Vec3{}) {
				cur = cur.Scale(math.Cos(step)).Add(perp.Scale(math.Sin(step)))
			}
			p.Vel = cur.Scale(sp)
			return
		}
	}
	p.Vel = p.Vel.Norm().Scale(sp)
}

// homeTarget is what a missile chases: the hero, or for a reflected one the
// nearest enemy.
func (p *Projectile) homeTarget(w *World) (Vec3, bool) {
	if !p.FromHero {
		return w.Hero.Center(), true
	}
	if e := w.nearestEnemy(p.Pos, 1e9); e != nil {
		return e.Center(), true
	}
	return Vec3{}, false
}

func (p *Projectile) hitEnemies(w *World) {
	for _, e := range w.Enemies {
		if e.dead || e.inWall() || p.hit[e] || e.untouchable() {
			continue
		}
		if p.Pos.Sub(e.Pos).FlatLen() > e.Radius+p.Radius || p.Pos.Z < e.Pos.Z-8 || p.Pos.Z > e.Pos.Z+e.Height+8 {
			continue
		}
		p.hit[e] = true
		th := bal.Hero.Throw
		knock := p.Vel.FlatNorm().Scale(th.KnockBase + p.Damage*th.KnockPerDamage)
		if p.Reflected {
			w.hitEnemy(e, p.Damage, knock, th.Stun)
		} else {
			w.heroHit(e, p.Damage, knock, th.Stun)
		}
		if p.Kind == ProjTissue {
			e.bind(th.TissueBind)
			w.floatText(e.Pos.Add(Vec3{0, 0, e.Height + 30}), "BOUND", colWhite)
		}
		w.gain(th.EnergyGain, th.UltGain)
		w.sound(SndHit)
		w.hitstop = max(w.hitstop, 0.02)
		if !p.Pierce {
			p.Life = 0
			return
		}
	}
}

func (p *Projectile) hitHero(w *World) {
	h := w.Hero
	tgt := h.dodgeTarget(p.Pos)
	hit := p.Pos.Sub(tgt).FlatLen() < h.Radius+p.Radius && p.Pos.Z > tgt.Z-8 && p.Pos.Z < tgt.Z+h.Height+8
	if !hit {
		return
	}
	if h.Phased {
		if !p.dodged {
			p.dodged = true
			w.dodged(tgt)
		}
		return
	}
	if h.invuln > 0 {
		return
	}
	stood := h.Pos
	w.damageHero(p.Damage, p.Pos)
	p.Life = 0
	if p.Kind == ProjMissile {
		// The rest of a salvo is arriving: it must not bounce off the usual immunity,
		// and it does not shove him again and again.
		h.invuln = min(h.invuln, bal.Projectiles.Missile.HurtInvuln)
		if h.hadMissile && w.T-h.missileAt < 0.4 {
			h.Pos = stood
		}
		h.hadMissile, h.missileAt = true, w.T
		w.burst(p.Pos, 14, colPeach, 280, 3)
		w.shake = max(w.shake, 5)
		w.sound(SndSlam)
	}
}

// reflect throws an enemy bullet straight back the way it came, faster and for
// triple damage, so it can hit the enemies that fired it. Hero items and shifted
// bullets are left alone.
func (p *Projectile) reflect() bool {
	if p.FromHero || p.Life <= 0 || p.inWall() {
		return false
	}
	p.Vel = p.Vel.Scale(-bal.Projectiles.Reflect.SpeedUp)
	p.FromHero, p.Reflected = true, true
	p.hit = map[*Enemy]bool{}
	p.Damage *= bal.Projectiles.Reflect.DamageMult
	p.Life = max(p.Life, bal.Projectiles.Reflect.MinLife)
	return true
}

// updateBomb flies a bomb: it falls under its own gravity, bounces and rolls to a
// stop, and blows up when its fuse runs out. A bomb that Momentum threw (or that
// a gravity field boosted) also blows up the moment it touches an enemy.
func (p *Projectile) updateBomb(w *World, dt float64) {
	b := bal.Projectiles.Bomb
	p.fuse -= dt
	p.Vel.Z -= b.Gravity * dt
	p.Pos = p.Pos.Add(p.Vel.Scale(dt))

	// Floor, ceiling and walls: it bounces, keeping a fraction of its speed.
	r := p.Radius
	if p.Pos.Z < r {
		p.Pos.Z = r
		if p.Vel.Z < 0 {
			p.Vel.Z = -p.Vel.Z * b.Bounce
			p.Vel.X, p.Vel.Y = p.Vel.X*b.Bounce, p.Vel.Y*b.Bounce
			if p.Vel.Z < 70 {
				p.Vel.Z = 0
			}
		}
		if sp := p.Vel.FlatLen(); sp > 0 {
			k := max(0, sp-b.Friction*dt) / sp
			p.Vel.X, p.Vel.Y = p.Vel.X*k, p.Vel.Y*k
		}
	}
	if p.Pos.Z > RoomH-r {
		p.Pos.Z, p.Vel.Z = RoomH-r, -abs(p.Vel.Z)*b.Bounce
	}
	if p.Pos.X < r {
		p.Pos.X, p.Vel.X = r, abs(p.Vel.X)*b.Bounce
	} else if p.Pos.X > RoomW-r {
		p.Pos.X, p.Vel.X = RoomW-r, -abs(p.Vel.X)*b.Bounce
	}
	if p.Pos.Y < r {
		p.Pos.Y, p.Vel.Y = r, abs(p.Vel.Y)*b.Bounce
	} else if p.Pos.Y > RoomD-r {
		p.Pos.Y, p.Vel.Y = RoomD-r, -abs(p.Vel.Y)*b.Bounce
	}

	if p.Reflected {
		for _, e := range w.Enemies {
			if e.dead || e.inWall() {
				continue
			}
			if p.Pos.Sub(e.Pos).FlatLen() <= e.Radius+p.Radius && p.Pos.Z >= e.Pos.Z-8 && p.Pos.Z <= e.Pos.Z+e.Height+8 {
				p.explode(w)
				return
			}
		}
	}
	if p.fuse <= 0 {
		p.explode(w)
	}
}

// glow is how close a bomb is to blowing up, 0 (just thrown) to 1.
func (p *Projectile) glow() float64 {
	return 1 - max(0, p.fuse)/bal.Projectiles.Bomb.Fuse
}

// explode is the blast: it hurts the hero and every enemy near it, and shoves
// them out. A hero inside a surface (or just out of the spot it hit) dodges it.
func (p *Projectile) explode(w *World) {
	if p.Life <= 0 {
		return
	}
	p.Life = 0
	b := bal.Projectiles.Bomb
	c := p.Pos
	h := w.Hero

	tgt := h.dodgeTarget(c)
	if tgt.Add(Vec3{0, 0, h.Height / 2}).Sub(c).Len() <= b.BlastRadius+h.Radius {
		if h.Phased {
			w.dodged(tgt)
		} else {
			w.damageHero(b.Damage, c)
		}
	}
	hurt := 0
	for _, e := range w.Enemies {
		if e.dead || e.inWall() {
			continue
		}
		d := e.Center().Sub(c)
		if d.Len() > b.BlastRadius+e.Radius {
			continue
		}
		out := d.FlatNorm()
		if out == (Vec3{}) {
			out = Vec3{X: 1}
		}
		k := b.BlastKnock * e.pushScale()
		w.hitEnemy(e, b.EnemyDamage, Vec3{out.X * k, out.Y * k, b.BlastLift}, b.BlastStun)
		hurt++
		if !e.dead && !e.thrown && e.Vel.FlatLen() >= bal.Enemies.Common.CrashMin {
			e.thrown, e.victims = true, map[*Enemy]bool{}
		}
		// A bomb the hero turned on them pays out.
		if p.Reflected {
			n := w.addAura(bal.Scoring.BombAura)
			w.floatText(e.Pos.Add(Vec3{0, 0, e.Height + 36}), "BOMB +"+itoa(n), colPeach)
			w.gain(b.EnergyGain, b.UltGain)
		}
	}
	w.ring(Vec3{c.X, c.Y, 4}, 30, colPeach, b.BlastRadius*2.2, 4)
	w.ring(c, 18, colYellow, b.BlastRadius*1.6, 3)
	w.burst(c, 26, colPeach, 420, 4)
	w.burst(c, 10, colYellow, 300, 3)
	w.shake = max(w.shake, 12)
	w.hitstop = max(w.hitstop, 0.04+0.02*float64(min(hurt, 3)))
	w.sound(SndSlam)
}

// pushBomb is a Momentum shift on a bomb: it is thrown away from the hero, and
// from then on it goes off on contact with an enemy.
func (p *Projectile) pushBomb(from Vec3) {
	b := bal.Projectiles.Bomb
	dir := p.Pos.Sub(from).FlatNorm()
	if dir == (Vec3{}) {
		dir = Vec3{Y: 1}
	}
	p.Vel = Vec3{dir.X * b.PushSpeed, dir.Y * b.PushSpeed, b.PushLift}
	p.Reflected = true
	p.fuse = max(p.fuse, b.PushMinFuse)
}
