package game

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

var textBuf *ebiten.Image

// bigText renders the debug font scaled up, centred on cx.
func bigText(dst *ebiten.Image, s string, cx, y float64, scale float64, c color.RGBA) {
	if textBuf == nil {
		textBuf = ebiten.NewImage(512, 16)
	}
	textBuf.Clear()
	ebitenutil.DebugPrint(textBuf, s)
	var op ebiten.DrawImageOptions
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(cx-float64(len(s))*6*scale/2, y)
	op.ColorScale.ScaleWithColor(c)
	dst.DrawImage(textBuf, &op)
}

func (w *World) drawHUD(dst *ebiten.Image, pn *painter) {
	h := w.Hero

	for _, f := range w.Floats {
		x, y, _ := pn.cam.project(f.Pos)
		ebitenutil.DebugPrintAt(dst, f.Text, int(x)-len(f.Text)*3, int(y))
	}

	// Health.
	x0, y0 := 24.0, 20.0
	bar := func(x, y, wd, ht float64, frac float64, c color.RGBA) {
		vector.FillRect(dst, float32(x), float32(y), float32(wd), float32(ht), alpha(colSurface, 0.9), false)
		vector.FillRect(dst, float32(x), float32(y), float32(wd*max(0, min(1, frac))), float32(ht), c, false)
	}
	ebitenutil.DebugPrintAt(dst, "HP", int(x0), int(y0)-2)
	bar(x0+24, y0, 250, 14, h.HP/MaxHP, colRed)

	// Five energy bars; the power each one unlocks is labelled underneath.
	ey := y0 + 28
	ebitenutil.DebugPrintAt(dst, "EN", int(x0), int(ey)-2)
	for i := range 5 {
		bx := x0 + 24 + float64(i)*52
		c := colTeal
		if h.Energy >= float64(i+1) {
			c = colSky
		}
		bar(bx, ey, 48, 14, h.Energy-float64(i), c)
	}
	powers := []struct {
		key, name string
		cost      float64
	}{{"1", "DIM", CostDimension}, {"2", "MOM", CostMomentum}, {"3", "SIZE", CostSize}, {"4", "FORCE", CostForce}}
	for _, p := range powers {
		bx := x0 + 24 + (p.cost-1)*52
		lbl := p.key + " " + p.name
		if p.cost == 4 {
			lbl = p.key + " FRC"
		}
		ready := h.Energy >= p.cost || w.TimeStop > 0
		ebitenutil.DebugPrintAt(dst, lbl, int(bx), int(ey)+18)
		if ready {
			vector.FillRect(dst, float32(bx), float32(ey)+34, 48, 3, colYellow, false)
		}
	}

	// Ult gauge: the only way to shift time.
	uy := ey + 50
	ebitenutil.DebugPrintAt(dst, "UL", int(x0), int(uy)-2)
	uc := colMauve
	if h.Ult >= MaxUlt {
		uc = mix(colMauve, colWhite, 0.5+0.5*float64(int(w.T*6)%2))
	}
	bar(x0+24, uy, 250, 14, h.Ult/MaxUlt, uc)
	if h.Ult >= MaxUlt {
		ebitenutil.DebugPrintAt(dst, "SPACE: TIME SHIFT", int(x0)+24, int(uy)+18)
	}

	// Score block.
	ebitenutil.DebugPrintAt(dst, fmt.Sprintf("AURA  %d", w.Aura), ScreenW-200, 20)
	ebitenutil.DebugPrintAt(dst, fmt.Sprintf("ROOM  %d", w.Room), ScreenW-200, 40)
	if w.Combo > 1 {
		ebitenutil.DebugPrintAt(dst, fmt.Sprintf("COMBO x%d", w.Combo), ScreenW-200, 60)
	}

	if h.Phased {
		bar(ScreenW/2-80, ScreenH-70, 160, 8, h.phaseLeft/phaseDuration, colSky)
		ebitenutil.DebugPrintAt(dst, "DIMENSION SHIFT", ScreenW/2-45, ScreenH-90)
	}
	if w.TimeStop > 0 {
		bar(ScreenW/2-120, ScreenH-70, 240, 8, w.TimeStop/4, colMauve)
		ebitenutil.DebugPrintAt(dst, "TIME STOPPED - POWERS ARE FREE", ScreenW/2-90, ScreenH-90)
	}

	if w.bannerT > 0 {
		bigText(dst, w.Banner, ScreenW/2, 150, 4, colText)
	}
	ebitenutil.DebugPrintAt(dst,
		"WASD/Arrows move   J kick (chain 3)   K throw   1 Dimension   2 Momentum   3 Size   4 Force   Space Time",
		24, ScreenH-22)
}
