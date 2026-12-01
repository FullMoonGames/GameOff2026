# Art and animation decision log

This is the record of every decision about the game's art, animation and asset pipeline: what was
decided, why, what else was considered, and exactly what to touch to change it. The technical
description of how things work now lives in [ANIMATION.md](ANIMATION.md); the license record lives
in [ASSETS.md](ASSETS.md).

## How to use this log

- **Append, never rewrite.** To change a decision, add a new entry that says `Supersedes D-0xx`, and
  set the old entry's status to `Superseded by D-0yy`. The old reasoning stays readable.
- **Number entries in order of creation** (`D-001`, `D-002`, ...). The file groups entries by topic,
  so the numbers are unique labels, not a reading order. Open questions are `O-001`, ... and move to
  a `D-` entry when answered.
- **Every entry has a "To change" line**: the files or constants that must change, so reversing a
  decision is a checklist, not an investigation.
- Dates are `YYYY-MM-DD`. Early entries are reconstructed from the design discussion and carry the
  date of that discussion.

**Status values:** `Decided` (settled by the owner), `Provisional` (in use, expected to be revisited
once seen in game), `Deferred` (consciously postponed), `Rejected` (considered and ruled out),
`Superseded`, `Open` (needs an answer).

---

## Strategy and scope

### D-001 Two tracks: a 2D jam build now, a true 3D game later
- **Date / status:** 2026-11-14, Decided.
- **Decision:** The GameOff 2026 submission is a roughly 30 minute 2D/2.5D tech demo in Go and
  Ebitengine. The long-term goal is a true 3D game with a roughly 5 hour campaign, sold on Steam
  for about 2 to 5 USD, using the demo as its proof of concept.
- **Why:** The jam ends about 17 days after 2026-11-14 (on or near 2026-12-01; confirm on the jam
  page), too short for a 3D game. The simulation is already 3D (`Vec3`, X across, Y deep, Z up), so
  the design and numbers carry over.
