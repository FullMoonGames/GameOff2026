package entity

import "math"

// Vec3 is a world-space vector. X runs left/right, Y runs depth (0 = back wall,
// increasing toward the camera) and Z runs up from the floor.
type Vec3 struct{ X, Y, Z float64 }

func (a Vec3) Add(b Vec3) Vec3      { return Vec3{a.X + b.X, a.Y + b.Y, a.Z + b.Z} }
func (a Vec3) Sub(b Vec3) Vec3      { return Vec3{a.X - b.X, a.Y - b.Y, a.Z - b.Z} }
func (a Vec3) Scale(s float64) Vec3 { return Vec3{a.X * s, a.Y * s, a.Z * s} }
func (a Vec3) Len() float64         { return math.Sqrt(a.X*a.X + a.Y*a.Y + a.Z*a.Z) }

// FlatLen is the length on the floor plane, ignoring height.
func (a Vec3) FlatLen() float64 { return math.Hypot(a.X, a.Y) }

// Norm returns the unit vector, or zero for a zero vector.
func (a Vec3) Norm() Vec3 {
	l := a.Len()
	if l == 0 {
		return Vec3{}
	}
	return a.Scale(1 / l)
}

// FlatNorm returns the unit vector on the floor plane (Z dropped).
func (a Vec3) FlatNorm() Vec3 {
	l := a.FlatLen()
	if l == 0 {
		return Vec3{}
	}
	return Vec3{a.X / l, a.Y / l, 0}
}

func (a Vec3) Lerp(b Vec3, t float64) Vec3 { return a.Add(b.Sub(a).Scale(t)) }

// Entity is anything with a body in the room.
type Entity struct {
	Pos, Vel Vec3
	Radius   float64 // footprint radius on the floor
	Height   float64
}

func (e *Entity) Init(px, py, pz, vx, vy, vz float64) {
	e.Pos = Vec3{px, py, pz}
	e.Vel = Vec3{vx, vy, vz}
}

// Center is the middle of the body, used for aiming and projectile hits.
func (e *Entity) Center() Vec3 { return Vec3{e.Pos.X, e.Pos.Y, e.Pos.Z + e.Height/2} }

func (e *Entity) MoveDel(x, y, z float64) {
	e.Pos.X += x
	e.Pos.Y += y
	e.Pos.Z += z
}

func (a Vec3) Dot(b Vec3) float64 { return a.X*b.X + a.Y*b.Y + a.Z*b.Z }
