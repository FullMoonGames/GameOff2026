package game

import (
	"image/color"
	"math"
	"math/rand/v2"
	"sort"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// The 2.5D view: the room is a real 3D box (X across, Y deep, Z up) pushed
// through a cheap perspective so the back wall is narrower than the front
// edge, and screen-Y mixes depth and height.
const backY = 270.0

func persp(y float64) float64 { return 0.75 + 0.4*y/RoomD }

type camera struct{ ox, oy float64 }

func (c *camera) project(p Vec3) (x, y float32, s float64) {
	s = persp(p.Y)
	x = float32(ScreenW/2 + (p.X-RoomW/2)*s + c.ox)
	y = float32(backY + p.Y*0.8 - p.Z*s + c.oy)
	return
}

type painter struct {
	dst    *ebiten.Image
	cam    *camera
	player *Hero // enemies face and aim at the hero
	frozen bool  // time shift: world is drawn drained of colour
	clock  float64
}

func alpha(c color.RGBA, a float64) color.RGBA {
	a = max(0, min(1, a))
	return color.RGBA{uint8(float64(c.R) * a), uint8(float64(c.G) * a), uint8(float64(c.B) * a), uint8(float64(c.A) * a)}
}

func mix(a, b color.RGBA, t float64) color.RGBA {
	t = max(0, min(1, t))
	l := func(x, y uint8) uint8 { return uint8(float64(x) + (float64(y)-float64(x))*t) }
	return color.RGBA{l(a.R, b.R), l(a.G, b.G), l(a.B, b.B), l(a.A, b.A)}
}

func (pn *painter) drain(c color.RGBA) color.RGBA {
	if pn.frozen {
		return mix(c, color.RGBA{150, 140, 190, 255}, 0.55)
	}
	return c
}

func (pn *painter) poly(c color.RGBA, ps ...Vec3) {
	if len(ps) < 3 {
		return
	}
	var path vector.Path
	for i, p := range ps {
		x, y, _ := pn.cam.project(p)
		if i == 0 {
			path.MoveTo(x, y)
		} else {
			path.LineTo(x, y)
		}
	}
	path.Close()
	var cs ebiten.ColorScale
	cs.ScaleWithColor(c)
	vector.FillPath(pn.dst, &path, &vector.FillOptions{}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: cs})
}

func (pn *painter) line(a, b Vec3, width float32, c color.RGBA) {
	x0, y0, _ := pn.cam.project(a)
	x1, y1, _ := pn.cam.project(b)
	vector.StrokeLine(pn.dst, x0, y0, x1, y1, width, c, true)
}

func (pn *painter) floorCircle(c Vec3, r float64, col color.RGBA) {
	const n = 28
	ps := make([]Vec3, n)
	for i := range ps {
		a := float64(i) / n * 2 * math.Pi
		ps[i] = Vec3{c.X + math.Cos(a)*r, c.Y + math.Sin(a)*r, c.Z}
	}
	pn.poly(col, ps...)
}

func (pn *painter) shadow(p Vec3, r float64) {
	a := max(0.12, 0.5-p.Z/350)
	pn.floorCircle(Vec3{p.X, p.Y, 0}, r, alpha(color.RGBA{0, 0, 0, 255}, a))
}

func (w *World) newPainter(dst *ebiten.Image) *painter {
	cam := &camera{}
	if w.shake > 0 {
		cam.ox = (rand.Float64()*2 - 1) * w.shake
		cam.oy = (rand.Float64()*2 - 1) * w.shake
	}
	return &painter{dst: dst, cam: cam, player: w.Hero, frozen: w.TimeStop > 0, clock: w.T}
}

// DrawBackdrop draws just the empty room with a slow sway, for the menus.
func (w *World) DrawBackdrop(dst *ebiten.Image, t float64) {
	pn := w.newPainter(dst)
	pn.cam.ox = math.Sin(t*0.4) * 14
	pn.cam.oy = math.Cos(t*0.3) * 6
	dst.Fill(colBase)
	pn.room(w)
	vector.FillRect(dst, 0, 0, ScreenW, ScreenH, alpha(colBase, 0.55), false)
}

func (w *World) Draw(dst *ebiten.Image) {
	ensureSprites()
	sprites.pump(80)
	foes.pump(80)
	drones.pump(80)
	bosses.pump(80)
	pn := w.newPainter(dst)
	dst.Fill(colBase)
	pn.room(w)
	pn.shiftCone(w)
	pn.blitzThreads(w)

	type item struct {
		y  float64
		fn func()
	}
	var items []item
	add := func(y float64, fn func()) { items = append(items, item{y, fn}) }

	h := w.Hero
	if w.Blitz == nil {
		add(h.drawPos().Y, func() { pn.hero(h) })
	} else {
		// During the 4D shift the hero is not in the room; his copies are.
		for i, c := range w.Blitz.clones {
			add(c.at.Y, func() { pn.blitzClone(w.Blitz, i, c) })
		}
	}
	for _, e := range w.Enemies {
		add(e.drawPos().Y, func() { pn.enemy(e) })
	}
	for _, p := range w.Projs {
		add(p.Pos.Y, func() { pn.projectile(p) })
	}
	if s := w.Shield; s != nil {
		add(s.Pos.Y+10, func() { pn.shield(s) })
	}
	if g := w.Grav; g != nil {
		add(g.Pos.Y, func() { pn.gravity(g) })
	}
	if k := w.Key; k != nil {
		add(k.Pos.Y, func() { pn.key(k) })
	}
	for _, p := range w.Parts {
		add(p.Pos.Y, func() { pn.particle(p) })
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].y < items[j].y })
	for _, it := range items {
		it.fn()
	}
	pn.beams(w)
	pn.bossFX(w)

	pn.effects(w)
	w.drawHUD(dst, pn)
}

