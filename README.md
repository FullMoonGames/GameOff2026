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
go test ./game/
```

### Controls

| Key | Action |
|---|---|
| WASD / arrow keys | Move (while in the wall: slide left/right and up/down) |
| J (or Z) | Kick. Chain three for a launching finisher |
| K (or X) | Throw a pen, coin or tissue (auto-aimed at the nearest enemy) |
| 1 | Dimension shift (1 bar). Press again to leave the wall early |
| 2 | Momentum shift (2 bars) |
| 3 | Size shift (3 bars) |
| 4 | Force shift (4 bars) |
| Space (or 5) | Time shift (needs a full ult gauge) |
| Enter | Restart after dying |

## Current implementation

A playable vertical slice of the finalized idea below.

- **2.5D view:** the room is a real 3D box (X across, Y deep, Z up) drawn through a cheap perspective, with shadows and depth sorting. Walls light up and the ceiling highlights when the matching shift is active.
- **Hero:** kick combo, thrown lab items, 100 HP, 5 energy bars and an ult gauge.
- **Energy:** refills on hits, dodges, blocks and slowly over time. The ult gauge fills the same way, but not while time is stopped.
- **Shifts**
  - *Dimension:* sinks into the back wall and cannot be hit. Attacks that would have landed count as dodges. Leaving the wall chain-strikes the nearest enemy.
  - *Momentum:* incoming shots stall and drop. For 3 seconds thrown items are fast, piercing and hit 4x harder.
  - *Size:* a coin balloons into a shield that blocks shots and slams enemies. Nearby enemies are bound in tissue.
  - *Force:* gravity inverts for about 3 seconds, pinning enemies to the ceiling. When it ends they drop and take fall damage.
  - *Time:* the world freezes for 4 seconds and all powers are free. Hits taken during the freeze are stored and released when time resumes.
- **Enemies:** melee (telegraphed danger circle) and ranged (telegraphed laser line). Clearing a room starts a harder one and heals a little. Score is "aura", with a combo multiplier.

Not done yet: audio, real art and fonts (the HUD uses Ebitengine's debug font), more enemy types and room layouts, and using powers on terrain objects. Damage and cost numbers are untuned first guesses.

### Code layout

| Path | Contents |
|---|---|
| `src/main.go` | Window, game loop, keyboard to `game.Input` |
| `src/debug.go` | Env-driven debug hooks (see below) |
| `src/entity/` | `Vec3` and the base `Entity` |
| `src/game/world.go` | Simulation state, rooms, damage and energy rules |
| `src/game/hero.go`, `enemy.go`, `projectile.go` | Actors |
| `src/game/powers.go` | The five shifts and the shield |
| `src/game/render.go`, `hud.go`, `fx.go` | Projection, drawing, HUD, particles |
| `src/game/world_test.go` | Headless tests for the mechanics |

Input is a plain struct, so the simulation never touches Ebitengine and can run headless.

### Debug hooks

Both are inert unless the env var is set. They let a run be scripted and screenshotted without a human at the keyboard.

```
GAMEOFF_SCRIPT="30:mom;60-90:left;100:dim"   # frame[-frame]:action
GAMEOFF_SHOT="120:out.png;200:out2.png"      # frame:path, exits after the last
```

Script actions: `left right up down kick throw dim mom size force time fill` (`fill` maxes energy and the ult gauge).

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