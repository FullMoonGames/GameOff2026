package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

func eliteColors(key string) (body, trim color.RGBA) {
	switch key {
	case "rocketeer":
		return colPeach, colRed
	case "gunner":
		return colBlue, colTeal
	case "boss":
		return colMauve, colRed
	}
	return colRed, colYellow // duelist
}

// keyGlyph draws the key icon at screen position x, y (the middle of its bow).
func keyGlyph(dst *ebiten.Image, x, y, s float32, c color.RGBA) {
	vector.StrokeCircle(dst, x, y, 5*s, 2*s, c, true)
	vector.StrokeLine(dst, x+5*s, y, x+17*s, y, 2.5*s, c, true)
	vector.StrokeLine(dst, x+13*s, y, x+13*s, y+5*s, 2.5*s, c, true)
	vector.StrokeLine(dst, x+17*s, y, x+17*s, y+4*s, 2.5*s, c, true)
}

// elite draws a key-holding elite: a bigger body, a weapon that shows which kind
// it is, and poses that make every phase of a move readable.
func (pn *painter) elite(e *Enemy) {
	el, h := e.el, pn.player
	body, trim := eliteColors(el.key)
	pos := e.drawPos()
	toHero := h.Pos.Sub(e.Pos).FlatNorm()
	if toHero == (Vec3{}) {
		toHero = Vec3{Y: 1}
	}
	if e.surf != SurfNone && e.phaseT >= 0.5 {
		pn.flatFigure(e.surf, pos, toHero, e.Height, mix(body, colWhite, 0.25), 0.9, e.Walk)
		return
	}
	if e.ejected {
		c := e.Center()
		tail := c.Sub(e.Vel.Norm().Scale(110))
		pn.line(tail, c, 16, alpha(pn.drain(body), 0.35))
		pn.line(tail, c, 7, alpha(colWhite, 0.5))
	}
	pn.eliteMarks(e)
	pn.shadow(pos, e.Radius*(1-min(0.4, pos.Z/400)))

	dir := e.atkDir
	if dir == (Vec3{}) {
		dir = toHero
	}
	side := Vec3{-dir.Y, dir.X, 0}
	p := el.progress()
	var a, b limb
	lean, squash := 0.0, 1.0
	gun := false
	var bladeTip *Vec3 // where the sword points, relative to the sword hand
	shoulder := pos.Add(Vec3{0, 0, e.Height * 0.8})

	raise := func(k float64) { // sword up and back, ready to fall
		a = lb(Vec3{-dir.X * 24 * k, -dir.Y * 24 * k, 52 * k})
		b = lb(dir.Scale(10 * k))
		lean = -dir.X * 18 * k
		squash = 1 + 0.12*k
		t := Vec3{-dir.X * 10, -dir.Y * 10, 50}
		bladeTip = &t
	}
	aimAt := func(k float64) {
		gun = true
		aim := el.aim.Sub(shoulder).Norm()
		a = lb(aim.Scale(8 + 22*k))
		b = lb(aim.Scale(6 + 12*k))
		mx, my, ms := pn.cam.project(shoulder.Add(aim.Scale(46)))
		cc := colYellow
		if el.locked || (el.cfg.Gun != nil && el.timer <= el.cfg.Gun.AimLock) {
			cc = colWhite
		}
		vector.FillCircle(pn.dst, mx, my, float32((3+8*k)*ms), alpha(cc, 0.35+0.65*k), true)
	}
	crouch := func(k float64) {
		squash = 1 + 0.3*k
		a = lb(Vec3{-dir.X * 18 * k, -dir.Y * 18 * k, -8})
		b = lb(Vec3{-dir.X * 14 * k, -dir.Y * 14 * k, -10})
		lean = -dir.X * 12 * k
	}

	switch el.phase {
	case epChase:
		switch el.key {
		case "duelist", "boss":
			a = lb(Vec3{dir.X * 12, dir.Y * 12, -4})
			t := Vec3{dir.X * 16, dir.Y * 16, 44}
			bladeTip = &t
		default:
			a = lb(Vec3{dir.X * 14, dir.Y * 14, -14})
			gun = el.key == "gunner"
		}
	case epWindup:
		switch el.move {
		case mvSlash:
			raise(p)
		case mvDodgeAttack:
			crouch(p)
			t := Vec3{-dir.X * 52, -dir.Y * 52, 8}
			bladeTip = &t
		case mvGun:
			aimAt(p)
		case mvHole, mvPush, mvNullify, mvUlt:
			// An arm comes up and the power gathers (the glow is drawn by bossWindupFX).
			a = lb(Vec3{dir.X * 14, dir.Y * 14, 34 * p})
			b = lb(Vec3{-dir.X * 8, -dir.Y * 8, 10 * p})
			lean = -dir.X * 5 * p
		case mvMissiles:
			a = lb(Vec3{dir.X * 10, dir.Y * 10, 30 * p})
			b = lb(Vec3{dir.X * 8, dir.Y * 8, 20 * p})
			lean = -dir.X * 6 * p
			mx, my, ms := pn.cam.project(shoulder.Add(side.Scale(e.Radius * 0.7)).Add(dir.Scale(42)).Add(Vec3{0, 0, 14}))
			vector.FillCircle(pn.dst, mx, my, float32((4+12*p)*ms), alpha(colPeach, 0.3+0.7*p), true)
		}
	case epAct:
		switch el.move {
		case mvSlash, mvDodgeAttack:
			a = lb(Vec3{dir.X * 62, dir.Y * 62, 4})
			b = lb(Vec3{-dir.X * 14, -dir.Y * 14, -8})
			lean = dir.X * 12
			t := Vec3{dir.X * 56, dir.Y * 56, 6}
			bladeTip = &t
			pn.line(shoulder.Add(Vec3{-dir.X * 20, -dir.Y * 20, 30}), shoulder.Add(Vec3{dir.X * 70, dir.Y * 70, 0}), 7, alpha(pn.drain(trim), 0.55))
		case mvGun:
			aim := el.aim.Sub(shoulder).Norm()
			a, b, gun = lb(aim.Scale(8)), lb(aim.Scale(6)), true
			if e.fireVis > 0 {
				mx, my, ms := pn.cam.project(shoulder.Add(aim.Scale(46)))
				vector.FillCircle(pn.dst, mx, my, float32(10*ms*e.fireVis/0.1), alpha(colYellow, e.fireVis/0.1), true)
			}
		case mvMissiles:
			a = lb(Vec3{dir.X * 10, dir.Y * 10, 30})
			b = lb(Vec3{dir.X * 8, dir.Y * 8, 20})
			if e.fireVis > 0 {
				mx, my, ms := pn.cam.project(e.shoulder().Add(dir.Scale(34)))
				vector.FillCircle(pn.dst, mx, my, float32(12*ms*e.fireVis/0.1), alpha(colPeach, e.fireVis/0.1), true)
			}
		}
	case epRecover:
		squash = 1.05
		a = lb(Vec3{dir.X * 8, dir.Y * 8, -20})
		b = lb(Vec3{0, 0, -16})
	case epDodge:
		lean, squash = side.X*16, 0.92
		a = lb(Vec3{-dir.X * 10, -dir.Y * 10, -10})
	case epBlock:
		a = lb(Vec3{dir.X * 18, dir.Y * 18, 14})
		b = lb(Vec3{dir.X * 18, dir.Y * 18, 26})
		squash = 1.05
	case epDash:
		lean, squash = dir.X*28, 0.85
		a = lb(Vec3{dir.X * 40, dir.Y * 40, -4})
		t := Vec3{dir.X * 50, dir.Y * 50, 0}
		bladeTip = &t
		c := e.Center()
		pn.line(c.Sub(dir.Scale(120)), c, 18, alpha(pn.drain(body), 0.3))
		pn.line(c.Sub(dir.Scale(90)), c, 6, alpha(colWhite, 0.5))
	case epFollow:
		raise(p)
	case epJumpWind:
		crouch(p)
		squash = 1 + 0.34*p
	case epAir:
		squash = 0.92
		a = lb(Vec3{0, 0, 60})
		b = lb(Vec3{dir.X * 6, dir.Y * 6, 56})
		if el.key == "duelist" {
			t := Vec3{0, 0, 52}
			bladeTip = &t
		}
	case epJumpRecover:
		k := 1 - min(1, el.landT/0.3)
		squash = 1.05 + 0.25*k
		a = lb(Vec3{dir.X * 10, dir.Y * 10, -22})
		b = lb(Vec3{0, 0, -20})
	}
	if e.tell > 0 {
		body = mix(body, colWhite, e.tell/0.12*0.7)
	}
	if el.immune > 0 { // untouchable: it flickers
		body = mix(body, colWhite, 0.45+0.35*math.Sin(e.Walk*5))
	}
	sprite := pn.bossSprite(e, pos, toHero) || pn.foeSprite(e, pos, toHero)
	if !sprite {
		pn.figure(figureSpec{pos: pos, height: e.Height, facing: toHero, walk: e.Walk, body: body, trim: trim,
			squash: squash, flash: e.flash, lean: lean, handA: a, handB: b, gun: gun})
	}

	// Weapons (the model has no sword in hand, so the blade is only drawn on the procedural figure).
	if bladeTip != nil && a.set && !sprite {
		from := shoulder.Add(a.off)
		to := from.Add(*bladeTip)
		pn.line(from, to, 6, alpha(pn.drain(colWhite), 0.9))
		pn.line(from, to, 3, pn.drain(trim))
	}
	if el.key == "rocketeer" {
		base := shoulder.Add(side.Scale(e.Radius * 0.7)).Add(Vec3{0, 0, 6})
		tip := base.Add(dir.Scale(36)).Add(Vec3{0, 0, 12})
		pn.line(base.Sub(dir.Scale(8)), tip, 12, pn.drain(colSurface))
		pn.line(base.Sub(dir.Scale(8)), tip, 6, pn.drain(trim))
	}
	if el.blocking() {
		c := pos.Add(dir.Scale(e.Radius + 16))
		sp := side.Scale(30)
		z0, z1 := 10.0, e.Height*0.92
		pn.poly(alpha(colSky, 0.30), c.Sub(sp).Add(Vec3{0, 0, z0}), c.Add(sp).Add(Vec3{0, 0, z0}), c.Add(sp).Add(Vec3{0, 0, z1}), c.Sub(sp).Add(Vec3{0, 0, z1}))
		pn.line(c.Sub(sp).Add(Vec3{0, 0, z1}), c.Add(sp).Add(Vec3{0, 0, z1}), 3, alpha(colSky, 0.9))
		pn.line(c.Sub(sp).Add(Vec3{0, 0, z0}), c.Add(sp).Add(Vec3{0, 0, z0}), 3, alpha(colSky, 0.9))
		pn.line(c.Sub(sp).Add(Vec3{0, 0, z0}), c.Sub(sp).Add(Vec3{0, 0, z1}), 3, alpha(colSky, 0.9))
		pn.line(c.Add(sp).Add(Vec3{0, 0, z0}), c.Add(sp).Add(Vec3{0, 0, z1}), 3, alpha(colSky, 0.9))
	}

	x, y, s := pn.cam.project(pos)
	sf := float32(s)
	top := y - float32(e.Height)*sf
	if el.hasKey {
		bob := float32(math.Sin(pn.clock*3)) * float32(bal.Elites.Common.KeyBobHeight) * 0.4
		keyGlyph(pn.dst, x-8*sf, top-40*sf+bob, sf*1.2, colYellow)
	}
	if e.bound > 0 {
		for i := range 4 {
			yy := y - float32(10+i*16)*sf
			vector.StrokeLine(pn.dst, x-14*sf, yy, x+14*sf, yy+5*sf, 3*sf, alpha(colWhite, 0.9), true)
		}
	}
	if e.stun > 0 && !e.airborne && !e.ejected {
		for i := range 3 {
			a := e.stun*8 + float64(i)*2.1
			vector.FillCircle(pn.dst, x+float32(math.Cos(a))*16*sf, top-8*sf+float32(math.Sin(a))*4*sf, 2.5*sf, colYellow, true)
		}
	}
	bw := float32(64) * sf
	vector.FillRect(pn.dst, x-bw/2, top-20*sf, bw, 5*sf, alpha(colBase, 0.85), false)
	vector.FillRect(pn.dst, x-bw/2, top-20*sf, bw*float32(max(0, e.HP)/e.MaxHP), 5*sf, colRed, false)
	vector.StrokeRect(pn.dst, x-bw/2, top-20*sf, bw, 5*sf, 1, alpha(colYellow, 0.8), false)
}

