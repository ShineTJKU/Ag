param([string]$Configuration="Release")
$root = Split-Path -Parent $PSScriptRoot
$sourceDir = Join-Path $root "cockpit-runtime\gateway-cpp"
$buildDir = Join-Path $root "cockpit-runtime\gateway-cpp\build"
$cache = Join-Path $buildDir "CMakeCache.txt"
if (Test-Path $cache) {
    $cacheText = Get-Content -Raw -Path $cache
    if ($cacheText -match [regex]::Escape("apps/gateway-cpp") -or $cacheText -match [regex]::Escape("apps\gateway-cpp")) {
        Remove-Item -LiteralPath $buildDir -Recurse -Force
    }
}
cmake -S $sourceDir -B $buildDir
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
cmake --build $buildDir --config $Configuration
exit $LASTEXITCODE
