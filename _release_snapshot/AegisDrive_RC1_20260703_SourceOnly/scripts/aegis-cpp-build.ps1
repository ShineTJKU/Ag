param([string]$Configuration="Release")
$root = Split-Path -Parent $PSScriptRoot
$buildDir = Join-Path $root "apps\gateway-cpp\build"
cmake -S (Join-Path $root "apps\gateway-cpp") -B $buildDir
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
cmake --build $buildDir --config $Configuration
exit $LASTEXITCODE
