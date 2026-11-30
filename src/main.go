package main

import (
	"log"

	e "github.com/hajimehoshi/ebiten/v2"

	"github.com/FullMoonGames/GameOff2026/game"
)

func main() {
	e.SetWindowSize(game.ScreenW, game.ScreenH)
	e.SetWindowTitle("GameOff 2026 - SHIFT")
	e.SetWindowResizingMode(e.WindowResizingModeEnabled)
	app := newApp(debugActive())
	debugStart(app)
	if err := e.RunGame(app); err != nil {
		log.Fatal(err)
	}
}
