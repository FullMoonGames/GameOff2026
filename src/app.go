package main

import (
	"fmt"
	"strings"

	e "github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/FullMoonGames/GameOff2026/game"
)

type scene int

const (
	scMenu scene = iota
	scPlay
	scPause
	scSettings
	scBindings
	scCredits
)

// App is the Ebitengine game: it owns the scenes (main menu, play, pause,
// settings) and hands input to the simulation only while playing.
type App struct {
	scene scene
	back  scene // where settings returns to: the main menu or the pause menu
	frame int
	quit  bool

	world    *game.World // nil until a run starts
	backdrop *game.World // empty room drawn behind the menus

	settings Settings
	store    *store
	audio    *Audio

	save    game.SaveData
	hasSave bool

	mainMenu, pauseMenu, settingsMenu *listMenu
	binds                             bindMenu
	confirmNew                        bool

	// The credits roll (credits.go), and the end of the run that starts it.
	credBack   scene
	credScroll float64
	credFrames int
	ended      bool // this run is over and won: the credits have been started

	dbg debugState
}

func newApp(headless bool) *App {
	a := &App{backdrop: game.NewWorld()}
	if headless {
		// Debug runs use defaults, never touch the player's files, and are silent.
		a.store = &store{}
		a.settings = defaultSettings()
	} else {
		a.store = newStore()
		a.settings = a.store.loadSettings()
		a.audio = newAudio(&a.settings)
	}
	a.save, a.hasSave = a.store.loadGame()
	a.applyDisplay()
	a.buildMenus()
	return a
}

func (a *App) applyDisplay() { e.SetFullscreen(a.settings.Fullscreen) }

// startRun begins (or resumes) a run at the given checkpoint.
func (a *App) startRun(sd game.SaveData) {
	a.world = game.NewWorldFrom(sd)
	a.ended = false
	a.world.OnSound = a.audio.Play
	a.world.OnCheckpoint = func(sd game.SaveData) {
		a.save, a.hasSave = sd, true
		a.store.saveGame(sd)
	}
	a.world.OnCheckpoint(a.world.Checkpoint())
	a.scene = scPlay
}

func (a *App) openSettings(from scene) {
	a.back = from
	a.settingsMenu.cur = 0
	a.scene = scSettings
}

func (a *App) closeSettings() {
	a.store.saveSettings(a.settings)
	a.scene = a.back
}

func onOff(b bool) string {
	if b {
		return "ON"
	}
	return "OFF"
}

func slider(v float64) string {
	n := int(v*10 + 0.5)
	return fmt.Sprintf("[%s%s] %3d%%", strings.Repeat("#", n), strings.Repeat("-", 10-n), n*10)
}

func (a *App) buildMenus() {
	a.mainMenu = &listMenu{title: "Death & Metal", titleScale: 6, items: []menuItem{
		{
			label: func() string {
				if !a.hasSave {
					return "Continue"
				}
				return fmt.Sprintf("Continue  (room %d, aura %d)", a.save.Room, a.save.Aura)
			},
			disabled: func() bool { return !a.hasSave },
			activate: func() { a.startRun(a.save) },
		},
		{
			label: func() string {
				if a.confirmNew {
					return "Erase save and start over?  Enter again"
				}
				return "New game"
			},
			activate: func() {
				if a.hasSave && !a.confirmNew {
					a.confirmNew = true
					return
				}
				a.confirmNew = false
				a.startRun(game.SaveData{})
			},
		},
		{label: func() string { return "Settings" }, activate: func() { a.openSettings(scMenu) }},
		{label: func() string { return "Credits" }, activate: func() { a.openCredits(scMenu) }},
		{label: func() string { return "Quit" }, activate: func() { a.quit = true }},
	}}

	a.pauseMenu = &listMenu{title: "PAUSED", items: []menuItem{
		{label: func() string { return "Resume" }, activate: func() { a.scene = scPlay }},
		{label: func() string { return "Restart room" }, activate: func() { a.world.RetryRoom(); a.scene = scPlay }},
		{label: func() string { return "Settings" }, activate: func() { a.openSettings(scPause) }},
		{label: func() string { return "Credits" }, activate: func() { a.openCredits(scPause) }},
		{label: func() string { return "Main menu (progress is saved)" }, activate: func() {
			a.scene, a.confirmNew = scMenu, false
			a.mainMenu.cur = 0
		}},
	}}

	a.settingsMenu = &listMenu{title: "SETTINGS", items: []menuItem{
		{
			label:  func() string { return "Master volume   " + slider(a.settings.Master) },
			adjust: func(d int) { a.settings.Master = clamp01(a.settings.Master + 0.1*float64(d)) },
		},
		{
			label:  func() string { return "Effects volume  " + slider(a.settings.Effects) },
			adjust: func(d int) { a.settings.Effects = clamp01(a.settings.Effects + 0.1*float64(d)) },
		},
		{
			label:    func() string { return "Mute            " + onOff(a.settings.Muted) },
			activate: func() { a.settings.Muted = !a.settings.Muted },
			adjust:   func(int) { a.settings.Muted = !a.settings.Muted },
		},
		{
			label:    func() string { return "Fullscreen      " + onOff(a.settings.Fullscreen) },
			activate: func() { a.settings.Fullscreen = !a.settings.Fullscreen; a.applyDisplay() },
			adjust:   func(int) { a.settings.Fullscreen = !a.settings.Fullscreen; a.applyDisplay() },
		},
		{label: func() string { return "Key bindings..." }, activate: func() { a.binds = bindMenu{}; a.scene = scBindings }},
		{label: func() string { return "Back" }, activate: a.closeSettings},
	}}
}

