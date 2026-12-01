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
// scripted and screenshotted without a human at the keyboard. Debug runs use
// default settings, are silent and never read or write the player's files.
//
//	GAMEOFF_SCRIPT="30:mom;60-90:left;100:dim"   frame[-frame]:action
//	GAMEOFF_SHOT="120:out.png;200:out2.png"      frame:path (exits after the last)
//	GAMEOFF_MENU=1                                start at the main menu, not in a run
//	GAMEOFF_ROOM=3                                start the run at that room
//	GAMEOFF_ELITE=rocketeer                       swap the room's elite (duelist, rocketeer, gunner, boss)
//	GAMEOFF_ENEMIES=bomber,beamer                 replace the ordinary enemies (melee, ranged, bomber, beamer)
//	GAMEOFF_BOSSMOVE=hole                         make the boss start a move now (blade, gunrush, gap, hole, whitehole, push, pull, nullify, ult); needs GAMEOFF_ELITE=boss or GAMEOFF_ROOM=6
//	GAMEOFF_BALANCE=balance.toml                  load a balance file instead of the built-in one
//
// Actions: left right up down kick throw dash dim mom size force (or grav) time fill credits
// modifier (hold shift) ceil (hold Q) floor (hold E) pause
// kill (every ordinary enemy) slay (everything, so the elite drops its key)
// door (stand at the exit) key (stand on the dropped key)
// and ui:up ui:down ui:left ui:right ui:select ui:back for the menus.
var (
	scriptEv = parseSpec(os.Getenv("GAMEOFF_SCRIPT"))
	shotEv   = parseSpec(os.Getenv("GAMEOFF_SHOT"))
)

type debugState struct{}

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

func debugActive() bool {
	return len(scriptEv) > 0 || len(shotEv) > 0 || os.Getenv("GAMEOFF_MENU") != ""
}

// debugStart drops straight into a run unless a menu screenshot was asked for.
func debugStart(a *App) {
	if debugActive() && os.Getenv("GAMEOFF_MENU") == "" {
		sd := game.SaveData{}
		if n, err := strconv.Atoi(os.Getenv("GAMEOFF_ROOM")); err == nil && n > 1 {
			sd = game.SaveData{Room: n, HP: game.CurrentBalance().Hero.MaxHP, Energy: 3}
		}
		a.startRun(sd)
		if k := os.Getenv("GAMEOFF_ELITE"); k != "" {
			a.world.SwapElite(k)
		}
		if k := os.Getenv("GAMEOFF_BOSSMOVE"); k != "" {
			a.world.BossDo(k)
		}
		if k := os.Getenv("GAMEOFF_ENEMIES"); k != "" {
			a.world.SetRegulars(strings.Split(k, ","))
		}
	}
}

func debugUpdate(a *App, in *game.Input, ui *uiInput) {
	for _, s := range scriptEv {
		if a.frame < s.from || a.frame > s.to {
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
		case "force", "grav":
			in.Force = true
		case "dash":
			in.Dash = true
		case "time":
			in.Time = true
		case "credits":
			if a.scene != scCredits {
				a.openCredits(a.scene)
			}
		case "modifier":
			in.Modifier = true
		case "ceil":
			in.SurfUp = true
		case "floor":
			in.SurfDown = true
		case "fill":
			if a.world != nil {
				a.world.Hero.Fill()
			}
		case "kill":
			if a.world != nil {
				a.world.Slay(false)
			}
		case "slay":
			if a.world != nil {
				a.world.Slay(true)
			}
		case "door":
			if a.world != nil {
				a.world.Teleport(game.DoorX(), 30)
			}
		case "key":
			if a.world != nil && a.world.Key != nil {
				a.world.Teleport(a.world.Key.Pos.X, a.world.Key.Pos.Y)
			}
		case "pause":
			if a.scene == scPlay {
				a.scene = scPause
			}
		case "ui:up":
			ui.Up = true
		case "ui:down":
			ui.Down = true
		case "ui:left":
			ui.Left = true
		case "ui:right":
			ui.Right = true
		case "ui:select":
			ui.Select = true
		case "ui:back":
			ui.Back = true
		}
	}
}

func debugDraw(a *App, screen *e.Image) {
	for i, s := range shotEv {
		if a.frame != s.from {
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
