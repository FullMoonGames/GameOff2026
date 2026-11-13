package game

// Sound identifies a sound effect. The simulation only raises events; the
// app decides how (or whether) to play them, so tests stay headless.
type Sound int

const (
	SndKick Sound = iota
	SndFinisher
	SndHit
	SndThrow
	SndShoot
	SndPhaseIn
	SndPhaseOut
	SndEject
	SndSlam
	SndMomentum
	SndSize
	SndForce
	SndTime
	SndHurt
	SndKill
	SndDodge
	SndBlock
	SndTell
	SndKey
	SndDash
	SndDoor
	SndUIMove
	SndUISelect
	SndUIBack
	SoundCount
)

func (w *World) sound(s Sound) {
	if w.OnSound != nil {
		w.OnSound(s)
	}
}
