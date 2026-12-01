package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2/vector"
)

// The look of the room (D-058): a lab whose walls are lined with bright, glowing
// windows onto a neon night city, with light from the glass spilling across the
// floor. Everything here is vector drawing, so it costs no assets. Each room has
// its own colours, so progress shows in the walls.
//
// The glass colours are cool (cyan, violet, magenta, blue) on purpose. Enemies
// are red, orange and yellow, and the hero's attacks are warm: a warm backdrop
// would hide them.

var (
	neonCyan    = color.RGBA{40, 225, 255, 255}
	neonMagenta = color.RGBA{255, 70, 170, 255}
	neonViolet  = color.RGBA{150, 100, 255, 255}
	neonBlue    = color.RGBA{70, 130, 255, 255}
	neonLime    = color.RGBA{120, 255, 150, 255}
	neonAmber   = color.RGBA{255, 175, 60, 255}
)

// roomTheme is the three glow colours of a room: the two big back windows, the
// side windows and the door's transom, and the light strips.
type roomTheme struct{ a, b, c color.RGBA }

var roomThemes = []roomTheme{
	{neonCyan, neonMagenta, neonViolet}, // room 1: the lab
	{neonViolet, neonCyan, neonMagenta},
	{neonBlue, neonLime, neonCyan},
	{neonMagenta, neonViolet, neonBlue},
	{neonLime, neonBlue, neonCyan},
}

// bossTheme colours the boss's room: hot magenta and violet, away from the enemies' reds and oranges.
var bossTheme = roomTheme{neonMagenta, neonViolet, neonBlue}

func themeFor(room int) roomTheme {
	return roomThemes[((room-1)%len(roomThemes)+len(roomThemes))%len(roomThemes)]
}

// wallMap places a point (u along the wall, z up it) in the room.
type wallMap func(u, z float64) Vec3

func backWall(u, z float64) Vec3  { return Vec3{u, 0, z} }
func leftWall(u, z float64) Vec3  { return Vec3{0, u, z} }
func rightWall(u, z float64) Vec3 { return Vec3{RoomW, u, z} }

// hash01 is a repeatable pseudo-random number in [0, 1) for a pair of integers.
func hash01(a, b int) float64 {
	x := uint32(a)*2654435761 ^ uint32(b)*40503
	x ^= x >> 15
	x *= 2246822519
	x ^= x >> 13
	return float64(x&0xffff) / 65536
}

func quad(P wallMap, u0, z0, u1, z1 float64) [4]Vec3 {
	return [4]Vec3{P(u0, z0), P(u1, z0), P(u1, z1), P(u0, z1)}
}