- **Alternatives:** Build in 3D from the start (too slow for the jam). Stay 2D forever (rejected by
  the owner's goal).
- **Consequences:** Assets must be reusable in 3D, which drives D-002, D-008 and D-009. The Go
  rendering and gameplay code will be rewritten for the 3D engine (see O-001); the models,
  animations, audio and data are what carries over.
- **To change:** Nothing in the repo; this is a plan. Revisit if the 3D engine choice (O-001) changes.

### D-002 3D models only, no pixel art
- **Date / status:** 2026-11-14, Decided.
- **Decision:** All characters, enemies and props come from 3D models. Pixel-art packs are not used.
- **Why:** Pixel art cannot express the 3D look the game needs, and 3D models carry straight into
  the future 3D game (D-001).
- **Alternatives:** Pixel-art character packs from itch.io (most results for "cyberpunk" and "neon"
  are pixel art); hand-drawn 2D sprites.
- **To change:** Add a new entry superseding this one and change the sources in ASSETS.md.

### D-003 Art direction: stylised, readable 2.5D, lit with neon cyberpunk atmosphere
- **Date / status:** 2026-11-08, Provisional (the neon lighting is not built yet).
- **Decision:** Aim for the readability and stylisation of Hades and Baldur's Gate, not high
  fidelity, set in a cyberpunk lab with neon lighting, bloom and strong rim light. The combat
  should feel powerful through animation, atmosphere and music.
- **Why:** Owner's stated direction. Coherent lighting and a locked palette is what makes assets
  from several packs look like one game.
- **Alternatives:** Pure neon glowing vector silhouettes (the current procedural look, kept as the
  fallback); painted 2D.
- **To change:** The look is produced in two places: Blender render settings (D-013) and the game's
  post-processing (not written yet). Palette constants are in `src/game/consts.go`.

### D-004 Solo developer with no art or music skills: reuse open assets and modify them
- **Date / status:** 2026-11-14, Decided.
- **Decision:** Use open-licensed third-party assets and customise them in Blender (recolour,
  emissive trim, edited animations) so the result is unique. Music uses online assets or simple
  tools (see O-005).
- **To change:** Not applicable; a constraint, not a choice.

### D-005 Licensing policy and the asset ledger
- **Date / status:** 2026-11-15, Decided.
- **Decision:** Only assets whose license allows commercial use and modification. No NonCommercial
  (NC) or NoDerivatives (ND) licenses, no AI-generated assets (Steam requires disclosure), nothing
  without a stated license. Every asset is recorded in [ASSETS.md](ASSETS.md) with its source URL and
  the license text saved at download time. The raw packs are never committed.
- **Why:** The goal is to sell the game, and the repository is public. Some licenses forbid
  redistributing the assets themselves, so the repo holds only derived output.
- **Implementation:** `.gitignore` ignores `art/source/` (raw packs), `art/render/` (the catalogue) and
  `art/work/` (working `.blend` files).
- **To change:** Edit `.gitignore` and ASSETS.md. Check each pack's license before committing any
  derivative of it.

### D-006 Scope of the jam demo
- **Date / status:** 2026-11-14, Decided (content amounts Provisional).
- **Decision:** Connected rooms with mechanisms to open doors, small items that drop lore, a first
  boss. About 20 to 30 minutes of play. Levels and bosses are designed around the powers.
- **To change:** See the roadmap in the project discussion; not an art decision, logged here for context.

---

## Asset sources

### D-007 Asset packs chosen
- **Date / status:** 2026-11-15, Decided.
- **Decision:**
  - **Hero and human enemies:** Quaternius *Universal Base Characters* (mesh and rig) with the
    Quaternius *Universal Animation Library* (clips).
  - **Robotic enemies and drones:** Quaternius *Sci-Fi Essentials Kit* and *Cyberpunk Game Kit*.
- **Why:** All CC0 (text confirmed in each download), glTF available, rigged, and the characters
  and animations share one 65-bone skeleton.
- **Alternatives considered:** KayKit (CC0; good animation library but not chosen, kept as a fallback
  source for extra clips). See D-023 to D-026 for the rejected packs.
- **To change:** Update ASSETS.md and the file paths in `art/scripts/`.

### D-023 Rejected: monogon voxel packs
- **Date / status:** 2026-11-15, Rejected.
- **Why:** The free robots are unrigged `.vox` files under CC BY-ND (no modification); only the paid
  Unity Dev Pack is animated.

### D-024 Rejected: "Neon the Cyber Hacker" (Grigory_Petrov)
- **Date / status:** 2026-11-15, Rejected.
- **Why:** Marked "AI Assisted"; Steam requires disclosure and the commercial terms are only
  "royalty-free for games".

### D-025 Rejected: Lyran starter pack, Fajrul Cyberpunk Samurai
- **Date / status:** 2026-11-15, Rejected.
- **Why:** No license stated on the page (the Samurai is also unanimated).

### D-026 Rejected: Joeycan2 cybernetic T-Rex
- **Date / status:** 2026-11-15, Rejected.
- **Why:** Marked "AI Assisted"; no premade animations.

---

## Pipeline and tooling

### D-008 Jam pipeline: pre-render the 3D models to 2D sprites in Blender
- **Date / status:** 2026-11-14, Decided.
- **Decision:** Pose and animate the 3D models in Blender, render every frame to a transparent PNG at
  the game's camera angle, and play them as sprites in Ebitengine.
- **Why:** Ebitengine draws 2D images only. The same models and animations are then reused unchanged
  in the future 3D game (D-001).
- **Alternatives:** Hand-drawn sprites (no art skill); a software 3D renderer in Go (large effort,
  no benefit later); keep the procedural stick figure (kept as the fallback and for the flat
  "pressed into a wall" look).
- **To change:** `art/scripts/render_catalogue.py` and the sprite loader in the game (not written yet).

### D-009 Interchange formats
- **Date / status:** 2026-11-15, Decided.
- **Decision:** Treat glTF 2.0 (`.glb` / `.gltf`) as the interchange format. Working scenes are
  Blender `.blend` files in `art/work/`.
- **Why:** glTF is read by Godot, Unity and Unreal alike, so it survives the engine choice (O-001).

### D-010 Blender 5.3 run headless from scripts
- **Date / status:** 2026-11-16, Decided.
- **Decision:** Blender 5.3.0 at `C:\Program Files\Blender Foundation\Blender 5.3\blender.exe`.
  Batch work runs as `blender --background --python <script> -- <args>`; scripts live in
  `art/scripts/`. Blender's Python API changes between versions, so a Blender upgrade may need script
  fixes (actions use slots from 4.4 onward).
- **To change:** Update the path in the run commands in ANIMATION.md.

### D-011 Use the animation file without root motion
- **Date / status:** 2026-11-16, Decided.
- **Decision:** Use `UAL1_Standard.glb` (root motion off), not `UAL1_Standard_RM.glb`.
- **Why:** The game moves the hero itself; baked root motion would double-move the sprite.
- **To change:** Point `render_catalogue.py` at the `_RM` file and handle the root bone in the game.

### D-012 How the clips are applied to the hero
- **Date / status:** 2026-11-16, Decided (technical).
- **Decision:** The hero and the animation file have the identical 65 bone names, so clips apply
  directly. In Blender the animation file is imported first, its clips kept (fake user), its mannequin
  deleted, then the hero imported so his armature takes the free object name `Armature`, which
  matches the clips' slot name `OBArmature`.
- **Gotcha recorded:** The glTF importer leaves the armature in quaternion rotation mode, so setting
  `rotation_euler` is silently ignored. The script sets `rotation_mode = "XYZ"` first (found on
  2026-11-19: all five directions had rendered identically).

---

## Render specification

All of D-013 to D-019 are `Provisional`: they are the first settings, to be judged once the catalogue
is seen in game. Changing any of them means re-rendering (see "Re-rendering" in ANIMATION.md).

### D-013 Blender render settings
- **Date / status:** 2026-11-19, Provisional.
- **Decision:** Workbench engine, studio lighting, texture colour, a dark object outline, anti-aliasing
  level 8, transparent background, PNG RGBA.
- **Why:** Fast (about 0.1 s per frame), works headless without a GPU context, and lighting is
  consistent across directions. Gives a clean readable base before the neon look is added.
- **Alternatives:** EEVEE with a toon shader and emissive trim (the eventual neon look; slower and
  needs GPU in headless); Cycles (far too slow).
- **To change:** `sh.*` and `sc.render.*` lines in `render_catalogue.py`.

### D-014 Camera
- **Date / status:** 2026-11-19, Provisional.
- **Decision:** Orthographic camera at 28 degrees above the horizon, looking along the game's +Y
  (toward the back wall), aimed at 0.9 m height.
- **Why:** A moderate pitch shows the figure standing up like Hades-style billboards. The game's own
  projection (`persp` and `project` in `src/game/render.go`) is an oblique mapping, not a true
  camera, so the sprite is drawn upright and only scaled by depth.
- **To change:** `ELEVATION` in `render_catalogue.py`; the in-game scale and anchor come from the manifest.

### D-015 Frame size and scale
- **Date / status:** 2026-11-19, Provisional.
- **Decision:** 160 x 160 px frames covering 2.6 m, so 61.5 px per metre; the 1.82 m hero is about
  112 px tall in the frame. In game he is drawn at about 60 to 92 px (hero height 80 units times the
  depth scale), so the art is sharper than it is shown.
- **Why:** Leaves room for rolls, kicks and death poses without cropping, and for scaling up later.
- **To change:** `FRAME` and `VIEW_M` in `render_catalogue.py`.

### D-016 Directions: render five, mirror three
- **Date / status:** 2026-11-19, Provisional.
- **Decision:** Render S (facing the camera), SE, E, NE, N. The game mirrors them for SW, W, NW.
- **Why:** Cuts render time, disk and memory by 37.5 percent against all eight.
- **Known cost:** Mirroring swaps handedness: a right-handed punch becomes left-handed on the west
  side. Revisit if this is noticeable (render all eight by adding entries to `DIRS`).
- **To change:** `DIRS` in `render_catalogue.py` plus the mirroring in the viewer and game.

### D-017 Frame sampling
- **Date / status:** 2026-11-19, Provisional.
- **Decision:** The animation file runs at 24 fps. Clips of 40 frames or fewer render at 24 fps; longer
  ones render every second frame (12 fps).
- **Why:** Combat clips are short and need full smoothness; long loops such as idles and sitting
  poses do not, and halving them keeps render time and memory down.
- **To change:** `LONG_CLIP` in `render_catalogue.py`.

### D-018 Render everything first, choose afterwards
- **Date / status:** 2026-11-19, Decided (by the owner).
- **Decision:** Render the entire animation library (all 43 clips) and review it in a viewer and in
  game before deciding which clips to use or edit. No animation is edited until then (see D-020).
- **Output:** `art/render/`, git-ignored (about 100 MB). Only the clips chosen for the game are
  packed and committed later.

### D-019 Resumable rendering
- **Date / status:** 2026-11-19, Decided.
- **Decision:** The renderer skips frames that already exist so an interrupted run can resume.
- **Gotcha:** Changing any render setting does NOT re-render existing frames. Delete `art/render/`
  (or the clip folder) first.

---

## Animation content

### D-020 Edit the animations only after reviewing the catalogue
- **Date / status:** 2026-11-19, Decided (supersedes the earlier intent to edit straight away).
- **Decision:** The owner wants more impact in the hero's motions, but edits wait until all clips have
  been seen in game. Edited clips will be copies prefixed `HERO_`; the originals are never changed.
- **Ideas parked until then:** shorter wind-ups, held contact frames, exaggerated contact poses, faster
  recovery, snappier curves; plus effects done in code (hit-stop, shake, squash, trails).

### D-021 Stock clips are far slower than the game's actions
- **Date / status:** 2026-11-19, Open consequence of D-018 (an observation, not yet a decision).
- **Update 2026-11-19:** the kick and dash rows are overtaken by D-030 (no kick, no roll) and D-032 (glide).
- **Observation:** Kick cooldown is 0.18 s, throw 0.15 s, dash 0.13 s, while `Punch_Cross` lasts about
  1.0 s and `Roll` about 1.5 s. See "Timing mismatch" in ANIMATION.md for the options.

### D-022 Procedural figure stays as the fallback
- **Date / status:** 2026-11-19, Decided.
- **Decision:** The existing glowing procedural figure in `src/game/render.go` is not deleted. It is
  still used for the flat silhouette pressed into surfaces, and as the fallback if a sprite is missing.

### D-027 The catalogue viewer is a standalone tool, not part of the game
- **Date / status:** 2026-11-19, Decided.
- **Decision:** `src/cmd/animcat` (own `main` package, same Go module) reads `art/render/` from disk at run
  time. It shows an overview of every clip and a detail view with turnaround at the game's real size,
  speed control and frame stepping.
- **Why:** The owner wants to see all clips before choosing. A separate tool needs no changes to the game
  code, loads from disk without embedding 100 MB, and cannot break the game build.
- **Alternatives:** A debug screen inside the game (planned later, once the sprite loader exists; D-018).
- **To change:** `src/cmd/animcat/main.go`. Run instructions: ANIMATION.md section 6.2.

### D-028 Every art decision is logged here and the spec is kept current
- **Date / status:** 2026-11-19, Decided (owner's instruction).
- **Decision:** All decisions about animation, art and the asset pipeline go into this log with the reason,
  alternatives and a "To change" line, and ANIMATION.md is updated in the same change as the work it
  describes. Reviewed clips, edits to clips and changes to render settings each get an entry.
- **Why:** So that changing or reversing a choice later is quick and does not depend on remembering why.

### D-029 The hero's move set: five skills, a dodge and an ultimate
- **Date / status:** 2026-11-19, Decided (owner's description). The mapping to game keys and powers is my
  reading of the code and is marked as such.
- **Decision:** The hero's animated actions are exactly these. Everything else (idle, move, hurt, death,
  interact) is ordinary locomotion and reaction.

  | # | Skill (owner's words) | Game power (code) | Key | Motion |
  |---|---|---|---|---|
  | 1 | A swipe of the hand toward where he wants to go, or toward the enemies | `powers.dimension` (shift space; `shiftSpace`, `inShiftCone`) *(my inference)* | Space | One open-handed sweep |
  | 2 | Push / pull: a stylish wave of the hand | `powers.momentum` (push; Shift held = pull) | 2 | Wave outward, wave inward |
  | 3 | Coin shield: throws a coin | `powers.size` (the oversized coin) | 3 | A coin toss |
  | 4 | Black / white hole: one hand makes a ball that hovers forward | `powers.gravity` (Shift = white hole) | 4 | Conjure, hold, release |
  | D | Dodge: Bloodborne-style, no roll; a glide with boxing footwork | `hero.dash` | C | Glide with lean and footwork |
  | U | Ultimate (time stop): only punches, a strong punch in the manner of Paul Phoenix | `powers.time` | 5 | A heavy single punch |

- **Why:** Defines the animation work. The stock library is sized for a different move set (kicks, rolls,
  guns), so this tells us what to look for and what is missing.
- **Consequences:** No kick and no roll clips are needed (D-030). Three of the six motions have no matching
  stock clip (coin toss, glide, the big punch); see D-031 to D-033.
- **To change:** Edit the table here with a new `Supersedes D-029` entry, then the mapping in
  ANIMATION.md section 10.

### D-030 No kicks and no rolls, so the Universal hero stays
- **Date / status:** 2026-11-19, Decided (follows from D-029). Resolves O-004.
- **Decision:** The hero is the Universal Base Character with the Universal Animation Library (D-007
  stands). The Cyberpunk Game Kit `Character` is no longer a hero candidate: its advantages were `Kick_Left`,
  `Kick_Right` and `Roll`, none of which the move set uses. It stays in the ledger for robot references.
- **Also overtaken:** the kick and dash rows of the timing table (D-021 and ANIMATION.md section 9). The
  dash is now a glide (D-032), not a roll, so the roll's 12x length problem goes away.
- **Alternatives:** Cyberpunk `Character` as hero (2.36 m, different 25-bone rig, cannot take the Universal
  clips, so we would lose the casting clips we need).
- **To change:** Supersede this entry; render the Cyberpunk `Character` (ANIMATION.md section 14).

### D-031 Provisional clip plan for the five skills
- **Date / status:** 2026-11-19, Superseded by D-034 (the owner then described the actual motions; the
  "Fit" column below still records how well each stock base clip suits). Was: Provisional, chosen from clip
  names and lengths, not yet judged in the viewer or the game (D-020). Each row says whether an edit is likely.

  | Skill | Base clips (stock) | Fit | Edit likely? |
  |---|---|---|---|
  | 1 Swipe | `Sword_Attack` (a sideways swing; no sword in hand, so it reads as a sweep), alternative `Spell_Simple_Shoot` | Fair | Probably: shorten, hand open |
  | 2 Push | `Spell_Simple_Shoot` | Good | Maybe |
  | 2 Pull | `Spell_Simple_Shoot` played in reverse, or `Spell_Simple_Enter` | Unknown | Maybe: a real pull gesture |
  | 3 Coin toss | None. Nearest: `PickUp_Table` (hand reaches), `Pistol_Shoot` (arm extends) | Poor | **Yes: new `HERO_CoinToss`** (thumb flick, hand up and open) |
  | 4 Hole | `Spell_Simple_Enter` (raise hand), `Spell_Simple_Idle_Loop` (hold the ball), `Spell_Simple_Shoot` (send it forward) | Good | Probably not |
  | D Glide | None (see D-032) | None | **Yes, or code-driven** |
  | U Punch | `Punch_Cross`, alternative `Punch_Jab` (see D-033) | Fair | **Yes: new `HERO_DeathPunch`** |

- **Why:** Skills 2 and 4 are casting gestures and the library has a complete cast set (enter, shoot, exit,
  idle). Skills 1, 3 and the ultimate need authored or edited motion.
- **Note:** The coin, the ball and the shockwaves are drawn by the game's code, not baked into the hero
  sprite; the hero only needs the hand motion that sells them.
- **To change:** The state-to-clip table in ANIMATION.md section 10 (and later the data file the loader
  reads). New or edited clips go in the table of ANIMATION.md section 12, each with its own D- entry.

### D-032 The dodge is a code-driven glide, not a rolled clip
- **Date / status:** 2026-11-19, Partly superseded by D-040 on 2026-11-20: the code-driven slide stays, but
  the boxer's-guard pose base is dropped (it looks like effort). Was: Provisional.
- **Decision:** The dodge slides the hero along the ground over the dash's 0.13 s (`hero.dash`), with a
  lean in the travel direction, a slight squash and stretch, and afterimages, all in code. A held pose is
  used for the body: first try a guard-stance frame from `Sword_Idle` or `Crouch_Idle_Loop`, with the
  sprite tilted. If that does not read as boxing footwork, author `HERO_Glide` (weave or slip, a few
  frames) in Blender.
- **Why:** A glide covers more distance than any step clip can play in 0.13 s, so a clip would be mostly cut
  off anyway. Sliding with a pose avoids the timing mismatch (D-021) entirely, and the neon afterimage trail
  suits the setting.
- **Alternatives:** Retiming `Roll` (the owner ruled rolls out); the Cyberpunk strafe runs (other rig).
- **To change:** The dash drawing code (planned `sprite.go`) and ANIMATION.md section 10.

### D-033 The ultimate's punch may have a long wind-up
- **Date / status:** 2026-11-19, Superseded by D-036 (the ultimate is a chain of one punch per enemy, so
  a long wind-up per punch does not fit; the weight comes from impact frames instead).
- **Decision:** In the time stop the world is frozen, so the hero's punch is not bound by the game's 0.25 s
  wind-up rule for enemies or by the 0.15 s cooldowns. A slow, readable wind-up, a held contact frame and
  a hard follow-through are acceptable, and give the "Paul Phoenix" weight the owner wants. Base: `Punch_Cross`
  (1.0 s), edited into `HERO_DeathPunch`: a deeper twist and pull-back, then an explosive strike, 2 to 3
  contact frames held, a slow return. Quick `Punch_Jab` and `Punch_Cross` may be used for the chain of
  strikes between the finishing blow, if the ultimate hits several targets.
- **Why:** The cost of a long animation is nothing when time is stopped, and the anticipation is where the
  weight of a strike comes from.
- **To change:** The clip, its playback rate, and the ultimate's timing in `balance.toml` `[powers.time]`.

### D-034 The animation brief for each skill
- **Date / status:** 2026-11-19, Decided (owner's description of how the animations should work). Refines
  the "Motion" column of D-029 and supersedes D-031.

  | Skill | What the animation shows (owner) | What it needs |
  |---|---|---|
  | 1 Swipe | A swiping motion of one hand; **the other hand is in his pocket** | No stock clip has a hand in a pocket: a pose layer on a swing (D-035) |
  | 2 Push / pull | **Both hands flexed out to his sides**, as if shoving things in opposite directions. The ability applies while he holds that pose, then **he puts his hands in his pockets** | A new two-part clip: arms out and hold (the effect fires here), then hands into pockets. Pull is undescribed (O-009) |
  | 3 Coin shield | **He tosses a coin** in the direction it will go | A new coin-toss clip, played facing the cast direction; the coin itself is drawn by the game |
  | 4 Black / white hole | **One hand held out in the direction of the attack; the attack comes out of that hand** | Close to `Spell_Simple_Shoot` (one arm out); the earlier "conjure, hold, release" plan is dropped |
  | 5 Ultimate | **He stops time, teleports to the enemies and punches each enemy once**, with **strong impact frames** | A stop-time gesture, a short punch clip built around impact frames, and the teleport (D-036, D-037) |
  | Dodge | Not rolled; a glide with boxing footwork | Unchanged (D-032) |

- **Why:** The hero's character is a calm, almost bored reality warper: the hands in the pockets are his
  signature, and the power does the work. The animation sells attitude first and effort second.
- **Consequences:** Hands-in-pockets is a recurring motif, so it becomes a reusable technique (D-035) and
  raises a question about his default stance and outfit (O-010).
- **To change:** A new `Supersedes D-034` entry; update ANIMATION.md section 10.1 and the planned-edit table
  in section 12.

### D-035 Hands in pockets: a pose layer applied over stock clips
- **Date / status:** 2026-11-19, Provisional (technique not yet tried).
- **Decision:** Make one reusable pose for the off-hand: shoulder, upper arm, forearm, hand and finger bones of
  one arm set to a "hand in pocket" rotation. Apply it to a copy of a clip as a constant override on those
  bones across all frames, bake the result, and save it as the `HERO_` clip (ANIMATION.md section 12).
  The same pose, one per arm, gives "both hands in pockets" for the rest of Skill 2.
- **Why:** The library has no pocket pose, but only the arm bones differ, so the pose can be set once and
  reused on any clip rather than hand-animated each time. The rest of each stock clip is untouched.
- **Known risks:** (1) The base hero wears only black shorts (O-003), so "pockets" are the shorts' pockets
  until an outfit exists. (2) The west half of the sprites is a mirror (D-016), so it swaps which hand is in
  the pocket and which swipes; if that is visible or objectionable, render all eight directions (section 14).
  (3) A constant arm pose can look stiff with a swinging body: the torso may need a counter-motion.
- **Alternatives:** Hand-animate each clip's arm (slow, inconsistent); accept a loose off-arm hanging at his
  side (loses the character beat the owner described).
- **To change:** The pose values and the bone list (to be saved in `art/scripts/`), and which clips use the
  layer, in ANIMATION.md section 12.

### D-036 The ultimate is a teleporting chain: one punch per enemy
- **Date / status:** 2026-11-20, Superseded by D-043: the owner confirmed the ultimate is multiple copies of
  the hero, not one teleporting body, so the gameplay change it proposed (O-008) is not wanted. Was: Decided
  on 2026-11-19 (owner's description), superseding D-033; the gameplay change it implied was never made.
- **Decision:** Sequence: (1) a stop-time gesture, (2) for each enemy in turn he blinks to a spot beside it,
  facing it, and punches it once, (3) he returns. Each punch is short and built around impact frames
  (D-037), not around a long wind-up, because the whole chain has to stay brisk when there are several
  enemies. Clips: `HERO_TimeStop` (the gesture; base `Spell_Simple_Enter`, or a snap or hand-raise) and
  `HERO_TimePunch` (about 8 to 10 frames at 24 fps; base `Punch_Cross` or `Punch_Jab`).
- **Why:** This is the owner's described ultimate. The dramatic weight comes from the strike pose and the
  freeze at contact, which cost almost no time.
- **What the current code does instead:** `castTime` (`src/game/powers.go`) puts a clone of the hero beside
  **every** enemy at once, `appear_time` 0.25 s, then `strike_interval` 0.09 s, total `duration` 1.5 s. One
  hero teleporting between enemies in sequence is different gameplay. See O-008.
- **To change:** `Supersede` with a new entry; the clips; `[powers.time]` in `balance.toml` and the code.

### D-037 What "impact frames" means, and which part is animation and which is code
- **Date / status:** 2026-11-19, Partly superseded by D-041 on 2026-11-20: the "exaggerated extreme pose" and
  the in-clip list below are replaced; the code-side effects stay. Was: Provisional. Applies first to Skill 5
  and, at lower intensity, to the rest.
- **In the clip** (at 24 fps, one frame is 0.042 s): (a) 1 to 2 frames of anticipation; (b) the strike in 1 or 2
  frames with an exaggerated extreme pose (fist past natural reach, torso twisted, back foot lifted);
  (c) the contact pose **held for 2 to 3 frames** (0.08 to 0.125 s); (d) a short overshoot and a fast settle.
- **In code:** hit-stop (freeze the hero and the target for about 0.05 to 0.08 s at contact), a one-frame white
  or neon flash of the hero and enemy sprites, screen shake, a shockwave ring, enemy knockback with lift,
  and afterimages along the teleport path. These are listed in ANIMATION.md section 11 item 6.
- **Why:** Impact is read from contrast in time: a very short strike followed by a held, exaggerated pose and
  a freeze. Stock punches (0.9 to 1.0 s) are too even in pace to read this way (D-021).
- **To change:** The frame counts above; the hit-stop and flash constants once they exist in code.

### D-038 The closest stock motions, reviewed on rendered frames
- **Date / status:** 2026-11-20, Partly superseded the same day: the `Jump_Loop` arms for Skill 2 are dropped
  (D-042), the boxer's guard for the dodge is dropped (D-040), and `Punch_Cross` needs checking against the
  rule of cool (D-039, D-041). The rest of the review stands. Was: Provisional (a review of frames, not yet
  of the clips in motion or in game).
  Updates the base clips named in D-031 and D-032. Method: contact sheets of 8 frames per clip, cropped and
  enlarged (`art/scripts/contactsheet/main.go`; images in `art/work/sheets/`, git-ignored).
- **Finding:** No clip has a hand in a pocket, but several are close in motion. The off-hand in most casting
  and reaching clips already hangs near the hip, so the pocket pose (D-035) is a small change for them.

  | For | Closest stock motion | What it looks like | What is missing |
  |---|---|---|---|
  | 1 Swipe | `Sword_Attack` (lateral sweep); `Spell_Simple_Enter` (one arm rising from the hip) | Sword_Attack is a deep two-armed lunge, far too big and heavy; Enter is one arm only | A small one-handed lateral sweep; off-hand into pocket |
  | 2 Shove | **`Jump_Loop`** and the second half of `Jump_Start`: both arms flung wide, hands clawed | Exactly the "both hands out to the sides" shape, held, with fingers flexed. The legs are tucked (airborne) | Legs on the ground: take the **arms** from Jump_Loop and put them on a standing clip (D-035 technique used the other way round). The close-in of hands to pockets after the hold |
  | 3 Coin toss | `PickUp_Table` (hand lifts to waist height, palm near the belly); `Interact` | A small waist-height hand gesture, the nearest to a flick | A thumb flick and an upward throw; off-hand in pocket |
  | 4 Point shot | **`Spell_Simple_Shoot`**: one arm held out, the other at the hip. `Spell_Simple_Enter` is the raise into it | An almost direct match. Shoot is mostly a hold (the arm is out for all 13 frames); the motion is in Enter | Little. Optional: the off-hand into the pocket |
  | 5 Punch | **`Punch_Cross`**: guard, wind-up, a hard cross with the torso turned to show his back, recovery. `Punch_Jab` is the quicker, lighter version | A readable strong punch with good rotation | Shortening and the held contact frames (D-037) |
  | 5 Stop-time gesture | `Interact` (one hand pushed out and pointed); `Spell_Simple_Enter` | Plausible | A snap or raised-hand beat |
  | Dodge guard stance | The first frames of `Punch_Jab` and `Punch_Cross` (fists up, weight on the front foot) | A boxer's guard, which suits "boxing footwork" | Replaces the `Sword_Idle` and `Crouch_Idle_Loop` guess in D-032 (not yet viewed) |

- **Not useful:** `Push_Loop` (both hands pushing forward, crouched, not to the sides), `Idle_Talking_Loop`
  (small gesturing hands in front of the belly), `Dance_Loop`, `Hit_Chest`.
- **Technique added:** the pose layer of D-035 also works as "copy these bones from clip A onto clip B"
  (arms from `Jump_Loop` onto a standing idle for Skill 2).
- **To change:** Revise after viewing the clips in the viewer; edit the table in ANIMATION.md section 10.1.

### D-039 Design rule: the rule of cool. He breezes through it
- **Date / status:** 2026-11-20, Decided (owner's rule). It governs every hero animation and overrides
  anything earlier that conflicts (see "What it overrides").
- **The rule:** The hero never looks like he is trying. He is calm and economical, as if what is thrown at
  him is a minor inconvenience, and the **power does the work, not the body**.
- **In practice (the checklist for any hero clip):**
  1. No exaggerated motion: no jumping, no lunges, no deep stances, no big torso twists, no flailing arms.
  2. Small, short, relaxed movements. Arms stay close to the body unless a skill needs them out, and then only
     as far as the skill needs.
  3. No tension: no clenched fists, no clawed or splayed fingers, no strained faces or shoulders, no
     guard stances.
  4. The free hand is relaxed or in a pocket (O-010).
  5. Impact is shown by the **world reacting** (enemies flung, shockwaves, flashes, freezes), not by
     the hero straining (D-041).
  6. Enemies may strain, wind up and look effortful: that contrast is the point. The rule is for the hero.
- **Technique added:** *Amplitude scaling.* To calm a stock clip, blend its pose toward the idle pose by a
  percentage (copy the pose difference from idle, multiply it by a factor below 1, apply it to the clip). This
  works on a whole clip or on selected bones only. Provisional; not yet tried (Blender).
- **What it overrides:** the exaggerated strike pose in D-037 (now D-041); the `Jump_Loop` arms in D-038
  (now D-042); the guard stance in D-032 and D-038 (now D-040); the `Sprint_Loop` as the movement clip in
  ANIMATION.md section 10.2 (an effortful sprint; see O-011); and a doubt about `Punch_Cross` (a big
  torso turn), to be checked in the viewer.
- **Why:** The owner's fantasy is an effortless reality warper. Effort in the body would contradict it.
- **To change:** Supersede this entry. Every hero clip in ANIMATION.md section 12 is reviewed against it.

### D-040 The dodge is a small glide with the arms down
- **Date / status:** 2026-11-20, Decided (owner's description: an Ali-style dodge). Supersedes the pose
  base of D-032.
- **Decision:** A short, quick glide along the ground, upright and relaxed, with the arms hanging down and
  no guard. The body sways a little, as in Muhammad Ali's dodges (a slight lean back and away), and
  the feet barely seem to move. It is done in code on a held relaxed pose: the `Idle_Loop` stance (arms
  down) with a small tilt or sway of the sprite, a slight squash and stretch, and an afterimage or two. No
  new clip is needed unless the sway looks wrong, in which case `HERO_Glide` is a few frames of lean.
- **Why:** The guard stance makes it look like effort (D-039). A glide with the arms down looks like
  he simply is not there when the attack lands.
- **Alternatives:** The boxer's guard (rejected, effort); a roll (rejected earlier, D-029).
- **To change:** The dash drawing code (planned `sprite.go`); the held pose and the tilt amount; the clip row in
  ANIMATION.md section 10.1.

### D-041 Impact comes from timing and the world, not from the hero's posture
- **Date / status:** 2026-11-20, Provisional. Supersedes the in-clip part of D-037.
- **Decision:** The ultimate punch (and the other strikes) is **compact and casual**: one frame of anticipation
  at most, a very fast strike, the fist stopping at its natural reach, the body upright, a short **hold of 2
  to 3 frames** at contact, and a relaxed return. No wide wind-up, no extreme pose. The impact is made by
  everything around the hero: hit-stop (about 0.05 to 0.08 s), a one-frame white or neon flash, screen shake, a
  shockwave ring, the enemy flung with lift, afterimages along the teleport path. Those were already
  planned in D-037 and stay.
- **Why:** D-039. A strong punch from a man who barely moves reads as more powerful than a big swing.
  The contrast (calm figure, violent result) is the "rule of cool".
- **Open:** whether `Punch_Cross` (big torso rotation) is too much effort even after shortening, or whether
  `Punch_Jab` (smaller) with a short hold is better. Judge in the viewer.
- **To change:** The frame counts, the clip choice and the code-side constants.

### D-042 Skill 2: a standing shove, from a relaxed stance, not the `Jump_Loop` arms
- **Date / status:** 2026-11-20, Decided in principle (owner: "we do not jump"); the pose itself is to be
  authored. Supersedes the `Jump_Loop` base in D-038.
- **Decision:** Both hands go out to his sides from a relaxed standing posture, hands open and palms outward,
  as if he is pushing things apart without effort. It is held while the effect applies, then his hands go
  into his pockets. The arms move only as far as the effect needs (D-039): elbows bent, forearms out, not
  flung wide, fingers loose, not clawed. The legs stay as in `Idle_Loop`.
- **Source:** No stock clip has this, and `Jump_Loop` is a jump with a clawed, tense pose. The pose is
  authored on the arm bones of an `Idle_Loop` copy (D-035 technique), with amplitude scaling if borrowing
  from any other clip.
- **To change:** The authored pose in `HERO_Shove`; ANIMATION.md sections 10.1 and 12.

### D-043 The ultimate is a 4D shift: several copies of the hero, all throwing the same punch
- **Date / status:** 2026-11-20, Decided (owner). Supersedes D-036; resolves O-008.
- **Decision:** The ultimate is the game's representation of a **4D shift**: *the existence of multiple
  entities plus control of the time dimension*. Time stops, copies of the hero exist beside the enemies, and
  **every copy plays the same animation: one single, high-impact punch with huge damage.** This is what the
  game code already does (`castTime` and the `Blitz` clones in `src/game/powers.go`; `[powers.time]` in
  `balance.toml`: `appear_time` 0.25 s, `strike_interval` 0.09 s, damage 46, knockback 780, lift 300), so no
  gameplay change is needed for the structure.
- **Animation consequences:** One clip, `HERO_TimePunch`, drives every copy (the frames are shared, so the
  memory cost does not grow with the number of copies). The hero's real body does the stop-time gesture
  (`HERO_TimeStop`). The punch is compact and relies on timing and the world's reaction (D-041).
- **Ideas, not decided:** the copies could be tinted or slightly translucent to read as "other
  versions of him"; they could be offset in time by a few frames so the volley ripples; the real body could
  just stand with his hands in his pockets while the copies work (fits D-039). To try in game.
- **Why:** It is the owner's design for the ultimate; the earlier "one hero teleporting" reading was mine.
- **To change:** `HERO_TimePunch` and the copy rendering in `src/game/render.go` (the `Blitz` clones);
  timing in `[powers.time]`.

### D-044 Push and pull share one animation
- **Date / status:** 2026-11-20, Decided (owner). Resolves O-009.
- **Decision:** Momentum's push and its Shift-pull both play `HERO_Shove` (D-042): both hands out to the sides,
  held while the effect applies, then into the pockets. The difference between pushing and pulling is shown by
  the effect (which way things move), not by the pose.
- **To change:** Add a second clip and a state in the clip table; ANIMATION.md section 10.1.

### D-045 The hero's look: hoodie or glasses, and a cool jacket outfit
- **Date / status:** 2026-11-20, Decided as a direction (owner's plan); the exact design and how to
  make it are open (O-014). Partly resolves O-003 and O-010.
- **Decision:** The hero gets clothes in place of the base model's bare chest and black shorts: **a hoodie
  or glasses, and a cool jacketed outfit** (the owner's words: "a cool jacketed dress"). Both a hoodie and a jacket have pockets, which
  makes the hands-in-pockets motif (D-034, D-035) natural.
- **Consequences:** The pocket pose should be finalised *after* the outfit is chosen, because pocket positions
  move with the garment. Clips can be prototyped on the base body first. Clothes must follow the rig (skinned to the
  65-bone skeleton) so every Universal clip still works. Hoods and jacket flaps may need extra bones or
  cloth-like swing (not planned).
- **To change:** The model and its textures; ASSETS.md for any new asset's license; re-render everything
  (ANIMATION.md section 6.1).

### D-046 No kick and no throw animations; the hero avoids close combat except in the ultimate
- **Date / status:** 2026-11-20, Decided (owner). Resolves O-007.
- **Decision:** The hero has no kick and no throw animation, and no basic melee. His only close combat is the
  ultimate's punch (D-043). His other actions are the five skills and the dodge (D-029).
- **Not an animation matter, noted for the gameplay side:** `Hero.kick` and `Hero.throw` and the "direct hits
  (kick, throw, chain strike)" synergy rules in the code still exist. Whether to remove or rename them is a
  separate gameplay decision. Until then they are drawn with the existing procedural limbs and need no clip.
- **To change:** A new `Supersedes D-046` entry if basic attacks return.

### D-047 He just walks; the dodge is a glide
- **Date / status:** 2026-11-20, Decided (owner). Resolves the clip question of O-011; the speed question
  becomes O-012.
- **Decision:** Movement is a **walk**, never a run or sprint. The dodge is the glide (D-040). Candidates for the
  walk clip: `Walk_Loop` and `Walk_Formal_Loop` (upright, stiff), to be compared in the viewer; amplitude
  scaling (D-039) and a hands-in-pockets variant (O-013) are possible refinements.
- **Why:** D-039: a walk looks effortless; a sprint does not.
- **To change:** The movement row in ANIMATION.md section 10.2 and the clip table.

### D-048 Idle and walk: stock clips for the jam, hands in pockets as the final vision
- **Date / status:** 2026-11-20, Decided (owner). Resolves O-013 for idle and walking.
- **Decision:** The owner is happy with either look (hands in pockets, or a restyled idle and walk), and calls
  the hands-in-pockets look the **final vision**. Because of the jam deadline (about 2026-12-01, 11 days away
  at the time of writing), the build uses **what is readily available now: the stock `Idle_Loop` and `Walk_Loop`
  (or `Walk_Formal_Loop`), unedited.** The arms hang and swing naturally, which already fits the rule of cool (D-039).
- **Later (final game):** Idle and walk get the pocket pose (D-035), as a pose layer on the stock clips. Switching
  is a change to the state-to-clip table plus the edited clips; nothing else depends on it.
- **Watch for:** The skills (Skills 1, 3 and the end of 2) put a hand in a pocket. With a stock idle the hand
  would snap from hanging to pocketed at the start of a skill. For the jam, accept a quick blend, or skip the pocket in
  skill clips (D-049) until the pocket pose exists. The pose layer tool might make the idle and walk variants cheap;
  if it does, reconsider this entry.
- **Why:** Cheapest path to a hero that moves correctly in game, with the character beat added back as time allows.
- **To change:** The idle and move rows in ANIMATION.md section 10.2; add `HERO_Idle` and `HERO_Walk` with the
  pocket pose.

### D-049 Jam build: play everything with stock placeholders first, replace with edited clips later
- **Date / status:** 2026-11-20, Provisional (my plan, following from D-048 and the deadline; owner to confirm).
- **Decision:** Build the sprite loader and put the hero in game using stock clips for **every** state first. The
  edited `HERO_` clips (D-034 to D-042) then replace them one at a time in order of value for the least work. The state-to-clip table is
  data (ANIMATION.md section 11), so a replacement needs no code change. The tiers are in ANIMATION.md section 10.3.
- **Why:** Seeing the hero in game is what the owner asked for from the start (D-020). A guaranteed playable
  version by the deadline beats a perfect one that is half done, and the code-side effects (afterimages, flashes,
  hit-stop) carry much of the feel anyway (D-041).
- **Alternatives:** Author all seven `HERO_` clips before any in-game work (risky; nothing visible until late).
- **To change:** The tier order in ANIMATION.md section 10.3.

### D-050 Clothes and art later; use the existing animations now; changes to animations are the owner's call
- **Date / status:** 2026-11-20, Decided (owner). Standing rule.
- **Decision:** (1) The hero's clothes and other art changes (D-045, O-014) come later; the build uses the base
  model as it is. (2) The game uses the **existing, unedited stock animations** for now (D-048, D-049). (3) **If any
  animation change turns out to be needed, I tell the owner first and make no animation edit until the owner
  has looked at it.** This applies to clip edits, speed changes that alter a clip's look, and swapping a clip
  for another; code-side effects are not animation edits.
- **Why:** The owner wants to review any change to the look of the motion before it happens.
- **To change:** A new `Supersedes D-050` entry.

### D-051 How the hero sprites are built into the game
- **Date / status:** 2026-11-20, Built and verified in the running game (screenshots of idle, walk, dodge,
  Momentum, the coin and the ultimate; `go test ./...` passes). Decisions are Provisional where marked.
- **Packing (`src/cmd/packhero`):** copies the clips listed in its `clips` variable from `art/render/` into
  `src/game/assets/hero/`, cropped to a single 91 x 129 px box (the union of everything drawn, so one anchor
  serves every clip), and writes a manifest with a `contact` frame per clip. 7 clips, 705 frames, 8.5 MB.
  The `art/render/` catalogue stays out of git (D-005); only the packed clips are game assets.
- **Loading (`src/game/sprites.go`):** embedded with `go:embed assets`; `GAMEOFF_SPRITES=<folder>` overrides it
  without rebuilding (a packed folder or `art/render`). Decoded on a background goroutine, uploaded 80 frames
  per draw, so the game starts instantly and draws the procedural figure until the clips are ready (D-022). If
  the folder has no manifest (a clean checkout), the figure is used for good, so the game still builds and runs.
- **Clip table:** `heroAnim` (clips, playback rates) in `sprites.go`. State is started from the input code
  (`Hero.play`) and `damageHero`; none of it is read by the simulation, so behaviour and tests are unchanged.
- **Drawing:** scale `k = height x perspective / (hero_height_m x pixels_per_metre)`, feet anchored at the
  manifest anchor, east half mirrored for the west (D-016), a squash when pressing into a surface, a white
  blink while invulnerable, the held dodge pose with a lean and afterimages (D-040).
- **Provisional values:** walk playback 2.5x (O-012); Skill 1 1.6x; Skill 3 1.3x; kick and throw placeholders
  at 1.5x (D-046). All are numbers in `heroAnim`.
- **Open for the owner:** `src/game/assets/hero` (8.5 MB of PNG) is not in `.gitignore` and not committed. The
  packs are CC0, so committing is allowed, but it is the owner's call (D-005, ASSETS.md).
- **To change:** `heroAnim`, the `clips` list in `packhero`, then `go run ./cmd/packhero`.

### D-052 The ultimate's copies throw one punch and hold the contact frame until time resumes
- **Date / status:** 2026-11-20, Provisional. Implements D-043 and D-041 in the game; changes the previous
  behaviour (see below).
- **Before:** the copies kicked and punched repeatedly for the whole 1.5 s with a burst every 0.09 s
  (`strike_interval`); damage still arrived once, when time resumed.
- **Now:** every copy plays `Punch_Jab` once after it appears (0.25 s), reaching its contact frame (frame 5,
  0.21 s later). It **holds that pose** while time stays stopped. One impact (a burst, a ring, shake, a one-frame
  white flash on the copies) happens at contact; the blast and damage still arrive when time resumes (unchanged:
  damage 46, knockback 780, lift 300). The copies are tinted bright and cold so they stand out against the drained world.
- **Consequences:** `[powers.time] strike_interval` is no longer used (the key stays, because the balance file
  requires every key; remove it with a schema change). The hero's real body is still not drawn during the
  ultimate (as before), so the stop-time gesture is not visible yet. The held pose lasts about 1 s; whether
  to hold, or to play on into the recovery, is a taste call.
- **Alternatives:** play the whole clip through (the copies relax before the blast); shorten `duration` so the
  blast follows the punch (a balance change, the owner's call).
- **To change:** `blitzCloneSprite` and `updateBlitz` (`src/game/render.go`, `powers.go`); `Blitz` in `heroAnim`.

---

### D-053 The hero is white, the enemies are the same model in red, and enemies are sprites too
- **Superseded in part by D-062 (2026-11-29):** the model is now the hooded outfit, black for the hero and red for the
  enemies. The sizes, the tints per kind and the reasoning below still stand.
- **Date / status:** 2026-11-20, Provisional. Requested by the owner after playing the first sprite build: enemies
  looked bigger than the hero, they asked for the enemies to use the models too, the hero white and the enemies
  some other colour.
- **Decision:** the body texture of the base character is recoloured in code (`art/scripts/recolor`): the
  skin takes a colour and keeps the muscle shading, the shorts stay dark. Hero: white (245, 245, 250). Enemies:
  red (205, 55, 60). Both are rendered with the same camera as before, so they share one scale and the enemies
  are the hero's size by construction (heights come from `balance.toml`: 72 to 92 units against the hero's 80;
  the old procedural figures were drawn wider and taller than their numbers). Enemy kinds are told apart by a small tint multiplied in the game
  (`foeTint`): ranged purple-red, bomber orange, beamer cool grey-red, the three elites each their own.
- **Pipeline:** `render_catalogue.py` takes `RENDER_CLIPS` (only these clips) and `RENDER_TEX` (replace the
  body texture); output goes to `art/render_hero/` and `art/render_foe/` (git-ignored). `go run ./cmd/packhero`
  packs the hero set into `src/game/assets/hero`, `go run ./cmd/packhero -foe` the enemies into
  `src/game/assets/foe` (about 14 MB and 13 MB). The studio light renders the white model grey, so the game
  lifts the hero with a tint (`heroTint`).
- **Enemy clips (`foes.go`, all stock):** idle `Idle_Loop` (`Pistol_Idle_Loop` for gunners); walk `Walk_Loop`; run
  `Jog_Fwd_Loop`; hit `Hit_Chest` (also held while stunned or thrown); melee `Punch_Jab` over its wind-up and
  strike; ranged `Pistol_Shoot` on the shot; bomber `Spell_Simple_Enter` over the wind-up, `Spell_Simple_Shoot`
  on release; beamer `Spell_Simple_Shoot` held while it fires; duelist `Sword_Attack` (no sword in hand yet,
  so the blade line is only drawn on the fallback figure); rocketeer `Spell_Simple_Enter`/`Shoot`; gunner pistol clips.
- **Consequences:** the clip is chosen from the enemy's state and drawn at the clip's own timing, so no
  gameplay number changed. The old procedural figure is still the fallback. The packed assets are now about 27 MB.
- **To change:** the colours are the three numbers passed to `recolor` (re-render and re-pack); kind tints are
  `foeTint`; clips are `foes.go` and the `foeClips` list in `packhero`.

### D-054 The ultimate: slow wind-up, fast snap, hard impact, held contact
- **Date / status:** 2026-11-20, Provisional. Requested by the owner: the ultimate lasts longer than the
  animation, so slow the wind-up of the punch and make the punch itself faster and heavier to fill the time. This
  is a **playback timing change of the stock `Punch_Jab`; the clip file is not edited.** Replaces D-052's timeline.
- **Timeline (`duration` 1.5 s):** the copies appear (0.25 s), wind up for the rest (0.85 s, slowly, gathering
  speed), snap through the last 40% of the clip's frames to contact in `strike_time` 0.05 s, and hold the
  contact for `hold_time` 0.35 s before time resumes and the damage lands. Slow motion is smoothed by blending
  between two frames, so the wind-up does not step.
- **Impact:** at contact, on every enemy: a white impact frame (screen flash), 14 streaks bursting out, a
  streak along the punch, two bursts and two rings, a heavy shake (15), a hit and slam sound, and a brief jolt of the
  copy's body (+12% size). Damage, knockback and lift are unchanged.
- **Balance:** `strike_interval` is replaced by `strike_time` and `hold_time` (schema_version 2). The loader
  rejects values that leave less than 0.3 s for the wind-up.
- **To change:** `[powers.time]` in `balance.toml` (`strike_time`, `hold_time`, `appear_time`); the share of the
  clip used for the slow part is `snap` in `blitzPunchProgress`; the effects are in `updateBlitz` and
  `blitzImpact`. A better fix later is a longer-wind-up `HERO_TimePunch` clip (section 12).

### D-055 Villains walk or run depending on the situation; the hero's walk plays a little faster
- **Date / status:** 2026-11-20, Provisional. Requested by the owner: the walk speed looks fine with slight
  sliding, a little more animation speed may fix that, and since villains can run, their speed should vary.
- **Hero:** walk playback 2.5x to 3.2x (`heroAnim.WalkRate`). Movement speed is unchanged. Closes O-012 for now.
- **Enemies:** the clip follows the real ground speed: standing below 12 units/s, the walk clip up to 120, the
  jog clip above, and the playback rate follows speed so feet do not slide (walk covers about 62 units/s
  as rendered, jog about 130).
- **Behaviour (gameplay change):** a melee enemy runs at its full speed when it is farther than `run_distance`
  (300) from the hero or ready to attack, and walks at `walk_mult` (0.5) of that speed while it waits its turn up close.
  Ranged enemies already moved at different speeds when approaching (jog), strafing or backing off (walk). Elites keep their speeds.
- **To change:** `[enemies.common] walk_mult`, `run_distance` in `balance.toml`; the thresholds `walkTop` and the
  natural speeds are constants in `foes.go`.

### D-056 The skills use different stock clips
- **Date / status:** 2026-11-20, Provisional. The owner noticed that all the attack animations were the same
  clip (Skills 2 and 4 both used `Spell_Simple_Shoot`, and Skill 1 looked alike). They accept placeholders for now
  but want them to differ. This is a **clip swap**, done at the owner's request.
- **Now:** Skill 1 swipe `Spell_Simple_Enter`; Skill 2 push and pull `Push_Loop` (2x, first 0.8 s only; it is a
  leaning two-handed push, so it is more effortful than the rule of cool wants); Skill 3 coin `PickUp_Table`; Skill 4 `Interact`
  (a relaxed arm pointing forward, 2.2x, 0.95 s); kick `Punch_Cross`; throw `Pistol_Shoot`; hurt `Hit_Chest`; the
  ultimate copies `Punch_Jab`. Kick and throw are interim (D-046).
- **To change:** `heroAnim` in `sprites.go` and the `clips` list in `packhero`, then re-render the clip in white if it
  is new (`RENDER_CLIPS=<clip>` with `RENDER_TEX`) and `go run ./cmd/packhero`. `actionSpec.dur` cuts a loop
  clip short.

### D-057 The bomber and the beamer are flying drones
- **Date / status:** 2026-11-23, Provisional. The owner asked for the bomb and laser enemies to be drones from the
  drone pack, for enemy variety. A model swap: the AI, balance numbers and hitboxes are unchanged.
- **Decision:** Bomber = `Enemy_Flying` (orange body, red eye, a claw arm) and Beamer = `Enemy_Flying_Gun` (the same
  body with a long barrel on its back), both from the Cyberpunk Game Kit (CC0, `art/ASSETS.md`). The beamer's orange
  body parts are recoloured violet-blue (`DRONE_COLORS` in `render_drone.py`) so the two read apart at a glance; the
  eye stays red. Rendered with the hero's camera (`art/scripts/render_drone.py`, 0.8x model scale, centred on the
  origin), packed with `go run ./cmd/packhero -drone` into `src/game/assets/drone` (920 frames, 6.5 MB; clips
  `Bomber_` and `Beamer_` + Idle, Walk, Attack, Shoot).
- **How it plays:** They hover: the sprite is centred 0.5 (bomber) or 0.4 (beamer) of the enemy's height above its
  feet, with a slow bob, and the feet keep a floor shadow. The bomber's claw clip is spread over its wind-up and
  throw, with the bomb hanging under it and lifted to the claw as the throw winds up. The beamer's barrel turns
  along the beam line during the warning, kicks (`Shoot`) as the beam fires, and a lens glows at the muzzle. They
  lean into their motion, wobble when stunned and tumble when thrown. Drawn 1.35x the hero's metre scale so they
  read at a glance (`droneUnitsPerMetre` in `drones.go`); the hit radius is unchanged (17).
- **Left out:** The pack has a `Dead` clip; enemies have no death animation yet. No Hit clip, so a hit is the white
  flash. The sim has them on the ground (gravity, floor), only the drawing hovers. Other models of the same pack
  (`Enemy_2Legs`, `Enemy_Large`, the turrets) and the Sci-Fi Essentials `EyeDrone` and `QuadShell` (with Hit, Attack,
  Walk clips) are unused: more variety later.
- **To change:** Models, colours and scale: `render_drone.py` (and its env vars), then the packer. Hover height,
  size and lean: `drones.go`. Which clip plays when: `dronePlaying`.

### D-058 The room: bright windows onto a neon city, lit floor, lab details
- **Date / status:** 2026-11-23, Provisional. The owner asked for art and background for the room, starting with
  some bright coloured windows. All of it is vector drawing in `src/game/render_room.go`, no assets.
- **Decision:** A big glowing window on each side of the door and a small transom above it; two windows on each
  side wall. Each is a glass pane shaded from a bright horizon up to deep colour, with a skyline of dark towers
  and a few lit windows, a frame with mullions, a bright inner edge and a glow on the wall around it. The
  light falls across the floor in three fading strips; the floor has a faint checker and a glow along the back
  wall. The lab around it: a darker lower wall with a neon rail on top, pipes and ceiling light strips on the back
  wall, status lights that blink out of step. Everything is drawn through `drain`, so it goes grey with the rest of
  the world in a time shift. The glass shimmers a little.
- **Colours:** Each room has three glow colours (`roomThemes`): room 1 cyan (back windows), magenta (side windows)
  and violet; the next rooms cycle through violet, blue, lime and cyan; the boss room (D-059) is hot magenta and violet.
  They are cool on purpose: the enemies
  are red, orange and yellow and the hero's attacks are warm, so a warm backdrop would hide them.
- **Not done:** Rendered 3D props from the Cyberpunk Game Kit (computers, TVs, signs, pipes, crates) placed along
  the walls; a ceiling; a neon bloom pass (D-003); different room shapes.
- **To change:** Colours: `roomThemes`; window layout: `roomWindows`; brightness of the glass: `window`; the lower
  wall, pipes and lights: `roomDetail`; the floor: `roomFloor`.

### D-059 The boss fight: The Warden, a cybernetic human with the hero's powers
- **Date / status:** 2026-11-29, Provisional (all numbers untuned first guesses). Owner's brief: a human, cybernetic
  boss who can nullify the hero's powers (on a cooldown), has the ultimate the hero has (countered only by the hero's
  own), throws black and white holes and pushes, with telegraphed animations; each of his attacks is cancelled by
  doing the opposite. Besides those: two sword hits then a missile swarm; bullets, then a quick unannounced gap close,
  then one to three sword hits, the animations chained; he closes the gap on a hero who runs.
- **Decision:** `src/game/boss.go`, on the elite state machine, with a **plan queue** so moves chain into combos. His
  numbers are the `[boss]` tables of `balance.toml` (schema 3). He holds room 6 alone and drops its key; his defeat
  shows a victory banner (the game goes on). The counters: a hole is cancelled by the hero's opposite hole put near it
  (both annihilate and pay the hero); a push by the opposite Momentum cast up to 0.9 s before it lands (a pull by a
  push); the nullify ring by being in a surface as it passes; his ultimate only by the hero's ultimate during its
  2.6 s wind-up (he takes 70 and is staggered), otherwise 55 damage that nothing else avoids. His ultimate is fair on
  purpose: the hero's gauge is filled when it starts, and he does not start one while the hero's powers are nullified.
  The nullify does not switch off the ultimate. Gap close: any time the hero stays over 380 units away for 1.2 s,
  after bullets, and at the start of the blade plan from range; the dash is not announced, the hit that follows is.
- **Armour:** a kick's stun, the coin's binding and a gravity field's pull do not interrupt him mid-plan (the free,
  spammable tissue throw bound him for 0.7 s and cut every plan short in a simulated fight). Only real stuns
  (Momentum crashes, the hero's ultimate) do.
- **Telegraphs:** every move has a wind-up of at least 0.25 s with a floating label in the power's colour, and the HUD
  names the answer under his bar ("Black hole: throw a WHITE hole onto it"). The hole is drawn like the hero's with a
  red edge, the pulse is a red ring across the floor, and his ultimate is a closing white ring, a banner and a screen
  wash, then time stops and four copies strike.
- **Left out:** phases that change the arena; a boss intro; a death animation (the model has one); a second boss; music.
  Pull is a variant of his push (a 40% chance from range), which the brief did not ask for.
- **To change:** numbers in `[boss]`; which plans exist and their weights: `bossPick` and `[boss.weights]`; a new power:
  an `eliteMove`, a `bossBegin` label, a release in `eliteWindup` and its counter in `boss.go`. To try one now:
  `GAMEOFF_ELITE=boss GAMEOFF_BOSSMOVE=<move>` (see DEVELOPING.md).

### D-060 The boss's look: the Cyberpunk Game Kit's `Character`, recoloured
- **Date / status:** 2026-11-29, Provisional. A model swap and a recolour, done at the owner's request for art from
  public sources.
- **Decision:** The boss is `Character` from Quaternius's Cyberpunk Game Kit (CC0): an armoured soldier with robot
  legs, an arm cannon pose and a blade, which already has the clips he needs. Recoloured in Blender
  (`art/scripts/render_boss.py`, `BOSS_COLORS`): crimson jacket, dark steel, a cyan blade. Scaled up 1.5x (the model
  is 1.36 m tall) to about 1.95 m, a little taller than the hero. Rendered in the hero's view and pixel density on a
  192 px frame, the long clips at half rate, packed with `go run ./cmd/packhero -boss` into `src/game/assets/boss`
  (815 frames, 16 MB). The feet and standing height are measured from a probe render, not the mesh bounds (a skinned
  model's own bounds are its rest pose; the kit also ships a 2 m helper sphere with the model, hidden here).
- **Clips (stock, unedited):** `Idle_Sword`, `Walk`, `Run`, `Sword_Slash` (the wind-up plays up to its widest
  frame, the follow-through during his recovery), `Idle_Gun_Pointing`, `Gun_Shoot`, `Roll` (the gap close, played
  over the dash), `Interact` (an arm out: missiles and every power), `HitRecieve`. Without the sprites he is
  drawn as the red humanoid or the procedural figure.
- **To change:** the model, colours or scale: `render_boss.py`, then `packhero -boss`; which clip plays when:
  `bossPlaying` in `boss_render.go`. The `Death` clip is unused.

### D-061 Sourcing art online, credits, and the costume gap
- **Date / status:** 2026-11-29. The owner asked for player and enemy costumes from public sources, credited.
- **Credits:** `CREDITS.md` (full) and a Credits item in the main menu (`src/credits.go`, short) list every
  third-party asset and library, with licences checked against the licence files (the Quaternius packs were
  CC0 1.0 when downloaded; the libraries are Apache-2.0, MIT and BSD-3-Clause). The rule stays: only CC0 and CC-BY; a
  CC-BY asset needs its author, title, link and licence in `CREDITS.md`. `art/ASSETS.md` stays the ledger.
- **Costumes: resolved by the owner (D-062).** The first idea, Quaternius's Modular Character Outfits pack, has its free
  download behind an itch.io checkout step that cannot be scripted fairly, and its outfits are fantasy. The owner
  supplied `art/source/blackclothed.glb` instead. Rejected sources are listed in the ledger (OpenGameArt blocked
  automated downloads; paid listings).
- **To change:** `CREDITS.md` and `credits.go` together.

### D-062 The hero and the enemies wear the hooded outfit (`blackclothed.glb`)
- **Date / status:** 2026-11-29, Provisional. The owner added `art/source/blackclothed.glb` (fantasy clothes did not suit
  the theme; this one does) and asked to move forward with it. It replaces the bare white and red mannequins of D-053
  for both the hero and the enemies. An art swap: the clips are the same stock ones, unedited.
- **What it is:** a 65-bone humanoid with the whole Universal Animation Library clip set inside it, so no separate
  animation file is needed (`render_catalogue.py <model> self <out>`). By its material and texture names it is
  Quaternius's Universal Base Characters (Regular Male) in the Ranger outfit of Modular Character Outfits - Fantasy, in
  black (the ledger says what is still to confirm about its origin). It is a hood, a jacket and boots, which matches
  the hoodie or jacket direction of D-045.
- **The look:** the hero is near-black (`outfit` 0.09, 0.09, 0.14) with a **light cyan outline**, so the silhouette
  reads against the dark floor. The enemies are the same model with a red outfit and a warm outline, and the kinds are
  still told apart by `foeTint`. Both are rendered with `RENDER_COLORS` and `RENDER_OUTLINE`, which also drop the
  outfit's image nodes: Workbench paints its roughness map as colour otherwise (a flat yellow-green in the first test
  render). Hero 1135 frames (16 MB), enemies 1085 frames (15 MB), packed with `go run ./cmd/packhero` and `-foe`.
- **Left out:** a hood-up and hood-down choice; the model has no sword or gun in hand (the elite's blade is still drawn
  only on the fallback figure); different outfits per enemy kind.
- **To change:** the colours and outline, or the clip lists: `art/scripts/render_costumes.sh` (the hero is
  `RENDER_COLORS="outfit=0.09,0.09,0.14" RENDER_OUTLINE=0.55,0.9,1.0`, the enemies `outfit=0.5,0.06,0.09` and
  `1.0,0.5,0.45`), then re-run the packer; another model: `render_catalogue.py`.

### D-063 Credits: a rolling screen from both menus, and at the end
- **Date / status:** 2026-11-29, Provisional. The owner asked for every animation and asset provider to be credited,
  at the end of the game and as an option in the main and pause menus.
- **Decision:** `src/credits.go`: a **rolling credits screen** (the text moves up at 46 px a second and stops with the
  last line in the middle; Enter or Esc closes it, but not in its first half second, so the press that opened it
  does not). It opens from a **Credits** item in the main menu and in the pause menu (and returns to where it was
  opened), and **automatically at the end of the game** (D-064: walking out of the boss room), which then returns to
  the main menu. It names Quaternius for the Universal Animation Library (all animations), Universal Base Characters,
  Modular Character Outfits and the Cyberpunk Game Kit, with the CC0 licence, and the code libraries with their
  licences. `CREDITS.md` has the same list with links. A debug action `credits` opens it
  (`GAMEOFF_SCRIPT="30:credits"`).
- **To change:** the text: `creditLines` (and `CREDITS.md`); the speed: `creditSpeed`.

### D-064 The game is five rooms of enemies, then the boss, then it ends
- **Date / status:** 2026-11-30, Provisional. The owner fixed the game at five levels of enemies with the boss at the end,
  before packaging it. Until now the rooms went on without end after the boss.
- **Decision:** Rooms 1 to 5 are the ordinary rooms (an elite with the key plus a growing crowd; bombers from room 2,
  beamers from room 3) and **room 6 is the boss alone** (`boss.room` in the balance file, which is also the last room:
  `World.FinalRoom`). Beating him drops the key as before, but his door is **the exit**: walking through it sets
  `World.Escaped`, and the app ends the run (`App.endRun`): the credits roll, the **save is deleted** (a finished
  game has nothing to continue), and closing the credits returns to the main menu. The HUD's room track ends in
  `EXIT`, the objective reads "Escape: go through the door", and the door banner "THE EXIT IS OPEN". A save from the
  old endless version that points past room 6 loads into the boss room.
- **Left out:** a "game complete" mark or best-score list (the aura score is not kept); a New Game Plus; a way to play
  on after the boss. Five rooms of enemies is read as rooms 1 to 5 plus the boss's room 6; making the boss room 5
  (four rooms of enemies) is the one number `boss.room`.
- **To change:** `boss.room` in `balance.toml`; the ending: `App.endRun`, `World.escape`.

### D-065 The Windows release: one self-contained exe
- **Date / status:** 2026-11-30, Provisional. The owner asked for a proper, standalone package with no extra
  dependencies, once the game was fixed at five rooms and the boss.
- **Decision:** `scripts/package.ps1` (`-Version`, `-SkipTests`) runs the tests (a real failure stops it; a Windows
  "cannot delete the temporary test binary" notice does not), builds `SHIFT.exe` and writes
  `dist/SHIFT-<version>-windows-amd64/` with the exe, a player `README.txt` and `CREDITS.md`, a `.zip` and a SHA-256
  file. The exe: Go with cgo off (so no C runtime), `-H=windowsgui` (no console window), `-s -w -trimpath` (smaller,
  no build paths in it), the version stamped in (`-X main.version`, shown small on the main menu), an **icon, version
  information and manifest** (`src/winres/winres.json`, made into `rsrc_windows_amd64.syso` by the go-winres tool and
  committed, so a plain `go build` has them without the tool; the script regenerates it if the tool is there), a
  window icon set at run time from the same `src/icon.png`, and the window title "SHIFT". The icon is drawn by
  `go run ./cmd/mkicon` from the hero's own sprite, so there is no outside art in it. All sprites and the balance file
  are embedded; nothing is read from beside the exe except the player's own save and settings in `%APPDATA%`.
- **Checked:** `src/cmd/checkexe` reads the exe's import table and fails on a DLL that does not ship with Windows,
  on a console subsystem, and on a missing icon or version resource. As a stronger test the packaged exe was launched
  from the package folder and its 82 loaded modules listed: all Windows system DLLs and GPU drivers, apart from the
  antivirus's own hook on this machine. It was also run straight into the boss room from the package folder
  (`GAMEOFF_ROOM=6`) to see that every sprite comes out of the exe itself. 54 MB exe, 47 MB zip.
- **Not done:** code signing (so Windows SmartScreen shows "unknown publisher"; the player README says what to click);
  Linux and macOS builds (they need cgo and system graphics libraries); Steam packaging; the debug environment
  variables (`GAMEOFF_*`) are still read in release builds, which is harmless and handy. The installer came next
  (D-066): this entry's folder and zip are now the portable version.
- **To change:** the version: `-Version`; icon: `cmd/mkicon` then re-run; the version resource: `winres/winres.json`;
  the package contents: `scripts/package.ps1`.

### D-066 The installer: `SHIFT-Setup-<version>.exe`
- **Date / status:** 2026-11-30, Provisional. The owner said players cannot be asked to run commands: they need a
  setup file that installs the game, after which `SHIFT.exe` is in the installed folder.
- **Decision:** An **Inno Setup 6** installer (`installer/shift.iss`, built by `scripts/package.ps1`, which now ends
  with the compile; `-NoInstaller` skips it). The wizard: install folder, an optional desktop shortcut (off by
  default), "launch SHIFT" on the last page. It installs `SHIFT.exe`, `README.txt` and `CREDITS.md`, adds a Start Menu
  shortcut and an entry in Windows' installed apps with the game's icon, and writes an uninstaller (`unins000.exe`)
  that also asks whether to delete the save and settings in `%APPDATA%\GameOff2026` (they are kept by default, and a
  silent uninstall keeps them). **Per-user by default** (`%LOCALAPPDATA%\Programs\SHIFT`, no administrator rights);
  the first dialog offers "for all users" (Program Files). 64-bit only, LZMA2-compressed (45.8 MB). An upgrade over an
  older version uses the same `AppId` (never change it: `2B742434-755A-4FD5-99F8-B76FD8C4D45F`) and closes a running
  game first. The installer's icon is `installer/shift.ico`, written by `go run ./cmd/mkicon` with the window icon.
- **Why Inno Setup:** it is the usual free tool for a normal Windows setup wizard, needs nothing on the player's
  machine, and the setup it builds is a single file. WiX needs MSI tooling and NSIS has an older wizard. It is a
  build tool only: installed with `winget install JRSoftware.InnoSetup --source winget --scope user` (no admin).
  It is credited in `CREDITS.md` and the in-game credits.
- **Tested** (2026-11-30, on the owner's machine): a silent install into a scratch folder gave `SHIFT.exe`, the
  readme, the credits and the uninstaller there; the Start Menu shortcut pointed at it; the installed-apps entry
  read "SHIFT 0.1.0, Full Moon Games"; the installed game ran (title "SHIFT"); the silent uninstall removed the
  folder, the shortcut and the registry entry. The wizard pages themselves were not looked at.
- **Not done:** code signing (SmartScreen will warn about the setup too; a certificate costs money); a per-language
  wizard; a start-with-Windows option; auto-update; Linux and macOS installers.
- **To change:** the pages, folders and shortcuts: `installer/shift.iss`; the version: `-Version`.

### D-067 The game is called Death & Metal
- **Date / status:** 2026-11-30. The owner renamed the game and asked that the old branding no longer show: the title
  "SHIFT", the tagline "Reality warper. Aura farmer." and the premise wording. The README says instead that the game
  answers the jam's theme, Shift, with **physical concept shifts**.
- **Decision:** The name players see is **Death & Metal**: the main menu title, the window title, the credits, the
  installer and uninstaller, the Start Menu shortcut, the installed-apps entry and the exe's version information. The
  tagline under the menu title is gone (the layout needed nothing in its place). **File and folder names are
  `DeathAndMetal`** (`DeathAndMetal.exe`, `DeathAndMetal-Setup-<version>.exe`, `%LOCALAPPDATA%\Programs\DeathAndMetal`,
  `installer/deathandmetal.iss`), because an ampersand and spaces in paths trouble scripts and command lines.
- **Kept on purpose:** the *powers* are still called shifts (Dimension, Momentum, Size and Gravity shift, and the 4D
  time shift), as the README's theme line says. The jam theme "SHIFT" in `docs/DESIGN.md` is history. The save and
  settings folder is still `%APPDATA%\GameOff2026` (renaming it would orphan existing saves), and the Go module and
  the repository keep their names. The earlier entries in this log (D-065, D-066) say `SHIFT.exe` as it was then.
- **To change:** the title text: `app.go` (menu), `main.go` (window), `credits.go`; the installer: `installer/deathandmetal.iss`
  (`AppName`, `AppFile`); the exe: `$name` in `scripts/package.ps1`; the version resource: `src/winres/winres.json`.

## Open questions

### O-001 Which engine for the 3D version?
- **Status:** Open. Godot is the recommendation (free, glTF-first, built-in humanoid retargeting).
- **Affects:** Whether Go gameplay code is ported or rewritten; asset format choices stay glTF either way.

### O-002 Campaign shape: linear or run-based?
- **Status:** Open. A 5 hour linear campaign needs roughly 60 to 80 rooms; a Hades-style run
  reshuffles a smaller pool and gets its hours from variation. Room data should be written so both work.

### O-003 Hero identity
- **Status:** Partly answered 2026-11-20 by D-045 (a hoodie or glasses and a jacketed outfit; the making of it
  is O-014). Original question follows. The free pack provides only the shirtless "Superhero" body in black shorts, in dark or
  light skin. Outfit, colours and emissive trim are not designed yet.

### O-004 Which hero: Universal Base Character or the Cyberpunk Game Kit "Character"?
- **Status:** Answered 2026-11-19 by D-030 (Universal hero stays; no kicks or rolls in the move set). Original
  question follows. The Cyberpunk Game Kit's `Character` (25-bone rig, 2.36 m) has `Kick_Left`,
  `Kick_Right`, `Punch_Left`, `Punch_Right`, `Roll`, `Run_Left/Right/Back` and `Death`, which the
  Universal library lacks (no kick). It would not take the Universal clips (different skeleton).
  Decision D-007 chose the Universal rig; this could supersede it for the hero. Judge from the catalogue.

### O-005 Music source
- **Status:** Open. Options: an in-engine step sequencer written in Go, MIDI patterns from a script
  played through free synths, or free CC0 or CC-BY packs (credited).

### O-006 Which clip plays for which game state
- **Status:** Narrowed 2026-11-19 by D-029 and D-031 (the five skills have a provisional plan). Still open:
  idle, move, hurt and death clips, and the final choice per skill after viewing the catalogue.

### O-008 The ultimate's timing and structure in the game
- **Status:** Answered 2026-11-20 by D-043 (several copies, all throwing the same punch; the code already does
  this). Original question follows (owner decision needed). D-036 describes one hero teleporting to each enemy and punching it
  once. The current code spawns simultaneous clones at 0.09 s intervals. Questions: should the sequence be
  built in code (a real teleporting hero, one punch at a time), how long should each enemy's turn take
  (0.09 s is too short to show a punch pose; around 0.2 s per enemy is easier to read), is the total capped
  (the current `duration` is 1.5 s), and how many enemies at most? Affects `[powers.time]`, `castTime` and
  the HUD banner.

### O-009 What does the pull look like?
- **Status:** Answered 2026-11-20 by D-044 (push and pull share one animation). Original question follows.
  Skill 2 is described as hands shoving things apart, to each side. Momentum also has a pull
  (Shift held) that drags things in. Same pose with the hands starting out and sweeping in? Or a different
  pose? Not described yet.

### O-010 Are hands in pockets his default stance, and what is he wearing?
- **Status:** Partly answered 2026-11-20: the outfit direction is D-045 and how to make it is O-014; the stance
  question is now O-013. Original question follows. The brief ends skills with "hands in pockets", which suggests that is his resting pose
  (idle, walking). It needs pockets: the base hero is shirtless in black shorts (O-003). Also unanswered: does
  Skill 4 keep the other hand in a pocket, and what does the dodge glide do with the hands?

### O-011 How does he move without looking like he is trying?
- **Status:** Answered 2026-11-20 by D-047 (he walks; the speed question is O-012). Original question
  follows. The game's move speed is about 7.3 m/s at the hero's scale, which is a sprint, and
  `Sprint_Loop` is effortful (against D-039). Options: a relaxed `Walk_Loop` or `Jog_Fwd_Loop` played fast
  (feet may slide), an amplitude-scaled run, a walk with a slight forward lean and small stride plus a
  glide-like body motion, or hands in pockets while moving (O-010). To be judged in the viewer and in game.

### O-012 Walk speed against game speed
- **Status:** Answered for now 2026-11-20 by D-055: the owner saw it, the speed looks fine with slight sliding, and the walk now plays at 3.2x. Original question follows. (Earlier interim, D-051: 2.5x.) The game moves the hero at about 7.3 m/s (320 units/s, hero 80 units = 1.82 m), but a walk
  clip covers roughly 1.5 m/s at natural playback (to be measured). Played at the game's speed, the walk cycle must
  run several times faster (a blur) or the feet slide. Options: lower the hero's move speed in `balance.toml`
  (a game-feel decision for the owner), play the walk faster with a slight forward lean, let the feet
  slide a little under a relaxed glide-walk, or make a longer-stride walk by editing the clip. Needs a test in
  the game. Related: D-047, D-040.

### O-013 Hands in pockets while idle and walking? And Skill 4's free hand
- **Status:** Partly answered 2026-11-20 by D-048 (idle and walking: stock for the jam, pockets in the final
  game). Still open: what the free hand does in Skill 4. Original question follows. D-034 puts the free hand in a pocket for Skills 1 and 3, and both hands in pockets after
  Skill 2, but the owner has not said whether idle and walking also have the hands in pockets, or what the
  free hand does in Skill 4. My recommendation is yes to all: it makes the pocket pose the character's default,
  so the hands leave the pockets only to use a power. This follows D-039. Needs the owner's answer.

### O-014 How to make the outfit
- **Status:** Open. D-045 says what the hero wears, not how to make it. The free base character has no
  clothes. Options: Quaternius modular outfit packs, if any are CC0 (unchecked); separate accessory meshes
  (glasses) parented to the head bone, which are simple to add; a hoodie or jacket modelled or sculpted in Blender and
  skinned to the rig; recolouring and shape tweaks of an existing clothed model, if one is CC0 and uses the
  same skeleton. The owner is not an artist, so source existing CC0/CC-BY pieces first (D-005), and check licences
  in ASSETS.md. Needs research before choosing.

### O-007 Do the kick and the throw stay?
- **Status:** Answered 2026-11-20 by D-046 (no kick or throw animation; removing the gameplay is separate).
  Original question follows. The owner described five skills, a dodge and an ultimate, with no kick or throw. The
  code still has `Hero.kick` and `Hero.throw` (the basic attacks; Momentum, the coin and the synergy rules
  refer to "direct hits (kick, throw, chain strike)"). Likely they are replaced by the skills (skill 1 striking
  enemies in its cone), or they remain as unanimated basic attacks. Until answered, no kick or throw
  animation is planned, and the game keeps the procedural limbs for them.
