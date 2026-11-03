package game

import "image/color"

type ProjKind int

const (
	ProjPen ProjKind = iota
	ProjCoin
	ProjTissue
	ProjBullet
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
	GravScale float64 // 0 flies straight; momentum shift sets this to 1
	Pierce    bool
	Slowed    bool
	Inert     bool
	dodged    bool
	hit       map[*Enemy]bool
	spin      float64
}

func newHeroProjectile(kind ProjKind, from, dir Vec3, speed, dmg float64, fast bool) *Projectile {
	p := &Projectile{Kind: kind, FromHero: true, Damage: dmg, Life: 1.6, Pierce: fast, hit: map[*Enemy]bool{}}
	p.Pos = from
	p.Vel = dir.Scale(speed)
	p.Radius = 7
	return p
}

func newBullet(from, dir Vec3, speed, dmg float64) *Projectile {
	p := &Projectile{Kind: ProjBullet, Damage: dmg, Life: 4}
	p.Pos = from
	p.Vel = dir.Scale(speed)
	p.Radius = 7
	return p
}

func (p *Projectile) Update(w *World, dt float64) {
	if dt == 0 {
		return
	}
	p.spin += dt * 14
	if p.Inert {
		p.Life -= dt * 2
		return
	}
	p.Life -= dt
	p.Vel.Z -= Gravity * p.GravScale * w.gravDir * dt
	p.Pos = p.Pos.Add(p.Vel.Scale(dt))

	// A slowed projectile drops and goes dead on contact with floor or ceiling.
	if p.GravScale > 0 && (p.Pos.Z <= 0 || p.Pos.Z >= RoomH) {
		p.Pos.Z = max(0, min(RoomH, p.Pos.Z))
		p.Vel = Vec3{}
		p.Inert = true
		return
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

func (p *Projectile) hitEnemies(w *World) {
	for _, e := range w.Enemies {
		if e.dead || e.inWall() || p.hit[e] {
			continue
		}
		if p.Pos.Sub(e.Pos).FlatLen() > e.Radius+p.Radius || p.Pos.Z < e.Pos.Z-8 || p.Pos.Z > e.Pos.Z+e.Height+8 {
			continue
		}
		p.hit[e] = true
		knock := p.Vel.FlatNorm().Scale(120 + p.Damage*12)
		w.hitEnemy(e, p.Damage, knock, 0.3)
		if p.Kind == ProjTissue {
			e.bound = 1.8
			w.floatText(e.Pos.Add(Vec3{0, 0, e.Height + 30}), "BOUND", colWhite)
		}
		w.gain(0.15, 3)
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
	hit := p.Pos.Sub(h.Pos).FlatLen() < h.Radius+p.Radius && p.Pos.Z > h.Pos.Z-8 && p.Pos.Z < h.Pos.Z+h.Height+8
	if !hit {
		return
	}
	if h.Phased {
		if !p.dodged {
			p.dodged = true
			w.dodged(h.Pos)
		}
		return
	}
	if h.invuln > 0 {
		return
	}
	w.damageHero(p.Damage, p.Pos)
	p.Life = 0
}

// momentumShift rewrites the momentum of everything in flight: incoming shots
// stall and fall out of the air, thrown items turn into fast piercing slugs.
func (p *Projectile) momentumShift() {
	if p.Inert {
		return
	}
	if p.FromHero {
		if !p.Pierce {
			p.Pierce = true
			p.Damage *= 4
			p.Vel = p.Vel.Scale(2.5)
			p.Life = max(p.Life, 1)
		}
		return
	}
	p.Slowed = true
	p.GravScale = 1
	p.Vel = p.Vel.Scale(0.12)
}
