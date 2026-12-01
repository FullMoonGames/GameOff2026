package game

import "testing"

// emptyArena is a room with no enemies and a full energy bar.
func emptyArena() *World {
	w := NewWorld()
	w.Enemies = nil
	w.Hero.Energy = bal.Hero.MaxEnergy
	return w
}

// gravEnemy adds a tough, passive enemy.
func gravEnemy(w *World, x, y float64) *Enemy {
	e := newEnemy(Melee, Vec3{X: x, Y: y}, 1)
	e.cd, e.HP, e.MaxHP = 99, 500, 500
	w.Enemies = append(w.Enemies, e)
	return e
}

// openBall puts an already-open gravity field at (x, y).
func openBall(w *World, x, y float64, push bool) *GravBall {
	w.Grav = &GravBall{Pos: Vec3{X: x, Y: y, Z: bal.Powers.Gravity.Height}, Push: push, Life: bal.Powers.Gravity.Life, Age: bal.Powers.Gravity.OpenTime}
	return w.Grav
}

func dist(a, b Vec3) float64 { return Vec3{a.X - b.X, a.Y - b.Y, 0}.FlatLen() }

// --- item 18: the gravity shift ---------------------------------------------

func TestGravityBallFliesAheadThenOpensAndCloses(t *testing.T) {
	w := emptyArena()
	w.Hero.Pos = Vec3{X: 500, Y: 380}
	step(w, 1, Input{Force: true, MoveY: -1})
	g := w.Grav
	if g == nil {
		t.Fatal("the shift should throw a ball")
	}
	if g.open() {
		t.Fatal("the field is closed while the ball is in flight")
	}
	start := g.Pos.Y
	step(w, int(bal.Powers.Gravity.FlightTime/Dt)+2, Input{})
	if !g.open() {
		t.Fatal("after its flight the ball stops and opens")
	}
	if got := start - g.Pos.Y; got < 100 || got > 260 {
		t.Fatalf("it should go a bit forward, not far: travelled %.0f", got)
	}
	step(w, int(bal.Powers.Gravity.Life/Dt)+5, Input{})
	if w.Grav != nil {
		t.Fatal("the field should close again")
	}
}

func TestGravityBallGoesWhereTheHeldDirectionPoints(t *testing.T) {
	w := emptyArena()
	w.Hero.Pos = Vec3{X: 300, Y: 250}
	step(w, 1, Input{Force: true, MoveX: 1})
	step(w, 30, Input{})
	if w.Grav.Pos.X < w.Hero.Pos.X+80 || abs(w.Grav.Pos.Y-w.Hero.Pos.Y) > 5 {
		t.Fatalf("holding right should throw it right: ball %+v hero %+v", w.Grav.Pos, w.Hero.Pos)
	}
}

func TestShiftMakesTheBallAWhiteHole(t *testing.T) {
	w := emptyArena()
	step(w, 1, Input{Force: true})
	if w.Grav == nil || w.Grav.Push {
		t.Fatal("without Shift it is a black hole")
	}
	w = emptyArena()
	step(w, 1, Input{Force: true, Modifier: true})
	if w.Grav == nil || !w.Grav.Push {
		t.Fatal("with Shift it is a white hole")
	}
}

func TestBlackHolePullsEnemiesInToTheCentre(t *testing.T) {
	w := emptyArena()
	openBall(w, 500, 120, false)
	e := gravEnemy(w, 500+120, 120)
	start := dist(e.Pos, w.Grav.Pos)
	closest := start
	for range 120 {
		step(w, 1, Input{})
		closest = min(closest, dist(e.Pos, w.Grav.Pos))
	}
	if closest > 35 {
		t.Fatalf("it should be dragged right in: started %.0f away, got within %.0f", start, closest)
	}
	if !e.Disabled() && w.Grav != nil {
		t.Fatal("an enemy caught in the field has no say in where it goes")
	}
}

func TestWhiteHolePushesEnemiesAway(t *testing.T) {
	w := emptyArena()
	openBall(w, 400, 120, true)
	e := gravEnemy(w, 400+50, 120)
	step(w, 20, Input{})
	if e.Pos.X < 400+50+40 || e.Vel.X <= 0 {
		t.Fatalf("it should be thrown outward: x=%.0f vx=%.0f", e.Pos.X, e.Vel.X)
	}
}

