package game

import (
	"image/color"
	"math"
)

// The gravity shift (power 4). The hero throws a ball ahead of him. It slows to a
// stop after a short flight and opens into a small field that drags everything
// near it into its centre (a black hole), or with Shift held shoves everything
// away from its centre (a white hole). The closer a body is to the centre, the
// harder it is accelerated. A Momentum shift cast while bodies are in the field
// multiplies what they are carrying.

// GravBall is the thrown ball and the field it opens into.
type GravBall struct {
	Pos  Vec3
	Push bool // white hole: pushes away instead of pulling in

	dir   Vec3    // launch direction
	fly   float64 // seconds of flight left; the field is closed until it reaches 0
	Age   float64 // seconds since it opened
	crush float64 // time to the next tick of crushing damage at the core
	Life  float64 // seconds the open field has left
}

// open reports whether the ball has stopped and the field is working.
func (g *GravBall) open() bool { return g != nil && g.fly <= 0 }

// ramp is how far the field has opened, 0 to 1.
func (g *GravBall) ramp() float64 { return min(1, g.Age/bal.Powers.Gravity.OpenTime) }

// accel is the acceleration the field gives a body d units from its centre.
func (g *GravBall) accel(d float64) float64 {
	s := 1 - d/bal.Powers.Gravity.Radius
	if s <= 0 {
		return 0
	}
	return bal.Powers.Gravity.PeakAccel * s * s * g.ramp()
}

// covers reports whether a flat position is inside the open field.
func (g *GravBall) covers(p Vec3) bool {
	return g.open() && Vec3{p.X - g.Pos.X, p.Y - g.Pos.Y, 0}.FlatLen() <= bal.Powers.Gravity.Radius
}

// castGravity throws the ball. dir is a flat unit vector.
func (w *World) castGravity(dir Vec3, push bool) {
	h := w.Hero
	if dir == (Vec3{}) {
		dir = h.Facing
	}
	w.Grav = &GravBall{
		Pos:  h.Pos.Add(dir.Scale(h.Radius + 12)).Add(Vec3{0, 0, bal.Powers.Gravity.Height}),
		Push: push,
		dir:  dir,
		fly:  bal.Powers.Gravity.FlightTime,
		Life: bal.Powers.Gravity.Life,
	}
	c, label := w.Grav.color(), "GRAVITY"
	if push {
		label = "ANTI-GRAVITY"
	}
	w.ring(h.Center(), 16, c, 260, 3)
	w.shake = max(w.shake, 4)
	w.floatText(h.Pos.Add(Vec3{0, 0, 100}), label, c)
	w.sound(SndForce)
}

func (g *GravBall) Update(w *World) {
	if g.fly > 0 {
		// In flight: slows to a stop, and stops dead against the room.
		g.fly -= Dt
		speed := bal.Powers.Gravity.BallSpeed * max(0, g.fly) / bal.Powers.Gravity.FlightTime
		g.Pos = g.Pos.Add(g.dir.Scale(speed * Dt))
		x, y := max(20, min(RoomW-20, g.Pos.X)), max(20, min(RoomD-20, g.Pos.Y))
		if x != g.Pos.X || y != g.Pos.Y {
			g.Pos.X, g.Pos.Y = x, y
			g.fly = 0
		}
		if g.fly <= 0 {
			g.fly = 0
			c := g.color()
			w.ring(Vec3{g.Pos.X, g.Pos.Y, 4}, 24, c, bal.Powers.Gravity.Radius*2, 3)
			w.shake = max(w.shake, 5)
			w.sound(SndSlam)
		}
		return
	}
	g.Age += Dt
	g.Life -= Dt
	g.crush -= Dt
	crushNow := g.crush <= 0
	if crushNow {
		g.crush = crushTick
	}
	g.emit(w)

	sign := 1.0
	if g.Push {
		sign = -1
	}
	for _, e := range w.Enemies {
		if e.dead || e.inWall() || e.ejected {
			continue
		}
		to := Vec3{g.Pos.X - e.Pos.X, g.Pos.Y - e.Pos.Y, 0}
		a := g.accel(to.FlatLen()) * e.pushScale()
		if a == 0 {
			continue
		}
		e.pulled = bal.Powers.Gravity.Hold
		dir := to.FlatNorm()
		before := e.Vel.FlatLen()
		e.Vel.X += dir.X * sign * a * Dt
		e.Vel.Y += dir.Y * sign * a * Dt
		if sp := e.Vel.FlatLen(); sp > max(before, bal.Powers.Gravity.MaxSpeed) {
			k := max(before, bal.Powers.Gravity.MaxSpeed) / sp
			e.Vel.X, e.Vel.Y = e.Vel.X*k, e.Vel.Y*k
		}
		// A black hole also crushes what is right at its centre.
		if crushNow && !g.Push && to.FlatLen() <= bal.Powers.Gravity.CoreDamageRadius {
			w.hitEnemy(e, bal.Powers.Gravity.CoreDamagePerSec*crushTick, Vec3{}, 0)
		}
		// Fast bodies in the field crash into each other and into the room.
		if !e.thrown && e.Vel.FlatLen() >= bal.Enemies.Common.CrashMin {
			e.thrown, e.victims = true, map[*Enemy]bool{}
		}
	}

	for _, p := range w.Projs {
		if p.inWall() || p.Life <= 0 {
			continue
		}
		to := g.Pos.Sub(p.Pos)
		d := to.Len()
		a := g.accel(d) * bal.Powers.Gravity.ProjectilePull
		if a == 0 {
			continue
		}
		if !g.Push && !p.FromHero && d < bal.Powers.Gravity.CoreRadius {
			if p.Kind == ProjBomb {
				p.Reflected = true // it goes off in the middle of whatever the hole has gathered
				p.explode(w)
				continue
			}
			p.Life = 0 // swallowed
			w.burst(p.Pos, 6, colMauve, 160, 2)
			continue
		}
		before := p.Vel.Len()
		p.Vel = p.Vel.Add(to.Norm().Scale(sign * a * Dt))
		if sp := p.Vel.Len(); sp > max(before, bal.Powers.Gravity.ProjectileMaxSpeed) {
			p.Vel = p.Vel.Scale(max(before, bal.Powers.Gravity.ProjectileMaxSpeed) / sp)
		}
	}

	// The coin is an object like any other: it is dragged (or shoved) too, more
	// gently than an enemy.
	if s := w.Shield; s != nil {
		to := Vec3{g.Pos.X - s.Pos.X, g.Pos.Y - s.Pos.Y, 0}
		if a := g.accel(to.FlatLen()) * bal.Powers.Gravity.CoinPullMult; a > 0 {
			dir := to.FlatNorm()
			s.Vel = s.Vel.Add(dir.Scale(sign * a * Dt))
			s.Life = max(s.Life, 0.6)
			if s.hit == nil {
				s.hit = map[*Enemy]bool{}
			}
		}
	}
}

