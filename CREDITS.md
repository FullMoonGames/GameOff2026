# Credits

Death & Metal is made by Full Moon Games for GameOff 2026. This file lists everything in the game that
someone else made. The credits roll in the game (main menu, pause menu, and when the hero escapes after the final boss)
shows the same list in short; keep the two in step (`src/credits.go`). The ledger with licence
details and where each pack came from is `art/ASSETS.md`.

## 3D models and animations

All of it is by **Quaternius** (https://quaternius.com), released under **CC0 1.0** (public domain
dedication; no attribution is required, and it is given here with thanks). The models were rendered to
sprites with Blender and some were recoloured for this game. The animations were not edited.

| Pack | Used for |
|---|---|
| [Universal Animation Library](https://quaternius.com/packs/universalanimationlibrary.html) | Every character animation: the hero, the enemies and the guards |
| [Universal Base Characters](https://quaternius.com/packs/universalbasecharacters.html) | The character bodies and faces |
| [Modular Character Outfits - Fantasy](https://quaternius.com/packs/modularcharacteroutfitsfantasy.html) | The hooded outfit the hero and the guards wear |
| [Cyberpunk Game Kit](https://quaternius.com/packs/cyberpunkgamekit.html) | The bomber and beamer drones, and the boss, The Warden |
| [Sci-Fi Essentials Kit](https://quaternius.com/packs/scifiessentialskit.html) | Not used yet |

## Code libraries

| Library | Licence |
|---|---|
| [Ebitengine](https://ebitengine.org) by Hajime Hoshi and contributors, with oto, purego and hideconsole | Apache-2.0 |
| [BurntSushi/toml](https://github.com/BurntSushi/toml) (the TOML authors, Andrew Gallant) | MIT |
| [jfreymuth/pulse](https://github.com/jfreymuth/pulse) (Johann Freymuth) | MIT |
| [golang.org/x/sys](https://pkg.go.dev/golang.org/x/sys), [golang.org/x/sync](https://pkg.go.dev/golang.org/x/sync) and [ebitengine/gomobile](https://github.com/ebitengine/gomobile) (The Go Authors) | BSD-3-Clause |

## Made with

Go, Blender for the sprite renders and Inno Setup (Jordan Russell and contributors) for the installer. Sound effects are generated in code. The room art is drawn
in code. No art in the game was made by an image-generation model.

## Where the credits show in the game

The Credits item of the main menu and of the pause menu, and automatically at the
end of the game (walking out of the boss room), which then returns to the main menu. The text is `creditLines` in `src/credits.go`.

## Adding to this list

Every new third-party asset gets a row in `art/ASSETS.md` first (source, licence text kept next to the
raw files, snapshot date), and then a line here and in `src/credits.go`. Only CC0 and CC-BY assets are
accepted; CC-BY needs the author's name, the title, a link and the licence in this file and in the credits.
