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

func (w *World) Draw(dst *ebiten.Image) {
	cam := &camera{}
	if w.shake > 0 {
		cam.ox = (rand.Float64()*2 - 1) * w.shake
		cam.oy = (rand.Float64()*2 - 1) * w.shake
	}
	pn := &painter{dst: dst, cam: cam, player: w.Hero, frozen: w.TimeStop > 0}
	dst.Fill(colBase)
	pn.room(w)

	type item struct {
		y  float64
		fn func()
	}
	var items []item
	add := func(y float64, fn func()) { items = append(items, item{y, fn}) }

	h := w.Hero
	hy := h.Pos.Y * (1 - h.PhaseT) // sinks into the back wall (y = 0)
	add(hy, func() { pn.hero(h) })
	for _, e := range w.Enemies {
		add(e.Pos.Y, func() { pn.enemy(e) })
	}
	for _, p := range w.Projs {
		add(p.Pos.Y, func() { pn.projectile(p) })
	}
	if s := w.Shield; s != nil {
		add(s.Pos.Y+10, func() { pn.shield(s) })
	}
	for _, p := range w.Parts {
		add(p.Pos.Y, func() { pn.particle(p) })
	}
	sort.SliceStable(items, func(i, j int) bool { return items[i].y < items[j].y })
	for _, it := range items {
		it.fn()
	}

	pn.effects(w)
	w.drawHUD(dst, pn)
}

func (pn *painter) room(w *World) {
	flip := w.gravDir < 0
	h := w.Hero
	wall, side, floor := pn.drain(colWall), pn.drain(colSide), pn.drain(colFloor)
	grid := pn.drain(colGrid)
	if flip {
		floor = mix(floor, colBase, 0.5)
		grid = mix(grid, colMauve, 0.4)
	}
	V := func(x, y, z float64) Vec3 { return Vec3{x, y, z} }

	pn.poly(wall, V(0, 0, 0), V(RoomW, 0, 0), V(RoomW, 0, RoomH), V(0, 0, RoomH))
	pn.poly(side, V(0, 0, 0), V(0, RoomD, 0), V(0, RoomD, RoomH), V(0, 0, RoomH))
	pn.poly(side, V(RoomW, 0, 0), V(RoomW, RoomD, 0), V(RoomW, RoomD, RoomH), V(RoomW, 0, RoomH))
	pn.poly(floor, V(0, 0, 0), V(RoomW, 0, 0), V(RoomW, RoomD, 0), V(0, RoomD, 0))

	// Observation windows on the back wall.
	for _, x := range []float64{150, 430, 710} {
		pn.poly(mix(wall, colBase, 0.6), V(x, 0, 110), V(x+140, 0, 110), V(x+140, 0, 200), V(x, 0, 200))
		pn.line(V(x, 0, 110), V(x+140, 0, 110), 2, grid)
	}

	for x := 0.0; x <= RoomW; x += 100 {
		pn.line(V(x, 0, 0), V(x, RoomD, 0), 1, alpha(grid, 0.55))
	}
	for y := 0.0; y <= RoomD; y += 70 {
		pn.line(V(0, y, 0), V(RoomW, y, 0), 1, alpha(grid, 0.55))
	}
	for x := 125.0; x < RoomW; x += 125 {
		pn.line(V(x, 0, 0), V(x, 0, RoomH), 1, alpha(grid, 0.45))
	}
	pn.line(V(0, 0, 60), V(RoomW, 0, 60), 2, alpha(grid, 0.6))
	for y := 70.0; y < RoomD; y += 70 {
		pn.line(V(0, y, 0), V(0, y, RoomH), 1, alpha(grid, 0.3))
		pn.line(V(RoomW, y, 0), V(RoomW, y, RoomH), 1, alpha(grid, 0.3))
	}

	// Ceiling: faint normally, lit up while gravity is inverted.
	ca := 0.35
	cc := grid
	if flip {
		ca, cc = 1, colMauve
	}
	corners := []Vec3{V(0, 0, RoomH), V(RoomW, 0, RoomH), V(RoomW, RoomD, RoomH), V(0, RoomD, RoomH)}
	for i := range corners {
		pn.line(corners[i], corners[(i+1)%4], 3, alpha(cc, ca))
	}
	if flip {
		for x := 100.0; x < RoomW; x += 100 {
			pn.line(V(x, 0, RoomH), V(x, RoomD, RoomH), 1, alpha(colMauve, 0.5))
		}
	}

	// Dimension shift lights the wall the hero is sinking into.
	if h.PhaseT > 0 {
		t := h.PhaseT
		pn.poly(alpha(colSky, 0.10*t), V(0, 0, 0), V(RoomW, 0, 0), V(RoomW, 0, RoomH), V(0, 0, RoomH))
		for x := 0.0; x <= RoomW; x += 50 {
			pn.line(V(x, 0, 0), V(x, 0, RoomH), 1, alpha(colSky, 0.35*t))
		}
		for z := 0.0; z <= RoomH; z += 40 {
			pn.line(V(0, 0, z), V(RoomW, 0, z), 1, alpha(colSky, 0.35*t))
		}
	}
}

