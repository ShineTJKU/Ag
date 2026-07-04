param([string]$Profile="local")
$env:AEGIS_PROFILE=$Profile
python -m aegisdrive_testbench run --suite deployment --profile $Profile
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
powershell -ExecutionPolicy Bypass -File .\scripts\aegis-cpp-check.ps1
