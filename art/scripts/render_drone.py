"""Render a drone model's clips to PNG frames, in the same view as the hero (D-057).

Run headless (from the repo root):

    blender --background --python art/scripts/render_drone.py -- <model.gltf> <prefix> <out_dir>

Output: <out_dir>/manifest.json (merged, so several models share one folder) and
<out_dir>/<prefix>_<Clip>/<dir>/<NNN>.png (transparent). Clip names are prefixed with
the model name, e.g. Bomber_Idle, so the game can keep both drones in one sprite set.

The drone is scaled to DRONE_SCALE (default 0.5, about a metre across) and centred on
the world origin: the game places that point at the drone's hover height. Camera and
frame size match render_catalogue.py, so pixels per metre are the same as the hero's.

Environment variables:
    RENDER_CLIPS=Idle,Walk,Attack,Shoot   the model's own clip names to render
    DRONE_SCALE=0.5                       model scale
    DRONE_COLORS="Main=0.2,0.4,0.9;Material.001=0.2,0.4,0.9"
                                          recolour materials by name (linear RGB, 0 to 1)
"""
import bpy, sys, os, json, math
from mathutils import Vector
from bpy_extras.object_utils import world_to_camera_view

model_path, prefix, out_dir = sys.argv[-3:]

FRAME = 160
VIEW_M = 2.6
ELEVATION = 28.0
DIRS = [("S", 0), ("SE", 45), ("E", 90), ("NE", 135), ("N", 180)]
LOOPS = {"Idle", "Walk", "Run"}
SCALE = float(os.environ.get("DRONE_SCALE", "0.5"))

bpy.ops.wm.read_factory_settings(use_empty=True)
bpy.ops.import_scene.gltf(filepath=model_path)
arm = next(o for o in bpy.data.objects if o.type == "ARMATURE")
arm.rotation_mode = "XYZ"
arm.scale = (SCALE, SCALE, SCALE)

for spec in filter(None, os.environ.get("DRONE_COLORS", "").split(";")):
    name, rgb = spec.split("=")
    r, g, b = (float(v) for v in rgb.split(","))
    for m in bpy.data.materials:
        if m.name == name:
            m.diffuse_color = (r, g, b, 1)
            print("recoloured", name)

sc = bpy.context.scene
src_fps = sc.render.fps / sc.render.fps_base
sc.render.engine = "BLENDER_WORKBENCH"
sc.render.film_transparent = True
sc.render.resolution_x = sc.render.resolution_y = FRAME
sc.render.image_settings.file_format = "PNG"
sc.render.image_settings.color_mode = "RGBA"
sc.display.render_aa = "8"
sh = sc.display.shading
sh.light = "STUDIO"
sh.color_type = "MATERIAL"
sh.show_object_outline = True
sh.object_outline_color = (0.02, 0.02, 0.05)
sc.world = bpy.data.worlds.new("W")

cam_data = bpy.data.cameras.new("Cam")
cam_data.type = "ORTHO"
cam_data.ortho_scale = VIEW_M
cam = bpy.data.objects.new("Cam", cam_data)
sc.collection.objects.link(cam)
target = Vector((0, 0, 0))
el = math.radians(ELEVATION)
cam.location = target + Vector((0, -8 * math.cos(el), 8 * math.sin(el)))
cam.rotation_euler = (target - cam.location).to_track_quat("-Z", "Y").to_euler()
sc.camera = cam
bpy.context.view_layer.update()

centre = world_to_camera_view(sc, cam, Vector((0, 0, 0)))
anchor = [round(centre.x * FRAME, 1), round((1 - centre.y) * FRAME, 1)]
ppm = FRAME / VIEW_M

want = os.environ.get("RENDER_CLIPS", "Idle,Walk,Attack,Shoot").split(",")
clips = [a for a in bpy.data.actions if a.name in want]

mpath = os.path.join(out_dir, "manifest.json")
os.makedirs(out_dir, exist_ok=True)
if os.path.exists(mpath):
    with open(mpath) as fh:
        manifest = json.load(fh)
else:
    manifest = {"frame": FRAME, "anchor": anchor, "pixels_per_metre": ppm,
                "hero_height_m": 1.0, "elevation_deg": ELEVATION,
                "view_metres": VIEW_M, "dirs": [d for d, _ in DIRS], "clips": {}}

for act in clips:
    f0, f1 = int(act.frame_range[0]), int(act.frame_range[1])
    manifest["clips"][f"{prefix}_{act.name}"] = {"frames": f1 - f0 + 1, "fps": src_fps, "loop": act.name in LOOPS}
with open(mpath, "w") as fh:
    json.dump(manifest, fh, indent=1)

for act in clips:
    ad = arm.animation_data_create()
    ad.action = act
    if act.slots:
        ad.action_slot = act.slots[0]
    f0, f1 = int(act.frame_range[0]), int(act.frame_range[1])
    for d, yaw in DIRS:
        arm.rotation_euler = (0, 0, math.radians(yaw))
        folder = os.path.join(out_dir, f"{prefix}_{act.name}", d)
        os.makedirs(folder, exist_ok=True)
        for i, fr in enumerate(range(f0, f1 + 1)):
            path = os.path.join(folder, f"{i:03d}.png")
            if os.path.exists(path):
                continue
            sc.frame_set(fr)
            sc.render.filepath = path
            bpy.ops.render.render(write_still=True)
    print("clip done:", prefix, act.name, f1 - f0 + 1, "frames", flush=True)
print("ALL DONE")
