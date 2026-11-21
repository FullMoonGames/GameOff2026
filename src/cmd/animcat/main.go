// Command animcat plays the rendered animation catalogue (art/render) so every clip can be
// judged before any is chosen or edited. See art/ANIMATION.md.
//
//	cd src
//	go run ./cmd/animcat                       # overview of all clips
//	go run ./cmd/animcat -clip Punch_Cross     # open one clip
//
// Overview: arrows select a clip, Enter opens it, Q quits.
// Detail:   Left/Right change clip, Up/Down turn the hero, Space pauses, comma/period step a frame,
// minus/equals halve/double the speed, 0 resets it, Esc goes back.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"
	"math"
	"os"
	"path/filepath"
	"sort"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	screenW, screenH = 1280, 720
	topBar           = 24
	cols, rows       = 9, 5
)

// The eight facings, in turning order. The last three are the rendered NE, E and SE mirrored.
var facings = []struct {
	name   string // shown on screen
	render string // rendered folder to read
	flip   bool
}{
	{"S", "S", false}, {"SE", "SE", false}, {"E", "E", false}, {"NE", "NE", false},
	{"N", "N", false}, {"NW", "NE", true}, {"W", "E", true}, {"SW", "SE", true},
}

type clipInfo struct {
	Frames int     `json:"frames"`
	FPS    float64 `json:"fps"`
	Loop   bool    `json:"loop"`
}

type manifest struct {
	Frame  int                 `json:"frame"`
	Anchor [2]float64          `json:"anchor"`
	PPM    float64             `json:"pixels_per_metre"`
	HeroM  float64             `json:"hero_height_m"`
	Clips  map[string]clipInfo `json:"clips"`
}

// frameSet holds the frames of one clip in one rendered direction. Entries stay nil until
// they have been decoded and uploaded.
type frameSet struct{ frames []*ebiten.Image }

type job struct {
	key, path string
	idx       int
}

type decoded struct {
	key string
	idx int
	img image.Image // nil if the file is missing
}

type game struct {
	root  string
	m     manifest
	names []string
	sets  map[string]*frameSet
	jobs  chan job
	done  chan decoded

	clock  float64 // overview animation time
	sel    int
	detail bool
	face   int
	t      float64 // detail animation time
	speed  float64
	paused bool

	shot       string // screenshot path for -shot
	shotFrame  int
	saveShot   bool
	frameCount int
}

// screenshot writes the current frame to the -shot path and quits, so the viewer can be
// checked without a person looking at it.
func (g *game) screenshot(dst *ebiten.Image) {
	pix := make([]byte, 4*screenW*screenH)
	dst.ReadPixels(pix)
	img := &image.RGBA{Pix: pix, Stride: 4 * screenW, Rect: image.Rect(0, 0, screenW, screenH)}
	f, err := os.Create(g.shot)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		log.Fatal(err)
	}
	os.Exit(0)
}

func main() {
	dir := flag.String("dir", filepath.Join("..", "art", "render"), "rendered catalogue folder")
	clip := flag.String("clip", "", "open this clip straight away")
	face := flag.String("face", "S", "starting facing (S SE E NE N NW W SW)")
	shot := flag.String("shot", "", "save a screenshot to this file and exit (for checking)")
	flag.Parse()

	g := &game{root: *dir, sets: map[string]*frameSet{}, speed: 1,
		jobs: make(chan job, 8192), done: make(chan decoded, 512), shot: *shot, shotFrame: 150}
	raw, err := os.ReadFile(filepath.Join(g.root, "manifest.json"))
	if err != nil {
		log.Fatalf("no catalogue at %s (render it first, see art/ANIMATION.md): %v", g.root, err)
	}
	if err := json.Unmarshal(raw, &g.m); err != nil {
		log.Fatal(err)
	}
	for n := range g.m.Clips {
		g.names = append(g.names, n)
	}
	sort.Strings(g.names)
	for i, f := range facings {
		if f.name == *face {
			g.face = i
		}
	}
	for i, n := range g.names {
		if n == *clip {
			g.sel, g.detail = i, true
		}
	}
	for range 4 {
		go g.worker()
	}

	ebiten.SetWindowSize(screenW, screenH)
	ebiten.SetWindowTitle("Animation catalogue")
	if err := ebiten.RunGame(g); err != nil {
		log.Fatal(err)
	}
}

