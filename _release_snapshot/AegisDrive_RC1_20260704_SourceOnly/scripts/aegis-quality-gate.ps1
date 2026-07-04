param([string]$Profile="local")
$env:AEGIS_PROFILE=$Profile
python -m compileall packages apps scripts aegisdrive_testbench sitecustomize.py
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
powershell -ExecutionPolicy Bypass -File .\scripts\aegis-cpp-build.ps1
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
python -m aegisdrive_testbench run --suite gateway_http_contract --profile $Profile
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
python -m aegisdrive_testbench run --suite full_acceptance --profile $Profile
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
Push-Location apps\console-web
npm run build
$code = $LASTEXITCODE
Pop-Location
exit $code
