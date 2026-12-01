package game

import (
	"math"
	"strings"
	"testing"
)

// --- item 32: Momentum pays more ---------------------------------------------

func TestMomentumRefundsEnergyAndFillsUltForEachEnemy(t *testing.T) {
	w, e := arena(Melee)
	e.cd = 99
	w.Hero.Energy, w.Hero.Ult = 2, 0
	step(w, 1, Input{Momentum: true})
	mo := bal.Powers.Momentum
	want := 2 - mo.Cost + mo.EnergyPerTarget
	if math.Abs(w.Hero.Energy-want) > 0.02 {
		t.Fatalf("one bar is spent and %.2f comes back for the enemy: energy %.2f, want %.2f", mo.EnergyPerTarget, w.Hero.Energy, want)
	}
	if w.Hero.Ult < mo.UltPerTarget-0.5 {
		t.Fatalf("the ult gauge should get %.0f, got %.1f", mo.UltPerTarget, w.Hero.Ult)
	}
}

func TestMomentumWithNothingInReachRefundsNothing(t *testing.T) {
	w, e := arena(Melee)
	e.cd = 99
	e.Pos.X = w.Hero.Pos.X + 500
	w.Hero.Energy = 2
	step(w, 1, Input{Momentum: true})
	if w.Hero.Energy > 1.01 {
		t.Fatalf("an empty cast pays nothing back: energy %.2f", w.Hero.Energy)
	}
}

// crashHurt is the damage an enemy takes slamming into the far wall at speed with
// the given crash multiplier.
func crashHurt(mult float64) float64 {
	w, e := arena(Melee)
	e.cd, e.HP, e.MaxHP = 99, 500, 500
	e.Pos = Vec3{X: RoomW - e.Radius - 40, Y: w.Hero.Pos.Y}
	e.Vel = Vec3{X: 1000}
	e.thrown, e.victims, e.crashMult = true, map[*Enemy]bool{}, mult
	step(w, 10, Input{})
	return 500 - e.HP
}

func TestAnEnemyMomentumThrewCrashesHarder(t *testing.T) {
	plain, thrown := crashHurt(0), crashHurt(bal.Powers.Momentum.CrashMult)
	if plain <= 0 {
		t.Fatal("setup: the plain crash should hurt")
	}
	if r := thrown / plain; math.Abs(r-bal.Powers.Momentum.CrashMult) > 0.05 {
		t.Fatalf("a Momentum throw crashes x%.2f as hard, got x%.2f (%.1f vs %.1f)", bal.Powers.Momentum.CrashMult, r, thrown, plain)
	}
}

func TestMomentumThrowTagsTheEnemyAndTheTagFadesAfterTheCrash(t *testing.T) {
	w, e := arena(Melee)
	e.cd, e.HP, e.MaxHP = 99, 500, 500
	step(w, 1, Input{Momentum: true})
	if e.crashMult != bal.Powers.Momentum.CrashMult {
		t.Fatalf("a thrown enemy carries the crash bonus, got %.2f", e.crashMult)
	}
	step(w, 200, Input{})
	if e.thrown || e.crashMult != 0 {
		t.Fatalf("once it has crashed it is an ordinary enemy again (thrown=%v, crashMult=%.2f)", e.thrown, e.crashMult)
	}
}

func TestAPulledEnemyAndABoostedEnemyAreTaggedToo(t *testing.T) {
	w, e := arena(Melee)
	e.cd = 99
	e.Pos.X = w.Hero.Pos.X + 160
	step(w, 1, Input{Momentum: true, Modifier: true})
	if e.crashMult != bal.Powers.Momentum.CrashMult {
		t.Fatalf("a pulled enemy that hits something should be hurt more, got %.2f", e.crashMult)
	}

	w2, g := comboArena()
	b := gravEnemy(w2, g.Pos.X+60, g.Pos.Y)
	w2.Hero.Energy, w2.Hero.Ult = 3, 0
	step(w2, 1, Input{Momentum: true})
	if b.crashMult != bal.Powers.Gravity.BoostCrashMult {
		t.Fatalf("a body boosted inside the field crashes x%.1f, got %.2f", bal.Powers.Gravity.BoostCrashMult, b.crashMult)
	}
	if w2.Hero.Energy < 3-bal.Powers.Momentum.Cost+bal.Powers.Momentum.EnergyPerTarget-0.02 {
		t.Fatalf("a boosted body refunds energy too: %.2f", w2.Hero.Energy)
	}
}

