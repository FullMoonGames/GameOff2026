package game

import "testing"

// --- item 3: the space-shift cone is small ----------------------------------

func TestSpaceShiftOnlyGrabsWhatIsClose(t *testing.T) {
	w := NewWorld()
	w.Enemies = nil
	h := w.Hero
	h.Facing = Vec3{X: 1}
	at := func(fwd, lat float64) *Enemy {
		e := newEnemy(Melee, Vec3{X: h.Pos.X + fwd, Y: h.Pos.Y + lat}, 1)
		e.cd = 99
		w.Enemies = append(w.Enemies, e)
		return e
	}
	near, edge := at(100, 0), at(150, 80)
	farAhead, wideOfIt, behind := at(400, 0), at(60, 150), at(-120, 0)
	h.Energy = 2
	step(w, 1, Input{Dimension: true, Modifier: true, MoveY: -1})
	for name, e := range map[string]*Enemy{"close ahead": near, "near the cone's edge": edge} {
		if !e.inWall() {
			t.Errorf("%s should be grabbed", name)
		}
	}
	for name, e := range map[string]*Enemy{"far ahead": farAhead, "far to the side": wideOfIt, "behind": behind} {
		if e.inWall() {
			t.Errorf("%s should be left alone", name)
		}
	}
}

func TestSpaceShiftConeIsSmall(t *testing.T) {
	if bal.Powers.Dimension.ShiftRange > 250 || shiftHalfWidth(bal.Powers.Dimension.ShiftRange) > 150 {
		t.Fatalf("the cone should only reach what is close: range %.0f, half-width %.0f", bal.Powers.Dimension.ShiftRange, shiftHalfWidth(bal.Powers.Dimension.ShiftRange))
	}
}

func TestSpaceShiftIgnoresFarBullets(t *testing.T) {
	w, _ := arena(Melee)
	w.Enemies = nil
	faceRight(w)
	h := w.Hero
	far := newBullet(Vec3{X: h.Pos.X + 400, Y: h.Pos.Y, Z: 50}, Vec3{X: -1}, 500, 7)
	w.Projs = []*Projectile{far}
	h.Energy = 2
	step(w, 1, Input{Dimension: true, Modifier: true})
	if far.inWall() || h.Energy < 2 {
		t.Fatal("a bullet far down the line must not be grabbed, and nothing is spent")
	}
}

// --- item 4: momentum shift --------------------------------------------------

func TestMomentumThrowsEnemiesAwayFromHero(t *testing.T) {
	w, e := arena(Melee)
	e.cd = 99
	// Near the left wall, so the long throw (it slides about 650 units) ends before the far wall.
	w.Hero.Pos.X = 60
	e.Pos.X = w.Hero.Pos.X + 100
	hp := e.HP
	step(w, 1, Input{Momentum: true})
	if !e.thrown || e.Vel.X < 0.8*bal.Powers.Momentum.ThrowSpeed || abs(e.Vel.Y) > 1 {
		t.Fatalf("an enemy to the right should be flung right, got thrown=%v vel=%+v", e.thrown, e.Vel)
	}
	x := e.Pos.X
	step(w, 10, Input{})
	if e.Vel.X <= 0 || e.Vel.X >= bal.Powers.Momentum.ThrowSpeed {
		t.Fatalf("it should be slowing down on its own, vx=%.0f", e.Vel.X)
	}
	farthest := x
	for range 120 {
		step(w, 1, Input{})
		farthest = max(farthest, e.Pos.X)
	}
	if farthest-x < 150 {
		t.Fatalf("it should have slid a fair way: %.0f -> %.0f", x, farthest)
	}
	if e.HP != hp {
		t.Fatalf("with nothing to crash into it takes no damage: hp %.1f -> %.1f", hp, e.HP)
	}
}

