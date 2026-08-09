param()

. (Join-Path $PSScriptRoot "_aegisdrive_fullstack_common.ps1")

$root = Get-AegisRoot
$ts = Get-AegisTimestamp
$distRoot = Join-Path $root "dist\local-cockpit"
$packageRoot = Join-Path $distRoot "AegisDrive-Local-Cockpit_$ts"
$log = Join-Path $root "logs\package_local_cockpit_$ts.log"

Ensure-AegisDir $distRoot
Ensure-AegisDir $packageRoot
Ensure-AegisDir (Join-Path $packageRoot "gateway\config")
Ensure-AegisDir (Join-Path $packageRoot "vehicle-simulator\src")
Ensure-AegisDir (Join-Path $packageRoot "config")
Ensure-AegisDir (Join-Path $packageRoot "scripts")
Ensure-AegisDir (Join-Path $packageRoot "logs")
Ensure-AegisDir (Join-Path $packageRoot "evidence")

$qtExe = Get-Item (Join-Path $root "cockpit-runtime\qt-cockpit\build\aegisdrive_qt_cockpit.exe") -ErrorAction SilentlyContinue
if ($qtExe) {
    Copy-Item $qtExe.FullName (Join-Path $packageRoot "AegisDriveVehicleCockpit.exe") -Force
}

Copy-Item (Join-Path $root "cockpit-runtime\gateway-cpp\build-evidence\Debug\aegisdrive_gateway.exe") (Join-Path $packageRoot "gateway\aegisdrive_gateway.exe") -Force
Copy-Item (Join-Path $root "cockpit-runtime\vehicle-simulator\requirements.txt") (Join-Path $packageRoot "vehicle-simulator\requirements.txt") -Force
Copy-Item (Join-Path $root "scripts\start_simulator.py") (Join-Path $packageRoot "vehicle-simulator\start_simulator.py") -Force
Copy-Item (Join-Path $root "cockpit-runtime\vehicle-simulator\src\*") (Join-Path $packageRoot "vehicle-simulator\src") -Recurse -Force

@'
{
  "cloud_base_url": "http://127.0.0.1:8000"
}
'@ | Out-File -FilePath (Join-Path $packageRoot "config\cloud.json") -Encoding utf8

@'
{
  "gateway_base_url": "http://127.0.0.1:8200",
  "profile_source_required": "CLOUD_API"
}
'@ | Out-File -FilePath (Join-Path $packageRoot "config\gateway.json") -Encoding utf8

@'
{
  "simulator_base_url": "http://127.0.0.1:8400",
  "port": 8400
}
'@ | Out-File -FilePath (Join-Path $packageRoot "config\simulator.json") -Encoding utf8

@'
{
  "vehicle_id": "VH-FLEET-001",
  "gateway_id": "GW-FLEET-001"
}
'@ | Out-File -FilePath (Join-Path $packageRoot "config\vehicle.json") -Encoding utf8

@'
{
  "name": "local-demo",
  "cloud_required_for_closure": true
}
'@ | Out-File -FilePath (Join-Path $packageRoot "config\demo_profile.json") -Encoding utf8

@'
@echo off
setlocal
set PKG_DIR=%~dp0..
powershell -ExecutionPolicy Bypass -NoProfile -Command "$cfg = Get-Content -Raw '%PKG_DIR%\config\cloud.json' | ConvertFrom-Json; $env:AEGIS_CLOUD_BASE_URL = $cfg.cloud_base_url; Start-Process -FilePath '%PKG_DIR%\gateway\aegisdrive_gateway.exe' -WorkingDirectory '%PKG_DIR%\gateway'; Start-Process python -ArgumentList '%PKG_DIR%\vehicle-simulator\start_simulator.py' -WorkingDirectory '%PKG_DIR%\vehicle-simulator'; Start-Sleep -Seconds 3; try { $profile = Invoke-RestMethod 'http://127.0.0.1:8200/gateway/profile' } catch { $profile = $null }; if ($profile -and $profile.profile_source -ne 'CLOUD_API') { Write-Host 'Gateway DEGRADED / profile_source not CLOUD_API' -ForegroundColor Yellow }; if (Test-Path '%PKG_DIR%\AegisDriveVehicleCockpit.exe') { Start-Process '%PKG_DIR%\AegisDriveVehicleCockpit.exe' -WorkingDirectory '%PKG_DIR%' } ; explorer '%PKG_DIR%\logs'"
endlocal
'@ | Out-File -FilePath (Join-Path $packageRoot "scripts\start-local-cockpit.bat") -Encoding ascii

@'
@echo off
taskkill /IM AegisDriveVehicleCockpit.exe /F >nul 2>nul
taskkill /IM aegisdrive_gateway.exe /F >nul 2>nul
for /f "tokens=5" %%p in ('netstat -ano ^| findstr ":8400" ^| findstr "LISTENING"') do taskkill /PID %%p /F >nul 2>nul
'@ | Out-File -FilePath (Join-Path $packageRoot "scripts\stop-local-cockpit.bat") -Encoding ascii

@'
@echo off
powershell -ExecutionPolicy Bypass -NoProfile -Command "try { Invoke-RestMethod 'http://127.0.0.1:8400/simulator/health' | ConvertTo-Json -Depth 8 } catch { $_.Exception.Message }; try { Invoke-RestMethod 'http://127.0.0.1:8200/gateway/profile' | ConvertTo-Json -Depth 8 } catch { $_.Exception.Message }"
'@ | Out-File -FilePath (Join-Path $packageRoot "scripts\check-local-cockpit.bat") -Encoding ascii

@'
@echo off
powershell -ExecutionPolicy Bypass -NoProfile -Command "Compress-Archive -Path '%~dp0..\logs\*','%~dp0..\evidence\*','%~dp0..\config\*' -DestinationPath '%~dp0..\AegisDrive_local_snapshot.zip' -Force"
'@ | Out-File -FilePath (Join-Path $packageRoot "scripts\export-local-snapshot.bat") -Encoding ascii

 $readme = @'
# AegisDrive Local Cockpit

1. Run `scripts\start-local-cockpit.bat`
2. Confirm Cloud API is reachable at the URL in `config\cloud.json`
3. If Gateway profile source is not `CLOUD_API`, treat the package as `DEGRADED`
4. Logs are written into `logs\`
'@
$readme | Out-File -FilePath (Join-Path $packageRoot "README_START_HERE.md") -Encoding utf8

$zipPath = Join-Path $distRoot "AegisDrive-Local-Cockpit_$ts.zip"
if (Test-Path $zipPath) { Remove-Item $zipPath -Force }
Compress-Archive -Path (Join-Path $packageRoot "*") -DestinationPath $zipPath -Force

Write-AegisLog $log "Local cockpit package created: $packageRoot"
Write-AegisLog $log "Zip created: $zipPath"
