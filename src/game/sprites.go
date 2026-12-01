package game

import (
	"embed"
	"encoding/json"
	"image"
	"image/png"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"sync"

	"github.com/hajimehoshi/ebiten/v2"
)

// Character sprites: pre-rendered frames of a 3D model (see art/ANIMATION.md and
// art/DECISIONS.md). The hero is the white model and the enemies are the same model
// in red (D-053). They are loaded in the background and the game keeps drawing the
// procedural figure until a clip is ready, or for good if there are no sprites at
// all (a clean checkout without the packed assets).
//
// Sprites come from, in order:
//  1. the folder named by GAMEOFF_SPRITES: it holds hero/, foe/ and drone/ packed folders
//     (a single packed folder or a render folder is read as the hero's)
//  2. the assets folder embedded in the program (go run ./cmd/packhero fills it)

//go:embed assets
var embeddedAssets embed.FS

// heroAnim is the one place that says which clip plays for which hero state.
// Everything here is a stock placeholder (art/ANIMATION.md section 10.3); an
// edited HERO_ clip replaces a clip by changing its name here and nothing else.
var heroAnim = struct {
	Idle, Walk string
	WalkRate   float64 // clip seconds per second of walking: the game is much faster than a walk cycle
	Actions    map[action]actionSpec
	Blitz      string // the punch every copy throws in the ultimate
}{
	Idle:     "Idle_Loop",
	Walk:     "Walk_Loop",
	WalkRate: 3.2,
	Actions: map[action]actionSpec{
		actHurt:  {clip: "Hit_Chest", rate: 1},
		actSwipe: {clip: "Spell_Simple_Enter", rate: 1.6},      // skill 1, one arm rises
		actShove: {clip: "Push_Loop", rate: 2, dur: 0.8},       // skill 2, push and pull (a loop, cut short)
		actCoin:  {clip: "PickUp_Table", rate: 1.3},            // skill 3, the coin toss
		actPoint: {clip: "Interact", rate: 2.2, dur: 0.95},     // skill 4, one hand out
		actKick:  {clip: "Punch_Cross", rate: 1.5},             // interim: the kick has no clip (D-046)
		actThrow: {clip: "Pistol_Shoot", rate: 1.2},            // interim: the throw has no clip (D-046)
	},
	Blitz: "Punch_Jab",
}

// heroTint lifts the hero a little: the studio light renders the model darker than it is.
// His black outfit stays dark on purpose; the pale skin and the cyan outline carry him against the floor.
var heroTint = [4]float32{1.5, 1.5, 1.55, 1}

// action is a one-shot hero animation, started by play.
type action int

const (
	actNone action = iota
	actHurt
	actSwipe
	actShove
	actCoin
	actPoint
	actKick
	actThrow
)

type actionSpec struct {
	clip string
	rate float64 // playback speed, 1 = as rendered
	dur  float64 // seconds it plays for; 0 = the whole clip (a loop clip needs one)
}
type spriteManifest struct {
	Anchor         [2]float64 `json:"anchor"`
	PixelsPerMetre float64    `json:"pixels_per_metre"`
	HeroHeightM    float64    `json:"hero_height_m"`
	Dirs           []string   `json:"dirs"`
	Clips          map[string]struct {
		Frames  int     `json:"frames"`
		FPS     float64 `json:"fps"`
		Loop    bool    `json:"loop"`
		Contact int     `json:"contact"`
	} `json:"clips"`
}

type spriteClip struct {
	fps     float64
	loop    bool
	n       int
	contact int
	frames  [][]*ebiten.Image // [direction][frame]
	got     int
}

func (c *spriteClip) ready() bool       { return c.got == c.n*len(c.frames) }
func (c *spriteClip) duration() float64 { return float64(c.n) / c.fps }

type decodedFrame struct {
	clip       *spriteClip
	dir, index int
	img        image.Image
}

// SpriteSet is a loaded sprite folder.
type SpriteSet struct {
	anchor [2]float64
	ppm    float64 // pixels per metre in the frames
	heroM  float64 // the model's height in metres
	clips  map[string]*spriteClip
	in     chan decodedFrame
}

var (
	sprites     *SpriteSet // the hero (white)
	foes        *SpriteSet // the enemies (red)
	drones      *SpriteSet // the bomber and beamer drones
	bosses      *SpriteSet // the boss
	spritesOnce sync.Once
)

