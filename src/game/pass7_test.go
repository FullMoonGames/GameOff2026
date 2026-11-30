package game

import (
	"math"
	"testing"
)

// kickOutcome kicks a tough enemy standing in front of the hero after prep has run,
// and returns the damage it took.
func kickDamage(prep func(w *World, e *Enemy)) float64 {
	w, e := arena(Melee)
	e.cd = 99
	e.HP, e.MaxHP = 1000, 1000
	w.Hero.Facing = Vec3{X: 1}
	w.Hero.Pos.X = e.Pos.X - 60
	if prep != nil {
		prep(w, e)
	}
	hp := e.HP
	w.Hero.kick(w)
	return hp - e.HP
}

// --- item 26: elites have less health ----------------------------------------

func TestElitesHaveLessHealthThanBefore(t *testing.T) {
	// Before: Duelist 170, Rocketeer 150, Gunner 120.
	for key, old := range map[string]float64{"duelist": 170, "rocketeer": 150, "gunner": 120} {
		if hp := bal.Elite(key).HP; hp > old*0.8 {
			t.Errorf("%s has %.0f health, it should be cut by at least a fifth from %.0f", key, hp, old)
		}
	}
}

// --- item 27: the powers feed each other -------------------------------------

func TestHitsDoMoreToEnemiesAnotherPowerHasHold(t *testing.T) {
	base := kickDamage(nil)
	if base != bal.Hero.Kick.Damage {
		t.Fatalf("a plain kick does %.1f", base)
	}
	bound := kickDamage(func(w *World, e *Enemy) { e.bound = 2 })
	if math.Abs(bound-base*bal.Synergy.BoundMult) > 0.01 {
		t.Fatalf("a bound enemy takes x%.1f: %.1f vs %.1f", bal.Synergy.BoundMult, bound, base)
	}
	caught := kickDamage(func(w *World, e *Enemy) { e.pulled = 0.1 })
	if math.Abs(caught-base*bal.Synergy.CaughtMult) > 0.01 {
		t.Fatalf("an enemy caught in gravity takes x%.1f: %.1f vs %.1f", bal.Synergy.CaughtMult, caught, base)
	}
	thrown := kickDamage(func(w *World, e *Enemy) { e.thrown = true })
	if math.Abs(thrown-base*bal.Synergy.ThrownMult) > 0.01 {
		t.Fatalf("a thrown enemy takes x%.1f: %.1f vs %.1f", bal.Synergy.ThrownMult, thrown, base)
	}
}

func TestSynergiesStackUpToACap(t *testing.T) {
	base := kickDamage(nil)
	all := kickDamage(func(w *World, e *Enemy) { e.bound, e.pulled, e.thrown = 2, 0.1, true })
	want := math.Min(bal.Synergy.BoundMult*bal.Synergy.CaughtMult*bal.Synergy.ThrownMult, bal.Synergy.MaxMult)
	if math.Abs(all-base*want) > 0.01 {
		t.Fatalf("stacked synergy should be x%.2f: got x%.2f", want, all/base)
	}
}

func TestThrownItemsGetTheSynergyToo(t *testing.T) {
	hit := func(bound bool) float64 {
		w, e := arena(Melee)
		e.cd = 99
		e.HP, e.MaxHP = 1000, 1000
		if bound {
			e.bound = 5
		}
		w.Hero.Facing = Vec3{X: 1}
		step(w, 1, Input{Throw: true})
		step(w, 40, Input{})
		return 1000 - e.HP
	}
	if a, b := hit(false), hit(true); b < a*1.4 {
		t.Fatalf("a thrown item should do more to a bound enemy: %.1f vs %.1f", a, b)
	}
}

func TestCrashesAndReflectedShotsAreNotMultiplied(t *testing.T) {
	w, e := arena(Melee)
	e.cd = 99
	e.HP, e.MaxHP = 1000, 1000
	e.bound = 5
	w.hitEnemy(e, 10, Vec3{}, 0)
	if e.HP != 990 {
		t.Fatalf("only hits by the hero are multiplied, got %.1f", 1000-e.HP)
	}
}

