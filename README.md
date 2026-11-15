# GameOff2026
GameOff Jam Nov 2026  Game public repository.

A 2.5D combat game about a reality warper escaping a lab, built with Go and [Ebitengine](https://ebitengine.org/). Everything is drawn procedurally, so there are no assets yet.

## Running

Requires Go 1.27+. Ebitengine needs no extra system packages on Windows or macOS; on Linux see the [Ebitengine install docs](https://ebitengine.org/en/documents/install.html).

```
cd src
go run .
```

Tests run headless (no window needed):

```
cd src
go test ./...
```

On Windows, if `go` is not recognised, add `%LOCALAPPDATA%\Programs\Go\bin` to your PATH and restart your terminal (and VS Code, which only reads PATH at startup).

### Menus

The game opens on a main menu: **Continue**, **New game**, **Settings** and **Quit**. Press **Esc** (or **P**) in a run to pause: resume, restart the room, open settings, or go back to the main menu.

- **Continue** resumes from the checkpoint written at the start of the last room you reached. Dying lets you retry the room (Enter) or leave to the menu (Esc).
- **Settings** has master and effects volume, mute, fullscreen and a key-binding editor.
- Menus always use the arrow keys / W / S, Enter / Space and Esc, so a bad rebind can never lock you out.
- Settings and the save file live in `%APPDATA%\GameOff2026\` on Windows (`settings.json`, `save.json`) and the matching user config folder on other systems. Delete them to reset.

### Controls

These are the defaults. Every action can be rebound in Settings (two keys per action).

| Key | Action |
|---|---|
| WASD / arrow keys | Move. While in a surface you slide inside it only (see below) |
| J (or Z) | Kick. Chain three for a launching finisher |
| K (or X) | Throw a pen, coin or tissue (auto-aimed at the nearest enemy) |
| C (or Left Ctrl) | Dash: a short lunge in the held direction (or the way you face). No cost, no invulnerability, 0.6 s cooldown |
| Space (or 1) | Dimension shift (1 bar), the dodge. Press again to leave early |
| Hold Shift + Space | Dimension shift **the space in front of you** instead of yourself (enemies and projectiles) |
| 2 | Momentum shift (1 bar): throws nearby enemies and bullets away and the coin shield too. Hold a direction to throw the coin that way. **Hold Shift to pull enemies and the coin to you instead** |
| 3 | Size shift (1 bar). Hold a direction to turn the coin like the dodge surfaces (Q or E lays it flat); with none it faces where you do |
| 4 | Gravity shift (1 bar): throw a ball ahead (hold a direction to aim it) that opens into a small black hole. **Hold Shift for a white hole** that pushes things away |
| 5 (or R) | Time shift, a shift into 4D (needs a full ult gauge) |
| Esc (or P) | Pause |
| Enter | Retry the room after dying |

**Choosing the surface:** hold a direction while pressing Space to pick which face you (or the space ahead of you) go into.

| Hold | Surface |
|---|---|
| A / Left | Left wall |
| D / Right | Right wall |
| W / Up | Back wall |
| S / Down | Front (the open camera side, treated as an invisible wall) |
| E | Floor |
| Q | Ceiling |
| nothing | Yourself: nearest of the back, left and right walls. Shifting the space: the wall you are facing |

If you hold a side key and W or S together, the side wall wins. While Shift is held the direction keys only choose the surface; they do not turn you, so the shifted space stays where you were aiming.

## Current implementation

A playable vertical slice of the finalized idea below.

- **2.5D view:** the room is a real 3D box (X across, Y deep, Z up) drawn through a cheap perspective, with shadows and depth sorting. Whichever surface a body is pressed into lights up.
- **Hero:** animated kick combo and throws, 100 HP, 5 energy bars and an ult gauge.
- **Energy:** refills on hits, dodges, blocks and slowly over time. Every power costs 1 bar. The ult gauge fills the same way (Momentum throws and pulls fill it too), but not during the 4D shift.
- **Aura meter:** a bar that fills as you score (combos, dodges, crashes), speeds up energy regeneration (up to x3), energy and ult gains (up to x1.75) and trickles in ult, and **drains when you are hit or stop comboing**. The running points total is the SCORE.
- **Dash (C):** a short lunge (190 units, 0.6 s cooldown, no cost, no invulnerability) in the held direction, for repositioning into range of the short powers.
- **Synergy:** kicks, throws and the chain strike do more to enemies another power has hold of: bound by tissue x1.5, caught in a gravity field x1.4, sent flying x1.3 (stacking to x2.5), and for 3 s after leaving a dimension shift everything is charged x1.6.
- **Shifts**
  - *Dimension (Space):* press into any of the six surfaces (left, right, back, front, ceiling, floor). You become a flat silhouette that can only slide inside that surface, cannot be hit, and counts attacks that would have landed as dodges. There is no fixed timer: you stay at least 0.5 s, are drained 0.35 bars per second, and pop out when you run dry or press Space again. Leaving chain-strikes the nearest enemy.
  - *Dimension on the space ahead (Shift + Space + direction):* every enemy and projectile in a small cone close in front of you (about a kick's reach) is pressed into the chosen surface. **Momentum is preserved**: each keeps the velocity it had along the surface and slides across it, and the speed it had into the surface comes back out when it is released. Enemies then fire out toward the other enemies with a boost on top, dealing damage that grows with their speed and scoring multiple aura per hit. Projectiles re-emerge on their original trajectory.
  - *Momentum:* everything within a short reach (210 units) is thrown hard, opposite to the way it faces. Enemies fly away from you at 1350 units/s and slow down on their own, and **take damage only if they crash** into the wall, another enemy (which is thrown in turn) or the coin, and a crash after a Momentum throw hurts x1.6 more. Each enemy affected also gives back 0.35 of a bar and fills the ult. Enemy bullets are thrown back faster at their shooters for quadruple damage, and a bomb is thrown away and goes off on the first enemy it touches. The coin is thrown too (in the direction you hold, or away from you) and slides on far longer than an enemy, hurting what it hits in proportion to its speed. **With Shift held it pulls instead:** enemies and the coin are dragged to just in front of you (enemies arrive stunned, and crash into anything in their way); bullets are left alone. For 3 seconds your own thrown items are also fast, piercing and hit 5x harder.
  - *Size:* a coin balloons into a shield with a facing you can read from its shape (face-on, edge-on, or lying flat). It blocks shots through its face, walls enemies off and slams them. Nearby enemies are bound in tissue.
  - *Gravity:* a ball is thrown a short way ahead and opens into a field 215 units in radius for about 5 seconds. A **black hole** drags enemies, projectiles and the coin toward its centre, harder the closer they are, and crushes whatever sits in its core (it swallows enemy bullets that reach it, and sets a bomb off in the middle of what it gathered; it also **bends a laser beam** toward it and swallows the rest of one that crosses its centre); with Shift it is a **white hole** that shoves them outward. Projectiles are light, so their paths bend sharply around it: bullets, thrown items and missiles passing close are swung toward a black hole or away from a white one. You are never moved. Fast bodies in it crash into each other and into the walls, which is where the damage comes from. **Combo:** a Momentum shift while things are inside the field multiplies the speed they carry (a body at rest is flung out), so they crash much harder.
  - *Time (a shift into 4D):* time stops for 1.5 seconds and a copy of the hero appears beside every enemy at once, pummelling them while the world is frozen. When time resumes the copies vanish, the hero is back exactly where he started, and every enemy is blasted away. Needs a target.
- **Momentum:** enemies move on velocity with acceleration and deceleration, so knockback carries and fades, and lunges surge forward. The hero has no inertia and stops the instant you let go. Projectiles fly on a constant velocity.
- **Enemies:** melee, ranged, **bombers** (from room 2) and **beamers** (from room 3). Attacks are readable from body animation (cocked fist, raised pistol, an arm going back with a bomb, muzzle flash, bullet tracers); the exceptions are the beamer's blinking line and a bomb's glow with the ground it will cover in its last moments. Score is "aura", with a combo multiplier.
- **Bombs:** a bomber lobs a bomb in an arc that lands where you stood. It bounces, **glows and blinks faster** as the fuse burns down, then blows up everything near it, enemies too. **Momentum** throws it away (it goes off on the first enemy it touches); the **coin** stops it; a **gravity field** drags it around and a black hole sets it off in the middle of what it gathered; being inside a surface dodges the blast.
- **Laser beams:** a beamer's beam **blinks** along its line (following you, then locking a moment before it fires), then burns for a moment. Only the **gravity shift** and the **coin** work on it: gravity bends the beam (a black hole swallows what reaches its centre) and the coin stops it, wearing down while it does. Momentum does nothing to a beam; stepping off the locked line, or shifting into a surface at the last moment, avoids it.
- **Rooms, elites and keys:** a room is a few ordinary enemies and one **elite** that holds the key. The room is locked: beat everyone, take the key the elite drops, and walk into the door in the back wall to reach the next room (the HUD says what to do and shows the rooms around this one). Elites come in three kinds, taken in turn: the **Duelist** (sword, dash attack, jump attack), the **Rocketeer** (a slow **homing missile salvo**, all missiles launched at once, a gun, a jump attack) and the **Gunner** (fast bursts, a jump attack). All can **dodge** (a sidestep that makes them untouchable for a moment, used when a thrown item is about to hit them), **block** (a quarter of the damage), and are heavy (shorter stuns, shoved half as far). The dash attack and the jump attack are telegraphed (a crouch and a mark on the floor), and during a jump the elite cannot block or dodge, so that is the time to strike. Every move has a cooldown.
- **Pace and fairness:** fast movement, short hit-stop, and button presses made during hit-stop are buffered instead of dropped. Every enemy attack is announced by a wind-up of at least 0.25 s (a raised fist or a charging pistol, with a pulse and a blip as it starts). A swing only hits what is in front of it, a ranged enemy locks its aim 0.12 s before firing, and at most two of each kind attack at once. Enemy bullets are fast (820 units/s), so the wind-up is the cue to dodge.
- **Sound:** short synthesised effects (no audio files), with volume, mute and fullscreen in Settings. If no working audio device is found, sound turns off and the game still runs.

Not done yet: music, real art and fonts (text uses Ebitengine's debug font), more enemy types (bombers and beamers are the newest) and room layouts, and using the other powers (momentum, size, gravity, time) on a shifted space or terrain. Damage, cost and momentum numbers are untuned first guesses. See [Improvements.md](Improvements.md) for the request list and [Improvements_results.md](Improvements_results.md) for what was done about it.

### Code layout

| Path | Contents |
|---|---|
| `src/main.go` | Window setup and entry point |
| `src/app.go`, `menu.go`, `bindmenu.go` | Scenes (menu, play, pause, settings), menu widgets, key-binding editor |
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
| `src/game/hazard.go` | The bomber and the beamer: bomb throwing, the laser path (bent by gravity, stopped by the coin) and its damage |
| `src/game/balance.go`, `balance.toml` | The balance file and its loader and validation (see Balance) |
| `src/game/render.go`, `render_elite.go`, `render_hazard.go`, `hud.go`, `hud_room.go`, `fx.go` | Projection, drawing and limb animation, elites, door, key and missiles, HUD, particles |
| `src/game/*_test.go`, `src/app_test.go` | Headless tests for the mechanics, bindings, saves and sounds |

Input is a plain struct and sound is an event callback, so the simulation never touches Ebitengine and can run headless.

### Debug hooks

All inert unless the env var is set. They let a run be scripted and screenshotted without a human at the keyboard. Debug runs use default settings, are silent, and never read or write your settings or save.

```
GAMEOFF_SCRIPT="30:mom;60-90:left;100:dim"   # frame[-frame]:action
GAMEOFF_SHOT="120:out.png;200:out2.png"      # frame:path, exits after the last
GAMEOFF_MENU=1                               # start at the main menu instead of a run
GAMEOFF_ROOM=3                               # start the run at room 3
GAMEOFF_ELITE=rocketeer                      # swap the room's elite (duelist, rocketeer, gunner)
GAMEOFF_ENEMIES=bomber,beamer                # replace the ordinary enemies (melee, ranged, bomber, beamer)
GAMEOFF_BALANCE=balance.toml                 # load a balance file instead of the built-in one
```

Script actions: `left right up down kick throw dim mom size force time fill pause` (`grav` also works for `force`), the held modifiers `modifier` (Shift), `ceil` (Q) and `floor` (E), and `ui:up ui:down ui:left ui:right ui:select ui:back` for the menus. `fill` maxes energy and the ult gauge. Also `kill` (every ordinary enemy), `slay` (everything, so the elite drops its key), `door` (stand at the exit) and `key` (stand on the dropped key).

### Balance

Every gameplay number (health, speeds, damage, cooldowns, costs, ranges, spawn rules, for the hero, the powers, the enemies and the elites) is in one file, [src/game/balance.toml](src/game/balance.toml), with the unit of each in a comment. It is embedded in the game; to try changes without rebuilding, copy it and run with `GAMEOFF_BALANCE=path/to/your/balance.toml`. The loader rejects unknown or missing keys and out-of-range values (a negative health, a chance above 1, an attack with less than the minimum wind-up, an elite move without its table) and lists every problem at once. To add a number, add it to the TOML and to the matching struct in `src/game/balance.go`.

## Theme
Theme for the jam is "SHIFT"

### Idea1:
- We play as a ninja who can sneak through the shadows without being detected.
- He suffers from "Night Blindness"(or any other reason to stop him from working night shifts).
- To balance out that, he also have a super power to "shift" time.
- Shift the time to change sun's position to cast different shadows.
- His mission is to save his captive master who is terminally ill.
- Using too much of the forward time shift makes our master age and decreases our master's life time.
- Backward shift just reverses what has happened thus so far in that level.
- So, too much back shift causes us to age and we loose our reflexes and speed.
- Failing the level reverses time and again, too much ages us.

### Idea2:
- We play as a car with no breaks.
- Speed control is just through engine braking.
- Engine speed limits and displacements mimic a bit like actual cars.
- "Shift"ing engine gears is the main mechanic.
- A bunch of police cars chase us in a obstacle filled terrain.


> **Update:** the notes below are the original plan. Where they differ from the game, the game follows [Improvements.md](Improvements.md): every power now costs 1 bar, and Time shift became a shift into 4D (see above).

Idea we finalized:
We are a reality shifter/warper.
He has 5 powers:
1. Dimension shift - He shifts from 3 to 2 dimensions and back (Can dodge projectiles, attacks) and he can chain attacks when he comes back.
2. Momentum Shift - He can shift the momentum of incoming and outgoing projectiles (He can slow and make incoming bullets/knives fall down or throw pens that turn into fast objects).
3. Size Shift - He can use small things like coins and such to create massive shields, he can also use small tissues to throw as traps and such that bind their enemies (This applies for some terrain objects too).
4. Force Shift - He can manipulate the gravity of the entire room to his will.
5. Time shift - He can slow time to a halt, where he can perform multiple of the above actions for a short while.

The game premise - A reality warper is captured during his sleep by some shady organization. He gets up and decides to aura farm as he escapes confinemnt.
Focus is heavily on combat - The entire point is to have stylish, flowing combat where playing him makes you feel like a god.
Mechanic - Hero as 5 bars of energy. Energy refills when his attacks hit enemies, when he successfully dodges or blocks or time passes.
Ult guage - THIs is the only thing that allows time shift.
Force Shift - This needs 4 bars.
Size Shift - Needs 3 bars.
Momentum Shift - Needs 2 bars
Dimension Shift - Needs 1 bar.
We use ordinary items like pens, coins, tissues, etc. which can be found in a lab as weapons. Hero just walks, he kicks, uses these items as projectiles, and fights through enemies in each room.
This is a 2.5d game setting. We need to clearly show the hero shifting into walls, the terrain being manipulated, everything.

Enemy types - Meelee + Ranged.
Every power of his can be used on both him and enemies (Or his inventory/ammo and enemy ammo).
It is like this: 