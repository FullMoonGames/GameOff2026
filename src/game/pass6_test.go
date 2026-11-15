package game

import (
	"math"
	"testing"
)

// until steps the world until cond is true, for at most max frames, and says how
// many frames it took. It fails the test when cond never comes true.
func until(t *testing.T, w *World, max int, what string, cond func() bool) int {
	t.Helper()
	for i := range max {
		if cond() {
			return i
		}
		w.Update(Input{})
	}
	if cond() {
		return max
	}
	t.Fatalf("gave up waiting for: %s", what)
	return max
}

// eliteArena is an empty room with one elite at ex and the hero at hx, on the same
// row. The elite is held back from acting on its own: a test starts the move it
// wants to look at.
func eliteArena(key string, ex, hx float64) (*World, *Enemy) {
	w := emptyArena()
	w.Hero.Pos = Vec3{X: hx, Y: 250}
	w.Hero.ghost = w.Hero.Pos
	e := newElite(key, Vec3{X: ex, Y: 250}, 1)
	e.el.gap, e.el.dodgeCD, e.el.blockCD = 1e9, 1e9, 1e9
	for i := range e.el.cd {
		e.el.cd[i] = 1e9
	}
	w.Enemies = []*Enemy{e}
	return w, e
}

// begin starts a move now, aimed at the hero.
func begin(w *World, e *Enemy, mv eliteMove) {
	e.startMove(w, mv, w.Hero.Pos.Sub(e.Pos).FlatNorm(), w.Hero)
}

// missiles counts the missiles in flight.
func missiles(w *World) (n int) {
	for _, p := range w.Projs {
		if p.Kind == ProjMissile && p.Life > 0 {
			n++
		}
	}
	return
}

// --- item 20: gravity bends projectiles -------------------------------------

// bulletPast fires a bullet along the row y = 200 past a field at (500, 200+off)
// and returns the way its path turned and the furthest it got.
func bulletPast(off float64, push bool, withField bool) (angle, maxX float64) {
	w := emptyArena()
	w.Hero.Pos = Vec3{X: 900, Y: 400}
	w.Hero.invuln = 1e9
	if withField {
		g := openBall(w, 500, 200+off, push)
		g.Life = 99
	}
	b := newBullet(Vec3{X: 100, Y: 200, Z: bal.Powers.Gravity.Height}, Vec3{X: 1}, bal.Projectiles.Bullet.Speed, 7)
	w.Projs = []*Projectile{b}
	for range 60 {
		w.Update(Input{})
		if b.Life <= 0 {
			break
		}
		maxX = math.Max(maxX, b.Pos.X)
	}
	return math.Atan2(b.Vel.Y, b.Vel.X) * 180 / math.Pi, maxX
}

func TestBlackHoleBendsABulletPassingByTowardIt(t *testing.T) {
	straight, _ := bulletPast(60, false, false)
	if straight != 0 {
		t.Fatalf("with no field the bullet flies straight, angle %.0f", straight)
	}
	// The hole is below the bullet's row (larger y), so the path swings that way.
	// Close in, the hole drags it into a swing around the centre; further out it is bent.
	angle, _ := bulletPast(60, false, true)
	if math.Abs(angle) < 20 {
		t.Fatalf("a bullet 60 units from a black hole should be thrown off its line by a lot: angle %.0f", angle)
	}
	if edge, _ := bulletPast(160, false, true); math.Abs(edge) < 15 {
		t.Fatalf("near the edge of the field a bullet is still bent off its line: angle %.0f", edge)
	}
}

func TestWhiteHoleBendsABulletPassingByAwayFromIt(t *testing.T) {
	angle, _ := bulletPast(60, true, true)
	if angle > -20 {
		t.Fatalf("a bullet 60 units from a white hole should be bent away from it: angle %.0f", angle)
	}
}

func TestOnlyBulletsInsideTheFieldAreBent(t *testing.T) {
	inside, _ := bulletPast(160, true, true)
	beyond, _ := bulletPast(bal.Powers.Gravity.Radius+30, true, true)
	if inside > -8 || beyond != 0 {
		t.Fatalf("a bullet inside the field bends and one beyond its edge does not: %.0f and %.0f degrees", inside, beyond)
	}
	if close, _ := bulletPast(60, true, true); close > inside {
		t.Fatalf("passing closer bends it more: %.0f vs %.0f degrees", close, inside)
	}
}

func TestWhiteHoleTurnsAHeadOnBulletBack(t *testing.T) {
	_, maxX := bulletPast(0, true, true)
	if maxX > 500 {
		t.Fatalf("a bullet aimed at a white hole must not get past it: reached x=%.0f", maxX)
	}
}

func TestBlackHoleDragsAHeroItemToo(t *testing.T) {
	w := emptyArena()
	w.Hero.Pos = Vec3{X: 900, Y: 400}
	g := openBall(w, 500, 260, false)
	g.Life = 99
	p := newHeroProjectile(ProjPen, Vec3{X: 100, Y: 200, Z: bal.Powers.Gravity.Height}, Vec3{X: 1}, bal.Hero.Throw.Speed, 6, false)
	w.Projs = []*Projectile{p}
	step(w, 30, Input{})
	if p.Vel.Y < 150 {
		t.Fatalf("a thrown pen passing a black hole should be pulled toward it, vel %+v", p.Vel)
	}
}

