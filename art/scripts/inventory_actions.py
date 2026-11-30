"""List the rigs and animation clips inside glTF files, one block per file.

    blender --background --python art/scripts/inventory_actions.py -- <file.gltf> [<file.gltf> ...]

Used to fill in the clip tables in art/ANIMATION.md for packs whose animation
names are not documented on their web pages.
"""
import bpy, sys, os

for path in sys.argv[sys.argv.index("--") + 1:]:
    bpy.ops.wm.read_factory_settings(use_empty=True)
    bpy.ops.import_scene.gltf(filepath=path)
    arms = [o for o in bpy.data.objects if o.type == "ARMATURE"]
    meshes = [o for o in bpy.data.objects if o.type == "MESH"]
    print(f"@@ {os.path.basename(path)}")
    print(f"@@   armatures={len(arms)} bones={[len(a.data.bones) for a in arms]} meshes={len(meshes)}")
    zs = [(o.matrix_world @ __import__('mathutils').Vector(c)).z for o in meshes for c in o.bound_box]
    if zs:
        print(f"@@   height_m={max(zs) - min(zs):.2f}")
    for a in sorted(bpy.data.actions, key=lambda a: a.name):
        print(f"@@   clip {a.name} frames={int(a.frame_range[0])}-{int(a.frame_range[1])}")
    print(f"@@   fps={bpy.context.scene.render.fps}")
