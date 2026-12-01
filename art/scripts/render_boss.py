"""Render the boss, a recoloured Cyberpunk Game Kit `Character`, in the hero's view (D-060).

Run headless (from the repo root):

    blender --background --python art/scripts/render_boss.py -- <Character.gltf> <out_dir>

Output: <out_dir>/manifest.json and <out_dir>/<Clip>/<dir>/<NNN>.png (transparent), with the
same camera, frame size and five directions as render_catalogue.py. The model's height
at rest is recorded as hero_height_m, so the game can scale him to his own height.

Environment variables:
    RENDER_CLIPS=Idle_Sword,Walk,...   the model's own clip names to render
    BOSS_COLORS="Accent=0.7,0.05,0.25;Blade=0.1,0.8,1"   recolour materials by name (linear RGB)
    BOSS_SCALE=1.5                     model scale (the model is 1.36 m tall)
"""
import bpy, sys, os, json, math
from mathutils import Vector
from bpy_extras.object_utils import world_to_camera_view

model_path, out_dir = sys.argv[-2:]

FRAME = 192            # bigger than the hero's 160: he is taller, and his blade swings wide
VIEW_M = FRAME / 61.54  # the same pixels per metre as the hero
LONG_CLIP = 30         # clips longer than this are rendered at half rate
ELEVATION = 28.0
DIRS = [("S", 0), ("SE", 45), ("E", 90), ("NE", 135), ("N", 180)]
LOOPS = {"Idle_Sword", "Idle_Neutral", "Idle_Gun_Pointing", "Walk", "Run"}

bpy.ops.wm.read_factory_settings(use_empty=True)
bpy.ops.import_scene.gltf(filepath=model_path)
arm = next(o for o in bpy.data.objects if o.type == "ARMATURE")
arm.rotation_mode = "XYZ"
SCALE = float(os.environ.get("BOSS_SCALE", "1.5"))  # the model is 1.36 m tall: a boss is bigger than the hero
arm.scale = (SCALE, SCALE, SCALE)
# The kit ships a 2 m helper sphere with the model (a collision shape): leave it out.
for o in bpy.data.objects:
    if o.type == "MESH" and o.name == "Icosphere":
        o.hide_render = True
        o.hide_viewport = True

for spec in filter(None, os.environ.get("BOSS_COLORS", "").split(";")):
    name, rgb = spec.split("=")
    r, g, b = (float(v) for v in rgb.split(","))
    for m in bpy.data.materials:
        if m.name == name:
            m.diffuse_color = (r, g, b, 1)
            print("recoloured", name)

sc = bpy.context.scene
src_fps = sc.render.fps / sc.render.fps_base
meshes = [o for o in bpy.data.objects if o.type == "MESH" and o.name != "Icosphere"]


def bounds():
    # The posed (deformed) mesh: a skinned mesh's own bound box is its rest pose.
    bpy.context.view_layer.update()
    dg = bpy.context.evaluated_depsgraph_get()
    zs = []
    for o in meshes:
        eo = o.evaluated_get(dg)
        zs += [(eo.matrix_world @ Vector(c)).z for c in eo.bound_box]
    return min(zs), max(zs)


# Put his feet on the world origin, at the first frame of his idle, and measure him there.
want = os.environ.get("RENDER_CLIPS", "Idle_Sword,Walk,Run,Sword_Slash,Idle_Gun_Pointing,Gun_Shoot,Roll,Interact,HitRecieve").split(",")
clips = [a for a in bpy.data.actions if a.name in want]
idle = bpy.data.actions["Idle_Sword"]
ad = arm.animation_data_create()
ad.action = idle
if idle.slots:
    ad.action_slot = idle.slots[0]
sc.frame_set(int(idle.frame_range[0]))
zmin, zmax = bounds()
arm.location.z -= zmin
zmin, zmax = bounds()
height_m = zmax - zmin
print("boss height at rest (m):", height_m)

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
target = Vector((0, 0, 0.9))
el = math.radians(ELEVATION)
cam.location = target + Vector((0, -8 * math.cos(el), 8 * math.sin(el)))
cam.rotation_euler = (target - cam.location).to_track_quat("-Z", "Y").to_euler()
sc.camera = cam
bpy.context.view_layer.update()

foot = world_to_camera_view(sc, cam, Vector((0, 0, 0)))
anchor = [round(foot.x * FRAME, 1), round((1 - foot.y) * FRAME, 1)]
ppm = FRAME / VIEW_M

# The mesh bounds of a skinned model are only roughly where the feet are drawn: render one
# idle frame and take the lowest visible pixel as the ground contact.
ad.action = idle
if idle.slots:
    ad.action_slot = idle.slots[0]
sc.frame_set(int(idle.frame_range[0]))
arm.rotation_euler = (0, 0, 0)
probe = os.path.join(out_dir, "_probe.png")
os.makedirs(out_dir, exist_ok=True)
sc.render.filepath = probe
bpy.ops.render.render(write_still=True)
img = bpy.data.images.load(probe)
px = img.pixels[:]
low = None
for row in range(FRAME):  # rows are bottom-up
    if any(px[(row * FRAME + col) * 4 + 3] > 0.25 for col in range(FRAME)):
        low = FRAME - row
        break
if low is not None:
    print("feet drawn at row", low, "projected origin row", anchor[1])
    anchor[1] = float(low)
    for row in range(FRAME - 1, -1, -1):
        if any(px[(row * FRAME + col) * 4 + 3] > 0.25 for col in range(FRAME)):
            top = FRAME - 1 - row  # the same row counted from the top of the image
            height_m = (low - top) / ppm
            break
    print("standing height from the render (m):", height_m)
bpy.data.images.remove(img)
os.remove(probe)

manifest = {"frame": FRAME, "anchor": anchor, "pixels_per_metre": ppm,
            "hero_height_m": round(height_m, 3), "elevation_deg": ELEVATION,
            "view_metres": VIEW_M, "dirs": [d for d, _ in DIRS], "clips": {}}
os.makedirs(out_dir, exist_ok=True)
for act in clips:
    f0, f1 = int(act.frame_range[0]), int(act.frame_range[1])
    step = 2 if (f1 - f0 + 1) > LONG_CLIP else 1
    manifest["clips"][act.name] = {"frames": len(range(f0, f1 + 1, step)), "fps": src_fps / step, "loop": act.name in LOOPS}
with open(os.path.join(out_dir, "manifest.json"), "w") as fh:
    json.dump(manifest, fh, indent=1)

for act in clips:
    ad.action = act
    if act.slots:
        ad.action_slot = act.slots[0]
    f0, f1 = int(act.frame_range[0]), int(act.frame_range[1])
    step = 2 if (f1 - f0 + 1) > LONG_CLIP else 1
    for d, yaw in DIRS:
        arm.rotation_euler = (0, 0, math.radians(yaw))
        folder = os.path.join(out_dir, act.name, d)
        os.makedirs(folder, exist_ok=True)
        for i, fr in enumerate(range(f0, f1 + 1, step)):
            path = os.path.join(folder, f"{i:03d}.png")
            if os.path.exists(path):
                continue
            sc.frame_set(fr)
            sc.render.filepath = path
            bpy.ops.render.render(write_still=True)
    print("clip done:", act.name, len(range(f0, f1 + 1, step)), "frames", flush=True)
print("ALL DONE")
