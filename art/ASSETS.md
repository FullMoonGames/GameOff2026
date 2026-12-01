# Asset ledger

Every third-party asset used in the game is listed here with where it came from and
the license it was under when downloaded. Keep a copy of the license text next to the
raw files in `art/source/` (git-ignored, never commit the packs), because license terms
can change after download. `CREDITS.md` is generated from this file.

Rules: commercial use and modification must be allowed. No NonCommercial or NoDerivatives
licenses, no AI-generated assets (Steam requires disclosing them), nothing without a stated license.

| Asset | Used for | Source | License (as stated) | Snapshot saved | Notes |
|---|---|---|---|---|---|
| Universal Base Characters [Standard, free] | Hero and human enemies (mesh and rig) | https://quaternius.com/packs/universalbasecharacters.html | CC0 1.0 (License text in download, 2026-11-16) | yes: `art/source/License_Standard_universal_base_characters_standard.txt` | Edit the hero's look (recolor, emissive trim) in Blender. Free version has only the Superhero male and female bodies |
| Universal Animation Library [Standard, free] | Hero and human enemy animations | https://quaternius.com/packs/universalanimationlibrary.html | CC0 1.0 (License text in download, 2026-11-16) | yes: `art/source/License_universal_animation_library_standard.txt` | 43 clips on the same 65-bone skeleton as the base characters. Hero clips get edited for impact; keep originals untouched. Use the non-`_RM` file (no root motion) |
| Sci-Fi Essentials Kit [Standard, free] | Robot enemies, turrets, props | https://quaternius.com/packs/scifiessentialskit.html | CC0 1.0 (License text in download, 2026-11-16) | yes: `art/source/License_Standard_Sci-Fi_Essentials_Kit.txt` | Free version has only part of the models. Unused so far. Animated enemies: `Enemy_EyeDrone` (Attack, BackFlip, Charging, Hit, Idle, Look), `Enemy_QuadShell` (Attack, Charge, Hit, Idle, Look, Run, TurnOff, Walk), `Enemy_Trilobite` |
| Modular Character Outfits - Fantasy (Ranger outfit) | The hero's and the enemies' hooded outfit | https://quaternius.com/packs/modularcharacteroutfitsfantasy.html | CC0 1.0 (pack page, 2026-11-28) | no: it arrived inside `art/source/blackclothed.glb` (see below) | Recoloured black for the hero and red for the enemies |
| Cyberpunk Game Kit | Drones, robots, platforms, props | https://quaternius.com/packs/cyberpunkgamekit.html | CC0 1.0 (License text in download, 2026-11-16) | yes: `art/source/License_Cyberpunk_Game_Kit.txt` | Ships `.blend` files. In use: `Enemy_Flying` and `Enemy_Flying_Gun`, the bomber and beamer drones (D-057; clips Idle, Walk, Attack, Shoot, Dead), the beamer recoloured; and `Character`, the boss (D-060; clips Idle_Sword, Walk, Run, Sword_Slash, Idle_Gun_Pointing, Gun_Shoot, Roll, Interact, HitRecieve), recoloured. Unused: the other enemies and turrets, props, platforms, signs |

## Not used, and why

- monogon voxel robots: free pack is CC BY-ND (no modification) and unrigged.
- Neon the Cyber Hacker (Grigory_Petrov): marked "AI Assisted".
- Lyran starter pack, Fajrul Cyberpunk Samurai: no license stated.

## The character model

- `art/source/blackclothed.glb`, supplied by the owner (2026-11-29), is the model of the hero and of the enemies (D-062). It is
  a 65-bone humanoid with the whole Universal Animation Library clip set inside it, and has no author or licence in
  its metadata. Its materials and textures (`T_Regular_Male_*`, `T_Ranger_*`, `Male_Ranger_Head_Hood`) show it is
  Quaternius's **Universal Base Characters** (Regular Male) wearing the **Ranger** outfit of **Modular Character
  Outfits - Fantasy**, with the outfit recoloured black. Both packs are CC0 1.0 on their pages (read 2026-11-28 and
  2026-11-29): https://quaternius.com/packs/universalbasecharacters.html and
  https://quaternius.com/packs/modularcharacteroutfitsfantasy.html. **To do:** keep the licence text of the outfits pack
  next to the file in `art/source/`, and say if the model came from somewhere else, so the credits can be corrected.
- Rejected while looking (2026-11-28): OpenGameArt "Evil Cyborg" (the site refuses automated downloads, and its
  licence and rig are unread), Fab and CGTrader listings (paid or unclear licences), "Characters - Fantasy Races"
  (Quaternius QAL licence, not CC0).
