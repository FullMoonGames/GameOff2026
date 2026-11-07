package game

import (
	"fmt"
	"math"
	"math/rand/v2"
)

// SaveData is the checkpoint written at the start of every room.
type SaveData struct {
	Room   int     `json:"room"`
	Aura   int     `json:"aura"`
	HP     float64 `json:"hp"`
	Energy float64 `json:"energy"`
	Ult    float64 `json:"ult"`
}

// World owns the whole simulation for the current run.
type World struct {
	Hero    *Hero
	Enemies []*Enemy
	Projs   []*Projectile
	Parts   []*Particle
	Floats  []*Floater
	Shield  *Shield

	Room, Aura, Combo int
	comboT            float64

	TimeStop float64 // seconds of frozen time left (the 4D shift)
	Blitz    *Blitz  // the 4D shift in progress, nil otherwise
	FlipT    float64 // seconds of inverted gravity left
	gravDir  float64 // +1 normal, -1 inverted

	hitstop float64
	shake   float64
	flash   float64
	flashC  [3]uint8

	Banner  string
	bannerT float64
	clearT  float64
	Over    bool
	T       float64

	checkpoint SaveData
	shiftFx    shiftFx
	pending    Input // edge presses buffered during hit-stop

	// OnSound is called for every sound effect event (may be nil).
	OnSound func(Sound)
	// OnCheckpoint is called whenever a new room starts (may be nil).
	OnCheckpoint func(SaveData)
}

func NewWorld() *World { return NewWorldFrom(SaveData{}) }

// NewWorldFrom starts a run at a saved checkpoint. A zero SaveData is a new game.
func NewWorldFrom(sd SaveData) *World {
	w := &World{}
	w.load(sd)
	return w
}

// Checkpoint returns the state the current room started with.
func (w *World) Checkpoint() SaveData { return w.checkpoint }

func (w *World) load(sd SaveData) {
	snd, cp := w.OnSound, w.OnCheckpoint
	*w = World{gravDir: 1, Hero: newHero(), OnSound: snd, OnCheckpoint: cp}
	if sd.Room > 0 {
		w.Hero.HP = max(1, min(MaxHP, sd.HP))
		w.Hero.Energy = max(0, min(MaxEnergy, sd.Energy))
		w.Hero.Ult = max(0, min(MaxUlt, sd.Ult))
		w.Aura = sd.Aura
	}
	w.startRoom(max(1, sd.Room))
}

func (w *World) Update(in Input) {
	w.T += Dt
	w.updateFX()
	if w.Over {
		if in.Restart {
			w.RetryRoom()
		}
		return
	}
	if w.hitstop > 0 {
		// Hit-stop freezes the world, but a button pressed meanwhile must
		// still count once it ends.
		w.hitstop -= Dt
		w.pending = w.pending.withEdges(in)
		return
	}
	in = in.withEdges(w.pending)
	w.pending = Input{}

	w.Hero.Update(w, in)

	// Everything except the hero runs on "world time", which time shift stops.
	edt := Dt
	if w.TimeStop > 0 {
		edt = 0
		w.TimeStop -= Dt
		w.updateBlitz()
		if w.TimeStop <= 0 {
			w.endTimeStop()
		}
	}
	if w.FlipT > 0 {
		if edt > 0 {
			w.FlipT -= Dt
		}
		if w.FlipT <= 0 {
			w.gravDir = 1
			w.shake = 14
			w.flashWith(0.35, colMauve.R, colMauve.G, colMauve.B)
		}
	}

	for _, e := range w.Enemies {
		e.Update(w, edt)
	}
	w.separateEnemies()
	for _, p := range w.Projs {
		p.Update(w, edt)
	}
	if w.Shield != nil && edt > 0 {
		w.Shield.Update(w)
		if w.Shield.Life <= 0 {
			w.Shield = nil
		}
	}
	w.cleanup()

	if w.comboT > 0 {
		w.comboT -= Dt
		if w.comboT <= 0 {
			w.Combo = 0
		}
	}
	if w.bannerT > 0 {
		w.bannerT -= Dt
	}

	if len(w.Enemies) == 0 && !w.Over {
		w.clearT += Dt
		if w.clearT > 1.6 {
			w.Hero.HP = min(MaxHP, w.Hero.HP+20)
			w.Hero.Energy = min(MaxEnergy, w.Hero.Energy+1)
			w.startRoom(w.Room + 1)
		}
	}
}

func (w *World) startRoom(n int) {
	w.Room = n
	w.clearT = 0
	w.Projs = nil
	w.Shield = nil
	w.banner(fmt.Sprintf("ROOM %d", n), 1.5)

	melee := 2 + n/2
	ranged := n / 2
	for melee+ranged > 9 {
		melee--
	}
	hpScale := 1 + 0.08*float64(n-1)
	spawn := func(k EnemyKind) {
		for range 20 {
			p := Vec3{60 + rand.Float64()*(RoomW-120), 60 + rand.Float64()*(RoomD-140), 0}
			if p.Sub(w.Hero.Pos).FlatLen() > 300 {
				w.Enemies = append(w.Enemies, newEnemy(k, p, hpScale))
				return
			}
		}
		w.Enemies = append(w.Enemies, newEnemy(k, Vec3{X: 60, Y: 80}, hpScale))
	}
	for range melee {
		spawn(Melee)
	}
	for range ranged {
		spawn(Ranged)
	}

	h := w.Hero
	w.checkpoint = SaveData{Room: n, Aura: w.Aura, HP: h.HP, Energy: h.Energy, Ult: h.Ult}
	if w.OnCheckpoint != nil {
		w.OnCheckpoint(w.checkpoint)
	}
}

