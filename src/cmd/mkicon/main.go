// Command mkicon draws the game's icon (src/icon.png, 256 x 256, and installer/icon.ico) from the hero's own
// sprite on a dark tile with a neon rim, so there is no outside artwork in it. The
// icon is embedded in the program for the window, and winres/winres.json puts the
// same picture on the .exe (see scripts/package.ps1).
//
// Run from src/:  go run ./cmd/mkicon
package main

import (
	"bytes"
	"encoding/binary"
	"image"
	"image/color"
	"image/png"
	"log"
	"math"
	"os"
)

const size = 256

func main() {
	f, err := os.Open("game/assets/hero/Idle_Loop/S/000.png")
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	hero, err := png.Decode(f)
	if err != nil {
		log.Fatal(err)
	}

	img := image.NewNRGBA(image.Rect(0, 0, size, size))
	cyan := color.NRGBA{120, 225, 255, 255}
	base := color.NRGBA{17, 17, 27, 255}
	// A rounded tile: dark in the middle, lighter toward the top, with a cyan rim.
	const r = 44.0
	inside := func(x, y float64) (in bool, edge float64) {
		cx, cy := math.Max(r, math.Min(size-r, x)), math.Max(r, math.Min(size-r, y))
		d := math.Hypot(x-cx, y-cy)
		return d <= r, r - d
	}
	for y := range size {
		for x := range size {
			ok, edge := inside(float64(x)+0.5, float64(y)+0.5)
			if !ok {
				continue
			}
			t := float64(y) / size
			c := color.NRGBA{uint8(float64(base.R) + 26*(1-t)), uint8(float64(base.G) + 24*(1-t)), uint8(float64(base.B) + 46*(1-t)), 255}
			if edge < 6 { // the rim, brightest at the very edge
				k := 1 - edge/6
				c = color.NRGBA{
					uint8(float64(c.R)*(1-k) + float64(cyan.R)*k),
					uint8(float64(c.G)*(1-k) + float64(cyan.G)*k),
					uint8(float64(c.B)*(1-k) + float64(cyan.B)*k), 255}
			}
			img.SetNRGBA(x, y, c)
		}
	}

	// The hero, bilinearly scaled to fill most of the tile, feet near the bottom.
	b := hero.Bounds()
	scale := 205.0 / float64(b.Dy())
	w, h := int(float64(b.Dx())*scale), int(float64(b.Dy())*scale)
	ox, oy := (size-w)/2, size-h-24
	for y := range h {
		for x := range w {
			sx, sy := (float64(x)+0.5)/scale-0.5, (float64(y)+0.5)/scale-0.5
			c := sample(hero, sx, sy)
			if c.A == 0 {
				continue
			}
			dst := img.NRGBAAt(ox+x, oy+y)
			a := float64(c.A) / 255
			img.SetNRGBA(ox+x, oy+y, color.NRGBA{
				uint8(float64(c.R)*a + float64(dst.R)*(1-a)),
				uint8(float64(c.G)*a + float64(dst.G)*(1-a)),
				uint8(float64(c.B)*a + float64(dst.B)*(1-a)), 255})
		}
	}

	out, err := os.Create("icon.png")
	if err != nil {
		log.Fatal(err)
	}
	defer out.Close()
	if err := png.Encode(out, img); err != nil {
		log.Fatal(err)
	}

	// The .ico for the installer: the same picture at the sizes Windows asks for.
	if err := os.WriteFile("../installer/icon.ico", ico(img, 256, 128, 64, 48, 32, 24, 16), 0o644); err != nil {
		log.Fatal(err)
	}
}

// sample reads img at a fractional position with bilinear filtering, premultiplied so
// the transparent edge does not darken the outline.
func sample(img image.Image, x, y float64) color.NRGBA {
	b := img.Bounds()
	x0, y0 := int(math.Floor(x)), int(math.Floor(y))
	fx, fy := x-float64(x0), y-float64(y0)
	var r, g, bl, a float64
	for j := 0; j < 2; j++ {
		for i := 0; i < 2; i++ {
			px, py := min(max(x0+i, 0), b.Dx()-1), min(max(y0+j, 0), b.Dy()-1)
			wgt := (1 - math.Abs(float64(i)-fx)) * (1 - math.Abs(float64(j)-fy))
			cr, cg, cb, ca := img.At(b.Min.X+px, b.Min.Y+py).RGBA() // premultiplied, 16-bit
			r, g, bl, a = r+wgt*float64(cr), g+wgt*float64(cg), bl+wgt*float64(cb), a+wgt*float64(ca)
		}
	}
	if a < 1 {
		return color.NRGBA{}
	}
	return color.NRGBA{uint8(r / a * 255), uint8(g / a * 255), uint8(bl / a * 255), uint8(a / 65535 * 255)}
}

// ico packs img at each size into one .ico file (each image stored as a PNG, which
// Windows Vista and later read).
func ico(img *image.NRGBA, sizes ...int) []byte {
	var blobs [][]byte
	for _, n := range sizes {
		var b bytes.Buffer
		if err := png.Encode(&b, shrink(img, n)); err != nil {
			log.Fatal(err)
		}
		blobs = append(blobs, b.Bytes())
	}
	var out bytes.Buffer
	w := func(v any) { _ = binary.Write(&out, binary.LittleEndian, v) }
	w(uint16(0)) // reserved
	w(uint16(1)) // type: icon
	w(uint16(len(sizes)))
	offset := 6 + 16*len(sizes)
	for i, n := range sizes {
		d := byte(n)
		if n >= 256 {
			d = 0 // 0 means 256
		}
		out.Write([]byte{d, d, 0, 0}) // width, height, colours, reserved
		w(uint16(1))                  // planes
		w(uint16(32))                 // bits per pixel
		w(uint32(len(blobs[i])))
		w(uint32(offset))
		offset += len(blobs[i])
	}
	for _, b := range blobs {
		out.Write(b)
	}
	return out.Bytes()
}

// shrink scales img down to n x n by averaging the pixels each new one covers
// (premultiplied, so the transparent corners do not darken the edge).
func shrink(img *image.NRGBA, n int) *image.NRGBA {
	if n == img.Bounds().Dx() {
		return img
	}
	out := image.NewNRGBA(image.Rect(0, 0, n, n))
	k := float64(img.Bounds().Dx()) / float64(n)
	for y := range n {
		for x := range n {
			x0, x1 := int(float64(x)*k), int(float64(x+1)*k)
			y0, y1 := int(float64(y)*k), int(float64(y+1)*k)
			var r, g, b, a, cnt float64
			for yy := y0; yy < y1; yy++ {
				for xx := x0; xx < x1; xx++ {
					c := img.NRGBAAt(xx, yy)
					al := float64(c.A) / 255
					r, g, b, a, cnt = r+float64(c.R)*al, g+float64(c.G)*al, b+float64(c.B)*al, a+al, cnt+1
				}
			}
			if a == 0 || cnt == 0 {
				continue
			}
			out.SetNRGBA(x, y, color.NRGBA{uint8(r / a), uint8(g / a), uint8(b / a), uint8(a / cnt * 255)})
		}
	}
	return out
}