func TestThrownEnemyDecelerates(t *testing.T) {
	w, e := arena(Melee)
	e.cd = 99
	w.Hero.Pos.X = 200 // a long way from the far wall, so it does not crash in the 20 frames
	e.Pos.X = w.Hero.Pos.X + 100
	step(w, 1, Input{Momentum: true})
	prev := e.Vel.X
	for range 20 {
		step(w, 1, Input{})
		if e.Vel.X > prev+0.01 {
			t.Fatalf("speed must only fall: %.1f -> %.1f", prev, e.Vel.X)
		}
		prev = e.Vel.X
	}
	if prev <= 0 || prev > bal.Powers.Momentum.ThrowSpeed-bal.Enemies.Common.Decel*0.3 {
		t.Fatalf("it should have lost speed at the enemy deceleration, vx=%.0f", prev)
	}
}

func TestThrownEnemyCrashingIntoTheWallTakesDamage(t *testing.T) {
	w, e := arena(Melee)
	e.cd = 99
	e.HP, e.MaxHP = 500, 500
	e.Pos.X = RoomW - 160
	w.Hero.Pos.X = RoomW - 260
	aura := w.Aura
	step(w, 1, Input{Momentum: true})
	step(w, 60, Input{})
	if e.HP >= 500 {
		t.Fatalf("it should be hurt by the wall: hp %.1f", e.HP)
	}
	if w.Aura <= aura {
		t.Fatal("a crash should score aura")
	}
	if e.thrown {
		t.Fatal("it is an ordinary enemy again after the crash")
	}
}

func TestThrownEnemyCrashingIntoAnotherHurtsBothAndChains(t *testing.T) {
	w, a := arena(Melee)
	a.cd, a.HP, a.MaxHP = 99, 500, 500
	a.Pos.X = w.Hero.Pos.X + 70
	// The other enemy stands just out of reach of the shift, in the thrown one's path.
	b := newEnemy(Melee, Vec3{X: w.Hero.Pos.X + bal.Powers.Momentum.Range + 20, Y: a.Pos.Y}, 1)
	b.cd, b.HP, b.MaxHP, b.stun = 99, 500, 500, 5
	w.Enemies = []*Enemy{a, b}
	aura := w.Aura
	step(w, 1, Input{Momentum: true})
	if b.thrown {
		t.Fatal("setup: b should be out of reach of the shift")
	}
	step(w, 30, Input{})
	if b.HP >= 500 || w.Aura <= aura {
		t.Fatalf("the enemy that got hit should take damage and the crash should score: hp %.1f", b.HP)
	}
	if a.HP >= 500 {
		t.Fatal("the thrower is hurt in the crash too")
	}
	if b.Vel.X <= 0 && !b.thrown {
		t.Fatal("the enemy that was hit should itself be sent flying")
	}
}

func TestThrownEnemyCrashingIntoTheCoinIsHurtByIt(t *testing.T) {
	w, e := arena(Melee)
	e.cd, e.HP, e.MaxHP = 99, 500, 500
	e.Pos = Vec3{X: w.Hero.Pos.X + 100, Y: w.Hero.Pos.Y}
	coin := newShield(Vec3{X: w.Hero.Pos.X + 260, Y: w.Hero.Pos.Y}, Vec3{X: 1})
	coin.Age, coin.R, coin.Life = 5, bal.Powers.Size.MaxRadius, 50
	w.Shield = coin
	aura := w.Aura
	e.throwAway(w, w.Hero.Pos)
	step(w, 40, Input{})
	if e.HP >= 500 || w.Aura <= aura {
		t.Fatalf("hitting the coin should hurt and score: hp %.1f, aura %d", e.HP, w.Aura)
	}
	if e.Pos.X > coin.Pos.X {
		t.Fatalf("a standing coin is a wall: the enemy ended up past it (%.0f vs %.0f)", e.Pos.X, coin.Pos.X)
	}
}

// A wall that is closer is hit while the enemy is still fast, so it hurts more.
func TestFasterCrashesHurtMore(t *testing.T) {
	hurt := func(gap float64) float64 {
		w, e := arena(Melee)
		e.cd, e.HP, e.MaxHP = 99, 500, 500
		e.Pos = Vec3{X: RoomW - e.Radius - gap, Y: w.Hero.Pos.Y}
		w.Hero.Pos.X = e.Pos.X - 100
		step(w, 1, Input{Momentum: true})
		step(w, 60, Input{})
		return 500 - e.HP
	}
	if close, far := hurt(30), hurt(250); close <= 0 || far <= 0 || close <= far {
		t.Fatalf("a faster crash should hurt more: close=%.1f far=%.1f", close, far)
	}
}

