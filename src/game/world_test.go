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

func TestEnergyGatesPowers(t *testing.T) {
	w, _ := arena(Melee)
	w.Hero.Energy = 3
	step(w, 1, Input{Force: true})
	if w.gravDir != 1 || w.Hero.Energy < 3 {
		t.Fatal("force shift needs 4 bars and must not spend when refused")
	}
	step(w, 1, Input{Size: true})
	if w.Shield == nil || w.Hero.Energy > 0.2 {
		t.Fatalf("size shift costs 3 bars, energy=%.2f", w.Hero.Energy)
	}
}

func TestTimeStopFreezesWorldAndStoresKnockback(t *testing.T) {
	w, e := arena(Melee)
	w.Hero.Ult = MaxUlt
	step(w, 1, Input{Time: true})
	if w.TimeStop <= 0 {
		t.Fatal("time should be stopped")
	}
	x := e.Pos.X
	step(w, 1, Input{Kick: true})
	step(w, 60, Input{})
	if e.Pos.X != x {
		t.Fatalf("enemy moved during time stop: %.1f -> %.1f", x, e.Pos.X)
	}
	if e.stored == (Vec3{}) {
		t.Fatal("kick during time stop should store knockback")
	}
	step(w, 200, Input{})
	if w.TimeStop > 0 || e.Pos.X == x {
		t.Fatalf("time should resume and release the stored hit, x=%.1f", e.Pos.X)
	}
}

func TestDimensionShiftDodgesMeleeAndRewards(t *testing.T) {
	w, e := arena(Melee)
	e.Pos = Vec3{X: w.Hero.Pos.X + 40, Y: w.Hero.Pos.Y}
	e.state, e.timer, e.atkDir = stWindup, 0.01, Vec3{X: -1}
	w.Hero.Energy = 1
	step(w, 1, Input{Dimension: true})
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
	w.Hero.Energy = 1
	step(w, 1, Input{Dimension: true})
	step(w, 1, Input{Dimension: true})
	if e.HP >= hp {
		t.Fatal("leaving the wall should strike the nearest enemy")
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
