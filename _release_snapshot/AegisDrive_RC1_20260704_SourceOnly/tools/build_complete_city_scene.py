import json
import math
import os

import bpy
from mathutils import Vector


BASE = r"C:\Users\29170\Desktop\AegisDrive"
RAW_GLTF = os.path.join(
    BASE,
    r"AegisDrive_UI_References\city_road_assets\raw\modern_city_block\gltf\scene.gltf",
)
PROCESSED = os.path.join(BASE, r"AegisDrive_UI_References\city_road_assets\processed")
SCREENSHOTS = os.path.join(BASE, r"AegisDrive_UI_References\city_road_assets\screenshots")
PBR_TEXTURES = os.path.join(BASE, r"AegisDrive_UI_References\city_road_assets\textures_pbr\polyhaven")
BLEND = os.path.join(PROCESSED, "city_road_aegisdrive.blend")
REPORT = os.path.join(PROCESSED, "city_road_aegisdrive_scene_report.json")
GLB = os.path.join(
    BASE,
    r"apps\console-web\public\models\city-road\city_road_aegisdrive.glb",
)

os.makedirs(PROCESSED, exist_ok=True)
os.makedirs(SCREENSHOTS, exist_ok=True)
os.makedirs(os.path.dirname(GLB), exist_ok=True)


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


def triangles(meshes):
    return sum(
        sum(max(1, len(poly.vertices) - 2) for poly in obj.data.polygons)
        for obj in meshes
    )


def make_mat(name, color, roughness=0.55, metalness=0.1, alpha=1.0, emission=None):
    mat = bpy.data.materials.new(name)
    mat.diffuse_color = color
    mat.use_nodes = True
    if alpha < 1:
        mat.blend_method = "BLEND"
        mat.show_transparent_back = True
    bsdf = mat.node_tree.nodes.get("Principled BSDF")
    if bsdf:
        bsdf.inputs["Base Color"].default_value = color
        bsdf.inputs["Roughness"].default_value = roughness
        bsdf.inputs["Metallic"].default_value = metalness
        bsdf.inputs["Alpha"].default_value = alpha
        if emission:
            bsdf.inputs["Emission Color"].default_value = emission[0]
            bsdf.inputs["Emission Strength"].default_value = emission[1]
    return mat


def texture_file(asset_id, channel):
    return os.path.join(PBR_TEXTURES, asset_id, f"{asset_id}_{channel}_2k.jpg")


def load_image_texture(path, color_space):
    image = bpy.data.images.load(path, check_existing=True)
    image.colorspace_settings.name = color_space
    texture = bpy.data.textures.new(os.path.splitext(os.path.basename(path))[0], "IMAGE")
    texture.image = image
    return image


def make_pbr_mat(
    name,
    asset_id,
    *,
    roughness=0.65,
    metalness=0.0,
    alpha=1.0,
    normal_strength=0.35,
    tint=None,
    texture_scale=(1.0, 1.0, 1.0),
):
    mat = bpy.data.materials.new(name)
    mat.use_nodes = True
    mat.diffuse_color = tint or (1, 1, 1, alpha)
    if alpha < 1:
        mat.blend_method = "BLEND"
        mat.show_transparent_back = True

    tree = mat.node_tree
    bsdf = tree.nodes.get("Principled BSDF")
    if not bsdf:
        return mat

    bsdf.inputs["Roughness"].default_value = roughness
    bsdf.inputs["Metallic"].default_value = metalness
    bsdf.inputs["Alpha"].default_value = alpha
    if tint:
        bsdf.inputs["Base Color"].default_value = tint

    texcoord = tree.nodes.new("ShaderNodeTexCoord")
    mapping = tree.nodes.new("ShaderNodeMapping")
    mapping.inputs["Scale"].default_value = texture_scale
    tree.links.new(texcoord.outputs["Generated"], mapping.inputs["Vector"])

    diff_path = texture_file(asset_id, "diff")
    rough_path = texture_file(asset_id, "rough")
    nor_path = texture_file(asset_id, "nor")

    if os.path.exists(diff_path):
        diff = tree.nodes.new("ShaderNodeTexImage")
        diff.name = f"{name}_diff"
        diff.image = load_image_texture(diff_path, "sRGB")
        diff.extension = "REPEAT"
        tree.links.new(mapping.outputs["Vector"], diff.inputs["Vector"])
        tree.links.new(diff.outputs["Color"], bsdf.inputs["Base Color"])

    if os.path.exists(rough_path):
        rough = tree.nodes.new("ShaderNodeTexImage")
        rough.name = f"{name}_rough"
        rough.image = load_image_texture(rough_path, "Non-Color")
        rough.extension = "REPEAT"
        tree.links.new(mapping.outputs["Vector"], rough.inputs["Vector"])
        tree.links.new(rough.outputs["Color"], bsdf.inputs["Roughness"])

    if os.path.exists(nor_path):
        normal_tex = tree.nodes.new("ShaderNodeTexImage")
        normal_tex.name = f"{name}_normal"
        normal_tex.image = load_image_texture(nor_path, "Non-Color")
        normal_tex.extension = "REPEAT"
        tree.links.new(mapping.outputs["Vector"], normal_tex.inputs["Vector"])
        normal_map = tree.nodes.new("ShaderNodeNormalMap")
        normal_map.inputs["Strength"].default_value = normal_strength
        tree.links.new(normal_tex.outputs["Color"], normal_map.inputs["Color"])
        tree.links.new(normal_map.outputs["Normal"], bsdf.inputs["Normal"])

    return mat


