# TASK-033 acceptance evidence

- task: TASK-033-GATEWAY-SNAPSHOT-CONTRACT
- result: PASS
- started_at: 2026-08-10T17:35:23+08:00
- environment: Windows; Go 1.24.13; `GOWORK=off`; `GOMODCACHE=C:\Users\29170\go-modcache-writable`; HTTP/HTTPS/ALL proxy `http://127.0.0.1:7890`

## Commands

```powershell
$env:GOMODCACHE='C:\Users\29170\go-modcache-writable'
$env:HTTP_PROXY='http://127.0.0.1:7890'
$env:HTTPS_PROXY='http://127.0.0.1:7890'
$env:ALL_PROXY='http://127.0.0.1:7890'
$env:GOTOOLCHAIN='local'
$env:GOWORK='off'
go test ./internal/service ./internal/presentation
git diff --check
```

## Results

```text
ok  aegisdrive/aegistrust-gateway/internal/service       0.641s
ok  aegisdrive/aegistrust-gateway/internal/presentation  (cached)
git diff --check: exit 0
```

The service test verifies the V2 fields, `source=gateway-v2`, integer `observed_at`,
`signals.gear=UNKNOWN`, non-interactive default, and absence of legacy `gateway_state`.

## Changed paths

```text
apps/aegistrust-gateway-go/go.mod
apps/aegistrust-gateway-go/internal/service/service.go
apps/aegistrust-gateway-go/internal/service/service_test.go
tasks/authorized/TASK-033-GATEWAY-SNAPSHOT-CONTRACT.md
```
