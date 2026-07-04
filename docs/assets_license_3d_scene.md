# AegisDrive 3D Scene Asset License Notes

## Usage Scope

- Project: `AegisDrive`
- Intended use: graduation project and student competition demonstration
- Final runtime asset: `apps/console-web/public/models/city-road/city_road_aegisdrive.glb`
- Blender source file: `AegisDrive_UI_References/city_road_assets/processed/city_road_aegisdrive.blend`
- Processing report: `AegisDrive_UI_References/city_road_assets/processed/city_road_aegisdrive_scene_report.json`

## Final Scene Asset

### Modern City Block

- Source page: `https://sketchfab.com/3d-models/modern-city-block-c80dba249d9547cbb48d00828d23cfa7`
- Author: `akselmot`
- License recorded in local glTF metadata: `CC-BY-4.0`
- License URL recorded in local glTF metadata: `http://creativecommons.org/licenses/by/4.0/`
- Local raw path: `AegisDrive_UI_References/city_road_assets/raw/modern_city_block`
- Local source glTF: `AegisDrive_UI_References/city_road_assets/raw/modern_city_block/gltf/scene.gltf`
- Adoption mode: complete city block model imported as one scene asset.

## Processing Boundaries

- The final scene does not use self-built box buildings.
- The final scene does not crop, split, or hard-splice a road segment into another city.
- The final scene does not duplicate building blocks to fake a city.
- The imported city block was transformed only at the root level for scale, centering, and ground alignment.
- Materials were darkened/tone-mapped for the AegisDrive blue-hour visual style while keeping the original model texture structure.
- AegisDrive runtime anchors were added for vehicle and RSU placement:
  - `VehiclePlacementAnchor`
  - `RSU_Anchor_01`
  - `RSU_Anchor_02`
  - `RSU_Anchor_03`
- AegisDrive runtime anchors were added for multi-vehicle V2X voting / trust-flow demonstration:
  - `V2XVehicleAnchor_01`
  - `V2XVehicleAnchor_02`
  - `V2XVehicleAnchor_03`
  - `V2XVehicleAnchor_04`
  - `V2XVehicleAnchor_05`
- Detached source display/sample panels named `Plane.061_*` were removed because they appeared as floating building-like fragments outside the usable city block.
- Small RSU marker meshes are project overlay elements and are not city reconstruction.

## Vehicle Asset

- Resource name: `2021 Tesla Model Y`
- Source page: `https://sketchfab.com/3d-models/2021-tesla-model-y-59e2ead369984b1a85c800ff6cf6789d`
- Local license file: `apps/console-web/public/models/tesla_model_y/license.txt`
- License: `CC-BY-4.0`
- Role in scene: unchanged project vehicle model displayed at `VehiclePlacementAnchor`.
- Runtime fit rule: the front end reads the vehicle bounding box and scales the vehicle parent so target car width equals `0.43 * 3.4m = 1.462m`; the Tesla asset file is not modified.
- Runtime V2X peers: four additional display instances of the same normalized Model Y are cloned in the front end at `V2XVehicleAnchor_02` through `V2XVehicleAnchor_05` for vehicle voting / V2X animation.

## Runtime Processing

- Final GLB path: `apps/console-web/public/models/city-road/city_road_aegisdrive.glb`
- Runtime compression: `KHR_draco_mesh_compression`
- Local Draco decoder path: `apps/console-web/public/draco`
- Runtime dimensions from processing report: approximately `67.156m x 66.541m x 14.336m`
- Runtime mesh count from processing report: `54`
- Runtime triangle count from processing report: `62069`
- Runtime material count from processing report: `9`

## Validation Screenshots

- `AegisDrive_UI_References/city_road_assets/screenshots/blender_full_city_overview.png`
- `AegisDrive_UI_References/city_road_assets/screenshots/blender_vehicle_road_view.png`
- `AegisDrive_UI_References/city_road_assets/screenshots/blender_default_camera_preview.png`
- `AegisDrive_UI_References/city_road_assets/screenshots/blender_rsu_layout_view.png`

## Public Release Note

This scene is prepared for graduation project and student competition demonstration. If AegisDrive is later redistributed as a commercial public product, re-check third-party asset licensing and attribution packaging for that release channel.
