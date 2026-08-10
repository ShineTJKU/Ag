# TASK-032 acceptance evidence

- Timestamp: 2026-08-10 15:41:19 +08:00
- Host: Windows; Android Studio project `apps/aaos-cockpit`
- Emulator: `sdk_gcar_x86_64`, API 35, physical size 1408x792 (Automotive landscape)
- APK: `com.aegisdrive.cockpit`, debug variant

## Commands and results

1. `./gradlew.bat --no-daemon --console=plain assembleDebug --offline`
   - PASS (`BUILD SUCCESSFUL`)
2. `./gradlew.bat --no-daemon --console=plain lintDebug --offline`
   - PASS (`BUILD SUCCESSFUL`)
3. `adb -s emulator-5554 devices`
   - PASS: `emulator-5554 device`
4. `adb -s emulator-5554 install -r app/build/outputs/apk/debug/app-debug.apk`
   - PASS: `Success`
5. `adb -s emulator-5554 shell am start -n com.aegisdrive.cockpit/.MainActivity`
   - PASS: MainActivity resumed in `dumpsys activity activities`
6. Runtime denial check:
   `adb -s emulator-5554 logcat -d -v brief | Select-String 'Cleartext|NetworkSecurity|FATAL'`
   - PASS: no matches for cleartext/network-security denial or fatal crash
7. UI dump:
   `adb -s emulator-5554 shell uiautomator dump /sdcard/window.xml`
   - PASS: package `com.aegisdrive.cockpit`; `AegisTrust Cockpit`; `GATEWAY ERROR`; OTA / FIRMWARE and DIGITAL KEY cards present

## Runtime boundary result

The app now reaches the Gateway transport path without Android cleartext-policy
failure. The screen remains fail-closed with `GATEWAY ERROR` because no service
is listening on `10.0.2.2:8081`; this is an expected separate integration
blocker and is not reported as LIVE.

## Changed paths

- `apps/aaos-cockpit/app/src/debug/AndroidManifest.xml`
- `apps/aaos-cockpit/app/src/debug/res/xml/debug_network_security_config.xml`
- `tasks/authorized/TASK-032-AAOS-EMULATOR-TRANSPORT.md`
