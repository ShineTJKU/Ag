# Preserved failed run

```powershell
$env:Path='C:\Program Files\Git\mingw64\bin;' + (($env:Path -split ';' | Where-Object { $_ -ne 'C:\msys64\ucrt64\bin' }) -join ';')
& .\aegisdrive_gateway_consumption_store_tests.exe
```

Result before the CMake fix: exit code `-1073741511` (`0xc0000139`), Windows reported that
the `codecvt_utf8_utf16_base` entry point could not be found. The same binary passed only
when MSYS2 UCRT64 preceded Git in `PATH`.
