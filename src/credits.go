package main

import (
	"image/color"

	e "github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/FullMoonGames/GameOff2026/game"
)

// creditLines is the credits roll. The same credits, with links and licence
// details, are in CREDITS.md at the root of the repository: keep the two in step.
//
// A line starting with "#" is a heading and one starting with "!" is a title line
// (big); "" is a gap.
var creditLines = []string{
	"!Death & Metal",
	"A game by Full Moon Games",
	"Made for GameOff 2026",
	"",
	"#3D MODELS AND ANIMATIONS",
	"All by Quaternius (quaternius.com), released as CC0 1.0",
	"",
	"Universal Animation Library",
	"every character animation: the hero, the enemies, the guards",
	"",
	"Universal Base Characters",
	"the character bodies and faces",
	"",
	"Modular Character Outfits",
	"the hooded outfit the hero and the guards wear",
	"",
	"Cyberpunk Game Kit",
	"the drones, and the boss, The Warden",
	"",
	"The models were rendered to sprites and recoloured for this game.",
	"The animations were not edited.",
	"",
	"#CODE LIBRARIES",
	"Ebitengine, oto, purego and hideconsole",
	"Hajime Hoshi and contributors (Apache-2.0)",
	"",
	"BurntSushi/toml",
	"the TOML authors (MIT)",
	"",
	"jfreymuth/pulse",
	"Johann Freymuth (MIT)",
	"",
	"golang.org/x/sys, golang.org/x/sync and ebitengine/gomobile",
	"The Go Authors (BSD-3-Clause)",
	"",
	"#TOOLS",
	"Go, Blender (the sprite renders) and Inno Setup (the installer)",
	"",
	"#ALSO",
	"Sound effects are generated in code.",
	"The room is drawn in code.",
	"No art in this game was made by an image-generation model.",
	"",
	"",
	"!Thank you for playing",
}

// colBar is the solid band at the top and bottom of the roll, where the text slides under.
var colBar = color.RGBA{6, 6, 12, 255}

// colCreditsShade darkens the room behind the roll so the text reads.
var colCreditsShade = color.RGBA{0, 0, 0, 90}

const (
	creditSpeed  = 46.0 // pixels per second the roll moves
	creditFadeIn = 30   // frames before a key can close it, so the press that opened it does not
)

// openCredits starts the roll. back is the scene to return to when it is closed.
func (a *App) openCredits(back scene) {
	a.credBack = back
	a.credScroll = 0
	a.credFrames = 0
	a.scene = scCredits
}

// creditHeights are the line heights of the roll.
func creditHeight(s string) float64 {
	switch {
	case s == "":
		return 16
	case s[0] == '!':
		return 56
	case s[0] == '#':
		return 40
	}
	return 26
}

// creditsLength is the height of the whole roll in pixels.
func creditsLength() float64 {
	h := 0.0
	for _, s := range creditLines {
		h += creditHeight(s)
	}
	return h
}

func (a *App) updateCredits(ui uiInput) {
	a.credFrames++
	// The roll runs until its last line is in the middle of the screen, and stays there.
	end := creditsLength() + game.ScreenH*0.5 - 40
	a.credScroll = min(end, a.credScroll+creditSpeed/60)
	if a.credFrames > creditFadeIn && (ui.Back || ui.Select) {
		a.audio.Play(game.SndUIBack)
		a.scene = a.credBack
	}
}

func (a *App) drawCredits(screen *e.Image) {
	y := float64(game.ScreenH) - a.credScroll
	for _, s := range creditLines {
		h := creditHeight(s)
		if y > -h && y < game.ScreenH {
			switch {
			case s == "":
			case s[0] == '!':
				game.DrawText(screen, s[1:], game.ScreenW/2, y, 3, colAccent, true)
			case s[0] == '#':
				game.DrawText(screen, s[1:], game.ScreenW/2, y, 1.7, colAccent, true)
			default:
				game.DrawText(screen, s, game.ScreenW/2, y, 1.2, colText, true)
			}
		}
		y += h
	}
	// The top and bottom of the screen fade the text out.
	vector.FillRect(screen, 0, 0, game.ScreenW, 56, colBar, false)
	vector.FillRect(screen, 0, game.ScreenH-56, game.ScreenW, 56, colBar, false)
	a.hint(screen, "Enter or Esc: back")
}
