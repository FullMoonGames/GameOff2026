package main

import (
	"log"
	"os"

	e "github.com/hajimehoshi/ebiten/v2"

	"github.com/FullMoonGames/GameOff2026/game"
)

func main() {
	// A balance file can replace the built-in one, to tune without rebuilding.
	if path := os.Getenv("GAMEOFF_BALANCE"); path != "" {
		b, err := game.LoadBalanceFile(path)
		if err != nil {
			log.Fatal(err)
		}
		game.UseBalance(b)
	}
	e.SetWindowSize(game.ScreenW, game.ScreenH)
	e.SetWindowTitle("GameOff 2026 - SHIFT")
	e.SetWindowResizingMode(e.WindowResizingModeEnabled)
	app := newApp(debugActive())
	debugStart(app)
	if err := e.RunGame(app); err != nil {
		log.Fatal(err)
	}
}