func (a *App) Update() error {
	a.frame++
	a.audio.Tick()
	ui := readUI()
	var in game.Input
	if a.scene == scPlay {
		in = a.settings.Bindings.readInput()
	}
	debugUpdate(a, &in, &ui)

	switch a.scene {
	case scMenu:
		a.mainMenu.update(a, ui)
		if a.mainMenu.cur != 1 {
			a.confirmNew = false
		}
	case scPlay:
		if a.settings.Bindings.pressed(ActPause) {
			a.scene = scPause
			a.pauseMenu.cur = 0
			a.audio.Play(game.SndUIBack)
			break
		}
		a.world.Update(in)
		// Walking out of the last room ends the game: the credits roll, then the menu.
		if a.world.Escaped && !a.ended {
			a.endRun()
		}
	case scPause:
		if ui.Back || a.settings.Bindings.pressed(ActPause) {
			a.scene = scPlay
			a.audio.Play(game.SndUIBack)
			break
		}
		a.pauseMenu.update(a, ui)
	case scSettings:
		if ui.Back {
			a.audio.Play(game.SndUIBack)
			a.closeSettings()
			break
		}
		a.settingsMenu.update(a, ui)
	case scBindings:
		if a.binds.update(a, ui) {
			a.scene = scSettings
		}
	case scCredits:
		a.updateCredits(ui)
	}
	if a.quit {
		return e.Termination
	}
	return nil
}

func (a *App) Draw(screen *e.Image) {
	t := float64(a.frame) / 60
	switch a.scene {
	case scMenu:
		a.backdrop.DrawBackdrop(screen, t)
		a.mainMenu.draw(screen, 80)
		a.hint(screen, "W/S or arrows: move    Enter: select    Esc: back")
		game.DrawText(screen, "v"+version, 14, game.ScreenH-24, 1, colMuted, false)
	case scPlay:
		a.world.Draw(screen)
	case scCredits:
		a.backdrop.DrawBackdrop(screen, t) // the clean room, not the run: no HUD behind the text
		vector.FillRect(screen, 0, 0, game.ScreenW, game.ScreenH, colCreditsShade, false)
		a.drawCredits(screen)
	case scPause:
		a.world.Draw(screen)
		vector.FillRect(screen, 0, 0, game.ScreenW, game.ScreenH, colDimmer, false)
		a.pauseMenu.draw(screen, 150)
		a.hint(screen, "W/S or arrows: move    Enter: select    Esc: resume")
	case scSettings, scBindings:
		if a.back == scPause && a.world != nil {
			a.world.Draw(screen)
			vector.FillRect(screen, 0, 0, game.ScreenW, game.ScreenH, colDimmer, false)
		} else {
			a.backdrop.DrawBackdrop(screen, t)
		}
		if a.scene == scBindings {
			a.binds.draw(screen, a)
		} else {
			a.settingsMenu.draw(screen, 120)
			a.hint(screen, "W/S: move    A/D: adjust    Enter: toggle / open    Esc: back")
		}
	}
	debugDraw(a, screen)
}

func (a *App) hint(screen *e.Image, s string) {
	game.DrawText(screen, s, game.ScreenW/2, game.ScreenH-30, 1, colMuted, true)
}

func (a *App) Layout(outsideWidth, outsideHeight int) (int, int) {
	return game.ScreenW, game.ScreenH
}

// endRun is the end of the game: the hero has walked out of the last room. The
// save is cleared (there is nothing to continue), the credits roll, and closing
// them returns to the main menu.
func (a *App) endRun() {
	a.ended = true
	a.store.clearGame()
	a.save, a.hasSave = game.SaveData{}, false
	a.confirmNew = false
	a.mainMenu.cur = 0
	a.openCredits(scMenu)
}
