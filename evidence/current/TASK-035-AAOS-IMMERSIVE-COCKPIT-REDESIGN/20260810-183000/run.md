# TASK-035 acceptance evidence

- timestamp: 2026-08-10 18:31 Asia/Shanghai
- scope: AAOS immersive cockpit screen redesign
- device: `emulator-5554` / Automotive_1408p_landscape
- apk: `apps/aaos-cockpit/app/build/outputs/apk/debug/app-debug.apk`

## Implementation

The screen now uses a dark graphite cockpit palette with a central local WebView stage,
a replaceable Tesla Model Y glTF hero model, left drive-status rail, right Gateway trust
spine, and a bottom read-only domain dock for OTA, Digital Key, V2X Trust, and Safety Lab.
The native layer remains the owner of Gateway V2 snapshot fields and safety messaging; the
WebView only renders the local model and does not expose business actions.

Reused material-library assets:

```text
apps/console-web/public/models/tesla_model_y/scene.gltf
apps/console-web/public/models/tesla_model_y/scene.bin
apps/console-web/public/models/tesla_model_y/textures/*
```

The model is bundled under `apps/aaos-cockpit/app/src/main/assets/vehicle/models/tesla_model_y/`.

## Build gates

| Command | Result |
|---|---|
| `./gradlew.bat :app:assembleDebug --offline` | PASS |
| `./gradlew.bat :app:lintDebug --offline` | PASS |

## Runtime replay

The APK was installed and launched on `emulator-5554`. UIAutomator observed:

- `AEGISDRIVE` / `VEHICLE TRUST CONSOLE`
- WebView canvas with content description `Interactive Tesla Model Y vehicle view`
- `DRIVE STATUS` and `TRUST SPINE`
- `OTA / FIRMWARE`, `DIGITAL KEY`, `V2X TRUST`, `SAFETY LAB`
- no `VEHICLE MODEL UNAVAILABLE` text after the asset-interception fix

The captured screen is `screen.png`. The screenshot shows the upright Tesla Model Y model
on the center stage. Gateway was intentionally not running for this isolated UI replay, so
the visible status is `GATEWAY ERROR` / `Read timed out`; the UI remains read-only and the
Gateway V2 source label stays visible.

## Evidence files

- `screen.png` — installed AAOS runtime capture
- `failed-run.md` — first file-scheme load failure and remediation
- `manifest.sha256` — hashes for the task-owned source and bundled assets