func (pn *painter) room(w *World) {
	h := w.Hero
	wall, side, floor := pn.drain(colWall), pn.drain(colSide), pn.drain(colFloor)
	grid := pn.drain(colGrid)
	V := func(x, y, z float64) Vec3 { return Vec3{x, y, z} }

	pn.poly(wall, V(0, 0, 0), V(RoomW, 0, 0), V(RoomW, 0, RoomH), V(0, 0, RoomH))
	pn.poly(side, V(0, 0, 0), V(0, RoomD, 0), V(0, RoomD, RoomH), V(0, 0, RoomH))
	pn.poly(side, V(RoomW, 0, 0), V(RoomW, RoomD, 0), V(RoomW, RoomD, RoomH), V(RoomW, 0, RoomH))
	pn.poly(floor, V(0, 0, 0), V(RoomW, 0, 0), V(RoomW, RoomD, 0), V(0, RoomD, 0))

	// Bright windows, lit floor and wall details (render_room.go).
	th := themeFor(w.Room)
	if w.Boss() != nil {
		th = bossTheme // his room has its own colours
	}
	pn.roomFloor(th)
	pn.roomWindows(th)
	pn.roomDetail(th)

	for x := 0.0; x <= RoomW; x += 100 {
		pn.line(V(x, 0, 0), V(x, RoomD, 0), 1, alpha(grid, 0.55))
	}
	for y := 0.0; y <= RoomD; y += 70 {
		pn.line(V(0, y, 0), V(RoomW, y, 0), 1, alpha(grid, 0.55))
	}
	for x := 125.0; x < RoomW; x += 125 {
		pn.line(V(x, 0, 0), V(x, 0, RoomH), 1, alpha(grid, 0.45))
	}
	for y := 70.0; y < RoomD; y += 70 {
		pn.line(V(0, y, 0), V(0, y, RoomH), 1, alpha(grid, 0.3))
		pn.line(V(RoomW, y, 0), V(RoomW, y, RoomH), 1, alpha(grid, 0.3))
	}

	// Ceiling: just its edges.
	corners := []Vec3{V(0, 0, RoomH), V(RoomW, 0, RoomH), V(RoomW, RoomD, RoomH), V(0, RoomD, RoomH)}
	for i := range corners {
		pn.line(corners[i], corners[(i+1)%4], 3, alpha(grid, 0.35))
	}

	pn.door(w)

	// Dimension shift lights up whichever surface a body is sinking into.
	if h.PhaseT > 0 && h.Surf != SurfNone {
		pn.surfaceGlow(h.Surf, h.PhaseT, colSky)
	}
	for _, e := range w.Enemies {
		if e.inWall() {
			pn.surfaceGlow(e.surf, 0.7*e.phaseT, colPeach)
		}
	}
}

func (pn *painter) surfaceGlow(s Surface, t float64, c color.RGBA) {
	q := s.corners()
	pn.poly(alpha(c, 0.10*t), q[0], q[1], q[2], q[3])
	const n = 10
	for i := 0; i <= n; i++ {
		f := float64(i) / n
		pn.line(q[0].Lerp(q[1], f), q[3].Lerp(q[2], f), 1, alpha(c, 0.35*t))
		pn.line(q[0].Lerp(q[3], f), q[1].Lerp(q[2], f), 1, alpha(c, 0.35*t))
	}
}

// limb overrides a default hanging arm or leg with a pose.
type limb struct {
	set bool
	off Vec3 // world-space offset from the joint (shoulder or hip)
}

func lb(v Vec3) limb { return limb{true, v} }

type figureSpec struct {
	pos          Vec3
	height       float64
	facing       Vec3
	walk         float64
	body, trim   color.RGBA
	squash       float64
	flash        float64
	scarf        bool
	t            float64
	lean         float64 // screen pixels at scale 1
	handA, handB limb    // arm poses; A is the near arm
	foot         limb    // kicking leg
	gun          bool    // draw a pistol in handA
}