// --- item 33: gravity is stronger again ---------------------------------------

func TestABlackHoleDragsAnEnemyFromTheEdgeToItsCentreWithinAMoment(t *testing.T) {
	w := emptyArena()
	w.Hero.Pos = Vec3{X: 100, Y: 380}
	g := openBall(w, 500, 200, false)
	e := gravEnemy(w, g.Pos.X+bal.Powers.Gravity.Radius*0.5, g.Pos.Y)
	nearest := 1e9
	for range 45 { // 0.75 s
		step(w, 1, Input{})
		nearest = min(nearest, dist(e.Pos, g.Pos))
	}
	if nearest > 50 {
		t.Fatalf("an enemy half way out is dragged to the middle in under a second, it only got within %.0f", nearest)
	}
}

func TestTheFieldIsStillASmallPocketOfTheRoom(t *testing.T) {
	// Stronger, not bigger: item 18 wanted a small range.
	if r := bal.Powers.Gravity.Radius; r > RoomW*0.25 {
		t.Fatalf("a pocket, not the room: radius %.0f", r)
	}
}

func TestABlackHoleCoreHurtsMoreThanBefore(t *testing.T) {
	w := emptyArena()
	w.Hero.Pos = Vec3{X: 100, Y: 380}
	g := openBall(w, 500, 200, false)
	e := gravEnemy(w, g.Pos.X, g.Pos.Y)
	step(w, 60, Input{})
	if lost := 500 - e.HP; lost < 45 {
		t.Fatalf("a second at the core should cost at least 45 health, cost %.1f", lost)
	}
}

func TestGravityStillBendsBulletsAndPullsTheCoin(t *testing.T) {
	// Stronger, not different: the older behaviours are covered in their own tests;
	// this just checks the field still reaches the coin.
	w := emptyArena()
	w.Hero.Pos = Vec3{X: 100, Y: 380}
	g := openBall(w, 500, 200, false)
	s := newShield(Vec3{X: g.Pos.X + 150, Y: g.Pos.Y}, Vec3{X: 1})
	s.Age, s.R, s.Life = 5, bal.Powers.Size.MaxRadius, 50
	w.Shield = s
	step(w, 20, Input{})
	if s.Pos.X >= g.Pos.X+150-5 {
		t.Fatalf("the field drags the coin too: x %.0f", s.Pos.X)
	}
}

// --- item 34: missiles come out together --------------------------------------

func TestAllTheMissilesOfASalvoLeaveOnTheSameFrame(t *testing.T) {
	w, e := eliteArena("rocketeer", 100, 900)
	w.Hero.invuln = 1e9
	m := e.el.cfg.Missiles
	begin(w, e, mvMissiles)
	until(t, w, 200, "the first missile", func() bool { return missiles(w) > 0 })
	if got := missiles(w); got != m.Count {
		t.Fatalf("%d missiles should be in the air at once, got %d", m.Count, got)
	}
	// They start from different places and climb at different angles: a volley,
	// not one missile drawn five times.
	pos, climbs := map[[2]int]bool{}, map[int]bool{}
	for _, p := range w.Projs {
		if p.Kind == ProjMissile {
			pos[[2]int{int(p.Pos.X), int(p.Pos.Y)}] = true
			climbs[int(p.Vel.Z/10)] = true
		}
	}
	if len(pos) < m.Count/2 || len(climbs) < 2 {
		t.Fatalf("a salvo should be spread out: %d launch points, %d climb angles", len(pos), len(climbs))
	}
	// Only one salvo at a time.
	step(w, 10, Input{})
	if got := missiles(w); got > m.Count {
		t.Fatalf("one salvo, not a second one: %d missiles", got)
	}
}

func TestASalvoLandsOnAHeroWhoStandsStillAsOneBlow(t *testing.T) {
	w, e := eliteArena("rocketeer", 100, 700)
	m := e.el.cfg.Missiles
	e.el.cd[mvGun], e.el.cd[mvJump] = 1e9, 1e9
	w.Hero.HP = 100
	begin(w, e, mvMissiles)
	first, last, hits := -1, -1, 0
	hp := w.Hero.HP
	for f := range 360 {
		w.Update(Input{})
		if w.Hero.HP < hp {
			if first < 0 {
				first = f
			}
			last = f
			hits++
			hp = w.Hero.HP
		}
	}
	if hits < 3 {
		t.Fatalf("a salvo of %d should land several hits on a hero who stands still, got %d", m.Count, hits)
	}
	if span := float64(last-first) * Dt; span > 0.9 {
		t.Fatalf("the hits should land together, they were spread over %.2f s", span)
	}
}