// worker decodes PNGs off the main goroutine; Update uploads them.
func (g *game) worker() {
	for j := range g.jobs {
		var img image.Image
		if f, err := os.Open(j.path); err == nil {
			img, _ = png.Decode(f)
			f.Close()
		}
		g.done <- decoded{j.key, j.idx, img}
	}
}

// set returns the frames of a clip in a rendered direction, queueing the load on first use.
func (g *game) set(clip, dir string) *frameSet {
	key := clip + "/" + dir
	if s, ok := g.sets[key]; ok {
		return s
	}
	n := g.m.Clips[clip].Frames
	s := &frameSet{frames: make([]*ebiten.Image, n)}
	g.sets[key] = s
	go func() {
		for i := range n {
			g.jobs <- job{key, filepath.Join(g.root, clip, dir, fmt.Sprintf("%03d.png", i)), i}
		}
	}()
	return s
}

func frameAt(c clipInfo, t float64) int {
	n := c.Frames
	i := int(math.Floor(t * c.FPS))
	if c.Loop {
		return (i%n + n) % n
	}
	// One-shots play once, then hold the last frame for half a second before repeating.
	cycle := n + int(c.FPS/2)
	return min((i%cycle+cycle)%cycle, n-1)
}

func (g *game) Update() error {
	// Upload what the workers have decoded, a bounded amount per tick.
	for range 80 {
		select {
		case d := <-g.done:
			if d.img != nil {
				if s := g.sets[d.key]; s != nil {
					s.frames[d.idx] = ebiten.NewImageFromImage(d.img)
				}
			}
		default:
		}
	}
	g.clock += 1.0 / 60
	g.frameCount++
	if g.shot != "" && g.frameCount >= g.shotFrame {
		g.saveShot = true
	}

	if g.detail {
		g.updateDetail()
	} else if g.updateOverview() {
		return ebiten.Termination
	}
	return nil
}

func (g *game) updateOverview() (quit bool) {
	move := func(k ebiten.Key, d int) {
		if inpututil.IsKeyJustPressed(k) {
			g.sel = max(0, min(len(g.names)-1, g.sel+d))
		}
	}
	move(ebiten.KeyArrowLeft, -1)
	move(ebiten.KeyArrowRight, 1)
	move(ebiten.KeyArrowUp, -cols)
	move(ebiten.KeyArrowDown, cols)
	if x, y := ebiten.CursorPosition(); inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		tw, th := screenW/cols, (screenH-topBar)/rows
		if y >= topBar {
			if i := (y-topBar)/th*cols + x/tw; i < len(g.names) {
				g.sel = i
				g.detail, g.t = true, 0
			}
		}
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		g.detail, g.t = true, 0
	}
	return inpututil.IsKeyJustPressed(ebiten.KeyQ) || inpututil.IsKeyJustPressed(ebiten.KeyEscape)
}

func (g *game) updateDetail() {
	c := g.m.Clips[g.names[g.sel]]
	pressed := inpututil.IsKeyJustPressed
	if pressed(ebiten.KeyEscape) {
		g.detail = false
		return
	}
	if pressed(ebiten.KeyArrowLeft) {
		g.sel, g.t = (g.sel+len(g.names)-1)%len(g.names), 0
	}
	if pressed(ebiten.KeyArrowRight) {
		g.sel, g.t = (g.sel+1)%len(g.names), 0
	}
	if pressed(ebiten.KeyArrowUp) {
		g.face = (g.face + 1) % len(facings)
	}
	if pressed(ebiten.KeyArrowDown) {
		g.face = (g.face + len(facings) - 1) % len(facings)
	}
	if pressed(ebiten.KeySpace) {
		g.paused = !g.paused
	}
	if pressed(ebiten.KeyComma) {
		g.paused, g.t = true, g.t-1/c.FPS
	}
	if pressed(ebiten.KeyPeriod) {
		g.paused, g.t = true, g.t+1/c.FPS
	}
	if pressed(ebiten.KeyMinus) {
		g.speed = max(0.125, g.speed/2)
	}
	if pressed(ebiten.KeyEqual) {
		g.speed = min(8, g.speed*2)
	}
	if pressed(ebiten.Key0) {
		g.speed = 1
	}
	if !g.paused {
		g.t += g.speed / 60
	}
}