func (g *GravBall) color() color.RGBA {
	if g.Push {
		return colSky
	}
	return colMauve
}

// emit spawns the swirling motes: a black hole draws them in, a white hole
// throws them out.
func (g *GravBall) emit(w *World) {
	for range 2 {
		a := math.Mod(w.T*7+float64(len(w.Parts))*2.399, 2*math.Pi)
		r := bal.Powers.Gravity.Radius * 0.95
		from := Vec3{g.Pos.X + math.Cos(a)*r, g.Pos.Y + math.Sin(a)*r, bal.Powers.Gravity.Height}
		vel := Vec3{-math.Cos(a), -math.Sin(a), 0}.Scale(bal.Powers.Gravity.Radius * 1.4)
		if g.Push {
			from, vel = Vec3{g.Pos.X + math.Cos(a)*10, g.Pos.Y + math.Sin(a)*10, bal.Powers.Gravity.Height}, vel.Scale(-1)
		}
		w.Parts = append(w.Parts, &Particle{Pos: from, Vel: vel, Life: 0.45, Max: 0.45, Size: 2.5, C: g.color()})
	}
}

// boost is a momentum shift on a body inside the gravity field: whatever speed it
// carries is multiplied, and a body at rest in the middle is flung out of it.
// It is a thrown body from then on, so only crashes hurt it (and what it hits).
func (e *Enemy) boost(w *World, g *GravBall, from Vec3) {
	w.gain(bal.Powers.Momentum.EnergyPerTarget, bal.Powers.Momentum.UltPerTarget)
	e.crashMult = bal.Powers.Gravity.BoostCrashMult
	sp := e.Vel.FlatLen()
	dir := e.Vel.FlatNorm()
	if sp < 150 {
		dir = e.Pos.Sub(g.Pos).FlatNorm()
		if dir == (Vec3{}) {
			dir = e.Pos.Sub(from).FlatNorm()
		}
		if dir == (Vec3{}) {
			dir = Vec3{X: 1}
		}
	}
	v := min(bal.Powers.Gravity.BoostMax, max(bal.Powers.Gravity.BoostMin, sp*bal.Powers.Gravity.Boost)) * e.pushScale()
	e.Vel = Vec3{dir.X * v, dir.Y * v, max(e.Vel.Z, 120)}
	e.state, e.cd = stChase, 0.5
	e.stun = max(e.stun, 1.1*e.stunScale())
	e.thrown, e.victims = true, map[*Enemy]bool{}
	w.floatText(e.Pos.Add(Vec3{0, 0, e.Height + 24}), "BOOST", colMauve)
}

// crushTick is how often a black hole's core hurts what is inside it.
const crushTick = 0.25
