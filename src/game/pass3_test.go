package game

import "testing"

// --- item 10: coin shield + momentum shift ---------------------------------

// shieldArena puts a hero facing right with a big shield out and a sturdy enemy
// well ahead of it, in the shield's path.
func shieldArena() (*World, *Enemy) {
	w, e := arena(Melee)
	e.HP, e.MaxHP, e.cd = 500, 500, 99
	w.Hero.Facing = Vec3{X: 1}
	w.Hero.Energy = bal.Hero.MaxEnergy
	e.Pos = Vec3{X: w.Hero.Pos.X + 330, Y: w.Hero.Pos.Y}
	step(w, 1, Input{Size: true})
	step(w, 20, Input{}) // let the shield finish growing
	return w, e
}

func TestMomentumPlusDirectionPushesShield(t *testing.T) {
	w, e := shieldArena()
	hp, aura := e.HP, w.Aura
	e.bound = 0 // it was tied up by the size shift; let it be a plain target
	step(w, 1, Input{Momentum: true, MoveX: 1})
	if w.Shield == nil || w.Shield.Vel.X <= 0 {
		t.Fatalf("shield should be moving right, got %+v", w.Shield)
	}
	step(w, 60, Input{})
	if e.HP >= hp {
		t.Fatalf("an enemy hit by the moving shield should take damage: hp %.1f", e.HP)
	}
	if w.Aura <= aura {
		t.Fatal("hitting an enemy with the moving shield should raise the aura meter")
	}
}

func TestMovingShieldHurtsMoreWhenFaster(t *testing.T) {
	dmg := func(speed float64) float64 {
		w, e := shieldArena()
		e.bound = 0
		hp := e.HP
		w.Shield.Vel = Vec3{X: speed}
		w.Shield.hit = map[*Enemy]bool{}
		step(w, 60, Input{})
		return hp - e.HP
	}
	if slow, fast := dmg(300), dmg(780); slow <= 0 || fast <= slow {
		t.Fatalf("speed should scale damage: slow=%.1f fast=%.1f", slow, fast)
	}
}

func TestShieldHitsEachEnemyOncePerPush(t *testing.T) {
	w, e := shieldArena()
	e.bound = 0
	hp := e.HP
	step(w, 1, Input{Momentum: true, MoveX: 1})
	step(w, 90, Input{})
	if hp-e.HP > 56 { // one hit is capped at 55
		t.Fatalf("a single push should hit an enemy once, lost %.1f hp", hp-e.HP)
	}
}

func TestShieldPushAndStopsAtWall(t *testing.T) {
	w, e := shieldArena()
	e.Pos = Vec3{X: 60, Y: 60} // out of the way
	step(w, 1, Input{Momentum: true, MoveX: 1})
	step(w, 200, Input{})
	if w.Shield != nil && w.Shield.Pos.X > RoomW-w.Shield.R {
		t.Fatalf("shield left the room: x=%.1f", w.Shield.Pos.X)
	}
}

// With no direction held the coin is thrown away from the hero.
func TestMomentumWithoutDirectionThrowsCoinAwayFromHero(t *testing.T) {
	w, _ := shieldArena()
	step(w, 1, Input{Momentum: true})
	if w.Shield.Vel.X <= 0 || abs(w.Shield.Vel.Y) > 1 {
		t.Fatalf("the coin sits ahead of the hero (to the right); it should be thrown right, got %+v", w.Shield.Vel)
	}
}

func TestMomentumWithNoShieldStillCasts(t *testing.T) {
	w, e := arena(Melee)
	e.cd = 99
	w.Hero.Energy = bal.Hero.MaxEnergy
	step(w, 1, Input{Momentum: true, MoveX: 1})
	if w.Hero.MomentumT <= 0 || w.Shield != nil {
		t.Fatal("momentum shift should work with no coin out")
	}
}

// --- item 11: time shift as a 4D shift --------------------------------------

func blitzArena(n int) (*World, []*Enemy) {
	w := NewWorld()
	w.Enemies = nil
	var es []*Enemy
	for i := range n {
		e := newEnemy(Melee, Vec3{X: 150 + float64(i)*300, Y: 120 + float64(i%2)*140}, 1)
		e.HP, e.MaxHP, e.cd = 500, 500, 99
		es = append(es, e)
	}
	w.Enemies = es
	w.Hero.Ult = bal.Hero.MaxUlt
	return w, es
}

