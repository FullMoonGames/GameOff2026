package game

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// drawRoomHUD shows what the room wants from the player: the objective, the
// elite's health, and the rooms around this one.
func (w *World) drawRoomHUD(dst *ebiten.Image) {
	// Objective.
	obj := w.Objective()
	c := colText
	if w.DoorOpen() {
		c = colGreen
	}
	DrawText(dst, obj, ScreenW/2, 18, 1.5, c, true)

	// The key holder's health bar, with its name.
	if e := w.Elite(); e != nil {
		const bw, bh = 340.0, 12.0
		x, y := float64(ScreenW)/2-bw/2, 46.0
		vector.FillRect(dst, float32(x), float32(y), bw, bh, alpha(colSurface, 0.9), false)
		vector.FillRect(dst, float32(x), float32(y), float32(bw*max(0, e.HP)/e.MaxHP), bh, colRed, false)
		vector.StrokeRect(dst, float32(x), float32(y), bw, bh, 1.5, colYellow, false)
		keyGlyph(dst, float32(x)-26, float32(y)+6, 1, colYellow)
		label := e.el.cfg.Name
		if e.el.immune > 0 {
			label += "  (dodging)"
		} else if e.el.blocking() {
			label += "  (guarding)"
		}
		DrawText(dst, label, ScreenW/2, y+bh+6, 1.2, colText, true)
		// What the boss is doing, and what answers it.
		if hint := w.BossHint(); hint != "" {
			hc := colYellow
			if w.BossUlt != nil && int(w.T*6)%2 == 0 {
				hc = colWhite
			}
			DrawText(dst, hint, ScreenW/2, y+bh+30, 1.3, hc, true)
		}
	}
	if w.Hero.nullT > 0 {
		DrawText(dst, fmt.Sprintf("POWERS NULLIFIED  %.1f", w.Hero.nullT), ScreenW/2, 120, 1.6, colRed, true)
	}

	// The rooms: the one behind, this one and the next, joined by doors.
	x0, y0 := float64(ScreenW)-200, 96.0
	node := func(i int, label string, fill, edge color.RGBA, filled bool) {
		x := x0 + float64(i)*56
		if filled {
			vector.FillRect(dst, float32(x), float32(y0), 40, 24, fill, false)
		}
		vector.StrokeRect(dst, float32(x), float32(y0), 40, 24, 2, edge, false)
		ebitenutil.DebugPrintAt(dst, label, int(x)+6, int(y0)+4)
	}
	link := func(i int, open bool) {
		col := colRed
		if open {
			col = colGreen
		}
		vector.StrokeLine(dst, float32(x0)+float32(i)*56+40, float32(y0)+12, float32(x0)+float32(i+1)*56, float32(y0)+12, 3, col, false)
	}
	if w.Room > 1 {
		node(0, fmt.Sprintf("%d", w.Room-1), alpha(colGreen, 0.5), colGreen, true)
		link(0, true)
	}
	node(1, fmt.Sprintf("%d", w.Room), alpha(colYellow, 0.35), colYellow, true)
	link(1, w.DoorOpen())
	next := fmt.Sprintf("%d", w.Room+1)
	if w.FinalRoom() {
		next = "EXIT" // the boss's door leads out of the lab, not to another room
	}
	node(2, next, colBase, colSurface, false)
	keyCol := colSurface
	if w.HasKey {
		keyCol = colYellow
	}
	keyGlyph(dst, float32(x0)+6, float32(y0)+42, 1, keyCol)
	if w.HasKey {
		ebitenutil.DebugPrintAt(dst, "KEY", int(x0)+30, int(y0)+36)
	}
}