func (pn *painter) figure(f figureSpec) {
	body, trim := pn.drain(f.body), pn.drain(f.trim)
	leg := pn.drain(colSurface)
	skin := pn.drain(colSkin)
	if f.flash > 0 {
		body, trim, leg, skin = colWhite, colWhite, colWhite, colWhite
	}
	x, y, s := pn.cam.project(f.pos)
	sf, sq := float32(s), float32(f.squash)
	hipY := y - float32(f.height*0.42)*sf
	shY := y - float32(f.height*0.80)*sf
	headY := y - float32(f.height*0.94)*sf
	sw := float32(math.Sin(f.walk)) * 6 * sf
	lean := float32(f.lean) * sf
	hipW := f.pos.Add(Vec3{0, 0, f.height * 0.42})
	shW := f.pos.Add(Vec3{0, 0, f.height * 0.80})

	// Legs. One may be swung out as a kick.
	vector.StrokeLine(pn.dst, x-4*sf*sq+lean*0.4, hipY, x-4*sf*sq+sw, y, 6*sf, leg, true)
	fx, fy := x+4*sf*sq-sw, y
	if f.foot.set {
		px, py, _ := pn.cam.project(hipW.Add(f.foot.off))
		fx, fy = px+lean*0.4, py
	}
	vector.StrokeLine(pn.dst, x+4*sf*sq+lean*0.4, hipY, fx, fy, 6*sf, leg, true)
	if f.foot.set {
		vector.FillCircle(pn.dst, fx, fy, 4*sf, trim, true)
	}

	// Torso.
	vector.StrokeLine(pn.dst, x+lean*0.4, hipY, x+lean, shY, 17*sf*sq, body, true)
	vector.StrokeLine(pn.dst, x-6*sf*sq+lean, shY+3*sf, x+6*sf*sq+lean, shY+3*sf, 3*sf, trim, true)
	vector.StrokeLine(pn.dst, x, hipY-2*sf, x+lean*0.4, hipY-2*sf, 17*sf*sq, trim, true)

	// Arms: default is a walking swing, a limb pose replaces it.
	arm := func(side float32, l limb, swing float32) (float32, float32, float32, float32) {
		sx, sy := x+side*8*sf*sq+lean, shY+4*sf
		hx, hy := sx+side*3*sf*sq+swing, sy+22*sf
		if l.set {
			px, py, _ := pn.cam.project(shW.Add(l.off))
			hx, hy = px+lean, py
		}
		vector.StrokeLine(pn.dst, sx, sy, hx, hy, 5*sf, trim, true)
		vector.FillCircle(pn.dst, hx, hy, 3.5*sf, skin, true)
		return sx, sy, hx, hy
	}
	arm(-1, f.handB, -sw*0.8)
	sx, sy, hx, hy := arm(1, f.handA, sw*0.8)
	if f.gun && f.handA.set {
		dx, dy := hx-sx, hy-sy
		if l := float32(math.Hypot(float64(dx), float64(dy))); l > 0 {
			dx, dy = dx/l, dy/l
		}
		vector.StrokeLine(pn.dst, hx, hy, hx+dx*16*sf, hy+dy*16*sf, 4*sf, pn.drain(colBase), true)
		vector.StrokeLine(pn.dst, hx, hy, hx+dx*7*sf, hy+dy*7*sf, 5*sf, pn.drain(colSurface), true)
	}

	// Head; eyes look where the figure faces.
	hs := 9 * sf * (0.5 + 0.5*sq)
	hxp := x + lean*1.2
	vector.FillCircle(pn.dst, hxp, headY, hs, skin, true)
	ex, ey := float32(f.facing.X)*3*sf, float32(f.facing.Y)*2*sf
	vector.FillCircle(pn.dst, hxp+ex-2*sf, headY+ey, 1.4*sf, colBase, true)
	vector.FillCircle(pn.dst, hxp+ex+2*sf, headY+ey, 1.4*sf, colBase, true)

	if f.scarf {
		sx := -float32(f.facing.X) * 14 * sf
		wave := float32(math.Sin(f.t*9)) * 3 * sf
		vector.StrokeLine(pn.dst, x+lean, shY+2*sf, x+lean+sx+wave, shY+8*sf, 4*sf, trim, true)
		vector.StrokeLine(pn.dst, x+lean+sx+wave, shY+8*sf, x+lean+sx*1.7-wave, shY+14*sf, 3*sf, trim, true)
	}
}

// flatFigure draws a body pressed flat into a surface. The silhouette is built
// in the surface's own plane, so it lies correctly on walls, floor or ceiling.
func (pn *painter) flatFigure(s Surface, pos, facing Vec3, h float64, c color.RGBA, a, walk float64) {
	if s == SurfLeft || s == SurfRight {
		pn.flatFigureFaceOn(s, pos, h, c, a, walk)
		return
	}
	o, eu, ev := s.frame(pos, facing, h)
	at := func(u, v float64) Vec3 { return o.Add(eu.Scale(u * h)).Add(ev.Scale(v * h)) }
	sw := math.Sin(walk) * 0.05
	segs := [][2]Vec3{
		{at(0, 0.42), at(0, 0.80)},
		{at(0, 0.42), at(-0.08+sw, 0)},
		{at(0, 0.42), at(0.08-sw, 0)},
		{at(0, 0.78), at(-0.17, 0.52)},
		{at(0, 0.78), at(0.17, 0.52)},
	}
	head := make([]Vec3, 14)
	for i := range head {
		ang := float64(i) / 14 * 2 * math.Pi
		head[i] = at(math.Cos(ang)*0.11, 0.94+math.Sin(ang)*0.11)
	}
	c = pn.drain(c)
	// Soft halo first, bright core on top.
	for _, sg := range segs {
		pn.line(sg[0], sg[1], 11, alpha(c, 0.25*a))
	}
	pn.poly(alpha(c, 0.25*a), head...)
	for i, sg := range segs {
		wd := float32(5)
		if i == 0 {
			wd = 10
		}
		pn.line(sg[0], sg[1], wd, alpha(c, a))
	}
	pn.poly(alpha(c, a), head...)
}

