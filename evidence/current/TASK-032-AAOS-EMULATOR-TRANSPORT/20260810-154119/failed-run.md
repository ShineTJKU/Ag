# Failed run record

- Timestamp: 2026-08-10 15:41:19 +08:00
- Command attempted: `adb -s emulator-5554 devices` from a shell without the Android SDK platform-tools directory on PATH
- Result: ERROR, `adb` was not recognized by the shell
- Remediation: reran the same device checks with the configured absolute tool path `C:\Users\29170\AppData\Local\Android\Sdk\platform-tools\adb.exe`; all device/install/start checks then passed.
