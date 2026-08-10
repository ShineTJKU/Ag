# TASK-037 acceptance run

- timestamp: 2026-08-10 19:45 Asia/Shanghai
- base_commit: `a5c1c1efc0e36da29d3f92f4fe3b6a5d9bfd85d1`
- implementation_commit: `e26f1da`
- device: `emulator-5554` / Automotive_1408p_landscape
- Gateway condition: endpoint unavailable; no domain completion was claimed

## Commands and results

| Command | Exit code | Result |
|---|---:|---|
| `./gradlew.bat :app:assembleDebug --offline` | 0 | PASS |
| `./gradlew.bat :app:lintDebug --offline` | 0 | PASS |
| `adb install -r app-debug.apk` | 0 | PASS (`Success`) |

## Runtime checks

- Vehicle mode: PASS. The Tesla model remained visible and the translucent lighting strip
  was present.
- OTA: PASS. `签名验证 → 云端许可 → 分块校验 → 安装证明` was visible with
  `等待 Gateway` and the no-fabrication boundary message.
- Digital Key: PASS. `身份验证 → 权限租约 → 计数检查 → 使用回执` was visible.
- V2X: PASS on isolated replay. `伪名轮换 → 信任查询 → 法定人数 → 证据记录`
  was visible.
- Trust: PASS. `授权决策 → 车辆执行 → 证据回执 → 可信终态` was visible.
- Touch containment: PASS. WebView touch input is consumed by the native host so feature
  tab selection no longer rotates the vehicle or exposes the underbody.
- Write boundary: PASS. Feature tabs only update native presentation; no network write,
  VHAL action, or business command is connected.

## Visual evidence

- `screen-home.png`: translucent vehicle mode and lighting strip.
- `screen-ota.png`: OTA process sheet in the offline/no-snapshot state.
- `failed-run.md`: retained UIAutomator timing failure and isolated replay result.

When a real Gateway snapshot contains an OTA, Digital Key, or V2X event, the selected sheet
uses the event domain, state, operation ID, observed time, and receipt ID. Without that
evidence it says `等待真实事件` and never marks the workflow complete.
