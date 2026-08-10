# TASK-034 Gateway C++ Windows Runtime Portability

## Status

| Field | Value |
|------|------|
| decision_status | RATIFIED |
| implementation_status | IN_PROGRESS |
| validation_status | UNTESTED |
| integration_status | NOT_COMMITTED |
| acceptance_status | NOT_REVIEWED |
| final_status | ACTIVE |
| parent | RM2-08E / RM2-08D |
| max_remediation_rounds | 2 |

## Authorization and finding

The owner supplied a Windows entry-point error from
`aegisdrive_gateway_consumption_store_tests.exe`. Reproduction shows the executable
requires MSYS2 UCRT64 `libstdc++-6.dll`, while a Git/other MinGW runtime can be resolved
first by Explorer. The resulting ABI mismatch raises `0xc0000139` before the test starts.

## Goal

Make Windows GNU-built Gateway executables self-contained with respect to the GCC C++ and
GCC support runtimes. This removes PATH-order dependence without changing protocol,
storage, or production behavior.

## Allowed paths

```text
apps/gateway-cpp/CMakeLists.txt
tasks/authorized/TASK-034-GATEWAY-CPP-RUNTIME-PORTABILITY.md
evidence/current/TASK-034-GATEWAY-CPP-RUNTIME-PORTABILITY/**
```

## Forbidden paths

```text
apps/gateway-cpp/src/**
apps/gateway-cpp/include/**
packages/**
docs/baseline/**
docs/governance/**
evidence/archive/**
tasks/completed/**
external dependency versions, protocol/schema/API changes
```

## Acceptance

```powershell
cmake -S apps/gateway-cpp -B apps/gateway-cpp/build-rm2-08e -G "MinGW Makefiles" -DCMAKE_BUILD_TYPE=Release
cmake --build apps/gateway-cpp/build-rm2-08e
ctest --test-dir apps/gateway-cpp/build-rm2-08e --output-on-failure
```

The consumption-store executable must run with Git's MinGW directory before MSYS2 in
`PATH`, and its import table must not require `libstdc++-6.dll` or `libgcc_s_seh-1.dll`.
