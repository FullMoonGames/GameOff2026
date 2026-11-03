package game

// Input is one frame of player intent. Keeping it separate from Ebitengine
// lets the simulation run headless (tests, scripted debug runs).
type Input struct {
	MoveX, MoveY float64 // -1..1, MoveY negative is toward the back wall

	// Edge-triggered actions.
	Kick, Throw               bool
	Dimension, Momentum, Size bool
	Force, Time               bool
	Restart                   bool
}