// t is a slowly running clock for animation that has no state of its own.
func (pn *painter) t() float64 { return pn.clock }

// eliteMarks draws the warnings on the floor: where a dash is heading and where a
// jump will land. They are only there while the move can still be reacted to.
func (pn *painter) eliteMarks(e *Enemy) {
	el := e.el
	switch {
	case el.phase == epWindup && el.move == mvDodgeAttack, el.phase == epDash:
		d := el.cfg.DodgeAttack
		to := el.to
		if el.phase == epWindup {
			to = el.to.Sub(el.dir.Scale(e.Radius + pn.player.Radius + d.DashStop))
		}
		from := Vec3{e.Pos.X, e.Pos.Y, 2}
		to.Z = 2
		a := 0.35 + 0.4*el.progress()
		if el.locked {
			a = 0.85
		}
		const n = 9
		for i := range n {
			if i%2 == 0 {
				pn.line(from.Lerp(to, float64(i)/n), from.Lerp(to, float64(i+1)/n), 4, alpha(colRed, a))
			}
		}
		pn.floorCircle(Vec3{to.X, to.Y, 1}, 16, alpha(colRed, 0.25*a))
	case el.phase == epJumpWind || el.phase == epAir:
		j := el.cfg.Jump
		at := Vec3{el.to.X, el.to.Y, 1}
		k := el.progress()
		a := 0.25 + 0.35*k
		if el.locked || el.phase == epAir {
			a = 0.8
		}
		pn.floorCircle(at, j.Radius, alpha(colRed, 0.12+0.12*k))
		const n = 36
		for i := range n {
			t0, t1 := float64(i)/n*2*math.Pi, float64(i+1)/n*2*math.Pi
			pn.line(Vec3{at.X + math.Cos(t0)*j.Radius, at.Y + math.Sin(t0)*j.Radius, 1}, Vec3{at.X + math.Cos(t1)*j.Radius, at.Y + math.Sin(t1)*j.Radius, 1}, 3, alpha(colRed, a))
		}
		pn.floorCircle(at, j.Radius*k, alpha(colRed, 0.2))
	}
}

