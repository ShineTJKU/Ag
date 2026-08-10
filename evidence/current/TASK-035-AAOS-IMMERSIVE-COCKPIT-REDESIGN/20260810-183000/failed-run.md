# Failed run retained for TASK-035

- timestamp: 2026-08-10 18:20 Asia/Shanghai
- result: ERROR (WebView model load)

Initial implementation loaded the page with `file:///android_asset/vehicle/index.html`.
The WebView could render the page shell, but the GLTF loader could not fetch the dependent
model through the file scheme:

```text
Fetch API cannot load file:///android_asset/vehicle/models/tesla_model_y/scene.gltf.
URL scheme "file" is not supported.
```

Remediation: the native `WebViewClient` now serves only the task-owned `/vehicle/` asset
tree through the local `https://aegisdrive.local/` origin, including MIME types for HTML,
JavaScript, glTF, BIN, PNG, and JPEG. The final runtime replay loaded the model and showed
the Tesla Model Y canvas without the unavailable-model label.
