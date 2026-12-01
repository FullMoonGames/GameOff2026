# Developing Death & Metal

This page is for people who work on the game. If you only want to play it, the [README](README.md) is all you need: players install the game with a setup file and never touch a terminal.

## What you need

| To... | You need |
|---|---|
| Run or test the game from source | [Go](https://go.dev/dl/) 1.27 or newer. [Ebitengine](https://ebitengine.org/) needs no other system packages on Windows or macOS; on Linux see its [install docs](https://ebitengine.org/en/documents/install.html) |
| Build the Windows release and installer | Go, and [Inno Setup 6](https://jrsoftware.org/isinfo.php) (`winget install JRSoftware.InnoSetup --source winget --scope user`) |
| Re-render the character or drone sprites | Blender 5.3 and the raw asset packs in `art/source/` (see [art/ASSETS.md](art/ASSETS.md)). Not needed for anything else: the packed sprites are in `src/game/assets/` |

On Windows, if `go` is not recognised, add `%LOCALAPPDATA%\Programs\Go\bin` to your PATH and restart your terminal (and VS Code, which only reads PATH at startup).

## Run and test

```
cd src
go run .
go test ./...
```

The tests run headless (no window needed). Input is a plain struct and sound is an event callback, so the simulation never touches Ebitengine.

## Building the release

One command builds, checks and packs everything (Windows):

```
powershell -ExecutionPolicy Bypass -File scripts\package.ps1 -Version 0.1.0
```

It runs the tests, builds `DeathAndMetal.exe`, checks it, and writes this into `dist\` (which is git-ignored):

| File | What it is |
|---|---|
| `DeathAndMetal-Setup-0.1.0.exe` | **The installer players run.** A wizard (install folder, optional desktop shortcut, "launch the game" at the end) that installs `DeathAndMetal.exe`, a Start Menu shortcut, an entry in Windows' installed apps and an uninstaller. Per-user by default (`%LOCALAPPDATA%\Programs\DeathAndMetal`, no administrator needed); "for all users" is offered in the first dialog |
| `DeathAndMetal-0.1.0-windows-amd64.zip` | The portable version: unzip and double-click `DeathAndMetal.exe` |
| `DeathAndMetal-0.1.0-windows-amd64\` | What is inside both: `DeathAndMetal.exe`, `README.txt` (the player's instructions, from `scripts/PLAYER_README.txt`) and `CREDITS.md` |
| `DeathAndMetal-0.1.0-windows-amd64.sha256` | SHA-256 checksums of the three files above |

`-SkipTests` and `-NoInstaller` skip those steps.

How the pieces fit:

- **`DeathAndMetal.exe` is one self-contained file** (about 55 MB). The sprites and the balance file are embedded in it, it opens no console window, and it has its own icon and version information. `src/cmd/checkexe` (run by the script) fails the build if it links to any DLL that does not ship with Windows.
- **The installer** is `installer/deathandmetal.iss` (Inno Setup). Its application id must never change: it is how Windows knows a newer setup is an upgrade of the same game.
- **The icon and version resource** come from `src/winres/winres.json`. The generated `src/rsrc_windows_amd64.syso` is committed, so a plain `go build` has them; the script regenerates it if the [go-winres](https://github.com/tc-hib/go-winres) tool is installed. The icon itself is drawn from the hero's sprite by `go run ./cmd/mkicon` (which also writes `installer/icon.ico`).
- **Not signed.** Neither the installer nor the game is code-signed, so Windows SmartScreen may say "unknown publisher" until a certificate is bought. The player README tells people what to click.
- **Windows 64-bit only.** There is no macOS or Linux package: those need their own graphics libraries and toolchain. (A macOS installer would be a `.pkg`, and has to be built on a Mac; the Windows equivalent is the setup `.exe` above.)
- **Publishing** is manual: upload `DeathAndMetal-Setup-<version>.exe` (and the `.zip`) to a GitHub release, with the checksums.

See D-065 and D-066 in [art/DECISIONS.md](art/DECISIONS.md) for the reasoning.

## Code layout

| Path | Contents |
|---|---|
| `src/main.go` | Window setup, icon and entry point |
| `src/app.go`, `menu.go`, `bindmenu.go` | Scenes (menu, play, pause, settings, credits), menu widgets, key-binding editor |
| `src/credits.go` | The rolling credits screen (menus and the end of the game) |
| `src/bindings.go`, `storage.go` | Rebindable keys, settings and save files |
| `src/audio.go` | Synthesised sound effects and playback |
| `src/debug.go` | Env-driven debug hooks (see below) |
| `src/entity/` | `Vec3` and the base `Entity` |
| `src/game/world.go` | Simulation state, rooms, checkpoints, damage and energy rules |
| `src/game/surface.go` | The six surfaces: snapping, in-plane movement, surface choice |
| `src/game/hero.go`, `enemy.go`, `projectile.go` | Actors. Enemy momentum and the shift entry/exit rules live in `enemy.go` and `projectile.go` |
| `src/game/powers.go` | Momentum, Size and the 4D shift, and the shield |
| `src/game/gravity.go` | The gravity shift: the ball, the black and white hole field, and the Momentum boost |
| `src/game/elite.go`, `room.go` | The elites (moves, dodge, block, key) and the locked room, key and door |
| `src/game/boss.go`, `boss_render.go` | The boss: his plans, gap close, holes, shove, nullify pulse and ultimate, and how they are drawn |
| `src/game/hazard.go` | The bomber and the beamer: bomb throwing, the laser path (bent by gravity, stopped by the coin) and its damage |
| `src/game/balance.go`, `balance.toml` | The balance file and its loader and validation (see Balance) |
| `src/game/sprites.go`, `foes.go`, `drones.go` | Sprite loading and which clip plays for which state: the hero, the enemies, the drones |
| `src/game/render.go`, `render_elite.go`, `render_hazard.go`, `render_room.go`, `hud.go`, `hud_room.go`, `fx.go` | Projection and drawing, elites, the room's windows and lighting, the HUD, particles |
| `src/game/assets/` | The packed sprites embedded in the game (`hero/`, `foe/`, `drone/`, `boss/`) |
| `src/cmd/` | `packhero` (packs rendered sprites), `animcat` (animation viewer), `checkexe`, `mkicon` |
| `scripts/`, `installer/` | `package.ps1`, the player's README text, the installer script and icon |
| `src/game/*_test.go`, `src/app_test.go` | Headless tests for the mechanics, bindings, saves, credits and sounds |

## Debug hooks

All inert unless the env var is set. They let a run be scripted and screenshotted without a human at the keyboard. Debug runs use default settings, are silent, and never read or write your settings or save. They are still read by release builds, which is harmless.

```
GAMEOFF_SCRIPT="30:mom;60-90:left;100:dim"   # frame[-frame]:action
GAMEOFF_SHOT="120:out.png;200:out2.png"      # frame:path, exits after the last
GAMEOFF_MENU=1                               # start at the main menu instead of a run
GAMEOFF_ROOM=3                               # start the run at room 3 (the boss is room 6)
GAMEOFF_ELITE=rocketeer                      # swap the room's elite (duelist, rocketeer, gunner, boss)
GAMEOFF_ENEMIES=bomber,beamer                # replace the ordinary enemies (melee, ranged, bomber, beamer)
GAMEOFF_BOSSMOVE=hole                        # make the boss start a move now: blade, gunrush, gap, hole,
                                             #   whitehole, push, pull, nullify, ult (with GAMEOFF_ELITE=boss)
GAMEOFF_BALANCE=balance.toml                 # load a balance file instead of the built-in one
GAMEOFF_SPRITES=path                         # load sprites from a folder holding hero/ foe/ drone/ boss/
```

Script actions: `left right up down kick throw dash dim mom size force time fill credits pause` (`grav` also works for `force`), the held modifiers `modifier` (Shift), `ceil` (Q) and `floor` (E), and `ui:up ui:down ui:left ui:right ui:select ui:back` for the menus. `fill` maxes energy and the ult gauge. Also `kill` (every ordinary enemy), `slay` (everything, so the elite drops its key), `door` (stand at the exit) and `key` (stand on the dropped key). `credits` opens the credits.

## Balance

Every gameplay number (health, speeds, damage, cooldowns, costs, ranges, spawn rules, for the hero, the powers, the enemies, the elites and the boss) is in one file, [src/game/balance.toml](src/game/balance.toml), with the unit of each in a comment. It is embedded in the game; to try changes without rebuilding, copy it and run with `GAMEOFF_BALANCE=path/to/your/balance.toml`. The loader rejects unknown or missing keys and out-of-range values (a negative health, a chance above 1, an attack with less than the minimum wind-up, an elite move without its table) and lists every problem at once. To add a number, add it to the TOML and to the matching struct in `src/game/balance.go`. The game is five rooms of enemies then the boss: `boss.room` is the last room.

## Art, credits and decisions

- Only **CC0 and CC-BY** assets, nothing AI-generated, and every one is listed in the ledger [art/ASSETS.md](art/ASSETS.md) first, then in [CREDITS.md](CREDITS.md) and `src/credits.go` (the in-game credits).
- Every art or animation decision is logged in [art/DECISIONS.md](art/DECISIONS.md), each with a "To change" line. Animation clips are used as the packs ship them, unedited.
- [art/ANIMATION.md](art/ANIMATION.md) is the animation spec and the sprite pipeline: how the models are rendered with Blender, packed, and played.

## Other documents

| Document | What it is |
|---|---|
| [docs/MECHANICS.md](docs/MECHANICS.md) | Every mechanic and number in detail |
| [docs/DESIGN.md](docs/DESIGN.md) | The original jam brainstorm |
| [Improvements.md](Improvements.md), [Improvements_results.md](Improvements_results.md) | The request list and what was done about it |
