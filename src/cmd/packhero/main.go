// Command packhero copies the hero clips the game uses out of the full
// catalogue (art/render, git-ignored) into the game's asset folder, cropped to
// one tight box so the sprites take less memory. It also records, per clip, the
// frame where the body reaches furthest sideways (the contact frame of a punch).
//
// Run from src/:
//
//	go run ./cmd/packhero                      (art/render_hero -> game/assets/hero, the white hero)
//	go run ./cmd/packhero -foe                 (art/render_foe -> game/assets/foe, the red enemies)
//	go run ./cmd/packhero -drone               (art/render_drone -> game/assets/drone, the two drones)
//	go run ./cmd/packhero -boss                (art/render_boss -> game/assets/boss, the boss)
//	go run ./cmd/packhero -in X -out Y
//
// The clip list is in the `clips` variable: edit it and run again. See
// art/ANIMATION.md section 11 and art/DECISIONS.md D-050.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"sort"
)

// clips is every clip the game plays, in the order they are loaded.
var clips = []string{
	"Idle_Loop", "Walk_Loop", "Hit_Chest",
	"Spell_Simple_Enter", "Push_Loop", "PickUp_Table", "Interact", "Punch_Jab", "Punch_Cross", "Pistol_Shoot",
}

// foeClips is every clip the enemies play (the red model, D-053).
var foeClips = []string{
	"Idle_Loop", "Walk_Loop", "Jog_Fwd_Loop", "Hit_Chest", "Punch_Jab",
	"Pistol_Idle_Loop", "Pistol_Shoot", "Spell_Simple_Shoot", "Spell_Simple_Enter", "Sword_Attack",
}

type manifest struct {
	Frame          int                  `json:"frame"`
	Anchor         [2]float64           `json:"anchor"`
	PixelsPerMetre float64              `json:"pixels_per_metre"`
	HeroHeightM    float64              `json:"hero_height_m"`
	Elevation      float64              `json:"elevation_deg"`
	ViewMetres     float64              `json:"view_metres"`
	Dirs           []string             `json:"dirs"`
	Clips          map[string]clipEntry `json:"clips"`
}

type clipEntry struct {
	Frames  int     `json:"frames"`
	FPS     float64 `json:"fps"`
	Loop    bool    `json:"loop"`
	Contact int     `json:"contact"`
}

func load(path string) image.Image {
	f, err := os.Open(path)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		log.Fatal(err)
	}
	return img
}

func bounds(img image.Image) (r image.Rectangle) {
	b := img.Bounds()
	// A literal, not image.Rect: Rect swaps inverted corners and would start full-frame.
	r = image.Rectangle{Min: b.Max, Max: b.Min}
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if _, _, _, a := img.At(x, y).RGBA(); a > 0x4000 { // about a quarter opaque: ignores stray faint pixels at the edges
				r.Min.X, r.Min.Y = min(r.Min.X, x), min(r.Min.Y, y)
				r.Max.X, r.Max.Y = max(r.Max.X, x+1), max(r.Max.Y, y+1)
			}
		}
	}
	return
}

