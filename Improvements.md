> **STATUS: IMPLEMENTED** (all 6 items) on branch `feature/improvements-pass-1`.
> Details, assumptions and test notes are in [Improvements_results.md](Improvements_results.md).
> _Watermark: reviewed and implemented by Claude Code (Claude Sonnet 5.5), 2026-11-04._

---

1. Currently we are only entering one wall when we are dodging. That should not be the case. We should be able to enter any wall - Even ceiling and floor based on the direction or key combination (Q/W/E/A/S/D + dodge button).
2. When dodging into the walls, we arestill able to move forward and backward. That should not happen. We are in 2d so we can only move in that surface.
3. Abilities should not be only to be used on player. Dodge can be used on enemies if I hold a modifier button - Shifft for example. In that case, the enemies are sucked into walls and ejected with high speed. Colliding with them deals damage, and gives multiple aura points even.
4. We need to increase the pace of combat - It should be fast enough to create excitement. No need for light based telegraphs and such. Just animate the hand/leg movements, bullets, etc.
5. We need pause button, main menu as well - Start a new game, continue existing game, settings (key bindings), sound, etc.
6. The dodge is always of fixed time - 1 second or 0.5 seconds after which the character automatically pops out of the 2d surface.

---
_Implemented with Claude Code (Claude Sonnet 5.5) on 2026-11-04. See [Improvements_results.md](Improvements_results.md)._
