param([string]$Configuration="Release")

# P2-2: aegis-cpp-check.ps1 must be a real verification gate, not a silent pass.
# Previous issues fixed here:
#   1. Single hardcoded binary path (cockpit-runtime\gateway-cpp\build\Release\...) did not
#      match CMake multi-config output layouts. Now we probe candidate paths.
#   2. Start-Process failure was swallowed, leaving $proc null, and the
#      `finally` block called `Stop-Process -Id $null`, which is a no-op that
#      masked the real failure. Now we exit non-zero immediately if the binary
#      cannot be launched.
#   3. The `finally` block only stops a process that exists and has not yet
#      exited, so we never call Stop-Process with an invalid PID.

$ErrorActionPreference = "Stop"
Set-StrictMode -Version Latest

$root = Split-Path -Parent $PSScriptRoot

$candidates = @(
    (Join-Path $root "cockpit-runtime\gateway-cpp\build\$Configuration\aegisdrive_gateway.exe"),
    (Join-Path $root "cockpit-runtime\gateway-cpp\build\aegisdrive_gateway.exe"),
    (Join-Path $root "cockpit-runtime\gateway-cpp\build\Release\aegisdrive_gateway.exe"),
    (Join-Path $root "cockpit-runtime\gateway-cpp\build\Debug\aegisdrive_gateway.exe"),
    (Join-Path $root "cockpit-runtime\gateway-cpp\out\build\$Configuration\aegisdrive_gateway.exe"),
    (Join-Path $root "cockpit-runtime\gateway-cpp\out\build\Release\aegisdrive_gateway.exe")
)

$exe = $null
foreach ($candidate in $candidates) {
    if (Test-Path $candidate) {
        $exe = $candidate
        break
    }
}

if (-not $exe) {
    Write-Host "[aegis-cpp-check] No gateway binary found in any candidate path:" -ForegroundColor Red
    foreach ($c in $candidates) {
        Write-Host "  - $c"
    }
    Write-Host "[aegis-cpp-check] Attempting build via aegis-cpp-build.ps1 -Configuration $Configuration"
    $buildScript = Join-Path $PSScriptRoot "aegis-cpp-build.ps1"
    if (-not (Test-Path $buildScript)) {
        Write-Host "[aegis-cpp-check] aegis-cpp-build.ps1 not found, cannot auto-build. EXIT 1" -ForegroundColor Red
        exit 1
    }
    & $buildScript -Configuration $Configuration
    if ($LASTEXITCODE -ne 0) {
        Write-Host "[aegis-cpp-check] Build failed (exit $LASTEXITCODE). EXIT 1" -ForegroundColor Red
        exit 1
    }
    # Re-probe after build.
    foreach ($candidate in $candidates) {
        if (Test-Path $candidate) {
            $exe = $candidate
            break
        }
    }
    if (-not $exe) {
        Write-Host "[aegis-cpp-check] Build reported success but binary still not found. EXIT 1" -ForegroundColor Red
        exit 1
    }
}

Write-Host "[aegis-cpp-check] Binary: $exe" -ForegroundColor Green

$proc = $null
try {
    $proc = Start-Process -FilePath $exe -PassThru -WindowStyle Hidden
    if (-not $proc) {
        Write-Host "[aegis-cpp-check] Start-Process returned null. EXIT 1" -ForegroundColor Red
        exit 1
    }
    Write-Host "[aegis-cpp-check] PID: $($proc.Id)"
    Start-Sleep -Seconds 2

    try {
        $health = Invoke-RestMethod "http://127.0.0.1:8200/health" -TimeoutSec 5
        Write-Host "[aegis-cpp-check] Health probe:" -ForegroundColor Green
        $health | ConvertTo-Json -Depth 4
        Write-Host "[aegis-cpp-check] PASS" -ForegroundColor Green
        exit 0
    } catch {
        Write-Host "[aegis-cpp-check] Health probe FAILED: $($_.Exception.Message)" -ForegroundColor Red
        exit 1
    }
} finally {
    # Only stop a process that exists (Start-Process succeeded) AND has not
    # already exited. This avoids the previous bug where Stop-Process was
    # called with a null/empty PID, masking real launch failures.
    if ($proc -and -not $proc.HasExited) {
        try {
            Stop-Process -Id $proc.Id -Force
        } catch {
            # Best-effort cleanup; the process may have exited between checks.
        }
    }
}
