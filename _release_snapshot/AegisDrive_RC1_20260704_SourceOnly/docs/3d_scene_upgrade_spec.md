# AegisDrive 3D Scene Upgrade Spec

## 2026-06-19 Future City SkySphere Background

### Resource

- Asset name: FREE - SkyBox Rooftops Futuristic City
- Source zip: `C:\Users\29170\Desktop\AegisDrive\AegisDrive_UI_References\free_-_skybox_rooftops_futuristic_city.zip`
- Selected texture in zip: `textures/Scene_-_Root_baseColor.jpeg`
- Texture size: 4096 x 2048
- Texture format: JPEG
- Project path: `apps/console-web/public/textures/environment/aegisdrive_city_panorama_4k.jpg`
- Usage: visual-only distant SkySphere background for the 3D digital twin scene.

### License

- Source page: <https://sketchfab.com/3d-models/free-skybox-rooftops-futuristic-city-9b65d7f199a74f1dadef76a438244502>
- Author: Paul (<https://sketchfab.com/paul_paul_paul>)
- License: CC-BY-4.0 (<http://creativecommons.org/licenses/by/4.0/>)
- Attribution text from packaged license:

```text
This work is based on "FREE - SkyBox Rooftops Futuristic City" (https://sketchfab.com/3d-models/free-skybox-rooftops-futuristic-city-9b65d7f199a74f1dadef76a438244502) by Paul (https://sketchfab.com/paul_paul_paul) licensed under CC-BY-4.0 (http://creativecommons.org/licenses/by/4.0/)
```

### Integration Notes

- The texture is loaded through `THREE.TextureLoader` from `/textures/environment/aegisdrive_city_panorama_4k.jpg`.
- The background is rendered as `AegisDriveCitySkySphere` using `THREE.MeshBasicMaterial` with `THREE.BackSide`.
- The packaged panoramic texture is vertically inverted, so the project copy is flipped on the Y axis before use.
- Runtime texture sampling uses Three.js image upload flipping, mipmap filtering, linear magnification, repeat/clamp wrapping, and device max anisotropy to reduce blur in the dashboard camera view.
- Because the source is a 4K equirectangular panorama spread across 360 degrees, the dashboard view still has limited real detail. Local overlay backdrops were intentionally avoided because they create visible seams when the user rotates the scene.
- The texture is not assigned to `scene.environment`, so it does not change vehicle or platform reflections.
- If the texture fails to load, the scene keeps the existing deep blue fallback background and logs a warning.
- Vehicle transform, camera target, OrbitControls limits, label anchors, business panels, Tesla Model Y assets, and sci-fi platform assets are intentionally unchanged.
