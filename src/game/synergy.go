package game

import "fmt"

// The powers feed each other. A direct hit from the hero (a kick, a thrown item or
// the chain strike out of a surface) does more to an enemy that another power has
// already got hold of:
//
//   - bound by tissue (Size),
//   - caught in a gravity field,
//   - sent flying by Momentum or a gravity boost,
//
// and for a few seconds after leaving a dimension shift every kick and throw is
// charged. The multipliers stack, up to a cap, and are in balance.toml.

// synergy is the damage multiplier for a direct hit on e from what is already
// affecting it.
func (w *World) synergy(e *Enemy) float64 {
	s := bal.Synergy
	m := 1.0
	if e.bound > 0 {
		m *= s.BoundMult
	}
	if e.pulled > 0 {
		m *= s.CaughtMult
	}
	if e.thrown {
		m *= s.ThrownMult
	}
	return min(m, s.MaxMult)
}

// heroHit is a hit by the hero himself: hitEnemy with the synergy multipliers.
func (w *World) heroHit(e *Enemy, dmg float64, knock Vec3, stun float64) {
	if e.dead || e.inWall() {
		return
	}
	m := w.synergy(e)
	if w.Hero.ChargeT > 0 {
		m *= bal.Powers.Dimension.ChargeMult
	}
	if m > 1.05 && !e.untouchable() {
		w.floatText(e.Pos.Add(Vec3{0, 0, e.Height + 54}), fmt.Sprintf("x%.1f", m), colMauve)
	}
	w.hitEnemy(e, dmg*m, knock, stun)
}
