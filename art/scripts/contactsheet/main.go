// Zoomed contact sheet: one row per clip, N evenly spaced frames, cropped on the hero, 2x.
// usage: go run main.go <render_dir> <dir> <out.png> <cols> clip1 clip2 ...
package main

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"sort"
	"strconv"
)

func main() {
	root, dir, out := os.Args[1], os.Args[2], os.Args[3]
	cols, _ := strconv.Atoi(os.Args[4])
	clips := os.Args[5:]
	crop := image.Rect(30, 14, 130, 138) // 100 x 124 around the hero
	const z = 2
	cw, ch := crop.Dx()*z, crop.Dy()*z
	sheet := image.NewRGBA(image.Rect(0, 0, cols*cw, len(clips)*ch))
	draw.Draw(sheet, sheet.Bounds(), &image.Uniform{color.RGBA{38, 40, 52, 255}}, image.Point{}, draw.Src)
	for r, c := range clips {
		files, _ := filepath.Glob(filepath.Join(root, c, dir, "*.png"))
		sort.Strings(files)
		fmt.Println(c, len(files), "frames")
		for i := 0; i < cols && len(files) > 0; i++ {
			idx := 0
			if cols > 1 {
				idx = i * (len(files) - 1) / (cols - 1)
			}
			f, err := os.Open(files[idx])
			if err != nil {
				continue
			}
			img, err := png.Decode(f)
			f.Close()
			if err != nil {
				continue
			}
			for y := 0; y < ch; y++ {
				for x := 0; x < cw; x++ {
					p := img.At(crop.Min.X+x/z, crop.Min.Y+y/z)
					if _, _, _, a := p.RGBA(); a > 0 {
						// composite over the background
						br, bg, bb, _ := sheet.At(i*cw+x, r*ch+y).RGBA()
						pr, pg, pb, pa := p.RGBA()
						k := pa
						sheet.Set(i*cw+x, r*ch+y, color.RGBA64{
							uint16((pr*0xffff + br*(0xffff-k)) / 0xffff),
							uint16((pg*0xffff + bg*(0xffff-k)) / 0xffff),
							uint16((pb*0xffff + bb*(0xffff-k)) / 0xffff), 0xffff})
					}
				}
			}
		}
	}
	o, _ := os.Create(out)
	defer o.Close()
	png.Encode(o, sheet)
}
