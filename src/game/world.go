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
	Grav    *GravBall // the gravity shift's ball and field, nil otherwise

	// The boss's powers in play (boss.go).
	BossHole  *BossHole
	BossPulse *NullPulse
	BossUlt   *BossUlt
	Victory   bool // the boss has fallen
	Escaped   bool // the hero has walked out of the last room: the game is over, and won
	Key       *Key // the key an elite dropped, lying in the room
	HasKey    bool // the hero holds this room's key

	AuraMeter float64 // 0 to aura.max: fills with combos, speeds up energy and ult, falls when hit

	Room, Aura, Combo int
	comboT            float64

	TimeStop float64 // seconds of frozen time left (the 4D shift)
	Blitz    *Blitz  // the 4D shift in progress, nil otherwise

	hitstop float64
	shake   float64
	flash   float64
	flashC  [3]uint8

	Banner    string
	bannerT   float64
	doorShown bool // the "door unlocked" notice has been given
	Over      bool
	T         float64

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
	*w = World{Hero: newHero(), OnSound: snd, OnCheckpoint: cp}
	if sd.Room > 0 {
		w.Hero.HP = max(1, min(bal.Hero.MaxHP, sd.HP))
		w.Hero.Energy = max(0, min(bal.Hero.MaxEnergy, sd.Energy))
		w.Hero.Ult = max(0, min(bal.Hero.MaxUlt, sd.Ult))
		w.Aura = sd.Aura
	}
	w.startRoom(max(1, min(sd.Room, bal.Boss.Room))) // nothing lies beyond the boss, whatever an old save says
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
	// The gravity field acts before bodies move, so its pull lands the same frame.
	if w.Grav != nil && edt > 0 {
		w.Grav.Update(w)
		if w.Grav.Life <= 0 {
			w.Grav = nil
		}
	}
	if edt > 0 {
		w.updateBossPowers()
	}
	w.updateBossUlt()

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
	// The aura meter only holds while combos are kept going.
	if w.Combo == 0 {
		w.AuraMeter = max(0, w.AuraMeter-bal.Aura.DecayPerSecond*Dt)
	}
	if w.bannerT > 0 {
		w.bannerT -= Dt
	}

	w.updateRoom()
}

