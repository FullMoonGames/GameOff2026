# Embedded game assets

`hero/` holds the hero's sprite frames (the white model) and `foe/` the enemies' (the same model in red),
packed from the rendered clips with `go run ./cmd/packhero` and `go run ./cmd/packhero -foe` (run from `src/`).
The game embeds both folders; if a `manifest.json` is missing it draws its procedural figures instead.
Which clips are packed is the `clips` and `foeClips` lists in `src/cmd/packhero/main.go`; which clip plays for
which state is `heroAnim` in `src/game/sprites.go` and `src/game/foes.go`.

The frames are renders of the CC0 Quaternius Universal Base Characters and Universal Animation Library
(see `art/ASSETS.md` and `art/ANIMATION.md`), recoloured by `art/scripts/recolor` (D-053). To load other
folders without rebuilding, set `GAMEOFF_SPRITES=path` to a folder holding `hero/` and `foe/`.
