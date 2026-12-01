# Animation assets and pipeline

The reference for everything about characters, rigs, animation clips and how they get into the game.
Why each choice was made, and how to reverse it, is in [DECISIONS.md](DECISIONS.md) (referred to below as
`D-0xx`). Licenses are in [ASSETS.md](ASSETS.md).

**Status key:** *Built* works and was verified; *Planned* decided but not written; *Proposed* a suggestion
awaiting a decision.

Last updated: 2026-11-19.

## Contents

1. [At a glance](#1-at-a-glance)
2. [Asset inventory](#2-asset-inventory)
3. [The pipeline](#3-the-pipeline)
4. [Render specification](#4-render-specification)
5. [Folder and file layout](#5-folder-and-file-layout)
6. [Running it](#6-running-it)
7. [Animation catalogue: hero and human enemies](#7-animation-catalogue-hero-and-human-enemies)
8. [Animation catalogue: Cyberpunk Game Kit and Sci-Fi Essentials](#8-animation-catalogue-cyberpunk-game-kit-and-sci-fi-essentials)
9. [Timing mismatch with the game](#9-timing-mismatch-with-the-game)
10. [Proposed clip-to-state mapping](#10-proposed-clip-to-state-mapping)
11. [Game integration](#11-game-integration)
12. [Editing animations](#12-editing-animations)
13. [Carrying this into the 3D game](#13-carrying-this-into-the-3d-game)
14. [How to change things](#14-how-to-change-things)
15. [Known issues and gotchas](#15-known-issues-and-gotchas)
16. [Revision history](#16-revision-history)

---

## 1. At a glance

| Item | Current state |
|---|---|
| Direction | Stylised readable 2.5D, neon cyberpunk lighting (D-003, Provisional) |
| Method for the jam | Pre-render 3D models to 2D PNG sprites in Blender (D-008) |
| Method later | Use the same models and clips directly in a 3D engine (D-001, O-001) |
| Hero rig | Quaternius Universal Base Character "Superhero Male", 65 bones, 1.82 m |
| Hero clips | Quaternius Universal Animation Library, 43 clips, 24 fps, same skeleton |
| Robots, drones, turrets | Cyberpunk Game Kit and Sci-Fi Essentials Kit (inventoried, not rendered yet) |
| Catalogue render | Built: 43 clips x 5 directions, 160 px frames, about 100 MB, git-ignored |
| Catalogue viewer | Built: `src/cmd/animcat` (section 6.2) |
| Sprites in the game | Built for the hero, with stock clips (section 11). Enemies are still the procedural figure |
| Animation edits | Deferred until the catalogue has been reviewed (D-020) |
| Blender | 5.3.0, headless from scripts (D-010) |

## 2. Asset inventory

All four packs are CC0 1.0; the license text from each download is saved in `art/source/` (see ASSETS.md).

### 2.1 Universal Base Characters [Standard, free]
- Path: `art/source/Universal Base Characters[Standard]/Base Characters/Godot - UE/`
- Used file: `Superhero_Male_FullBody.gltf` (+ `.bin` and textures in the same folder). The female body,
  FBX versions (`Unity/`), hairstyles (`Hairstyles/`) and Light/Dark skin textures (`Textures/`) are also
  in the pack.
- Contents of the hero scene: armature `Armature` (65 bones) and meshes `SuperHero_Male`, `Eyes`,
  `Eyebrows` and `Icosphere` (an extra helper mesh whose purpose is not yet checked).
- Measured height: 1.82 m (bounding box of `SuperHero_Male`).
- Skin: the glTF uses the dark texture; a light variant exists.
- The free pack ships only the two Superhero bodies. The paid Source tier adds more bodies and
  rigged `.blend` files; they are not needed.
- Importing logs two "missing image" errors for hair and eye normal maps (`T_Hair_1_Normal_png.png`,
  `T_Eye_Normal_png.png`). They are harmless.

### 2.2 Universal Animation Library [Standard, free]
- Path: `art/source/Universal Animation Library[Standard]/Unreal-Godot/`
- Used file: `UAL1_Standard.glb` (root motion off, D-011). Also present: `UAL1_Standard_RM.glb` (root
  motion baked in) and FBX versions in `Unity/`.
- Contents: one armature with 43 actions and a mannequin mesh. Scene frame rate 24 fps.
- Skeleton: identical to the base character, bone for bone (65 shared bones, none unique to either side),
  which is why every clip fits the hero (D-012). The full list is in 2.5 below.
- Quaternius also publishes an Animation Viewer (https://quaternius.com/animviewer.html).

### 2.3 Cyberpunk Game Kit
- Path: `art/source/Cyberpunk Game Kit - Quaternius/`. Subfolders `Character/`, `Enemies/` (each as
  `.fbx`, `.gltf`, `.obj`), `Blends/` (all models as `.blend`), `Platforms/`, `Pickups and Objects/`,
  `Textures/`.
- Clip lists are in section 8.

### 2.4 Sci-Fi Essentials Kit [Standard, free]
- Path: `art/source/Sci-Fi Essentials Kit[Standard]/glTF/` (also `FBX`, `FBX (Unity)`, `OBJ`).
  106 files. The free version holds only part of the models. Enemies: `Enemy_EyeDrone`,
  `Enemy_QuadShell`, `Enemy_Trilobite`. The rest are guns, props and furniture.
- Clip lists are in section 8.

### 2.5 The shared 65-bone humanoid skeleton
`root`, `pelvis`, `spine_01..03`, `neck_01`, `Head`; each side has `clavicle`, `upperarm`, `lowerarm`,
`hand`, `thigh`, `calf`, `foot`, `ball`, `ball_leaf`, and per hand `thumb`, `index`, `middle`, `ring`,
`pinky` (3 joints and a `_04_leaf` tip each), with `_l` or `_r` suffixes. Any rig with these names can use
any clip of the Universal Animation Library. The Cyberpunk Game Kit and Sci-Fi Essentials rigs have
different skeletons (8 to 28 bones) and cannot share clips with the hero.

## 3. The pipeline

```
 art/source/ (raw packs, git-ignored)
        |
        |  blender --background --python art/scripts/render_catalogue.py
        v
 Blender: import clips, import hero, apply each clip, rotate, render
        |
        v
 art/render/<clip>/<dir>/NNN.png  +  manifest.json        (git-ignored, about 100 MB)
        |
        |  review in the viewer (src/cmd/animcat, Built) and in game (Built)
        v
 choose clips  -->  [optional: edit copies in Blender, D-020]  -->  re-render those clips
        |
        |  go run ./cmd/packhero: crop and copy chosen clips to src/game/assets/hero   (Built)
        |  embedded in the program with go:embed
        v
 src/game/sprites.go: loader draws the hero (Built; procedural figure is the fallback)
```

Steps inside the render script, in order, and why:

1. Reset Blender to an empty scene.
2. Import `UAL1_Standard.glb`; mark every action `use_fake_user` so it survives; delete all its objects
   (the mannequin and its armature).
3. Import the hero glTF. His armature gets the freed name `Armature`, matching the action slot name
   `OBArmature`, so clips can be assigned to him (D-012).
4. Measure the hero's height from the body mesh.
5. Configure the Workbench render, the orthographic camera and a transparent background (section 4).
6. Write `manifest.json` (before rendering, so tools can start immediately).
7. For each clip, for each direction: set the armature's yaw, then for each sampled frame render a PNG,
   skipping files that exist (D-019).

## 4. Render specification

Constants at the top of `art/scripts/render_catalogue.py`. Decisions: D-013 to D-017.

| Setting | Value | Notes |
|---|---|---|
| Engine | Blender Workbench | Fast, headless, no GPU lighting needed |
| Lighting | Studio, texture colour | Studio lights are camera-relative, so lighting is the same in every direction |
| Outline | On, colour (0.02, 0.02, 0.05) | Dark outline for readability |
| Anti-aliasing | 8 | |
| Background | Transparent PNG, RGBA | |
| Frame | 160 x 160 px | `FRAME` |
| Coverage | 2.6 m across the frame | `VIEW_M`; gives 61.54 px per metre |
| Camera | Orthographic, 28 degrees above horizon | `ELEVATION`; positioned on the -Y side (toward the viewer), aimed at (0, 0, 0.9) m |
| Feet anchor | (80.0, 128.9) px in the frame | Computed by Blender, stored in the manifest |
| Hero height in frame | about 112 px | 1.82 m x 61.54 |
| Directions | S, SE, E, NE, N (rendered); SW, W, NW (mirrored in the game) | `DIRS` |
| Sampling | Clips of 40 frames or fewer: every frame (24 fps). Longer: every second frame (12 fps) | `LONG_CLIP` |
| Scene frame rate | 24 fps | From the glTF |

### 4.1 Direction conventions

The game world: X across (right on screen), Y deep (increasing Y comes toward the camera), Z up. Hero
`Facing` is a vector in the XY plane; the default facing is `(0, 1)`, toward the camera.

| Direction | Game facing | Blender yaw about Z | Mirrored? |
|---|---|---|---|
| S | (0, 1) toward the camera | 0 | no |
| SE | (1, 1) | 45 | no |
| E | (1, 0) | 90 | no |
| NE | (1, -1) | 135 | no |
| N | (0, -1) away | 180 | no |
| NW | (-1, -1) | (uses NE) | yes |
| W | (-1, 0) | (uses E) | yes |
| SW | (-1, 1) | (uses SE) | yes |

To pick a direction in game: take `a = atan2(facing.X, facing.Y)` in degrees. That gives 0 for S, 90 for E and
180 for N. Use `abs(a)`, rounded to the nearest 45, to choose the rendered direction, and flip the sprite
horizontally when `a` is negative. Mirroring swaps handedness (D-016).

### 4.2 Placing and scaling the sprite in the game

- Anchor: draw the frame so that pixel (80.0, 128.9) lies on the projected foot position of the hero
  (`camera.project(h.Pos)` in `src/game/render.go`).
- Scale: `k = (heroHeight * s) / (hero_height_m * pixels_per_metre)` where `heroHeight` is 80 (`hero.height` in
  `balance.toml`), `s` is the depth scale `persp(y) = 0.75 + 0.4 * y / RoomD`, `hero_height_m` is 1.82 and
  `pixels_per_metre` is 61.54. This is about `0.714 * s`, so the hero is 60 to 92 px tall on screen. The
  manifest holds the two measured values so nothing is hardcoded.

### 4.3 Memory

One frame is 160 x 160 x 4 bytes = 102,400 bytes uncompressed on the GPU. All 43 clips in one direction is
1,092 frames (about 112 MB); all five directions about 559 MB. The viewer and the game therefore load
only the clips they need, when they need them. Cropping each frame to its non-transparent area and packing
into atlases will cut this further once the clips are chosen (Planned).

## 5. Folder and file layout

```
art/
  ASSETS.md              license ledger
  ANIMATION.md           this document
  DECISIONS.md           decision log
  scripts/
    render_catalogue.py  renders every clip to PNG frames          (committed)
    inventory_actions.py lists rigs and clips inside glTF files    (committed)
src/cmd/animcat/main.go  the catalogue viewer (Go, Ebitengine)      (committed)
  source/                raw third-party packs                      (git-ignored, never commit)
  render/                the rendered catalogue                     (git-ignored)
    manifest.json
    render.log
    <ClipName>/<DIR>/<NNN>.png        DIR is S, SE, E, NE or N; NNN is 000, 001, ...
  work/                  working .blend files                       (git-ignored)
    hero_preview.blend   hero rig with all 43 clips; made once for checking
```

### 5.1 `manifest.json`

```json
{
  "frame": 160,                    // pixel size of every (square) frame
  "anchor": [80.0, 128.9],         // where the hero's feet are in the frame, in pixels
  "pixels_per_metre": 61.538,
  "hero_height_m": 1.82,
  "elevation_deg": 28.0,
  "view_metres": 2.6,
  "dirs": ["S", "SE", "E", "NE", "N"],
  "clips": {
    "Punch_Cross": { "frames": 25, "fps": 24.0, "loop": false }
  }
}
```
`fps` is the playback rate of the rendered frames (the source rate divided by the sampling step).
`loop` is true for clips whose name ends in `_Loop`.

## 6. Running it

Prerequisites: Blender 5.3 at `C:\Program Files\Blender Foundation\Blender 5.3\blender.exe`; the packs
unzipped in `art/source/` with the folder names above. Run from the repo root (PowerShell):

```powershell
$root = (Get-Location).Path
$src  = "$root\art\source"
$char = "$src\Universal Base Characters[Standard]\Base Characters\Godot - UE\Superhero_Male_FullBody.gltf"
$anim = "$src\Universal Animation Library[Standard]\Unreal-Godot\UAL1_Standard.glb"
& "C:\Program Files\Blender Foundation\Blender 5.3\blender.exe" --background `
  --python "$root\art\scripts\render_catalogue.py" -- $char $anim "$root\art\render"
```

Rendering all 43 clips takes several minutes. Progress prints `clip done: <name>` per clip and `ALL DONE`
at the end (the log lands in `art/render/render.log` when redirected).

### 6.1 Re-rendering

Frames that already exist are skipped (D-019). After changing any setting, delete what should be redone:
- everything: delete `art/render/`;
- one clip: delete `art/render/<ClipName>/`;
- one direction: delete the `<DIR>` folder inside each clip.

### 6.2 Viewing the catalogue

```powershell
cd src
go run ./cmd/animcat                                  # overview: all clips playing
go run ./cmd/animcat -clip Punch_Cross -face E        # open one clip facing east
go run ./cmd/animcat -dir <path to a render folder>   # a different catalogue
```
Add `%LOCALAPPDATA%\Programs\Go\bin` to PATH if `go` is not found (see DEVELOPING.md).

| Where | Keys |
|---|---|
| Overview | Arrows select, Enter or a click opens, Q or Esc quits |
| Detail | Left/Right: previous/next clip. Up/Down: turn through all eight facings. Space: pause. Comma and period: step one frame back/forward. Minus and equals: halve/double the speed. 0: reset speed. Esc: back |

The detail view shows the clip at 3 times the frame size, then the same frame in all eight facings at the size
the hero will have in game (80 units tall), so direction problems and the true on-screen detail are visible at
once. It prints the clip's length at the current speed next to the game's action timings (section 9), so the
speed keys can be used to try how a clip feels at 4 or 6 times speed.
`-shot <file.png>` writes a screenshot after about 2.5 seconds and exits (used for checking the viewer).
The viewer loads PNGs in background goroutines and uploads a bounded number per tick, so clips appear as they
stream in.

### 6.3 Inspecting other files

```powershell
& "<blender.exe>" --background --python art\scripts\inventory_actions.py -- <file.gltf> [<file.gltf> ...]
```
Prints armatures, bone counts, mesh height and every clip with its frame range (lines start with `@@`).

## 7. Animation catalogue: hero and human enemies

Source: Universal Animation Library, applied to the Universal Base Character. 43 clips. Frame counts are
at 24 fps. "Source" is the clip length in the library (last frame number plus one, which can differ by one
from the rendered count where the library uses fractional frame ends); "Rendered" and "Rate" are what is in
`art/render/` (D-017); "Length" is the playing time.

| Clip | Source | Rendered | Rate | Length | Loop | Group | Notes |
|---|---:|---:|---:|---:|:-:|---|---|
| A_TPose | 61 | 31 | 12 | 2.5 s | no | Reference | Rest pose, not for play |
| Idle_Loop | 61 | 31 | 12 | 2.5 s | yes | Idle | Default stance |
| Idle_Talking_Loop | 71 | 36 | 12 | 3.0 s | yes | Idle | NPC |
| Idle_Torch_Loop | 31 | 31 | 24 | 1.3 s | yes | Idle | Holding a torch |
| Pistol_Idle_Loop | 41 | 21 | 12 | 1.8 s | yes | Idle | Gun ready |
| Sword_Idle | 41 | 21 | 12 | 1.8 s | no | Idle | Melee ready |
| Spell_Simple_Idle_Loop | 51 | 26 | 12 | 2.2 s | yes | Idle | Casting stance |
| Crouch_Idle_Loop | 71 | 36 | 12 | 3.0 s | yes | Idle | |
| Sitting_Idle_Loop | 41 | 21 | 12 | 1.8 s | yes | Idle | NPC |
| Sitting_Talking_Loop | 71 | 36 | 12 | 3.0 s | yes | Idle | NPC |
| Swim_Idle_Loop | 81 | 41 | 12 | 3.4 s | yes | Idle | Unused |
| Walk_Loop | 33 | 33 | 24 | 1.4 s | yes | Move | |
| Walk_Formal_Loop | 33 | 33 | 24 | 1.4 s | yes | Move | Upright, stiff |
| Jog_Fwd_Loop | 23 | 23 | 24 | 1.0 s | yes | Move | |
| Sprint_Loop | 17 | 17 | 24 | 0.7 s | yes | Move | Fastest; game move speed is 7.3 m/s |
| Crouch_Fwd_Loop | 49 | 25 | 12 | 2.1 s | yes | Move | |
| Push_Loop | 65 | 33 | 12 | 2.7 s | yes | Move | Pushing an object |
| Swim_Fwd_Loop | 33 | 33 | 24 | 1.4 s | yes | Move | Unused |
| Driving_Loop | 41 | 21 | 12 | 1.8 s | yes | Move | Unused |
| Roll | 36 | 36 | 24 | 1.5 s | no | Dodge | Evasive roll |
| Jump_Start | 33 | 33 | 24 | 1.4 s | no | Jump | |
| Jump_Loop | 61 | 31 | 12 | 2.5 s | yes | Jump | |
| Jump_Land | 31 | 31 | 24 | 1.3 s | no | Jump | |
| Punch_Jab | 22 | 21 | 24 | 0.9 s | no | Attack | Fast punch |
| Punch_Cross | 25 | 25 | 24 | 1.0 s | no | Attack | Heavier punch |
| Sword_Attack | 38 | 37 | 24 | 1.5 s | no | Attack | Swing |
| Pistol_Shoot | 16 | 16 | 24 | 0.7 s | no | Ranged | Possible throw base |
| Pistol_Aim_Down | 5 | 5 | 24 | 0.2 s | no | Ranged | Aim pose |
| Pistol_Aim_Neutral | 5 | 5 | 24 | 0.2 s | no | Ranged | Aim pose |
| Pistol_Aim_Up | 5 | 5 | 24 | 0.2 s | no | Ranged | Aim pose |
| Pistol_Reload | 41 | 21 | 12 | 1.8 s | no | Ranged | Unused |
| Spell_Simple_Enter | 14 | 13 | 24 | 0.5 s | no | Cast | Power wind-up |
| Spell_Simple_Shoot | 13 | 13 | 24 | 0.5 s | no | Cast | Power release |
| Spell_Simple_Exit | 11 | 11 | 24 | 0.5 s | no | Cast | Power recovery |
| Hit_Chest | 9 | 9 | 24 | 0.4 s | no | Reaction | Taking a hit |
| Hit_Head | 11 | 11 | 24 | 0.5 s | no | Reaction | Taking a hit |
| Death01 | 59 | 29 | 12 | 2.4 s | no | Reaction | |
| Interact | 49 | 25 | 12 | 2.1 s | no | Interact | Doors, terminals |
| PickUp_Table | 21 | 21 | 24 | 0.9 s | no | Interact | Pick up an item |
| Fixing_Kneeling | 126 | 63 | 12 | 5.3 s | no | Interact | Mechanism puzzles |
| Sitting_Enter | 32 | 32 | 24 | 1.3 s | no | Interact | NPC |
| Sitting_Exit | 26 | 25 | 24 | 1.0 s | no | Interact | NPC |
| Dance_Loop | 25 | 25 | 24 | 1.0 s | yes | Emote | |

**Gaps in this library:** no kick, no coin toss, no glide or dodge step, no heavy punch, no knock-down or
launch reaction, no wall-slide. Against the hero's move set (section 10.1, D-029) the real gaps are the coin
toss, the glide and the heavy punch. Kicks are not needed (D-030).

## 8. Animation catalogue: Cyberpunk Game Kit and Sci-Fi Essentials

Inventoried with `inventory_actions.py` on 2026-11-19; **not rendered yet**. All 24 fps. Heights are the
bounding box of each model in metres. "Frames" is the last frame number as reported, so the clip has one
more frame than shown.

### 8.1 Cyberpunk Game Kit `Character` (25 bones, 5 meshes, 2.36 m): a second hero candidate (O-004)
Death 25, Gun_Shoot 14, HitRecieve 13, HitRecieve_2 13, Idle_Gun_Pointing 40, Idle_Gun_Shoot 16,
Idle_Neutral 40, Idle_Sword 40, Interact 30, **Kick_Left 22, Kick_Right 22**, Punch_Left 20,
Punch_Right 20, Roll 32, Run 19, Run_Back 20, Run_Left 19, Run_Right 19, Run_Shoot 20, Sword_Slash 21,
Walk 32, Wave 40.

### 8.2 Cyberpunk Game Kit enemies
| Model | Bones | Height | Clips (last frame) |
|---|---:|---:|---|
| Enemy_2Legs, Enemy_2Legs_Gun | 15 | 2.00 m | Attack 40, Death 19, Idle 45, Jump 15, Run 15, Shoot 8, Walk 40 |
| Enemy_Flying, Enemy_Flying_Gun | 11 / 12 | 2.00 m | Attack 18, Dead 8, Idle 36, Run 16, Shoot 6, Walk 28 |
| Enemy_Large | 15 | 2.00 m | Attack 32, Attack.001 32, Death 15, Idle 36, Jump 12, Run 16, Shoot 6, Walk 32 |
| Enemy_Large_Gun | 15 | 2.27 m | same clips as Enemy_Large |
| Turret_Cannon, Turret_Gun, Turret_GunDouble, Turret_Teleporter | none | 0.23 to 0.65 m | no animation (static models; any motion has to be done in code or by rotating parts) |

### 8.3 Sci-Fi Essentials enemies
| Model | Bones | Height | Clips (last frame) |
|---|---:|---:|---|
| Enemy_EyeDrone | 8 | 2.00 m | Attack 14, BackFlip 32, Charging 12, Hit 6, Idle 80, Look 80 |
| Enemy_QuadShell | 28 | 2.37 m | Attack 8, Charge 8, Hit 5, Idle 64, Look 64, Run 16, TurnOff 11, Walk 24 |
| Enemy_Trilobite | 20 | 3.40 m | Attack 6, AttackAuto 8, Hanging 80, Hit 6, Idle 80, Look 80, Run 20, TurnOff 24, Walk 40 |

Note that the 2.00 m heights for several models look like a normalised bounding box and need a visual check
before scaling them into the game.

## 9. Timing mismatch with the game

> **Partly outdated (D-030, D-032).** The kick and dash rows no longer apply: the hero has no kick or roll,
> and the dodge is a code-driven glide. The throw row depends on O-007. The table is kept as the record of
> the observation.

The game's actions are far faster than the stock clips. Values from `src/game/balance.toml` and `hero.go`:

| Game action | Game timing | Closest clip | Clip length | Ratio |
|---|---|---|---:|---:|
| Kick | cooldown 0.18 s, combo window 0.6 s | Punch_Jab / Punch_Cross | 0.9 s / 1.0 s | 5x / 6x |
| Throw | cooldown 0.15 s; arm visible 0.14 s | Pistol_Shoot / Spell_Simple_Shoot | 0.7 s / 0.5 s | 5x / 4x |
| Dash | 0.13 s (effect visible 0.25 s) | Roll | 1.5 s | 12x |
| Dimension shift blend | 0.12 s | none | | |
| Hurt | 0.6 s of invulnerability | Hit_Chest / Hit_Head | 0.4 s / 0.5 s | fits |
| Movement | 320 units/s, about 7.3 m/s at the hero's scale | Sprint_Loop (0.7 s stride) | | feet will slide unless playback is tuned |

Options (not yet chosen; see D-021 and O-006):
1. **Speed up playback** by 4 to 6 times. Cheap, but the motion may become a blur and lose its weight.
2. **Play only part of a clip:** from wind-up through contact and a short recovery, then cut or blend out.
3. **Cancel at the contact frame:** the next input interrupts the recovery, as many action games do.
4. **Edit shorter copies** in Blender (D-020): keep the wind-up and contact, trim the tail.
5. **Slow the game's timings.** Against the fast-pace goal for combat; listed for completeness.

## 10. Proposed clip-to-state mapping

Status: **Brief decided (D-034, D-039 to D-042), clips provisional**, for judging in the viewer. Game state
names are from `src/game/hero.go`, `powers.go` and `balance.toml`. Run any clip in the viewer with
`go run ./cmd/animcat -clip <Name>` (from `src/`).

### 10.0 The design rule: the rule of cool (D-039)

**He breezes through it.** Every hero clip is checked against this list before it is accepted:
1. No exaggerated motion (no jumps, lunges, deep stances, big twists, flailing).
2. Small, short, relaxed movements; arms close to the body unless the skill needs them out.
3. No tension (clenched fists, clawed fingers, guard stances, strained shoulders).
4. The free hand is relaxed or in a pocket.
5. Impact is shown by the world reacting (enemies flung, flashes, freezes, shockwaves), not by the hero straining.
6. Enemies may strain and wind up; the contrast is the point.

If a stock clip is too energetic, calm it by *amplitude scaling* (blend its pose toward idle by a percentage).

### 10.1 The move set (D-029)

The brief per skill is the owner's (D-034). "Base clip" is where the edit starts; **every skill needs an edit**
because no stock clip has a hand in a pocket.

| # | Skill | Game power, key | The animation (owner's brief) | Base clip | Planned clip |
|---|---|---|---|---|---|
| 1 | Swipe | dimension shift, Space (inferred) | A swiping motion with one hand; the other hand is in his pocket | `Sword_Attack`, alt `Spell_Simple_Shoot` | `HERO_Swipe` (pocket layer, D-035) |
| 2 | Push **and** pull | momentum, 2 (Shift = pull) | Both hands flexed out to his sides, shoving in opposite directions; the effect applies while he holds the pose; then hands into pockets. Push and pull use the same animation (D-044) | Authored on the arms of an `Idle_Loop` copy (no stock match; no jumping, D-042) | `HERO_Shove` (out, hold, into pockets) |
| 3 | Coin shield | size, 3 | He tosses a coin in the direction it will go | `PickUp_Table`, `Pistol_Shoot` (poor) | `HERO_CoinToss` (new) |
| 4 | Black / white hole | gravity, 4 (Shift = white) | One hand held out toward the attack; the attack comes out of that hand | `Spell_Simple_Shoot` | `HERO_PointShot` (small edit) |
| 5 | Ultimate (4D shift) | time, 5 | Stops time; copies of him appear beside the enemies; every copy throws the same single, high-impact punch (D-043) | `Spell_Simple_Enter` (gesture), `Punch_Jab` or `Punch_Cross` (punch; compact, D-041) | `HERO_TimeStop`, `HERO_TimePunch` (D-041, D-043) |
| D | Dodge | dash, C | A small glide, arms down, Ali-style; no guard, no roll | `Idle_Loop` pose, slid in code with a slight sway (D-040) | None, unless the sway needs `HERO_Glide` |

The effects (the coin, the ball, the shockwave, afterimages, the time-stop tint, hit-stop and flashes) are
drawn by the game's code. The hero sprite only has to sell the body motion.

**Closest stock motions (D-038, reviewed on frames).** Skill 4: `Spell_Simple_Shoot` is nearly a direct match.
Skill 2: no match (the `Jump_Loop` arms were rejected, D-042). Skill 5: `Punch_Jab` or `Punch_Cross`, to be
checked against the rule of cool. Skill 3: `PickUp_Table`. Skill 1: no good match (`Sword_Attack` is too big).
Dodge: the `Idle_Loop` pose (the boxer's guard was rejected, D-040). Images: `art/work/sheets/`; tool:
`art/scripts/contactsheet/main.go`
(`go run main.go <render_dir> <dir> <out.png> <cols> <clip>...`).

**Direction handling.** Each skill is played facing the way it goes: the coin and Skill 1 and 4 toward the
held or aimed direction, Skill 5 toward each enemy. The sprite set already has the facing in eight
directions (section 4.1). Hands in pockets are asymmetric and the west half is mirrored, so the free hand
swaps sides there (D-035 risk 2).

**The ultimate sequence (D-043).** A 4D shift: multiple entities and control of time. The real hero does the
stop-time gesture; a copy of him appears beside every enemy and **every copy plays the same single, high-impact
punch**. This is what the game code already does (the `Blitz` clones in `src/game/powers.go`); no gameplay
change is needed. One shared clip drives all copies. A punch is well under half a second (copies appear in
0.25 s, then strike 0.09 s apart in the current balance).

**The hero's look (D-045).** A hoodie or glasses and a jacketed outfit, replacing the base model's bare chest and
shorts. Pocket positions depend on it, so the pocket pose is finalised after the outfit (O-014).

### 10.2 Everything else

| Game state | Proposed clip | Alternatives | Open problem |
|---|---|---|---|
| Idle | **Idle_Loop**, unedited for the jam (D-048). Final game: a pocket version | Spell_Simple_Idle_Loop | |
| Move | **Walk_Loop** or Walk_Formal_Loop, unedited for the jam (D-047, D-048). Final game: a pocket version | | The game moves him at 7.3 m/s, far faster than a walk covers (O-012) |
| Hurt | Hit_Chest, Hit_Head | | Alternate to avoid repetition |
| Death | Death01 | | |
| Interact (doors, terminals, items) | Interact, PickUp_Table, Fixing_Kneeling | | |
| Dimension shift in or out (inside a surface) | procedural flat figure (D-022) | | The wall figure is not a sprite |
| Time-shift copies (ultimate) | `HERO_TimePunch`, one shared clip for every copy (D-043) | | Tint or ripple (ideas in D-043) |
| Human enemy melee, ranged | Punch_Cross, Pistol_Shoot | | Wind-up of at least 0.25 s is a game rule |
| Basic kick and throw | none: no animation needed (D-046) | | The code still has them; removing them is a gameplay decision |

### 10.3 Jam build: stock placeholders first (D-049, provisional)

Every state plays a stock clip first; the planned `HERO_` clip replaces it later. A placeholder is chosen to look
acceptable under the rule of cool (D-039), not to be final. **Built and running in the game (D-050, D-051).** The
actual table is `heroAnim` in `src/game/sprites.go` (D-056): idle `Idle_Loop`; walk `Walk_Loop` at 3.2x speed; hurt
`Hit_Chest`; Skill 1 `Spell_Simple_Enter` at 1.6x; Skill 2 `Push_Loop` (2x, first 0.8 s); Skill 3 `PickUp_Table` at 1.3x;
Skill 4 `Interact` (2.2x, 0.95 s); ultimate copies `Punch_Jab`, wound up slowly over the freeze and snapped (D-054); the kick
(`Punch_Cross`) and throw (`Pistol_Shoot`) are interim placeholders because those buttons still exist (D-046). Enemies
use the same model in red with their own stock clips (D-053, `src/game/foes.go`).

| State | Tier A: stock placeholder (playable) | Tier B: replacement | Value of replacing it |
|---|---|---|---|
| Idle, walk | `Idle_Loop`, `Walk_Loop` | Pocket versions (final game) | Low for the jam |
| Hurt, death | `Hit_Chest` / `Hit_Head`, `Death01` | None planned | |
| 4 Hole | `Interact` (arm pointing out) | `HERO_PointShot` | Low: already a match |
| 5 Ultimate punch | `Punch_Jab` | `HERO_TimePunch` | **High**: the signature moment |
| 5 Gesture | `Spell_Simple_Enter` | `HERO_TimeStop` | Medium |
| 1 Swipe | `Spell_Simple_Enter` (one arm rises) | `HERO_Swipe` | Medium |
| 2 Push and pull | `Push_Loop` (plus the effect) | `HERO_Shove` | Medium (needs authoring) |
| 3 Coin toss | `PickUp_Table` | `HERO_CoinToss` | Medium |
| Dodge | `Idle_Loop` pose, glided in code (D-040) | `HERO_Glide`, only if needed | Low |

Suggested order for the edited clips: `HERO_TimePunch`, then `HERO_Shove`, then `HERO_CoinToss`, `HERO_Swipe`,
`HERO_TimeStop`. The pocket pose tool (D-035) comes with the first of these that needs it.

## 11. Game integration

Status: **The hero (white), the enemies (red) and the bomber and beamer drones are sprites in the game (Tier A, stock clips, D-050 to D-057).**
Everything else is still drawn with `painter.figure` in `src/game/render.go`. Packing: `go run ./cmd/packhero` (hero) and
`go run ./cmd/packhero -foe` (enemies) and `go run ./cmd/packhero -drone` (drones, `art/scripts/render_drone.py`), from `art/render_hero`, `art/render_foe` and `art/render_drone`.

1. **Catalogue viewer.** *Built* (D-027): `src/cmd/animcat`, an overview grid playing every clip and a detail
   view with direction, speed, pause and frame stepping at the game's real scale (section 6.2).
2. **Packing.** *Built:* `go run ./cmd/packhero` (from `src/`) copies the clips listed in the `clips` variable of
   `src/cmd/packhero/main.go` from `art/render/` into `src/game/assets/hero/`, cropped to one tight box
   (91 x 129 px, 705 frames, about 8.5 MB) with a `manifest.json` that adds a `contact` frame per clip (the
   frame where the body reaches furthest sideways; used for the ultimate's punch).
3. **Sprite loader.** *Built:* `src/game/sprites.go`. Loads from `GAMEOFF_SPRITES=<folder>` if set (a packed
   folder or `art/render` itself), otherwise from the folder embedded in the program (`src/game/assets`).
   Decodes in the background and uploads a bounded number of frames per draw, so the game starts at once and
   shows the procedural figure until the clips are ready. With no sprites at all it simply keeps the figure.
   Direction pick and mirroring follow section 4.1; scale follows section 4.2.
4. **State to clip table.** *Built:* `heroAnim` in `src/game/sprites.go` is the only place that names clips
   (see section 10.3). Changing a clip is a one-line edit there plus adding it to the `clips` list in
   `packhero` and running it. Playback rates live in the same table.
5. **Hero draws a sprite** (`painter.heroSprite`) and falls back to the figure (D-022). One-shot actions are
   started by `Hero.play` from the input code in `hero.go` and the hurt code in `world.go`.
6. **The dodge** is the idle pose, held, tilted away from the slide with two fading afterimages (D-040).
7. **The ultimate:** every copy plays `heroAnim.Blitz` once and holds the contact frame until time resumes
   (D-052).
8. **Not done:** tinting the hero by the frozen-world colour (the hero is not drawn in the ultimate anyway);
   enemies and elites as sprites; atlas packing (Ebitengine packs the small images itself); hit-stop and flash
   on contact for the hero's skills.

## 12. Editing animations

Deferred until the catalogue has been reviewed (D-020). The owner has since described what the clips must show
(D-034), so the edits below are **planned**, not started.

**Technique for the hand-in-pocket pose (D-035, not tried yet):** save one pose for the off-arm's bones; apply
it as a constant override on a copy of the clip; bake; save as `HERO_<Name>`. The same pose on both arms
gives the "hands in pockets" rest of Skill 2.

Rules:
- Never modify the library files in `art/source/`. Make a copy of the action in a `.blend` under `art/work/`,
  named `HERO_<OriginalName>` (for example `HERO_Punch_Jab`).
- Record every edit as a short entry in DECISIONS.md: which clip, what changed (frames removed, poses
  added, curve changes) and why. Add a row to the table below.
- Re-render only the edited clips (section 6.1) and compare them against the original.

Techniques for impact (from the discussion): shorten and sharpen the wind-up; hold the contact pose for 2
or 3 frames; add an exaggerated pose at contact; speed up recovery; use fast-in slow-out curves in the
Graph Editor.

| Edited clip | Based on | Change | Status | Decision |
|---|---|---|---|---|
| `HERO_Swipe` | `Sword_Attack` or `Spell_Simple_Shoot` | One-handed sweep; off-hand in pocket | Planned | D-034, D-035 |
| `HERO_Shove` | `Idle_Loop` (arms authored by hand) | Both hands out to the sides, relaxed, held; then both hands into pockets. No jump. Used for push and pull | Planned | D-034, D-042, D-044 |
| `HERO_CoinToss` | `PickUp_Table` or `Pistol_Shoot` | Hand lifts, thumb flick, coin up; off-hand in pocket | Planned | D-034 |
| `HERO_PointShot` | `Spell_Simple_Shoot` | One arm out toward the target; trim and hold | Planned | D-034 |
| `HERO_TimeStop` | `Spell_Simple_Enter` | Stop-time gesture (snap or raised hand), played by the real hero | Planned | D-043 |
| `HERO_TimePunch` | `Punch_Jab` or `Punch_Cross` | About 8 to 10 frames; compact, upright, fast strike, 2 to 3 contact frames held (no big pose). Played by every copy | Planned | D-041, D-043 |
| `HERO_Glide` | `Idle_Loop` | A few frames of relaxed lean, arms down (only if the code-driven glide is not enough) | Conditional | D-040 |

## 13. Carrying this into the 3D game

| Carries over unchanged | Needs redoing |
|---|---|
| The models, rigs and clips (glTF) | The pre-rendered sprites (not needed in 3D) |
| Edited `HERO_` clips, exported to glTF | Go rendering code |
| Textures and the license ledger | Camera, lighting, post-processing |
| Room, enemy and balance data files | Gameplay code, ported to the new engine |

Godot has built-in humanoid retargeting (BoneMap), which lets the Universal clips drive any humanoid rig.
The engine is still undecided (O-001).

## 14. How to change things

| I want to... | Do this |
|---|---|
| Use a different camera angle | Change `ELEVATION`, delete `art/render/`, re-render (D-014) |
| Make the sprites bigger or sharper | Change `FRAME` (and `VIEW_M` if cropping), delete `art/render/`, re-render (D-015) |
| Render all eight directions | Add SW, W, NW to `DIRS` with yaw 225, 270, 315; remove the mirroring in the viewer and game (D-016) |
| Smoother long clips | Raise `LONG_CLIP` (D-017) |
| Change the look (outline, light, colour) | Edit the `sh.*` lines; for the neon look move to EEVEE (D-013) |
| Use the skin texture "light" | Re-point the hero's material texture in Blender or pick the other texture file |
| Switch to another hero model | Import a rig with the same 65 bone names, or retarget; update ASSETS.md and DECISIONS.md |
| Use the Cyberpunk `Character` as the hero | New script run for that rig (clips in section 8.1); supersede D-030 and D-007 |
| Change the hero's move set | New `Supersedes D-029` entry, update section 10.1 |
| Render robots and drones | Run the same script with their glTF as the character and no separate animation file; needs a small change to handle clips stored in the model file itself |
| Add or replace a clip | Put it in a copy of the animation file, or add the action in Blender, then re-render that clip |
| Change which clip plays for a state | Edit the state-to-clip table (section 10) once the loader exists |
| Move the repository assets | Update the paths in section 6 and `.gitignore` |

## 15. Known issues and gotchas

- **Rotation mode.** The glTF importer leaves the armature in quaternion mode; `rotation_euler` is then
  ignored. The script sets `rotation_mode = "XYZ"` (found 2026-11-19; the first render had five identical
  directions and was redone).
- **Skip-existing rendering** hides settings changes; delete the folders first (section 6.1).
- **Missing normal maps** (hair, eyes) log errors on import; harmless.
- **Blender versions.** Actions use slots from Blender 4.4; scripts written for older versions assign
  actions differently.
- **Mirroring swaps handedness** on the west side (D-016).
- **Free pack limits.** Only the Superhero male and female bodies; the hero is shirtless in black shorts until
  customised (O-003).
- **Frame counts** are one more than the "last frame" reported by Blender, and the rendered count can differ
  by one where a clip's range ends on a fraction.
- **Memory** is large if many clips are loaded at once (section 4.3).
- **Scratch folders.** Do not keep logs in the session scratchpad; it can disappear between sessions. The
  render log goes into `art/render/`.

## 16. Revision history

| Date | Change |
|---|---|
| 2026-11-29 | The hero and the enemies wear the hooded outfit from `art/source/blackclothed.glb` (D-062), rendered by `art/scripts/render_costumes.sh` with the Universal Animation Library clips that come inside the model, unedited; credits roll in game (D-063).
| 2026-11-29 | The boss (D-059, D-060): the Cyberpunk Game Kit `Character`, recoloured, rendered by `render_boss.py` and packed with `packhero -boss`; clips `Idle_Sword`, `Walk`, `Run`, `Sword_Slash`, `Idle_Gun_Pointing`, `Gun_Shoot`, `Roll`, `Interact`, `HitRecieve` used unedited. Sourcing and credits: D-061. |
| 2026-11-23 | The bomber and beamer are flying drones from the Cyberpunk Game Kit (D-057): `render_drone.py`, `packhero -drone`, `src/game/drones.go`. Room art (D-058) is vector drawing, no animation. |
| 2026-11-20 | Design rule "the rule of cool" (D-039): no exaggerated motion, no effort. Dodge is an arms-down Ali-style glide (D-040); impact from timing and the world (D-041); Skill 2 is a standing shove, no jump (D-042); movement clip reopened (O-011). Section 10.0 added; 10.1, 10.2 and 12 updated. |
| 2026-11-20 | Reviewed the closest stock clips on rendered frames (D-038): Jump_Loop arms for the shove, Spell_Simple_Shoot for the point shot, Punch_Cross for the ultimate. Contact-sheet tool added. |
| 2026-11-20 | Hero white, enemies red sprites (D-053); ultimate slow wind-up, snap and hard impact (D-054); villains walk or run (D-055); distinct skill placeholder clips (D-056). |
| 2026-11-20 | Hero sprites in the game with stock clips (D-050 to D-052): packer `src/cmd/packhero`, loader `src/game/sprites.go`, embedded `src/game/assets/hero`, ultimate now one punch per copy held on contact. Section 11 updated. |
| 2026-11-20 | Idle and walk use the stock clips for the jam, pockets for the final game (D-048). Jam plan: stock placeholders for every state first, edited clips replace them in order of value (D-049, section 10.3). |
| 2026-11-20 | Owner's answers: no kick or throw animations (D-046); the ultimate is several copies all throwing one punch, as the code already does (D-043, replaces the teleporting-hero idea); push and pull share one clip (D-044); outfit direction (D-045); he walks, dodge glides (D-047). New open questions O-012 to O-014. |
| 2026-11-19 | Owner's animation brief per skill recorded (D-034): hand in pocket, two-hand shove, coin toss, one-hand shot, teleport-punch chain. Section 10.1 and the planned-edit table (section 12) rewritten; D-035 to D-037 and O-008 to O-010 added. |
| 2026-11-19 | Hero move set recorded (D-029): five skills, glide dodge, punch ultimate. Section 10 rewritten (10.1 move set, 10.2 other states), kicks and rolls dropped (D-030), O-007 opened. |
| 2026-11-19 | First version. Catalogue rendered (43 clips, five directions); robot packs inventoried; catalogue viewer built; decisions D-001 to D-028 logged. |
