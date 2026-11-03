# Improvements: results

Outcome of the six items in [Improvements.md](Improvements.md). Branch: `feature/improvements-pass-1`.

| # | Request | Status |
|---|---|---|
| 1 | Dodge into any wall, ceiling or floor, chosen by key combination | Done |
| 2 | Only move inside the surface you dodged into | Done |
| 3 | Dodge on enemies with a modifier: sucked in, ejected, damage and aura | Done (dodge only, see notes) |
| 4 | Faster combat, animation instead of light telegraphs | Done |
| 5 | Pause, main menu, continue, settings (key bindings, sound) | Done |
| 6 | Dodge is a fixed time, then auto-pops out | Done, as an energy-based duration (see notes) |

## 1. Any surface

Dimension shift now works on five surfaces: left wall, right wall, back wall, ceiling and floor. Hold a direction while pressing **1**:

| Hold | Surface |
|---|---|
| A / Left | Left wall |
| D / Right | Right wall |
| W / Up | Back wall |
| S / Down, or E | Floor |
| Q | Ceiling |
| nothing | Nearest of back, left and right walls |

- A side key beats W when both are held (so W+A goes to the left wall).
- The hero is drawn as a flat silhouette lying in the chosen plane, and that surface lights up with a grid. Left, right, ceiling and floor were checked in screenshots.
- New file `src/game/surface.go` holds the surface model; the choice logic is `chooseSurface`.

## 2. Movement stays in the surface

While pressed into a surface the hero's position is re-snapped to that surface every frame, so the axis along its normal can never change. Keys map to the two in-plane axes:

- Walls: up/down climbs, left/right slides along the wall (left and right walls run toward and away from the camera).
- Floor and ceiling: the keys move across the plane.

Previously the hero kept a hidden depth position and only the drawing was moved to the wall. Now the real position is on the surface, so what you see is what the game uses.

## 3. Dodging enemies

Hold **Shift** and press **1**. The nearest enemy within range is sucked into a surface (same direction keys choose which), is untouchable while inside (0.55 s), then is fired out at about 980 units/s toward the nearest other enemy.

- Each enemy it hits takes 28 damage and knockback and scores aura (60 base, multiplied by your combo), plus 0.4 energy and some ult. The ejected enemy takes 14 damage and is stunned if it slams a wall.
- It costs 1 bar. With no target in range nothing is spent ("NO TARGET").
- Enemies inside a surface cannot be hit, targeted, shielded or lifted by force shift.

## 4. Pace and animation

Removed: the red floor danger circle on melee enemies, the yellow laser line on ranged enemies, and the white kick fan.

Replaced with body animation: melee enemies cock a fist back and up, then lunge with a swipe; ranged enemies raise a pistol, aim, and fire with a muzzle flash and recoil; the hero's kick swings a leg out (higher on the finisher), throws extend an arm toward the target, and bullets have stretched tracers.

| Setting | Before | After |
|---|---|---|
| Hero move speed | 230 | 320 |
| Kick cooldown | 0.26 s | 0.18 s |
| Throw cooldown | 0.22 s | 0.15 s |
| Melee wind-up | 0.60 s | 0.32 s |
| Melee chase speed | 110 | 175 |
| Melee recovery | 0.9 s | 0.5 s |
| Ranged wind-up | 0.70 s | 0.38 s |
| Ranged move speed | 95 | 150 |
| Ranged fire interval | 1.7 to 2.4 s | 0.9 to 1.4 s |
| Enemy bullet speed | 330 | 500 |
| Passive energy regen | 0.1 / s | 0.2 / s |
| Room-clear delay | 2.2 s | 1.6 s |
| Enemies per room | room 2: 2 melee + 1 ranged | room 2: 3 melee + 1 ranged |

Enemy hit points and damage were trimmed slightly (melee 45 to 40 HP, ranged 30 to 26 HP, melee hit 12 to 10, bullet 8 to 7) to keep the faster pace fair, and hit-stop is shorter.

**Bug found and fixed along the way:** button presses made during a hit-stop freeze were silently dropped, which feels worse the faster the game gets. They are now buffered and applied when the freeze ends (also fixes Enter being ignored right after dying).

## 5. Pause, menu, settings, sound

- **Main menu:** Continue (shows the saved room and aura, disabled with no save), New game (asks to confirm before erasing a save), Settings, Quit.
- **Pause** (Esc or P): Resume, Restart room, Settings, Main menu.
- **Continue and saves:** a checkpoint is written at the start of every room. Dying offers a retry of that room (Enter) with at least 60 HP and 2 bars.
- **Settings:** master volume, effects volume, mute, fullscreen, and a key-binding editor with two slots per action. Rebinding a key that is already used takes it from the old action; Backspace clears a slot; there is a reset-to-defaults row.
- **Sound:** short effects generated in code (no audio files) for hits, throws, shots, every shift, slams, damage, kills, dodges, blocks and menu clicks.
- **Persistence:** `settings.json` and `save.json` in `%APPDATA%\GameOff2026\`. A damaged settings file falls back to defaults, and one bad key entry does not discard the rest.
- Menus use fixed keys so a bad rebind cannot lock you out.

**Bug found and fixed along the way:** the first version saved unbound key slots in a form that could not be loaded back, which would have silently reset all settings on every launch. A test caught it; bindings now save by stable action name with `""` for unbound.

## 6. Dodge duration

There is no fixed timer any more. Time in a surface depends on energy:

- You always stay at least **0.5 s**.
- After that you drain **0.35 bars per second** and pop out when you run out, or earlier by pressing 1 again.
- Dodging an attack refills some energy, which extends the stay. Drain pauses during a time stop.

So a 1-bar dodge from empty is about the 0.5 s case, and a full meter lasts several seconds. The two numbers are constants at the top of `src/game/hero.go` (`phaseMinStay`, `phaseDrain`).

## Notes and assumptions

- **Item 6 is open to two readings.** I read it as a complaint (the dodge ends on its own timer and you cannot stay), and made the duration resource-driven with manual early exit. If you instead want a short fixed dodge of 0.5 to 1 s, set `phaseDrain` very high or tell me and I will switch it.
- **Item 3 says "abilities" but only names dodge.** Only dodge can be aimed at enemies. The other four powers behave as before (momentum acts on enemy shots, size and force act on enemies), but none has a modifier version yet.
- **Keys Q, E and S** for the surface choice are my reading of "Q/W/E/A/S/D"; they are easy to change in `chooseSurface` if you meant something different.
- Not done: music, and tuning by feel. Numbers above are first guesses.

## How this was checked

- `go test ./...` passes: simulation tests (surface choice for every key combination, the hero never leaving its plane on any surface, climbing, energy-limited stay, enemy ejection and slams, checkpoint retry, sound events, hit-stop input buffering) and app tests (rebinding, settings and save round-trips, damaged files, every sound has an audible clip).
- Screenshots were taken from scripted runs for the main menu, settings, key bindings, all three non-back surfaces, enemy suck-in and ejection, and the new attack animations.
- The real build was launched and ran for several seconds with audio and storage enabled without crashing.
- **Not verified by a person:** how the sounds actually sound, and live key capture in the rebind screen (the logic is tested, but I did not press keys in that screen). Worth a quick manual try.

*Prepared with Claude Code (Claude Sonnet 5.5), 2026-11-04.*
