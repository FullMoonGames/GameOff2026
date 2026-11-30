package game

import (
	"fmt"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

var textBuf *ebiten.Image

// DrawText renders the debug font scaled up. x is the left edge, or the
// centre when center is set. Lines longer than 85 characters are cut.
func DrawText(dst *ebiten.Image, s string, x, y, scale float64, c color.RGBA, center bool) {
	if textBuf == nil {
		textBuf = ebiten.NewImage(512, 16)
	}
	if len(s) > 85 {
		s = s[:85]
	}
	textBuf.Clear()
	ebitenutil.DebugPrint(textBuf, s)
	var op ebiten.DrawImageOptions
	op.GeoM.Scale(scale, scale)
	if center {
		x -= float64(len(s)) * 6 * scale / 2
	}
	op.GeoM.Translate(x, y)
	op.ColorScale.ScaleWithColor(c)
	dst.DrawImage(textBuf, &op)
}

func bigText(dst *ebiten.Image, s string, cx, y float64, scale float64, c color.RGBA) {
	DrawText(dst, s, cx, y, scale, c, true)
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
	bar(x0+24, y0, 250, 14, h.HP/bal.Hero.MaxHP, colRed)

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
		label string
		cost  float64
	}{{"Spc DIM", bal.Powers.Dimension.Cost}, {"2 MOM", bal.Powers.Momentum.Cost}, {"3 SIZE", bal.Powers.Size.Cost}, {"4 GRAV", bal.Powers.Gravity.Cost}}
	for i, p := range powers {
		bx := x0 + 24 + float64(i)*52
		ebitenutil.DebugPrintAt(dst, p.label, int(bx), int(ey)+18)
		if h.Energy >= p.cost {
			vector.FillRect(dst, float32(bx), float32(ey)+34, 48, 3, colYellow, false)
		}
	}

	// Ult gauge: the only way to shift time.
	uy := ey + 50
	ebitenutil.DebugPrintAt(dst, "UL", int(x0), int(uy)-2)
	uc := colMauve
	if h.Ult >= bal.Hero.MaxUlt {
		uc = mix(colMauve, colWhite, 0.5+0.5*float64(int(w.T*6)%2))
	}
	bar(x0+24, uy, 250, 14, h.Ult/bal.Hero.MaxUlt, uc)
	if h.Ult >= bal.Hero.MaxUlt {
		ebitenutil.DebugPrintAt(dst, "5: 4D SHIFT", int(x0)+24, int(uy)+18)
	}

	// Aura meter: fills with combos, speeds up energy and ult, falls when hit.
	ay := uy + 38
	ebitenutil.DebugPrintAt(dst, "AU", int(x0), int(ay)-2)
	ac := mix(colPeach, colYellow, w.auraFrac())
	bar(x0+24, ay, 250, 14, w.auraFrac(), ac)
	ebitenutil.DebugPrintAt(dst, fmt.Sprintf("x%.1f regen", 1+bal.Aura.RegenBonus*w.auraFrac()), int(x0)+24, int(ay)+18)

	// Score block.
	ebitenutil.DebugPrintAt(dst, fmt.Sprintf("SCORE %d", w.Aura), ScreenW-200, 20)
	ebitenutil.DebugPrintAt(dst, fmt.Sprintf("ROOM  %d", w.Room), ScreenW-200, 40)
	if w.Combo > 1 {
		ebitenutil.DebugPrintAt(dst, fmt.Sprintf("COMBO x%d", w.Combo), ScreenW-200, 60)
	}

	w.drawRoomHUD(dst)

	if h.Phased {
		msg := "DIMENSION SHIFT: " + h.Surf.String() + " - press Space to leave"
		ebitenutil.DebugPrintAt(dst, msg, ScreenW/2-len(msg)*3, ScreenH-90)
		bar(ScreenW/2-80, ScreenH-70, 160, 8, h.Energy/bal.Hero.MaxEnergy, colSky)
	}
	if w.TimeStop > 0 {
		bar(ScreenW/2-120, ScreenH-70, 240, 8, w.TimeStop/bal.Powers.Time.Duration, colSky)
		ebitenutil.DebugPrintAt(dst, "4D SHIFT - TIME IS STOPPED", ScreenW/2-78, ScreenH-90)
	}

	if w.bannerT > 0 {
		bigText(dst, w.Banner, ScreenW/2, 150, 4, colText)
	}
	if w.Over {
		bigText(dst, "ENTER: retry room    ESC: menu", ScreenW/2, 230, 2, colText)
	}
	ebitenutil.DebugPrintAt(dst,
		"Space Dimension (+dir = surface, +Shift = space ahead)  C Dash  2 Momentum (+Shift pulls)  3 Size  4 Gravity (+Shift = anti)  5 4D shift  Esc pause",
		24, ScreenH-22)
}
