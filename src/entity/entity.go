package entity

import(
	e "github.com/hajimehoshi/ebiten/v2"
	c "github.com/FullMoonGames/GameOff2026/common"
)

type vec3 c.Vec3

type Entity struct{
	img *e.Image
	pos vec3
	vel vec3
}

func (e *Entity) Init(px, py, pz, vx, vy, vz float32, image *e.Image) {
	e.img = image
	e.pos = vec3{px, py, pz}
	e.vel = vec3{vx, vy, vz}
}

func (e Entity) GetPos() vec3 {
	return e.pos
}

func (e Entity) GetVel() vec3 {
	return e.vel
}

func (e *Entity) MoveDel(x, y, z float32) {
	e.pos.X += x
	e.pos.Y += y
	e.pos.Z += z
}
