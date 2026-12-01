package game

import (
	"math"
	"testing"
)

// bossArena is an empty room with the boss at bx and the hero at hx on the same
// line. The boss does nothing until a test starts a move (his pause never ends).
func bossArena(bx, hx float64) (*World, *Enemy) {
	w := emptyArena()
	w.Hero.Pos = Vec3{X: hx, Y: 250}
	w.Hero.ghost = w.Hero.Pos
	e := newBoss(Vec3{X: bx, Y: 250})
	e.el.gap = 1e9
	w.Enemies = []*Enemy{e}
	return w, e
}

func TestTheBossRoomHoldsOnlyTheBoss(t *testing.T) {
	w := NewWorld()
	w.Enemies = nil
	w.startRoom(bal.Boss.Room)
	if len(w.Enemies) != 1 || !w.Enemies[0].isBoss() {
		t.Fatalf("the boss room should hold just the boss, got %d enemies", len(w.Enemies))
	}
	e := w.Enemies[0]
	if e.HP != bal.Boss.HP || !e.el.hasKey {
		t.Fatalf("the boss has %.0f health and holds the key: %v", e.HP, e.el.hasKey)
	}
	if w.Objective() != "Defeat "+bal.Boss.Name {
		t.Errorf("objective %q", w.Objective())
	}
	w.Enemies = nil
	w.startRoom(bal.Boss.Room - 1)
	if w.Boss() != nil {
		t.Error("the room before has no boss")
	}
}

func TestBladePlanIsTwoSwordHitsThenAMissileSwarm(t *testing.T) {
	w, e := bossArena(500, 560)
	e.el.gap = 0
	e.el.boss.plan = []eliteMove{mvSlash, mvMissiles}
	e.bossBegin(w, mvSlash, bal.Boss.Slash.Windup, true)
	swings, swarm := 0, false
	last := e.el.phase
	for range 60 * 6 {
		w.Hero.invuln = 1 // only watch him
		w.Update(Input{})
		if e.el.phase == epAct && last != epAct && e.el.move == mvSlash {
			swings++
		}
		last = e.el.phase
		if missiles(w) >= bal.Boss.Missiles.Count {
			swarm = true
			break
		}
	}
	if swings != 2 || !swarm {
		t.Fatalf("want two sword hits then a swarm of %d missiles, got %d hits and swarm=%v", bal.Boss.Missiles.Count, swings, swarm)
	}
}

func TestGunRushEndsInAnUnannouncedGapCloseAndSwordHits(t *testing.T) {
	w, e := bossArena(150, 650)
	e.el.boss.plan = []eliteMove{mvGap, mvSlash, mvSlash}
	e.bossBegin(w, mvGun, bal.Boss.Gun.Windup, true)
	w.Hero.HP = 1e6
	dashed, tellsDuringDash := false, false
	hits := 0
	for range 60 * 8 {
		w.Hero.invuln = 0
		hp := w.Hero.HP
		w.Update(Input{})
		if e.el.phase == epDash && e.el.move == mvGap {
			dashed = true
			tellsDuringDash = tellsDuringDash || e.tell > 0
		}
		if dashed && w.Hero.HP < hp && e.el.phase != epDash {
			hits++
		}
		if e.el.phase == epChase {
			break
		}
	}
	if !dashed {
		t.Fatal("the plan should include a gap close")
	}
	if tellsDuringDash {
		t.Error("the gap close is not announced: no tell flash during the dash")
	}
	if d := w.Hero.Pos.Sub(e.Pos).FlatLen(); d > 140 {
		t.Errorf("after the gap close and hits he is next to the hero, got %.0f away", d)
	}
	if hits < 2 {
		t.Errorf("one gap-close hit and one chained hit should land on a still hero, got %d", hits)
	}
}

func TestHeroWhoKeepsAwayGetsTheGapClosed(t *testing.T) {
	w, e := bossArena(100, 800)
	e.el.gap = 0
	b := e.el.boss
	b.farT = bal.Boss.GapClose.TriggerTime
	step(w, 1, Input{})
	if e.el.phase != epDash || e.el.move != mvGap {
		t.Fatalf("a far hero is chased down with a gap close, phase %v move %v", e.el.phase, e.el.move)
	}
	if b.gapCD <= 0 {
		t.Error("the gap close has a cooldown")
	}
}

func TestKicksDoNotInterruptTheBossMidPlan(t *testing.T) {
	w, e := bossArena(500, 560)
	e.bossBegin(w, mvSlash, bal.Boss.Slash.Windup, true)
	w.hitEnemy(e, 5, Vec3{}, 0.3) // a kick's stun
	step(w, 2, Input{})
	if e.el.phase != epWindup {
		t.Fatalf("a kick should not stop the boss's attack, phase %v", e.el.phase)
	}
}

