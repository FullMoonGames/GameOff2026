package main

import (
	"image"
	"image/color"
	
	"fmt"

	"log"
	//-------------------------------------------- engine
	e "github.com/hajimehoshi/ebiten/v2"
	eu "github.com/hajimehoshi/ebiten/v2/ebitenutil"
	v "github.com/hajimehoshi/ebiten/v2/vector"
	
	//-------------------------------------------- local
	"github.com/FullMoonGames/GameOff2026/entity"
	"github.com/FullMoonGames/GameOff2026/world"
)

type Game struct{
	World *world.World
}

func (g *Game) Update() error {
	updateEn()
	return nil
}

func (g *Game) Draw(screen *e.Image) {
	screen.Fill(color.RGBA{17, 17, 27, 255})
	
	// draw the map
	for y := range g.World.Tiles {
		for x := range g.World.Tiles[y] {
			opts := e.DrawImageOptions{}
			x1 := float64(x * 16 - y * 16) + float64(16 * g.World.Width)
			y1 := float64(x * 8 + y * 8)
			opts.GeoM.Translate(x1, y1)
			screen.DrawImage(
				g.World.Tiles[y][x].Image.SubImage(image.Rect(128, 32, 160, 64)).(*e.Image),
				&opts,
			)
		}
	}

	var r float32 = 10
	clr := color.RGBA{R: 243, G: 139, B: 168, A: 255} // Red
	
	// Draw the filled circle
	v.FillCircle(screen, float32(en.GetPos().X), float32(en.GetPos().Y), r, clr, true)
	
	string := fmt.Sprintf("X: %f, Y: %f, Z: %f", en.GetPos().X, en.GetPos().Y, en.GetPos().Z)
	eu.DebugPrint(screen, string)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return e.WindowSize()
}

var en entity.Entity = entity.Entity{}
func main() {
	
	img, _, err := eu.NewImageFromFile("assets/images/ninja.png")
	if err != nil {
		log.Fatal(err)
	}

	en.Init(10, 10, 3, 2, 4, 6, img)
	e.SetWindowSize(640, 480)
	e.SetWindowTitle("Hello, World!")
	e.SetWindowResizingMode(e.WindowResizingModeEnabled)

	if err := e.RunGame(&Game{World: world.NewWorld(25, 25)}); err != nil {
		log.Fatal(err)
	}
}

func updateEn() {
	if(e.IsKeyPressed(e.KeyArrowUp)){
		en.MoveDel(0, -5, 0)
	}
	if(e.IsKeyPressed(e.KeyArrowLeft)){
		en.MoveDel(-5, 0, 0)
	}
	if(e.IsKeyPressed(e.KeyArrowDown)){
		en.MoveDel(0, 5, 0)
	}
	if(e.IsKeyPressed(e.KeyArrowRight)){
		en.MoveDel(5, 0, 0)
	}
}