type figureSpec struct {
	pos        Vec3
	height     float64
	facing     Vec3
	walk       float64
	body, trim color.RGBA
	squash     float64
	flash      float64
	scarf      bool
	t          float64
	lean       float64
}

func (pn *painter) figure(f figureSpec) {
	body, trim := pn.drain(f.body), pn.drain(f.trim)
	leg := pn.drain(colSurface)
	if f.flash > 0 {
		body, trim, leg = colWhite, colWhite, colWhite
	}
	x, y, s := pn.cam.project(f.pos)
	sf, sq := float32(s), float32(f.squash)
	hipY := y - float32(f.height*0.42)*sf
	shY := y - float32(f.height*0.80)*sf
	headY := y - float32(f.height*0.94)*sf
	sw := float32(math.Sin(f.walk)) * 6 * sf
	lean := float32(f.lean) * sf

	vector.StrokeLine(pn.dst, x-4*sf*sq, hipY, x-4*sf*sq+sw, y, 6*sf, leg, true)
	vector.StrokeLine(pn.dst, x+4*sf*sq, hipY, x+4*sf*sq-sw, y, 6*sf, leg, true)
	vector.StrokeLine(pn.dst, x, hipY, x+lean, shY, 17*sf*sq, body, true)
	vector.StrokeLine(pn.dst, x-6*sf*sq+lean, shY+3*sf, x+6*sf*sq+lean, shY+3*sf, 3*sf, trim, true)
	vector.StrokeLine(pn.dst, x, hipY-2*sf, x+lean*0.4, hipY-2*sf, 17*sf*sq, trim, true)

	hs := 9 * sf * (0.5 + 0.5*sq)
	hx := x + lean*1.2
	skin := pn.drain(colSkin)
	if f.flash > 0 {
		skin = colWhite
	}
	vector.FillCircle(pn.dst, hx, headY, hs, skin, true)
	// Eyes look where the figure faces.
	ex, ey := float32(f.facing.X)*3*sf, float32(f.facing.Y)*2*sf
	vector.FillCircle(pn.dst, hx+ex-2*sf, headY+ey, 1.4*sf, colBase, true)
	vector.FillCircle(pn.dst, hx+ex+2*sf, headY+ey, 1.4*sf, colBase, true)

	if f.scarf {
		fx := -float32(f.facing.X) * 14 * sf
		wave := float32(math.Sin(f.t*9)) * 3 * sf
		vector.StrokeLine(pn.dst, x, shY+2*sf, x+fx+wave, shY+8*sf, 4*sf, trim, true)
		vector.StrokeLine(pn.dst, x+fx+wave, shY+8*sf, x+fx*1.7-wave, shY+14*sf, 3*sf, trim, true)
	}
}

func (pn *painter) hero(h *Hero) {
	w := h.PhaseT
	pos := h.Pos
	pos.Y = h.Pos.Y * (1 - w)
	body, trim := mix(colTeal, colSky, w), mix(colMauve, colWhite, w)
	if h.invuln > 0 && int(h.invuln*30)%2 == 0 {
		body = colWhite
	}
	if w < 1 {
		pn.shadow(pos, h.Radius*(1-0.8*w))
	}
	if w > 0 {
		// Rippling dent where the body presses into the wall.
		cx, cy, s := pn.cam.project(Vec3{pos.X, 0, pos.Z + h.Height/2})
		for i := range 3 {
			r := float32((20 + float64(i)*14 + math.Mod(h.Walk*3+float64(i)*9, 14)) * s * w)
			vector.StrokeCircle(pn.dst, cx, cy, r, 2, alpha(colSky, 0.5*w/float64(i+1)), true)
		}
		vector.FillCircle(pn.dst, cx, cy, float32(34*s*w), alpha(colSky, 0.18*w), true)
	}
	walk := 0.0
	if h.Moving {
		walk = h.Walk
	}
	pn.figure(figureSpec{pos: pos, height: h.Height, facing: h.Facing, walk: walk, body: body, trim: trim,
		squash: 1 - 0.7*w, scarf: true, t: h.Walk * 0.2, lean: float64(h.kickVis) * 40 * h.Facing.X})

	if h.kickVis > 0 {
		pn.slash(h)
	}
	if h.strikeVis > 0 {
		a := h.strikeVis / 0.25
		pn.line(h.strikeFrom, h.strikeTo, 8*float32(a), alpha(colSky, a))
		pn.line(h.strikeFrom, h.strikeTo, 3, alpha(colWhite, a))
	}
}

// slash draws the kick as a fan of light in front of the hero.
func (pn *painter) slash(h *Hero) {
	a := float64(h.kickVis) / 0.15
	c := colWhite
	if h.kickStep == 2 {
		c = colPeach
	}
	base := math.Atan2(h.Facing.Y, h.Facing.X)
	ctr := Vec3{h.Pos.X, h.Pos.Y, h.Pos.Z + 36}
	ps := []Vec3{ctr}
	for i := -4; i <= 4; i++ {
		ang := base + float64(i)*0.2
		ps = append(ps, Vec3{ctr.X + math.Cos(ang)*92, ctr.Y + math.Sin(ang)*92, ctr.Z})
	}
	pn.poly(alpha(c, 0.45*a), ps...)
	pn.line(ps[1], ps[len(ps)-1], 2, alpha(c, a))
}

