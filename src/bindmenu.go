package main

import (
	e "github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/FullMoonGames/GameOff2026/game"
)

// bindMenu is the key-binding editor: one row per action with two key slots.
type bindMenu struct {
	cur       int
	col       int
	listening bool // waiting for the new key
}

const (
	rowReset = int(actCount)
	rowBack  = int(actCount) + 1
	bindRows = int(actCount) + 2
)

// update returns true when the player leaves the screen.
func (b *bindMenu) update(a *App, in uiInput) (leave bool) {
	set := &a.settings
	if b.listening {
		if in.Back {
			b.listening = false
			a.audio.Play(game.SndUIBack)
			return false
		}
		for _, k := range inpututil.AppendJustPressedKeys(nil) {
			set.Bindings.set(Action(b.cur), b.col, k)
			b.listening = false
			a.audio.Play(game.SndUISelect)
			a.store.saveSettings(*set)
			break
		}
		return false
	}

	switch {
	case in.Up:
		b.cur = (b.cur - 1 + bindRows) % bindRows
		a.audio.Play(game.SndUIMove)
	case in.Down:
		b.cur = (b.cur + 1) % bindRows
		a.audio.Play(game.SndUIMove)
	case in.Left:
		b.col = 0
	case in.Right:
		b.col = 1
	case inpututil.IsKeyJustPressed(e.KeyBackspace) || inpututil.IsKeyJustPressed(e.KeyDelete):
		if b.cur < rowReset {
			set.Bindings[b.cur][b.col] = keyNone
			a.store.saveSettings(*set)
		}
	case in.Select:
		a.audio.Play(game.SndUISelect)
		switch {
		case b.cur < rowReset:
			b.listening = true
		case b.cur == rowReset:
			set.Bindings = defaultBindings()
			a.store.saveSettings(*set)
		default:
			return true
		}
	}
	return in.Back
}

func (b *bindMenu) draw(dst *e.Image, a *App) {
	game.DrawText(dst, "KEY BINDINGS", game.ScreenW/2, 36, 3, colText, true)
	const x0, top, rowH = 250.0, 100.0, 30.0
	for i := range bindRows {
		y := top + float64(i)*rowH
		sel := i == b.cur
		c := colMuted
		if sel {
			c = colAccent
			vector.FillRect(dst, float32(x0-16), float32(y-4), 780, float32(rowH-2), colSurfaceA, false)
		}
		switch {
		case i < rowReset:
			game.DrawText(dst, actionNames[i], x0, y, 1.5, c, false)
			for s := range slotCount {
				label := keyLabel(a.settings.Bindings[i][s])
				cc := c
				if sel && b.col == s {
					cc = colWhiteA
					label = "[" + label + "]"
					if b.listening {
						label = "[press a key]"
					}
				}
				game.DrawText(dst, label, x0+400+float64(s)*190, y, 1.5, cc, false)
			}
		case i == rowReset:
			game.DrawText(dst, "Reset to defaults", x0, y+6, 1.5, c, false)
		default:
			game.DrawText(dst, "Back", x0, y+6, 1.5, c, false)
		}
	}
	game.DrawText(dst, "Left/Right: slot   Enter: rebind   Backspace: clear   Esc: back",
		game.ScreenW/2, game.ScreenH-30, 1, colMuted, true)
}
