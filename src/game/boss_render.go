package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2/vector"
)

// bossSprite draws the boss from his own sprite set. It returns false when there
// is none (yet), so the caller falls back to the red humanoid or the figure.
func (pn *painter) bossSprite(e *Enemy, pos, facing Vec3) bool {
	if !e.isBoss() || bosses == nil {
		return false
	}
	clip, t, ok := e.bossPlaying(bosses)
	if !ok || !bosses.has(clip) {
		return false
	}
	x, y, sc := pn.cam.project(pos)
	d := spriteDraw{clip: clip, t: t, facing: facing, x: x, y: y, k: bosses.scaleFor(e.Height * sc), squash: 1, tint: bossTint(e)}
	if pn.frozen {
		d.tint[0], d.tint[1], d.tint[2] = d.tint[0]*0.5, d.tint[1]*0.6, d.tint[2]*0.75
	}
	return bosses.draw(pn.dst, d)
}

func bossTint(e *Enemy) [4]float32 {
	t := [4]float32{1.15, 1.15, 1.2, 1}
	if e.tell > 0 {
		k := float32(e.tell/0.12) * 1.3
		t[0], t[1], t[2] = t[0]+k, t[1]+k, t[2]+k
	}
	if e.flash > 0 {
		t = [4]float32{2.5, 2.5, 2.5, 1}
	}
	return t
}

// floorRing draws a circle on the floor.
func (pn *painter) floorRing(c Vec3, r float64, width float32, col color.RGBA) {
	const n = 48
	for i := range n {
		a0, a1 := float64(i)/n*2*math.Pi, float64(i+1)/n*2*math.Pi
		pn.line(c.Add(Vec3{math.Cos(a0) * r, math.Sin(a0) * r, 0}), c.Add(Vec3{math.Cos(a1) * r, math.Sin(a1) * r, 0}), width,
			col)
	}
}

// bossFX draws the boss's powers in play: his hole, his pulse, the ring around
// his ultimate and its copies, and the mark on a hero whose powers are off.
func (pn *painter) bossFX(w *World) {
	h := w.Hero
	if bh := w.BossHole; bh != nil {
		pn.gravity(&bh.GravBall)
		if bh.open() {
			// A red edge marks it as his, against the hero's own holes.
			fade := byte(160 * min(1, bh.Life/0.5))
			pn.floorRing(Vec3{bh.Pos.X, bh.Pos.Y, 1}, bal.Powers.Gravity.Radius*bh.ramp(), 3, color.RGBA{colRed.R, colRed.G, colRed.B, fade})
		}
	}
	if p := w.BossPulse; p != nil {
		k := 1 - p.R/bal.Boss.Nullify.RingRadius
		a := byte(255 * max(0.15, k))
		pn.floorRing(Vec3{p.Pos.X, p.Pos.Y, 1}, p.R, 6, color.RGBA{colRed.R, colRed.G, colRed.B, a})
		pn.floorRing(Vec3{p.Pos.X, p.Pos.Y, 1}, p.R-10, 2, color.RGBA{255, 255, 255, a})
	}
	if u := w.BossUlt; u != nil {
		boss := w.Boss()
		switch u.phase {
		case ultWindup:
			if boss != nil {
				// A ring closing in on him: when it is gone, time stops.
				k := min(1, u.age/bal.Boss.Ult.Windup)
				at := Vec3{boss.Pos.X, boss.Pos.Y, 1}
				pn.floorRing(at, 40+420*(1-k), 4, color.RGBA{255, 255, 255, 230})
				pn.floorRing(at, 40+420*(1-k)*0.6, 2, color.RGBA{137, 220, 235, 200})
				vector.FillRect(pn.dst, 0, 0, ScreenW, ScreenH, alpha(colWhite, 0.10*k), false)
			}
		case ultStrike:
			k := u.age / bal.Boss.Ult.StrikeTime
			vector.FillRect(pn.dst, 0, 0, ScreenW, ScreenH, alpha(colWhite, 0.18*(1-k)), false)
			for _, at := range u.clones {
				d := h.Pos.Sub(at).FlatNorm()
				reach := 0.0
				if u.age >= bal.Boss.Ult.ImpactAt {
					reach = 62
				}
				if reach == 0 {
					reach = 8 * (u.age / bal.Boss.Ult.ImpactAt)
				}
				pn.shadow(at, 18)
				pn.figure(figureSpec{pos: at, height: 94, facing: d, body: colWhite, trim: colMauve,
					handA: lb(d.Scale(reach).Add(Vec3{0, 0, 4})), handB: lb(d.Scale(-10))})
			}
		}
	}
	if h.nullT > 0 && !h.Phased {
		// His pulse sits on the hero: a broken red ring at his feet.
		x, y, s := pn.cam.project(h.Pos)
		sf := float32(s)
		for i := range 8 {
			a := float64(i)/8*2*math.Pi + pn.clock*1.5
			vector.StrokeLine(pn.dst, x+float32(math.Cos(a))*24*sf, y+float32(math.Sin(a))*8*sf,
				x+float32(math.Cos(a+0.5))*24*sf, y+float32(math.Sin(a+0.5))*8*sf, 3, alpha(colRed, 0.9), true)
		}
	}
}

// The boss's sprite clips (the Cyberpunk Game Kit's Character, D-060).
const (
	bossIdle    = "Idle_Sword"
	bossWalk    = "Walk"
	bossRun     = "Run"
	bossSlash   = "Sword_Slash"
	bossGunIdle = "Idle_Gun_Pointing"
	bossGunShot = "Gun_Shoot"
	bossRoll    = "Roll"
	bossCast    = "Interact" // an arm comes out: every power and the missile launch
	bossHit     = "HitRecieve"
)

// bossPlaying returns the clip and the time to show for the boss, from his state.
func (e *Enemy) bossPlaying(s *SpriteSet) (string, float64, bool) {
	el := e.el
	if e.ejected || e.airborne || e.thrown || e.stun > 0 || e.bound > 0 || e.pulled > 0 {
		return bossHit, 0.1, true
	}
	p := el.progress()
	hold := 0.5 * s.clipLen(bossCast) // the arm out, held
	switch el.phase {
	case epWindup:
		switch el.move {
		case mvSlash:
			return bossSlash, p * s.contactT(bossSlash), true
		case mvGun:
			return bossGunIdle, e.animT, true
		default: // missiles, and every power
			return bossCast, p * hold, true
		}
	case epAct:
		switch el.move {
		case mvSlash, mvGap:
			return bossSlash, s.contactT(bossSlash) + p*el.total, true
		case mvGun:
			if e.fireVis > 0 {
				return bossGunShot, 0.1 - e.fireVis, true
			}
			return bossGunIdle, e.animT, true
		default:
			return bossCast, hold, true
		}
	case epRecover:
		if el.move == mvSlash || el.move == mvGap {
			// The blade carries through and comes back up while he is open.
			from := s.contactT(bossSlash) + el.cfg.Slash.StrikeTime
			return bossSlash, from + p*max(0, s.clipLen(bossSlash)-from), true
		}
	case epFollow:
		return bossSlash, p * s.contactT(bossSlash), true
	case epDash:
		return bossRoll, p * s.clipLen(bossRoll), true
	case epDodge:
		return bossRoll, p * s.clipLen(bossRoll), true
	}
	if e.hitAge < 0.25 {
		return bossHit, e.hitAge, true
	}
	switch v := math.Hypot(e.Vel.X, e.Vel.Y); {
	case v < idleSpeed:
		return bossIdle, e.animT, true
	case v <= walkTop:
		return bossWalk, e.animT, true
	}
	return bossRun, e.animT, true
}