func (pn *painter) heroPose(h *Hero) (a, b, foot limb, lean float64) {
	f := h.Facing
	if h.kickVis > 0 {
		k := math.Sin((1 - h.kickVis/bal.Hero.Kick.Cooldown) * math.Pi)
		reach := 18 + 62*k
		zf := -34 + 38*k
		if h.kickStep == 2 {
			zf += 34 * k
		}
		foot = lb(Vec3{f.X * reach, f.Y * reach, zf})
		a = lb(Vec3{-f.X * 14 * k, -f.Y * 14 * k, -10})
		b = lb(Vec3{f.X * 10 * k, f.Y * 10 * k, -6})
		lean = k * 8 * f.X
	}
	if h.throwVis > 0 {
		k := math.Sin((1 - h.throwVis/throwVisTime) * math.Pi)
		a = lb(h.throwDir.Scale(10 + 40*k))
		lean = 4 * k * f.X
	}
	return
}

func (pn *painter) hero(h *Hero) {
	if h.dashVis > 0 {
		k := min(1, h.dashVis/0.2)
		pn.line(h.dashFrom.Add(Vec3{0, 0, 40}), h.Pos.Add(Vec3{0, 0, 40}), 16*float32(k), alpha(colWhite, 0.18*k))
		pn.line(h.dashFrom.Add(Vec3{0, 0, 40}), h.Pos.Add(Vec3{0, 0, 40}), 5*float32(k), alpha(colSky, 0.6*k))
	}
	w := h.PhaseT
	pos := h.drawPos()
	if w >= 0.5 && h.Surf != SurfNone {
		pn.flatFigure(h.Surf, pos, h.Facing, h.Height, colSky, 0.95, h.Walk)
		// Ripples where the body presses into the surface.
		cx, cy, s := pn.cam.project(h.Surf.center(pos, h.Height))
		for i := range 3 {
			r := float32((20 + float64(i)*14 + math.Mod(h.Walk*2+float64(i)*9, 14)) * s * w)
			vector.StrokeCircle(pn.dst, cx, cy, r, 2, alpha(colSky, 0.5*w/float64(i+1)), true)
		}
		return
	}

	body, trim := mix(colTeal, colSky, w*2), mix(colMauve, colWhite, w*2)
	if h.invuln > 0 && int(h.invuln*30)%2 == 0 {
		body = colWhite
	}
	pn.shadow(pos, h.Radius)
	walk := 0.0
	if h.Moving {
		walk = h.Walk
	}
	if !pn.heroSprite(h, pos, w) {
		a, b, foot, lean := pn.heroPose(h)
		pn.figure(figureSpec{pos: pos, height: h.Height, facing: h.Facing, walk: walk, body: body, trim: trim,
			squash: 1 - 0.7*w, scarf: true, t: h.Walk * 0.2, lean: lean, handA: a, handB: b, foot: foot})
	}

	if h.strikeVis > 0 {
		k := h.strikeVis / 0.25
		pn.line(h.strikeFrom, h.strikeTo, 8*float32(k), alpha(colSky, k))
		pn.line(h.strikeFrom, h.strikeTo, 3, alpha(colWhite, k))
	}
}