func TestOneMissileStillOnlyHurtsOnce(t *testing.T) {
	w := emptyArena()
	w.Hero.Pos = Vec3{X: 500, Y: 300}
	m := newMissile(Vec3{X: 500, Y: 300 - 40, Z: 40}, Vec3{Y: 1})
	m.age = 1
	w.Projs = []*Projectile{m}
	step(w, 60, Input{})
	if lost := 100 - w.Hero.HP; math.Abs(lost-bal.Projectiles.Missile.Damage) > 0.01 {
		t.Fatalf("one missile, one hit: lost %.1f", lost)
	}
}

// --- item 35: bombs ------------------------------------------------------------

func bombArena() (*World, *Enemy) {
	w := emptyArena()
	w.Hero.Pos = Vec3{X: 600, Y: 300}
	w.Hero.HP = 100
	e := newEnemy(Bomber, Vec3{X: 200, Y: 300}, 1)
	e.cd = 0
	w.Enemies = []*Enemy{e}
	return w, e
}

func bombs(w *World) (out []*Projectile) {
	for _, p := range w.Projs {
		if p.Kind == ProjBomb && p.Life > 0 {
			out = append(out, p)
		}
	}
	return
}

func TestABomberLobsABombInAnArcThatLandsWhereTheHeroStood(t *testing.T) {
	w, _ := bombArena()
	w.Hero.invuln = 1e9
	until(t, w, 300, "a bomb", func() bool { return len(bombs(w)) > 0 })
	b := bombs(w)[0]
	target := w.Hero.Pos
	apex := 0.0
	for range int(bal.Projectiles.Bomb.FlightTime/Dt) - 1 {
		w.Update(Input{})
		apex = max(apex, b.Pos.Z)
	}
	if apex < 50 {
		t.Fatalf("a bomb is lobbed in an arc, its highest point was %.0f", apex)
	}
	if d := dist(b.Pos, target); d > 60 {
		t.Fatalf("it should come down on the spot the hero stood, %.0f away", d)
	}
	if b.Pos.Z > 40 {
		t.Fatalf("and be low by then, z=%.0f", b.Pos.Z)
	}
}

func TestABombGlowsMoreAsItsFuseBurnsThenBlowsUp(t *testing.T) {
	w := emptyArena()
	w.Hero.Pos = Vec3{X: 500, Y: 300}
	w.Hero.HP = 100
	b := newBomb(Vec3{X: 500, Y: 300, Z: 120}, Vec3{X: 500, Y: 300})
	w.Projs = []*Projectile{b}
	prev := -1.0
	frames := 0
	for b.Life > 0 && frames < 600 {
		w.Update(Input{})
		frames++
		if g := b.glow(); b.Life > 0 {
			if g < prev {
				t.Fatalf("the glow only grows: %.2f then %.2f", prev, g)
			}
			prev = g
		}
	}
	if prev < 0.9 {
		t.Fatalf("it is glowing hard just before it goes off, %.2f", prev)
	}
	if secs := float64(frames) * Dt; math.Abs(secs-bal.Projectiles.Bomb.Fuse) > 0.1 {
		t.Fatalf("it blows when the fuse runs out: %.2f s vs %.2f", secs, bal.Projectiles.Bomb.Fuse)
	}
	if lost := 100 - w.Hero.HP; math.Abs(lost-bal.Projectiles.Bomb.Damage) > 0.01 {
		t.Fatalf("a hero standing in the blast loses %.0f, lost %.1f", bal.Projectiles.Bomb.Damage, lost)
	}
}

func TestABlastHurtsEnemiesToo(t *testing.T) {
	w := emptyArena()
	w.Hero.Pos = Vec3{X: 100, Y: 380}
	b := newBomb(Vec3{X: 500, Y: 300, Z: 60}, Vec3{X: 500, Y: 300})
	w.Projs = []*Projectile{b}
	near := gravEnemy(w, 560, 300)
	far := gravEnemy(w, 500+bal.Projectiles.Bomb.BlastRadius+120, 300)
	near.stun, far.stun = 99, 99 // they stand still
	step(w, int(bal.Projectiles.Bomb.Fuse/Dt)+5, Input{})
	if lost := 500 - near.HP; lost < bal.Projectiles.Bomb.EnemyDamage-0.01 {
		t.Fatalf("an enemy next to the bomb takes %.0f, took %.1f", bal.Projectiles.Bomb.EnemyDamage, lost)
	}
	if far.HP != 500 {
		t.Fatalf("one outside the blast is untouched: hp %.1f", far.HP)
	}
	if w.Hero.HP != 100 {
		t.Fatal("the hero was far away")
	}
}

