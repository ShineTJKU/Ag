$ErrorActionPreference = "Stop"
$ProjectRoot = "c:\Users\29170\Desktop\AegisDrive"
$v = "VEH-OTA-GW"
$g = "GW-OTA-GW"
$p = 18200
$dir = "$ProjectRoot\runtime\vehicles\$v"

$psi = New-Object System.Diagnostics.ProcessStartInfo
$psi.FileName = "$ProjectRoot\apps\gateway-cpp\build\aegisdrive_gateway.exe"
$psi.WorkingDirectory = "$ProjectRoot\apps\gateway-cpp\build"
$psi.UseShellExecute = $false
$psi.EnvironmentVariables["AEGIS_GATEWAY_ID"] = $g
$psi.EnvironmentVariables["AEGIS_VEHICLE_ID"] = $v
$psi.EnvironmentVariables["AEGIS_GATEWAY_PORT"] = "$p"
$psi.EnvironmentVariables["AEGIS_GATEWAY_PROFILE_PATH"] = "$dir\identity\profile.json"
$psi.EnvironmentVariables["AEGIS_GATEWAY_PRIVATE_KEY_PATH"] = "$dir\identity\gateway.key"
$psi.EnvironmentVariables["AEGIS_GATEWAY_RUNTIME_DIR"] = $dir
$psi.EnvironmentVariables["AEGIS_GATEWAY_OTA_RUNTIME_DIR"] = "$dir\ota"
$psi.EnvironmentVariables["AEGIS_GATEWAY_EVIDENCE_DIR"] = "$dir\evidence"
$psi.EnvironmentVariables["AEGIS_GATEWAY_URL"] = "http://127.0.0.1:$p"
$psi.EnvironmentVariables["AEGIS_CLOUD_BASE_URL"] = "http://127.0.0.1:8000"
$psi.EnvironmentVariables["AEGIS_CLOUD_API_URL"] = "http://127.0.0.1:8000"
$psi.EnvironmentVariables["AEGIS_GATEWAY_VEHICLE_SIMULATOR_URL"] = "http://127.0.0.1:18400"
$psi.EnvironmentVariables["AEGIS_SIMULATOR_URL"] = "http://127.0.0.1:18400"
$psi.EnvironmentVariables["AEGIS_GATEWAY_RUNTIME_PROFILE_PATH"] = "$dir\identity\profile.json"

$proc = [System.Diagnostics.Process]::Start($psi)
Start-Sleep -Seconds 4
$alive = -not $proc.HasExited
Write-Host "Gateway pid=$($proc.Id) alive=$alive"

if ($alive) {
    try {
        $r = Invoke-WebRequest "http://127.0.0.1:$p/gateway/health" -UseBasicParsing -TimeoutSec 5
        $health = $r.Content | ConvertFrom-Json
        Write-Host "binding_active=$($health.binding_active) status=$($health.status)"
        Write-Host "binding_status=$($health.binding_status) cloud_verified=$($health.cloud_verified_binding_status)"
    } catch {
        Write-Host "Health check failed: $($_.Exception.Message)"
    }
} else {
    Write-Host "Gateway exited with code=$($proc.ExitCode)"
}