func (pn *painter) enemy(e *Enemy) {
	if e.Kind == Elite {
		pn.elite(e)
		return
	}
	body, trim := colRed, colPeach
	switch e.Kind {
	case Ranged:
		body, trim = colMauve, colBlue
	case Bomber:
		body, trim = mix(colPeach, colRed, 0.35), colYellow
	case Beamer:
		body, trim = mix(colRed, colBase, 0.4), colWhite
	}
	h := pn.player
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
		// Streak behind a body fired out of the wall.
		c := e.Center()
		tail := c.Sub(e.Vel.Norm().Scale(110))
		pn.line(tail, c, 14, alpha(pn.drain(body), 0.35))
		pn.line(tail, c, 6, alpha(colWhite, 0.5))
	}
	pn.shadow(pos, e.Radius)

	var a, b limb
	lean, squash := 0.0, 1.0
	gun := false
	atk := e.atkDir
	if atk == (Vec3{}) {
		atk = toHero
	}
	beamAim := Vec3{e.beam.dir.X, e.beam.dir.Y, 0}
	if beamAim == (Vec3{}) {
		beamAim = toHero
	}
	switch e.Kind {
	case Melee:
		switch e.state {
		case stWindup:
			// Cock the fist back and up.
			p := 1 - e.timer/max(bal.Enemies.Common.MinWindup, bal.Enemies.Melee.Windup)
			a = lb(Vec3{-atk.X * 26 * p, -atk.Y * 26 * p, 46 * p})
			b = lb(Vec3{atk.X * 14 * p, atk.Y * 14 * p, 10 * p})
			lean = -atk.X * 18 * p
			squash = 1 + 0.12*p
		case stStrike:
			a = lb(Vec3{atk.X * 62, atk.Y * 62, 4})
			b = lb(Vec3{-atk.X * 14, -atk.Y * 14, -8})
			lean = atk.X * 10
			shW := pos.Add(Vec3{0, 0, e.Height * 0.8})
			pn.line(shW.Add(Vec3{-atk.X * 20, -atk.Y * 20, 24}), shW.Add(Vec3{atk.X * 62, atk.Y * 62, 4}), 6, alpha(pn.drain(trim), 0.55))
		}
	case Bomber:
		switch {
		case e.state == stWindup:
			// The throwing arm goes back and up over the head.
			p := 1 - e.timer/max(bal.Enemies.Common.MinWindup, bal.Enemies.Bomber.Windup)
			a = lb(Vec3{-atk.X * 10 * p, -atk.Y * 10 * p, 50 + 22*p})
			b = lb(Vec3{atk.X * 8 * p, atk.Y * 8 * p, 4})
			lean = -atk.X * 14 * p
		case e.fireVis > 0:
			k := e.fireVis / 0.15
			a = lb(Vec3{atk.X * 52 * (1 - k), atk.Y * 52 * (1 - k), 30 * k})
			lean = atk.X * 12
		}
	case Beamer:
		gun = true
		if e.state != stChase {
			a = lb(beamAim.Scale(30))
			b = lb(beamAim.Scale(18))
		} else {
			a = lb(Vec3{beamAim.X * 12, beamAim.Y * 12, -14})
		}
	case Ranged:
		gun = true
		target := h.Center()
		if e.state == stWindup {
			target = e.aim // locked a moment before firing
		}
		aim := target.Sub(pos.Add(Vec3{0, 0, e.Height * 0.65})).Norm()
		switch {
		case e.state == stWindup:
			// Raise the pistol and two-hand it onto the target.
			p := 1 - e.timer/max(bal.Enemies.Common.MinWindup, bal.Enemies.Ranged.Windup)
			a = lb(aim.Scale(8 + 22*p))
			b = lb(aim.Scale(6 + 12*p))
			// The muzzle charges up and flashes white once the aim is locked.
			mx, my, ms := pn.cam.project(pos.Add(Vec3{0, 0, e.Height * 0.8}).Add(aim.Scale(44)))
			cc := colYellow
			if e.timer <= bal.Enemies.Ranged.AimLock {
				cc = colWhite
			}
			vector.FillCircle(pn.dst, mx, my, float32((3+8*p)*ms), alpha(cc, 0.35+0.65*p), true)
		case e.fireVis > 0:
			a = lb(aim.Scale(6)) // recoil
			b = lb(aim.Scale(4))
			mx, my, ms := pn.cam.project(pos.Add(Vec3{0, 0, e.Height * 0.8}).Add(aim.Scale(44)))
			k := e.fireVis / 0.1
			vector.FillCircle(pn.dst, mx, my, float32(9*ms*k), alpha(colYellow, k), true)
		default:
			a = lb(Vec3{aim.X * 14, aim.Y * 14, -14}) // low ready
		}
	}
	if e.tell > 0 { // a quick pulse as the wind-up begins
		body = mix(body, colWhite, e.tell/0.12*0.7)
	}
	var sprite, drone bool
	if e.isDrone() && drones != nil {
		face := toHero
		if e.Kind == Beamer && e.state != stChase {
			face = beamAim // the barrel points along the beam
		}
		sprite = pn.droneSprite(e, pos, face)
		drone = sprite
	} else {
		sprite = pn.foeSprite(e, pos, toHero)
	}
	if !sprite {
		pn.figure(figureSpec{pos: pos, height: e.Height, facing: toHero, walk: e.Walk, body: body, trim: trim,
			squash: squash, flash: e.flash, lean: lean, handA: a, handB: b, gun: gun})
	}

	switch {
	case e.Kind == Bomber && drone:
		pn.droneBomb(e, pos, atk)
	case e.Kind == Bomber:
		pn.bomberProps(e, pos, atk)
	case e.Kind == Beamer && drone:
		pn.droneLens(e, pos, beamAim)
	case e.Kind == Beamer:
		pn.beamerProps(e, pos, beamAim)
	}
	x, y, s := pn.cam.project(pos)
	sf := float32(s)
	top := y - float32(e.Height)*sf
	if e.Kind == Melee && !sprite {
		// Spiked shoulders so the two enemy types read apart at a glance.
		for _, d := range []float32{-1, 1} {
			vector.StrokeLine(pn.dst, x+d*8*sf, top+14*sf, x+d*15*sf, top+3*sf, 3*sf, pn.drain(trim), true)
		}
	}
	if e.bound > 0 {
		for i := range 4 {
			yy := y - float32(10+i*16)*sf
			vector.StrokeLine(pn.dst, x-12*sf, yy, x+12*sf, yy+5*sf, 3*sf, alpha(colWhite, 0.9), true)
		}
	}
	if e.stun > 0 && !e.airborne && !e.ejected {
		for i := range 3 {
			a := e.stun*8 + float64(i)*2.1
			vector.FillCircle(pn.dst, x+float32(math.Cos(a))*14*sf, top-8*sf+float32(math.Sin(a))*4*sf, 2.5*sf, colYellow, true)
		}
	}
	if e.HP < e.MaxHP {
		bw := float32(40) * sf
		vector.FillRect(pn.dst, x-bw/2, top-18*sf, bw, 4*sf, alpha(colBase, 0.8), false)
		vector.FillRect(pn.dst, x-bw/2, top-18*sf, bw*float32(max(0, e.HP)/e.MaxHP), 4*sf, colRed, false)
	}
}