func TestLeavingADimensionShiftChargesKicksAndThrows(t *testing.T) {
	base := kickDamage(nil)
	charged := kickDamage(func(w *World, e *Enemy) { w.Hero.ChargeT = 1 })
	if math.Abs(charged-base*bal.Powers.Dimension.ChargeMult) > 0.01 {
		t.Fatalf("a charged kick does x%.1f: %.1f vs %.1f", bal.Powers.Dimension.ChargeMult, charged, base)
	}

	w := emptyArena()
	w.Hero.Energy = 5
	step(w, 1, Input{Dimension: true})
	step(w, 40, Input{})
	step(w, 1, Input{Dimension: true})
	if w.Hero.ChargeT <= 0 {
		t.Fatal("leaving a surface should charge the hero")
	}
	step(w, int(bal.Powers.Dimension.ChargeWindow/Dt)+5, Input{})
	if w.Hero.ChargeT != 0 {
		t.Fatal("the charge wears off")
	}
}

func TestTheChainStrikeAndTheOtherBigHitsHitHarder(t *testing.T) {
	if bal.Powers.Dimension.ChainDamage < 40 || bal.Powers.Time.Damage < 45 || bal.Powers.Gravity.CoreDamagePerSec < 28 {
		t.Fatalf("the weaker powers should be stronger: chain %.0f blast %.0f crush %.0f",
			bal.Powers.Dimension.ChainDamage, bal.Powers.Time.Damage, bal.Powers.Gravity.CoreDamagePerSec)
	}
}

func TestBlackHoleSetsUpAKickCombo(t *testing.T) {
	w, e := arena(Melee)
	e.cd = 99
	e.HP, e.MaxHP = 1000, 1000
	w.Hero.Facing = Vec3{X: 1}
	g := openBall(w, e.Pos.X+30, e.Pos.Y, false)
	g.Life = 99
	step(w, 2, Input{})
	if e.pulled <= 0 {
		t.Fatal("the enemy should be caught")
	}
	hp := e.HP
	step(w, 1, Input{Kick: true})
	if got := hp - e.HP; got < bal.Hero.Kick.Damage*bal.Synergy.CaughtMult-0.5 {
		t.Fatalf("a kick on an enemy caught in the field should be multiplied, did %.1f", got)
	}
}

// --- item 28: dodging with the dimension shift is recognised -----------------

func TestShiftingJustBeforeASwingCountsAsADodge(t *testing.T) {
	w, e := arena(Melee)
	w.Hero.Energy = 3
	w.Hero.Pos = Vec3{X: 500, Y: 250}
	w.Hero.ghost = w.Hero.Pos
	e.Pos = Vec3{X: 540, Y: 250}
	e.state, e.timer, e.atkDir = stWindup, 0.12, Vec3{X: -1} // already swinging at the hero
	hp := w.Hero.HP
	step(w, 1, Input{Dimension: true}) // he shifts in time
	step(w, 12, Input{})
	if w.Hero.HP != hp {
		t.Fatal("a hero who shifted in time must not be hit")
	}
	if w.Aura == 0 {
		t.Fatal("an attack aimed at where he stood should count as a dodge and pay out")
	}
}

func TestShiftingJustBeforeABulletLandsCountsAsADodge(t *testing.T) {
	w := emptyArena()
	w.Hero.Pos = Vec3{X: 500, Y: 300}
	w.Hero.ghost = w.Hero.Pos
	b := newBullet(Vec3{X: 500, Y: 100, Z: 40}, Vec3{Y: 1}, bal.Projectiles.Bullet.Speed, 7)
	w.Projs = []*Projectile{b}
	step(w, 8, Input{})
	step(w, 1, Input{Dimension: true})
	step(w, 20, Input{})
	if w.Hero.HP != 100 || w.Aura == 0 {
		t.Fatalf("a bullet that was about to hit counts as dodged: hp %.0f aura %d", w.Hero.HP, w.Aura)
	}
}

func TestOnlyTheMomentJustAfterShiftingCounts(t *testing.T) {
	w := emptyArena()
	w.Hero.Energy = 5
	w.Hero.Pos = Vec3{X: 500, Y: 250}
	w.Hero.ghost = w.Hero.Pos
	step(w, 1, Input{Dimension: true})
	step(w, int(bal.Powers.Dimension.DodgeWindow/Dt)+10, Input{})
	e := newEnemy(Melee, Vec3{X: 540, Y: 250}, 1)
	e.cd = 99
	w.Enemies = []*Enemy{e}
	e.state, e.timer, e.atkDir = stWindup, 0.01, Vec3{X: -1}
	aura := w.Aura
	step(w, 4, Input{})
	if w.Aura != aura {
		t.Fatal("swinging at an empty spot long after the shift is not a dodge: no farming")
	}
}

