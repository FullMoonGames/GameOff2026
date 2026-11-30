package game

import "math"

// A room is locked until its enemies are defeated, and one of them, an elite,
// holds the key to the next room. Beating the elite makes it drop the key; once
// the key is in hand and nothing is left alive, the door in the back wall opens
// and walking into it leads to the next room.

// Key is the pickup an elite drops when it falls.
type Key struct {
	Pos Vec3
	Age float64
}

// DoorX is where the exit is along the back wall.
func DoorX() float64 { return RoomW * bal.Rooms.DoorXFraction }

// DoorOpen reports whether the exit can be used: every enemy is defeated and the
// hero holds the key.
func (w *World) DoorOpen() bool { return w.HasKey && len(w.Enemies) == 0 }

// Objective is the short instruction shown in the HUD.
func (w *World) Objective() string {
	switch {
	case w.DoorOpen():
		return "Go through the door"
	case w.Key != nil:
		return "Pick up the key"
	case w.HasKey:
		return "Defeat the remaining enemies"
	}
	for _, e := range w.Enemies {
		if e.el != nil && e.el.hasKey {
			return "Defeat the elite: it holds the key"
		}
	}
	return "Defeat the enemies"
}

// Elite returns the elite that holds this room's key, or nil.
func (w *World) Elite() *Enemy {
	for _, e := range w.Enemies {
		if e.el != nil && !e.dead {
			return e
		}
	}
	return nil
}

// dropKey leaves the key where the elite fell.
func (w *World) dropKey(at Vec3) {
	w.Key = &Key{Pos: Vec3{at.X, at.Y, 0}}
	w.ring(Vec3{at.X, at.Y, 6}, 16, colYellow, 260, 3)
	w.floatText(at.Add(Vec3{0, 0, 90}), "KEY DROPPED", colYellow)
	w.sound(SndKey)
}

// updateRoom runs the key and the door.
func (w *World) updateRoom() {
	h, r := w.Hero, bal.Rooms
	if k := w.Key; k != nil {
		k.Age += Dt
		to := h.Pos.Sub(k.Pos)
		d := to.FlatLen()
		if d < r.KeyMagnetRadius && d > 0 && !h.Phased {
			k.Pos = k.Pos.Add(to.FlatNorm().Scale(min(d, r.KeyMagnetSpeed*Dt)))
		}
		if d <= r.KeyPickupRadius+h.Radius && !h.Phased {
			w.HasKey, w.Key = true, nil
			w.floatText(h.Pos.Add(Vec3{0, 0, 100}), "GOT THE KEY", colYellow)
			w.ring(h.Center(), 14, colYellow, 240, 3)
			w.sound(SndKey)
		}
	}
	open := w.DoorOpen()
	if open && !w.doorShown {
		w.doorShown = true
		w.banner("DOOR UNLOCKED", 1.6)
		w.ring(Vec3{DoorX(), 10, 70}, 20, colGreen, 300, 3)
		w.sound(SndDoor)
	}
	if open && !h.Phased && h.Pos.Y <= r.DoorDepth && math.Abs(h.Pos.X-DoorX()) <= r.DoorHalfWidth {
		w.enterNextRoom()
	}
}

// enterNextRoom takes the hero through the door: a little health and energy
// back, a new room, and a moment of grace at its entrance.
func (w *World) enterNextRoom() {
	h, r := w.Hero, bal.Rooms
	h.HP = min(bal.Hero.MaxHP, h.HP+r.ClearHealHP)
	h.Energy = min(bal.Hero.MaxEnergy, h.Energy+r.ClearEnergy)
	h.Pos = Vec3{DoorX(), RoomD - 70, 0}
	h.Vel, h.ghost, h.Facing = Vec3{}, h.Pos, Vec3{Y: -1}
	w.startRoom(w.Room + 1)
	h.invuln = max(h.invuln, r.ArrivalInvulnerability)
	w.flashWith(0.25, colWhite.R, colWhite.G, colWhite.B)
	w.sound(SndDoor)
}

// SwapElite replaces this room's elite with another kind (a developer hook for
// trying each elite without playing up to its room). It reports whether it did.
func (w *World) SwapElite(key string) bool {
	if bal.Elite(key) == nil {
		return false
	}
	old := w.Elite()
	if old == nil {
		return false
	}
	ne := newElite(key, old.Pos, 1+bal.Rooms.HPScalePerRoom*float64(w.Room-1))
	for i, e := range w.Enemies {
		if e == old {
			w.Enemies[i] = ne
		}
	}
	return true
}

// Slay kills every ordinary enemy, and the elite too when withElite is set (a
// developer hook; the elite still drops its key).
func (w *World) Slay(withElite bool) {
	for _, e := range w.Enemies {
		if e.el == nil || withElite {
			w.hitEnemy(e, 1e9, Vec3{}, 0)
		}
	}
}

// Teleport puts the hero at a spot on the floor (a developer hook).
func (w *World) Teleport(x, y float64) {
	h := w.Hero
	h.Pos = Vec3{x, y, 0}
	h.ghost = h.Pos
}

// SetRegulars replaces the room's ordinary enemies with these kinds ("melee",
// "ranged", "bomber", "beamer"), spread across the back of the room (a developer
// hook for trying each enemy without playing up to its room). It reports whether
// every name was understood.
func (w *World) SetRegulars(kinds []string) bool {
	keep := w.Enemies[:0]
	for _, e := range w.Enemies {
		if e.el != nil {
			keep = append(keep, e)
		}
	}
	w.Enemies = keep
	ok := true
	k := map[string]EnemyKind{"melee": Melee, "ranged": Ranged, "bomber": Bomber, "beamer": Beamer}
	hp := 1 + bal.Rooms.HPScalePerRoom*float64(w.Room-1)
	for i, name := range kinds {
		kind, found := k[name]
		if !found {
			ok = false
			continue
		}
		at := Vec3{RoomW * (float64(i) + 1) / float64(len(kinds)+1), 120 + 60*float64(i%2), 0}
		w.Enemies = append(w.Enemies, newEnemy(kind, at, hp))
	}
	return ok
}
