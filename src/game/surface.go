package game

// Surface is one of the six faces of the room a body can be pressed into by
// dimension shift. The camera side is open on screen, but it still counts as
// an invisible fourth wall so every compass direction has somewhere to go.
type Surface int

const (
	SurfNone Surface = iota
	SurfBack
	SurfLeft
	SurfRight
	SurfCeiling
	SurfFloor
	SurfFront
)

func (s Surface) String() string {
	return [...]string{"none", "back wall", "left wall", "right wall", "ceiling", "floor", "front"}[s]
}

// Normal points from the surface into the room.
func (s Surface) Normal() Vec3 {
	switch s {
	case SurfBack:
		return Vec3{Y: 1}
	case SurfLeft:
		return Vec3{X: 1}
	case SurfRight:
		return Vec3{X: -1}
	case SurfCeiling:
		return Vec3{Z: -1}
	case SurfFloor:
		return Vec3{Z: 1}
	case SurfFront:
		return Vec3{Y: -1}
	}
	return Vec3{}
}

// Snap returns where a body of radius r and height h sits when pressed into
// the surface. The axis along the surface normal is pinned to the surface and
// the other two are clamped to its edges, so a body can never leave the plane
// it is sliding in.
func (s Surface) Snap(p Vec3, r, h float64) Vec3 {
	cx := max(r, min(RoomW-r, p.X))
	cy := max(r, min(RoomD-r, p.Y))
	cz := max(0, min(RoomH-h, p.Z))
	switch s {
	case SurfBack:
		return Vec3{cx, 0, cz}
	case SurfLeft:
		return Vec3{0, cy, cz}
	case SurfRight:
		return Vec3{RoomW, cy, cz}
	case SurfCeiling:
		return Vec3{cx, cy, RoomH - h}
	case SurfFloor:
		return Vec3{cx, cy, 0}
	case SurfFront:
		return Vec3{cx, RoomD, cz}
	}
	return p
}

// Slide turns directional input into motion inside the surface. Up/down on a
// wall climbs it; on the floor and ceiling the keys move across the plane.
// The component along the surface normal is always zero.
func (s Surface) Slide(mx, my, d float64) Vec3 {
	switch s {
	case SurfBack, SurfFront:
		return Vec3{X: mx * d, Z: -my * d}
	case SurfLeft: // "left" runs toward the camera along this wall
		return Vec3{Y: -mx * d, Z: -my * d}
	case SurfRight:
		return Vec3{Y: mx * d, Z: -my * d}
	case SurfCeiling, SurfFloor:
		return Vec3{X: mx * d, Y: my * d}
	}
	return Vec3{}
}

// corners lists the surface quad in drawing order.
func (s Surface) corners() [4]Vec3 {
	switch s {
	case SurfBack:
		return [4]Vec3{{0, 0, 0}, {RoomW, 0, 0}, {RoomW, 0, RoomH}, {0, 0, RoomH}}
	case SurfFront:
		return [4]Vec3{{0, RoomD, 0}, {RoomW, RoomD, 0}, {RoomW, RoomD, RoomH}, {0, RoomD, RoomH}}
	case SurfLeft:
		return [4]Vec3{{0, 0, 0}, {0, RoomD, 0}, {0, RoomD, RoomH}, {0, 0, RoomH}}
	case SurfRight:
		return [4]Vec3{{RoomW, 0, 0}, {RoomW, RoomD, 0}, {RoomW, RoomD, RoomH}, {RoomW, 0, RoomH}}
	case SurfCeiling:
		return [4]Vec3{{0, 0, RoomH}, {RoomW, 0, RoomH}, {RoomW, RoomD, RoomH}, {0, RoomD, RoomH}}
	}
	return [4]Vec3{{0, 0, 0}, {RoomW, 0, 0}, {RoomW, RoomD, 0}, {0, RoomD, 0}}
}

// frame gives the drawing axes for a flat silhouette pressed into the surface:
// origin is at the figure's feet and ev runs toward its head. On the floor and
// ceiling the figure lies down and its head points where it is facing.
func (s Surface) frame(pos, facing Vec3, h float64) (origin, eu, ev Vec3) {
	switch s {
	case SurfBack:
		return Vec3{pos.X, 0, pos.Z}, Vec3{X: 1}, Vec3{Z: 1}
	case SurfFront:
		return Vec3{pos.X, RoomD, pos.Z}, Vec3{X: 1}, Vec3{Z: 1}
	case SurfLeft:
		return Vec3{0, pos.Y, pos.Z}, Vec3{Y: 1}, Vec3{Z: 1}
	case SurfRight:
		return Vec3{RoomW, pos.Y, pos.Z}, Vec3{Y: 1}, Vec3{Z: 1}
	}
	f := Vec3{facing.X, facing.Y, 0}.Norm()
	if f == (Vec3{}) {
		f = Vec3{Y: -1}
	}
	z := 0.5
	if s == SurfCeiling {
		z = RoomH - 0.5
	}
	eu = Vec3{-f.Y, f.X, 0}
	return Vec3{pos.X, pos.Y, z}.Sub(f.Scale(h / 2)), eu, f
}

// center is the middle of a body pressed into the surface, in world space.
func (s Surface) center(pos Vec3, h float64) Vec3 {
	switch s {
	case SurfCeiling:
		return Vec3{pos.X, pos.Y, RoomH}
	case SurfFloor:
		return Vec3{pos.X, pos.Y, 0}
	}
	return Vec3{pos.X, pos.Y, pos.Z + h/2}
}

// chooseSurface picks the face to enter from the held keys:
//
//	Q = ceiling (up)   E = floor (down)
//	W = back wall      S = front (toward the camera)
//	A = left wall      D = right wall
//
// A side key beats W and S when held together. With nothing held, the nearest
// of the back, left and right walls.
func chooseSurface(in Input, pos Vec3) Surface {
	if s := heldSurface(in); s != SurfNone {
		return s
	}
	best, bd := SurfBack, pos.Y
	if pos.X < bd {
		best, bd = SurfLeft, pos.X
	}
	if RoomW-pos.X < bd {
		best = SurfRight
	}
	return best
}

// heldSurface is the surface named by the held direction keys, or SurfNone.
func heldSurface(in Input) Surface {
	switch {
	case in.SurfUp:
		return SurfCeiling
	case in.SurfDown:
		return SurfFloor
	case in.MoveX < 0:
		return SurfLeft
	case in.MoveX > 0:
		return SurfRight
	case in.MoveY < 0:
		return SurfBack
	case in.MoveY > 0:
		return SurfFront
	}
	return SurfNone
}

// facingSurface is the wall a flat direction points at.
func facingSurface(f Vec3) Surface {
	switch {
	case abs(f.X) > abs(f.Y) && f.X < 0:
		return SurfLeft
	case abs(f.X) > abs(f.Y):
		return SurfRight
	case f.Y < 0:
		return SurfBack
	}
	return SurfFront
}

func abs(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}
