# Preserved failed runs

These failures were environment/toolchain blockers and are retained as required by the
acceptance policy. No code claim was made from them.

## 2026-08-10 initial run

```powershell
$env:GOWORK='off'
go test ./internal/service ./internal/presentation
```

Result: `FAIL`; direct access to `proxy.golang.org` timed out while fetching
`modernc.org/sqlite v1.46.1`.

## 2026-08-10 proxy run before module-graph repair

```powershell
$env:HTTP_PROXY='http://127.0.0.1:7890'
$env:HTTPS_PROXY='http://127.0.0.1:7890'
$env:ALL_PROXY='http://127.0.0.1:7890'
$env:GOWORK='off'
go test ./internal/service ./internal/presentation
```

Result: `FAIL`; Go requested `go mod tidy` because the Gateway module did not declare the
local `aegisdrive/canonical` edge and its sqlite transitive graph. The manifest was then
closed with the existing sqlite version and local canonical replacement only.