func TestAHeroWhoMovesAwayEscapesTheBlast(t *testing.T) {
	w := emptyArena()
	w.Hero.Pos = Vec3{X: 500, Y: 300}
	w.Hero.HP = 100
	b := newBomb(Vec3{X: 300, Y: 300, Z: 120}, Vec3{X: 500, Y: 300})
	w.Projs = []*Projectile{b}
	step(w, 30, Input{})
	w.Hero.Pos.X = 500 + bal.Projectiles.Bomb.BlastRadius + 150
	step(w, int(bal.Projectiles.Bomb.Fuse/Dt), Input{})
	if w.Hero.HP != 100 || b.Life > 0 {
		t.Fatalf("a bomb that landed where he no longer is: hp %.0f, alive=%v", w.Hero.HP, b.Life > 0)
	}
}

func TestBeingInsideASurfaceDodgesABlast(t *testing.T) {
	w := emptyArena()
	w.Hero.Pos = Vec3{X: 500, Y: 300}
	w.Hero.HP = 100
	step(w, 1, Input{Dimension: true})
	if !w.Hero.Phased {
		t.Fatal("setup: the hero should be in a surface")
	}
	aura := w.Aura
	b := newBomb(Vec3{X: 500, Y: 300, Z: 80}, Vec3{X: 500, Y: 300})
	b.fuse = 0.05
	w.Projs = []*Projectile{b}
	step(w, 10, Input{})
	if w.Hero.HP != 100 || w.Aura <= aura {
		t.Fatalf("a blast on a hero inside a surface is a dodge: hp %.0f, aura %d -> %d", w.Hero.HP, aura, w.Aura)
	}
}

func TestMomentumThrowsABombAwayAndItBlowsUpOnTheFirstEnemy(t *testing.T) {
	w := emptyArena()
	w.Hero.Pos = Vec3{X: 300, Y: 300}
	w.Hero.HP = 100
	b := newBomb(Vec3{X: 360, Y: 300, Z: 50}, Vec3{X: 360, Y: 300})
	b.Vel = Vec3{}
	w.Projs = []*Projectile{b}
	e := gravEnemy(w, 620, 300)
	e.stun = 99
	aura := w.Aura
	step(w, 1, Input{Momentum: true})
	if b.Vel.X < bal.Projectiles.Bomb.PushSpeed*0.9 || !b.Reflected {
		t.Fatalf("the bomb is thrown away from the hero: vel %+v", b.Vel)
	}
	until(t, w, 90, "the bomb to go off", func() bool { return b.Life <= 0 })
	if lost := 500 - e.HP; lost < bal.Projectiles.Bomb.EnemyDamage-0.01 {
		t.Fatalf("it should blow up on the enemy it reached: took %.1f", lost)
	}
	if b.fuse < bal.Projectiles.Bomb.Fuse-0.1 && b.fuse < 0.1 {
		t.Fatalf("it went off on contact, not on its fuse (%.2f left)", b.fuse)
	}
	if w.Hero.HP != 100 {
		t.Fatal("the hero was well away from it")
	}
	if w.Aura <= aura {
		t.Fatal("turning a bomb on the enemies scores")
	}
}

func TestAThrownBombNeverHasLessThanAMomentOfFuseLeft(t *testing.T) {
	w := emptyArena()
	w.Hero.Pos = Vec3{X: 300, Y: 300}
	b := newBomb(Vec3{X: 360, Y: 300, Z: 50}, Vec3{X: 360, Y: 300})
	b.fuse = 0.05
	w.Projs = []*Projectile{b}
	step(w, 1, Input{Momentum: true})
	if b.fuse < bal.Projectiles.Bomb.PushMinFuse-0.05 {
		t.Fatalf("a bomb that was pushed gets time to fly: %.2f", b.fuse)
	}
}