func (pn *painter) enemy(e *Enemy) {
	body, trim := colRed, colPeach
	if e.Kind == Ranged {
		body, trim = colMauve, colBlue
	}
	h := pn.player
	pn.shadow(e.Pos, e.Radius)

	if e.Telegraphing() {
		if e.Kind == Melee {
			prog := 1 - e.timer/0.6
			c := Vec3{e.Pos.X + e.atkDir.X*28, e.Pos.Y + e.atkDir.Y*28, 0}
			r := e.Radius + 16 + 44
			pn.floorCircle(c, r, alpha(colRed, 0.18))
			pn.floorCircle(c, r*prog, alpha(colRed, 0.35))
		} else {
			from := Vec3{e.Pos.X, e.Pos.Y, e.Pos.Z + e.Height*0.65}
			to := Vec3{h.Pos.X, h.Pos.Y, h.Pos.Z + h.Height*0.5}
			pn.line(from, to, 2, alpha(colYellow, 0.4+0.5*math.Abs(math.Sin(e.timer*30))))
		}
	}

	lean := 0.0
	if e.state == stWindup && e.Kind == Melee {
		lean = -e.atkDir.X * 8
	}
	pn.figure(figureSpec{pos: e.Pos, height: e.Height, facing: e.atkDirOr(h), walk: e.Walk, body: body, trim: trim,
		squash: 1, flash: e.flash, lean: lean})

	x, y, s := pn.cam.project(e.Pos)
	sf := float32(s)
	top := y - float32(e.Height)*sf
	if e.Kind == Melee {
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
	if e.stun > 0 && !e.airborne {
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

func (e *Enemy) atkDirOr(h *Hero) Vec3 {
	if d := h.Pos.Sub(e.Pos).FlatNorm(); d != (Vec3{}) {
		return d
	}
	return Vec3{Y: 1}
}

func (pn *painter) projectile(p *Projectile) {
	c := p.Kind.color()
	if p.Slowed {
		c = colSky
	}
	if p.Inert {
		c = mix(c, colSurface, 0.7)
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
	default:
		vector.FillCircle(pn.dst, x, y, 11*sf, alpha(c, 0.3), true)
		vector.FillCircle(pn.dst, x, y, 6.5*sf, c, true)
		vector.FillCircle(pn.dst, x, y, 3*sf, colWhite, true)
	}
	if p.FromHero && p.Pierce {
		tail := p.Pos.Sub(p.Vel.Norm().Scale(60))
		x2, y2, _ := pn.cam.project(tail)
		vector.StrokeLine(pn.dst, x2, y2, x, y, 3*sf, alpha(colTeal, 0.7), true)
	}
}

func (pn *painter) shield(s *Shield) {
	cy := s.R * 1.2
	x, y, sc := pn.cam.project(Vec3{s.Pos.X, s.Pos.Y, cy})
	sf := float32(sc)
	a := min(1, s.Life/0.5)
	rx, ry := float32(s.R)*0.8*sf, float32(s.R)*1.2*sf
	var path vector.Path
	const n = 36
	for i := range n {
		ang := float64(i) / n * 2 * math.Pi
		px, py := x+float32(math.Cos(ang))*rx, y+float32(math.Sin(ang))*ry
		if i == 0 {
			path.MoveTo(px, py)
		} else {
			path.LineTo(px, py)
		}
	}
	path.Close()
	var cs ebiten.ColorScale
	cs.ScaleWithColor(alpha(colYellow, 0.85*a))
	vector.FillPath(pn.dst, &path, &vector.FillOptions{}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: cs})
	// Rim and shine so it reads as a coin.
	var rim ebiten.ColorScale
	rim.ScaleWithColor(alpha(colPeach, a))
	vector.StrokePath(pn.dst, &path, &vector.StrokeOptions{Width: 6 * sf}, &vector.DrawPathOptions{AntiAlias: true, ColorScale: rim})
	vector.StrokeLine(pn.dst, x-rx*0.45, y-ry*0.35, x-rx*0.1, y-ry*0.7, 4*sf, alpha(colWhite, 0.7*a), true)
}

func (pn *painter) particle(p *Particle) {
	x, y, s := pn.cam.project(p.Pos)
	vector.FillCircle(pn.dst, x, y, float32(p.Size*s), alpha(pn.drain(p.C), p.Life/p.Max), true)
}

// effects draws the full-screen overlays on top of the world.
func (pn *painter) effects(w *World) {
	full := func(c color.RGBA) { vector.FillRect(pn.dst, 0, 0, ScreenW, ScreenH, c, false) }
	if w.gravDir < 0 {
		full(alpha(colMauve, 0.10))
	}
	if w.TimeStop > 0 {
		full(alpha(color.RGBA{60, 40, 120, 255}, 0.28))
		// Letterbox bars close in as time freezes.
		bar := float32(36 * min(1, (4-w.TimeStop)*6))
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