// missile draws a rocket with a flame: a dark body that points along its flight,
// a bright nose, and a trail of fire. Missiles are not red like bullets, so they
// read as a different threat.
func (pn *painter) missile(p *Projectile, c color.RGBA) {
	c = pn.drain(c)
	if p.Kind == ProjMissile && !p.FromHero {
		c = pn.drain(colPeach)
	}
	if p.Pos.Z > 4 {
		pn.shadow(p.Pos, 8)
	}
	dir := p.Vel.Norm()
	nose := p.Pos.Add(dir.Scale(11))
	tail := p.Pos.Sub(dir.Scale(11))
	flame := tail.Sub(dir.Scale(14 + 8*math.Sin(p.spin*3)))
	pn.line(tail.Sub(dir.Scale(46)), tail, 10, alpha(colPeach, 0.18))
	pn.line(flame, tail, 8, alpha(colYellow, 0.9))
	pn.line(flame.Add(dir.Scale(6)), tail, 4, alpha(colWhite, 0.9))
	pn.line(tail, nose, 9, pn.drain(colSurface))
	pn.line(tail, nose, 5, c)
	x, y, s := pn.cam.project(nose)
	vector.FillCircle(pn.dst, x, y, float32(3.5*s), colWhite, true)
}

// door draws the exit in the back wall: barred and red while it is locked, a
// green opening once the key is held and the room is empty.
func (pn *painter) door(w *World) {
	r := bal.Rooms
	x0, x1 := DoorX()-r.DoorHalfWidth, DoorX()+r.DoorHalfWidth
	const top = 150.0
	V := func(x, z float64) Vec3 { return Vec3{x, 0, z} }
	open := w.DoorOpen()
	frame := pn.drain(colGrid)
	if open {
		pn.poly(alpha(colGreen, 0.35+0.15*math.Sin(w.T*5)), V(x0, 0), V(x1, 0), V(x1, top), V(x0, top))
		frame = colGreen
	} else {
		pn.poly(alpha(colBase, 0.9), V(x0, 0), V(x1, 0), V(x1, top), V(x0, top))
		for i := 1; i < 6; i++ {
			x := x0 + (x1-x0)*float64(i)/6
			pn.line(V(x, 0), V(x, top), 4, alpha(colRed, 0.75))
		}
		pn.line(V(x0, top*0.5), V(x1, top*0.5), 4, alpha(colRed, 0.75))
	}
	pn.line(V(x0, 0), V(x0, top), 5, frame)
	pn.line(V(x1, 0), V(x1, top), 5, frame)
	pn.line(V(x0, top), V(x1, top), 5, frame)
	// A padlock over the bars, or an arrow once it is open.
	cx, cy, s := pn.cam.project(V(DoorX(), top+22))
	sf := float32(s)
	if open {
		vector.StrokeLine(pn.dst, cx, cy+10*sf, cx, cy-6*sf, 3*sf, colGreen, true)
		vector.StrokeLine(pn.dst, cx-8*sf, cy+0*sf, cx, cy-8*sf, 3*sf, colGreen, true)
		vector.StrokeLine(pn.dst, cx+8*sf, cy+0*sf, cx, cy-8*sf, 3*sf, colGreen, true)
		return
	}
	col := colRed
	if w.HasKey {
		col = colYellow
	}
	vector.FillRect(pn.dst, cx-8*sf, cy-2*sf, 16*sf, 12*sf, col, false)
	vector.StrokeCircle(pn.dst, cx, cy-3*sf, 5*sf, 2.5*sf, col, true)
}

// key draws the dropped key floating over the floor.
func (pn *painter) key(k *Key) {
	bob := math.Sin(k.Age*4) * bal.Elites.Common.KeyBobHeight * 0.5
	pn.shadow(Vec3{k.Pos.X, k.Pos.Y, 0}, 12)
	at := Vec3{k.Pos.X, k.Pos.Y, 34 + bob}
	x, y, s := pn.cam.project(at)
	sf := float32(s)
	vector.FillCircle(pn.dst, x, y, 22*sf, alpha(colYellow, 0.16+0.08*math.Sin(k.Age*6)), true)
	keyGlyph(pn.dst, x-8*sf, y, sf*1.6, colYellow)
}