def make_glass_mat(name):
    mat = bpy.data.materials.new(name)
    mat.diffuse_color = (0.48, 0.72, 0.82, 0.46)
    mat.use_nodes = True
    mat.blend_method = "BLEND"
    mat.show_transparent_back = True
    bsdf = mat.node_tree.nodes.get("Principled BSDF")
    if bsdf:
        bsdf.inputs["Base Color"].default_value = (0.35, 0.52, 0.62, 0.46)
        bsdf.inputs["Alpha"].default_value = 0.46
        bsdf.inputs["Roughness"].default_value = 0.18
        bsdf.inputs["Metallic"].default_value = 0.0
        if "Transmission Weight" in bsdf.inputs:
            bsdf.inputs["Transmission Weight"].default_value = 0.12
        if "Coat Weight" in bsdf.inputs:
            bsdf.inputs["Coat Weight"].default_value = 0.55
        if "Coat Roughness" in bsdf.inputs:
            bsdf.inputs["Coat Roughness"].default_value = 0.08
    return mat


def look_at(obj, target):
    direction = Vector(target) - obj.location
    obj.rotation_euler = direction.to_track_quat("-Z", "Y").to_euler()


def create_empty(name, location, parent=None, display="PLAIN_AXES", size=0.8):
    empty = bpy.data.objects.new(name, None)
    bpy.context.collection.objects.link(empty)
    empty.location = location
    empty.empty_display_type = display
    empty.empty_display_size = size
    empty["aegisdrive_anchor"] = True
    if parent:
        empty.parent = parent
    return empty


def add_cylinder(name, radius, depth, location, mat, vertices=16):
    bpy.ops.mesh.primitive_cylinder_add(vertices=vertices, radius=radius, depth=depth, location=location)
    obj = bpy.context.object
    obj.name = name
    obj.data.materials.append(mat)
    return obj


def add_rsu_marker(name, loc, parent, mat_metal, mat_light):
    pole = add_cylinder(name + "_pole", 0.045, 2.6, (loc.x, loc.y, loc.z + 1.3), mat_metal, 12)
    pole.parent = parent
    bpy.ops.mesh.primitive_cube_add(size=1, location=(loc.x, loc.y, loc.z + 2.05))
    box = bpy.context.object
    box.name = name + "_box"
    box.dimensions = (0.32, 0.18, 0.24)
    box.data.materials.append(mat_metal)
    box.parent = parent
    bpy.ops.mesh.primitive_uv_sphere_add(segments=16, ring_count=8, radius=0.08, location=(loc.x, loc.y, loc.z + 2.22))
    beacon = bpy.context.object
    beacon.name = name + "_cyan_beacon"
    beacon.data.materials.append(mat_light)
    beacon.parent = parent


def render_to(path, camera):
    bpy.context.scene.camera = camera
    bpy.context.scene.render.filepath = path
    bpy.ops.render.render(write_still=True)


