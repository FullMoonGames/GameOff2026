package game

import "testing"

// faceRight points the hero along +X so the shift cone opens to the right.
func faceRight(w *World) { w.Hero.Facing = Vec3{X: 1} }

func TestSpaceShiftDirectionPicksSurface(t *testing.T) {
	cases := []struct {
		in   Input
		want Surface
	}{
		{Input{SurfUp: true}, SurfCeiling},
		{Input{SurfDown: true}, SurfFloor},
		{Input{MoveY: -1}, SurfBack},
		{Input{MoveY: 1}, SurfFront},
		{Input{MoveX: -1}, SurfLeft},
		{Input{MoveX: 1}, SurfRight},
		{Input{}, SurfRight}, // nothing held: the way the hero is facing
	}
	for _, c := range cases {
		w, a := arena(Melee)
		faceRight(w)
		a.cd = 99
		w.Hero.Energy = 2
		in := c.in
		in.Dimension, in.Modifier = true, true
		step(w, 1, in)
		if a.surf != c.want {
			t.Errorf("held %+v: enemy went into %v, want %v", c.in, a.surf, c.want)
		}
	}
}

func TestSpaceShiftAlsoGrabsProjectiles(t *testing.T) {
	w, _ := arena(Melee)
	w.Enemies = nil
	faceRight(w)
	h := w.Hero
	ahead := newBullet(Vec3{X: h.Pos.X + 120, Y: h.Pos.Y, Z: 50}, Vec3{X: -1}, 500, 7)
	behind := newBullet(Vec3{X: h.Pos.X - 120, Y: h.Pos.Y, Z: 50}, Vec3{X: 1}, 500, 7)
	w.Projs = []*Projectile{ahead, behind}
	h.Energy = 2
	step(w, 1, Input{Dimension: true, Modifier: true, MoveY: -1})
	if !ahead.inWall() {
		t.Fatal("the bullet ahead should be pressed into the surface")
	}
	if behind.inWall() {
		t.Fatal("the bullet behind the hero is outside the shifted space")
	}
}

// A projectile keeps the speed it had: the part along the surface carries it
// across while inside, and the part that was heading into the surface comes
// back out, so the total speed is conserved.
func TestProjectileMomentumIsConservedThroughShift(t *testing.T) {
	w, _ := arena(Melee)
	w.Enemies = nil
	vel := Vec3{X: -300, Y: -400} // heading left and toward the back wall
	p := newBullet(Vec3{X: 500, Y: 200, Z: 60}, vel.Norm(), vel.Len(), 7)
	w.Projs = []*Projectile{p}

	p.enterSurface(SurfBack)
	if p.Vel.Y != 0 || near(p.Vel.X, -300) == false {
		t.Fatalf("only the speed along the wall should remain inside, got %+v", p.Vel)
	}
	x0 := p.Pos.X
	step(w, 10, Input{})
	if p.Pos.X >= x0 || p.Pos.Y != 0 {
		t.Fatalf("should slide along the wall (x %.1f -> %.1f) and stay on it (y=%.1f)", x0, p.Pos.X, p.Pos.Y)
	}
	step(w, int(bal.Powers.Dimension.ProjectileHold/Dt)+5, Input{})
	if p.inWall() {
		t.Fatal("should have been released")
	}
	if !near(p.Vel.Len(), vel.Len()) {
		t.Fatalf("speed should be conserved: %.1f -> %.1f", vel.Len(), p.Vel.Len())
	}
	if p.Vel.Y <= 0 || !near(p.Vel.X, -300) {
		t.Fatalf("should come back out of the wall with its sideways speed intact, got %+v", p.Vel)
	}
}

func near(a, b float64) bool { return a-b < 1 && b-a < 1 }

// An enemy carries the momentum it had along the surface while inside, and
// leaves with it (plus the boost) instead of starting from a standstill.
func TestEnemyMomentumCarriesThroughShift(t *testing.T) {
	w, e := arena(Melee)
	e.cd = 99
	e.Pos = Vec3{X: 300, Y: 200}
	e.Vel = Vec3{X: 400, Y: -200} // sliding right, and toward the back wall

	e.enterSurface(w, SurfBack)
	if e.inVel.X != 400 || e.inVel.Y != 0 {
		t.Fatalf("along-surface momentum should be kept, got %+v", e.inVel)
	}
	if e.inNormal != 200 {
		t.Fatalf("the speed into the wall should be remembered, got %.1f", e.inNormal)
	}
	x0 := e.Pos.X
	step(w, 12, Input{})
	if e.Pos.X <= x0 {
		t.Fatalf("should keep sliding along the wall with its momentum: x %.1f -> %.1f", x0, e.Pos.X)
	}
	if e.Pos.Y != 0 {
		t.Fatalf("should stay on the wall, y=%.1f", e.Pos.Y)
	}
	step(w, int(bal.Enemies.Common.PhaseHold/Dt)+3, Input{})
	if !e.ejected {
		t.Fatal("should be flying out")
	}
	if e.Vel.X < 200 { // most of the 400 it went in with (sliding inside has some drag)
		t.Fatalf("exit should carry most of the sideways momentum, vx=%.1f", e.Vel.X)
	}
	if e.Vel.Y <= 0 {
		t.Fatalf("the speed into the wall should come back out into the room, vy=%.1f", e.Vel.Y)
	}
}