// --- nullify ---------------------------------------------------------------------

func TestNullifyPulseSwitchesPowersOffButNotTheUltimate(t *testing.T) {
	w, e := bossArena(400, 520)
	w.Hero.Energy = 5
	e.bossPulse(w)
	step(w, 60, Input{})
	if w.Hero.nullT <= 0 {
		t.Fatal("the ring should have reached the hero and nullified his powers")
	}
	en := w.Hero.Energy
	step(w, 1, Input{Momentum: true, Size: true, Force: true, Dimension: true})
	if w.Hero.Energy < en-0.01 || w.Hero.MomentumT > 0 || w.Shield != nil || w.Grav != nil || w.Hero.Phased {
		t.Fatalf("no power should work while nullified: energy %.2f -> %.2f", en, w.Hero.Energy)
	}
	w.Hero.Ult = bal.Hero.MaxUlt
	step(w, 1, Input{Time: true})
	if w.Blitz == nil {
		t.Fatal("the ultimate is not nullified")
	}
	w2, _ := bossArena(400, 520)
	w2.Hero.nullT = 0.05
	step(w2, 10, Input{})
	if w2.Hero.nullT != 0 {
		t.Error("the nullify wears off")
	}
}

func TestSlippingIntoASurfaceResistsTheNullifyPulse(t *testing.T) {
	w, e := bossArena(400, 520)
	w.Hero.Energy = 5
	step(w, 1, Input{Dimension: true, MoveY: -1})
	if !w.Hero.Phased {
		t.Fatal("setup: the hero should be in a surface")
	}
	e.bossPulse(w)
	step(w, 60, Input{})
	if w.Hero.nullT > 0 {
		t.Fatal("a hero inside a surface is not nullified")
	}
}

// --- holes -----------------------------------------------------------------------

// openHole throws the boss's hole at the hero and runs it until it is open.
func openHole(t *testing.T, w *World, e *Enemy, white bool) {
	e.el.boss.white = white
	e.bossBegin(w, mvHole, bal.Boss.Hole.Windup, true)
	for range 60 * 4 {
		w.Hero.invuln = 1
		w.Update(Input{})
		if w.BossHole != nil && w.BossHole.open() {
			return
		}
	}
	t.Fatal("the hole never opened")
}

func TestOppositeHoleCancelsHisAndTheSameKindDoesNot(t *testing.T) {
	for _, c := range []struct {
		name        string
		bossWhite   bool
		heroWhite   bool
		wantCleared bool
	}{
		{"white onto black", false, true, true},
		{"black onto white", true, false, true},
		{"black onto black", false, false, false},
	} {
		w, e := bossArena(150, 500)
		w.Hero.Energy = 5
		openHole(t, w, e, c.bossWhite)
		w.Hero.Energy = 5
		step(w, 1, Input{Force: true, Modifier: c.heroWhite})
		step(w, 30, Input{})
		cleared := w.BossHole == nil
		if cleared != c.wantCleared {
			t.Errorf("%s: his hole cleared = %v, want %v", c.name, cleared, c.wantCleared)
		}
		if c.wantCleared && w.Grav != nil {
			t.Errorf("%s: both holes annihilate", c.name)
		}
	}
}

func TestBlackHoleDragsTheHeroAndWhiteHoleThrowsHimOut(t *testing.T) {
	for _, white := range []bool{false, true} {
		w, e := bossArena(150, 500)
		openHole(t, w, e, white)
		bh := w.BossHole
		// Stand a little off its centre and watch.
		w.Hero.Pos = bh.Pos.Add(Vec3{X: 90})
		w.Hero.ghost = w.Hero.Pos
		before := w.Hero.Pos.Sub(bh.Pos).FlatLen()
		step(w, 20, Input{})
		after := w.Hero.Pos.Sub(bh.Pos).FlatLen()
		if white && after <= before+5 {
			t.Errorf("a white hole should push him away: %.0f -> %.0f", before, after)
		}
		if !white && after >= before-5 {
			t.Errorf("a black hole should pull him in: %.0f -> %.0f", before, after)
		}
	}
}

// --- push and pull -----------------------------------------------------------------

