package game

import "math"

// Enemy sprites: the same model as the hero, rendered red (D-053). Which clip an
// enemy plays is decided here, from its state; the clips are stock placeholders
// like the hero's (art/ANIMATION.md section 10.3).
const (
	foeIdle     = "Idle_Loop"
	foeWalk     = "Walk_Loop"
	foeRun      = "Jog_Fwd_Loop"
	foeHit      = "Hit_Chest"
	foeGunIdle  = "Pistol_Idle_Loop"
	foeGunShot  = "Pistol_Shoot"
	foeCast     = "Spell_Simple_Enter" // an arm comes out: a throw, a missile launch
	foeCastHold = "Spell_Simple_Shoot" // the arm held out
	foePunch    = "Punch_Jab"
	foeSlash    = "Sword_Attack"
)

// How fast the walk and jog clips cover the ground as rendered (units per
// second). The playback rate follows the enemy's real speed so its feet do not
// slide, and the walk gives way to the jog above walkTop (D-055).
const (
	walkNatural = 62.0
	runNatural  = 130.0
	walkTop     = 120.0
	idleSpeed   = 12.0
)

func gaitRate(v float64) float64 {
	switch {
	case v < idleSpeed:
		return 1
	case v <= walkTop:
		return math.Max(0.6, math.Min(2, v/walkNatural))
	}
	return math.Max(0.8, math.Min(1.8, v/runNatural))
}

// advanceGait runs the walk or run cycle at the speed the enemy moves at.
func (e *Enemy) advanceGait(dt float64) {
	e.animT += dt * gaitRate(math.Hypot(e.Vel.X, e.Vel.Y))
}

// moveClip is the clip for standing, walking or running.
func (e *Enemy) moveClip(gun bool) string {
	switch v := math.Hypot(e.Vel.X, e.Vel.Y); {
	case v < idleSpeed:
		if gun {
			return foeGunIdle
		}
		return foeIdle
	case v <= walkTop:
		return foeWalk
	}
	return foeRun
}

// foePlaying returns the clip and the time to show for an enemy.
func (e *Enemy) foePlaying(s *SpriteSet) (string, float64) {
	if e.ejected || e.airborne || e.thrown || e.stun > 0 || e.bound > 0 || e.pulled > 0 {
		return foeHit, 0.16 // knocked about: a held hit pose
	}
	gun := e.Kind == Ranged || (e.Kind == Elite && e.el.key == "gunner")
	if clip, t, ok := e.attackClip(s); ok {
		return clip, t
	}
	if e.hitAge < 0.3 {
		return foeHit, e.hitAge
	}
	return e.moveClip(gun), e.animT
}

// attackClip is the clip for the wind-up and strike of an enemy's attack.
func (e *Enemy) attackClip(s *SpriteSet) (string, float64, bool) {
	if e.Kind == Elite {
		return e.eliteClip(s)
	}
	switch e.Kind {
	case Melee:
		ct := s.contactT(foePunch)
		switch e.state {
		case stWindup:
			p := 1 - e.timer/math.Max(bal.Enemies.Common.MinWindup, bal.Enemies.Melee.Windup)
			return foePunch, p * ct, true
		case stStrike:
			return foePunch, ct + (bal.Enemies.Melee.StrikeTime - e.timer), true
		}
	case Ranged:
		if e.fireVis > 0 {
			return foeGunShot, 0.1 - e.fireVis, true
		}
		if e.state == stWindup {
			return foeGunIdle, e.animT, true
		}
	case Bomber:
		if e.state == stWindup {
			p := 1 - e.timer/math.Max(bal.Enemies.Common.MinWindup, bal.Enemies.Bomber.Windup)
			return foeCast, p * s.contactT(foeCast), true
		}
		if e.fireVis > 0 {
			return foeCastHold, 0.15 - e.fireVis, true
		}
	case Beamer:
		if e.state != stChase {
			return foeCastHold, 0.2, true
		}
	}
	return "", 0, false
}

func (e *Enemy) eliteClip(s *SpriteSet) (string, float64, bool) {
	el := e.el
	p := el.progress()
	switch el.phase {
	case epWindup:
		switch el.move {
		case mvSlash, mvDodgeAttack:
			return foeSlash, p * s.contactT(foeSlash), true
		case mvGun:
			return foeGunIdle, e.animT, true
		case mvMissiles:
			return foeCast, p * s.contactT(foeCast), true
		}
	case epAct:
		switch el.move {
		case mvSlash, mvDodgeAttack:
			return foeSlash, s.contactT(foeSlash) + p*el.total, true
		case mvGun:
			if e.fireVis > 0 {
				return foeGunShot, 0.1 - e.fireVis, true
			}
			return foeGunIdle, e.animT, true
		case mvMissiles:
			return foeCastHold, math.Min(0.3, p*el.total), true
		}
	case epFollow:
		return foeSlash, p * s.contactT(foeSlash), true
	case epDash:
		return foeRun, e.animT, true
	}
	return "", 0, false
}

// foeTint colours the red model a little differently for each kind, so they
// read apart at a glance, and carries the white pulse and hit flash.
func foeTint(e *Enemy) [4]float32 {
	t := [4]float32{1.15, 1, 1, 1} // melee: the plain red
	switch e.Kind {
	case Ranged:
		t = [4]float32{1.05, 0.75, 1.5, 1}
	case Bomber:
		t = [4]float32{1.3, 1.6, 0.55, 1}
	case Beamer:
		t = [4]float32{0.85, 1.25, 1.7, 1}
	case Elite:
		switch e.el.key {
		case "rocketeer":
			t = [4]float32{1.3, 1.5, 0.5, 1}
		case "gunner":
			t = [4]float32{0.7, 1.0, 1.9, 1}
		default: // duelist
			t = [4]float32{1.1, 0.8, 0.5, 1}
		}
	}
	if e.tell > 0 {
		k := float32(e.tell/0.12) * 1.3
		t[0], t[1], t[2] = t[0]+k, t[1]+k, t[2]+k
	}
	if e.flash > 0 {
		t = [4]float32{2.5, 2.5, 2.5, 1}
	}
	return t
}

// foeSprite draws an enemy as a sprite. It returns false when there are no enemy
// sprites (yet), so the caller draws the procedural figure instead.
func (pn *painter) foeSprite(e *Enemy, pos, facing Vec3) bool {
	s := foes
	if s == nil {
		return false
	}
	clip, t := e.foePlaying(s)
	if !s.has(clip) {
		return false
	}
	x, y, sc := pn.cam.project(pos)
	d := spriteDraw{clip: clip, t: t, facing: facing, x: x, y: y, k: s.scaleFor(e.Height * sc), squash: 1, tint: foeTint(e)}
	if pn.frozen { // time is stopped: the world is drained of colour
		d.tint[0], d.tint[1], d.tint[2] = d.tint[0]*0.5, d.tint[1]*0.6, d.tint[2]*0.75
	}
	return s.draw(pn.dst, d)
}
