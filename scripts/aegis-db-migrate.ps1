param(
  [string]$ProjectRoot = (Resolve-Path "$PSScriptRoot\..").Path
)

$env:PYTHONPATH = "$ProjectRoot\apps\cloud-api;$ProjectRoot\packages\core"
python -c "from app.db.session import init_db; init_db(); print('AegisDrive MySQL schema migration complete')"