func TestPullingWithMomentumLeavesBombsAlone(t *testing.T) {
	w := emptyArena()
	w.Hero.Pos = Vec3{X: 300, Y: 300}
	b := newBomb(Vec3{X: 360, Y: 300, Z: 50}, Vec3{X: 460, Y: 300})
	v := b.Vel
	w.Projs = []*Projectile{b}
	step(w, 1, Input{Momentum: true, Modifier: true})
	if b.Reflected || math.Abs(b.Vel.X-v.X) > 5 {
		t.Fatalf("a pull must not drag a bomb into the hero: %+v -> %+v", v, b.Vel)
	}
}

func coinAt(w *World, x, y float64) *Shield {
	s := newShield(Vec3{X: x, Y: y}, Vec3{X: 1})
	s.Age, s.R, s.Life = 5, bal.Powers.Size.MaxRadius, 50
	w.Shield = s
	return s
}

func TestTheCoinStopsABombWithoutItGoingOff(t *testing.T) {
	w := emptyArena()
	w.Hero.Pos = Vec3{X: 700, Y: 300}
	w.Hero.HP = 100
	coinAt(w, 450, 300)
	b := newBomb(Vec3{X: 380, Y: 300, Z: 60}, Vec3{X: 700, Y: 300})
	b.Vel = Vec3{X: 300}
	w.Projs = []*Projectile{b}
	aura := w.Aura
	step(w, 40, Input{})
	if b.Life > 0 {
		t.Fatal("the coin should have stopped the bomb")
	}
	if w.Hero.HP != 100 || w.Aura <= aura {
		t.Fatalf("blocked, not blown up: hp %.0f, aura %d -> %d", w.Hero.HP, aura, w.Aura)
	}
}

func TestABombTheHeroThrewPassesThroughHisOwnCoin(t *testing.T) {
	w := emptyArena()
	w.Hero.Pos = Vec3{X: 200, Y: 300}
	coinAt(w, 450, 300)
	b := newBomb(Vec3{X: 380, Y: 300, Z: 60}, Vec3{X: 700, Y: 300})
	b.Vel, b.Reflected = Vec3{X: 300}, true
	w.Projs = []*Projectile{b}
	step(w, 30, Input{})
	if b.Life <= 0 || b.Pos.X < 460 {
		t.Fatalf("a pushed bomb is the hero's: it should fly through (alive=%v, x=%.0f)", b.Life > 0, b.Pos.X)
	}
}

func TestABlackHoleDragsABombInAndSetsItOffAmongWhatItGathered(t *testing.T) {
	w := emptyArena()
	w.Hero.Pos = Vec3{X: 100, Y: 380}
	w.Hero.HP = 100
	g := openBall(w, 500, 300, false)
	g.Pos.Z = 50
	b := newBomb(Vec3{X: 640, Y: 300, Z: 50}, Vec3{X: 640, Y: 300})
	b.Vel = Vec3{}
	w.Projs = []*Projectile{b}
	e := gravEnemy(w, 530, 300)
	step(w, 40, Input{})
	if b.Life > 0 {
		t.Fatalf("the hole should have set the bomb off at its centre (bomb at %+v)", b.Pos)
	}
	if lost := 500 - e.HP; lost < 60 {
		t.Fatalf("what the hole gathered takes the blast on top of the crush: lost %.1f", lost)
	}
	if w.Hero.HP != 100 {
		t.Fatal("the hero was far away")
	}
}

func TestAWhiteHolePushesABombAway(t *testing.T) {
	w := emptyArena()
	w.Hero.Pos = Vec3{X: 100, Y: 380}
	openBall(w, 500, 300, true)
	b := newBomb(Vec3{X: 560, Y: 300, Z: 50}, Vec3{X: 560, Y: 300})
	b.Vel = Vec3{}
	w.Projs = []*Projectile{b}
	step(w, 20, Input{})
	if b.Pos.X < 600 {
		t.Fatalf("a white hole shoves the bomb outward: x=%.0f", b.Pos.X)
	}
}

func TestBombersDoNotFillTheRoomWithBombs(t *testing.T) {
	w := emptyArena()
	w.Hero.Pos = Vec3{X: 700, Y: 380}
	w.Hero.invuln = 1e9
	for i := range 4 {
		e := newEnemy(Bomber, Vec3{X: 150 + 40*float64(i), Y: 200}, 1)
		e.cd = 0
		w.Enemies = append(w.Enemies, e)
	}
	most := 0
	for range 900 {
		w.Update(Input{})
		most = max(most, w.liveBombs())
	}
	if most > bal.Enemies.Bomber.MaxLive {
		t.Fatalf("at most %d bombs at once, saw %d", bal.Enemies.Bomber.MaxLive, most)
	}
	if most == 0 {
		t.Fatal("setup: the bombers should have thrown something")
	}
}

