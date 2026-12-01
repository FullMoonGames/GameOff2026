"""Render every clip of the Universal Animation Library on the base hero to PNG frames.

Run headless (from the repo root):

    blender --background --python art/scripts/render_catalogue.py -- <hero.gltf> <animations.glb> <out_dir>

Pass "self" for <animations.glb> when the model file carries its own clips.

Output: <out_dir>/manifest.json and <out_dir>/<clip>/<dir>/<NNN>.png (transparent).

The camera matches the game's view: orthographic, looking along +Y of the game
world (the front of the room is toward the camera) and pitched down a little.
Five directions are rendered, S (facing the camera) to N (facing away) through E;
the viewer and the game mirror them for the west half.

Safe to stop and re-run: frames that already exist are skipped.

Optional environment variables:
    RENDER_CLIPS=Idle_Loop,Walk_Loop   render only these clips
    RENDER_TEX=path/to/body.png        replace the body's base-colour texture (a recolour, D-053)
    RENDER_COLORS="outfit=0.2,0.2,0.3"  recolour materials by name (linear RGB, 0 to 1)
    RENDER_OUTLINE=0.6,0.9,1.0         the outline colour (default: almost black)
"""
import bpy, sys, os, json, math
from mathutils import Vector
from bpy_extras.object_utils import world_to_camera_view

char_path, anim_path, out_dir = sys.argv[-3:]

FRAME = 160            # square frame, pixels
VIEW_M = 2.6           # metres the frame covers (hero is about 1.8 m tall)
ELEVATION = 28.0       # camera pitch above the horizon, degrees
DIRS = [("S", 0), ("SE", 45), ("E", 90), ("NE", 135), ("N", 180)]  # game facing -> yaw about Z
LONG_CLIP = 40         # clips longer than this are rendered at half rate

bpy.ops.wm.read_factory_settings(use_empty=True)

# Import the animation file first, keep its clips, then drop its mannequin. The hero
# then takes the free object name "Armature", which matches the action slots.
if anim_path != "self":  # "self": the model file carries its own clips (D-062)
    bpy.ops.import_scene.gltf(filepath=anim_path)
    for a in bpy.data.actions:
        a.use_fake_user = True
    for o in list(bpy.data.objects):
        bpy.data.objects.remove(o, do_unlink=True)
bpy.ops.import_scene.gltf(filepath=char_path)
for a in bpy.data.actions:
    a.use_fake_user = True
for o in bpy.data.objects:  # a collision helper sphere some models ship with
    if o.type == "MESH" and o.parent is None and o.name == "Icosphere":
        o.hide_render = o.hide_viewport = True
arm = next(o for o in bpy.data.objects if o.type == "ARMATURE")

tex = os.environ.get("RENDER_TEX")
if tex:
    img = bpy.data.images.load(tex)
    for m in bpy.data.materials:
        if m.name == "MI_Superhero_Male" and m.node_tree:
            for n in m.node_tree.nodes:
                if n.type == "TEX_IMAGE" and n.image and n.image.name.startswith("T_Superhero_Male_Dark"):
                    n.image = img
                    print("body texture replaced by", tex)

for spec in filter(None, os.environ.get("RENDER_COLORS", "").split(";")):
    name, rgb = spec.split("=")
    r, g, b = (float(v) for v in rgb.split(","))
    for m in bpy.data.materials:
        if m.name == name:
            m.diffuse_color = (r, g, b, 1)
            if m.node_tree:
                for n in list(m.node_tree.nodes):
                    if n.type == "BSDF_PRINCIPLED":
                        n.inputs["Base Color"].default_value = (r, g, b, 1)
                    elif n.type == "TEX_IMAGE":
                        m.node_tree.nodes.remove(n)  # a flat colour: Workbench would paint a roughness map as colour
            print("recoloured", name)

# The hero's real height in metres, measured on the body mesh, so the game can scale
# the sprite to its own hero height without guessing.
body = [o for o in bpy.data.objects if o.type == "MESH" and o.parent is not None and o.parent.type == "ARMATURE"]
zs = [(o.matrix_world @ Vector(c)).z for o in body for c in o.bound_box]
hero_height_m = max(zs) - min(zs)
print("hero height (m):", hero_height_m)

