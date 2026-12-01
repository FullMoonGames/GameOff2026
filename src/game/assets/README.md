# Embedded game assets

`hero/` holds the hero's sprite frames (the hooded outfit in black) and `foe/` the enemies' (the same model in red),
packed from the rendered clips with `go run ./cmd/packhero` and `go run ./cmd/packhero -foe` (run from `src/`).
The game embeds both folders; if a `manifest.json` is missing it draws its procedural figures instead.
Which clips are packed is the `clips` and `foeClips` lists in `src/cmd/packhero/main.go`; which clip plays for
which state is `heroAnim` in `src/game/sprites.go` and `src/game/foes.go`.

`hero/` and `foe/` are renders of `art/source/blackclothed.glb` (D-062): the hooded outfit, black with a cyan outline for the
hero and red with a warm outline for the enemies, by `art/scripts/render_costumes.sh`.

`drone/` holds the bomber and beamer drones (`Bomber_Idle`, `Beamer_Attack`...), rendered by
`art/scripts/render_drone.py` and packed with `go run ./cmd/packhero -drone` (D-057).

`boss/` holds the boss (`Idle_Sword`, `Sword_Slash`...), rendered by `art/scripts/render_boss.py` and packed with
`go run ./cmd/packhero -boss` (D-060).

The hero and enemy frames are renders of CC0 Quaternius models (Universal Base Characters, Modular Character Outfits
with the Universal Animation Library clips inside; see `art/ASSETS.md` and `art/ANIMATION.md`); the drones and the
boss are from the CC0 Quaternius Cyberpunk Game Kit. To load other folders without rebuilding, set
`GAMEOFF_SPRITES=path` to a folder holding `hero/`, `foe/`, `drone/` and `boss/`. Credits: `CREDITS.md`.
