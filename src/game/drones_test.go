package game

import "testing"

// Every clip a drone can ask for must exist in the packed drone sprites.
func TestEveryDroneClipIsPacked(t *testing.T) {
	sub := spriteFS("drone")
	if sub == nil {
		t.Skip("no packed drone sprites (run go run ./cmd/packhero -drone)")
	}
	s := loadSprites(sub)
	if s == nil {
		t.Fatal("manifest present but unreadable")
	}
	for _, k := range []EnemyKind{Bomber, Beamer} {
		e := newEnemy(k, Vec3{500, 200, 0}, 1)
		for _, c := range []string{"Idle", "Walk", "Attack", "Shoot"} {
			if s.clips[e.dronePrefix()+c] == nil {
				t.Errorf("clip %q is not packed", e.dronePrefix()+c)
			}
		}
	}
}

func TestDroneClipFollowsItsState(t *testing.T) {
	sub := spriteFS("drone")
	if sub == nil {
		t.Skip("no packed drone sprites")
	}
	s := loadSprites(sub)
	b := newEnemy(Bomber, Vec3{500, 200, 0}, 1)
	if clip, _ := b.dronePlaying(s, 0); clip != "Bomber_Idle" {
		t.Errorf("a still bomber plays %q, want Bomber_Idle", clip)
	}
	b.Vel = Vec3{X: 100}
	if clip, _ := b.dronePlaying(s, 0); clip != "Bomber_Walk" {
		t.Errorf("a moving bomber plays %q, want Bomber_Walk", clip)
	}
	b.Vel = Vec3{}
	b.state, b.timer = stWindup, bal.Enemies.Bomber.Windup/2
	if clip, tm := b.dronePlaying(s, 0); clip != "Bomber_Attack" || tm <= 0 {
		t.Errorf("a winding-up bomber plays %q at %.2f, want Bomber_Attack past its start", clip, tm)
	}
	g := newEnemy(Beamer, Vec3{500, 200, 0}, 1)
	g.state, g.timer = stStrike, bal.Enemies.Beamer.BeamTime/2
	if clip, _ := g.dronePlaying(s, 0); clip != "Beamer_Shoot" {
		t.Errorf("a firing beamer plays %q, want Beamer_Shoot", clip)
	}
	g.state, g.stun = stChase, 1
	if clip, _ := g.dronePlaying(s, 0); clip != "Beamer_Idle" {
		t.Errorf("a stunned beamer plays %q, want Beamer_Idle", clip)
	}
}

func TestDronesHoverAboveTheirFeet(t *testing.T) {
	for _, k := range []EnemyKind{Bomber, Beamer} {
		e := newEnemy(k, Vec3{500, 200, 0}, 1)
		for clock := 0.0; clock < 6; clock += 0.1 {
			z := e.hoverZ(clock)
			if z < e.Height*0.25 || z > e.Height*0.6 {
				t.Fatalf("kind %v hover %.1f is outside the body (height %.0f)", k, z, e.Height)
			}
		}
	}
}

func TestRoomThemesCycleAndNeverPanic(t *testing.T) {
	for room := -2; room < 20; room++ {
		th := themeFor(room)
		if th.a.A == 0 || th.b.A == 0 || th.c.A == 0 {
			t.Fatalf("room %d has a transparent theme colour", room)
		}
	}
	if themeFor(1) == themeFor(2) {
		t.Error("rooms 1 and 2 share a theme")
	}
	if themeFor(1) != themeFor(1+len(roomThemes)) {
		t.Error("themes do not cycle")
	}
}

func TestHash01StaysInRange(t *testing.T) {
	for a := range 50 {
		for b := range 50 {
			if h := hash01(a, b); h < 0 || h >= 1 {
				t.Fatalf("hash01(%d,%d) = %v", a, b, h)
			}
		}
	}
}
