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
	w.damageHero(p.Damage, p.Pos)
	p.Life = 0
	if p.Kind == ProjMissile {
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