// ensureSprites starts loading the first time the world is drawn.
func ensureSprites() {
	spritesOnce.Do(func() {
		if f := spriteFS("hero"); f != nil {
			sprites = loadSprites(f, heroAnim.Idle, heroAnim.Walk)
		}
		if f := spriteFS("foe"); f != nil {
			foes = loadSprites(f, foeIdle, foeWalk, foeRun)
		}
		if f := spriteFS("drone"); f != nil {
			drones = loadSprites(f, "Bomber_Idle", "Beamer_Idle")
		}
		if f := spriteFS("boss"); f != nil {
			bosses = loadSprites(f, bossIdle, bossWalk, bossRun)
		}
	})
}

// spriteFS finds the packed folder for "hero", "foe" or "drone".
func spriteFS(name string) fs.FS {
	has := func(f fs.FS) bool { _, err := fs.Stat(f, "manifest.json"); return err == nil }
	if dir := os.Getenv("GAMEOFF_SPRITES"); dir != "" {
		if f := os.DirFS(filepath.Join(dir, name)); has(f) {
			return f
		}
		if f := os.DirFS(dir); name == "hero" && has(f) {
			return f
		}
		return nil
	}
	if sub, err := fs.Sub(embeddedAssets, "assets/"+name); err == nil && has(sub) {
		return sub
	}
	return nil
}

// loadSprites reads the manifest and starts decoding in the background. It
// returns nil if there is no manifest.
func loadSprites(fsys fs.FS, first ...string) *SpriteSet {
	raw, err := fs.ReadFile(fsys, "manifest.json")
	if err != nil {
		return nil
	}
	var m spriteManifest
	if json.Unmarshal(raw, &m) != nil || len(m.Dirs) == 0 || m.PixelsPerMetre <= 0 || m.HeroHeightM <= 0 {
		return nil
	}
	s := &SpriteSet{anchor: m.Anchor, ppm: m.PixelsPerMetre, heroM: m.HeroHeightM,
		clips: map[string]*spriteClip{}, in: make(chan decodedFrame, 128)}
	var names []string
	for name, c := range m.Clips {
		if c.Frames <= 0 || c.FPS <= 0 {
			continue
		}
		sc := &spriteClip{fps: c.FPS, loop: c.Loop, n: c.Frames, contact: c.Contact, frames: make([][]*ebiten.Image, len(m.Dirs))}
		for d := range sc.frames {
			sc.frames[d] = make([]*ebiten.Image, c.Frames)
		}
		s.clips[name] = sc
		names = append(names, name)
	}
	// The clips that are always needed load first.
	sort.Slice(names, func(i, j int) bool {
		pi, pj := loadPriority(names[i], first), loadPriority(names[j], first)
		if pi != pj {
			return pi < pj
		}
		return names[i] < names[j]
	})
	go func() {
		defer close(s.in)
		for _, name := range names {
			sc := s.clips[name]
			for d, dir := range m.Dirs {
				for i := 0; i < sc.n; i++ {
					f, err := fsys.Open(name + "/" + dir + "/" + pad3(i) + ".png")
					if err != nil {
						continue
					}
					img, err := png.Decode(f)
					f.Close()
					if err != nil {
						continue
					}
					s.in <- decodedFrame{sc, d, i, img}
				}
			}
		}
	}()
	return s
}

func loadPriority(name string, first []string) int {
	for i, f := range first {
		if f == name {
			return i
		}
	}
	return len(first)
}

func pad3(i int) string {
	s := strconv.Itoa(i)
	for len(s) < 3 {
		s = "0" + s
	}
	return s
}

// pump uploads up to max decoded frames to the GPU. Call it from the draw loop.
func (s *SpriteSet) pump(max int) {
	if s == nil {
		return
	}
	for range max {
		select {
		case d, ok := <-s.in:
			if !ok {
				return
			}
			d.clip.frames[d.dir][d.index] = ebiten.NewImageFromImage(d.img)
			d.clip.got++
		default:
			return
		}
	}
}

// has reports whether the clip exists and is fully loaded.
func (s *SpriteSet) has(name string) bool {
	if s == nil {
		return false
	}
	c := s.clips[name]
	return c != nil && c.ready()
}

