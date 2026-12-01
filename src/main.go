package main

import (
	"bytes"
	_ "embed"
	"image"
	"image/png"
	"log"
	"os"

	e "github.com/hajimehoshi/ebiten/v2"

	"github.com/FullMoonGames/GameOff2026/game"
)

// version is set at build time (scripts/package.ps1 passes -ldflags "-X main.version=...").
var version = "dev"

// iconPNG is the window icon, drawn by cmd/mkicon from the hero's own sprite. The
// same picture is the .exe's icon (winres/winres.json).
//
//go:embed icon.png
var iconPNG []byte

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
	e.SetWindowTitle("Death & Metal")
	if img, err := png.Decode(bytes.NewReader(iconPNG)); err == nil {
		e.SetWindowIcon([]image.Image{img})
	}
	e.SetWindowResizingMode(e.WindowResizingModeEnabled)
	app := newApp(debugActive())
	debugStart(app)
	if err := e.RunGame(app); err != nil {
		log.Fatal(err)
	}
}