func TestABomberWindsUpBeforeItThrows(t *testing.T) {
	w, e := bombArena()
	w.Hero.invuln = 1e9
	until(t, w, 300, "the wind-up", func() bool { return e.state == stWindup })
	if len(bombs(w)) != 0 {
		t.Fatal("no bomb yet while the arm is going back")
	}
	frames := 0
	for e.state == stWindup && frames < 200 {
		w.Update(Input{})
		frames++
	}
	if secs := float64(frames) * Dt; secs < bal.Enemies.Common.MinWindup-0.03 {
		t.Fatalf("every attack is announced: the wind-up was only %.2f s", secs)
	}
}

// --- item 35: lasers -----------------------------------------------------------

func beamArena() (*World, *Enemy) {
	w := emptyArena()
	w.Hero.Pos = Vec3{X: 700, Y: 300}
	w.Hero.HP = 100
	e := newEnemy(Beamer, Vec3{X: 260, Y: 300}, 1)
	e.cd = 0
	w.Enemies = []*Enemy{e}
	return w, e
}

func TestABeamBlinksBeforeItFiresThenHurtsOnce(t *testing.T) {
	w, e := beamArena()
	until(t, w, 300, "the beam to start blinking", func() bool { return e.state == stWindup })
	if len(e.beam.pts) < 2 {
		t.Fatal("the warning line should already be drawn along the beam's path")
	}
	frames := 0
	for e.state == stWindup {
		w.Update(Input{})
		frames++
		if w.Hero.HP != 100 {
			t.Fatal("nothing hurts while the beam only blinks")
		}
		if frames > 400 {
			t.Fatal("the beam never fired")
		}
	}
	if secs := float64(frames) * Dt; secs < bal.Enemies.Beamer.BlinkTime-0.1 {
		t.Fatalf("the blink lasts %.2f s, it was %.2f", bal.Enemies.Beamer.BlinkTime, secs)
	}
	for e.state == stStrike {
		w.Update(Input{})
	}
	if lost := 100 - w.Hero.HP; math.Abs(lost-bal.Projectiles.Laser.Damage) > 0.01 {
		t.Fatalf("the beam hurts once for %.0f, lost %.1f", bal.Projectiles.Laser.Damage, lost)
	}
}

func TestABeamFollowsTheHeroThenLocksItsLine(t *testing.T) {
	w, e := beamArena()
	w.Hero.invuln = 1e9
	until(t, w, 300, "the blink", func() bool { return e.state == stWindup })
	w.Hero.Pos.Y = 360
	step(w, 3, Input{})
	if e.beam.dir.Y < 0.05 {
		t.Fatalf("while the line is still tracking it follows the hero: dir %+v", e.beam.dir)
	}
	for e.timer > bal.Enemies.Beamer.LockTime {
		w.Update(Input{})
	}
	step(w, 2, Input{})
	locked := e.beam.dir
	w.Hero.Pos.Y = 180
	step(w, 5, Input{})
	if e.beam.dir != locked {
		t.Fatalf("the line is fixed shortly before it fires: %+v -> %+v", locked, e.beam.dir)
	}
}

func TestSteppingOffTheLockedLineAvoidsTheBeam(t *testing.T) {
	w, e := beamArena()
	until(t, w, 300, "the blink", func() bool { return e.state == stWindup })
	for e.timer > bal.Enemies.Beamer.LockTime-0.05 {
		w.Update(Input{})
	}
	w.Hero.Pos.Y = 300 + 90
	step(w, int((bal.Enemies.Beamer.LockTime+bal.Enemies.Beamer.BeamTime)/Dt)+10, Input{})
	if w.Hero.HP != 100 {
		t.Fatalf("a sidestep after the line locks should work: hp %.0f", w.Hero.HP)
	}
}

func TestTheCoinStopsABeamAndWearsDownWhileItDoes(t *testing.T) {
	w, e := beamArena()
	s := coinAt(w, 450, 300)
	aura := w.Aura
	until(t, w, 400, "the beam", func() bool { return e.state == stStrike })
	life := s.Life
	step(w, 3, Input{})
	if e.beam.end != beamCoin {
		t.Fatalf("the coin should end the beam, it ended %v at %+v", e.beam.end, e.beam.pts[len(e.beam.pts)-1])
	}
	for e.state == stStrike {
		w.Update(Input{})
	}
	if w.Hero.HP != 100 {
		t.Fatalf("the hero is behind the coin: hp %.0f", w.Hero.HP)
	}
	if w.Aura <= aura {
		t.Fatal("stopping a beam with the coin scores")
	}
	secs := bal.Enemies.Beamer.BeamTime
	if drop := life - s.Life; drop < secs*(1+bal.Projectiles.Laser.CoinDrain)*0.7 {
		t.Fatalf("holding a beam wears the coin out faster: lost %.2f s of life over %.2f s", drop, secs)
	}
}

