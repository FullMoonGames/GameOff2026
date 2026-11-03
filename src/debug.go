package main

import (
	"image/png"
	"os"
	"strconv"
	"strings"

	e "github.com/hajimehoshi/ebiten/v2"

	"github.com/FullMoonGames/GameOff2026/game"
)

// Developer hooks, inert unless the env vars are set. They let a run be
// scripted and screenshotted without a human at the keyboard:
//
//	GAMEOFF_SCRIPT="30:mom;60-90:left;100:dim"   frame[-frame]:action
//	GAMEOFF_SHOT="120:out.png;200:out2.png"      frame:path (exits after the last)
//
// Actions: left right up down kick throw dim mom size force time fill.
var (
	scriptEv = parseSpec(os.Getenv("GAMEOFF_SCRIPT"))
	shotEv   = parseSpec(os.Getenv("GAMEOFF_SHOT"))
)

type specEntry struct {
	from, to int
	arg      string
}

func parseSpec(s string) (out []specEntry) {
	for _, part := range strings.Split(s, ";") {
		fr, arg, ok := strings.Cut(part, ":")
		if !ok {
			continue
		}
		a, b, _ := strings.Cut(fr, "-")
		from, _ := strconv.Atoi(a)
		to := from
		if b != "" {
			to, _ = strconv.Atoi(b)
		}
		out = append(out, specEntry{from, to, arg})
	}
	return
}

func debugUpdate(g *Game, in *game.Input) {
	for _, s := range scriptEv {
		if g.frame < s.from || g.frame > s.to {
			continue
		}
		switch s.arg {
		case "left":
			in.MoveX = -1
		case "right":
			in.MoveX = 1
		case "up":
			in.MoveY = -1
		case "down":
			in.MoveY = 1
		case "kick":
			in.Kick = true
		case "throw":
			in.Throw = true
		case "dim":
			in.Dimension = true
		case "mom":
			in.Momentum = true
		case "size":
			in.Size = true
		case "force":
			in.Force = true
		case "time":
			in.Time = true
		case "fill":
			g.world.Hero.Energy, g.world.Hero.Ult = game.MaxEnergy, game.MaxUlt
		}
	}
}

func debugDraw(g *Game, screen *e.Image) {
	for i, s := range shotEv {
		if g.frame != s.from {
			continue
		}
		if f, err := os.Create(s.arg); err == nil {
			png.Encode(f, screen)
			f.Close()
		}
		if i == len(shotEv)-1 {
			os.Exit(0)
		}
	}
}
