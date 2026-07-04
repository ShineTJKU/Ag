param()

. (Join-Path $PSScriptRoot "_aegisdrive_fullstack_common.ps1")

$root = Get-AegisRoot
$ts = Get-AegisTimestamp
$log = Join-Path $root "logs\package_release_$ts.log"

Write-AegisLog $log "Packaging release bundle"
Push-Location $root
try {
    python scripts/aegisdrive_delivery_generator.py --only-package | Tee-Object -FilePath $log -Append | Out-Host
    if (Test-Path (Join-Path $root "scripts\export_source_snapshot.ps1")) {
        powershell -ExecutionPolicy Bypass -File (Join-Path $root "scripts\export_source_snapshot.ps1") | Tee-Object -FilePath $log -Append | Out-Host
    }
} finally {
    Pop-Location
}
