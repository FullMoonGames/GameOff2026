package game

import "testing"

// arena returns a world with one enemy of the given kind placed near the hero.
func arena(kind EnemyKind) (*World, *Enemy) {
	w := NewWorld()
	w.Enemies = nil
	e := newEnemy(kind, Vec3{X: w.Hero.Pos.X + 60, Y: w.Hero.Pos.Y}, 1)
	w.Enemies = []*Enemy{e}
	return w, e
}

func step(w *World, n int, in Input) {
	for range n {
		w.Update(in)
	}
}

func TestForceShiftLiftsThenSlamsEnemies(t *testing.T) {
	w, e := arena(Melee)
	hp := e.HP
	w.Hero.Energy = MaxEnergy
	step(w, 1, Input{Force: true})
	step(w, 100, Input{})
	if e.Pos.Z < RoomH-e.Height-1 {
		t.Fatalf("enemy should be pinned to the ceiling, z=%.1f", e.Pos.Z)
	}
	step(w, 300, Input{})
	if e.HP >= hp && !e.dead {
		t.Fatalf("landing should hurt: hp %.1f -> %.1f", hp, e.HP)
	}
	if w.gravDir != 1 {
		t.Fatal("gravity should be restored")
	}
}

// Every shift costs one bar: refused (and not charged) without it.
func TestEveryPowerCostsOneBar(t *testing.T) {
	cases := []struct {
		name string
		in   Input
		done func(w *World) bool
	}{
		{"momentum", Input{Momentum: true}, func(w *World) bool { return w.Hero.MomentumT > 0 }},
		{"size", Input{Size: true}, func(w *World) bool { return w.Shield != nil }},
		{"force", Input{Force: true}, func(w *World) bool { return w.gravDir < 0 }},
		{"dimension", Input{Dimension: true}, func(w *World) bool { return w.Hero.Phased }},
	}
	for _, c := range cases {
		w, e := arena(Melee)
		e.cd = 99
		w.Hero.Energy = 0.9
		step(w, 1, c.in)
		if c.done(w) || w.Hero.Energy < 0.9 {
			t.Errorf("%s: should be refused below one bar (energy %.2f)", c.name, w.Hero.Energy)
		}
		w, e = arena(Melee)
		e.cd = 99
		w.Hero.Energy = 1.5
		step(w, 1, c.in)
		if !c.done(w) {
			t.Errorf("%s: should work with one bar", c.name)
		}
		if w.Hero.Energy > 0.55 {
			t.Errorf("%s: should cost exactly one bar, energy %.2f -> %.2f", c.name, 1.5, w.Hero.Energy)
		}
	}
}

func TestDimensionShiftDodgesMeleeAndRewards(t *testing.T) {
	w, e := arena(Melee)
	w.Hero.Energy = 2
	step(w, 1, Input{Dimension: true}) // nearest surface: the back wall
	e.Pos = Vec3{X: w.Hero.Pos.X + 40, Y: 30}
	e.state, e.timer, e.atkDir = stWindup, 0.01, Vec3{X: -1}
	hp, energy := w.Hero.HP, w.Hero.Energy
	step(w, 5, Input{})
	if w.Hero.HP != hp {
		t.Fatal("phased hero must not be hit")
	}
	if w.Hero.Energy <= energy {
		t.Fatal("dodging should refill energy")
	}
}

func TestDimensionShiftExitChainsIntoEnemy(t *testing.T) {
	w, e := arena(Melee)
	e.Pos = Vec3{X: w.Hero.Pos.X + 250, Y: w.Hero.Pos.Y}
	e.cd = 99
	hp := e.HP
	w.Hero.Energy = 2
	step(w, 1, Input{Dimension: true})
	step(w, 1, Input{Dimension: true})
	if e.HP >= hp {
		t.Fatal("leaving the wall should strike the nearest enemy")
	}
}

func TestChooseSurface(t *testing.T) {
	mid := Vec3{X: RoomW / 2, Y: RoomD / 2}
	cases := []struct {
		name string
		in   Input
		pos  Vec3
		want Surface
	}{
		{"up key -> back wall", Input{MoveY: -1}, mid, SurfBack},
		{"left key -> left wall", Input{MoveX: -1}, mid, SurfLeft},
		{"right key -> right wall", Input{MoveX: 1}, mid, SurfRight},
		{"down key -> front", Input{MoveY: 1}, mid, SurfFront},
		{"Q -> ceiling", Input{SurfUp: true}, mid, SurfCeiling},
		{"E -> floor", Input{SurfDown: true}, mid, SurfFloor},
		{"side key beats up key", Input{MoveX: 1, MoveY: -1}, mid, SurfRight},
		{"Q beats movement", Input{SurfUp: true, MoveX: -1}, mid, SurfCeiling},
		{"no keys near left", Input{}, Vec3{X: 40, Y: 300}, SurfLeft},
		{"no keys near right", Input{}, Vec3{X: RoomW - 40, Y: 300}, SurfRight},
		{"no keys near back", Input{}, Vec3{X: 500, Y: 30}, SurfBack},
	}
	for _, c := range cases {
		if got := chooseSurface(c.in, c.pos); got != c.want {
			t.Errorf("%s: got %v want %v", c.name, got, c.want)
		}
	}
}