func TestMomentumReflectsNearbyEnemyBullets(t *testing.T) {
	w, shooter := arena(Ranged)
	shooter.cd, shooter.HP, shooter.MaxHP = 99, 500, 500
	shooter.Pos = Vec3{X: w.Hero.Pos.X + 400, Y: w.Hero.Pos.Y}
	near := newBullet(Vec3{X: w.Hero.Pos.X + 120, Y: w.Hero.Pos.Y, Z: 40}, Vec3{X: -1}, bal.Projectiles.Bullet.Speed, 7)
	far := newBullet(Vec3{X: w.Hero.Pos.X + 380, Y: w.Hero.Pos.Y + 150, Z: 40}, Vec3{X: -1}, bal.Projectiles.Bullet.Speed, 7)
	w.Projs = []*Projectile{near, far}
	step(w, 1, Input{Momentum: true})
	if near.Vel.X <= 0 || !near.FromHero || !near.Reflected {
		t.Fatalf("the bullet should be sent back the way it came, got %+v", near.Vel)
	}
	if far.Vel.X >= 0 || far.FromHero {
		t.Fatal("a bullet out of reach is left alone")
	}
	step(w, 40, Input{})
	if shooter.HP >= 500 {
		t.Fatal("a reflected bullet should hurt the one who fired it")
	}
}

func TestMomentumDoesNotTouchEnemiesOutOfReach(t *testing.T) {
	w, e := arena(Melee)
	e.cd = 99
	e.Pos.X = w.Hero.Pos.X + bal.Powers.Momentum.Range + 80
	step(w, 1, Input{Momentum: true})
	if e.thrown {
		t.Fatal("an enemy out of reach should not be thrown")
	}
}

func TestMomentumCancelsAnAttackInProgress(t *testing.T) {
	w, e := arena(Melee)
	e.cd = 0
	step(w, 3, Input{})
	if e.state != stWindup {
		t.Fatal("setup: the enemy should be winding up")
	}
	hp := w.Hero.HP
	step(w, 1, Input{Momentum: true})
	step(w, 60, Input{})
	if e.state == stStrike || w.Hero.HP != hp {
		t.Fatal("a thrown enemy loses its swing")
	}
}

// The coin is thrown too, but it keeps its speed far longer than an enemy.
func TestCoinSlowsMoreGentlyThanEnemies(t *testing.T) {
	if bal.Powers.Size.Friction >= bal.Enemies.Common.Decel/2 {
		t.Fatalf("the coin is not resisting, so it should decelerate much less than an enemy: %.0f vs %.0f", bal.Powers.Size.Friction, bal.Enemies.Common.Decel)
	}
}

// --- item 2: the coin has a facing ------------------------------------------

func TestCoinFacesTheWayTheDodgeWould(t *testing.T) {
	cases := []struct {
		name string
		in   Input
		want Vec3
	}{
		{"Q lays it flat facing down", Input{SurfUp: true}, Vec3{Z: -1}},
		{"E lays it flat facing up", Input{SurfDown: true}, Vec3{Z: 1}},
		{"W is the back-wall plane", Input{MoveY: -1}, Vec3{Y: 1}},
		{"A is the left-wall plane", Input{MoveX: -1}, Vec3{X: 1}},
		{"D is the right-wall plane", Input{MoveX: 1}, Vec3{X: -1}},
	}
	for _, c := range cases {
		w, _ := arena(Melee)
		w.Enemies = nil
		w.Hero.Energy = bal.Hero.MaxEnergy
		in := c.in
		in.Size = true
		step(w, 1, in)
		if w.Shield == nil || w.Shield.Normal != c.want {
			t.Errorf("%s: got %+v", c.name, w.Shield)
		}
	}
}

