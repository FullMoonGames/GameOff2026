# Improvements: results

Outcome of the eight items in [Improvements.md](Improvements.md).

- Items 1 to 6: branch `feature/improvements-pass-1` (PR #4).
- Items 7 and 8 (a follow-up that also revised items 1, 3 and 6): branch `feature/space-shift-momentum`.

| # | Request | Status |
|---|---|---|
| 1 | Dodge into any wall, ceiling or floor, chosen by key combination | Done (now six surfaces, see item 8 for the final keys) |
| 2 | Only move inside the surface you dodged into | Done |
| 3 | Dodge on enemies with a modifier: sucked in, ejected, damage and aura | Done, reworked by item 8 |
| 4 | Faster combat, animation instead of light telegraphs | Done |
| 5 | Pause, main menu, continue, settings (key bindings, sound) | Done |
| 6 | Dodge is a fixed time, then auto-pops out | Done, as an energy-based duration (see notes) |
| 7 | Momentum is preserved through dimension shift, for the player, projectiles and enemies | Done |
| 8 | Dodge on Space; Shift + direction shifts the space in front of the player | Done |

## 1. Any surface

Dimension shift works on six surfaces: left wall, right wall, back wall, ceiling, floor, and the **front**, the open camera side of the room, treated as an invisible fourth wall so every compass direction has somewhere to go. Hold a direction while pressing the dodge key (**Space**):

| Hold | Surface |
|---|---|
| A / Left | Left wall |
| D / Right | Right wall |
| W / Up | Back wall |
| S / Down | Front (toward the camera) |
| E | Floor |
| Q | Ceiling |
| nothing | Nearest of back, left and right walls |

- A side key beats W and S when held together (so W+A goes to the left wall).
- The hero is drawn as a flat silhouette lying in the chosen plane, and that surface lights up with a grid. The front plane shows as a glass pane over the play area.
- `src/game/surface.go` holds the surface model; the choice logic is `chooseSurface` (for the hero) and `heldSurface` (shared with the space shift).
- Follow-up change: S used to mean the floor. It now means the front, because E is the floor (item 8).

## 2. Movement stays in the surface

While pressed into a surface the hero's position is re-snapped to that surface every frame, so the axis along its normal can never change. Keys map to the two in-plane axes:

- Walls and the front: up/down climbs, left/right slides along it (the left and right walls run toward and away from the camera).
- Floor and ceiling: the keys move across the plane.

Previously the hero kept a hidden depth position and only the drawing was moved to the wall. Now the real position is on the surface, so what you see is what the game uses.

## 3. Dodging enemies

Done in the first pass as "Shift + dodge sucks in the nearest enemy". **Item 8 replaced that**: Shift + dodge now shifts the whole space in front of you, enemies and projectiles together. See section 8. What stayed the same: a shifted enemy is untouchable while inside (0.55 s), is then fired back out, and scores aura for every enemy it hits.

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
- **If the audio device is missing, busy or fails to start, sound simply turns off** (one line in the log) and the game keeps running. Playback now uses `oto` directly so this failure is handled instead of being fatal, which it was in the first version (found when a launch died with a WASAPI error on this machine).

**Bug found and fixed along the way:** the first version saved unbound key slots in a form that could not be loaded back, which would have silently reset all settings on every launch. A test caught it; bindings now save by stable action name with `""` for unbound.

## 6. Dodge duration

There is no fixed timer. Time in a surface depends on energy:

- You always stay at least **0.5 s**.
- After that you drain **0.35 bars per second** and pop out when you run out, or earlier by pressing the dodge key again.
- Dodging an attack refills some energy, which extends the stay. Drain pauses during a time stop.

So a 1-bar dodge from empty is about the 0.5 s case, and a full meter lasts several seconds. The two numbers are constants at the top of `src/game/hero.go` (`phaseMinStay`, `phaseDrain`).

## 7. Momentum

The model: **enemies have momentum; the hero does not** (as requested, he is a reality warper and stays instant). Projectiles already fly on a constant velocity.

**Enemies** now move on velocity. The AI asks for a speed and the body ramps toward it (acceleration 1300 units/s squared) and brakes the same way (deceleration 1200). Knockback, lunges and ejections are just velocity, so they carry and fade naturally instead of being special cases.

| Behaviour | Before | After |
|---|---|---|
| Walking | position moved directly | ramps to speed over about 0.15 s |
| Knockback | exponential friction | linear deceleration, so hits carry further and fade smoothly |
| Melee lunge | teleported 34 units | a 360 units/s surge that bleeds off |

**Dimension shift preserves momentum for all three kinds of body:**

- On entering a surface the velocity is split into the part **along** the surface and the part **into** it.
- The along-surface part is kept. The body keeps sliding across the surface with it (enemies with a little drag, projectiles with none), and stops at the surface edges.
- The part that was heading into the surface is remembered and **comes back out into the room** on release. For a projectile, total speed is conserved exactly (tested).
- An enemy additionally gets a boost of 720 units/s aimed at the nearest other enemy, on top of its preserved momentum, so a fast enemy leaves faster than a slow one.
- The hero keeps his own simple rule: he slides on the surface at his normal speed and pops out where he is.

**Speed now matters for damage:** an ejected enemy hitting another does 12 plus 0.025 per unit of speed (capped at 60), and hitting a wall does 8 plus 0.01 per unit (capped at 40). Before, these were fixed at 28 and 14.

Time-stop stored knockback is treated as momentum too: if you shift an enemy while time is stopped, the stored hit goes in with it.

## 8. Space + Shift: shifting the space ahead

- **Dodge is now Space.** The old key **1** is kept as the second binding. Because Space used to be Time shift, **Time shift moved to 5 and R**.
- **Space + direction:** the hero goes into the surface that direction names (table in section 1), exactly as before.
- **Shift + Space + direction:** instead of the hero, **the space in front of the hero** is shifted. Every enemy and projectile in a cone ahead of them (reaching 520 units, about 33 degrees either side, a little wider than the hero near his feet) is pressed into the surface the direction names, and keeps its momentum.
- With no direction held, the space goes into the wall the hero is facing.
- It costs 1 bar however many things it grabs. With nothing in the cone nothing is spent ("NOTHING THERE").
- A brief wedge of light shows which space was grabbed and the target surface lights up.
- **Holding a direction does not turn the hero while Shift is held**, so choosing a surface never swings the cone away from what you were aiming at. This was a bug in the first version of this change, caught by a test.
- Both your own thrown items and enemy bullets can be shifted. Shifted projectiles travel on the surface for 0.6 s, then come back out.

Together with section 7 this gives combos such as: kick an enemy so it flies, shift the space ahead while it is moving, and it slides along the wall carrying that momentum before shooting back out into the others at speed.

## Notes and assumptions

- **Item 6 is open to two readings.** I read it as a complaint (the dodge ends on its own timer and you cannot stay), and made the duration resource-driven with manual early exit. If you instead want a short fixed dodge of 0.5 to 1 s, set `phaseDrain` very high or tell me and I will switch it.
- **Item 3 says "abilities" but only names dodge.** Only dodge has a space-shift version. The other four powers behave as before (momentum acts on enemy shots, size and force act on enemies).
- **Existing settings:** if you already have a `settings.json` from before this change, its saved keys override the new defaults (Space is still Time shift there). Use "Reset to defaults" in Settings, or delete `%APPDATA%\GameOff2026\settings.json`.
- **Front plane:** I added it so S has somewhere to go once E became the floor. It is invisible apart from its glow. If you would rather S did something else, it is a single case in `heldSurface`.
- **Hero momentum:** none, by request. If a little acceleration is wanted later it only touches `Hero.Update`.
- Not done: music, and tuning by feel. All numbers are first guesses.

## How this was checked

- `go test ./...` passes: simulation tests (surface choice for every key combination, the hero never leaving its plane on any of the six surfaces, climbing, energy-limited stay, the shift cone and its direction mapping, projectiles and enemies keeping their along-surface momentum, projectile speed conserved, faster ejections hitting harder, enemy acceleration and deceleration, the hero stopping instantly, Shift locking the facing, checkpoint retry, sound events, hit-stop input buffering) and app tests (rebinding, settings and save round-trips, damaged files, every sound has an audible clip).
- Screenshots were taken from scripted runs for the menus, every surface including the front, the shift cone grabbing enemies and bullets together, enemies sliding along the wall, and the ejected enemies slamming into the others.
- The real build was launched and ran for several seconds with audio and storage enabled without crashing.
- **Not verified by a person:** how the sounds actually sound, live key capture in the rebind screen, and how the new momentum feels in play (acceleration, deceleration and boost numbers are first guesses). Worth a manual try.

*Prepared with Claude Code (Claude Sonnet 5.5), 2026-11-04.*
