# TASK-034 validation evidence

- task: TASK-034-GATEWAY-CPP-RUNTIME-PORTABILITY
- result: PASS
- timestamp: 2026-08-10T18:05:00+08:00
- environment: Windows 11; CMake MinGW Makefiles; MSYS2 UCRT64 GCC; Git MinGW directory intentionally first in PATH

## Root-cause replay

Before the fix, running the existing executable with Git's MinGW directory first returned
`-1073741511` (`0xc0000139`) and showed the `codecvt_utf8_utf16_base` entry-point dialog.
With `C:\msys64\ucrt64\bin` first, the same binary passed. This proves a runtime DLL ABI
collision, not a ConsumptionStore test failure.

## Fix

`CMakeLists.txt` now applies `-static-libgcc -static-libstdc++` to Windows GNU targets.
The protocol, storage implementation, and test sources are unchanged.

## Acceptance replay

```powershell
cmake -S apps/gateway-cpp -B apps/gateway-cpp/build-rm2-08e -G "MinGW Makefiles" -DCMAKE_BUILD_TYPE=Release
cmake --build apps/gateway-cpp/build-rm2-08e --parallel 4
$env:Path='C:\Program Files\Git\mingw64\bin;' + (($env:Path -split ';' | Where-Object { $_ -ne 'C:\msys64\ucrt64\bin' }) -join ';')
apps/gateway-cpp/build-rm2-08e/aegisdrive_gateway_consumption_store_tests.exe
ctest --test-dir apps/gateway-cpp/build-rm2-08e --output-on-failure
```

Results:

```text
PASS test_consumption_store
100% tests passed, 0 tests failed out of 5
ctest_exit=0
```

The rebuilt consumption-store executable imports `libwinpthread-1.dll` and Windows CRT
components only; it no longer imports `libstdc++-6.dll` or `libgcc_s_seh-1.dll`.
