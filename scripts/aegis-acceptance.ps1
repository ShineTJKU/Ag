param([string]$Profile="local")
$env:AEGIS_PROFILE=$Profile
python -m aegisdrive_testbench run --suite gateway_http_contract --profile $Profile
if ($LASTEXITCODE -ne 0) { exit $LASTEXITCODE }
python -m aegisdrive_testbench run --suite full_acceptance --profile $Profile
