package main

import (
	"encoding/json"
	"strings"

	e "github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/FullMoonGames/GameOff2026/game"
)

// Action is something the player can rebind.
type Action int

const (
	ActLeft Action = iota
	ActRight
	ActUp
	ActDown
	ActKick
	ActThrow
	ActDimension
	ActMomentum
	ActSize
	ActForce
	ActTime
	ActDash
	ActModifier
	ActCeiling
	ActFloor
	ActPause
	actCount
)

var actionNames = [actCount]string{
	ActLeft:      "Move left",
	ActRight:     "Move right",
	ActUp:        "Move up / back",
	ActDown:      "Move down / forward",
	ActKick:      "Kick",
	ActThrow:     "Throw",
	ActDimension: "Dimension shift",
	ActMomentum:  "Momentum shift",
	ActSize:      "Size shift",
	ActForce:     "Gravity shift",
	ActTime:      "Time shift",
	ActDash:      "Dash (lunge)",
	ActModifier:  "Shift the space ahead (hold)",
	ActCeiling:   "Dimension: ceiling (hold)",
	ActFloor:     "Dimension: floor (hold)",
	ActPause:     "Pause",
}

const (
	slotCount = 2
	keyNone   = e.Key(-1)
)

// Bindings maps each action to up to two keys. Unbound slots hold keyNone.
type Bindings [actCount][slotCount]e.Key

func defaultBindings() Bindings {
	b := Bindings{}
	for a := range b {
		b[a] = [slotCount]e.Key{keyNone, keyNone}
	}
	b[ActLeft] = [2]e.Key{e.KeyA, e.KeyArrowLeft}
	b[ActRight] = [2]e.Key{e.KeyD, e.KeyArrowRight}
	b[ActUp] = [2]e.Key{e.KeyW, e.KeyArrowUp}
	b[ActDown] = [2]e.Key{e.KeyS, e.KeyArrowDown}
	b[ActKick] = [2]e.Key{e.KeyJ, e.KeyZ}
	b[ActThrow] = [2]e.Key{e.KeyK, e.KeyX}
	b[ActDimension] = [2]e.Key{e.KeySpace, e.Key1}
	b[ActMomentum] = [2]e.Key{e.Key2, keyNone}
	b[ActSize] = [2]e.Key{e.Key3, keyNone}
	b[ActForce] = [2]e.Key{e.Key4, keyNone}
	b[ActTime] = [2]e.Key{e.Key5, e.KeyR}
	b[ActDash] = [2]e.Key{e.KeyC, e.KeyControlLeft}
	b[ActModifier] = [2]e.Key{e.KeyShiftLeft, e.KeyShiftRight}
	b[ActCeiling] = [2]e.Key{e.KeyQ, keyNone}
	b[ActFloor] = [2]e.Key{e.KeyE, keyNone}
	b[ActPause] = [2]e.Key{e.KeyEscape, e.KeyP}
	return b
}

func (b *Bindings) held(a Action) bool {
	for _, k := range b[a] {
		if k != keyNone && e.IsKeyPressed(k) {
			return true
		}
	}
	return false
}

func (b *Bindings) pressed(a Action) bool {
	for _, k := range b[a] {
		if k != keyNone && inpututil.IsKeyJustPressed(k) {
			return true
		}
	}
	return false
}

// set binds key to a slot and unbinds it everywhere else, so one key never
// triggers two actions.
func (b *Bindings) set(a Action, slot int, key e.Key) {
	for oa := range b {
		for os := range b[oa] {
			if b[oa][os] == key {
				b[oa][os] = keyNone
			}
		}
	}
	b[a][slot] = key
}

func keyLabel(k e.Key) string {
	if k == keyNone {
		return "-"
	}
	s := k.String()
	s = strings.TrimPrefix(s, "Digit")
	s = strings.TrimPrefix(s, "Arrow")
	if s == "Escape" {
		s = "Esc"
	}
	return s
}

func (b *Bindings) readInput() game.Input {
	var in game.Input
	if b.held(ActLeft) {
		in.MoveX--
	}
	if b.held(ActRight) {
		in.MoveX++
	}
	if b.held(ActUp) {
		in.MoveY--
	}
	if b.held(ActDown) {
		in.MoveY++
	}
	in.Modifier = b.held(ActModifier)
	in.SurfUp = b.held(ActCeiling)
	in.SurfDown = b.held(ActFloor)
	in.Kick = b.pressed(ActKick)
	in.Throw = b.pressed(ActThrow)
	in.Dimension = b.pressed(ActDimension)
	in.Momentum = b.pressed(ActMomentum)
	in.Size = b.pressed(ActSize)
	in.Force = b.pressed(ActForce)
	in.Time = b.pressed(ActTime)
	in.Dash = b.pressed(ActDash)
	in.Restart = inpututil.IsKeyJustPressed(e.KeyEnter)
	return in
}

// actionIDs are the stable names bindings are saved under, so reordering the
// Action constants never scrambles a player's saved keys.
var actionIDs = [actCount]string{
	ActLeft: "left", ActRight: "right", ActUp: "up", ActDown: "down",
	ActKick: "kick", ActThrow: "throw", ActDimension: "dimension",
	ActMomentum: "momentum", ActSize: "size", ActForce: "force", ActTime: "time", ActDash: "dash",
	ActModifier: "modifier", ActCeiling: "ceiling", ActFloor: "floor", ActPause: "pause",
}

// MarshalJSON saves bindings as {"kick": ["J", "Z"], ...}; "" is an unbound slot.
func (b Bindings) MarshalJSON() ([]byte, error) {
	m := make(map[string][slotCount]string, actCount)
	for a := range b {
		var names [slotCount]string
		for i, k := range b[a] {
			if k != keyNone {
				names[i] = k.String()
			}
		}
		m[actionIDs[a]] = names
	}
	return json.Marshal(m)
}

// UnmarshalJSON starts from the defaults and applies each valid saved entry.
// An unknown action or unrecognised key name is skipped on its own, so one bad
// entry never throws away the rest of a player's bindings.
func (b *Bindings) UnmarshalJSON(data []byte) error {
	var m map[string][slotCount]string
	if err := json.Unmarshal(data, &m); err != nil {
		return err
	}
	*b = defaultBindings()
	for a := range b {
		names, ok := m[actionIDs[a]]
		if !ok {
			continue
		}
		for i, name := range names {
			if name == "" {
				b[a][i] = keyNone
				continue
			}
			var k e.Key
			if k.UnmarshalText([]byte(name)) == nil {
				b[a][i] = k
			}
		}
	}
	return nil
}