// sprite draws one frame with the hero's feet at (x, y), scaled by k, in facing index fi.
// It falls back to an earlier frame that has loaded, so a clip shows while it streams in.
func (g *game) sprite(dst *ebiten.Image, clip string, fi, frame int, x, y, k float64) {
	f := facings[fi]
	s := g.set(clip, f.render)
	for ; frame >= 0 && s.frames[frame] == nil; frame-- {
	}
	if frame < 0 {
		return
	}
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Translate(-g.m.Anchor[0], -g.m.Anchor[1])
	sx := k
	if f.flip {
		sx = -k
	}
	op.GeoM.Scale(sx, k)
	op.GeoM.Translate(x, y)
	dst.DrawImage(s.frames[frame], op)
}

var (
	bg     = color.RGBA{18, 18, 30, 255}
	panel  = color.RGBA{30, 30, 50, 255}
	accent = color.RGBA{0, 220, 255, 255}
	floor  = color.RGBA{70, 70, 110, 255}
)

func (g *game) Draw(dst *ebiten.Image) {
	dst.Fill(bg)
	if g.detail {
		g.drawDetail(dst)
	} else {
		g.drawOverview(dst)
	}
	if g.saveShot {
		g.screenshot(dst)
	}
}

func (g *game) drawOverview(dst *ebiten.Image) {
	ebitenutil.DebugPrintAt(dst, fmt.Sprintf("Animation catalogue: %d clips    arrows select, Enter or click opens, Q quits",
		len(g.names)), 8, 4)
	tw, th := screenW/cols, (screenH-topBar)/rows
	k := 0.8
	for i, n := range g.names {
		x0, y0 := (i%cols)*tw, topBar+(i/cols)*th
		if i == g.sel {
			vector.FillRect(dst, float32(x0+1), float32(y0+1), float32(tw-2), float32(th-2), panel, false)
			vector.StrokeRect(dst, float32(x0+1), float32(y0+1), float32(tw-2), float32(th-2), 2, accent, false)
		}
		c := g.m.Clips[n]
		cx, cy := float64(x0+tw/2), float64(y0)+4+g.m.Anchor[1]*k
		g.sprite(dst, n, 0, frameAt(c, g.clock), cx, cy, k)
		label := n
		if len(label) > 23 {
			label = label[:23]
		}
		ebitenutil.DebugPrintAt(dst, label, x0+3, y0+th-16)
	}
}

func (g *game) drawDetail(dst *ebiten.Image) {
	name := g.names[g.sel]
	c := g.m.Clips[name]
	fr := frameAt(c, g.t)
	length := float64(c.Frames) / c.FPS

	// Big view.
	const bigK = 3.0
	bx, by := 380.0, 610.0
	vector.StrokeLine(dst, float32(bx-200), float32(by), float32(bx+200), float32(by), 2, floor, false)
	g.sprite(dst, name, g.face, fr, bx, by, bigK)

	// Turnaround strip at the size the hero will have in game (about 0.71 of the frame).
	gameK := 80 / (g.m.HeroM * g.m.PPM)
	ebitenutil.DebugPrintAt(dst, "All eight facings at game size (hero is 80 units tall)", 650, 440)
	for i := range facings {
		x := 690.0 + float64(i%4)*140
		y := 560.0 + float64(i/4)*130
		vector.StrokeLine(dst, float32(x-50), float32(y), float32(x+50), float32(y), 1, floor, false)
		g.sprite(dst, name, i, fr, x, y, gameK)
		if i == g.face {
			vector.StrokeRect(dst, float32(x-60), float32(y-100), 120, 112, 2, accent, false)
		}
		ebitenutil.DebugPrintAt(dst, facings[i].name, int(x)-6, int(y)-98)
	}

	state := "playing"
	if g.paused {
		state = "paused"
	}
	loop := "one-shot"
	if c.Loop {
		loop = "loop"
	}
	info := fmt.Sprintf("%s  (%d of %d)\n\nframe %d / %d\nrendered at %.0f fps, %s\nlength %.2f s at 1x, %.0f ms at %.3gx\n"+
		"facing %s   %s\n\n"+
		"Game timings for comparison: kick cooldown 180 ms, throw 150 ms,\ndash 130 ms, hurt immunity 600 ms.",
		name, g.sel+1, len(g.names), fr+1, c.Frames, c.FPS, loop, length, length/g.speed*1000, g.speed,
		facings[g.face].name, state)
	ebitenutil.DebugPrintAt(dst, info, 650, 20)
	ebitenutil.DebugPrintAt(dst, "Left/Right clip   Up/Down turn   Space pause   , . step   - = speed   0 reset   Esc back", 20, screenH-20)
}

func (g *game) Layout(int, int) (int, int) { return screenW, screenH }