assert os.path.exists(RAW_GLTF), RAW_GLTF

bpy.ops.object.select_all(action="SELECT")
bpy.ops.object.delete()

bpy.ops.import_scene.gltf(filepath=RAW_GLTF)
bpy.context.view_layer.update()

city_meshes = [obj for obj in bpy.context.scene.objects if obj.type == "MESH"]
source_mins, source_maxs = bounds_for(city_meshes)
source_center = (source_mins + source_maxs) * 0.5
source_min_z = source_mins.z
source_removed_display_samples = []

city_root = bpy.data.objects.new("AegisDrive_CompleteModernCityBlock_Root", None)
bpy.context.collection.objects.link(city_root)
scale = 0.00122
for obj in list(bpy.context.scene.objects):
    if obj.parent is None and obj.name != city_root.name:
        obj.parent = city_root

# Whole-model transform only: center XY, put lowest model point on z=0, and scale to scene units.
city_root.scale = (scale, scale, scale)
city_root.location = Vector((-source_center.x * scale, -source_center.y * scale, -source_min_z * scale))
bpy.context.view_layer.update()

# Remove obvious source-model display swatches outside the drivable city block.
# This keeps the complete city block intact while dropping detached sample panels/fragments.
city_meshes = [obj for obj in bpy.context.scene.objects if obj.type == "MESH"]
for obj in list(city_meshes):
    if obj.name.startswith("Plane.061_"):
        source_removed_display_samples.append(obj.name)
        bpy.data.objects.remove(obj, do_unlink=True)
city_meshes = [obj for obj in bpy.context.scene.objects if obj.type == "MESH"]
road_obj = bpy.data.objects.get("roads_5_0")
if road_obj:
    road_mins, road_maxs = bounds_for([road_obj])
    road_margin = 1.5
    for obj in list(city_meshes):
        if obj.name == "roads_5_0":
            continue
        obj_mins, obj_maxs = bounds_for([obj])
        obj_dims = obj_maxs - obj_mins
        obj_center = (obj_mins + obj_maxs) * 0.5
        outside_road = (
            obj_center.x > road_maxs.x + road_margin
            or obj_center.x < road_mins.x - road_margin
            or obj_center.y > road_maxs.y + road_margin
            or obj_center.y < road_mins.y - road_margin
        )
        thin_display_panel = obj_dims.z < 1.25 and max(obj_dims.x, obj_dims.y) < 9.0
        if outside_road and thin_display_panel:
            source_removed_display_samples.append(obj.name)
            bpy.data.objects.remove(obj, do_unlink=True)
bpy.context.view_layer.update()

# Replace the mixed low-resolution source atlas with a coherent CC0 Poly Haven PBR set.
# The source mesh and UVs stay intact; only material slots are remapped to consistent surfaces.
pbr_materials = {
    "wall_concrete": make_pbr_mat(
        "Aegis_PBR_Brushed_Concrete",
        "brushed_concrete_03",
        roughness=0.72,
        metalness=0.0,
        normal_strength=0.22,
        tint=(0.58, 0.62, 0.64, 1),
        texture_scale=(2.2, 2.2, 2.2),
    ),
    "brick": make_pbr_mat(
        "Aegis_PBR_Modern_Brick",
        "brick_wall_001",
        roughness=0.78,
        metalness=0.0,
        normal_strength=0.3,
        tint=(0.52, 0.42, 0.36, 1),
        texture_scale=(4.0, 4.0, 4.0),
    ),
    "metal_blue": make_pbr_mat(
        "Aegis_PBR_Blue_Grey_Metal",
        "blue_metal_plate",
        roughness=0.38,
        metalness=0.55,
        normal_strength=0.18,
        tint=(0.22, 0.32, 0.39, 1),
        texture_scale=(2.5, 2.5, 2.5),
    ),
    "road_asphalt": make_pbr_mat(
        "Aegis_PBR_Aerial_Asphalt",
        "aerial_asphalt_01",
        roughness=0.84,
        metalness=0.0,
        normal_strength=0.18,
        tint=(0.18, 0.18, 0.18, 1),
        texture_scale=(5.0, 5.0, 5.0),
    ),
    "ribbed_metal": make_pbr_mat(
        "Aegis_PBR_Box_Profile_Metal",
        "box_profile_metal_sheet",
        roughness=0.42,
        metalness=0.5,
        normal_strength=0.22,
        tint=(0.18, 0.24, 0.28, 1),
        texture_scale=(3.0, 3.0, 3.0),
    ),
    "glass": make_glass_mat("Aegis_Procedural_Cool_Glass"),
}