func TestCloserToTheCentreMeansHarderAcceleration(t *testing.T) {
	speedAt := func(d float64) float64 {
		w := emptyArena()
		openBall(w, 500, 120, false)
		e := gravEnemy(w, 500+d, 120)
		step(w, 1, Input{})
		return e.Vel.FlatLen()
	}
	near, mid, far := speedAt(30), speedAt(90), speedAt(150)
	if !(near > mid && mid > far && far > 0) {
		t.Fatalf("force should rise toward the centre: %.0f, %.0f, %.0f", near, mid, far)
	}
}

func TestGravityFieldIsSmall(t *testing.T) {
	if bal.Powers.Gravity.Radius > 250 {
		t.Fatalf("the range should not be massive: %.0f", bal.Powers.Gravity.Radius)
	}
	w := emptyArena()
	openBall(w, 500, 120, false)
	out := gravEnemy(w, 500+bal.Powers.Gravity.Radius+25, 120)
	out.stun = 5 // it would otherwise walk into the field
	step(w, 30, Input{})
	if out.pulled > 0 || out.thrown {
		t.Fatal("an enemy outside the field is not touched")
	}
}

func TestGravityLeavesTheHeroAlone(t *testing.T) {
	w := emptyArena()
	h := w.Hero
	openBall(w, h.Pos.X+40, h.Pos.Y, false)
	at := h.Pos
	step(w, 60, Input{})
	if h.Pos != at {
		t.Fatalf("the hero is not pulled along: %+v -> %+v", at, h.Pos)
	}
}

func TestGravityNoLongerLiftsEnemiesToTheCeiling(t *testing.T) {
	w, e := arena(Melee)
	e.cd = 99
	w.Hero.Energy = bal.Hero.MaxEnergy
	step(w, 1, Input{Force: true})
	step(w, 120, Input{})
	if e.Pos.Z > 1 {
		t.Fatalf("the old room-wide inversion is gone: z=%.1f", e.Pos.Z)
	}
}

func TestBlackHoleSwallowsEnemyBullets(t *testing.T) {
	w := emptyArena()
	openBall(w, 500, 120, false)
	b := newBullet(Vec3{X: 600, Y: 120, Z: bal.Powers.Gravity.Height}, Vec3{X: -1}, bal.Projectiles.Bullet.Speed, 7)
	w.Projs = []*Projectile{b}
	step(w, 15, Input{})
	if b.Life > 0 {
		t.Fatalf("a bullet that reaches the core is swallowed: pos %+v", b.Pos)
	}
}

func TestWhiteHoleTurnsBulletsAway(t *testing.T) {
	w := emptyArena()
	openBall(w, 500, 120, true)
	b := newBullet(Vec3{X: 600, Y: 120, Z: bal.Powers.Gravity.Height}, Vec3{X: -1}, 400, 7)
	w.Projs = []*Projectile{b}
	step(w, 40, Input{})
	if b.Vel.X <= 0 || b.Pos.X < 500 {
		t.Fatalf("a slow bullet should be shoved back: pos %+v vel %+v", b.Pos, b.Vel)
	}
}

func TestBlackHoleDragsTheCoinToo(t *testing.T) {
	w := emptyArena()
	openBall(w, 500, 120, false)
	coin := newShield(Vec3{X: 600, Y: 120}, Vec3{X: 1})
	coin.Age, coin.R, coin.Life = 5, bal.Powers.Size.MaxRadius, 50
	w.Shield = coin
	step(w, 20, Input{})
	if coin.Vel.X >= 0 || coin.Pos.X >= 600 {
		t.Fatalf("the coin should be drawn in: x=%.0f vx=%.0f", coin.Pos.X, coin.Vel.X)
	}
}

// Fast bodies in the field crash into each other, and into the room.
func TestEnemiesPulledTogetherCrashAndTakeDamage(t *testing.T) {
	w := emptyArena()
	openBall(w, 500, 120, false)
	a, b := gravEnemy(w, 500-110, 120), gravEnemy(w, 500+110, 120)
	aura := w.Aura
	step(w, 60, Input{})
	if a.HP >= 500 && b.HP >= 500 {
		t.Fatal("two enemies dragged into each other should crash")
	}
	if w.Aura <= aura {
		t.Fatal("the crash should score")
	}
}

func TestWhiteHoleFlingsEnemiesIntoTheWall(t *testing.T) {
	w := emptyArena()
	openBall(w, RoomW-120, 120, true)
	e := gravEnemy(w, RoomW-120+50, 120)
	step(w, 60, Input{})
	if e.HP >= 500 {
		t.Fatalf("an enemy shoved into the wall should be hurt: hp %.1f", e.HP)
	}
}