func TestAGravityFieldBendsABeamAndABlackHoleSwallowsIt(t *testing.T) {
	w := emptyArena()
	from := Vec3{X: 100, Y: 300, Z: 60}
	straight, end := w.beamPath(from, Vec3{X: 1})
	if end != beamWall || math.Abs(straight[len(straight)-1].Y-300) > 1 {
		t.Fatalf("with nothing in the way the beam runs straight to the wall: %v %+v", end, straight[len(straight)-1])
	}

	openBall(w, 500, 380, false) // below the beam's line (larger y)
	bent, _ := w.beamPath(from, Vec3{X: 1})
	maxY := 0.0
	for _, p := range bent {
		maxY = max(maxY, p.Y)
	}
	if maxY < 330 {
		t.Fatalf("a black hole to one side bends the beam toward it: furthest sideways %.0f", maxY)
	}

	w.Grav = nil
	openBall(w, 500, 380, true)
	away, _ := w.beamPath(from, Vec3{X: 1})
	minY := 1e9
	for _, p := range away {
		minY = min(minY, p.Y)
	}
	if minY > 270 {
		t.Fatalf("a white hole pushes it the other way: furthest sideways %.0f", minY)
	}

	w.Grav = nil
	openBall(w, 500, 300, false) // right on the line
	pts, end := w.beamPath(from, Vec3{X: 1})
	if end != beamHole || math.Abs(pts[len(pts)-1].X-500) > 1 {
		t.Fatalf("a black hole on the line swallows the beam at its centre: %v %+v", end, pts[len(pts)-1])
	}
}

func TestABlackHoleOnTheLineProtectsTheHeroBehindIt(t *testing.T) {
	w, e := beamArena()
	e.Pos.X = 120 // well outside the field, so the hole does not disable it
	g := openBall(w, 480, 300, false)
	g.Pos.Z = 60
	aura := w.Aura
	until(t, w, 400, "the beam", func() bool { return e.state == stStrike })
	for e.state == stStrike {
		w.Update(Input{})
	}
	if w.Hero.HP != 100 {
		t.Fatalf("swallowed before it got to him: hp %.0f", w.Hero.HP)
	}
	if w.Aura <= aura {
		t.Fatal("swallowing a beam scores")
	}
}

func TestMomentumDoesNothingToABeam(t *testing.T) {
	w, e := beamArena()
	until(t, w, 400, "the beam", func() bool { return e.state == stStrike })
	step(w, 2, Input{})
	before := append([]Vec3(nil), e.beam.pts...)
	w.Hero.Energy = 3
	step(w, 1, Input{Momentum: true})
	if e.state != stStrike {
		t.Fatal("Momentum cannot cut a beam off")
	}
	if len(e.beam.pts) != len(before) || e.beam.pts[len(before)-1] != before[len(before)-1] {
		t.Fatalf("Momentum cannot bend or turn a beam: %+v -> %+v", before[len(before)-1], e.beam.pts[len(e.beam.pts)-1])
	}
	for e.state == stStrike {
		w.Update(Input{})
	}
	if w.Hero.HP == 100 {
		t.Fatal("the beam still reached the hero")
	}
}

func TestAMomentumThrowedBeamerCannotAimUntilItRecovers(t *testing.T) {
	w, e := beamArena()
	e.Pos.X = w.Hero.Pos.X - 120
	until(t, w, 400, "the blink", func() bool { return e.state == stWindup })
	w.Hero.Energy = 3
	step(w, 1, Input{Momentum: true})
	if e.state == stWindup || e.state == stStrike {
		t.Fatal("an enemy thrown across the room loses the shot")
	}
}