func TestTimeShiftPutsACopyBesideEveryEnemy(t *testing.T) {
	w, es := blitzArena(3)
	step(w, 1, Input{Time: true})
	if w.Blitz == nil || len(w.Blitz.clones) != 3 || w.TimeStop <= 0 {
		t.Fatalf("expected a frozen world with 3 copies, got %+v", w.Blitz)
	}
	if w.Hero.Ult != 0 {
		t.Fatal("the ult gauge should be spent")
	}
	for i, c := range w.Blitz.clones {
		if c.target != es[i] {
			t.Fatalf("copy %d has the wrong target", i)
		}
		if d := c.at.Sub(es[i].Pos).FlatLen(); d > 80 || d < 20 {
			t.Fatalf("copy %d should stand beside its enemy, distance %.1f", i, d)
		}
	}
}

func TestTimeShiftFreezesWorldThenBlastsEnemiesAndHeroReturns(t *testing.T) {
	w, es := blitzArena(3)
	origin := w.Hero.Pos
	start := make([]Vec3, len(es))
	for i, e := range es {
		start[i] = e.Pos
	}
	step(w, 1, Input{Time: true})

	// Frozen: the hero's keys do nothing and no enemy moves or is hurt yet.
	step(w, 40, Input{MoveX: 1, Kick: true, Throw: true})
	if w.Hero.Pos != origin {
		t.Fatalf("the hero must stay where he began: %+v -> %+v", origin, w.Hero.Pos)
	}
	for i, e := range es {
		if e.Pos != start[i] || e.HP != 500 {
			t.Fatalf("enemy %d should be frozen and untouched until time resumes", i)
		}
	}
	if len(w.Projs) != 0 {
		t.Fatal("the hero cannot throw while in the 4D shift")
	}

	step(w, 80, Input{})
	if w.Blitz != nil || w.TimeStop > 0 {
		t.Fatal("time should have resumed")
	}
	if w.Hero.Pos != origin {
		t.Fatalf("the hero should be back where he started: %+v -> %+v", origin, w.Hero.Pos)
	}
	for i, e := range es {
		if e.HP >= 500 {
			t.Fatalf("enemy %d should have been hit", i)
		}
		if e.Pos.Sub(start[i]).Len() < 20 {
			t.Fatalf("enemy %d should have been blasted away from where it stood", i)
		}
	}
	if w.Aura <= 0 {
		t.Fatal("the blast should score aura")
	}
}

func TestTimeShiftBlastPushesEnemiesAwayFromTheHero(t *testing.T) {
	w, es := blitzArena(1)
	e := es[0]
	e.Pos = Vec3{X: w.Hero.Pos.X + 200, Y: w.Hero.Pos.Y}
	x := e.Pos.X
	step(w, 1, Input{Time: true})
	step(w, 110, Input{})
	if e.Pos.X <= x {
		t.Fatalf("an enemy to the hero's right should be blasted further right: %.1f -> %.1f", x, e.Pos.X)
	}
}

func TestTimeShiftNeedsATargetAndAFullGauge(t *testing.T) {
	w, _ := blitzArena(0)
	step(w, 1, Input{Time: true})
	if w.TimeStop > 0 || w.Hero.Ult != bal.Hero.MaxUlt {
		t.Fatal("with no enemies the ult must not be spent")
	}
	w, _ = blitzArena(2)
	w.Hero.Ult = bal.Hero.MaxUlt - 1
	step(w, 1, Input{Time: true})
	if w.TimeStop > 0 {
		t.Fatal("the gauge must be full")
	}
}

func TestTimeShiftFromInsideASurface(t *testing.T) {
	w, es := blitzArena(2)
	w.Hero.Energy = bal.Hero.MaxEnergy
	step(w, 1, Input{Dimension: true})
	if !w.Hero.Phased {
		t.Fatal("setup: hero should be phased")
	}
	step(w, 1, Input{Time: true})
	if w.Hero.Phased || w.TimeStop <= 0 {
		t.Fatal("the 4D shift should work from inside a surface and put the hero back in the room")
	}
	for _, e := range es {
		if e.HP != 500 {
			t.Fatal("leaving the surface for the 4D shift must not chain-strike")
		}
	}
}

func TestShiftedEnemyIsLeftOutOfTheBlitz(t *testing.T) {
	w, es := blitzArena(2)
	es[0].enterSurface(w, SurfBack)
	step(w, 1, Input{Time: true})
	if len(w.Blitz.clones) != 1 || w.Blitz.clones[0].target != es[1] {
		t.Fatal("only the enemy that is in the room can be targeted")
	}
}

// --- item 12: wind-ups -------------------------------------------------------

func TestMeleeAttackNeverLandsBeforeMinWindup(t *testing.T) {
	w, e := arena(Melee)
	e.cd = 0
	hp := w.Hero.HP
	start := -1
	for f := range 120 {
		w.Update(Input{})
		if start < 0 && e.state == stWindup {
			start = f
		}
		if w.Hero.HP < hp {
			if start < 0 {
				t.Fatal("hit without any wind-up")
			}
			if got := float64(f-start) * Dt; got < bal.Enemies.Common.MinWindup-Dt {
				t.Fatalf("the attack landed %.2fs after the wind-up began, need at least %.2fs", got, bal.Enemies.Common.MinWindup)
			}
			return
		}
	}
	t.Fatal("the enemy never attacked")
}