func TestSlowDriftInTheFieldDoesNotHurt(t *testing.T) {
	w := emptyArena()
	openBall(w, 500, 120, false)
	e := gravEnemy(w, 500+bal.Powers.Gravity.Radius-10, 120) // right at the faint edge
	step(w, 10, Input{})
	if e.HP != 500 || e.thrown {
		t.Fatal("the edge of the field is a gentle tug, not a crash")
	}
}

// --- item 18: combining with momentum ---------------------------------------

// The hero stands far enough from the ball that only the field can reach.
func comboArena() (*World, *GravBall) {
	w := emptyArena()
	w.Hero.Pos = Vec3{X: 500, Y: 380}
	return w, openBall(w, 500, 100, false)
}

func TestMomentumBoostsWhatIsCarriedInTheField(t *testing.T) {
	w, _ := comboArena()
	e := gravEnemy(w, 500+90, 100)
	// The field is strong now: the body whips through the centre, so catch it at speed.
	before := 0.0
	for range 60 {
		step(w, 1, Input{})
		if before = e.Vel.FlatLen(); before >= 300 {
			break
		}
	}
	if before < 150 {
		t.Fatalf("setup: it should be moving, got %.0f", before)
	}
	step(w, 1, Input{Momentum: true})
	if after := e.Vel.FlatLen(); after < 1.7*before || !e.thrown {
		t.Fatalf("the field's momentum should be multiplied: %.0f -> %.0f (thrown=%v)", before, after, e.thrown)
	}
}

func TestMomentumFlingsAnEnemyAtRestInTheField(t *testing.T) {
	w, g := comboArena()
	e := gravEnemy(w, g.Pos.X+60, g.Pos.Y)
	step(w, 1, Input{Momentum: true})
	if e.Vel.X < bal.Powers.Gravity.BoostMin*0.75 || !e.thrown {
		t.Fatalf("a body at rest in the field is flung out of it: vel %+v", e.Vel)
	}
}

func TestMomentumOnlyBoostsWhatIsInTheField(t *testing.T) {
	w, g := comboArena()
	out := gravEnemy(w, g.Pos.X+bal.Powers.Gravity.Radius+40, g.Pos.Y)
	step(w, 1, Input{Momentum: true})
	if out.thrown || out.stun > 0 {
		t.Fatal("outside the field, and out of the hero's own reach, nothing happens")
	}
}

func TestBoostedBodiesFlyFasterThanAThrow(t *testing.T) {
	w, g := comboArena()
	e := gravEnemy(w, g.Pos.X+60, g.Pos.Y)
	step(w, 1, Input{Momentum: true})
	if e.Vel.FlatLen() < 0.5*bal.Powers.Momentum.ThrowSpeed {
		t.Fatalf("a boosted body should be launched hard: %.0f", e.Vel.FlatLen())
	}
}

func TestMomentumBoostsAndReflectsBulletsInTheField(t *testing.T) {
	w, g := comboArena()
	b := newBullet(Vec3{X: g.Pos.X + 120, Y: g.Pos.Y, Z: bal.Powers.Gravity.Height}, Vec3{X: -1}, 300, 7)
	w.Projs = []*Projectile{b}
	step(w, 1, Input{Momentum: true})
	if !b.FromHero || b.Vel.X <= 300*bal.Projectiles.Reflect.SpeedUp*0.9 {
		t.Fatalf("a bullet in the field is thrown back faster than it came: %+v", b.Vel)
	}
}

// --- item 19: momentum is shorter and stronger --------------------------------

func TestMomentumReachIsShorterButHitsHarder(t *testing.T) {
	w, e := arena(Melee)
	e.cd = 99
	e.Pos.X = w.Hero.Pos.X + 150
	far := newEnemy(Melee, Vec3{X: w.Hero.Pos.X - 260, Y: w.Hero.Pos.Y}, 1)
	far.cd = 99
	w.Enemies = append(w.Enemies, far)
	step(w, 1, Input{Momentum: true})
	if !e.thrown || e.Vel.X < 1100 {
		t.Fatalf("a close enemy is flung hard: thrown=%v vx=%.0f", e.thrown, e.Vel.X)
	}
	if far.thrown {
		t.Fatal("260 units is out of reach now")
	}
	if bal.Powers.Momentum.Range >= 300 || bal.Powers.Momentum.ThrowSpeed <= 900 {
		t.Fatalf("less range (was 300), more power (was 900): %.0f, %.0f", bal.Powers.Momentum.Range, bal.Powers.Momentum.ThrowSpeed)
	}
}