func TestPushThrowsTheHeroBackAndTheOppositeMomentumCancelsIt(t *testing.T) {
	// Not answered: he is thrown.
	w, e := bossArena(500, 600)
	e.el.boss.pull = false
	e.bossBegin(w, mvPush, bal.Boss.Push.Windup, true)
	step(w, 60*2, Input{})
	if w.Hero.Pos.X < 600+150 && w.Hero.shove.FlatLen() == 0 && w.Hero.HP == bal.Hero.MaxHP {
		t.Fatal("a push that is not answered should throw the hero and hurt him")
	}
	// Answered with a pull in time: nothing happens, and he is open.
	w, e = bossArena(500, 600)
	w.Hero.Energy = 5
	e.el.boss.pull = false
	e.bossBegin(w, mvPush, bal.Boss.Push.Windup, true)
	step(w, 20, Input{Momentum: true, Modifier: true})
	step(w, 60*2, Input{})
	if w.Hero.HP != bal.Hero.MaxHP || math.Abs(w.Hero.Pos.X-600) > 40 {
		t.Fatalf("a pull should cancel his push: hero at %.0f with %.0f health", w.Hero.Pos.X, w.Hero.HP)
	}
}

func TestPullDragsTheHeroInAndTheBladeFollows(t *testing.T) {
	w, e := bossArena(300, 650)
	e.el.boss.pull = true
	e.bossBegin(w, mvPush, bal.Boss.Push.Windup, true)
	step(w, 60*2, Input{})
	if d := w.Hero.Pos.Sub(e.Pos).FlatLen(); d > 140 {
		t.Fatalf("a pull should bring the hero next to him, got %.0f away", d)
	}
}

// --- the ultimate --------------------------------------------------------------------

func TestUnansweredUltimateHurtsAndTheHeroOwnUltimateCancelsIt(t *testing.T) {
	// Unanswered: time stops and he is hit hard, however he is hiding.
	w, e := bossArena(300, 650)
	e.bossStartUlt(w)
	if w.Hero.Ult < bal.Hero.MaxUlt {
		t.Fatal("the hero's ultimate must be ready to answer his")
	}
	struck := false
	for range 60 * 8 {
		w.Update(Input{})
		struck = struck || (w.BossUlt != nil && w.BossUlt.phase == ultStrike)
		if struck && w.BossUlt == nil {
			break
		}
	}
	if got := bal.Hero.MaxHP - w.Hero.HP; math.Abs(got-bal.Boss.Ult.Damage) > 1 {
		t.Fatalf("an unanswered ultimate should do %.0f damage, did %.0f", bal.Boss.Ult.Damage, got)
	}
	if w.BossUlt != nil || w.TimeStop > 0 {
		t.Error("his ultimate should be over")
	}

	// Answered: his is cancelled, he pays, the hero is untouched.
	w, e = bossArena(300, 650)
	e.bossStartUlt(w)
	step(w, 30, Input{})
	hp := e.HP
	step(w, 1, Input{Time: true})
	if w.BossUlt != nil {
		t.Fatal("the clash should cancel his ultimate")
	}
	step(w, 60*3, Input{})
	if w.Hero.HP != bal.Hero.MaxHP {
		t.Errorf("the hero should be untouched, has %.0f", w.Hero.HP)
	}
	if hp-e.HP < bal.Boss.Ult.ClashDamage {
		t.Errorf("the boss should take the clash damage (%.0f) at least, lost %.0f", bal.Boss.Ult.ClashDamage, hp-e.HP)
	}
}

func TestHeroPhasingDoesNotAvoidTheBossUltimate(t *testing.T) {
	w, e := bossArena(300, 650)
	w.Hero.Energy = 5
	step(w, 1, Input{Dimension: true, MoveY: -1})
	e.bossStartUlt(w)
	step(w, 60*8, Input{})
	if w.Hero.HP == bal.Hero.MaxHP {
		t.Fatal("only the hero's own ultimate answers his")
	}
}

func TestBossWaitsForNullifyToEndBeforeHisUltimate(t *testing.T) {
	w, e := bossArena(300, 650)
	e.el.gap = 0
	e.HP = e.MaxHP * 0.5
	w.Hero.nullT = 5
	step(w, 5, Input{})
	if w.BossUlt != nil {
		t.Fatal("he must not start his ultimate while the hero is nullified: the hero could not answer")
	}
}

func TestBossFallingIsAVictoryAndDropsTheKey(t *testing.T) {
	w, e := bossArena(300, 650)
	w.hitEnemy(e, 1e9, Vec3{}, 0)
	if !w.Victory || w.Key == nil {
		t.Fatalf("victory %v, key %v", w.Victory, w.Key)
	}
	if w.BossHole != nil || w.BossUlt != nil || w.BossPulse != nil {
		t.Error("his powers end with him")
	}
}

func TestBossHintNamesTheCounter(t *testing.T) {
	w, e := bossArena(300, 650)
	e.el.boss.white = false
	e.bossBegin(w, mvHole, bal.Boss.Hole.Windup, true)
	if h := w.BossHint(); h == "" {
		t.Fatal("a hole winding up should name its answer")
	}
	e.bossStartUlt(w)
	if h := w.BossHint(); h == "" {
		t.Fatal("his ultimate should name its answer")
	}
}

