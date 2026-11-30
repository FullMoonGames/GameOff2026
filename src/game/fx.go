package game

import (
	"image/color"
	"math"
	"math/rand/v2"
	"strconv"
)

type Particle struct {
	Pos, Vel  Vec3
	Life, Max float64
	Size      float64
	C         color.RGBA
	Grav      float64
}

type Floater struct {
	Pos       Vec3
	Text      string
	C         color.RGBA
	Life, Max float64
}

func (w *World) burst(at Vec3, n int, c color.RGBA, speed, size float64) {
	for range n {
		a := rand.Float64() * 2 * math.Pi
		e := rand.Float64()*2 - 1
		r := math.Sqrt(1 - e*e)
		v := Vec3{math.Cos(a) * r, math.Sin(a) * r, e}.Scale(speed * (0.3 + rand.Float64()*0.7))
		life := 0.3 + rand.Float64()*0.4
		w.Parts = append(w.Parts, &Particle{Pos: at, Vel: v, Life: life, Max: life, Size: size, C: c, Grav: 1})
	}
}

// ring spawns particles in a flat ring on the floor plane at height z.
func (w *World) ring(at Vec3, n int, c color.RGBA, speed, size float64) {
	for i := range n {
		a := float64(i) / float64(n) * 2 * math.Pi
		v := Vec3{math.Cos(a), math.Sin(a), 0}.Scale(speed)
		w.Parts = append(w.Parts, &Particle{Pos: at, Vel: v, Life: 0.5, Max: 0.5, Size: size, C: c})
	}
}

func (w *World) floatText(at Vec3, s string, c color.RGBA) {
	w.Floats = append(w.Floats, &Floater{Pos: at, Text: s, C: c, Life: 0.9, Max: 0.9})
}

func (w *World) updateFX() {
	ps := w.Parts[:0]
	for _, p := range w.Parts {
		p.Life -= Dt
		if p.Life <= 0 {
			continue
		}
		p.Vel.Z -= bal.World.Gravity * 0.5 * p.Grav * Dt
		p.Pos = p.Pos.Add(p.Vel.Scale(Dt))
		if p.Pos.Z < 0 {
			p.Pos.Z, p.Vel.Z = 0, -p.Vel.Z*0.3
		}
		ps = append(ps, p)
	}
	w.Parts = ps

	fs := w.Floats[:0]
	for _, f := range w.Floats {
		f.Life -= Dt
		f.Pos.Z += 40 * Dt
		if f.Life > 0 {
			fs = append(fs, f)
		}
	}
	w.Floats = fs

	w.shake *= 0.86
	if w.shake < 0.2 {
		w.shake = 0
	}
	w.flash = max(0, w.flash-Dt*1.5)
	w.shiftFx.t = max(0, w.shiftFx.t-Dt)
}

func itoa(n int) string { return strconv.Itoa(n) }