source_material_remap = {
    "material": pbr_materials["wall_concrete"],
    "material_1": pbr_materials["wall_concrete"],
    "material_2": pbr_materials["metal_blue"],
    "material_3": pbr_materials["glass"],
    "material_4": pbr_materials["brick"],
    "material_5": pbr_materials["ribbed_metal"],
    "material_6": pbr_materials["road_asphalt"],
}

for obj in bpy.context.scene.objects:
    if obj.type != "MESH":
        continue
    lname = obj.name.lower()
    if "road" in lname or "terrain" in lname or "bridge" in lname:
        target = pbr_materials["road_asphalt"]
        obj.data.materials.clear()
        obj.data.materials.append(target)
        continue
    if "fence" in lname or "pillar" in lname or "border" in lname:
        target = pbr_materials["ribbed_metal"]
        obj.data.materials.clear()
        obj.data.materials.append(target)
        continue
    for index, slot in enumerate(obj.material_slots):
        source_name = slot.material.name if slot.material else ""
        if source_name in source_material_remap:
            obj.material_slots[index].material = source_material_remap[source_name]

mat_metal = make_mat("Aegis_Dark_RSU_Metal", (0.035, 0.065, 0.082, 1), 0.48, 0.58)
mat_light = make_mat(
    "Aegis_Cyan_RSU_Emission",
    (0.32, 0.88, 1.0, 1),
    0.18,
    0.0,
    emission=((0.25, 0.9, 1.0, 1), 1.2),
)
mat_helper = make_mat(
    "Aegis_Blender_Helper_Cyan",
    (0.18, 0.86, 1.0, 0.42),
    0.2,
    0.0,
    alpha=0.42,
    emission=((0.1, 0.78, 1.0, 1), 0.45),
)

anchor_root = bpy.data.objects.new("AegisDrive_Anchor_Root", None)
bpy.context.collection.objects.link(anchor_root)

# Complete-model coordinate basis after scale/center:
# Keep the imported city intact and place anchors on the existing lower central road intersection.
vehicle_anchor = Vector((8.5, -15.2, 0.86))
rsu_anchors = [
    Vector((-7.6, -15.0, 0.88)),
    Vector((15.0, -12.8, 0.88)),
    Vector((-9.6, -7.8, 0.88)),
]
v2x_vehicle_anchors = [
    Vector((8.5, -15.2, 0.86)),
    Vector((3.8, -14.0, 0.86)),
    Vector((12.0, -13.6, 0.86)),
    Vector((5.8, -19.0, 0.86)),
    Vector((14.2, -17.4, 0.86)),
]
create_empty("VehiclePlacementAnchor", vehicle_anchor, anchor_root, "ARROWS", 0.9)
for index, loc in enumerate(rsu_anchors, 1):
    create_empty(f"RSU_Anchor_0{index}", loc, anchor_root, "CUBE", 0.65)
    add_rsu_marker(f"AegisDrive_RSU_0{index}", loc, anchor_root, mat_metal, mat_light)
for index, loc in enumerate(v2x_vehicle_anchors, 1):
    create_empty(f"V2XVehicleAnchor_{index:02d}", loc, anchor_root, "SINGLE_ARROW", 0.55)

# Blender-only visual helpers for the required screenshots. They are not exported.
helper_names = []
for name, loc, radius in [
    ("VehiclePlacementAnchor_HelperPad", vehicle_anchor, 0.85),
    ("RSU_Anchor_01_HelperPad", rsu_anchors[0], 0.38),
    ("RSU_Anchor_02_HelperPad", rsu_anchors[1], 0.38),
    ("RSU_Anchor_03_HelperPad", rsu_anchors[2], 0.38),
    ("V2XVehicleAnchor_02_HelperPad", v2x_vehicle_anchors[1], 0.42),
    ("V2XVehicleAnchor_03_HelperPad", v2x_vehicle_anchors[2], 0.42),
    ("V2XVehicleAnchor_04_HelperPad", v2x_vehicle_anchors[3], 0.42),
    ("V2XVehicleAnchor_05_HelperPad", v2x_vehicle_anchors[4], 0.42),
]:
    bpy.ops.mesh.primitive_cylinder_add(vertices=48, radius=radius, depth=0.025, location=(loc.x, loc.y, loc.z + 0.03))
    pad = bpy.context.object
    pad.name = name
    pad.data.materials.append(mat_helper)
    helper_names.append(name)