func TestGravityBendsMissilesToo(t *testing.T) {
	run := func(field bool) Vec3 {
		w := emptyArena()
		w.Hero.Pos = Vec3{X: 900, Y: 200}
		w.Hero.invuln = 1e9
		if field {
			g := openBall(w, 420, 275, false)
			g.Life = 99
		}
		m := newMissile(Vec3{X: 200, Y: 200, Z: bal.Powers.Gravity.Height}, Vec3{X: 1})
		m.Vel.Z = 0 // stays level with the field
		w.Projs = []*Projectile{m}
		step(w, 80, Input{})
		return m.Pos
	}
	plain, bent := run(false), run(true)
	if bent.Y-plain.Y < 25 {
		t.Fatalf("a missile should be pulled off course by a black hole: %+v vs %+v", plain, bent)
	}
}

// --- item 21: locked rooms, the elite's key and the door ---------------------

func TestEveryRoomHasFewEnemiesAndOneEliteWithTheKey(t *testing.T) {
	for room := 1; room <= 12; room++ {
		w := NewWorldFrom(SaveData{Room: room, HP: 100, Energy: 3})
		elites := 0
		for _, e := range w.Enemies {
			if e.Kind == Elite {
				elites++
				if !e.el.hasKey {
					t.Errorf("room %d: the elite should hold the key", room)
				}
			}
		}
		if elites != 1 {
			t.Errorf("room %d: want exactly one elite, got %d", room, elites)
		}
		if most := bal.Rooms.RegularMax + 1; len(w.Enemies) > most {
			t.Errorf("room %d: %d enemies is too many (at most %d)", room, len(w.Enemies), most)
		}
	}
	if w := NewWorld(); len(w.Enemies) != bal.Rooms.RegularBase+1 {
		t.Errorf("room 1 is the base few enemies and the elite, got %d", len(w.Enemies))
	}
}

func TestElitesVaryFromRoomToRoom(t *testing.T) {
	seen := map[string]bool{}
	for room := 1; room <= len(bal.Rooms.EliteOrder); room++ {
		w := NewWorldFrom(SaveData{Room: room, HP: 100, Energy: 3})
		if e := w.Elite(); e != nil {
			seen[e.el.key] = true
			if want := bal.Rooms.EliteOrder[room-1]; e.el.key != want {
				t.Errorf("room %d should hold a %s, got %s", room, want, e.el.key)
			}
		}
	}
	if len(seen) < 3 {
		t.Fatalf("expected the three elite kinds across the first rooms, got %v", seen)
	}
}

func TestRoomStaysLockedUntilTheEliteFallsAndTheKeyIsTaken(t *testing.T) {
	w := NewWorld()
	w.Hero.invuln = 1e9
	w.Slay(false)
	step(w, 10, Input{})
	if w.Key != nil || len(w.Enemies) != 1 || w.Enemies[0].Kind != Elite {
		t.Fatal("beating only the ordinary enemies leaves the elite, and no key has dropped")
	}
	w.Teleport(DoorX(), 20)
	step(w, 10, Input{})
	if w.Room != 1 {
		t.Fatal("the door must stay shut while the elite lives")
	}

	w.Slay(true)
	step(w, 10, Input{})
	if w.Key == nil {
		t.Fatal("the elite should drop the key when it falls")
	}
	if w.DoorOpen() {
		t.Fatal("the door is still shut: the key has not been picked up")
	}
	w.Teleport(DoorX(), 20)
	step(w, 10, Input{})
	if w.Room != 1 {
		t.Fatal("the door needs the key in hand")
	}

	w.Teleport(w.Key.Pos.X, w.Key.Pos.Y)
	step(w, 3, Input{})
	if !w.HasKey || w.Key != nil {
		t.Fatal("walking onto the key picks it up")
	}
	if !w.DoorOpen() {
		t.Fatal("with the key and no enemies the door opens")
	}
}

func TestKeyAloneDoesNotOpenTheDoorWhileEnemiesRemain(t *testing.T) {
	w := NewWorld()
	w.Hero.invuln = 1e9
	w.HasKey = true
	w.Teleport(DoorX(), 20)
	step(w, 10, Input{})
	if w.Room != 1 || w.DoorOpen() {
		t.Fatal("every enemy has to be defeated, not just the key found")
	}
}