func (pn *painter) projectile(p *Projectile) {
	if p.inWall() {
		pn.flatProjectile(p)
		return
	}
	c := p.Kind.color()
	if p.Reflected {
		c = colTeal
	}
	c = pn.drain(c)
	if p.Pos.Z > 4 {
		pn.shadow(p.Pos, 6)
	}
	x, y, s := pn.cam.project(p.Pos)
	sf := float32(s)
	switch p.Kind {
	case ProjPen:
		tail := p.Pos.Sub(p.Vel.Norm().Scale(22))
		x2, y2, _ := pn.cam.project(tail)
		vector.StrokeLine(pn.dst, x2, y2, x, y, 4*sf, c, true)
		vector.StrokeLine(pn.dst, x, y, x+(x-x2)*0.15, y+(y-y2)*0.15, 4*sf, colWhite, true)
	case ProjCoin:
		vector.FillCircle(pn.dst, x, y, 7*sf, c, true)
		vector.StrokeCircle(pn.dst, x, y, 7*sf, 1.5, colPeach, true)
	case ProjTissue:
		vector.FillCircle(pn.dst, x, y, 7*sf, c, true)
		vector.StrokeCircle(pn.dst, x, y, 9*sf, 1, alpha(colWhite, 0.5), true)
	case ProjMissile:
		pn.missile(p, c)
	case ProjBomb:
		pn.bomb(p)
	default:
		// Enemy bullet: a stretched tracer, shorter once slowed.
		x2, y2, _ := pn.cam.project(p.Pos.Sub(p.Vel.Norm().Scale(34)))
		vector.StrokeLine(pn.dst, x2, y2, x, y, 9*sf, alpha(c, 0.3), true)
		vector.StrokeLine(pn.dst, x2, y2, x, y, 4*sf, c, true)
		vector.FillCircle(pn.dst, x, y, 5.5*sf, c, true)
		vector.FillCircle(pn.dst, x, y, 2.5*sf, colWhite, true)
	}
	if p.FromHero && p.Pierce {
		tail := p.Pos.Sub(p.Vel.Norm().Scale(60))
		x2, y2, _ := pn.cam.project(tail)
		vector.StrokeLine(pn.dst, x2, y2, x, y, 3*sf, alpha(colTeal, 0.7), true)
	}
}

// shield draws the coin as a real disc with a thickness, so how it is turned
// shows in its shape: a round face when it faces the camera, a thin sliver
// edge-on, a flat ellipse when it lies down. An inner ring and a shine mark the
// face it presents.
func (pn *painter) shield(s *Shield) {
	a := min(1, s.Life/0.5)
	c := s.center()
	u, v := s.basis()
	if sp := s.Vel.FlatLen(); sp > bal.Powers.Size.MovingSpeed {
		tail := c.Sub(s.Vel.FlatNorm().Scale(40 + sp*0.12))
		pn.line(tail, c, 40*float32(persp(c.Y)), alpha(colYellow, 0.25*a))
		pn.line(tail, c, 14*float32(persp(c.Y)), alpha(colWhite, 0.4*a))
	}
	const n = 32
	ring := func(off, r float64) []Vec3 {
		ps := make([]Vec3, n)
		for i := range ps {
			ang := float64(i) / n * 2 * math.Pi
			ps[i] = c.Add(s.Normal.Scale(off)).Add(u.Scale(math.Cos(ang) * r)).Add(v.Scale(math.Sin(ang) * r))
		}
		return ps
	}
	back, front := ring(-bal.Powers.Size.HalfThickness, s.R), ring(bal.Powers.Size.HalfThickness, s.R)
	pn.poly(alpha(colPeach, 0.8*a), back...)
	for i := 0; i < n; i += 2 { // the edge of the coin between its two faces
		pn.line(back[i], front[i], 5, alpha(colPeach, a))
	}
	pn.poly(alpha(colYellow, 0.85*a), front...)
	inner := ring(bal.Powers.Size.HalfThickness+0.5, s.R*0.62)
	for i := range n {
		pn.line(front[i], front[(i+1)%n], 4, alpha(colPeach, a))
		pn.line(inner[i], inner[(i+1)%n], 2, alpha(colPeach, 0.8*a))
	}
	// Shine on the upper-left of the face.
	pn.line(c.Add(s.Normal.Scale(bal.Powers.Size.HalfThickness+1)).Add(u.Scale(-s.R*0.5)).Add(v.Scale(s.R*0.3)),
		c.Add(s.Normal.Scale(bal.Powers.Size.HalfThickness+1)).Add(u.Scale(-s.R*0.2)).Add(v.Scale(s.R*0.62)), 4, alpha(colWhite, 0.7*a))
}