func TestFasterEjectedEnemiesHitHarder(t *testing.T) {
	hit := func(speed float64) float64 {
		w, a := arena(Melee)
		a.cd = 99
		b := newEnemy(Melee, Vec3{X: a.Pos.X + 150, Y: a.Pos.Y}, 1)
		b.HP, b.MaxHP, b.cd = 1000, 1000, 99
		w.Enemies = []*Enemy{a, b}
		a.ejected, a.ejectLeft, a.victims = true, 5, map[*Enemy]bool{}
		a.Vel = Vec3{X: speed}
		hp := b.HP
		step(w, 60, Input{})
		return hp - b.HP
	}
	slow, fast := hit(500), hit(1400)
	if slow <= 0 || fast <= slow {
		t.Fatalf("speed should scale damage: slow=%.1f fast=%.1f", slow, fast)
	}
}

// Enemies ramp toward their speed instead of starting at it, and bleed knockback off.
func TestEnemiesAccelerateAndDecelerate(t *testing.T) {
	w, e := arena(Melee)
	e.Pos = Vec3{X: 80, Y: 80}
	e.cd = 99
	step(w, 1, Input{})
	first := Vec3{X: e.Vel.X, Y: e.Vel.Y}.FlatLen()
	if first <= 0 || first >= 100 {
		t.Fatalf("after one frame it should be speeding up, not at full speed: %.1f", first)
	}
	step(w, 40, Input{})
	if got := (Vec3{X: e.Vel.X, Y: e.Vel.Y}).FlatLen(); got < 165 {
		t.Fatalf("should reach cruising speed (~175), got %.1f", got)
	}

	// A knockback is momentum too: it must fade over several frames, not vanish.
	e.stun = 5
	e.Vel = Vec3{X: 600}
	step(w, 1, Input{})
	if e.Vel.X <= 0 || e.Vel.X >= 600 {
		t.Fatalf("knockback should decay gradually, vx=%.1f", e.Vel.X)
	}
	step(w, 60, Input{})
	if e.Vel.X != 0 {
		t.Fatalf("knockback should eventually stop, vx=%.1f", e.Vel.X)
	}
}

func TestFrontSurfaceHeroStaysOnPlane(t *testing.T) {
	w, _ := arena(Melee)
	w.Enemies = nil
	w.Hero.Energy = bal.Hero.MaxEnergy
	step(w, 1, Input{Dimension: true, MoveY: 1}) // S: into the front plane
	if w.Hero.Surf != SurfFront || w.Hero.Pos.Y != RoomD {
		t.Fatalf("expected the front plane, got %v at y=%.1f", w.Hero.Surf, w.Hero.Pos.Y)
	}
	step(w, 30, Input{MoveY: 1})
	step(w, 30, Input{MoveY: -1, MoveX: 1})
	if w.Hero.Pos.Y != RoomD {
		t.Fatalf("left the front plane: y=%.1f", w.Hero.Pos.Y)
	}
}

func TestFacingSurface(t *testing.T) {
	cases := map[Surface]Vec3{
		SurfBack: {Y: -1}, SurfFront: {Y: 1}, SurfLeft: {X: -1}, SurfRight: {X: 1},
	}
	for want, f := range cases {
		if got := facingSurface(f); got != want {
			t.Errorf("facing %+v: got %v want %v", f, got, want)
		}
	}
}

// The hero has no inertia: they stop the instant the keys are released.
func TestHeroStopsInstantly(t *testing.T) {
	w, _ := arena(Melee)
	w.Enemies = nil
	step(w, 20, Input{MoveX: 1})
	x := w.Hero.Pos.X
	step(w, 5, Input{})
	if w.Hero.Pos.X != x {
		t.Fatalf("hero drifted after releasing the keys: %.2f -> %.2f", x, w.Hero.Pos.X)
	}
}

// Holding a direction to choose the surface must not turn the hero, or the cone
// would swing away from the enemies they were aiming at.
func TestShiftModifierLocksFacing(t *testing.T) {
	w, _ := arena(Melee)
	w.Hero.Facing = Vec3{X: 1}
	step(w, 10, Input{Modifier: true, MoveX: -1})
	if w.Hero.Facing != (Vec3{X: 1}) {
		t.Fatalf("facing changed while Shift was held: %+v", w.Hero.Facing)
	}
	step(w, 2, Input{MoveX: -1})
	if w.Hero.Facing != (Vec3{X: -1}) {
		t.Fatalf("facing should follow movement again once Shift is released: %+v", w.Hero.Facing)
	}
}