func (w *World) cleanup() {
	live := w.Enemies[:0]
	for _, e := range w.Enemies {
		if !e.dead {
			live = append(live, e)
		}
	}
	w.Enemies = live

	ps := w.Projs[:0]
	for _, p := range w.Projs {
		if p.Life > 0 {
			ps = append(ps, p)
		}
	}
	w.Projs = ps
}

func (w *World) separateEnemies() {
	for i, a := range w.Enemies {
		if a.inWall() || a.ejected {
			continue
		}
		for _, b := range w.Enemies[i+1:] {
			if b.inWall() || b.ejected {
				continue
			}
			d := b.Pos.Sub(a.Pos)
			d.Z = 0
			min := a.Radius + b.Radius
			l := d.FlatLen()
			if l >= min || math.Abs(a.Pos.Z-b.Pos.Z) > 60 {
				continue
			}
			if l < 0.01 {
				d, l = Vec3{X: 1}, 1
			}
			push := d.Scale((min - l) / l / 2)
			a.Pos = a.Pos.Sub(push)
			b.Pos = b.Pos.Add(push)
		}
		// Enemies cannot walk through the hero.
		h := w.Hero
		if h.Phased || math.Abs(a.Pos.Z-h.Pos.Z) > 60 {
			continue
		}
		d := a.Pos.Sub(h.Pos)
		d.Z = 0
		min := a.Radius + h.Radius
		if l := d.FlatLen(); l < min && l > 0.01 {
			a.Pos = a.Pos.Add(d.Scale((min - l) / l))
		}
	}
}

func (w *World) nearestEnemy(from Vec3, maxDist float64) *Enemy {
	var best *Enemy
	bd := maxDist
	for _, e := range w.Enemies {
		if e.inWall() {
			continue
		}
		if d := e.Pos.Sub(from).FlatLen(); d < bd {
			best, bd = e, d
		}
	}
	return best
}

// spend pays an energy cost.
func (w *World) spend(cost float64) bool {
	if w.Hero.Energy >= cost {
		w.Hero.Energy -= cost
		return true
	}
	w.floatText(w.Hero.Pos.Add(Vec3{0, 0, 100}), "NO ENERGY", colRed)
	return false
}

// attackers counts the enemies of a kind that are mid-attack. The AI uses it
// to keep a crowd from all swinging or firing in the same instant.
func (w *World) attackers(k EnemyKind) int {
	n := 0
	for _, e := range w.Enemies {
		if e.Kind == k && !e.dead && e.state != stChase {
			n++
		}
	}
	return n
}

// gain refills energy and the ult gauge. The ult cannot charge during the 4D shift.
func (w *World) gain(energy, ult float64) {
	h := w.Hero
	h.Energy = min(MaxEnergy, h.Energy+energy)
	if w.TimeStop <= 0 {
		h.Ult = min(MaxUlt, h.Ult+ult)
	}
}

func (w *World) addAura(base float64) int {
	w.Combo++
	w.comboT = 2.5
	n := int(base * (1 + float64(w.Combo)*0.1))
	w.Aura += n
	return n
}

// hitEnemy applies damage, knockback and stun. Enemies pressed into a surface
// cannot be hurt.
func (w *World) hitEnemy(e *Enemy, dmg float64, knock Vec3, stun float64) {
	if e.dead || e.inWall() {
		return
	}
	e.HP -= dmg
	e.flash = 0.1
	e.stun = max(e.stun, stun)
	e.Vel = e.Vel.Add(knock)
	w.burst(e.Center(), 6, colWhite, 220, 3)
	n := w.addAura(8)
	if e.HP <= 0 {
		e.dead = true
		w.burst(e.Center(), 24, colRed, 320, 4)
		n += w.addAura(40)
		w.shake = max(w.shake, 8)
		w.hitstop = max(w.hitstop, 0.06)
		w.sound(SndKill)
	}
	w.floatText(e.Pos.Add(Vec3{0, 0, e.Height + 14}), fmt.Sprintf("+%d", n), colYellow)
}

func (w *World) damageHero(dmg float64, from Vec3) {
	h := w.Hero
	if h.invuln > 0 || h.Phased {
		return
	}
	h.HP -= dmg
	h.invuln = 0.6
	if d := h.Pos.Sub(from).FlatNorm(); d != (Vec3{}) {
		h.Pos = h.Pos.Add(d.Scale(26))
	}
	w.Combo = 0
	w.shake = 12
	w.hitstop = max(w.hitstop, 0.05)
	w.flashWith(0.25, colRed.R, colRed.G, colRed.B)
	w.burst(h.Center(), 14, colRed, 260, 3)
	w.sound(SndHurt)
	if h.HP <= 0 {
		h.HP = 0
		w.Over = true
		w.banner("DEFEATED", 999)
	}
}

// dodged rewards the hero for an attack that would have landed while phased.
func (w *World) dodged(at Vec3) {
	w.gain(0.6, 12)
	n := w.addAura(30)
	w.floatText(at.Add(Vec3{0, 0, 90}), fmt.Sprintf("DODGE +%d", n), colSky)
	w.sound(SndDodge)
}

func (w *World) banner(s string, secs float64) {
	w.Banner = s
	w.bannerT = secs
}

func (w *World) flashWith(a float64, r, g, b uint8) {
	w.flash = a
	w.flashC = [3]uint8{r, g, b}
}

// RetryRoom reloads the current room from its checkpoint, with a little mercy.
func (w *World) RetryRoom() {
	sd := w.checkpoint
	sd.HP = max(sd.HP, 60)
	sd.Energy = max(sd.Energy, 2)
	w.load(sd)
}

// shiftFx is the brief cone of light showing which space a shift just grabbed.
type shiftFx struct {
	pos, facing Vec3
	surf        Surface
	t           float64
}

const shiftFxTime = 0.3