// gravity draws the gravity ball: a small dark (or white) ball with a trail in
// flight, then a field marked on the floor with rings that close in on the
// centre for a black hole and spread out from it for a white one.
func (pn *painter) gravity(g *GravBall) {
	c := pn.drain(g.color())
	core, rim := color.RGBA{8, 6, 18, 255}, c
	if g.Push {
		core, rim = colWhite, mix(colSky, colWhite, 0.4)
	}
	at := g.Pos
	x, y, s := pn.cam.project(at)
	sf := float32(s)
	if !g.open() {
		t := 1 - g.fly/bal.Powers.Gravity.FlightTime
		pn.line(at.Sub(g.dir.Scale(40)), at, 10*sf, alpha(c, 0.3))
		vector.FillCircle(pn.dst, x, y, (6+6*float32(t))*sf, core, true)
		vector.StrokeCircle(pn.dst, x, y, (8+6*float32(t))*sf, 2, rim, true)
		return
	}
	fade := min(1, g.Life/0.5) * g.ramp()
	floor := Vec3{at.X, at.Y, 0.5}
	pn.floorCircle(floor, bal.Powers.Gravity.Radius*g.ramp(), alpha(c, 0.10*fade))

	const n = 40
	ringAt := func(r float64, a float64, width float32) {
		for i := range n {
			a0, a1 := float64(i)/n*2*math.Pi, float64(i+1)/n*2*math.Pi
			pn.line(floor.Add(Vec3{math.Cos(a0) * r, math.Sin(a0) * r, 0}), floor.Add(Vec3{math.Cos(a1) * r, math.Sin(a1) * r, 0}), width, alpha(c, a))
		}
	}
	ringAt(bal.Powers.Gravity.Radius*g.ramp(), 0.55*fade, 2)
	for k := range 3 {
		ph := math.Mod(g.Age*1.1+float64(k)/3, 1)
		if !g.Push {
			ph = 1 - ph // closing in
		}
		ringAt(bal.Powers.Gravity.Radius*ph, 0.5*fade*math.Sin(ph*math.Pi), 2)
	}

	// The body: a dark sphere in a bright rim, spinning light around it.
	r := float32(16+3*math.Sin(g.Age*9)) * sf * float32(g.ramp())
	vector.FillCircle(pn.dst, x, y, r*1.9, alpha(c, 0.18*fade), true)
	vector.FillCircle(pn.dst, x, y, r, core, true)
	vector.StrokeCircle(pn.dst, x, y, r, 3, alpha(rim, fade), true)
	for k := range 3 {
		a := g.Age*5 + float64(k)*2*math.Pi/3
		vector.FillCircle(pn.dst, x+float32(math.Cos(a))*r*1.5, y+float32(math.Sin(a))*r*0.7, 3*sf, alpha(rim, fade), true)
	}
}

func (pn *painter) particle(p *Particle) {
	x, y, s := pn.cam.project(p.Pos)
	vector.FillCircle(pn.dst, x, y, float32(p.Size*s), alpha(pn.drain(p.C), p.Life/p.Max), true)
}

// effects draws the full-screen overlays on top of the world.
func (pn *painter) effects(w *World) {
	full := func(c color.RGBA) { vector.FillRect(pn.dst, 0, 0, ScreenW, ScreenH, c, false) }
	if w.TimeStop > 0 {
		full(alpha(color.RGBA{60, 40, 120, 255}, 0.28))
		// Letterbox bars close in as time freezes.
		bar := float32(36 * min(1, (bal.Powers.Time.Duration-w.TimeStop)*6))
		vector.FillRect(pn.dst, 0, 0, ScreenW, bar, colBase, false)
		vector.FillRect(pn.dst, 0, ScreenH-bar, ScreenW, bar, colBase, false)
	}
	if h := w.Hero; h.PhaseT > 0 {
		full(alpha(colSky, 0.06*h.PhaseT))
	}
	if w.flash > 0 {
		full(alpha(color.RGBA{w.flashC[0], w.flashC[1], w.flashC[2], 255}, w.flash))
	}
	if w.Over {
		full(alpha(colBase, 0.6))
	}
}

// shiftCone flashes the wedge of space a shift just grabbed, and lights the
// surface it was sent into.
func (pn *painter) shiftCone(w *World) {
	fx := w.shiftFx
	if fx.t <= 0 {
		return
	}
	k := fx.t / shiftFxTime
	f := Vec3{fx.facing.X, fx.facing.Y, 0}.Norm()
	if f == (Vec3{}) {
		f = Vec3{Y: 1}
	}
	perp := Vec3{-f.Y, f.X, 0}
	at := func(fwd, lat float64) Vec3 {
		p := fx.pos.Add(f.Scale(fwd)).Add(perp.Scale(lat))
		return Vec3{max(0, min(RoomW, p.X)), max(0, min(RoomD, p.Y)), 0.5} // keep it on the floor
	}
	near, far := bal.Powers.Dimension.ShiftNear, bal.Powers.Dimension.ShiftRange
	ps := []Vec3{at(near, -shiftHalfWidth(0)), at(near, shiftHalfWidth(0)), at(far, shiftHalfWidth(far)), at(far, -shiftHalfWidth(far))}
	pn.poly(alpha(colSky, 0.18*k), ps[0], ps[1], ps[2], ps[3])
	pn.line(ps[0], ps[3], 2, alpha(colSky, 0.7*k))
	pn.line(ps[1], ps[2], 2, alpha(colSky, 0.7*k))
	pn.surfaceGlow(fx.surf, k*0.8, colSky)
}

// flatProjectile draws a projectile pressed into a surface: a glowing dot
// with a streak showing the momentum it is carrying along the surface.
func (pn *painter) flatProjectile(p *Projectile) {
	c := pn.drain(colSky)
	x, y, s := pn.cam.project(p.Pos)
	sf := float32(s)
	if p.Vel.Len() > 1 {
		tail := p.Pos.Sub(p.Vel.Norm().Scale(40))
		x2, y2, _ := pn.cam.project(tail)
		vector.StrokeLine(pn.dst, x2, y2, x, y, 7*sf, alpha(c, 0.3), true)
		vector.StrokeLine(pn.dst, x2, y2, x, y, 3*sf, c, true)
	}
	vector.StrokeCircle(pn.dst, x, y, 9*sf, 2, alpha(c, 0.8), true)
	vector.FillCircle(pn.dst, x, y, 4*sf, p.Kind.color(), true)
}