func TestBeingInsideASurfaceDodgesABeam(t *testing.T) {
	w, e := beamArena()
	until(t, w, 300, "the blink", func() bool { return e.state == stWindup })
	for e.timer > 0.2 {
		w.Update(Input{})
	}
	aura := w.Aura
	step(w, 1, Input{Dimension: true})
	if !w.Hero.Phased {
		t.Fatal("setup: the hero should have shifted")
	}
	for e.state != stChase {
		w.Update(Input{})
	}
	if w.Hero.HP != 100 {
		t.Fatalf("a hero inside a surface cannot be burned: hp %.0f", w.Hero.HP)
	}
	if w.Aura <= aura {
		t.Fatal("shifting in the way of a beam counts as a dodge")
	}
}

func TestAStunnedBeamerLosesItsBeam(t *testing.T) {
	w, e := beamArena()
	until(t, w, 300, "the blink", func() bool { return e.state == stWindup })
	e.stun = 2
	for range 120 {
		w.Update(Input{})
		if e.state == stStrike {
			t.Fatal("a stunned enemy cannot fire")
		}
	}
	if w.Hero.HP != 100 {
		t.Fatal("nothing should have hit the hero")
	}
}

func TestABeamTouchesOnlyWhatIsOnItsLine(t *testing.T) {
	pts := []Vec3{{X: 0, Y: 300, Z: 60}, {X: 1000, Y: 300, Z: 60}}
	if !beamTouches(pts, Vec3{X: 500, Y: 305}, 16, 80) {
		t.Fatal("a hero on the line is hit")
	}
	if beamTouches(pts, Vec3{X: 500, Y: 340}, 16, 80) {
		t.Fatal("one 40 units to the side is not")
	}
	if beamTouches(pts, Vec3{X: 500, Y: 300, Z: 120}, 16, 80) {
		t.Fatal("nor one standing far below the beam's height")
	}
}

// --- rooms and the balance file --------------------------------------------------

func countKinds(w *World) (n map[EnemyKind]int) {
	n = map[EnemyKind]int{}
	for _, e := range w.Enemies {
		n[e.Kind]++
	}
	return
}

func TestBombersAndBeamersJoinTheRoomsInTurn(t *testing.T) {
	for room := 1; room <= 12; room++ {
		if room == bal.Boss.Room {
			continue // the boss fights alone (see boss_test.go)
		}
		w := NewWorld()
		w.Enemies = nil
		w.startRoom(room)
		k := countKinds(w)
		wantBomber, wantBeamer := 0, 0
		if room >= bal.Rooms.BomberFromRoom {
			wantBomber = 1
		}
		if room >= bal.Rooms.BeamerFromRoom {
			wantBeamer = 1
		}
		if k[Bomber] != wantBomber || k[Beamer] != wantBeamer {
			t.Errorf("room %d: %d bombers (want %d), %d beamers (want %d)", room, k[Bomber], wantBomber, k[Beamer], wantBeamer)
		}
		if k[Elite] != 1 {
			t.Errorf("room %d: still exactly one elite, got %d", room, k[Elite])
		}
		if len(w.Enemies) > 6 {
			t.Errorf("room %d: %d enemies is too many", room, len(w.Enemies))
		}
	}
}

func TestSetRegularsBuildsEachKindAndRejectsTypos(t *testing.T) {
	w := NewWorld()
	if !w.SetRegulars([]string{"bomber", "beamer", "melee", "ranged"}) {
		t.Fatal("every name is valid")
	}
	k := countKinds(w)
	if k[Bomber] != 1 || k[Beamer] != 1 || k[Melee] != 1 || k[Ranged] != 1 || k[Elite] != 1 {
		t.Fatalf("one of each plus the elite: %v", k)
	}
	if w.SetRegulars([]string{"bomberr"}) {
		t.Fatal("a typo should be reported")
	}
}

func TestBalanceRejectsABombThatWouldBlowUpInTheAirAndAnUnreactableBeam(t *testing.T) {
	for _, c := range []struct{ from, to, want string }{
		{"fuse = 1.8", "fuse = 0.5", "fuse"},
		{"blink_time = 1.0", "blink_time = 0.1", "blink_time"},
		{"lock_time = 0.35", "lock_time = 2.0", "lock_time"},
		{"windup = 0.55 ", "windup = 0.05 ", "enemies.bomber.windup"},
	} {
		src := strings.Replace(string(defaultBalanceTOML), c.from, c.to, 1)
		if src == string(defaultBalanceTOML) {
			t.Fatalf("test setup: %q not found in the balance file", c.from)
		}
		_, err := ParseBalance([]byte(src))
		if err == nil || !strings.Contains(err.Error(), c.want) {
			t.Errorf("%q should be rejected mentioning %q, got %v", c.to, c.want, err)
		}
	}
}