func TestRangedShotNeverFiresBeforeMinWindup(t *testing.T) {
	w, e := arena(Ranged)
	e.cd = 0
	start := -1
	for f := range 120 {
		w.Update(Input{})
		if start < 0 && e.state == stWindup {
			start = f
		}
		if len(w.Projs) > 0 {
			if start < 0 {
				t.Fatal("fired without any wind-up")
			}
			if got := float64(f-start) * Dt; got < bal.Enemies.Common.MinWindup-Dt {
				t.Fatalf("fired %.2fs after the wind-up began, need at least %.2fs", got, bal.Enemies.Common.MinWindup)
			}
			return
		}
	}
	t.Fatal("the enemy never fired")
}

func TestWindupsAreAtLeastTheMinimum(t *testing.T) {
	if bal.Enemies.Melee.Windup < bal.Enemies.Common.MinWindup || bal.Enemies.Ranged.Windup < bal.Enemies.Common.MinWindup {
		t.Fatal("the tuned wind-ups must not be below the minimum")
	}
}

func TestSidesteppingASwingMakesTheEnemyWhiff(t *testing.T) {
	w, e := arena(Melee)
	e.cd = 0
	step(w, 1, Input{})
	if e.state != stWindup {
		t.Fatal("setup: the enemy should be winding up")
	}
	// The swing is locked toward where the hero was. Slip around to its side.
	perp := Vec3{X: -e.atkDir.Y, Y: e.atkDir.X}
	w.Hero.Pos = e.Pos.Add(perp.Scale(60))
	hp := w.Hero.HP
	step(w, 40, Input{})
	if w.Hero.HP != hp {
		t.Fatalf("the swing should miss a hero who stepped out of its arc: hp %.1f -> %.1f", hp, w.Hero.HP)
	}
}

func TestEnemiesDoNotAllAttackAtOnce(t *testing.T) {
	w := NewWorld()
	w.Enemies = nil
	for i := range 5 {
		e := newEnemy(Melee, Vec3{X: w.Hero.Pos.X + 50 + float64(i)*6, Y: w.Hero.Pos.Y + float64(i)*8}, 1)
		e.cd = 0
		w.Enemies = append(w.Enemies, e)
	}
	step(w, 1, Input{})
	if n := w.attackers(Melee); n != bal.Enemies.Common.MaxAttackers {
		t.Fatalf("expected %d melee enemies winding up at once, got %d", bal.Enemies.Common.MaxAttackers, n)
	}
}

// --- item 13: fast shots with a telegraph -----------------------------------

func TestEnemyBulletsAreFast(t *testing.T) {
	w, e := arena(Ranged)
	e.cd = 0
	for range 120 {
		w.Update(Input{})
		if len(w.Projs) > 0 {
			if s := w.Projs[0].Vel.Len(); s < 800 {
				t.Fatalf("enemy bullets should be fast, got %.0f", s)
			}
			return
		}
	}
	t.Fatal("the enemy never fired")
}

// The aim locks just before the shot, so a late sidestep makes it miss.
func TestRangedAimLocksBeforeFiring(t *testing.T) {
	w, e := arena(Ranged)
	e.cd = 0
	for i := 0; e.state != stWindup; i++ {
		if i > 60 {
			t.Fatal("never started a wind-up")
		}
		w.Update(Input{})
	}
	for i := 0; e.timer > bal.Enemies.Ranged.AimLock/2; i++ {
		if i > 60 {
			t.Fatal("wind-up never reached the aim lock")
		}
		w.Update(Input{})
	}
	locked := e.aim
	w.Hero.Pos.Y = 60 // dash far to the side after the aim has locked
	for range 30 {
		w.Update(Input{})
		if len(w.Projs) > 0 {
			break
		}
	}
	if len(w.Projs) == 0 {
		t.Fatal("the enemy never fired")
	}
	v := w.Projs[0].Vel
	want := locked.Sub(e.Pos.Add(Vec3{0, 0, e.Height * 0.65})).Norm()
	if v.Norm().Dot(want) < 0.99 {
		t.Fatalf("the shot should follow the locked aim, not the hero's new position: shot %+v, locked %+v", v.Norm(), want)
	}
}

func TestWindupAnnouncesItselfWithASound(t *testing.T) {
	w, e := arena(Melee)
	e.cd = 0
	heard := false
	w.OnSound = func(s Sound) { heard = heard || s == SndTell }
	step(w, 1, Input{})
	if !heard {
		t.Fatal("a wind-up should play the tell sound")
	}
}
