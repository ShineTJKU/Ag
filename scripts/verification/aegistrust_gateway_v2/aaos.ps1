$ErrorActionPreference = 'Stop'
$repo = (Resolve-Path (Join-Path $PSScriptRoot '..\..\..')).Path
$gateway = Join-Path $repo 'apps\aegistrust-gateway-go'
$mod = Get-ChildItem -Path $env:TEMP -Filter 'aegis-gateway-*.mod' -File -ErrorAction SilentlyContinue |
    Sort-Object LastWriteTime -Descending | Select-Object -First 1
Push-Location $gateway
try {
    if ($null -ne $mod) { go test ("-modfile=" + $mod.FullName) -mod=mod ./internal/presentation/... -count=1 }
    else { go test ./internal/presentation/... -count=1 }
    if ($LASTEXITCODE -ne 0) { throw 'presentation tests failed' }
} finally { Pop-Location }
$cockpit = Join-Path $repo 'apps\aaos-cockpit'
$client = Get-Content (Join-Path $cockpit 'app\src\main\java\com\aegisdrive\cockpit\GatewayClient.kt') -Raw
if ($client -match 'Bearer|Authorization:|privateKey|CEK|cloud-api|simulator') { throw 'AAOS client contains forbidden authority/write credentials' }
if (-not (Test-Path (Join-Path $cockpit 'app\src\main\AndroidManifest.xml'))) { throw 'AAOS manifest missing' }
$wrapper = Join-Path $cockpit 'gradlew.bat'
if (-not (Test-Path $wrapper)) { throw 'AAOS Gradle wrapper missing' }
Push-Location $cockpit
try {
    & $wrapper test lint assembleDebug --no-daemon --console=plain
    if ($LASTEXITCODE -ne 0) { throw "AAOS Gradle verification failed (exit $LASTEXITCODE)" }
} finally { Pop-Location }
Write-Output 'AAOS_BUILD_PASS'
Write-Output 'AAOS_PASS'
