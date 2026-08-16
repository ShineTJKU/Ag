# Dependency decision

- `three@0.185.1`: WebGL2 renderer, scene, camera, lights, and GPU lifecycle.
- `three-globe@2.45.2`: reusable Three.js globe object with polygon, point, and particle layers.
- `topojson-client@3.1.0`: converts the bundled TopoJSON country object to GeoJSON.
- `world-atlas@2.0.2`: bundled Natural Earth country boundaries; no remote map tiles.
- `d3-geo@3.1.1`: equirectangular SVG fallback projection and deterministic land containment.

Type packages are installed for `three`, `topojson-client`, and `d3-geo`. The 3D engine is dynamically imported by `GlobeCanvas` so the normal page shell does not require a WebGL context during unit tests.