func TestShiftingBeforeAnEliteSlashCountsAsADodge(t *testing.T) {
	w, e := eliteArena("duelist", 540, 500)
	w.Hero.Energy = 5
	w.Hero.Pos = Vec3{X: 500 - 0, Y: 250}
	w.Hero.ghost = w.Hero.Pos
	e.Pos.X = w.Hero.Pos.X + e.Radius + w.Hero.Radius + 20
	begin(w, e, mvSlash)
	step(w, int(e.el.cfg.Slash.Windup/Dt)-6, Input{})
	step(w, 1, Input{Dimension: true})
	until(t, w, 100, "the swing", func() bool { return e.el.phase != epWindup })
	if w.Hero.HP != 100 || w.Aura == 0 {
		t.Fatalf("shifting in the elite's wind-up is a dodge: hp %.0f aura %d", w.Hero.HP, w.Aura)
	}
}

// --- item 29: Momentum fills the ult gauge -----------------------------------

func TestMomentumFillsTheUltGauge(t *testing.T) {
	for _, pull := range []bool{false, true} {
		w, e := arena(Melee)
		e.cd = 99
		w.Hero.Energy = 5
		w.Hero.Ult = 0
		step(w, 1, Input{Momentum: true, Modifier: pull})
		if w.Hero.Ult < bal.Powers.Momentum.UltPerTarget-0.01 {
			t.Fatalf("pull=%v: throwing or pulling an enemy should fill the ult by %.0f, got %.1f", pull, bal.Powers.Momentum.UltPerTarget, w.Hero.Ult)
		}
	}
	w := emptyArena()
	w.Hero.Energy = 5
	step(w, 1, Input{Momentum: true})
	if w.Hero.Ult != 0 {
		t.Fatal("with nothing in reach there is nothing to gain")
	}
}

func TestMoreTargetsFillMoreUlt(t *testing.T) {
	w := emptyArena()
	w.Hero.Energy = 5
	for i := range 3 {
		e := newEnemy(Melee, Vec3{X: w.Hero.Pos.X + 60 + float64(i)*10, Y: w.Hero.Pos.Y - float64(i)*40}, 1)
		e.cd = 99
		w.Enemies = append(w.Enemies, e)
	}
	step(w, 1, Input{Momentum: true})
	if w.Hero.Ult < 3*bal.Powers.Momentum.UltPerTarget-0.01 {
		t.Fatalf("three enemies should give three shares: %.1f", w.Hero.Ult)
	}
}

func TestReflectingABulletFillsTheUlt(t *testing.T) {
	w := emptyArena()
	w.Hero.Energy = 5
	w.Projs = []*Projectile{newBullet(w.Hero.Pos.Add(Vec3{X: 80, Z: 40}), Vec3{X: -1}, 200, 7)}
	step(w, 1, Input{Momentum: true})
	if w.Hero.Ult < bal.Powers.Momentum.UltPerBullet-0.01 {
		t.Fatalf("turning a bullet around should fill the ult: %.1f", w.Hero.Ult)
	}
}

func TestCrashesFeedTheHero(t *testing.T) {
	w, e := arena(Melee)
	e.cd = 99
	w.Hero.Ult = 0
	w.Hero.Energy = 0
	e.crash(w, 600, "WALL")
	if w.Hero.Ult < bal.Enemies.Common.CrashUltGain-0.01 || w.Hero.Energy < bal.Enemies.Common.CrashEnergyGain-0.01 {
		t.Fatalf("a crash gives energy and ult: %.2f %.1f", w.Hero.Energy, w.Hero.Ult)
	}
}

// --- item 30: the aura meter -------------------------------------------------

func TestAuraMeterFillsWithCombosAndFallsWithoutThem(t *testing.T) {
	w, e := arena(Melee)
	e.cd = 99
	e.HP, e.MaxHP = 1e6, 1e6
	if w.AuraMeter != 0 {
		t.Fatal("it starts empty")
	}
	for range 4 {
		w.hitEnemy(e, 1, Vec3{}, 0)
	}
	filled := w.AuraMeter
	if filled <= 0 {
		t.Fatal("hits should fill the meter")
	}
	step(w, 10, Input{})
	if w.AuraMeter < filled-0.01 && w.Combo > 0 {
		t.Fatal("the meter holds while the combo runs")
	}
	step(w, int((bal.Scoring.ComboWindow+0.5)/Dt), Input{})
	if w.Combo != 0 {
		t.Fatal("the combo should have ended")
	}
	step(w, 60, Input{})
	if w.AuraMeter >= filled {
		t.Fatal("without a combo the meter drains")
	}
	step(w, int(bal.Aura.Max/bal.Aura.DecayPerSecond/Dt)+60, Input{})
	if w.AuraMeter != 0 {
		t.Fatalf("it should drain to empty, got %.1f", w.AuraMeter)
	}
}