// blitzThreads draws the lines of light tying each copy of the hero back to the
// spot he really stands, and a marker on that spot.
func (pn *painter) blitzThreads(w *World) {
	b := w.Blitz
	if b == nil {
		return
	}
	k := min(1, b.age/bal.Powers.Time.AppearTime)
	home := b.origin.Add(Vec3{0, 0, w.Hero.Height / 2})
	for _, c := range b.clones {
		pn.line(home, c.at.Add(Vec3{0, 0, w.Hero.Height / 2}), 2, alpha(colSky, 0.35*k))
	}
	pn.floorCircle(Vec3{b.origin.X, b.origin.Y, 0.5}, w.Hero.Radius+6+4*math.Sin(b.age*12), alpha(colSky, 0.35))
}

// blitzClone draws one copy of the hero: bright against the drained world, and
// striking its enemy over and over.
func (pn *painter) blitzClone(b *Blitz, i int, c blitzClone) {
	fz := pn.frozen
	pn.frozen = false // the copies keep their colour while the world is grey
	defer func() { pn.frozen = fz }()

	grow := min(1, b.age/bal.Powers.Time.AppearTime)
	f := c.facing
	pn.shadow(c.at, 16)
	defer pn.blitzImpact(b, c)
	if pn.blitzCloneSprite(b, c, grow) {
		return
	}
	// No sprites: one punch, held on contact, like the sprite version.
	var a, bb, foot limb
	lean := 0.0
	if b.age >= bal.Powers.Time.AppearTime {
		k := blitzPunchProgress(b.age)
		a = lb(Vec3{f.X * (10 + 50*k), f.Y * (10 + 50*k), 4})
		bb = lb(Vec3{-f.X * 12 * k, -f.Y * 12 * k, -8})
		lean = k * 8 * f.X
	}
	pn.figure(figureSpec{pos: c.at, height: 80 * (0.6 + 0.4*grow), facing: f, body: colSky, trim: colWhite,
		squash: 0.3 + 0.7*grow, scarf: true, t: b.age * 5, lean: lean, handA: a, handB: bb, foot: foot})
}

// blitzImpact draws the impact frame of the blow on the enemy it lands on:
// streaks bursting out from the point of contact, brightest at the first instant.
func (pn *painter) blitzImpact(b *Blitz, c blitzClone) {
	since := b.age - blitzImpactAt()
	if since < 0 || since > 0.25 {
		return
	}
	k := 1 - since/0.25
	at := c.target.Center()
	fwd := c.facing
	for i := range 14 {
		a := float64(i)/14*2*math.Pi + 0.3
		dir := Vec3{math.Cos(a)*0.8 + fwd.X*0.5, fwd.Y*0.5 + math.Sin(a)*0.35, math.Sin(a) * 0.9}.Norm()
		r0, r1 := 18+60*(1-k), 60+150*(1-k)
		pn.line(at.Add(dir.Scale(r0)), at.Add(dir.Scale(r1)), float32(5*k)+1, alpha(colWhite, k))
	}
	pn.line(at.Sub(fwd.Scale(30)), at.Add(fwd.Scale(210*(1-k)+40)), float32(14*k)+2, alpha(colSky, 0.7*k))
}

// flatFigureFaceOn draws a body pressed into a side wall as a flat cut-out
// facing the camera, at the wall's scale. Seen edge-on the wall would squash the
// silhouette to a sliver and make sliding along it read as walking into the
// screen; drawn like this it reads as a flat figure moving across a surface.
func (pn *painter) flatFigureFaceOn(s Surface, pos Vec3, h float64, c color.RGBA, a, walk float64) {
	o, _, _ := s.frame(pos, Vec3{}, h)
	ox, oy, sc := pn.cam.project(o)
	k := float32(h * sc)
	at := func(u, v float64) (float32, float32) { return ox + float32(u)*k, oy - float32(v)*k }
	sw := math.Sin(walk) * 0.05
	segs := [][4]float64{
		{0, 0.42, 0, 0.80},
		{0, 0.42, -0.08 + sw, 0},
		{0, 0.42, 0.08 - sw, 0},
		{0, 0.78, -0.17, 0.52},
		{0, 0.78, 0.17, 0.52},
	}
	c = pn.drain(c)
	stroke := func(wd float32, col color.RGBA) {
		for _, sg := range segs {
			x0, y0 := at(sg[0], sg[1])
			x1, y1 := at(sg[2], sg[3])
			vector.StrokeLine(pn.dst, x0, y0, x1, y1, wd, col, true)
		}
	}
	hx, hy := at(0, 0.94)
	hr := float32(0.11) * k
	stroke(11, alpha(c, 0.25*a))
	vector.FillCircle(pn.dst, hx, hy, hr*1.4, alpha(c, 0.25*a), true)
	stroke(5, alpha(c, a))
	x0, y0 := at(0, 0.42)
	x1, y1 := at(0, 0.80)
	vector.StrokeLine(pn.dst, x0, y0, x1, y1, 10, alpha(c, a), true)
	vector.FillCircle(pn.dst, hx, hy, hr, alpha(c, a), true)
}