func TestWalkingThroughTheOpenDoorStartsTheNextRoom(t *testing.T) {
	w := NewWorld()
	w.Hero.HP = 50
	w.Hero.Energy = 2
	w.Slay(true)
	step(w, 10, Input{})
	w.Teleport(w.Key.Pos.X, w.Key.Pos.Y)
	step(w, 3, Input{})
	if !w.DoorOpen() {
		t.Fatal("door should be open")
	}
	w.Teleport(DoorX()+bal.Rooms.DoorHalfWidth+30, 20)
	step(w, 5, Input{})
	if w.Room != 1 {
		t.Fatal("the exit is only the doorway, not the whole wall")
	}
	w.Teleport(DoorX(), 20)
	step(w, 3, Input{})
	if w.Room != 2 {
		t.Fatalf("the door should lead to room 2, room %d", w.Room)
	}
	h := w.Hero
	if h.HP != 50+bal.Rooms.ClearHealHP || h.Energy < 3 {
		t.Errorf("a little health and energy come back: hp %.0f energy %.1f", h.HP, h.Energy)
	}
	if h.Pos.Y < RoomD/2 || h.invuln <= 0 {
		t.Errorf("the hero arrives at the entrance with a moment of grace: pos %+v invuln %.1f", h.Pos, h.invuln)
	}
	if w.HasKey || w.Key != nil || w.DoorOpen() {
		t.Error("the new room is locked again")
	}
	if w.Elite() == nil || w.Checkpoint().Room != 2 {
		t.Error("the new room has its own elite and is saved as the checkpoint")
	}
}

func TestAHeroInsideAWallCannotUseTheDoor(t *testing.T) {
	w := NewWorld()
	w.Slay(true)
	step(w, 10, Input{})
	w.Teleport(w.Key.Pos.X, w.Key.Pos.Y)
	step(w, 3, Input{})
	w.Teleport(DoorX(), 20)
	w.Hero.Phased, w.Hero.Surf = true, SurfBack
	w.Hero.Pos = SurfBack.Snap(w.Hero.Pos, w.Hero.Radius, w.Hero.Height)
	step(w, 3, Input{})
	if w.Room != 1 {
		t.Fatal("a phased hero is not in the room and cannot walk through its door")
	}
}

func TestKeySlidesToAHeroWhoComesNear(t *testing.T) {
	w := emptyArena()
	w.Hero.Pos = Vec3{X: 500, Y: 250}
	w.Key = &Key{Pos: Vec3{X: 500 + bal.Rooms.KeyMagnetRadius - 10, Y: 250}}
	d0 := dist(w.Key.Pos, w.Hero.Pos)
	step(w, 3, Input{})
	if w.Key != nil && dist(w.Key.Pos, w.Hero.Pos) >= d0 {
		t.Fatal("the key should drift toward a nearby hero")
	}
	far := &Key{Pos: Vec3{X: 900, Y: 250}}
	w.Key, w.HasKey = far, false
	step(w, 3, Input{})
	if far.Pos.X != 900 {
		t.Fatal("a key far away stays where it fell")
	}
}

// --- items 22 and 23: elites --------------------------------------------------

func TestEveryEliteCanBeBuiltAndFightsWithoutBreaking(t *testing.T) {
	for _, key := range []string{"duelist", "rocketeer", "gunner"} {
		w := emptyArena()
		w.Hero.Pos = Vec3{X: 300, Y: 300}
		w.Hero.HP = 1e6
		e := newElite(key, Vec3{X: 700, Y: 250}, 1)
		w.Enemies = []*Enemy{e}
		for i := range 1800 {
			in := Input{}
			switch i / 90 % 4 {
			case 0:
				in.MoveX = 1
			case 1:
				in.MoveY = -1
			case 2:
				in.MoveX, in.Kick = -1, true
			default:
				in.Throw = true
			}
			w.Update(in)
			if math.IsNaN(e.Pos.X) || math.IsNaN(e.Pos.Y) || math.IsNaN(e.Pos.Z) {
				t.Fatalf("%s: position went NaN at frame %d", key, i)
			}
		}
	}
}

func TestEveryAttackIsAnnouncedBeforeItLands(t *testing.T) {
	for _, key := range []string{"duelist", "rocketeer", "gunner"} {
		for mv := range mvCount {
			w, e := eliteArena(key, 600, 500)
			if !e.el.has[mv] {
				continue
			}
			lo, hi, _, _ := e.el.spec(mv)
			gap := max(lo+10, min(hi-10, 110)) // inside the move's range
			if mv == mvSlash {
				gap = e.Radius + w.Hero.Radius + 20 // close enough for the sword to reach
			}
			w.Hero.Pos.X = 600 - gap
			w.Hero.HP = 100
			begin(w, e, mv)
			for range int(bal.Enemies.Common.MinWindup/Dt) - 2 {
				w.Update(Input{})
				if w.Hero.HP != 100 || len(w.Projs) != 0 {
					t.Fatalf("%s %s: it landed before min_windup (hp %.0f, projectiles %d)", key, eliteMoveNames[mv], w.Hero.HP, len(w.Projs))
				}
			}
		}
	}
}

