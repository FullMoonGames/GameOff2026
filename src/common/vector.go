package common

//-----------------------------------------------------------
type Vec2 struct{
	X, Y float32
}

func (a Vec2) Add(x Vec2) Vec2 {
	return Vec2{
		x.X + a.X,
		x.Y + a.Y,
	}
}

func (a Vec2) Sub(y Vec2) Vec2 {
	return Vec2{
		a.X - y.X,
		a.Y - y.Y,
	}
}

func (a Vec2) Scale(m float32) Vec2 {
	return Vec2{
		a.X * m,
		a.Y * m,
	}
}

func (a Vec2) Dot(x Vec2) float32 {
	return a.X * x.X + a.Y * x.Y
}

//------------------------------------------------------------
type Vec3 struct{
	X, Y, Z float32
}

func (a Vec3) Add(x Vec3) Vec3 {
	return Vec3{
		x.X + a.X,
		x.Y + a.Y,
		x.Z + a.Z,
	}
}

func (a Vec3) Sub(y Vec3) Vec3 {
	return Vec3{
		a.X - y.X,
		a.Y - y.Y,
		a.Z - y.Z,
	}
}

func (a Vec3) Scale(m float32) Vec3 {
	return Vec3{
		a.X * m,
		a.Y * m,
		a.Z * m,
	}
}

func (a Vec3) Dot(x Vec3) float32 {
	return a.X * x.X + a.Y * x.Y + a.Z * x.Z
}
