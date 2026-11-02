package main

import (
	"image/color"
	
	"fmt"

	"log"

	e "github.com/hajimehoshi/ebiten/v2"
	eu "github.com/hajimehoshi/ebiten/v2/ebitenutil"
	v "github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/FullMoonGames/GameOff2026/entity"
)

type Game struct{}

func (g *Game) Update() error {
	updateEn()
	return nil
}

func (g *Game) Draw(screen *e.Image) {
	screen.Fill(color.RGBA{17, 17, 27, 255})

	var r float32 = 10
	clr := color.RGBA{R: 243, G: 139, B: 168, A: 255} // Red
	
	// Draw the filled circle
	v.FillCircle(screen, float32(en.GetPos().X), float32(en.GetPos().Y), r, clr, true)
	
	string := fmt.Sprintf("X: %d, Y: %d, Z: %d", en.GetPos().X, en.GetPos().Y, en.GetPos().Z)
	eu.DebugPrint(screen, string)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return e.WindowSize()
}

var en entity.Entity = entity.Entity{}
func main() {
	en.Init(10, 10, 3, 2, 4, 6)
	e.SetWindowSize(640, 480)
	e.SetWindowTitle("Hello, World!")
	e.SetWindowResizingMode(e.WindowResizingModeEnabled)
	if err := e.RunGame(&Game{}); err != nil {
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