// window is a lit pane: glass shading from a bright horizon up to deep colour, a
// skyline with a few lit windows, a frame and a glow around it.
func (pn *painter) window(P wallMap, u0, u1, z0, z1 float64, c color.RGBA, seed int) {
	shimmer := 0.88 + 0.12*math.Sin(pn.clock*0.9+float64(seed)*1.7)
	deep := pn.drain(mix(colBase, c, 0.30))
	horizon := pn.drain(mix(c, colWhite, 0.25))

	// Glow on the wall around the frame.
	const pad = 16.0
	q := quad(P, u0-pad, z0-pad, u1+pad, z1+pad)
	pn.poly(alpha(pn.drain(c), 0.11*shimmer), q[:]...)

	// Frame.
	fr := pn.drain(mix(colGrid, colBase, 0.25))
	q = quad(P, u0-6, z0-6, u1+6, z1+6)
	pn.poly(fr, q[:]...)

	// Glass.
	const bands = 12
	for i := range bands {
		t0, t1 := float64(i)/bands, float64(i+1)/bands
		col := mix(horizon, deep, math.Pow((t0+t1)/2, 0.75))
		q = quad(P, u0, z0+(z1-z0)*t0, u1, z0+(z1-z0)*t1+0.6)
		pn.poly(col, q[:]...)
	}

	// Skyline: dark towers rising from the sill, some with lit windows.
	const towers = 8
	sil := pn.drain(mix(deep, colBase, 0.78))
	spanW := (u1 - u0) / towers
	for i := range towers {
		h := (z1 - z0) * (0.14 + 0.34*hash01(seed, i))
		x0 := u0 + spanW*float64(i)
		q = quad(P, x0+1, z0, x0+spanW-1, z0+h)
		pn.poly(sil, q[:]...)
		for j := range 3 {
			if hash01(seed*31+i, j) < 0.45 {
				continue
			}
			wx := x0 + spanW*(0.2+0.3*float64(j%2))
			wz := z0 + h*(0.25+0.28*float64(j))
			lit := pn.drain(mix(neonAmber, colWhite, hash01(i, j+seed)*0.5))
			q = quad(P, wx, wz, wx+spanW*0.2, wz+(z1-z0)*0.05)
			pn.poly(alpha(lit, 0.85), q[:]...)
		}
	}

	// Mullions and a rail across the middle.
	const panes = 3
	for i := 1; i < panes; i++ {
		u := u0 + (u1-u0)*float64(i)/panes
		pn.line(P(u, z0), P(u, z1), 5, fr)
	}
	pn.line(P(u0, (z0+z1)/2+8), P(u1, (z0+z1)/2+8), 3, fr)

	// A bright edge just inside the frame.
	edge := alpha(pn.drain(c), 0.9*shimmer)
	e := quad(P, u0, z0, u1, z1)
	for i := range e {
		pn.line(e[i], e[(i+1)%4], 2, edge)
	}
}

// floorSpill is the window's light falling across the floor.
func (pn *painter) floorSpill(from, to Vec3, reach Vec3, c color.RGBA, clock float64, seed int) {
	shimmer := 0.85 + 0.15*math.Sin(clock*0.9+float64(seed)*1.7)
	col := pn.drain(c)
	// Brightest at the wall, fading out: three strips, each shorter than the last.
	for _, k := range [...]float64{1, 0.62, 0.3} {
		pn.poly(alpha(col, 0.026*shimmer), from, to, to.Add(reach.Scale(k)), from.Add(reach.Scale(k)))
	}
}

// roomWindows puts the glass on all three walls and its light on the floor.
func (pn *painter) roomWindows(th roomTheme) {
	d := DoorX()
	hw := bal.Rooms.DoorHalfWidth
	const z0, z1 = 86.0, 214.0

	// Back wall: a big window each side of the door, a transom above it.
	pn.floorSpill(Vec3{70, 0, 0}, Vec3{d - hw - 50, 0, 0}, Vec3{0, 190, 0}, th.a, pn.clock, 1)
	pn.floorSpill(Vec3{d + hw + 50, 0, 0}, Vec3{RoomW - 70, 0, 0}, Vec3{0, 190, 0}, th.a, pn.clock, 2)
	pn.window(backWall, 70, d-hw-50, z0, z1, th.a, 1)
	pn.window(backWall, d+hw+50, RoomW-70, z0, z1, th.a, 2)
	pn.window(backWall, d-hw+10, d+hw-10, 188, 230, th.c, 3)

	// Side walls: two windows each, in the second colour.
	for i, y := range [...]float64{60, 250} {
		pn.floorSpill(Vec3{0, y, 0}, Vec3{0, y + 110, 0}, Vec3{170, 0, 0}, th.b, pn.clock, 4+i)
		pn.floorSpill(Vec3{RoomW, y, 0}, Vec3{RoomW, y + 110, 0}, Vec3{-170, 0, 0}, th.b, pn.clock, 6+i)
		pn.window(leftWall, y, y+110, z0, z1, th.b, 4+i)
		pn.window(rightWall, y, y+110, z0, z1, th.b, 6+i)
	}
}

