# TASK-036 acceptance run

- timestamp: 2026-08-10 19:15 Asia/Shanghai
- base_commit: `f69e9402cbe9a13fd01f304e7954a8f411c11e6b`
- implementation_commit: `b214b57`
- device: `emulator-5554` / Automotive_1408p_landscape
- Gateway condition: endpoint unavailable; read-only error state exercised

## Commands and results

### Android build

```powershell
./gradlew.bat :app:assembleDebug --offline
```

- exit_code: `0`
- result: `PASS`
- summary: `BUILD SUCCESSFUL`; 33 actionable tasks

### Android lint

```powershell
./gradlew.bat :app:lintDebug --offline
```

- exit_code: `0`
- result: `PASS`
- summary: `BUILD SUCCESSFUL`; 26 actionable tasks

### Runtime installation and launch

```powershell
adb install -r apps/aaos-cockpit/app/build/outputs/apk/debug/app-debug.apk
adb shell am force-stop com.aegisdrive.cockpit
adb shell am start -n com.aegisdrive.cockpit/.MainActivity
```

- exit_code: `0`
- result: `PASS`
- install_result: `Success`

### Runtime UI assertion

UIAutomator assertions returned:

```text
PASS AegisDrive vehicle digital twin home
PASS Interactive Tesla Model Y vehicle view
PASS Vehicle status strip
PASS Gateway trust capsule
PASS Read-only lighting controls
PASS legacy full-height panels absent
PASS lighting strip is read-only
```

## Visual review

`screen-first-pass.png` retained the first design pass. It exposed three visual issues:
the top strip and trust card were too heavy, the ground shadow had a hard edge, and the
vehicle faced away from the supplied reference direction. The final `screen.png` shows the
remediation: a lighter edge status layer, compact trust capsule, soft radial shadow, cyan
body paint, and a large front-left three-quarter vehicle view over a continuous horizon.

The Gateway error state remains visible but does not obscure the vehicle. Lighting controls
are labelled in driver language and remain non-clickable until a separately authorized
vehicle-control/VHAL slice exists.