// spriteDir picks which of the five rendered directions (S, SE, E, NE, N) shows
// a body facing f, and whether to mirror it. The game looks along +Y, so facing
// (0, 1) is toward the camera; the west half is the east half flipped.
func spriteDir(f Vec3) (dir int, flip bool) {
	a := math.Atan2(f.X, f.Y)
	return min(int(math.Round(math.Abs(a)/(math.Pi/4))), 4), a < 0
}

// spriteDraw describes one sprite to draw.
type spriteDraw struct {
	clip   string
	t      float64 // seconds into the clip
	facing Vec3
	x, y   float32 // the feet on screen
	k      float64 // screen pixels per sprite pixel
	squash float64 // extra horizontal scale, 1 for none
	rot    float64 // radians about the feet
	tint   [4]float32
	smooth bool // blend between two frames, for slow motion
}

// draw puts one frame of a clip on dst. It returns false if the clip is not ready.
func (s *SpriteSet) draw(dst *ebiten.Image, d spriteDraw) bool {
	if !s.has(d.clip) {
		return false
	}
	c := s.clips[d.clip]
	fi := math.Max(0, d.t*c.fps)
	i := int(math.Floor(fi))
	if c.loop {
		i = ((i % c.n) + c.n) % c.n
	} else {
		i = max(0, min(c.n-1, i))
	}
	dir, flip := spriteDir(d.facing)
	dir = min(dir, len(c.frames)-1)
	img := c.frames[dir][i]
	if img == nil {
		return false
	}
	fx := d.k * d.squash
	if flip {
		fx = -fx
	}
	var op ebiten.DrawImageOptions
	op.GeoM.Translate(-s.anchor[0], -s.anchor[1])
	op.GeoM.Scale(fx, d.k)
	op.GeoM.Rotate(d.rot)
	op.GeoM.Translate(float64(d.x), float64(d.y))
	op.Filter = ebiten.FilterLinear
	if d.tint != ([4]float32{}) {
		op.ColorScale.Scale(d.tint[0], d.tint[1], d.tint[2], d.tint[3])
	}
	dst.DrawImage(img, &op)
	if d.smooth && !c.loop && i+1 < c.n {
		// Slow motion: lay the next frame over this one by how far along it is.
		if next := c.frames[dir][i+1]; next != nil {
			if a := float32(fi - float64(i)); a > 0.01 {
				op.ColorScale.Reset()
				t := d.tint
				if t == ([4]float32{}) {
					t = [4]float32{1, 1, 1, 1}
				}
				op.ColorScale.Scale(t[0]*a, t[1]*a, t[2]*a, t[3]*a)
				dst.DrawImage(next, &op)
			}
		}
	}
	return true
}

// contactT is the time in seconds of a clip's contact frame (0 if unknown).
func (s *SpriteSet) contactT(name string) float64 {
	if s == nil || s.clips[name] == nil {
		return 0
	}
	c := s.clips[name]
	return float64(c.contact) / c.fps
}

// clipLen is a clip's length in seconds (0 if unknown).
func (s *SpriteSet) clipLen(name string) float64 {
	if s == nil || s.clips[name] == nil {
		return 0
	}
	return s.clips[name].duration()
}

// scaleFor returns the screen pixels per sprite pixel for a body of the given
// height in screen pixels.
func (s *SpriteSet) scaleFor(screenHeight float64) float64 {
	return screenHeight / (s.heroM * s.ppm)
}

// play starts a one-shot hero animation.
func (h *Hero) play(a action) { h.act, h.actT = a, 0 }

// heroPlaying returns the clip and the time to show for the hero, and whether
// it is the held dodge pose.
func (h *Hero) heroPlaying(s *SpriteSet) (clip string, t float64, gliding bool) {
	if h.dashVis > 0 {
		return heroAnim.Idle, 0, true // arms down, held: the glide is done by sliding (D-040)
	}
	if h.act != actNone {
		sp := heroAnim.Actions[h.act]
		if c := s.clips[sp.clip]; c != nil {
			end := c.duration() / sp.rate
			if sp.dur > 0 {
				end = sp.dur
			}
			if h.actT < end {
				return sp.clip, h.actT * sp.rate, false
			}
		}
	}
	if h.Moving {
		return heroAnim.Walk, h.Walk / 14 * heroAnim.WalkRate, false
	}
	return heroAnim.Idle, h.animT, false
}