func main() {
	in := flag.String("in", "../art/render_hero", "rendered folder (the white hero)")
	out := flag.String("out", "game/assets/hero", "folder the game loads sprites from")
	foe := flag.Bool("foe", false, "pack the enemy set (art/render_foe -> game/assets/foe) instead of the hero")
	drone := flag.Bool("drone", false, "pack the drone set (art/render_drone -> game/assets/drone), every clip in its manifest")
	boss := flag.Bool("boss", false, "pack the boss (art/render_boss -> game/assets/boss), every clip in its manifest")
	flag.Parse()
	if *boss {
		if *in == "../art/render_hero" {
			*in = "../art/render_boss"
		}
		if *out == "game/assets/hero" {
			*out = "game/assets/boss"
		}
	}
	if *foe {
		clips = foeClips
		if *in == "../art/render_hero" {
			*in = "../art/render_foe"
		}
		if *out == "game/assets/hero" {
			*out = "game/assets/foe"
		}
	}
	if *drone {
		if *in == "../art/render_hero" {
			*in = "../art/render_drone"
		}
		if *out == "game/assets/hero" {
			*out = "game/assets/drone"
		}
	}

	var m manifest
	raw, err := os.ReadFile(filepath.Join(*in, "manifest.json"))
	if err != nil {
		log.Fatal(err)
	}
	if err := json.Unmarshal(raw, &m); err != nil {
		log.Fatal(err)
	}
	if *drone || *boss {
		clips = nil
		for name := range m.Clips {
			clips = append(clips, name)
		}
		sort.Strings(clips)
	}

	// Pass 1: the union of everything drawn, over every frame of every clip and direction.
	union := image.Rectangle{Min: image.Pt(1<<20, 1<<20), Max: image.Pt(-1<<20, -1<<20)}
	for _, c := range clips {
		if _, ok := m.Clips[c]; !ok {
			log.Fatalf("clip %s is not in the catalogue", c)
		}
		for _, d := range m.Dirs {
			files, _ := filepath.Glob(filepath.Join(*in, c, d, "*.png"))
			for _, f := range files {
				b := bounds(load(f))
				union.Min.X, union.Min.Y = min(union.Min.X, b.Min.X), min(union.Min.Y, b.Min.Y)
				union.Max.X, union.Max.Y = max(union.Max.X, b.Max.X), max(union.Max.Y, b.Max.Y)
			}
		}
	}
	const pad = 2
	union = union.Inset(-pad).Intersect(image.Rect(0, 0, m.Frame, m.Frame))
	fmt.Printf("crop box %v (%d x %d of %d)\n", union, union.Dx(), union.Dy(), m.Frame)

	// Pass 2: write the cropped frames and measure the contact frame (east facing).
	om := m
	om.Frame = max(union.Dx(), union.Dy())
	om.Anchor = [2]float64{m.Anchor[0] - float64(union.Min.X), m.Anchor[1] - float64(union.Min.Y)}
	om.Clips = map[string]clipEntry{}
	total := 0
	for _, c := range clips {
		ce := m.Clips[c]
		widest := 0
		for _, d := range m.Dirs {
			files, _ := filepath.Glob(filepath.Join(*in, c, d, "*.png"))
			sort.Strings(files)
			if len(files) != ce.Frames {
				log.Fatalf("%s/%s has %d frames, manifest says %d", c, d, len(files), ce.Frames)
			}
			dst := filepath.Join(*out, c, d)
			if err := os.MkdirAll(dst, 0o755); err != nil {
				log.Fatal(err)
			}
			best := 0
			for i, f := range files {
				img := load(f)
				if d == "E" {
					if w := bounds(img).Dx(); w > best {
						best, widest = w, i
					}
				}
				crop := image.NewNRGBA(image.Rect(0, 0, union.Dx(), union.Dy()))
				for y := 0; y < union.Dy(); y++ {
					for x := 0; x < union.Dx(); x++ {
						crop.Set(x, y, img.At(union.Min.X+x, union.Min.Y+y))
					}
				}
				o, err := os.Create(filepath.Join(dst, filepath.Base(f)))
				if err != nil {
					log.Fatal(err)
				}
				if err := png.Encode(o, crop); err != nil {
					log.Fatal(err)
				}
				o.Close()
				total++
			}
		}
		ce.Contact = widest
		om.Clips[c] = ce
		fmt.Printf("%-20s %2d frames at %.0f fps, contact frame %d (%.2f s)\n", c, ce.Frames, ce.FPS, widest, float64(widest)/ce.FPS)
	}
	data, _ := json.MarshalIndent(om, "", " ")
	if err := os.WriteFile(filepath.Join(*out, "manifest.json"), data, 0o644); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("wrote %d frames to %s\n", total, *out)
}