func TestMissileSalvoLeavesAllAtOnceSlowAndFannedOut(t *testing.T) {
	w, e := eliteArena("rocketeer", 100, 900)
	w.Hero.invuln = 1e9
	m := e.el.cfg.Missiles
	begin(w, e, mvMissiles)
	until(t, w, 200, "the first missile", func() bool { return missiles(w) > 0 })
	// The whole salvo is in the air on the very frame the first missile appears.
	if got := missiles(w); got != m.Count {
		t.Fatalf("a salvo is %d missiles launched together, the first frame had %d", m.Count, got)
	}
	lo, hi := math.Inf(1), math.Inf(-1)
	for _, p := range w.Projs {
		if p.Kind != ProjMissile {
			continue
		}
		if sp := p.Vel.Len(); sp > bal.Projectiles.Missile.LaunchSpeed*1.1 || sp > bal.Projectiles.Bullet.Speed/2 {
			t.Fatalf("missiles are slow, one is going %.0f", sp)
		}
		a := math.Atan2(p.Vel.Y, p.Vel.X)
		lo, hi = math.Min(lo, a), math.Max(hi, a)
	}
	if hi-lo < m.Fan*0.5 {
		t.Fatalf("the barrage should fan out, spread %.2f of %.2f rad", hi-lo, m.Fan)
	}
}

func TestMissilesCannotBeSpammed(t *testing.T) {
	w := emptyArena()
	w.Hero.Pos = Vec3{X: 700, Y: 250}
	w.Hero.invuln = 1e9
	e := newElite("rocketeer", Vec3{X: 200, Y: 250}, 1)
	e.el.dodgeCD, e.el.blockCD = 1e9, 1e9
	e.el.cd[mvGun], e.el.cd[mvJump] = 1e9, 1e9 // only missiles are on offer
	w.Enemies = []*Enemy{e}
	seen := map[*Projectile]bool{}
	cd := bal.Elites.Rocketeer.Missiles.Cooldown
	for range int((cd + 1) / Dt) {
		w.Update(Input{})
		for _, p := range w.Projs {
			if p.Kind == ProjMissile {
				seen[p] = true
			}
		}
	}
	if n := len(seen); n != bal.Elites.Rocketeer.Missiles.Count {
		t.Fatalf("one barrage in %.0f s, not %d missiles", cd+1, n)
	}
}

func TestMissilesFlyStraightWhileArmingThenHome(t *testing.T) {
	w := emptyArena()
	w.Hero.Pos = Vec3{X: 500, Y: 300}
	w.Hero.invuln = 1e9
	m := newMissile(Vec3{X: 500, Y: 100, Z: 60}, Vec3{X: 1}) // launched sideways, away from the hero
	w.Projs = []*Projectile{m}
	h0 := math.Atan2(m.Vel.Y, m.Vel.X)
	step(w, int(bal.Projectiles.Missile.ArmTime/Dt)-3, Input{})
	if h := math.Atan2(m.Vel.Y, m.Vel.X); math.Abs(h-h0) > 0.01 {
		t.Fatalf("until it is armed the missile flies straight, heading moved %.3f", h-h0)
	}
	step(w, 60, Input{})
	if m.Vel.Y < 50 {
		t.Fatalf("an armed missile turns toward the hero, vel %+v", m.Vel)
	}
}

func TestMissilesTurnAtALimitedRate(t *testing.T) {
	w := emptyArena()
	w.Hero.Pos = Vec3{X: 500, Y: 400}
	w.Hero.invuln = 1e9
	m := newMissile(Vec3{X: 500, Y: 100, Z: 40}, Vec3{Y: -1})
	m.age = bal.Projectiles.Missile.ArmTime
	w.Projs = []*Projectile{m}
	prev := m.Vel.Norm()
	worst := 0.0
	for range 120 {
		w.Update(Input{})
		cur := m.Vel.Norm()
		worst = math.Max(worst, math.Acos(math.Min(1, prev.Dot(cur)))/Dt)
		prev = cur
		if m.Life <= 0 {
			break
		}
	}
	if worst > bal.Projectiles.Missile.TurnRate*1.05 {
		t.Fatalf("a missile turns at most %.1f rad/s, it did %.1f", bal.Projectiles.Missile.TurnRate, worst)
	}
	if worst < bal.Projectiles.Missile.TurnRate*0.8 {
		t.Fatalf("tracking should be decent: it only managed %.1f rad/s", worst)
	}
}

func TestMissilesReachAHeroWhoStandsStill(t *testing.T) {
	w := emptyArena()
	w.Hero.Pos = Vec3{X: 500, Y: 300}
	m := newMissile(Vec3{X: 500, Y: 120, Z: 60}, Vec3{X: 1})
	w.Projs = []*Projectile{m}
	step(w, 300, Input{})
	if w.Hero.HP != 100-bal.Projectiles.Missile.Damage {
		t.Fatalf("a missile that tracks a still hero should hit for %.0f, hp %.0f", bal.Projectiles.Missile.Damage, w.Hero.HP)
	}
}

func TestADimensionShiftDodgesAMissile(t *testing.T) {
	w := emptyArena()
	w.Hero.Pos = Vec3{X: 500, Y: 300}
	m := newMissile(Vec3{X: 500, Y: 200, Z: 60}, Vec3{X: 1})
	w.Projs = []*Projectile{m}
	step(w, 1, Input{Dimension: true})
	step(w, 200, Input{})
	if w.Hero.HP != 100 {
		t.Fatalf("a hero in a surface cannot be hit, hp %.0f", w.Hero.HP)
	}
	if w.Aura == 0 {
		t.Fatal("dodging a missile should still pay out")
	}
}