sc = bpy.context.scene
src_fps = sc.render.fps / sc.render.fps_base
print("scene fps:", src_fps)

sc.render.engine = "BLENDER_WORKBENCH"
sc.render.film_transparent = True
sc.render.resolution_x = sc.render.resolution_y = FRAME
sc.render.image_settings.file_format = "PNG"
sc.render.image_settings.color_mode = "RGBA"
sc.display.render_aa = "8"
sh = sc.display.shading
sh.light = "STUDIO"
sh.color_type = "TEXTURE"
sh.show_object_outline = True
sh.object_outline_color = tuple(float(v) for v in os.environ.get("RENDER_OUTLINE", "0.02,0.02,0.05").split(","))
sc.world = bpy.data.worlds.new("W")

cam_data = bpy.data.cameras.new("Cam")
cam_data.type = "ORTHO"
cam_data.ortho_scale = VIEW_M
cam = bpy.data.objects.new("Cam", cam_data)
sc.collection.objects.link(cam)
target = Vector((0, 0, 0.9))
el = math.radians(ELEVATION)
cam.location = target + Vector((0, -8 * math.cos(el), 8 * math.sin(el)))
cam.rotation_euler = (target - cam.location).to_track_quat("-Z", "Y").to_euler()
sc.camera = cam
bpy.context.view_layer.update()

# Where the hero's feet (world origin) land in the frame, so the game can anchor them.
foot = world_to_camera_view(sc, cam, Vector((0, 0, 0)))
anchor = [round(foot.x * FRAME, 1), round((1 - foot.y) * FRAME, 1)]
pixels_per_metre = FRAME / VIEW_M

clips = sorted(a.name for a in bpy.data.actions)
only = os.environ.get("RENDER_CLIPS")
if only:
    want = set(only.split(","))
    clips = [c for c in clips if c in want]
manifest = {"frame": FRAME, "anchor": anchor, "pixels_per_metre": pixels_per_metre,
            "hero_height_m": round(hero_height_m, 3), "elevation_deg": ELEVATION,
            "view_metres": VIEW_M, "dirs": [d for d, _ in DIRS], "clips": {}}

os.makedirs(out_dir, exist_ok=True)
for name in clips:
    act = bpy.data.actions[name]
    f0, f1 = int(act.frame_range[0]), int(act.frame_range[1])
    n = f1 - f0 + 1
    step = 2 if n > LONG_CLIP else 1
    frames = list(range(f0, f1 + 1, step))
    manifest["clips"][name] = {"frames": len(frames), "fps": src_fps / step,
                               "loop": name.endswith("_Loop")}
with open(os.path.join(out_dir, "manifest.json"), "w") as fh:
    json.dump(manifest, fh, indent=1)

for name in clips:
    act = bpy.data.actions[name]
    ad = arm.animation_data_create()
    ad.action = act
    if act.slots:
        ad.action_slot = act.slots[0]
    f0 = int(act.frame_range[0])
    step = 2 if (int(act.frame_range[1]) - f0 + 1) > LONG_CLIP else 1
    frames = list(range(f0, int(act.frame_range[1]) + 1, step))
    for d, yaw in DIRS:
        # The glTF importer leaves the armature in quaternion mode, which silently
        # ignores rotation_euler. Switch the mode or every direction renders the same.
        arm.rotation_mode = "XYZ"
        arm.rotation_euler = (0, 0, math.radians(yaw))
        folder = os.path.join(out_dir, name, d)
        os.makedirs(folder, exist_ok=True)
        for i, fr in enumerate(frames):
            path = os.path.join(folder, f"{i:03d}.png")
            if os.path.exists(path):
                continue
            sc.frame_set(fr)
            sc.render.filepath = path
            bpy.ops.render.render(write_still=True)
    print("clip done:", name, len(frames), "frames", flush=True)
print("ALL DONE")