// Whatever keys are held, a hero pressed into a surface never leaves its plane.
func TestPhasedHeroOnlyMovesInsideSurface(t *testing.T) {
	pinned := map[Surface]func(Vec3) float64{
		SurfBack:    func(p Vec3) float64 { return p.Y },
		SurfLeft:    func(p Vec3) float64 { return p.X },
		SurfRight:   func(p Vec3) float64 { return p.X },
		SurfCeiling: func(p Vec3) float64 { return p.Z },
		SurfFloor:   func(p Vec3) float64 { return p.Z },
		SurfFront:   func(p Vec3) float64 { return p.Y },
	}
	moves := []Input{{MoveX: 1}, {MoveX: -1}, {MoveY: 1}, {MoveY: -1}, {MoveX: 1, MoveY: -1}}
	for surf, axis := range pinned {
		w, _ := arena(Melee)
		w.Enemies = nil
		w.Hero.Energy = MaxEnergy
		in := Input{Dimension: true}
		switch surf {
		case SurfBack:
			in.MoveY = -1
		case SurfLeft:
			in.MoveX = -1
		case SurfRight:
			in.MoveX = 1
		case SurfCeiling:
			in.SurfUp = true
		case SurfFloor:
			in.SurfDown = true
		case SurfFront:
			in.MoveY = 1
		}
		step(w, 1, in)
		if !w.Hero.Phased || w.Hero.Surf != surf {
			t.Fatalf("%v: expected to be phased into it, got phased=%v surf=%v", surf, w.Hero.Phased, w.Hero.Surf)
		}
		pin := axis(w.Hero.Pos)
		for _, m := range moves {
			for range 20 {
				w.Update(m)
				if got := axis(w.Hero.Pos); got != pin {
					t.Fatalf("%v: left its plane, normal axis %.2f -> %.2f", surf, pin, got)
				}
			}
		}
	}
}

func TestWallClimbMovesUpAndAlong(t *testing.T) {
	w, _ := arena(Melee)
	w.Enemies = nil
	w.Hero.Energy = MaxEnergy
	step(w, 1, Input{Dimension: true, MoveY: -1})
	z, x := w.Hero.Pos.Z, w.Hero.Pos.X
	step(w, 10, Input{MoveY: -1})
	if w.Hero.Pos.Z <= z {
		t.Fatal("up should climb the wall")
	}
	step(w, 10, Input{MoveX: 1})
	if w.Hero.Pos.X <= x {
		t.Fatal("right should slide along the wall")
	}
}

func TestDimensionStayIsEnergyLimitedNotFixed(t *testing.T) {
	stay := func(energy float64) float64 {
		w, _ := arena(Melee)
		w.Enemies = nil
		w.Hero.Energy = energy
		step(w, 1, Input{Dimension: true})
		n := 0
		for w.Hero.Phased && n < 60*30 {
			w.Update(Input{})
			n++
		}
		return float64(n) * Dt
	}
	short, long := stay(1), stay(MaxEnergy)
	if short < phaseMinStay {
		t.Fatalf("must stay at least %.1fs, stayed %.2fs", phaseMinStay, short)
	}
	if long <= short*2 {
		t.Fatalf("more energy should mean a longer stay: %.2fs vs %.2fs", short, long)
	}
}

func TestSpaceShiftGrabsConeAndEjectsIntoOthers(t *testing.T) {
	w, a := arena(Melee)
	w.Hero.Facing = Vec3{X: 1}
	// b is behind the hero, outside the cone, so a is fired at it.
	b := newEnemy(Melee, Vec3{X: w.Hero.Pos.X - 200, Y: w.Hero.Pos.Y}, 1)
	a.cd, b.cd = 99, 99
	w.Enemies = []*Enemy{a, b}
	w.Hero.Energy = 2
	hpB, aura := b.HP, w.Aura

	step(w, 1, Input{Dimension: true, Modifier: true, MoveY: -1}) // W: into the back wall
	if !a.inWall() || a.surf != SurfBack {
		t.Fatal("the enemy ahead should be sucked into the back wall")
	}
	if b.inWall() {
		t.Fatal("an enemy behind the hero is outside the shifted space")
	}
	hpA := a.HP
	w.Hero.invuln = 99
	step(w, 1, Input{Kick: true})
	if a.HP != hpA {
		t.Fatal("an enemy inside a wall cannot be hurt")
	}
	step(w, 120, Input{})
	if a.inWall() {
		t.Fatal("enemy should have been ejected by now")
	}
	if b.HP >= hpB && !b.dead {
		t.Fatalf("the other enemy should be slammed: hp %.1f -> %.1f", hpB, b.HP)
	}
	if w.Aura-aura < 60 {
		t.Fatalf("slams should score aura, got %d", w.Aura-aura)
	}
}