// heroSprite draws the hero as a sprite. It returns false when there are no
// sprites yet, so the caller draws the procedural figure instead.
func (pn *painter) heroSprite(h *Hero, pos Vec3, phase float64) bool {
	s := sprites
	if s == nil {
		return false
	}
	clip, t, gliding := h.heroPlaying(s)
	if !s.has(clip) {
		return false
	}
	x, y, sc := pn.cam.project(pos)
	d := spriteDraw{clip: clip, t: t, facing: h.Facing, x: x, y: y, k: s.scaleFor(h.Height * sc), squash: 1 - 0.7*phase, tint: heroTint}
	if h.invuln > 0 && int(h.invuln*30)%2 == 0 {
		d.tint = [4]float32{2.5, 2.5, 2.5, 1} // the hurt blink
	}
	if gliding {
		// An Ali-style dodge: upright, arms down, leaning back from the way he slides,
		// with two fading afterimages (D-040).
		d.rot = -h.dashDir.X * 0.2
		for _, g := range [...]struct{ at, a float64 }{{0.35, 0.18}, {0.7, 0.32}} {
			gx, gy, gs := pn.cam.project(h.dashFrom.Lerp(pos, g.at))
			gd := d
			gd.x, gd.y, gd.k = gx, gy, s.scaleFor(h.Height*gs)
			a := float32(g.a)
			gd.tint = [4]float32{0.6 * a, 0.9 * a, 1.2 * a, a}
			s.draw(pn.dst, gd)
		}
	}
	return s.draw(pn.dst, d)
}

// The ultimate's timeline (D-054). The copies appear, then wind the punch up
// slowly for most of the freeze, snap it forward in a few frames and hold the
// contact until time resumes:
//
//	appear_time | wind-up (the rest) | strike_time | hold_time
//
// All of it is playback timing of the stock Punch_Jab; the clip is not edited.

// blitzContactTime is the contact frame's time in the punch clip as rendered.
func blitzContactTime() float64 {
	if t := sprites.contactT(heroAnim.Blitz); t > 0 {
		return t
	}
	return 0.21
}

// blitzWindup is how long the slow wind-up takes.
func blitzWindup() float64 {
	t := bal.Powers.Time
	return max(0.1, t.Duration-t.AppearTime-t.StrikeTime-t.HoldTime)
}

// blitzImpactAt is the age at which the punch lands.
func blitzImpactAt() float64 {
	t := bal.Powers.Time
	return t.AppearTime + blitzWindup() + t.StrikeTime
}

// blitzPunchProgress is how far the punch has come toward contact (0 to 1). Most
// of the clip's frames are the snap, so the slow part is the gathering and the
// fast part is the blow.
func blitzPunchProgress(age float64) float64 {
	const snap = 0.4 // the last share of the way to contact is the fast part
	t := bal.Powers.Time
	x := age - t.AppearTime
	wind := blitzWindup()
	switch {
	case x <= 0:
		return 0
	case x < wind:
		return (1 - snap) * math.Pow(x/wind, 1.3)
	case x < wind+t.StrikeTime:
		return (1 - snap) + snap*(x-wind)/t.StrikeTime
	}
	return 1
}

// blitzCloneSprite draws one copy of the hero throwing its single punch.
func (pn *painter) blitzCloneSprite(b *Blitz, c blitzClone, grow float64) bool {
	s := sprites
	if !s.has(heroAnim.Blitz) {
		return false
	}
	t := blitzPunchProgress(b.age) * blitzContactTime()
	x, y, sc := pn.cam.project(c.at)
	k := s.scaleFor(80 * sc * (0.6 + 0.4*grow))
	d := spriteDraw{clip: heroAnim.Blitz, t: t, facing: c.facing, x: x, y: y,
		squash: 0.3 + 0.7*grow, smooth: true, tint: [4]float32{1.5, 2, 2.6, 1}} // bright and cold: the copies glow against the drained world
	if since := b.age - blitzImpactAt(); since >= 0 {
		k *= 1 + 0.12*math.Max(0, 1-since/0.15) // the body jolts forward with the blow
		if since < 0.06 {
			d.tint = [4]float32{2.5, 2.5, 2.5, 1} // the flash on contact
		}
	}
	d.k = k
	return s.draw(pn.dst, d)
}
