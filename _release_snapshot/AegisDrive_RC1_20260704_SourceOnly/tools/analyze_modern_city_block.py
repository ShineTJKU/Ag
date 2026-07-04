import json
import os
import sys

import bpy
from mathutils import Vector


BASE = r"C:\Users\29170\Desktop\AegisDrive"
GLTF = os.path.join(
    BASE,
    r"AegisDrive_UI_References\city_road_assets\raw\modern_city_block\gltf\scene.gltf",
)


def mesh_bounds(obj):
    mins = Vector((1e18, 1e18, 1e18))
    maxs = Vector((-1e18, -1e18, -1e18))
    for corner in obj.bound_box:
        world = obj.matrix_world @ Vector(corner)
        mins.x = min(mins.x, world.x)
        mins.y = min(mins.y, world.y)
        mins.z = min(mins.z, world.z)
        maxs.x = max(maxs.x, world.x)
        maxs.y = max(maxs.y, world.y)
        maxs.z = max(maxs.z, world.z)
    return mins, maxs


def scene_bounds(meshes):
    mins = Vector((1e18, 1e18, 1e18))
    maxs = Vector((-1e18, -1e18, -1e18))
    for obj in meshes:
        mn, mx = mesh_bounds(obj)
        mins.x = min(mins.x, mn.x)
        mins.y = min(mins.y, mn.y)
        mins.z = min(mins.z, mn.z)
        maxs.x = max(maxs.x, mx.x)
        maxs.y = max(maxs.y, mx.y)
        maxs.z = max(maxs.z, mx.z)
    return mins, maxs


bpy.ops.object.select_all(action="SELECT")
bpy.ops.object.delete()
bpy.ops.import_scene.gltf(filepath=GLTF)
bpy.context.view_layer.update()

meshes = [obj for obj in bpy.context.scene.objects if obj.type == "MESH"]
mins, maxs = scene_bounds(meshes)
triangles = sum(
    sum(max(1, len(poly.vertices) - 2) for poly in obj.data.polygons)
    for obj in meshes
)

rows = []
for obj in meshes:
    mn, mx = mesh_bounds(obj)
    size = mx - mn
    center = (mn + mx) * 0.5
    mats = [slot.material.name for slot in obj.material_slots if slot.material]
    rows.append(
        {
            "name": obj.name,
            "materials": mats,
            "min": [round(v, 4) for v in mn],
            "max": [round(v, 4) for v in mx],
            "center": [round(v, 4) for v in center],
            "size": [round(v, 4) for v in size],
            "triangles": sum(max(1, len(poly.vertices) - 2) for poly in obj.data.polygons),
        }
    )

rows.sort(key=lambda item: item["triangles"], reverse=True)
result = {
    "mesh_count": len(meshes),
    "material_count": len(bpy.data.materials),
    "triangles": triangles,
    "bounds": {
        "min": [round(v, 4) for v in mins],
        "max": [round(v, 4) for v in maxs],
        "dimensions": [round(v, 4) for v in (maxs - mins)],
    },
    "largest_meshes": rows[:30],
}
print("AEGIS_ANALYZE_JSON_START")
print(json.dumps(result, ensure_ascii=False, indent=2))
print("AEGIS_ANALYZE_JSON_END")