func TestSpaceShiftWithNothingAheadSpendsNothing(t *testing.T) {
	w, _ := arena(Melee)
	w.Enemies = nil
	w.Hero.Energy = 3
	step(w, 1, Input{Dimension: true, Modifier: true})
	if w.Hero.Energy < 3 || w.Hero.Phased {
		t.Fatal("empty space: nothing should be spent, and the hero must not move")
	}
}

func TestRetryFromCheckpoint(t *testing.T) {
	w := NewWorldFrom(SaveData{Room: 3, Aura: 500, HP: 40, Energy: 1, Ult: 30})
	if w.Room != 3 || w.Aura != 500 || w.Hero.HP != 40 {
		t.Fatalf("checkpoint not restored: room=%d aura=%d hp=%.0f", w.Room, w.Aura, w.Hero.HP)
	}
	var saved []SaveData
	w.OnCheckpoint = func(sd SaveData) { saved = append(saved, sd) }
	w.damageHero(1000, Vec3{})
	if !w.Over {
		t.Fatal("hero should be defeated")
	}
	step(w, 1, Input{Restart: true})
	if w.Over || w.Room != 3 || w.Hero.HP < 60 {
		t.Fatalf("retry should reload room 3 with mercy HP: over=%v room=%d hp=%.0f", w.Over, w.Room, w.Hero.HP)
	}
	if len(saved) == 0 || saved[len(saved)-1].Room != 3 {
		t.Fatal("reloading a room should write a checkpoint")
	}
}

func TestSoundEvents(t *testing.T) {
	w, _ := arena(Melee)
	got := map[Sound]bool{}
	w.OnSound = func(s Sound) { got[s] = true }
	w.Hero.Energy = 2
	// The kick lands and freezes the world for a few frames (hit-stop); the
	// presses that follow immediately must be buffered, not dropped.
	step(w, 1, Input{Kick: true})
	step(w, 1, Input{Throw: true})
	step(w, 10, Input{})
	step(w, 1, Input{Dimension: true})
	for _, s := range []Sound{SndKick, SndThrow, SndPhaseIn} {
		if !got[s] {
			t.Errorf("missing sound event %d", s)
		}
	}
}

func TestMomentumShiftDropsIncomingBullets(t *testing.T) {
	w, _ := arena(Ranged)
	w.Enemies = nil
	b := newBullet(Vec3{X: 100, Y: 100, Z: 80}, Vec3{X: 1}, 330, 8)
	w.Projs = []*Projectile{b}
	w.Hero.Energy = 2
	step(w, 1, Input{Momentum: true})
	step(w, 120, Input{})
	if !b.Inert && b.Life > 0 {
		t.Fatal("slowed bullet should fall and go inert")
	}
	if b.Pos.Z != 0 && b.Life > 0 {
		t.Fatalf("bullet should be on the floor, z=%.1f", b.Pos.Z)
	}
}

func TestShieldBlocksBullets(t *testing.T) {
	w, _ := arena(Ranged)
	w.Enemies = nil
	w.Hero.Energy = 3
	w.Hero.Facing = Vec3{X: 1}
	step(w, 1, Input{Size: true})
	step(w, 30, Input{}) // let it grow
	hp := w.Hero.HP
	from := Vec3{X: w.Shield.Pos.X + 200, Y: w.Shield.Pos.Y, Z: 30}
	w.Projs = []*Projectile{newBullet(from, Vec3{X: -1}, 330, 8)}
	step(w, 90, Input{})
	if w.Hero.HP != hp {
		t.Fatal("shield should have absorbed the bullet")
	}
	if w.Aura == 0 {
		t.Fatal("blocking should award aura")
	}
}

func TestRoomProgression(t *testing.T) {
	w, _ := arena(Melee)
	w.Enemies = nil
	step(w, 200, Input{})
	if w.Room != 2 || len(w.Enemies) == 0 {
		t.Fatalf("clearing the room should start room 2, room=%d enemies=%d", w.Room, len(w.Enemies))
	}
}
