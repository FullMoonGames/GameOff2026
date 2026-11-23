package game

import (
	"math"
	"testing"
)

func TestSpriteDirPicksTheRenderedDirectionAndMirrors(t *testing.T) {
	cases := []struct {
		f    Vec3
		dir  int
		flip bool
	}{
		{Vec3{Y: 1}, 0, false},        // toward the camera: S
		{Vec3{X: 1, Y: 1}, 1, false},  // SE
		{Vec3{X: 1}, 2, false},        // E
		{Vec3{X: 1, Y: -1}, 3, false}, // NE
		{Vec3{Y: -1}, 4, false},       // N (away)
		{Vec3{X: -1, Y: 1}, 1, true},  // SW is SE mirrored
		{Vec3{X: -1}, 2, true},        // W is E mirrored
		{Vec3{X: -1, Y: -1}, 3, true}, // NW is NE mirrored
		{Vec3{}, 0, false},            // no facing: toward the camera
	}
	for _, c := range cases {
		dir, flip := spriteDir(c.f)
		if dir != c.dir || flip != c.flip {
			t.Errorf("spriteDir(%v) = %d,%v, want %d,%v", c.f, dir, flip, c.dir, c.flip)
		}
	}
}

// Every clip the game names must exist in the packed sprites, if there are any.
func TestEveryClipInTheAnimTableIsPacked(t *testing.T) {
	sub := spriteFS("hero")
	if sub == nil {
		t.Skip("no packed sprites (run go run ./cmd/packhero)")
	}
	s := loadSprites(sub)
	if s == nil {
		t.Fatal("manifest present but unreadable")
	}
	names := []string{heroAnim.Idle, heroAnim.Walk, heroAnim.Blitz}
	for _, sp := range heroAnim.Actions {
		names = append(names, sp.clip)
	}
	for _, n := range names {
		if s.clips[n] == nil {
			t.Errorf("clip %q is used by the game but not packed", n)
		}
	}
	if c := s.clips[heroAnim.Blitz]; c != nil && (c.contact <= 0 || c.contact >= c.n) {
		t.Errorf("punch contact frame %d is not inside the clip (%d frames)", c.contact, c.n)
	}
}

func TestEveryEnemyClipIsPacked(t *testing.T) {
	sub := spriteFS("foe")
	if sub == nil {
		t.Skip("no packed enemy sprites (run go run ./cmd/packhero -foe)")
	}
	s := loadSprites(sub)
	if s == nil {
		t.Fatal("manifest present but unreadable")
	}
	for _, n := range []string{foeIdle, foeWalk, foeRun, foeHit, foeGunIdle, foeGunShot, foeCast, foeCastHold, foePunch, foeSlash} {
		if s.clips[n] == nil {
			t.Errorf("clip %q is used for enemies but not packed", n)
		}
	}
}

// The ultimate: a slow wind-up, a fast snap, the blow lands once, and the damage
// still waits for time to resume.
func TestBlitzPunchLandsOnce(t *testing.T) {
	if w := blitzWindup(); w < 0.6 {
		t.Errorf("the wind-up is %.2fs: too short to read as slow", w)
	}
	if p := blitzPunchProgress(bal.Powers.Time.AppearTime + blitzWindup()*0.5); p <= 0 || p >= 0.4 {
		t.Errorf("halfway through the wind-up the punch is %.2f of the way, want it still gathering", p)
	}
	if blitzPunchProgress(blitzImpactAt()) < 0.999 {
		t.Error("the punch must reach contact at the impact time")
	}
	w, es := blitzArena(2)
	step(w, 1, Input{Time: true})
	b := w.Blitz
	if b == nil {
		t.Fatal("no 4D shift")
	}
	hp := es[0].HP
	struck := -1.0
	for w.Blitz == b && b.age < bal.Powers.Time.Duration-3*Dt {
		was := b.struck
		step(w, 1, Input{})
		if !was && b.struck {
			struck = b.age
		}
	}
	if struck < blitzImpactAt()-Dt {
		t.Errorf("punch landed at %.2fs, before its impact time %.2fs", struck, blitzImpactAt())
	}
	if !b.struck {
		t.Error("the punch never landed")
	}
	if es[0].HP != hp {
		t.Error("damage must wait for time to resume")
	}
	if math.IsNaN(blitzContactTime()) || blitzContactTime() <= 0 {
		t.Error("bad contact time")
	}
}

// A melee enemy runs from far away and only walks while it waits its turn up close.
func TestMeleePaceWalksUpCloseAndRunsFar(t *testing.T) {
	speed := func(dist float64, ready bool) float64 {
		w := NewWorld()
		w.Enemies = nil
		w.Hero.Pos = Vec3{X: 100, Y: 200}
		e := newEnemy(Melee, Vec3{X: 100 + dist, Y: 200}, 1)
		e.cd = 5
		if ready {
			e.cd = 0
		}
		e.want = Vec3{}
		e.meleeAI(w, Dt)
		return e.want.FlatLen()
	}
	run := bal.Enemies.Melee.MoveSpeed
	if v := speed(bal.Enemies.Common.RunDistance+100, false); math.Abs(v-run) > 0.01 {
		t.Errorf("far away it moves at %.0f, want the full %.0f", v, run)
	}
	if v := speed(120, false); math.Abs(v-run*bal.Enemies.Common.WalkMult) > 0.01 {
		t.Errorf("up close and waiting it moves at %.0f, want a walk", v)
	}
	if v := speed(120, true); math.Abs(v-run) > 0.01 {
		t.Errorf("ready to attack it moves at %.0f, want a run", v)
	}
}

func TestGaitPicksWalkOrRunBySpeed(t *testing.T) {
	e := &Enemy{Kind: Melee}
	for _, c := range []struct {
		v    float64
		clip string
	}{{0, foeIdle}, {60, foeWalk}, {110, foeWalk}, {175, foeRun}} {
		e.Vel = Vec3{X: c.v}
		if got := e.moveClip(false); got != c.clip {
			t.Errorf("speed %.0f plays %s, want %s", c.v, got, c.clip)
		}
	}
}
