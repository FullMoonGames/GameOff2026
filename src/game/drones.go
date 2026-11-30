package game

import (
	"math"

	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Drones: the bomber and the beamer are flying drones, not the red humanoid
// (D-057). Both models come from the Cyberpunk Game Kit (CC0), rendered like the
// hero. They hover, so the sprite is centred on a point above the enemy's feet
// (the model's origin is its middle) and the feet keep a shadow on the floor.
//
// Clips are named <Model>_<Clip> in one sprite set: Bomber_Idle, Beamer_Attack...
const (
	// How high the model's middle hovers, as a fraction of the enemy's height. The
	// beamer sits lower so the barrel on its back lines up with where the beam starts.
	bomberHover = 0.5
	beamerHover = 0.4

	// A model one metre across is drawn this many world units across. The hero's
	// 1.82 m are 80 units; drones are drawn a third larger than that so they read
	// at a glance (their hit radius stays 17).
	droneUnitsPerMetre = 80 / 1.82 * 1.35
)

var droneTintBase = [4]float32{1.25, 1.25, 1.3, 1}

func (e *Enemy) isDrone() bool { return e.Kind == Bomber || e.Kind == Beamer }

func (e *Enemy) dronePrefix() string {
	if e.Kind == Beamer {
		return "Beamer_"
	}
	return "Bomber_"
}

// hoverZ is the height of the drone's middle above its feet, with a slow bob.
func (e *Enemy) hoverZ(clock float64) float64 {
	f := bomberHover
	if e.Kind == Beamer {
		f = beamerHover
	}
	return e.Height*f + 2.5*math.Sin(clock*2.6+e.bobPhase)
}

// dronePlaying returns the clip and the time to show for a drone.
func (e *Enemy) dronePlaying(s *SpriteSet, clock float64) (string, float64) {
	p := e.dronePrefix()
	idle := clock + e.bobPhase
	if e.ejected || e.airborne || e.thrown || e.stun > 0 || e.bound > 0 || e.pulled > 0 {
		return p + "Idle", idle
	}
	switch e.Kind {
	case Bomber:
		clip := p + "Attack"
		if e.state == stWindup { // the claw swings out and back over the windup
			f := 1 - e.timer/math.Max(bal.Enemies.Common.MinWindup, bal.Enemies.Bomber.Windup)
			return clip, f * 0.55 * s.clipLen(clip)
		}
		if e.fireVis > 0 { // the release, and the arm coming back
			return clip, (0.55 + 0.45*(1-e.fireVis/0.15)) * s.clipLen(clip)
		}
	case Beamer:
		if e.state == stStrike { // a kick as the beam fires
			return p + "Shoot", bal.Enemies.Beamer.BeamTime - e.timer
		}
		if e.state == stWindup { // the barrel steadies on the line
			return p + "Idle", idle
		}
	}
	if math.Hypot(e.Vel.X, e.Vel.Y) > idleSpeed {
		return p + "Walk", idle
	}
	return p + "Idle", idle
}

// droneTint is the white of a freshly started wind-up and of a hit flash, over
// the drone's own colours.
func droneTint(e *Enemy) [4]float32 {
	t := droneTintBase
	if e.tell > 0 {
		k := float32(e.tell/0.12) * 1.3
		t[0], t[1], t[2] = t[0]+k, t[1]+k, t[2]+k
	}
	if e.flash > 0 {
		t = [4]float32{2.5, 2.5, 2.5, 1}
	}
	return t
}

// droneSprite draws a drone. It returns false when its sprites are not there
// (yet), so the caller draws the procedural figure instead.
func (pn *painter) droneSprite(e *Enemy, pos, facing Vec3) bool {
	s := drones
	if s == nil {
		return false
	}
	clip, t := e.dronePlaying(s, pn.clock)
	if !s.has(clip) {
		return false
	}
	x, y, sc := pn.cam.project(pos.Add(Vec3{0, 0, e.hoverZ(pn.clock)}))
	d := spriteDraw{clip: clip, t: t, facing: facing, x: x, y: y, k: s.scaleFor(droneUnitsPerMetre * sc), squash: 1, tint: droneTint(e)}
	switch {
	case e.stun > 0 && !e.airborne && !e.ejected:
		d.rot = math.Sin(pn.clock*22) * 0.22 // sparking and wobbling
	case e.airborne || e.thrown || e.ejected:
		d.rot = math.Max(-0.9, math.Min(0.9, e.Vel.X*0.004))
	default:
		d.rot = math.Max(-0.2, math.Min(0.2, e.Vel.X*0.0011)) // leans into its motion
	}
	if pn.frozen { // time is stopped: the world is drained of colour
		d.tint[0], d.tint[1], d.tint[2] = d.tint[0]*0.5, d.tint[1]*0.6, d.tint[2]*0.75
	}
	return s.draw(pn.dst, d)
}

// droneBomb is the bomb a bomber carries: hanging under its belly, and lifted to
// the claw as the throw winds up.
func (pn *painter) droneBomb(e *Enemy, pos, atk Vec3) {
	if e.fireVis > 0 {
		return // it just left the claw
	}
	hz := e.hoverZ(pn.clock)
	hold := pos.Add(Vec3{0, 0, hz - 20})
	if e.state == stWindup {
		p := 1 - e.timer/math.Max(bal.Enemies.Common.MinWindup, bal.Enemies.Bomber.Windup)
		hold = pos.Add(Vec3{0, 0, hz - 20}).Lerp(pos.Add(Vec3{atk.X * e.Radius, atk.Y * e.Radius, e.Height*0.85 - 6}), math.Min(1, p*2))
	}
	x, y, s := pn.cam.project(hold)
	sf := float32(s)
	vector.FillCircle(pn.dst, x, y, 8*sf, pn.drain(colSurface), true)
	vector.StrokeCircle(pn.dst, x, y, 8*sf, 2, pn.drain(colPeach), true)
	fuse := 0.6 + 0.4*math.Abs(math.Sin(pn.clock*8))
	if e.state == stWindup {
		fuse = 0.5 + 0.5*math.Abs(math.Sin(pn.clock*22))
	}
	vector.FillCircle(pn.dst, x, y, 3*sf, alpha(colRed, fuse), true)
}

// droneLens is the glow at a beamer's muzzle: dark between shots, blinking with
// the warning line, glaring while the beam is on.
func (pn *painter) droneLens(e *Enemy, pos, aim Vec3) {
	r := bal.Enemies.Beamer
	at := pos.Add(Vec3{0, 0, e.Height * 0.68}).Add(aim.Scale(e.Radius + 14))
	x, y, s := pn.cam.project(at)
	sf := float32(s)
	rad, a, c := float32(2.5), 0.45, pn.drain(colRed)
	switch e.state {
	case stWindup:
		k := 1 - e.timer/math.Max(bal.Enemies.Common.MinWindup, r.BlinkTime)
		rad = float32(2.5 + 3*k)
		a = 0.4 + 0.6*blink(pn.clock, e.timer, r.LockTime)
	case stStrike:
		rad, a, c = 8, 1, colWhite
		vector.FillCircle(pn.dst, x, y, 16*sf, alpha(colRed, 0.35), true)
	}
	vector.FillCircle(pn.dst, x, y, rad*sf, alpha(c, a), true)
}