func TestCoinWithNoKeyFacesTheHeroFacing(t *testing.T) {
	w, _ := arena(Melee)
	w.Enemies = nil
	w.Hero.Energy = bal.Hero.MaxEnergy
	w.Hero.Facing = Vec3{X: 1}
	step(w, 1, Input{Size: true})
	if w.Shield.Normal != (Vec3{X: 1}) {
		t.Fatalf("expected the coin to face the way the hero faces, got %+v", w.Shield.Normal)
	}
}

// What a coin blocks depends on how it is turned.
func TestCoinHitboxFollowsItsFacing(t *testing.T) {
	standing := newShield(Vec3{X: 500, Y: 200}, Vec3{X: 1})
	standing.R = bal.Powers.Size.MaxRadius
	if _, ok := standing.overlaps(500, 200+60, 0, 70, 18); !ok {
		t.Error("a body along the face of a standing coin should touch it")
	}
	if _, ok := standing.overlaps(500+60, 200, 0, 70, 18); ok {
		t.Error("a body in front of the face, off its thickness, is clear of it")
	}
	if _, ok := standing.overlaps(500, 200+200, 0, 70, 18); ok {
		t.Error("a body past the rim is clear of it")
	}

	lying := newShield(Vec3{X: 500, Y: 200}, Vec3{Z: 1})
	lying.R = bal.Powers.Size.MaxRadius
	if _, ok := lying.overlaps(500+50, 200+30, 0, 70, 18); !ok {
		t.Error("an enemy standing on a coin lying on the floor touches it")
	}
	if _, ok := lying.overlaps(500+50, 200+30, 100, 180, 18); ok {
		t.Error("an enemy high above a coin lying on the floor does not")
	}
}

func TestCoinBlocksABulletOnlyThroughItsFace(t *testing.T) {
	block := func(from, dir Vec3) bool {
		w, _ := arena(Ranged)
		w.Enemies = nil
		c := newShield(Vec3{X: 500, Y: 200}, Vec3{X: 1})
		c.Age, c.R, c.Life = 5, bal.Powers.Size.MaxRadius, 50
		w.Shield = c
		p := newBullet(from, dir, bal.Projectiles.Bullet.Speed, 7)
		w.Projs = []*Projectile{p}
		step(w, 30, Input{})
		return p.Life <= 0
	}
	if !block(Vec3{X: 800, Y: 200, Z: 40}, Vec3{X: -1}) {
		t.Error("a bullet coming at the face should be blocked")
	}
	if block(Vec3{X: 545, Y: 20, Z: 40}, Vec3{Y: 1}) {
		t.Error("a bullet skimming past the edge of the coin (travelling along its plane) is not blocked")
	}
}

func TestStandingCoinIsAWallToEnemies(t *testing.T) {
	w, e := arena(Melee)
	e.cd = 99
	c := newShield(Vec3{X: 500, Y: 200}, Vec3{X: 1})
	c.Age, c.R, c.Life = 5, bal.Powers.Size.MaxRadius, 50
	w.Shield = c
	e.Pos = Vec3{X: 500 + 5, Y: 200}
	step(w, 1, Input{})
	if abs(e.Pos.X-500) < bal.Powers.Size.HalfThickness+e.Radius-1 {
		t.Fatalf("an enemy overlapping the face should be pushed clear, x=%.1f", e.Pos.X)
	}
}

func TestPushedCoinCarriesOnWithItsFacing(t *testing.T) {
	w, e := arena(Melee)
	e.Pos = Vec3{X: 60, Y: 60}
	e.cd = 99
	c := newShield(Vec3{X: 300, Y: 200}, Vec3{Y: 1})
	c.Age, c.R, c.Life = 5, bal.Powers.Size.MaxRadius, 50
	w.Shield = c
	w.Hero.Energy = bal.Hero.MaxEnergy
	step(w, 1, Input{Momentum: true, MoveX: 1})
	step(w, 30, Input{})
	if c.Normal != (Vec3{Y: 1}) {
		t.Fatalf("the coin keeps its facing while it slides: %+v", c.Normal)
	}
	if c.Pos.X <= 300 {
		t.Fatal("and it travels")
	}
}