world = bpy.context.scene.world or bpy.data.worlds.new("AegisDrive_BlueHour_World")
world.name = "AegisDrive_BlueHour_World"
world.color = (0.015, 0.027, 0.04)
bpy.context.scene.world = world

sun_data = bpy.data.lights.new("AegisDrive_BlueHour_Sun", "SUN")
sun = bpy.data.objects.new("AegisDrive_BlueHour_Sun", sun_data)
bpy.context.collection.objects.link(sun)
sun.rotation_euler = (math.radians(52), 0, math.radians(38))
sun.data.energy = 0.9

area_data = bpy.data.lights.new("AegisDrive_Soft_Area_Key", "AREA")
area = bpy.data.objects.new("AegisDrive_Soft_Area_Key", area_data)
bpy.context.collection.objects.link(area)
area.location = (0, -12, 20)
area.data.energy = 420
area.data.size = 16

for i, loc in enumerate([vehicle_anchor, *rsu_anchors, *v2x_vehicle_anchors[1:]], 1):
    data = bpy.data.lights.new(f"AegisDrive_Cyan_Point_{i:02d}", "POINT")
    light = bpy.data.objects.new(f"AegisDrive_Cyan_Point_{i:02d}", data)
    bpy.context.collection.objects.link(light)
    light.location = (loc.x, loc.y, loc.z + 2.5)
    data.color = (0.28, 0.86, 1.0)
    data.energy = 25 if i == 1 else 18
    data.shadow_soft_size = 4


def camera(name, loc, target, lens=28, ortho=None):
    cam_data = bpy.data.cameras.new(name)
    cam = bpy.data.objects.new(name, cam_data)
    bpy.context.collection.objects.link(cam)
    cam.location = Vector(loc)
    look_at(cam, target)
    if ortho:
        cam_data.type = "ORTHO"
        cam_data.ortho_scale = ortho
    else:
        cam_data.lens = lens
    return cam


full_cam = camera("FullCityOverviewCamera", (34, -44, 34), (0, -4, 4), 32)
road_cam = camera("VehicleRoadCamera", (7.5, -31.0, 5.8), vehicle_anchor + Vector((0, 0, 0.7)), 38)
default_cam = camera("DefaultCameraPreview", (16, -34, 10), vehicle_anchor + Vector((0, 0, 1.2)), 34)
rsu_cam = camera("RSULayoutCamera", (20, -34, 14), (-2.8, -15.0, 2.2), 34)

engines = [item.identifier for item in bpy.types.RenderSettings.bl_rna.properties["engine"].enum_items]
bpy.context.scene.render.engine = "BLENDER_EEVEE_NEXT" if "BLENDER_EEVEE_NEXT" in engines else "BLENDER_EEVEE"
if hasattr(bpy.context.scene, "eevee"):
    eevee = bpy.context.scene.eevee
    for attr, val in [
        ("use_gtao", True),
        ("gtao_distance", 3),
        ("gtao_factor", 1.1),
        ("use_bloom", True),
        ("bloom_intensity", 0.018),
        ("bloom_radius", 2.0),
    ]:
        if hasattr(eevee, attr):
            setattr(eevee, attr, val)

bpy.context.scene.render.resolution_x = 1600
bpy.context.scene.render.resolution_y = 900
bpy.context.scene.view_settings.view_transform = "Filmic"
bpy.context.scene.view_settings.look = "Medium High Contrast"
bpy.context.scene.view_settings.exposure = -0.25
bpy.context.scene.view_settings.gamma = 1.0