func TestACoinStopsMissiles(t *testing.T) {
	w := emptyArena()
	w.Hero.Pos = Vec3{X: 500, Y: 300}
	w.Hero.invuln = 1e9
	w.Hero.Facing = Vec3{Y: -1}
	step(w, 1, Input{Size: true})
	m := newMissile(Vec3{X: 500, Y: 120, Z: 20}, Vec3{Y: 1})
	m.Vel = Vec3{Y: 250}
	w.Projs = []*Projectile{m}
	step(w, 60, Input{})
	if m.Life > 0 {
		t.Fatal("the coin should stop a missile")
	}
}

func TestMomentumTurnsAMissileBackOnTheEnemies(t *testing.T) {
	w, e := eliteArena("rocketeer", 200, 700)
	w.Hero.Energy = 5
	w.Hero.invuln = 1e9
	mm := newMissile(Vec3{X: 640, Y: 250, Z: 40}, Vec3{X: 1})
	mm.Vel = Vec3{X: 200}
	mm.age = 1
	w.Projs = []*Projectile{mm}
	step(w, 1, Input{Momentum: true})
	if !mm.FromHero || !mm.Reflected {
		t.Fatal("Momentum should turn a missile around")
	}
	step(w, 20, Input{})
	if mm.Vel.X > 0 {
		t.Fatalf("a reflected missile now chases the enemies: vel %+v (elite at %+v)", mm.Vel, e.Pos)
	}
}

func TestDuelistSlashHitsAfterItsWindupAndMissesASidestep(t *testing.T) {
	w, e := eliteArena("duelist", 500, 400)
	s := e.el.cfg.Slash
	w.Hero.Pos.X = 500 - (e.Radius + w.Hero.Radius + 20)
	begin(w, e, mvSlash)
	until(t, w, 200, "the swing", func() bool { return e.el.phase != epWindup })
	if w.Hero.HP != 100-s.Damage {
		t.Fatalf("the slash should do %.0f, hp %.0f", s.Damage, w.Hero.HP)
	}

	w, e = eliteArena("duelist", 500, 400)
	w.Hero.Pos.X = 500 - (e.Radius + w.Hero.Radius + 20)
	begin(w, e, mvSlash)
	step(w, int(s.Windup/Dt)-8, Input{})
	w.Hero.Pos.Y += 170 // steps out of the way during the wind-up
	until(t, w, 200, "the swing", func() bool { return e.el.phase != epWindup })
	if w.Hero.HP != 100 {
		t.Fatalf("a sidestep in the wind-up should make the slash whiff, hp %.0f", w.Hero.HP)
	}

	w, e = eliteArena("duelist", 500, 400)
	w.Hero.Energy = 5
	step(w, 1, Input{Dimension: true}) // the hero sinks into the back wall
	e.Pos = Vec3{X: w.Hero.Pos.X + e.Radius + w.Hero.Radius + 20, Y: w.Hero.Pos.Y}
	begin(w, e, mvSlash)
	until(t, w, 200, "the swing", func() bool { return e.el.phase != epWindup })
	if w.Hero.HP != 100 || w.Aura == 0 {
		t.Fatalf("a hero inside a surface dodges the slash for aura: hp %.0f aura %d", w.Hero.HP, w.Aura)
	}
}

func TestDodgeAttackIsTelegraphedThenDashesInThenSlashes(t *testing.T) {
	w, e := eliteArena("duelist", 200, 600)
	d := e.el.cfg.DodgeAttack
	start := e.Pos
	begin(w, e, mvDodgeAttack)
	if e.el.immune > 0 {
		t.Fatal("it is not untouchable while it crouches to telegraph")
	}
	for range int(d.Windup/Dt) - 4 {
		w.Update(Input{})
		if dist(e.Pos, start) > 2 || w.Hero.HP != 100 {
			t.Fatalf("the telegraph is a crouch in place: moved %.1f, hp %.0f", dist(e.Pos, start), w.Hero.HP)
		}
	}
	until(t, w, 30, "the dash", func() bool { return e.el.phase == epDash })
	if e.el.immune <= 0 {
		t.Fatal("it is untouchable while it dashes")
	}
	hp := e.HP
	w.hitEnemy(e, 40, Vec3{}, 0)
	if e.HP != hp {
		t.Fatal("a hit during the dash does nothing")
	}
	until(t, w, 60, "the dash to end", func() bool { return e.el.phase == epFollow })
	gap := dist(e.Pos, w.Hero.Pos)
	if gap > d.DashStop+e.Radius+w.Hero.Radius+30 || gap < 20 {
		t.Fatalf("the dash should end close to the hero: gap %.0f", gap)
	}
	if w.Hero.HP != 100 {
		t.Fatal("nothing has landed yet: there is a second warning")
	}
	frames := until(t, w, 60, "the slash", func() bool { return w.Hero.HP < 100 })
	if want := int(d.FollowWindup / Dt); frames < want-4 {
		t.Fatalf("the second warning lasts %.2f s, the slash came after %d frames", d.FollowWindup, frames)
	}
	if w.Hero.HP != 100-d.Damage {
		t.Fatalf("the dash attack does %.0f, hp %.0f", d.Damage, w.Hero.HP)
	}
}

