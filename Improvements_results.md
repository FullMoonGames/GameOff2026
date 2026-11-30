# Improvements: results

Outcome of the thirty-five items in [Improvements.md](Improvements.md).

- Items 1 to 6: branch `feature/improvements-pass-1` (PR #4).
- Items 7 and 8 (a follow-up that also revised items 1, 3 and 6): branch `feature/space-shift-momentum`.
- Items 9 to 13 (a third pass that also replaces the time shift and changes some numbers in items 4 and 7): branch `feature/improvements-pass-3`.
- Items 14 to 17 (a fourth pass that also reworks the coin from item 10 and the cone from item 8): branch `feature/improvements-pass-4`. The request wrote these as 1 to 4; they are numbered 14 to 17 here.
- Items 18 and 19 (a fifth pass: the old Force shift is replaced by the gravity shift, and Momentum is retuned and gets a Shift pull): branch `feature/improvements-pass-5`.
- Items 20 to 25 (a sixth pass: gravity bends projectiles, locked rooms with a key-holding elite, elite kinds and moves, one balance file, a stronger gravity shift): branch `feature/improvements-pass-6`.
- Items 26 to 31 (a seventh pass: less elite health, power synergies, dodge recognition, Momentum feeding the ult, the aura meter, the dash): branch `feature/improvements-pass-7`. Item 29 was written as "omentum" and is read as Momentum.
- Items 32 to 35 (an eighth pass: a stronger Momentum, a stronger gravity shift, missiles that launch together, bombs and laser beams): branch `feature/improvements-pass-8`.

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
| 20 | Gravity shifts pull projectiles around and bend their paths | Done (see section 20) |
| 21 | Connected, locked rooms; an elite drops the key to the next | Done as a chain of rooms (see section 21) |
| 22 | Variety of elites; a slow, homing missile barrage | Done: Duelist, Rocketeer, Gunner (see section 22) |
| 23 | Fewer enemies plus an elite; elites dodge, block, dodge-attack, jump-attack, shoot and fire missiles, all on cooldowns | Done (see section 23) |
| 24 | Every number in one industry-standard config file | Done: `balance.toml` (see section 24) |
| 25 | A stronger gravity shift | Done (see section 25) |
| 26 | Elite health lower | Done, about 30% less (see section 26) |
| 27 | Powers synergize; not only 2 and 3 do decent damage | Done as damage multipliers between powers plus stronger numbers (see section 27) |
| 28 | Dodging with ability 1 is not recognised | Done: attacks aimed at the spot he left count (see section 28) |
| 29 | Momentum shift should fill the ult | Done (see section 29) |
| 30 | An aura meter that speeds up energy and ult, and falls when hit or without combos | Done (see section 30) |
| 31 | A small lunge for mobility, no invulnerability | Done: the dash (see section 31) |
| 32 | Momentum shift is too weak for its small range | Done: x1.6 crashes, energy refunded per target, more ult (see section 32) |
| 33 | Stronger skill 4 | Done: bigger, harder pull, stronger core (see section 33) |
| 34 | Missiles together, not one after another | Done: one salvo on one frame (see section 34) |
| 35 | Bombs and laser beams | Done: a Bomber and a Beamer, with the interactions asked for (see section 35) |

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

## 20. Gravity bends projectiles

- Projectiles are light, so a gravity field now pulls them **4 times harder than an enemy** (`powers.gravity.projectile_pull`) and lets them speed up to 1000 units/s. A bullet, a thrown item or a missile that passes close to a black hole is swung toward it, and one that passes very close is dragged into a loop around the centre; a bullet that reaches the core is still swallowed. A white hole bends them the other way, and one fired straight at it is turned back.
- The bend falls off with distance: a bullet 160 units from a black hole is turned about 25 degrees, one 60 units away is thrown right off its line, and one beyond the edge of the field is untouched.
- The missiles from item 22 keep steering while in a field, but their turn rate is far weaker than the pull, so the field wins.

## 21. Locked rooms, the elite's key and the door

- Every room is **locked until its enemies are beaten, and an elite carries the key.** When the elite falls it drops a key where it stood; the key drifts toward the hero when he comes within 120 units, and walking over it picks it up. The door in the back wall opens only when the hero has the key **and** nothing is left alive, and walking into it starts the next room. Beating only the elite, or only the others, is not enough.
- The door is barred and red with a padlock while it is locked, and a green opening with an arrow once it opens ("DOOR UNLOCKED"). A hero inside a wall (dimension shift) cannot use it.
- Going through gives back 20 health and 1 energy bar (what clearing a room used to do), puts the hero at the room's entrance with one second of invulnerability, and saves the checkpoint.
- The HUD shows what to do ("Defeat the elite: it holds the key", "Pick up the key", "Go through the door"), the elite's health bar with its name, and a small map of the previous, current and next room joined by doors (red while locked, green when open), with a key icon once it is held.
- **"Connected rooms" is read as a chain:** each room's exit leads to the next, there is no branching map. Say if you meant a map with choices.

## 22. Elite kinds (the key holders)

Three kinds, taken in turn by room (Duelist in room 1, Rocketeer in room 2, Gunner in room 3, then around again, set by `rooms.elite_order`):

| Kind | Health | Moves | Style |
|---|---|---|---|
| Duelist | 170 | slash, dodge attack, jump attack | closes in on the hero |
| Rocketeer | 150 | missile barrage, gun burst, jump attack | slow (135 units/s), keeps 300 to 470 units away |
| Gunner | 120 | gun bursts, jump attack | keeps 260 to 430 units away |

All three can dodge and block (section 23). Their health scales by 8% per room like the others.

- **Missile barrage (Rocketeer):** a 0.7 s wind-up (the launcher glows), then 5 missiles at 0.14 s intervals, fanned out over about 0.55 rad. Missiles are **slow** (launched at 340 units/s, cruising at 250, against 820 for a bullet), fly upward and straight for 0.35 s, then **home**: they steer at up to 2.7 rad/s, so they curve round on a still hero and cut a corner on a moving one, but a hero who keeps moving can make them overshoot. 12 damage each, 6 s of life. They can be stopped by the coin, avoided with a dimension shift, bent by gravity, or turned around by Momentum, after which they home on the enemies instead. The barrage is on a **6 s cooldown**, so it cannot be spammed.
- The projectile is drawn as a small rocket with a flame and a trail, in a different colour from bullets.

## 23. Fewer enemies, and the elite's moves

- **Fewer enemies:** a room is now an elite plus a few others: 2 in room 1, one more every 3 rooms, at most 5 (about 40% ranged), instead of up to nine. Room 1 is two melee enemies and the Duelist.
- **Dodge:** a quick sidestep of 230 units in 0.2 s, during which the elite is **untouchable for 0.3 s** (hits, kicks and thrown items do nothing and earn nothing). It is used when a thrown item is about to hit it (65% of the time, decided once per item, so a dodge is a gamble the player can play around) and now and then to reposition. It has a 2.4 s cooldown.
- **Block:** a guard stance for 0.9 s that takes 25% of the damage and a third of the knockback, with a visible shield plate. It is raised when the hero is in the middle of a kick combo within 190 units (70% of the time) or when a hit is coming and the dodge is not available. Cooldown 3.2 s.
- **Dodge attack (Duelist):** a 0.6 s crouch in place (the telegraph, with a dashed red line on the floor showing where it will go), a dash at 1100 units/s to where the hero was (untouchable while it dashes), a second short warning of 0.22 s, then the slash for 20. Because the target is fixed 0.15 s before the dash, a sidestep makes it miss.
- **Jump attack:** a 0.9 s crouch with a red circle on the floor showing the landing (it tracks the hero and fixes 0.3 s before the leap), a 0.55 s leap, then a shockwave over 125 units for **30 damage**, followed by 0.95 s stuck on the floor. **Throughout the jump it cannot block or dodge**, and hits cannot stun it out of it, so a hero who gets out of the circle has a clear moment to hit back, and a hero in a dimension shift is not hurt.
- **Normal attacks:** the Duelist's slash (16, 0.45 s wind-up), the Gunner's burst of 4 bullets (8 each) and the Rocketeer's burst of 2 (7 each), each with a wind-up of at least the global 0.25 s floor and its own cooldown.
- Elites are **heavy**: stun and binding last 40% as long and throws, pulls and gravity move them 50% as hard.
- These add telegraphs to the floor (the dash line and the landing circle). Item 4 asked for no light-based telegraphs in general; I judged the elite's two big moves need them to be fair, as item 23 asks, and kept everything else to body animation. They are two small drawing blocks in `render_elite.go` if you would rather remove them.

## 24. One balance file

- Every gameplay number now lives in **`src/game/balance.toml`**: health, speeds, damage, cooldowns, costs, ranges and spawn rules for the hero, the five powers, melee and ranged enemies, the elites, projectiles and rooms, plus scoring. About 340 numbers, grouped under `[hero]`, `[powers.*]`, `[enemies.*]`, `[elites.*]`, `[projectiles.*]`, `[rooms]` and `[scoring]`, each with its unit in a comment. Purely visual numbers (particles, shake, colours) and the room's dimensions stay in code.
- It is a standard data file rather than code: TOML (comments and units, which JSON lacks), **embedded in the game** so the build is self-contained, with a typed Go model (`balance.go`), strict loading and validation:
  - unknown keys and missing keys are errors, so a typo cannot silently do nothing;
  - numbers must be finite and not negative, chances at most 1, health and speeds above zero, every attack's wind-up at least `min_windup`, every cooldown above zero, a power's cost no more than the energy bar, every move an elite lists must have its table and the other way round;
  - every problem is listed at once, and `schema_version` guards against a file from another version.
- **Tune without rebuilding:** `GAMEOFF_BALANCE=path\to\balance.toml` loads your copy instead of the built-in one, and the game refuses to start with a message naming the bad keys if it is invalid.
- Adding a number means adding it to the TOML and to the struct in `balance.go`; a test fails if any field is left at zero without being on its short exemption list.
- This replaced the constants spread over `consts.go`, `hero.go`, `powers.go`, `enemy.go`, `gravity.go` and `projectile.go` (about 120 names) and the inline numbers beside them. The values are the same as before apart from the intentional changes in this pass.
- New dependency: `github.com/BurntSushi/toml` v1.6.0.

## 25. A stronger gravity shift

| Number | Before | After |
|---|---|---|
| Field radius | 170 | 215 |
| Peak pull (units/s squared) | 3200 | 5200 |
| Top speed the field gives | 700 | 950 |
| Field life | 3.4 s | 4.2 s |
| Pull on projectiles | 1x | 4x (section 20) |
| Momentum boost ceiling | 1600 | 1900 |
| Core crush | none | 18 damage per second inside 45 units of a black hole |

Bodies are dragged in faster, crash harder (the crash damage is speed-based), stay caught longer, and the middle of a black hole now hurts. The field is still a pocket of the room (a bit over a fifth of its width), not the whole of it. All of these are in `[powers.gravity]` in the balance file.

## 26. Elites have less health

Duelist 170 to 120, Rocketeer 150 to 105, Gunner 120 to 85 (about 30% less). In `[elites.*]` in the balance file.

## 27. The powers feed each other

The request says only Size and Momentum do decent damage. Rather than only raising numbers, the powers now **synergize**:

- A direct hit by the hero (a kick, a thrown item, the chain strike out of a surface) does more to an enemy another power already has hold of: **x1.5 if it is bound** (Size's tissue), **x1.4 if it is caught in a gravity field**, **x1.3 if it was sent flying** (Momentum or a gravity boost). They stack up to x2.5, and a "x1.5" style label shows on the hit. Crashes, reflected shots and the field's own damage are not multiplied.
- **Leaving a dimension shift charges the hero** for 3 s: every kick and throw does x1.6.
- The weaker powers also hit harder on their own: the chain strike out of a surface 26 to 42, the 4D blast 34 to 46, a black hole's core crush 18 to 30 per second.
- Together this gives routes like: tissue then kick, a black hole then a kick on what it caught (or Momentum to boost it), Space then a charged kick combo, Momentum then a kick on the thrown enemy.
- All the multipliers are in `[synergy]` and `[powers.dimension]`.

## 28. Dodging with the dimension shift is recognised

Before, an attack only counted as a dodge if it landed on the hero's position inside the wall. An enemy that was already swinging at him when he pressed Space simply whiffed (the hero was no longer there) and got no credit. Now, for 0.5 s after he shifts (`dodge_window`), attacks are also checked against **the spot he left**, and one that would have hit it counts as a dodge: "DODGE" label, aura, energy and ult. It applies to melee swings, elite slashes, the jump shockwave, bullets and missiles. After the window an attack on the empty spot is not a dodge, so it cannot be farmed by sitting in a wall.

## 29. Momentum fills the ult gauge

Each enemy thrown, pulled in or boosted gives **6 ult** (`ult_gain_per_target`), each bullet turned around 3. Enemies thrown by Momentum that crash also give a little energy (0.25) and 5 ult. The aura meter (section 30) multiplies these gains. The 4D shift still stops the ult gauge from charging.

## 30. The aura meter

- A new **aura meter** (0 to 100, the "AU" bar under the ult gauge) fills as aura points are scored (0.35 per point, so combos and dodges fill it). **It drains at 12 per second whenever no combo is running, and loses 40 when the hero is hit.**
- A fuller meter speeds everything up: energy regeneration is multiplied by up to **x3** (`regen_bonus` 2.0), energy and ult gained from fighting by up to **x1.75** (`gain_bonus` 0.75), and the ult gauge trickles in at up to **2.5 per second** (nothing at an empty meter). The HUD shows the current regeneration multiplier under the bar.
- The running total of aura points is still kept as the score and is now labelled **SCORE** in the HUD, so that "aura" means the meter. Say if you wanted it the other way round.
- All in `[aura]`.

## 31. The dash

- **C** (or Left Ctrl, rebindable as "Dash (lunge)") is a quick lunge of **190 units in 0.13 s** in the held direction, or the way the hero faces if nothing is held. 0.6 s cooldown, **no energy cost and no invulnerability**, so it is for getting into range of the short powers and repositioning, not for avoiding hits (Space is still the dodge). It cannot be used inside a surface, stays inside the room, and enemies are shoved aside rather than blocking it. A short streak shows where he went.
- A kick right after a dash lands on something that was out of reach before (tested).
- Numbers in `[hero.dash]`. The HUD hint line shows the key; the script action is `dash`.

## 32. Momentum pays more

The request says Momentum is not worth its small reach. Reach stays at 210 (item 19 asked for it to be short), so the reward goes up:

- **Crashes hurt x1.6 more** when it was Momentum that threw (or pulled) the enemy, `crash_mult` in `[powers.momentum]`. The base crash numbers are unchanged, so a wall crash goes from about 58 to about 96, and it still takes a crash to do damage (item 17). The enemy carries the bonus only until it has crashed.
- **Each enemy thrown, pulled or boosted gives 0.35 of a bar back** (`energy_per_target`), so a cast with something in reach costs about two thirds of a bar; an empty cast refunds nothing. Ult per enemy goes from 6 to 9.
- Enemies are thrown faster, 1250 to 1350 units/s, and stay stunned longer (1.1 to 1.3 s).
- Enemy bullets sent back do x4 damage (was x3), the hero's thrown items after a Momentum shift x5 (was x4), and the synergy for a body sent flying is x1.5 (was x1.3).
- A body boosted by Momentum inside a gravity field also gets a crash bonus (x1.6, `boost_crash_mult`) and refunds energy.

## 33. Gravity is stronger again

- The field keeps its 215 unit radius (item 18 wanted a small range, so this is strength, not size). It lasts 5.0 s (was 4.2) and pulls at 7800 at its centre (was 5200). Bodies reach 1250 units/s on their own (was 950) and a Momentum boost goes up to 2300 (was 1900).
- The black hole's core is 65 units wide (was 45) and crushes for 60 per second (was 30).
- Boosted bodies crash x1.6 harder (see section 32).
- A test checks that an enemy half way out reaches the centre in under a second and that a second at the core costs at least 45 health.

## 34. Missiles come out together

A Rocketeer's barrage is now a **salvo**: all of its missiles (5, was a stream of 5 over 0.7 s) leave the launcher on the same frame, in a fan (`fan` 0.7 rad) from slightly different points, climbing at slightly different angles and starting to home a few hundredths of a second apart (`climb_spread`, `arm_stagger`), so they arrive as one wave. Each does 11 (was 12), because they now all arrive at once, and 55 if a hero who stands still takes all five.

- A missile hit now leaves only 0.05 s of immunity (`hurt_invulnerability`, usually 0.6 s), and a salvo shoves the hero once rather than once per missile, so a salvo lands as one blow instead of one hit and a long grace. In a test a hero who stands still takes all five within about 0.6 s.
- One answer handles the whole salvo: a dimension shift, the coin, a Momentum throw (which turns every missile in reach back) or a gravity field.
- `interval` is gone from `[elites.rocketeer.missiles]`; `salvo_time` (how long the launcher stays up after it fires) replaces it. The salvo still has its cooldown and cannot be spammed.

## 35. Bombs and laser beams

Two new ordinary enemies, a **Bomber** and a **Beamer**, join the rooms: a bomber from room 2 and a beamer from room 3, one of each, counted in the room's regular enemies, so the totals stay small (a test checks every room has at most 6 enemies including the elite).

**Bombs** (`[enemies.bomber]`, `[projectiles.bomb]`)
- The bomber winds its arm back (0.55 s, with the bomb held over its head) and lobs a bomb in an **arc** that lands where the hero stood (its aim locks 0.15 s before the throw, and the bomb takes 1.0 s to land, so he can move away). It never has more than 3 bombs in the room (`max_live`).
- The bomb bounces and rolls to a stop and **glows brighter and blinks faster** as its fuse (1.8 s) burns down; for the last 0.9 s the floor shows how far the blast reaches (125 units).
- The blast hurts the hero (24) and **every enemy near it** (45), shoves them and can send them flying into each other. A hero inside a surface dodges it.
- **Momentum** (not the pull) throws a bomb away from the hero at 820 units/s; from then on it **goes off on the first enemy it touches**, scores like a crash ("BOMB") and pays energy and ult. A bomb that was thrown never has less than 0.6 s of fuse left.
- **The coin** stops a bomb (it fizzles, with block aura). A bomb the hero threw passes through his own coin.
- **Gravity** drags it around like anything else; a **black hole sets it off in the middle of whatever it gathered**, a white hole shoves it away.
- A dimension shift on the space ahead presses a bomb into a surface like any projectile (its fuse waits).

**Lasers** (`[enemies.beamer]`, `[projectiles.laser]`)
- The beamer stops and the beam **blinks** along its line for 1.0 s, following the hero; 0.35 s before it fires the line **locks** and blinks much faster. Then it fires for 0.45 s: a thick bright beam that hurts once (16) anything on its line. Sidestepping after the lock, or shifting into a surface in the last moments, avoids it (the second counts as a dodge).
- **Only the gravity shift acts on the beam itself.** The beam is traced as a path, so a **black hole bends it toward the hole** (and a white hole away), and a black hole on the line **swallows** the rest of it. The warning line is drawn along the same bent path, so the bend is visible before it fires. Momentum does nothing to a beam: it cannot bend, turn or cut it (it can still throw the beamer, and a stunned or thrown beamer loses its shot, like any enemy's wind-up).
- **The coin stops it** and wears down while it does (it loses an extra 1.4 s of life per second of beam). Stopping a beam with the coin or a black hole scores ("BLOCK" / "SWALLOWED").
- The beam is thin and chest-high, so it cannot be ducked under.

Everything is in the balance file; the debug hook `GAMEOFF_ENEMIES=bomber,beamer` puts them in the first room to try them.

## Notes and assumptions

- **Item 6 is open to two readings.** I read it as a complaint (the dodge ends on its own timer and you cannot stay), and made the duration resource-driven with manual early exit. If you instead want a short fixed dodge of 0.5 to 1 s, set `phaseDrain` very high or tell me and I will switch it.
- **Item 3 says "abilities" but only names dodge.** Only dodge has a space-shift version. The other four powers behave as before (momentum acts on enemy shots, size and force act on enemies).
- **Existing settings:** if you already have a `settings.json` from before this change, its saved keys override the new defaults (Space is still Time shift there). Use "Reset to defaults" in Settings, or delete `%APPDATA%\GameOff2026\settings.json`.
- **Front plane:** I added it so S has somewhere to go once E became the floor. It is invisible apart from its glow. If you would rather S did something else, it is a single case in `heldSurface`.
- **Items 14 to 17:** item 14 is my reading (see section 14). In item 17 I chose the reach, the throw speed, the crash damage numbers and the default direction for the coin (away from the hero); "opposite to where they face" for an enemy is away from the hero because enemies face him. The old Momentum behaviour (stalling and dropping bullets) and the code behind it were removed.
- **Items 18 and 19:** the request leaves several numbers open, so these are my choices: the 170 unit field, 180 unit throw, 3.4 s life, the force curve and its 3200 peak, the 2.2 times boost, the 210 unit Momentum reach, the 1250 units/s throw and the 44 unit pull stop. The ball is aimed by the held direction (the same way the coin is) and not auto-aimed at enemies. Pulling leaves enemy bullets alone (see section 19). The old Force shift is removed outright; nothing of the room-wide gravity flip is left.
- **Items 20 to 25:** the numbers are my choices (missile speed, turn rate and count, the elite health and damage values, the 4x projectile pull, the new gravity numbers); all are in the balance file now. Rooms are a chain, not a map (section 21). Elites are 3 kinds in a fixed order by room, not random. The old room-clear behaviour (automatic next room after 1.6 s) is gone: the door is the only way on.
- **Items 26 to 31:** the design is mine where the request is open: the synergy multipliers and which statuses count, what "not recognising dodging" means (section 28, my reading), the aura meter's numbers and that it is separate from the score (now labelled SCORE), the dash's distance and cooldown and its default key C. All are in the balance file.
- **Items 32 to 35:** the numbers are my choices throughout (all in the balance file). Where the request is open I chose: that "payment" for Momentum means crash damage, energy back and ult, rather than damage without a crash (item 17); that a salvo hits as one blow (a very short immunity after a missile, one shove per salvo); that bombs hurt everything near them, enemies included; that the beam is traced as a bent path and a black hole swallows it; that a bomber arrives in room 2 and a beamer in room 3 (inside the room's normal enemy count). Beams and bombs do not appear on elites; the debug hook `GAMEOFF_ENEMIES` shows them in any room.
- **Items 9 to 13 were not in the original discussion**, so some choices are mine: the 1.5 s duration and 34 damage of the 4D blast (item 11), and the aim lock, the two-attacker cap and the melee arc (items 12 and 13). Each is a single constant or condition.
- **Hero momentum:** none, by request. If a little acceleration is wanted later it only touches `Hero.Update`.
- Not done: music, and tuning by feel. All numbers are first guesses, and the faster combat in particular needs a real play-through.

## How this was checked

- `go test ./...` passes: simulation tests (surface choice for every key combination, the hero never leaving its plane on any of the six surfaces, climbing, energy-limited stay, the shift cone and its direction mapping, projectiles and enemies keeping their along-surface momentum, projectile speed conserved, faster ejections hitting harder, enemy acceleration and deceleration, the hero stopping instantly, Shift locking the facing, checkpoint retry, sound events, hit-stop input buffering) and app tests (rebinding, settings and save round-trips, damaged files, every sound has an audible clip).
- Pass 3 tests: every power costs exactly one bar and is refused below it; the shield push (direction, damage scales with speed, once per enemy per push, stops at the wall, fallbacks without a shield or a direction); the 4D shift (a copy beside every enemy, hero frozen in place and back at his origin, enemies frozen until the end then blasted away, needs a target and a full gauge, works from inside a surface, skips shifted enemies); the wind-up floor for melee and ranged, sidestepping a swing, the two-attacker cap, bullet speed, the aim lock, and the tell sound. I also broke the arc, the cap and the aim lock on purpose to confirm the tests catch it.
- Pass 4 tests: the small cone (close things grabbed, far, wide and behind things not, far bullets ignored); Momentum throwing enemies away and decelerating, no damage without a crash, wall crashes scaling with speed, enemy-into-enemy crashes hurting both and chaining, a thrown enemy smashing into the coin and not passing it, reach limits, an attack being cancelled, bullets reflected back onto their shooter; the coin's facing for every key, its hit area following its shape (face, edge, lying down), blocking only through the face, standing coins acting as walls, and keeping their facing while sliding. I broke the crash rule and the cone size on purpose to confirm the tests catch them.
- Pass 5 tests: the ball's flight (a bit forward, in the held direction, then opens and closes), Shift making a white hole, a black hole dragging enemies to the centre and a white hole pushing them out, force rising toward the centre, the field being small and leaving outside enemies and the hero alone, the old ceiling lift being gone, bullets swallowed or turned away, the coin dragged, enemies crashing into each other and into the wall, Momentum multiplying what is in the field and flinging a resting body, bodies outside the field being left alone, the shorter reach and stronger throw, faster reflected bullets, and the Shift pull (enemies stop in front of the hero stunned and unhurt, from any direction, far ones and bullets untouched, the coin pulled in, pulled enemies crashing). I broke the force falloff, the field boost, the pull and the bullet swallowing on purpose to confirm each is caught. Two older tests were adjusted to the new numbers (the throw is long enough to reach the far wall now, so that test stands near the left wall).
- Pass 6 tests: the balance file (the shipped one parses; no field is left at zero; a mistyped key, a missing key, a negative number, a zero health, a wrong schema, a chance above 1, a wind-up below the floor, an unknown elite, a move without its table and the reverse, a power costing more than the bar, and broken TOML are each rejected with a message naming the problem; all problems are reported together; a file on disk overrides the built-in one; changing a number changes the game); bullets, thrown items and missiles bent toward a black hole or away from a white one, and not at all beyond the edge, a bullet aimed at a white hole turned back; one elite per room holding the key, few enemies, the three kinds in order; the room staying locked until the elite falls and the key is taken, the key alone not being enough, the door leading on with a heal and a moment of grace, a hero inside a wall unable to use it, the key drifting to the hero and a far key staying put; every elite fighting 1800 frames of mixed input without breaking; every move being announced before it lands, the missile barrage count, fan, speed and cooldown, missiles flying straight until armed, turning at their limited rate, reaching a still hero, being dodged by a dimension shift, stopped by the coin and sent back by Momentum; the slash hitting after its wind-up and missing a sidestep or a hero in a wall; the dodge attack (crouch in place, untouchable dash, second warning, damage); the jump (long crouch, no dodge or block or stun, the leap height, the shockwave radius, open while recovering); blocking taking a quarter of the damage, a kicked elite guarding, a dodge making it untouchable and then not, an elite dodging a thrown item that would hit and not dodging over and over; elites being heavy; the gunner's burst; the key dropping where the elite fell and ordinary enemies dropping none; the stronger gravity and the core crush. I broke the projectile pull, the dodge immunity, the door's key rule and the wind-up floor on purpose to confirm each is caught. One older test was removed (automatic room advance) and a few gravity tests were adjusted to the new field size.
- Pass 7 tests: the elite health cut; each synergy multiplier alone and stacked with the cap, thrown items getting it, crashes not; the post-shift charge and its expiry; the stronger chain, blast and crush numbers; a black hole setting up a kick; shifting just before a melee swing, a bullet and an elite slash counting as dodges, and an attack on the empty spot long after the shift not counting; Momentum filling the ult for a throw, a pull, several targets and a reflected bullet, and nothing for an empty reach; crashes feeding the hero; the aura meter filling, holding during a combo, draining without one, losing 40 when hit, capping, and multiplying regeneration, gains and the ult trickle (and giving none at zero); the dash covering its distance in the time, following the held or facing direction, the cooldown, costing nothing, giving no invulnerability, bringing a kick into range, staying in the room, refused inside a surface, and being kept through hit-stop. I broke the dodge window, the meter's decay and the synergy multiplier on purpose to confirm each is caught.
- Pass 8 tests: Momentum refunding energy and filling ult per enemy and nothing for an empty reach; the x1.6 crash for thrown, pulled and boosted enemies and the tag fading after the crash; an enemy half way out dragged to a black hole's centre in under a second, a second at the core costing at least 45 health, the field still a pocket; all missiles of a salvo in the air on the same frame, spread out, only one salvo, landing within about a second on a hero who stands still, and one missile still hurting once; the bomber lobbing an arc that lands on the hero's spot, winding up first, never more than 3 bombs at once; the bomb glowing more and blowing on its fuse, hurting the hero and enemies in the blast and not one outside, missing a hero who moved, dodged from inside a surface, thrown by Momentum and going off on an enemy, not touched by a pull, stopped by the coin without going off, passing through the hero's own coin, set off by a black hole among what it gathered and pushed by a white hole; the beam blinking, locking and hurting once, a sidestep after the lock, the coin stopping it and wearing down, a gravity field bending it (toward a black hole, away from a white one) and a black hole swallowing it and protecting the hero behind it, Momentum doing nothing to it, a shift dodging it, a stunned or thrown beamer losing its shot; the rooms getting a bomber from room 2 and a beamer from room 3 with at most 6 enemies; the balance file rejecting a fuse shorter than the flight, a blink shorter than the minimum wind-up and a lock longer than the blink. I broke the beam's coin block, its line lock, its bend, the bomb's contact blast, the pull leaving bombs alone, the crash multiplier, the energy refund and the simultaneous salvo on purpose and confirmed each is caught.
- Screenshots were taken from scripted runs for the gravity ball in flight, a black hole and a white hole, as well as the 4D shift (copies and threads, then the aftermath), the shield being pushed into an enemy and the wind-up poses, as well as the menus, every surface including the front, the shift cone grabbing enemies and bullets together, enemies sliding along the wall, and the ejected enemies slamming into the others.
- The real build was launched and ran for several seconds with audio and storage enabled without crashing.
- **Not verified by a person:** how the sounds actually sound, live key capture in the rebind screen, and how the new momentum feels in play (acceleration, deceleration and boost numbers are first guesses). Worth a manual try.

*Prepared with Claude Code (Claude Sonnet 5.5): items 1 to 8 on 2026-11-04, items 9 to 13 on 2026-11-07, items 14 to 17 on 2026-11-08, items 18 and 19 on 2026-11-09, items 20 to 25 on 2026-11-11, items 26 to 31 on 2026-11-14, items 32 to 35 on 2026-11-15.*
