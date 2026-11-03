package world

import(
	"log"
	c "github.com/FullMoonGames/GameOff2026/common"
	eu "github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

type vec3 c.Vec3

type World struct{
	Width int
	Height int
	
	pos  vec3

	Tiles [][]Tile
}

func NewWorld(width, height int) *World {

	img, _, err := eu.NewImageFromFile("assets/images/earth.png")
	if err != nil {
		log.Fatal(err)
	}	

	tiles := make([][]Tile, height)

	for y := range tiles {
		tiles[y] = make([]Tile, width)

		for x := range tiles[y]{
			tiles[y][x] = Tile{
				Image: img,
				Type: Grass,
				Walkable: true,
			}
		}
	}

	return &World{
		Width: width,
		Height: height,
		Tiles: tiles,
	}
}