func TestBossIsSlowerThanTheHeroAndTougherThanAnElite(t *testing.T) {
	if bal.Boss.MoveSpeed >= bal.Hero.MoveSpeed {
		t.Error("the hero must be able to outrun him (and be caught by the gap close)")
	}
	if bal.Boss.HP < 3*bal.Elites.Duelist.HP {
		t.Error("a boss should be much tougher than an elite")
	}
}

// A long fight against an unkillable hero who wanders and shoots back: nothing
// panics, and over time the boss uses every move he has.
func TestALongFightUsesEveryBossMove(t *testing.T) {
	w := NewWorld()
	w.Enemies = nil
	w.startRoom(bal.Boss.Room)
	e := w.Boss()
	seen := map[eliteMove]bool{}
	for f := range 60 * 400 {
		w.Hero.HP = bal.Hero.MaxHP
		w.Hero.Energy = bal.Hero.MaxEnergy
		in := Input{}
		switch (f / 90) % 4 {
		case 0:
			in.MoveX = 1
		case 1:
			in.MoveY = -1
		case 2:
			in.MoveX = -1
		default:
			in.MoveY = 1
		}
		in.Throw = f%20 == 0
		w.Update(in)
		if e.dead {
			break
		}
		// Keep him alive and walk his health down, so both ultimates come.
		e.HP = max(e.HP, e.MaxHP*0.3)
		if f == 60*100 {
			e.HP = e.MaxHP * 0.7
		}
		if f == 60*200 {
			e.HP = e.MaxHP * 0.3
		}
		if e.el.phase == epWindup || e.el.phase == epAct || e.el.phase == epDash {
			seen[e.el.move] = true
		}
	}
	for _, mv := range []eliteMove{mvSlash, mvGun, mvMissiles, mvGap, mvHole, mvPush, mvNullify, mvUlt} {
		if !seen[mv] {
			t.Errorf("in 400 seconds the boss never used move %d", mv)
		}
	}
}

// --- the length of the game --------------------------------------------------------

func TestTheGameIsFiveEnemyRoomsThenTheBoss(t *testing.T) {
	for room := 1; room < bal.Boss.Room; room++ {
		w := NewWorld()
		w.Enemies = nil
		w.startRoom(room)
		if w.Boss() != nil || w.Elite() == nil || len(w.Enemies) < 3 {
			t.Errorf("room %d should be an ordinary room: boss %v, elite %v, %d enemies", room, w.Boss() != nil, w.Elite() != nil, len(w.Enemies))
		}
	}
	if bal.Boss.Room != 6 {
		t.Errorf("five rooms of enemies, then the boss in room 6; got boss room %d", bal.Boss.Room)
	}
}

func TestNoSaveCanPutTheHeroBeyondTheBoss(t *testing.T) {
	w := NewWorldFrom(SaveData{Room: 12, HP: 100, Energy: 3})
	if w.Room != bal.Boss.Room || w.Boss() == nil {
		t.Fatalf("an old save past the boss lands in the boss room, got room %d", w.Room)
	}
}

func TestTheBossDoorIsTheExitNotAnotherRoom(t *testing.T) {
	w := NewWorldFrom(SaveData{Room: bal.Boss.Room, HP: 100, Energy: 3})
	if w.Objective() == "" || !w.FinalRoom() {
		t.Fatal("the boss room is the final room")
	}
	w.Slay(true)
	step(w, 5, Input{})
	w.Teleport(w.Key.Pos.X, w.Key.Pos.Y)
	step(w, 5, Input{})
	if w.Objective() != "Escape: go through the door" {
		t.Fatalf("with the key and nothing left the way out is the door, objective %q", w.Objective())
	}
	w.Teleport(DoorX(), 10)
	step(w, 3, Input{})
	if !w.Escaped || w.Room != bal.Boss.Room {
		t.Fatalf("the door ends the game and leads to no new room: escaped %v, room %d", w.Escaped, w.Room)
	}
}

func TestTheOrdinaryDoorStillLeadsToTheNextRoom(t *testing.T) {
	w := NewWorld()
	w.Slay(true)
	step(w, 5, Input{})
	w.Teleport(w.Key.Pos.X, w.Key.Pos.Y)
	step(w, 5, Input{})
	w.Teleport(DoorX(), 10)
	step(w, 3, Input{})
	if w.Room != 2 || w.Escaped {
		t.Fatalf("room 1's door leads to room 2, got room %d escaped %v", w.Room, w.Escaped)
	}
}
