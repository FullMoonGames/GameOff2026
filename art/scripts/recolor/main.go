// recolor makes a recoloured copy of the base character's body texture: the skin
// takes the given colour (keeping the muscle shading), the shorts stay as they are.
//
//	go run ./art/scripts/recolor <in.png> <out.png> <r> <g> <b>     (colour 0-255 each)
//
// Used for the white hero and the red enemies (art/DECISIONS.md D-053).
package main

import (
	"fmt"
	"image"
	"image/color"
	"image/png"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) != 6 {
		fmt.Println("usage: recolor in.png out.png r g b")
		os.Exit(2)
	}
	var t [3]float64
	for i := range t {
		v, err := strconv.Atoi(os.Args[3+i])
		if err != nil {
			panic(err)
		}
		t[i] = float64(v) / 255
	}
	f, err := os.Open(os.Args[1])
	if err != nil {
		panic(err)
	}
	src, err := png.Decode(f)
	f.Close()
	if err != nil {
		panic(err)
	}
	b := src.Bounds()
	dst := image.NewNRGBA(b)
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r, g, bl, a := src.At(x, y).RGBA()
			fr, fg, fb := float64(r)/65535, float64(g)/65535, float64(bl)/65535
			mx, mn := max(fr, fg, fb), min(fr, fg, fb)
			sat := 0.0
			if mx > 0 {
				sat = (mx - mn) / mx
			}
			lum := 0.299*fr + 0.587*fg + 0.114*fb
			if sat < 0.18 { // the grey shorts and trim stay
				dst.Set(x, y, color.NRGBA{uint8(fr * 255), uint8(fg * 255), uint8(fb * 255), uint8(a >> 8)})
				continue
			}
			// Skin: the colour, shaded by how light or dark the original was there.
			s := min(1, max(0, (lum-0.25)/0.45))
			k := 0.62 + 0.45*s
			dst.Set(x, y, color.NRGBA{uint8(min(1, t[0]*k) * 255), uint8(min(1, t[1]*k) * 255), uint8(min(1, t[2]*k) * 255), uint8(a >> 8)})
		}
	}
	out, err := os.Create(os.Args[2])
	if err != nil {
		panic(err)
	}
	defer out.Close()
	if err := png.Encode(out, dst); err != nil {
		panic(err)
	}
}
