#!/bin/bash
# Renders the hero (black, cyan rim) and enemy (red, warm rim) sprite sets from art/source/blackclothed.glb (D-062).
# Run from anywhere: bash art/scripts/render_costumes.sh, then, from src/: go run ./cmd/packhero and go run ./cmd/packhero -foe.
# Delete art/render_hero and art/render_foe first: frames that already exist are skipped.
cd "$(dirname "$0")/../.." || exit 1
BL="/c/Program Files/Blender Foundation/Blender 5.3/blender.exe"
ROOT=$(pwd -W)
GLB="$ROOT/art/source/blackclothed.glb"
HERO_CLIPS="Idle_Loop,Walk_Loop,Hit_Chest,Spell_Simple_Enter,Push_Loop,PickUp_Table,Interact,Punch_Jab,Punch_Cross,Pistol_Shoot"
FOE_CLIPS="Idle_Loop,Walk_Loop,Jog_Fwd_Loop,Hit_Chest,Punch_Jab,Pistol_Idle_Loop,Pistol_Shoot,Spell_Simple_Shoot,Spell_Simple_Enter,Sword_Attack"
RENDER_CLIPS=$HERO_CLIPS RENDER_COLORS="outfit=0.09,0.09,0.14" RENDER_OUTLINE=0.55,0.9,1.0 "$BL" --background --python art/scripts/render_catalogue.py -- "$GLB" self "$ROOT/art/render_hero" > art/work/render_hero.log 2>&1
RENDER_CLIPS=$FOE_CLIPS RENDER_COLORS="outfit=0.5,0.06,0.09" RENDER_OUTLINE=1.0,0.5,0.45 "$BL" --background --python art/scripts/render_catalogue.py -- "$GLB" self "$ROOT/art/render_foe" > art/work/render_foe.log 2>&1
echo COSTUMES DONE > art/work/render_costumes.done