func TestJumpAttackIsSlowAndCannotBeInterruptedBlockedOrDodged(t *testing.T) {
	w, e := eliteArena("duelist", 500, 700)
	j := e.el.cfg.Jump
	e.el.dodgeCD, e.el.blockCD = 0, 0 // both defences are ready: the jump still cannot use them
	w.Hero.Pos.X = 500 - 250
	begin(w, e, mvJump)
	if e.el.phase != epJumpWind || e.el.total < 0.8 {
		t.Fatalf("the jump starts with a long crouch: phase %d for %.2f s", e.el.phase, e.el.total)
	}
	// A thrown item is on its way: it would normally be dodged.
	w.Projs = []*Projectile{newHeroProjectile(ProjPen, e.Center().Sub(Vec3{X: 120}), Vec3{X: 1}, bal.Hero.Throw.Speed, 6, false)}
	step(w, 20, Input{})
	if e.el.phase == epDodge || e.el.phase == epBlock || e.el.immune > 0 {
		t.Fatal("a jumping elite cannot dodge or block")
	}
	if e.HP != e.MaxHP-6 {
		t.Fatalf("the hit lands in full: hp %.1f of %.1f", e.HP, e.MaxHP)
	}
	before := e.el.phase
	w.hitEnemy(e, 5, Vec3{X: 300}, 1.0)
	if e.stun > 0 || e.el.phase != before {
		t.Fatal("hits cannot stun it out of the jump")
	}

	highest := 0.0
	until(t, w, 200, "the leap", func() bool { return e.el.phase == epAir })
	until(t, w, 200, "the landing", func() bool {
		highest = math.Max(highest, e.Pos.Z)
		return e.el.phase == epJumpRecover
	})
	if math.Abs(highest-j.Apex) > 12 {
		t.Fatalf("it leaps to about %.0f units, reached %.0f", j.Apex, highest)
	}
	if e.Pos.Z != 0 {
		t.Fatal("it lands on the floor")
	}
	// Open to attack while it recovers: a hit goes through at full strength.
	hp := e.HP
	w.hitEnemy(e, 20, Vec3{}, 0)
	if e.HP != hp-20 {
		t.Fatalf("it is stuck and open while recovering: hp %.1f -> %.1f", hp, e.HP)
	}
}

func TestJumpShockwaveHurtsInsideItsRadiusOnly(t *testing.T) {
	land := func(heroX float64, phased bool) (hp float64) {
		w, e := eliteArena("duelist", 500, 700)
		w.Hero.Energy = 5
		begin(w, e, mvJump)
		until(t, w, 200, "the landing mark to lock", func() bool { return e.el.locked })
		w.Hero.Pos.X = heroX // the hero walks off after the mark is fixed
		if phased {
			step(w, 1, Input{Dimension: true})
		}
		until(t, w, 200, "the landing", func() bool { return e.el.phase == epJumpRecover })
		return w.Hero.HP
	}
	j := bal.Elites.Duelist.Jump
	if hp := land(700, false); hp != 100-j.Damage {
		t.Fatalf("standing on the marked spot costs %.0f, hp %.0f", j.Damage, hp)
	}
	if hp := land(700-j.Radius-80, false); hp != 100 {
		t.Fatalf("a hero who left the marked circle is unharmed, hp %.0f", hp)
	}
	if hp := land(700, true); hp != 100 {
		t.Fatalf("a hero inside a surface is unharmed, hp %.0f", hp)
	}
}

func TestBlockingTakesAFractionOfTheDamage(t *testing.T) {
	w, e := eliteArena("duelist", 500, 300)
	e.startBlock(w)
	c := bal.Elites.Common
	w.hitEnemy(e, 20, Vec3{X: 400}, 0.5)
	if want := e.MaxHP - 20*c.BlockDamageMult; math.Abs(e.HP-want) > 0.01 {
		t.Fatalf("a block should take %.0f%% of 20: hp %.2f want %.2f", c.BlockDamageMult*100, e.HP, want)
	}
	if e.stun > 0 {
		t.Fatal("a blocked hit does not stun")
	}
	if e.Vel.X > 400*c.BlockKnockMult+1 {
		t.Fatalf("a blocked hit barely moves it: vel %.0f", e.Vel.X)
	}
	until(t, w, int(c.BlockDuration/Dt)+5, "the guard to drop", func() bool { return !e.el.blocking() })
	hp := e.HP
	w.hitEnemy(e, 20, Vec3{}, 0)
	if e.HP != hp-20 {
		t.Fatalf("with the guard down it takes full damage: %.1f -> %.1f", hp, e.HP)
	}
}