func TestReflectedBulletsComeBackFasterAndHarder(t *testing.T) {
	w := emptyArena()
	b := newBullet(Vec3{X: w.Hero.Pos.X + 100, Y: w.Hero.Pos.Y, Z: 40}, Vec3{X: -1}, bal.Projectiles.Bullet.Speed, 7)
	w.Projs = []*Projectile{b}
	step(w, 1, Input{Momentum: true})
	if got := b.Vel.Len(); got < bal.Projectiles.Bullet.Speed*bal.Projectiles.Reflect.SpeedUp*0.99 || b.Damage < 20 {
		t.Fatalf("speed %.0f damage %.0f", got, b.Damage)
	}
}

func TestShiftMomentumPullsEnemiesToTheHero(t *testing.T) {
	w := emptyArena()
	h := w.Hero
	e := gravEnemy(w, h.Pos.X+190, h.Pos.Y)
	step(w, 1, Input{Momentum: true, Modifier: true})
	if e.Vel.X >= 0 || !e.thrown {
		t.Fatalf("it should be dragged toward the hero: vel %+v", e.Vel)
	}
	step(w, 40, Input{})
	gap, want := e.Pos.X-h.Pos.X, e.Radius+h.Radius+bal.Powers.Momentum.PullStop
	if abs(gap-want) > 15 {
		t.Fatalf("it should stop just in front of the hero: gap %.0f, wanted %.0f", gap, want)
	}
	if e.stun <= 0 {
		t.Fatal("and be left stunned, in kicking reach")
	}
	if e.HP != 500 {
		t.Fatal("being pulled hurts nothing unless it crashes")
	}
}

func TestShiftMomentumPullsFromAnyDirection(t *testing.T) {
	w := emptyArena()
	h := w.Hero
	e := gravEnemy(w, h.Pos.X, h.Pos.Y-170)
	step(w, 1, Input{Momentum: true, Modifier: true})
	if e.Vel.Y <= 0 {
		t.Fatalf("an enemy behind the hero is pulled toward him: vel %+v", e.Vel)
	}
}

func TestShiftMomentumLeavesFarEnemiesAndBulletsAlone(t *testing.T) {
	w := emptyArena()
	h := w.Hero
	far := gravEnemy(w, h.Pos.X+bal.Powers.Momentum.Range+60, h.Pos.Y)
	b := newBullet(Vec3{X: h.Pos.X + 120, Y: h.Pos.Y, Z: 40}, Vec3{X: -1}, 200, 7)
	w.Projs = []*Projectile{b}
	step(w, 1, Input{Momentum: true, Modifier: true})
	if far.thrown || far.stun > 0 {
		t.Fatal("out of reach")
	}
	if b.FromHero || b.Vel.X != -200 {
		t.Fatalf("pulling a bullet in would only hit the hero, so it is left alone: %+v", b.Vel)
	}
}

func TestShiftMomentumPullsTheCoinIn(t *testing.T) {
	w := emptyArena()
	h := w.Hero
	coin := newShield(Vec3{X: h.Pos.X + 150, Y: h.Pos.Y}, Vec3{X: 1})
	coin.Age, coin.R, coin.Life = 5, bal.Powers.Size.MaxRadius, 50
	w.Shield = coin
	step(w, 1, Input{Momentum: true, Modifier: true, MoveY: 1})
	if coin.Vel.X >= 0 {
		t.Fatalf("the coin should come toward the hero whatever direction is held: %+v", coin.Vel)
	}
	step(w, 60, Input{})
	if coin.Pos.X > h.Pos.X+120 || coin.Pos.X < h.Pos.X {
		t.Fatalf("it should end up just in front of him: coin x=%.0f hero x=%.0f", coin.Pos.X, h.Pos.X)
	}
}

func TestPulledEnemiesCrashIntoEachOther(t *testing.T) {
	w := emptyArena()
	h := w.Hero
	near := gravEnemy(w, h.Pos.X+120, h.Pos.Y)
	far := gravEnemy(w, h.Pos.X+200, h.Pos.Y)
	aura := w.Aura
	step(w, 1, Input{Momentum: true, Modifier: true})
	step(w, 40, Input{})
	if near.HP >= 500 && far.HP >= 500 {
		t.Fatal("the pulled enemy that catches up with the one in front should crash into it")
	}
	if w.Aura <= aura {
		t.Fatal("and it should score")
	}
}