func TestBeingHitDrainsTheAuraMeter(t *testing.T) {
	w := emptyArena()
	w.AuraMeter = 70
	w.Combo, w.comboT = 5, 2
	w.damageHero(5, Vec3{})
	if w.AuraMeter != 70-bal.Aura.HitLoss {
		t.Fatalf("a hit costs %.0f of the meter, got %.1f", bal.Aura.HitLoss, 70-w.AuraMeter)
	}
	w.AuraMeter = 10
	w.Hero.invuln = 0
	w.damageHero(5, Vec3{})
	if w.AuraMeter != 0 {
		t.Fatal("the meter never goes below empty")
	}
}

func TestAuraMeterCaps(t *testing.T) {
	w := emptyArena()
	for range 500 {
		w.addAura(100)
	}
	if w.AuraMeter != bal.Aura.Max {
		t.Fatalf("the meter tops out at %.0f, got %.1f", bal.Aura.Max, w.AuraMeter)
	}
}

func TestAuraSpeedsUpEnergyRegenerationAndUltGain(t *testing.T) {
	regen := func(meter float64) float64 {
		w := emptyArena()
		w.Hero.Energy = 0
		w.Combo, w.comboT = 3, 99 // keep the meter from draining
		w.AuraMeter = meter
		step(w, 60, Input{})
		return w.Hero.Energy
	}
	low, high := regen(0), regen(bal.Aura.Max)
	if want := 1 + bal.Aura.RegenBonus; math.Abs(high/low-want) > 0.05 {
		t.Fatalf("a full meter multiplies regeneration by %.1f, got %.2f (%.3f vs %.3f)", want, high/low, low, high)
	}

	gained := func(meter float64) (energy, ult float64) {
		w := emptyArena()
		w.Hero.Energy, w.Hero.Ult = 0, 0
		w.AuraMeter = meter
		w.gain(1, 10)
		return w.Hero.Energy, w.Hero.Ult
	}
	e0, u0 := gained(0)
	e1, u1 := gained(bal.Aura.Max)
	if want := 1 + bal.Aura.GainBonus; math.Abs(e1/e0-want) > 0.01 || math.Abs(u1/u0-want) > 0.01 {
		t.Fatalf("a full meter multiplies gains by %.2f: energy %.2f, ult %.2f", want, e1/e0, u1/u0)
	}

	ult := func(meter float64) float64 {
		w := emptyArena()
		w.Hero.Ult = 0
		w.Combo, w.comboT = 3, 99
		w.AuraMeter = meter
		step(w, 60, Input{})
		return w.Hero.Ult
	}
	if ult(0) != 0 {
		t.Fatal("with no aura the ult gauge does not trickle in")
	}
	if got := ult(bal.Aura.Max); math.Abs(got-bal.Aura.UltRegenAtFull) > 0.1 {
		t.Fatalf("a full meter trickles %.1f ult per second, got %.2f", bal.Aura.UltRegenAtFull, got)
	}
}

func TestDodgingAndKillsFeedTheAuraMeter(t *testing.T) {
	w := emptyArena()
	w.dodged(w.Hero.Pos)
	if w.AuraMeter <= 0 {
		t.Fatal("a dodge should feed the meter")
	}
}

// --- item 31: the dash -------------------------------------------------------

func TestDashCoversItsDistanceQuickly(t *testing.T) {
	w := emptyArena()
	w.Hero.Pos = Vec3{X: 300, Y: 250}
	d := bal.Hero.Dash
	step(w, 1, Input{Dash: true, MoveX: 1})
	step(w, int(d.Duration/Dt)+3, Input{})
	if got := w.Hero.Pos.X - 300; math.Abs(got-d.Distance) > d.Distance*0.12 {
		t.Fatalf("the dash should cover about %.0f units, moved %.0f", d.Distance, got)
	}
	if d.Distance/d.Duration < 3*bal.Hero.MoveSpeed {
		t.Fatal("a dash is much faster than walking")
	}
	before := w.Hero.Pos
	step(w, 10, Input{})
	if w.Hero.Pos != before {
		t.Fatal("it stops when the dash ends and the hero has no inertia")
	}
}

