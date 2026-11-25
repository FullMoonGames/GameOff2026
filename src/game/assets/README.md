# Embedded game assets

`hero/` holds the hero's sprite frames (the white model) and `foe/` the enemies' (the same model in red),
packed from the rendered clips with `go run ./cmd/packhero` and `go run ./cmd/packhero -foe` (run from `src/`).
The game embeds both folders; if a `manifest.json` is missing it draws its procedural figures instead.
Which clips are packed is the `clips` and `foeClips` lists in `src/cmd/packhero/main.go`; which clip plays for
which state is `heroAnim` in `src/game/sprites.go` and `src/game/foes.go`.

`drone/` holds the bomber and beamer drones (`Bomber_Idle`, `Beamer_Attack`...), rendered by
`art/scripts/render_drone.py` and packed with `go run ./cmd/packhero -drone` (D-057).

The hero and enemy frames are renders of the CC0 Quaternius Universal Base Characters and Universal Animation
Library (see `art/ASSETS.md` and `art/ANIMATION.md`), recoloured by `art/scripts/recolor` (D-053); the drones are
from the CC0 Quaternius Cyberpunk Game Kit. To load other folders without rebuilding, set `GAMEOFF_SPRITES=path`
to a folder holding `hero/`, `foe/` and `drone/`.
