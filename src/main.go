package main

import (
	"log"

	e "github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/FullMoonGames/GameOff2026/game"
)

type Game struct {
	world *game.World
	frame int
}

func readInput() game.Input {
	var in game.Input
	if e.IsKeyPressed(e.KeyA) || e.IsKeyPressed(e.KeyArrowLeft) {
		in.MoveX--
	}
	if e.IsKeyPressed(e.KeyD) || e.IsKeyPressed(e.KeyArrowRight) {
		in.MoveX++
	}
	if e.IsKeyPressed(e.KeyW) || e.IsKeyPressed(e.KeyArrowUp) {
		in.MoveY--
	}
	if e.IsKeyPressed(e.KeyS) || e.IsKeyPressed(e.KeyArrowDown) {
		in.MoveY++
	}
	in.Kick = inpututil.IsKeyJustPressed(e.KeyJ) || inpututil.IsKeyJustPressed(e.KeyZ)
	in.Throw = inpututil.IsKeyJustPressed(e.KeyK) || inpututil.IsKeyJustPressed(e.KeyX)
	in.Dimension = inpututil.IsKeyJustPressed(e.Key1)
	in.Momentum = inpututil.IsKeyJustPressed(e.Key2)
	in.Size = inpututil.IsKeyJustPressed(e.Key3)
	in.Force = inpututil.IsKeyJustPressed(e.Key4)
	in.Time = inpututil.IsKeyJustPressed(e.KeySpace) || inpututil.IsKeyJustPressed(e.Key5)
	in.Restart = inpututil.IsKeyJustPressed(e.KeyEnter)
	return in
}

func (g *Game) Update() error {
	in := readInput()
	debugUpdate(g, &in)
	g.world.Update(in)
	g.frame++
	return nil
}

func (g *Game) Draw(screen *e.Image) {
	g.world.Draw(screen)
	debugDraw(g, screen)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return game.ScreenW, game.ScreenH
}

func main() {
	e.SetWindowSize(game.ScreenW, game.ScreenH)
	e.SetWindowTitle("GameOff 2026 - SHIFT")
	e.SetWindowResizingMode(e.WindowResizingModeEnabled)
	if err := e.RunGame(&Game{world: game.NewWorld()}); err != nil {
		log.Fatal(err)
	}
}
