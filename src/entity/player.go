package entity

type Vec3 struct{X, Y, Z int}

type Entity struct{
	pos Vec3
	vel Vec3
}

func (e *Entity) Init(px, py, pz, vx, vy, vz int) {
	e.pos = Vec3{px, py, pz}
	e.vel = Vec3{vx, vy, vz}
}

func (e Entity) GetPos() Vec3 {
	return e.pos
}

func (e Entity) GetVel() Vec3 {
	return e.vel
}

func (e *Entity) MoveDel(x, y, z int) {
	e.pos.X += x
	e.pos.Y += y
	e.pos.Z += z
}
