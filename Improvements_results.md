# Improvements: results

Outcome of the nineteen items in [Improvements.md](Improvements.md).

- Items 1 to 6: branch `feature/improvements-pass-1` (PR #4).
- Items 7 and 8 (a follow-up that also revised items 1, 3 and 6): branch `feature/space-shift-momentum`.
- Items 9 to 13 (a third pass that also replaces the time shift and changes some numbers in items 4 and 7): branch `feature/improvements-pass-3`.
- Items 14 to 17 (a fourth pass that also reworks the coin from item 10 and the cone from item 8): branch `feature/improvements-pass-4`. The request wrote these as 1 to 4; they are numbered 14 to 17 here.
- Items 18 and 19 (a fifth pass: the old Force shift is replaced by the gravity shift, and Momentum is retuned and gets a Shift pull): branch `feature/improvements-pass-5`.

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
| 9 | Every skill costs 1 bar | Done |
| 10 | Coin shield + Momentum shift + a direction pushes the shield; what it hits takes damage and raises aura | Done |
| 11 | Time shift becomes a shift into 4D: copies of the hero beside every enemy, blast, hero back where he started | Done, replaces the old time stop |
| 12 | Enemy attacks have a short wind-up so they can be reacted to | Done (0.25 s floor, see section 12) |
| 13 | Faster projectiles, with a telegraph animation | Done |
| 14 | Motion inside a wall should be 2D | Done, as a drawing fix (see section 14 and the note on my reading) |
| 15 | The coin has a facing, shown by its shape | Done |
| 16 | A much smaller hitbox for the dimension push | Done |
| 17 | Momentum shift throws enemies, bullets and the coin; damage only from crashing | Done, replaces the old stall-and-drop (numbers retuned by item 19) |
| 18 | Force shift becomes the gravity shift: a thrown ball that opens into a small black hole, or a white hole with Shift, combos with Momentum | Done, replaces the room-wide gravity flip (see section 18) |
| 19 | Momentum: shorter range, more power; with Shift it pulls things toward the hero | Done (see section 19) |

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
| Enemy bullet speed | 330 | 500 (820 in pass 3, see section 13) |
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

## 8. Space + Shift: shifting the space ahead

- **Dodge is now Space.** The old key **1** is kept as the second binding. Because Space used to be Time shift, **Time shift moved to 5 and R**.
- **Space + direction:** the hero goes into the surface that direction names (table in section 1), exactly as before.
- **Shift + Space + direction:** instead of the hero, **the space in front of the hero** is shifted. Every enemy and projectile in a small cone ahead of them (190 units long, 50 units to either side at the hero opening to 116 at the far end; it was 520 long in the first version, see section 16) is pressed into the surface the direction names, and keeps its momentum.
- With no direction held, the space goes into the wall the hero is facing.
- It costs 1 bar however many things it grabs. With nothing in the cone nothing is spent ("NOTHING THERE").
- A brief wedge of light shows which space was grabbed and the target surface lights up.
- **Holding a direction does not turn the hero while Shift is held**, so choosing a surface never swings the cone away from what you were aiming at. This was a bug in the first version of this change, caught by a test.
- Both your own thrown items and enemy bullets can be shifted. Shifted projectiles travel on the surface for 0.6 s, then come back out.

Together with section 7 this gives combos such as: kick an enemy so it flies, shift the space ahead while it is moving, and it slides along the wall carrying that momentum before shooting back out into the others at speed.

## 9. Every skill costs one bar

Dimension, Momentum, Size and Force (the fourth power is the gravity shift since item 18; its code names still say Force) all cost 1 bar now (before: 1, 2, 3 and 4). The Time shift still runs off the ult gauge.

- The costs are the four constants in `src/game/consts.go`. With a one-bar price the energy meter no longer says which power sits at which cost, so the HUD labels now sit under the first four bars in key order (Spc, 2, 3, 4) and light up when you have a bar to spend.
- A refused cast no longer reports "NEED n BARS"; it says "NO ENERGY".
- Energy refills the same way as before, so with cheaper powers the bar is the pace-setter. If the game turns out too easy to spam, the refill amounts in the `gain` calls and the passive 0.2 per second in `Hero.Update` are the dials.

## 10. Coin shield + Momentum shift

Raise the coin shield (Size, key 3), then hold a direction and press Momentum (key 2): **the shield is pushed that way.**

- It leaves at 1000 units/s (780 before pass 5) and slows by friction (260 units/s squared, lowered in pass 4 because the coin is not resisting), so it crosses the room. It stops dead against the room's edge.
- Every enemy it runs into takes damage that grows with its speed (10 + 0.045 per unit of speed, capped at 55; it was 0.035 and 45 before pass 5), is knocked along the shield's travel, stunned, and scores **50 aura** with the combo multiplier ("SHIELD +n"). It also refills a little energy and ult. Each enemy is hit once per push.
- Pushing resets the shield's lifetime to at least 3.6 s so it lasts for the trip. It still blocks enemy bullets while it slides.
- **Pass 4 change:** Momentum is now one effect that throws the coin together with enemies and bullets (section 17). A held direction picks which way the coin goes; with none it goes away from the hero. The earlier rule where the push replaced the usual effect no longer applies.

## 11. Time shift is now a shift into 4D

The old Time shift froze time for 4 s and made powers free. It is replaced. When the ult gauge is full, press **5** (or R):

1. Time stops (1.5 s) and the hero leaves the room. **A copy of him appears beside every enemy at the same moment**, each tied back to the spot he really stands on by a line of light.
2. While the world is frozen the copies kick and punch their enemies over and over. The hero's own keys do nothing; nothing in the room moves.
3. Time resumes. The copies vanish, **the hero is standing exactly where he began**, and every enemy is hit for 34, knocked 780 units/s away from him and thrown up 300, scoring aura per enemy ("BLAST"). A blasted enemy that lands hard takes fall damage as well.

- It needs a full gauge and at least one enemy in the room; with no target the gauge is not spent ("NO TARGETS").
- Cast from inside a surface, the hero is put back in the room first, without the usual chain strike.
- Enemies that are shifted into a wall at that moment are untouchable and left out.
- The old free-powers time stop and its "stored knockback" are gone, and the code that supported them was removed.
- The blast is strong: in the early rooms it kills everything, which feels right for an ult. The numbers are in `src/game/powers.go` (`blitzDamage`, `blitzKnock`, `blitzLift`).

## 12. Wind-ups

Enemy attacks already had a wind-up, but it was short and easy to miss. What changed:

- **A hard floor:** no attack can land sooner than 0.25 s after its wind-up begins (`minWindup`). The tuned wind-ups are 0.30 s (melee) and 0.36 s (ranged) and cannot be set below the floor. Tests measure it from the simulation.
- **Clearer animation:** melee enemies rear back with a fist raised high and swell slightly; both kinds pulse pale for a moment as the wind-up starts, and a short rising blip plays (a new sound, so it can be heard as well as seen).
- **The swing has a direction:** a melee hit now only connects if the hero is in front of the swing (within about 70 degrees of where the enemy aimed at the start). Stepping to the side makes it whiff. Before, any hero within reach was hit, even one that had slipped behind.
- **No pile-on:** at most two melee enemies and two ranged enemies can be mid-attack at the same moment, so a crowd takes turns instead of all swinging on one frame.

## 13. Faster projectiles, with a telegraph

- Enemy bullets go from 500 to **820** units/s, and the hero's thrown items from 620 to **780**.
- **Telegraph, by animation only (no lines or danger marks):** the shooter raises the pistol and two-hands it onto you, a glow grows at the muzzle through the wind-up, and it turns **white when the aim locks**.
- **The aim locks 0.12 s before the shot.** Up to then the enemy tracks you; after that it fires at where you were. Sidestepping or dodging in the last moments makes the bullet miss, and the white flash is the signal to do it. Without the lock, a fast bullet aimed at your current position would have been all but impossible to avoid.

## 14. Wall motion reads as 2D

The simulation was already 2D inside a surface: the position is re-snapped to the plane every frame and a test checks it on all six. What did not read as 2D was the **picture**. On the left and right walls the room's perspective squashed the silhouette into a thin sliver, and sliding along the wall made it walk off into the screen.

- A body pressed into the left or right wall is now drawn as a flat cut-out facing the camera at the wall's scale, so it reads as a flat figure moving across a surface. This applies to shifted enemies as well as the hero.
- Back and front walls were already face-on. The floor and ceiling still show the figure lying in the plane.
- Controls on the side walls are unchanged: left and right slide along the wall (toward and away from the camera), up and down climb.
- **This is my reading of the request**, because the movement itself already could not leave the plane. If you meant something else (for example different key mappings on the side walls), tell me what you see and I will change it.

## 15. The coin has a facing

The coin is now a real disc with a thickness and a direction, not a screen-facing ellipse. Its shape shows where it is turned: a round face, a thin sliver edge-on, or a flat ellipse when it lies down.

- **Facing is chosen like the dodge:** hold a direction when you press Size (3). W, A, D (and S) stand it in that wall's plane; **Q lays it flat facing down, E lays it flat facing up**. With nothing held it faces the way the hero faces, like a shield held up in front of him.
- **The hit area follows the shape.** A standing coin is a wall: bullets are blocked only through its face (a bullet skimming along its edge passes) and enemies cannot walk through it. A coin lying on the floor blocks nothing but a moving one sweeps through enemies standing on it; one facing down hangs near the ceiling, where a thrown or lifted enemy can still meet it.
- It keeps its facing while it slides, so a coin thrown face-first is a ram and one thrown edge-first is a blade.
- The coin is a little smaller than before (its height is its radius rather than 1.2 times it).

## 16. A small space-shift hitbox

Shift + Space used to grab everything in a cone 520 units long that opened out to 408 units to either side, which covered most of the room. It now reaches **190 units** ahead and is **50 units to either side at the hero, opening to 116 at the far end**, about the reach of a kick plus a bit. Only enemies and bullets that close are pulled in, and with nothing close the shift is refused without spending the bar. The numbers are `shiftRange` and `shiftHalfWidth` in `src/game/hero.go`, and the wedge of light drawn when you shift matches them.

## 17. Momentum shift now throws things

Before, Momentum stalled and dropped incoming bullets, which was hard to see and easy to miss. It now **throws things away, opposite to the way they face**, and the damage comes from what they crash into.

- **Enemies** within reach of the hero are flung away from him (they face him, so away is opposite their facing), losing whatever attack they were winding up. They slow down on their own at the usual enemy deceleration (1200 units/s squared). The first version reached 300 units and threw at 900 units/s; **item 19 retuned this to 210 units and 1250 units/s** (section 19), so a throw now travels about 650 units, most of the room's width.
- **Damage only comes from crashing.** Sliding through open space hurts nobody. A thrown enemy takes damage and scores aura when it hits the **room's wall**, **another enemy** or **the coin**, in proportion to its speed on impact. Hitting another enemy hurts both, and the enemy it hit becomes a thrown body itself, so a throw can chain through a crowd.
- **Enemy bullets** within reach are thrown back along the way they came, faster, and can hit the enemies that fired them. They are drawn in teal. (Double damage at first; item 19 made it 1.4 times faster and triple damage.)
- **The coin** is thrown too: in the direction you hold, or away from the hero if none is held. It slows at 260 units/s squared against 1200 for an enemy, so it keeps moving far longer because it is not resisting. A moving coin hits each enemy once for damage that grows with its speed and 50 aura, and an enemy thrown into any coin takes a crash hit from it.
- For 3 seconds the hero's own thrown items are still fast, piercing and hit 4x harder.
- Momentum always works now, with or without a coin or a direction. This replaces the rule from item 10 where a held direction took the place of the usual effect.

## 18. The gravity shift (power 4)

The old Force shift flipped gravity for the whole room and let everything fall. It was too broad and gave the player nothing to do, so it is gone, along with the inverted-gravity code and drawing. Key 4 now throws a **gravity ball**:

1. **Throw.** The ball leaves the hero in the direction you hold (or the way he faces) at 900 units/s and slows to a stop over 0.4 s, so it goes about 180 units, "a bit forward". It stops dead against a wall.
2. **Open.** Where it stops it opens a field **170 units across to its edge** (the room is 1000 wide). The field lasts 3.4 s, ramps in over 0.15 s and is marked on the floor with a faint disc and rings.
3. **Black hole (default):** everything in the field is accelerated toward the ball. **White hole (hold Shift):** everything is accelerated away from it, the rings spread outward and the motes fly out.

- **Closer means harder.** The acceleration is 3200 units/s squared at the centre and falls with the square of the distance to nothing at the edge, so the rim is a gentle tug and the middle is violent. Enemies in the field cannot walk or attack (they are "caught"); the field only gives speed up to 700 units/s on its own, and drag settles them at the centre of a black hole.
- **What it acts on:** enemies, **every projectile**, and the coin (at half strength). The hero is never moved ("he is literally a reality warper"). A black hole **swallows enemy bullets** that reach its core; a white hole bends them away.
- **Damage comes from crashing, like Momentum.** An enemy that is going fast in the field counts as a thrown body, so a black hole drags enemies into each other and crashes them, and a white hole flings them into the walls. Nothing is dealt for just standing in it.
- **Combo with Momentum.** A Momentum shift cast while bodies are inside an open field **multiplies what they carry by 2.2** (at least 800, at most 1600 units/s), and a body sitting at rest in the field is flung out of it. Boosted enemies are thrown bodies, so they crash hard. Enemy bullets in the field are boosted and reflected. This works wherever the hero stands: the field is what counts, not his reach. Bodies in the field are boosted instead of thrown, so that is the one case where Momentum does not throw an enemy away from the hero.
- One ball at a time: a new throw replaces the old field. It costs 1 bar (all powers do, item 9). It is drawn as a dark ball with a bright rim (black hole) or a white ball (white hole), with the same colours in the motes and rings.
- The code is in `src/game/gravity.go`; the numbers are the constants at its top. The HUD label is "4 GRAV" and the key-binding screen calls it "Gravity shift" (the input and the saved binding are still named Force, so existing settings carry over).

## 19. Momentum: shorter, stronger, and a Shift pull

- **Reach 300 to 210 units; power up.** Enemies are now thrown at **1250 units/s** (was 900), stunned 1.1 s (was 0.9), and a throw carries about 650 units, which is most of the room, so a thrown enemy usually reaches a wall. Crash damage scales more steeply with speed: wall 8 + 0.04 per unit (cap 60), enemy into enemy 12 + 0.04 (cap 60), enemy into the coin 10 + 0.04 (cap 55). Reflected bullets leave 1.4 times faster and do triple damage (was double). The thrown coin leaves at 1000 units/s and hits for up to 55.
- **Shift + Momentum pulls instead.** Enemies within the same reach are dragged **toward the hero** and stop just in front of him (44 units from his edge), stunned for 1.1 s, within kicking range. Each is given exactly the speed its deceleration turns into that stopping point, so a farther enemy arrives faster. Enemies caught in each other's path crash into each other on the way, so pulling a line of enemies in hurts them. The coin is pulled in to just in front of the hero as well, from whatever direction it is in; a held direction does not matter while pulling.
- **Enemy bullets are left alone while pulling.** Dragging a bullet at the hero would only hit him. "Objects" in the request is read as the coin and the enemies.
- Pressing it inside a gravity field boosts what is in the field (section 18) in both modes.

## Notes and assumptions

- **Item 6 is open to two readings.** I read it as a complaint (the dodge ends on its own timer and you cannot stay), and made the duration resource-driven with manual early exit. If you instead want a short fixed dodge of 0.5 to 1 s, set `phaseDrain` very high or tell me and I will switch it.
- **Item 3 says "abilities" but only names dodge.** Only dodge has a space-shift version. The other four powers behave as before (momentum acts on enemy shots, size and force act on enemies).
- **Existing settings:** if you already have a `settings.json` from before this change, its saved keys override the new defaults (Space is still Time shift there). Use "Reset to defaults" in Settings, or delete `%APPDATA%\GameOff2026\settings.json`.
- **Front plane:** I added it so S has somewhere to go once E became the floor. It is invisible apart from its glow. If you would rather S did something else, it is a single case in `heldSurface`.
- **Items 14 to 17:** item 14 is my reading (see section 14). In item 17 I chose the reach, the throw speed, the crash damage numbers and the default direction for the coin (away from the hero); "opposite to where they face" for an enemy is away from the hero because enemies face him. The old Momentum behaviour (stalling and dropping bullets) and the code behind it were removed.
- **Items 18 and 19:** the request leaves several numbers open, so these are my choices: the 170 unit field, 180 unit throw, 3.4 s life, the force curve and its 3200 peak, the 2.2 times boost, the 210 unit Momentum reach, the 1250 units/s throw and the 44 unit pull stop. The ball is aimed by the held direction (the same way the coin is) and not auto-aimed at enemies. Pulling leaves enemy bullets alone (see section 19). The old Force shift is removed outright; nothing of the room-wide gravity flip is left.
- **Items 9 to 13 were not in the original discussion**, so some choices are mine: the 1.5 s duration and 34 damage of the 4D blast (item 11), and the aim lock, the two-attacker cap and the melee arc (items 12 and 13). Each is a single constant or condition.
- **Hero momentum:** none, by request. If a little acceleration is wanted later it only touches `Hero.Update`.
- Not done: music, and tuning by feel. All numbers are first guesses, and the faster combat in particular needs a real play-through.

## How this was checked

- `go test ./...` passes: simulation tests (surface choice for every key combination, the hero never leaving its plane on any of the six surfaces, climbing, energy-limited stay, the shift cone and its direction mapping, projectiles and enemies keeping their along-surface momentum, projectile speed conserved, faster ejections hitting harder, enemy acceleration and deceleration, the hero stopping instantly, Shift locking the facing, checkpoint retry, sound events, hit-stop input buffering) and app tests (rebinding, settings and save round-trips, damaged files, every sound has an audible clip).
- Pass 3 tests: every power costs exactly one bar and is refused below it; the shield push (direction, damage scales with speed, once per enemy per push, stops at the wall, fallbacks without a shield or a direction); the 4D shift (a copy beside every enemy, hero frozen in place and back at his origin, enemies frozen until the end then blasted away, needs a target and a full gauge, works from inside a surface, skips shifted enemies); the wind-up floor for melee and ranged, sidestepping a swing, the two-attacker cap, bullet speed, the aim lock, and the tell sound. I also broke the arc, the cap and the aim lock on purpose to confirm the tests catch it.
- Pass 4 tests: the small cone (close things grabbed, far, wide and behind things not, far bullets ignored); Momentum throwing enemies away and decelerating, no damage without a crash, wall crashes scaling with speed, enemy-into-enemy crashes hurting both and chaining, a thrown enemy smashing into the coin and not passing it, reach limits, an attack being cancelled, bullets reflected back onto their shooter; the coin's facing for every key, its hit area following its shape (face, edge, lying down), blocking only through the face, standing coins acting as walls, and keeping their facing while sliding. I broke the crash rule and the cone size on purpose to confirm the tests catch them.
- Pass 5 tests: the ball's flight (a bit forward, in the held direction, then opens and closes), Shift making a white hole, a black hole dragging enemies to the centre and a white hole pushing them out, force rising toward the centre, the field being small and leaving outside enemies and the hero alone, the old ceiling lift being gone, bullets swallowed or turned away, the coin dragged, enemies crashing into each other and into the wall, Momentum multiplying what is in the field and flinging a resting body, bodies outside the field being left alone, the shorter reach and stronger throw, faster reflected bullets, and the Shift pull (enemies stop in front of the hero stunned and unhurt, from any direction, far ones and bullets untouched, the coin pulled in, pulled enemies crashing). I broke the force falloff, the field boost, the pull and the bullet swallowing on purpose to confirm each is caught. Two older tests were adjusted to the new numbers (the throw is long enough to reach the far wall now, so that test stands near the left wall).
- Screenshots were taken from scripted runs for the gravity ball in flight, a black hole and a white hole, as well as the 4D shift (copies and threads, then the aftermath), the shield being pushed into an enemy and the wind-up poses, as well as the menus, every surface including the front, the shift cone grabbing enemies and bullets together, enemies sliding along the wall, and the ejected enemies slamming into the others.
- The real build was launched and ran for several seconds with audio and storage enabled without crashing.
- **Not verified by a person:** how the sounds actually sound, live key capture in the rebind screen, and how the new momentum feels in play (acceleration, deceleration and boost numbers are first guesses). Worth a manual try.

*Prepared with Claude Code (Claude Sonnet 5.5): items 1 to 8 on 2026-11-04, items 9 to 13 on 2026-11-07, items 14 to 17 on 2026-11-08, items 18 and 19 on 2026-11-09.*
