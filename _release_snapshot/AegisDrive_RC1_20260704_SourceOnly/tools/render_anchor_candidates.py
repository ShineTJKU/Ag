import os
import math

import bpy
from mathutils import Vector


BASE = r"C:\Users\29170\Desktop\AegisDrive"
RAW_GLTF = os.path.join(
    BASE,
    r"AegisDrive_UI_References\city_road_assets\raw\modern_city_block\gltf\scene.gltf",
)
OUT = os.path.join(
    BASE,
    r"AegisDrive_UI_References\city_road_assets\screenshots\anchor_candidate_topdown.png",
)


def bounds_for(meshes):
    mins = Vector((1e18, 1e18, 1e18))
    maxs = Vector((-1e18, -1e18, -1e18))
    for obj in meshes:
        for corner in obj.bound_box:
            world = obj.matrix_world @ Vector(corner)
            mins.x = min(mins.x, world.x)
            mins.y = min(mins.y, world.y)
            mins.z = min(mins.z, world.z)
            maxs.x = max(maxs.x, world.x)
            maxs.y = max(maxs.y, world.y)
            maxs.z = max(maxs.z, world.z)
    return mins, maxs


def look_at(obj, target):
    direction = Vector(target) - obj.location
    obj.rotation_euler = direction.to_track_quat("-Z", "Y").to_euler()


bpy.ops.object.select_all(action="SELECT")
bpy.ops.object.delete()
bpy.ops.import_scene.gltf(filepath=RAW_GLTF)
bpy.context.view_layer.update()

meshes = [obj for obj in bpy.context.scene.objects if obj.type == "MESH"]
mins, maxs = bounds_for(meshes)
center = (mins + maxs) * 0.5
root = bpy.data.objects.new("candidate_root", None)
bpy.context.collection.objects.link(root)
for obj in list(bpy.context.scene.objects):
    if obj.parent is None and obj.name != root.name:
        obj.parent = root
root.scale = (0.001, 0.001, 0.001)
root.location = Vector((-center.x * 0.001, -center.y * 0.001, -mins.z * 0.001))
bpy.context.view_layer.update()

mat = bpy.data.materials.new("candidate_cyan")
mat.diffuse_color = (0, 0.95, 1, 1)
text_mat = bpy.data.materials.new("candidate_text")
text_mat.diffuse_color = (1, 1, 1, 1)

candidates = [
    (-16, -18, "1"),
    (-8, -18, "2"),
    (0, -18, "3"),
    (8, -18, "4"),
    (16, -18, "5"),
    (-18, 0, "6"),
    (-9, 0, "7"),
    (0, 0, "8"),
    (9, 0, "9"),
    (18, 0, "10"),
    (-16, 14, "11"),
    (-8, 14, "12"),
    (0, 14, "13"),
    (8, 14, "14"),
    (16, 14, "15"),
]

for x, y, label in candidates:
    bpy.ops.mesh.primitive_cylinder_add(vertices=48, radius=0.7, depth=0.08, location=(x, y, 0.85))
    pad = bpy.context.object
    pad.name = "candidate_" + label
    pad.data.materials.append(mat)
    bpy.ops.object.text_add(location=(x - 0.32, y - 0.28, 1.05), rotation=(0, 0, 0))
    txt = bpy.context.object
    txt.name = "candidate_label_" + label
    txt.data.body = label
    txt.data.align_x = "CENTER"
    txt.data.align_y = "CENTER"
    txt.data.size = 0.85
    txt.data.materials.append(text_mat)
    txt.rotation_euler = (0, 0, 0)

sun_data = bpy.data.lights.new("sun", "SUN")
sun = bpy.data.objects.new("sun", sun_data)
bpy.context.collection.objects.link(sun)
sun.rotation_euler = (math.radians(25), 0, math.radians(35))
sun.data.energy = 1.2

cam_data = bpy.data.cameras.new("topdown")
cam = bpy.data.objects.new("topdown", cam_data)
bpy.context.collection.objects.link(cam)
cam.location = (0, 0, 70)
look_at(cam, (0, 0, 0))
cam_data.type = "ORTHO"
cam_data.ortho_scale = 62
bpy.context.scene.camera = cam

bpy.context.scene.render.resolution_x = 1600
bpy.context.scene.render.resolution_y = 1200
bpy.context.scene.render.filepath = OUT
engines = [item.identifier for item in bpy.types.RenderSettings.bl_rna.properties["engine"].enum_items]
bpy.context.scene.render.engine = "BLENDER_EEVEE_NEXT" if "BLENDER_EEVEE_NEXT" in engines else "BLENDER_EEVEE"
bpy.ops.render.render(write_still=True)
print(OUT)