func TestAKickedEliteRaisesItsGuard(t *testing.T) {
	withBalance(t, func(b *Balance) { b.Elites.Common.BlockChance = 1 })
	w, e := eliteArena("duelist", 500, 400)
	e.el.blockCD = 0
	e.el.gap = 0
	w.Hero.Pos.X = 500 - (e.Radius + w.Hero.Radius + 30)
	w.Hero.Facing = Vec3{X: 1}
	step(w, 1, Input{Kick: true})
	guarded := false
	for range 30 {
		w.Update(Input{})
		guarded = guarded || e.el.blocking()
	}
	if !guarded {
		t.Fatal("an elite in the middle of a kick combo should guard")
	}
}

func TestDodgeMakesAnEliteUntouchableForAMoment(t *testing.T) {
	w, e := eliteArena("gunner", 500, 300)
	e.startDodge(w, Vec3{Y: -1})
	c := bal.Elites.Common
	w.hitEnemy(e, 30, Vec3{}, 0)
	if e.HP != e.MaxHP {
		t.Fatal("no damage during the dodge")
	}
	y0 := e.Pos.Y
	step(w, int(c.DodgeTime/Dt)+1, Input{})
	if got := y0 - e.Pos.Y; got < c.DodgeDistance*0.7 {
		t.Fatalf("the dodge should cover about %.0f units, moved %.0f", c.DodgeDistance, got)
	}
	step(w, int(c.DodgeImmuneTime/Dt), Input{})
	w.hitEnemy(e, 30, Vec3{}, 0)
	if e.HP != e.MaxHP-30 {
		t.Fatalf("once the dodge is over it can be hurt again: hp %.1f", e.HP)
	}
}

func TestAnEliteDodgesAThrownItemThatWouldHit(t *testing.T) {
	withBalance(t, func(b *Balance) { b.Elites.Common.DodgeReactChance = 1 })
	w, e := eliteArena("gunner", 800, 300)
	e.el.dodgeCD = 0
	hp := e.HP
	w.Hero.Facing = Vec3{X: 1}
	step(w, 1, Input{Throw: true})
	dodged := false
	for range 90 {
		w.Update(Input{})
		dodged = dodged || e.el.phase == epDodge
	}
	if !dodged {
		t.Fatal("it should step out of the way of the thrown item")
	}
	if e.HP != hp {
		t.Fatalf("a well-timed dodge takes no damage, hp %.1f of %.1f", e.HP, hp)
	}
	if e.el.dodgeCD <= 0 {
		t.Fatal("dodging is on a cooldown")
	}

	// With dodging switched off the same throw lands.
	w, e = eliteArena("gunner", 800, 300)
	cfg := *e.el.cfg
	cfg.CanDodge, cfg.CanBlock = false, false
	e.el.cfg = &cfg
	e.el.dodgeCD = 0
	hp = e.HP
	w.Hero.Facing = Vec3{X: 1}
	step(w, 1, Input{Throw: true})
	step(w, 90, Input{})
	if e.HP >= hp {
		t.Fatal("without a dodge the throw hits")
	}
}

func TestAnEliteCannotDodgeOverAndOver(t *testing.T) {
	withBalance(t, func(b *Balance) { b.Elites.Common.DodgeReactChance = 1 })
	w, e := eliteArena("gunner", 800, 300)
	e.el.dodgeCD = 0
	dodges := 0
	was := false
	for i := range 90 {
		in := Input{}
		if i%6 == 0 {
			in.Throw = true
		}
		w.Update(in)
		now := e.el.phase == epDodge
		if now && !was {
			dodges++
		}
		was = now
	}
	if dodges != 1 {
		t.Fatalf("with a %.1f s cooldown there is one dodge in 1.5 s, got %d", bal.Elites.Common.DodgeCooldown, dodges)
	}
}

func TestElitesAreHeavy(t *testing.T) {
	c := bal.Elites.Common
	w, e := eliteArena("duelist", 500, 400)
	w.hitEnemy(e, 1, Vec3{}, 1.0)
	if math.Abs(e.stun-1.0*c.StunScale) > 0.01 {
		t.Fatalf("stun lasts %.0f%% as long on an elite, got %.2f s", c.StunScale*100, e.stun)
	}

	w, e = eliteArena("duelist", 500, 400)
	w.Hero.Energy = 5
	w.Hero.Pos.X = 400 - 60
	e.Pos.X = 400
	step(w, 1, Input{Momentum: true})
	if want := bal.Powers.Momentum.ThrowSpeed * c.PushScale; math.Abs(e.Vel.X-want) > want*0.12 {
		t.Fatalf("a throw moves an elite %.0f%% as hard: want ~%.0f, got %.0f", c.PushScale*100, want, e.Vel.X)
	}

	pulled := func(e *Enemy) float64 {
		w := emptyArena()
		e.Pos = Vec3{X: 440, Y: 250}
		e.Vel = Vec3{}
		w.Enemies = []*Enemy{e}
		g := openBall(w, 500, 250, false)
		g.Life = 99
		step(w, 8, Input{})
		return e.Vel.X
	}
	reg := newEnemy(Melee, Vec3{}, 1)
	reg.cd = 99
	el := newElite("duelist", Vec3{}, 1)
	el.el.gap = 1e9
	if a, b := pulled(reg), pulled(el); b > a*(c.PushScale+0.2) {
		t.Fatalf("gravity should pull an elite about %.0f%% as hard: %.0f vs %.0f", c.PushScale*100, b, a)
	}
}

