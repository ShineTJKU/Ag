# Vehicle Model Assets

`toy-car.glb` is copied from KhronosGroup glTF Sample Assets:

https://github.com/KhronosGroup/glTF-Sample-Assets/tree/main/Models/ToyCar

License: CC0 1.0 Universal.

`cyberpunk_lamborghini_terzo/scene.gltf` is copied from the local UI reference
folder:

`AegisDrive_UI_References/cyberpunk_lamborghini_terzo`

It is a multi-file glTF asset and must keep `scene.gltf`, `scene.bin`, and the
`textures/` folder together. See the copied `license.txt` in that folder.

`../tesla_model_y/scene.gltf` is copied from the local UI reference folder:

`AegisDrive_UI_References/2021_tesla_model_y`

It is also a multi-file glTF asset and must keep `scene.gltf`, `scene.bin`, and
the `textures/` folder together. See the copied `license.txt` in that folder.

The runtime loads the configured vehicle model first and falls back to the procedural vehicle in
`src/three/modules/ModelManager.ts` if loading fails.
