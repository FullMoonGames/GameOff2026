package world

import (
	e "github.com/hajimehoshi/ebiten/v2"
)

type TileType int

const(
	Grass TileType = iota
	Dirt
	Water
	Stone
)

type Tile struct{
	Image *e.Image
	Type TileType
	Walkable bool
}