func (w *World) startRoom(n int) {
	w.Room = n
	w.Key, w.HasKey, w.doorShown = nil, false, false
	w.Projs = nil
	w.Shield = nil
	w.Grav = nil
	w.BossHole, w.BossPulse, w.BossUlt = nil, nil, nil
	w.banner(fmt.Sprintf("ROOM %d", n), 1.5)

	// A few ordinary enemies and one elite that holds the key.
	r := bal.Rooms
	bombers, beamers := 0, 0
	if n >= r.BomberFromRoom {
		bombers = 1
	}
	if n >= r.BeamerFromRoom {
		beamers = 1
	}
	// The bomber and the beamer come out of the same budget as everyone else.
	total := min(r.RegularMax, r.RegularBase+(n-1)/r.RegularPerRooms+bombers+beamers)
	ordinary := total - bombers - beamers
	ranged := int(float64(ordinary) * r.RangedShare)
	melee := ordinary - ranged
	hpScale := 1 + r.HPScalePerRoom*float64(n-1)
	spawn := func(mk func(at Vec3) *Enemy) {
		for range 20 {
			p := Vec3{r.SpawnMargin + rand.Float64()*(RoomW-2*r.SpawnMargin), r.SpawnMargin + rand.Float64()*(RoomD-r.SpawnMargin-80), 0}
			if p.Sub(w.Hero.Pos).FlatLen() > r.SpawnMinHeroDistance {
				w.Enemies = append(w.Enemies, mk(p))
				return
			}
		}
		w.Enemies = append(w.Enemies, mk(Vec3{X: r.SpawnMargin, Y: 80}))
	}
	if n == bal.Boss.Room {
		// The boss fights alone, and holds this room's key.
		w.Enemies = append(w.Enemies, newBoss(Vec3{RoomW / 2, 130, 0}))
		w.banner(bal.Boss.Name, 2.2)
	} else {
		spawn(func(at Vec3) *Enemy { return newElite(r.EliteOrder[(n-1)%len(r.EliteOrder)], at, hpScale) })
		for range melee {
			spawn(func(at Vec3) *Enemy { return newEnemy(Melee, at, hpScale) })
		}
		for range ranged {
			spawn(func(at Vec3) *Enemy { return newEnemy(Ranged, at, hpScale) })
		}
		// From a few rooms in, one enemy that throws bombs and one that fires a laser.
		for range bombers {
			spawn(func(at Vec3) *Enemy { return newEnemy(Bomber, at, hpScale) })
		}
		for range beamers {
			spawn(func(at Vec3) *Enemy { return newEnemy(Beamer, at, hpScale) })
		}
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
	boost := 1 + bal.Aura.GainBonus*w.auraFrac()
	energy, ult = energy*boost, ult*boost
	h.Energy = min(bal.Hero.MaxEnergy, h.Energy+energy)
	if w.TimeStop <= 0 {
		h.Ult = min(bal.Hero.MaxUlt, h.Ult+ult)
	}
}

// auraFrac is how full the aura meter is, 0 to 1.
func (w *World) auraFrac() float64 { return w.AuraMeter / bal.Aura.Max }

func (w *World) addAura(base float64) int {
	w.Combo++
	w.comboT = bal.Scoring.ComboWindow
	n := int(base * (1 + float64(w.Combo)*bal.Scoring.ComboStep))
	w.Aura += n
	w.AuraMeter = min(bal.Aura.Max, w.AuraMeter+float64(n)*bal.Aura.PerPoint)
	return n
}

// hitEnemy applies damage, knockback and stun. Enemies pressed into a surface
// cannot be hurt.
func (w *World) hitEnemy(e *Enemy, dmg float64, knock Vec3, stun float64) {
	if e.dead || e.inWall() {
		return
	}
	if e.el != nil {
		var ok bool
		if dmg, knock, stun, ok = e.el.absorb(w, e, dmg, knock, stun); !ok {
			return
		}
	}
	e.HP -= dmg
	e.flash = 0.1
	e.hitAge = 0
	e.stun = max(e.stun, stun)
	e.Vel = e.Vel.Add(knock)
	w.burst(e.Center(), 6, colWhite, 220, 3)
	n := w.addAura(bal.Scoring.HitAura)
	if e.HP <= 0 {
		e.dead = true
		if e.el != nil && e.el.hasKey {
			w.dropKey(e.Pos)
		}
		if e.isBoss() {
			// His powers fade with him.
			w.BossHole, w.BossPulse, w.BossUlt = nil, nil, nil
			w.Hero.nullT = 0
			w.Victory = true
			w.banner("THE WARDEN FALLS", 3)
			w.flashWith(0.6, 255, 255, 255)
		}
		w.burst(e.Center(), 24, colRed, 320, 4)
		n += w.addAura(bal.Scoring.KillAura)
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
	h.play(actHurt)
	h.invuln = bal.Hero.HurtInvulnerability
	if d := h.Pos.Sub(from).FlatNorm(); d != (Vec3{}) {
		h.Pos = h.Pos.Add(d.Scale(bal.Hero.HurtKnockback))
	}
	w.Combo = 0
	w.AuraMeter = max(0, w.AuraMeter-bal.Aura.HitLoss)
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
	w.gain(bal.Scoring.DodgeEnergy, bal.Scoring.DodgeUlt)
	n := w.addAura(bal.Scoring.DodgeAura)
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
	sd.HP = max(sd.HP, bal.World.RetryMinHP)
	sd.Energy = max(sd.Energy, bal.World.RetryMinEnergy)
	w.load(sd)
}

// shiftFx is the brief cone of light showing which space a shift just grabbed.
type shiftFx struct {
	pos, facing Vec3
	surf        Surface
	t           float64
}

const shiftFxTime = 0.3
