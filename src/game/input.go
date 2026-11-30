package game

// Input is one frame of player intent. Keeping it separate from Ebitengine
// lets the simulation run headless (tests, scripted debug runs).
type Input struct {
	MoveX, MoveY float64 // -1..1, MoveY negative is toward the back wall

	// Held modifiers.
	Modifier bool // aim shifts at enemies instead of the hero
	SurfUp   bool // dimension shift into the ceiling
	SurfDown bool // dimension shift into the floor

	// Edge-triggered actions.
	Kick, Throw               bool
	Dimension, Momentum, Size bool
	Force, Time               bool
	Dash                      bool // a short lunge, for repositioning
	Restart                   bool
}

// withEdges returns a with every edge-triggered action of b also set. Used to
// keep presses that land during a hit-stop freeze instead of dropping them.
func (a Input) withEdges(b Input) Input {
	a.Kick = a.Kick || b.Kick
	a.Throw = a.Throw || b.Throw
	a.Dimension = a.Dimension || b.Dimension
	a.Momentum = a.Momentum || b.Momentum
	a.Size = a.Size || b.Size
	a.Force = a.Force || b.Force
	a.Time = a.Time || b.Time
	a.Dash = a.Dash || b.Dash
	a.Restart = a.Restart || b.Restart
	return a
}