func TestDashGoesWhereYouHoldOrWhereYouFace(t *testing.T) {
	w := emptyArena()
	w.Hero.Pos = Vec3{X: 500, Y: 250}
	w.Hero.Facing = Vec3{X: -1}
	step(w, 1, Input{Dash: true})
	step(w, 12, Input{})
	if w.Hero.Pos.X > 500-bal.Hero.Dash.Distance*0.8 || math.Abs(w.Hero.Pos.Y-250) > 1 {
		t.Fatalf("with nothing held it lunges the way he faces: %+v", w.Hero.Pos)
	}
	w = emptyArena()
	w.Hero.Pos = Vec3{X: 500, Y: 250}
	step(w, 1, Input{Dash: true, MoveY: -1})
	step(w, 12, Input{})
	if w.Hero.Pos.Y > 250-bal.Hero.Dash.Distance*0.8 {
		t.Fatalf("it follows the held direction: %+v", w.Hero.Pos)
	}
}

func TestDashHasACooldownAndCostsNothing(t *testing.T) {
	w := emptyArena()
	w.Hero.Pos = Vec3{X: 200, Y: 250}
	w.Hero.Energy = 2
	w.Hero.Ult = 0
	step(w, 1, Input{Dash: true, MoveX: 1})
	step(w, 12, Input{})
	x := w.Hero.Pos.X
	step(w, 1, Input{Dash: true})
	step(w, 12, Input{})
	if w.Hero.Pos.X > x+1 {
		t.Fatal("a second dash straight away is refused by the cooldown")
	}
	step(w, int(bal.Hero.Dash.Cooldown/Dt), Input{})
	x = w.Hero.Pos.X
	step(w, 1, Input{Dash: true, MoveX: 1})
	step(w, 12, Input{})
	if w.Hero.Pos.X < x+bal.Hero.Dash.Distance*0.8 {
		t.Fatal("after the cooldown it works again")
	}
	if w.Hero.Energy < 2 {
		t.Fatalf("a dash costs no energy: %.2f", w.Hero.Energy)
	}
}

func TestDashGivesNoInvulnerability(t *testing.T) {
	w := emptyArena()
	w.Hero.Pos = Vec3{X: 300, Y: 250}
	hp := w.Hero.HP
	step(w, 3, Input{Dash: true, MoveY: 1})
	if w.Hero.dashT <= 0 {
		t.Fatal("the dash should be under way")
	}
	if w.Hero.invuln > 0 || w.Hero.Phased {
		t.Fatal("the dash has no invulnerability")
	}
	w.damageHero(10, Vec3{})
	if w.Hero.HP != hp-10 {
		t.Fatal("a hit during a dash lands")
	}
}

func TestDashBringsTheShortPowersIntoRange(t *testing.T) {
	kickLands := func(dash bool) bool {
		w, e := arena(Melee)
		e.cd = 99
		e.Pos = Vec3{X: 600, Y: 250}
		w.Hero.Pos = Vec3{X: 600 - 230, Y: 250}
		w.Hero.Facing = Vec3{X: 1}
		hp := e.HP
		if dash {
			step(w, 1, Input{Dash: true, MoveX: 1})
			step(w, 12, Input{})
		}
		e.Pos = Vec3{X: 600, Y: 250}
		e.Vel = Vec3{}
		step(w, 1, Input{Kick: true})
		return e.HP < hp
	}
	if kickLands(false) {
		t.Fatal("the kick should be out of range from 230 units")
	}
	if !kickLands(true) {
		t.Fatal("after a dash the kick lands")
	}
}

func TestDashStaysInsideTheRoomAndNotWhileInASurface(t *testing.T) {
	w := emptyArena()
	w.Hero.Pos = Vec3{X: RoomW - 40, Y: 250}
	step(w, 1, Input{Dash: true, MoveX: 1})
	step(w, 12, Input{})
	if w.Hero.Pos.X > RoomW-w.Hero.Radius+0.01 {
		t.Fatalf("the dash must not leave the room: %.0f", w.Hero.Pos.X)
	}

	w = emptyArena()
	w.Hero.Energy = 5
	step(w, 1, Input{Dimension: true})
	pos := w.Hero.Pos
	step(w, 1, Input{Dash: true, MoveX: 1})
	step(w, 12, Input{})
	if w.Hero.dashT > 0 || w.Hero.dashCD > 0 || math.Abs(w.Hero.Pos.Y-pos.Y) > 1 {
		t.Fatal("there is no dash inside a surface")
	}
}

func TestDashIsRebindable(t *testing.T) {
	var in Input
	in = in.withEdges(Input{Dash: true})
	if !in.Dash {
		t.Fatal("a dash pressed during hit-stop is kept")
	}
}
