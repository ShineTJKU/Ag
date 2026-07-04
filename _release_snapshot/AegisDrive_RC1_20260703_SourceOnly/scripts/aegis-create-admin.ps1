param(
  [string]$ProjectRoot = (Resolve-Path "$PSScriptRoot\..").Path
)

$env:PYTHONPATH = "$ProjectRoot\apps\cloud-api;$ProjectRoot\packages\core"
python -c "from app.db.session import SessionLocal, init_db; from app.services.platform_seed import seed_platform; init_db(); db=SessionLocal(); seed_platform(db); db.close(); print('default admin ensured: admin / AegisDrive@123456')"