func TestGunnerFiresABurstOfBullets(t *testing.T) {
	w, e := eliteArena("gunner", 100, 900)
	w.Hero.invuln = 1e9
	g := e.el.cfg.Gun
	begin(w, e, mvGun)
	seen := map[*Projectile]bool{}
	for range int((g.Windup+float64(g.Burst)*g.Interval)/Dt) + 10 {
		w.Update(Input{})
		for _, p := range w.Projs {
			if p.Kind == ProjBullet {
				seen[p] = true
				if p.Damage != g.Damage {
					t.Fatalf("a gunner's bullet does %.0f, got %.0f", g.Damage, p.Damage)
				}
			}
		}
	}
	if len(seen) != g.Burst {
		t.Fatalf("a burst is %d bullets, got %d", g.Burst, len(seen))
	}
}

func TestADefeatedEliteDropsTheKeyWhereItFell(t *testing.T) {
	w, e := eliteArena("rocketeer", 300, 700)
	e.Pos = Vec3{X: 321, Y: 222}
	w.hitEnemy(e, 1e9, Vec3{}, 0)
	if !e.dead || w.Key == nil {
		t.Fatal("the elite should fall and drop the key")
	}
	if math.Abs(w.Key.Pos.X-321) > 1 || math.Abs(w.Key.Pos.Y-222) > 1 {
		t.Fatalf("the key lies where the elite fell: %+v", w.Key.Pos)
	}
}

func TestOrdinaryEnemiesNeverDropTheKey(t *testing.T) {
	w, e := arena(Melee)
	w.hitEnemy(e, 1e9, Vec3{}, 0)
	if w.Key != nil {
		t.Fatal("only the elite carries the key")
	}
}

func TestAKickGivesNothingForAnUntouchableElite(t *testing.T) {
	w, e := eliteArena("duelist", 500, 400)
	w.Hero.Pos.X = 500 - (e.Radius + w.Hero.Radius + 30)
	w.Hero.Facing = Vec3{X: 1}
	e.el.immune = 1
	energy := w.Hero.Energy
	step(w, 1, Input{Kick: true})
	if e.HP != e.MaxHP || w.Hero.Energy > energy+0.01 {
		t.Fatal("a kick through an elite that is dodging does nothing and earns nothing")
	}
}

// --- item 25: a stronger gravity shift ---------------------------------------

// Before item 25 the field was 170 units across, peaked at 3200 units/s^2,
// capped bodies at 700 units/s and lasted 3.4 s.
func TestGravityIsStrongerThanBefore(t *testing.T) {
	g := bal.Powers.Gravity
	if g.PeakAccel <= 3200 || g.Radius <= 170 || g.MaxSpeed <= 700 || g.Life <= 3.4 {
		t.Fatalf("gravity should beat the old numbers: peak %.0f radius %.0f max %.0f life %.1f", g.PeakAccel, g.Radius, g.MaxSpeed, g.Life)
	}
	// An enemy 110 units out is dragged to the middle faster than the old field managed.
	w := emptyArena()
	e := gravEnemy(w, 500-110, 250)
	e.HP, e.MaxHP = 1e6, 1e6
	gb := openBall(w, 500, 250, false)
	gb.Life = 99
	frames := until(t, w, 120, "the enemy to reach the centre", func() bool { return dist(e.Pos, gb.Pos) < 30 })
	if frames > 22 {
		t.Fatalf("it took %d frames to drag an enemy 110 units, too slow", frames)
	}
}

func TestBlackHoleCrushesWhatSitsAtItsCentre(t *testing.T) {
	w := emptyArena()
	e := gravEnemy(w, 500, 250)
	g := openBall(w, 500, 250, false)
	g.Life = 99
	step(w, 60, Input{})
	if want := bal.Powers.Gravity.CoreDamagePerSec * 0.8; e.HP > 500-want {
		t.Fatalf("an enemy in the core should be crushed: hp %.1f", e.HP)
	}

	w = emptyArena()
	e = gravEnemy(w, 500, 250)
	g = openBall(w, 500, 250, true) // a white hole has no core to crush in
	g.Life = 99
	step(w, 60, Input{})
	if e.HP != 500 {
		t.Fatalf("a white hole does not crush, hp %.1f", e.HP)
	}

	w = emptyArena()
	e = gravEnemy(w, 500+bal.Powers.Gravity.CoreDamageRadius+60, 250)
	e.Vel = Vec3{}
	g = openBall(w, 500, 250, false)
	g.Life = 99
	step(w, 4, Input{})
	if e.HP != 500 {
		t.Fatalf("only the core crushes: hp %.1f", e.HP)
	}
}
