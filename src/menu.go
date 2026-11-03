package main

import (
	"image/color"

	e "github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/FullMoonGames/GameOff2026/game"
)

// Menus use fixed keys on purpose, so a bad rebind can never lock the player out.
type uiInput struct{ Up, Down, Left, Right, Select, Back bool }

// repeat fires on the first press and then every few frames while held.
func repeat(keys ...e.Key) bool {
	for _, k := range keys {
		if inpututil.IsKeyJustPressed(k) {
			return true
		}
		if d := inpututil.KeyPressDuration(k); d >= 24 && d%4 == 0 {
			return true
		}
	}
	return false
}

func readUI() uiInput {
	jp := inpututil.IsKeyJustPressed
	return uiInput{
		Up:     repeat(e.KeyArrowUp, e.KeyW),
		Down:   repeat(e.KeyArrowDown, e.KeyS),
		Left:   repeat(e.KeyArrowLeft, e.KeyA),
		Right:  repeat(e.KeyArrowRight, e.KeyD),
		Select: jp(e.KeyEnter) || jp(e.KeySpace) || jp(e.KeyNumpadEnter),
		Back:   jp(e.KeyEscape),
	}
}

type menuItem struct {
	label    func() string
	disabled func() bool // nil: always enabled
	activate func()      // Enter / Space
	adjust   func(dir int)
}

func (m *menuItem) off() bool { return m.disabled != nil && m.disabled() }

type listMenu struct {
	title      string
	titleScale float64 // 0 means 3
	items      []menuItem
	cur        int
}

// update moves the cursor and fires the current item. It plays the UI sounds.
func (m *listMenu) update(a *App, in uiInput) {
	// The cursor must never rest on a disabled item (Continue with no save).
	for range m.items {
		if !m.items[m.cur].off() {
			break
		}
		m.cur = (m.cur + 1) % len(m.items)
	}
	step := 0
	if in.Up {
		step = -1
	} else if in.Down {
		step = 1
	}
	if step != 0 {
		for range m.items {
			m.cur = (m.cur + step + len(m.items)) % len(m.items)
			if !m.items[m.cur].off() {
				break
			}
		}
		a.audio.Play(game.SndUIMove)
	}
	it := &m.items[m.cur]
	switch {
	case in.Select && it.activate != nil && !it.off():
		a.audio.Play(game.SndUISelect)
		it.activate()
	case (in.Left || in.Right) && it.adjust != nil && !it.off():
		dir := 1
		if in.Left {
			dir = -1
		}
		it.adjust(dir)
		a.audio.Play(game.SndUIMove)
	}
}

func (m *listMenu) draw(dst *e.Image, top float64) {
	scale := m.titleScale
	if scale == 0 {
		scale = 3
	}
	game.DrawText(dst, m.title, game.ScreenW/2, top, scale, colText, true)
	y := top + 80 + (scale-3)*16
	for i := range m.items {
		it := &m.items[i]
		c, prefix := colMuted, "  "
		switch {
		case it.off():
			c = colDim
		case i == m.cur:
			c, prefix = colAccent, "> "
		}
		game.DrawText(dst, prefix+it.label(), game.ScreenW/2-260, y, 2, c, false)
		y += 46
	}
}

var (
	colText   = color.RGBA{205, 214, 244, 255}
	colAccent = color.RGBA{249, 226, 175, 255}
	colMuted  = color.RGBA{166, 173, 200, 255}
	colDim    = color.RGBA{88, 91, 112, 255}
)

var (
	colSurfaceA = color.RGBA{49, 50, 68, 200}
	colWhiteA   = color.RGBA{255, 255, 255, 255}
)

var colDimmer = color.RGBA{0, 0, 0, 150}