screens = {
    "blender_full_city_overview.png": full_cam,
    "blender_vehicle_road_view.png": road_cam,
    "blender_default_camera_preview.png": default_cam,
    "blender_rsu_layout_view.png": rsu_cam,
}
screen_paths = []
for filename, cam in screens.items():
    path = os.path.join(SCREENSHOTS, filename)
    render_to(path, cam)
    screen_paths.append(path)

all_meshes = [obj for obj in bpy.context.scene.objects if obj.type == "MESH"]
runtime_meshes = [obj for obj in all_meshes if obj.name not in helper_names]
mins, maxs = bounds_for(runtime_meshes)
mat_names = sorted({slot.material.name for obj in runtime_meshes for slot in obj.material_slots if slot.material})

report = {
    "selected_model": {
        "name": "Modern City Block",
        "source": "https://sketchfab.com/3d-models/modern-city-block-c80dba249d9547cbb48d00828d23cfa7",
        "author": "akselmot",
        "license": "CC BY 4.0",
        "whole_model_adopted": True,
        "cropped_or_spliced": False,
        "scale": scale,
    },
    "vehicle_scale_fit": {
        "estimated_single_lane_width": 3.4,
        "target_car_width": 1.462,
        "note": "front-end computes vehicle display scale from loaded Tesla bounding box; target width = 0.43 * lane width",
    },
    "anchors": {
        "VehiclePlacementAnchor": [round(v, 3) for v in vehicle_anchor],
        "RSU_Anchor_01": [round(v, 3) for v in rsu_anchors[0]],
        "RSU_Anchor_02": [round(v, 3) for v in rsu_anchors[1]],
        "RSU_Anchor_03": [round(v, 3) for v in rsu_anchors[2]],
        "V2XVehicleAnchor_01": [round(v, 3) for v in v2x_vehicle_anchors[0]],
        "V2XVehicleAnchor_02": [round(v, 3) for v in v2x_vehicle_anchors[1]],
        "V2XVehicleAnchor_03": [round(v, 3) for v in v2x_vehicle_anchors[2]],
        "V2XVehicleAnchor_04": [round(v, 3) for v in v2x_vehicle_anchors[3]],
        "V2XVehicleAnchor_05": [round(v, 3) for v in v2x_vehicle_anchors[4]],
    },
    "object_counts": {
        "runtime_mesh_objects": len(runtime_meshes),
        "runtime_triangles": triangles(runtime_meshes),
        "runtime_material_count": len(mat_names),
    },
    "bounds": {
        "min": [round(v, 3) for v in mins],
        "max": [round(v, 3) for v in maxs],
        "dimensions": [round(v, 3) for v in (maxs - mins)],
    },
    "materials": mat_names,
    "screenshots": screen_paths,
    "blend_path": BLEND,
    "glb_path": GLB,
    "cleanup": {
        "deleted_or_not_used": "Previous cropped/spliced GLB was deleted. Kenney, dragonir, and the prior cropped road splice are not used.",
        "source_deletions": "No large-scale deletion, no cropping, no building duplication, and no city reconstruction were performed.",
        "removed_display_samples": source_removed_display_samples,
    },
}

with open(REPORT, "w", encoding="utf-8") as f:
    json.dump(report, f, ensure_ascii=False, indent=2)

bpy.ops.wm.save_as_mainfile(filepath=BLEND)

for name in helper_names:
    obj = bpy.data.objects.get(name)
    if obj:
        obj.hide_viewport = True
        obj.hide_render = True

bpy.ops.export_scene.gltf(
    filepath=GLB,
    export_format="GLB",
    use_visible=True,
    export_cameras=False,
    export_lights=False,
    export_yup=True,
    export_apply=False,
    export_extras=True,
    export_texcoords=True,
    export_normals=True,
    export_materials="EXPORT",
    export_draco_mesh_compression_enable=True,
    export_draco_mesh_compression_level=7,
    export_draco_position_quantization=14,
    export_draco_normal_quantization=10,
    export_draco_texcoord_quantization=12,
)

report["runtime_export"] = {
    "glb_size_bytes": os.path.getsize(GLB),
    "draco": True,
}
with open(REPORT, "w", encoding="utf-8") as f:
    json.dump(report, f, ensure_ascii=False, indent=2)

print("AEGIS_BUILD_JSON_START")
print(json.dumps(report, ensure_ascii=False, indent=2))
print("AEGIS_BUILD_JSON_END")