// roomDetail is the plain lab around the glass: a darker lower wall, pipes under
// the ceiling, light strips and status lights.
func (pn *painter) roomDetail(th roomTheme) {
	rail := pn.drain(mix(colSurface, colGrid, 0.45))
	hi := pn.drain(mix(colGrid, colText, 0.25))

	// Lower wall: a darker band with a glowing neon rail on top.
	pn.poly(alpha(colBase, 0.35), Vec3{0, 0, 0}, Vec3{RoomW, 0, 0}, Vec3{RoomW, 0, 60}, Vec3{0, 0, 60})
	pn.poly(alpha(colBase, 0.30), Vec3{0, 0, 0}, Vec3{0, RoomD, 0}, Vec3{0, RoomD, 60}, Vec3{0, 0, 60})
	pn.poly(alpha(colBase, 0.30), Vec3{RoomW, 0, 0}, Vec3{RoomW, RoomD, 0}, Vec3{RoomW, RoomD, 60}, Vec3{RoomW, 0, 60})
	neon := pn.drain(th.c)
	for _, s := range [...][2]Vec3{{{0, 0, 60}, {RoomW, 0, 60}}, {{0, 0, 60}, {0, RoomD, 60}}, {{RoomW, 0, 60}, {RoomW, RoomD, 60}}} {
		pn.line(s[0], s[1], 7, alpha(neon, 0.16))
		pn.line(s[0], s[1], 2, alpha(neon, 0.95))
	}

	// Pipes under the ceiling on the back wall, with brackets.
	pn.line(Vec3{0, 0, 246}, Vec3{RoomW, 0, 246}, 7, rail)
	pn.line(Vec3{0, 0, 247.5}, Vec3{RoomW, 0, 247.5}, 1.5, hi)
	pn.line(Vec3{0, 0, 234}, Vec3{RoomW, 0, 234}, 4, alpha(rail, 0.9))
	for x := 62.5; x < RoomW; x += 125 {
		pn.line(Vec3{x, 0, 252}, Vec3{x, 0, 228}, 3, alpha(hi, 0.7))
	}
	// Ceiling light strips on the back wall and a lamp over each side wall's windows.
	for x := 125.0; x < RoomW-100; x += 250 {
		a, b := Vec3{x - 50, 0, 258}, Vec3{x + 50, 0, 258}
		pn.line(a, b, 9, alpha(pn.drain(colWhite), 0.10))
		pn.line(a, b, 3, alpha(pn.drain(colWhite), 0.75))
	}

	// Status lights along the lower wall, blinking out of step.
	for i := range 8 {
		x := 62.5 + float64(i)*125
		if math.Abs(x-DoorX()) < bal.Rooms.DoorHalfWidth+30 {
			continue
		}
		on := math.Sin(pn.clock*(1.5+hash01(i, 9)*2)+float64(i)*2.3) > -0.2
		col := pn.drain(th.a)
		switch i % 3 {
		case 1:
			col = pn.drain(colGreen)
		case 2:
			col = pn.drain(th.b)
		}
		x0, y0, s := pn.cam.project(Vec3{x, 0, 38})
		sf := float32(s)
		vector.FillRect(pn.dst, x0-9*sf, y0-5*sf, 18*sf, 10*sf, alpha(colBase, 0.7), false)
		a := 0.25
		if on {
			a = 1
		}
		vector.FillCircle(pn.dst, x0, y0, 3*sf, alpha(col, a), true)
		if on {
			vector.FillCircle(pn.dst, x0, y0, 8*sf, alpha(col, 0.18), true)
		}
	}
}

// roomFloor adds a faint checker so the floor reads as tiles, and a glow where it
// meets the walls.
func (pn *painter) roomFloor(th roomTheme) {
	tile := alpha(pn.drain(colWhite), 0.022)
	for ix := range 10 {
		for iy := range 6 {
			if (ix+iy)%2 == 0 {
				continue
			}
			x, y := float64(ix)*100, float64(iy)*70
			pn.poly(tile, Vec3{x, y, 0}, Vec3{x + 100, y, 0}, Vec3{x + 100, y + 70, 0}, Vec3{x, y + 70, 0})
		}
	}
	glow := alpha(pn.drain(th.c), 0.14)
	pn.poly(glow, Vec3{0, 0, 0}, Vec3{RoomW, 0, 0}, Vec3{RoomW, 14, 0}, Vec3{0, 14, 0})
}
