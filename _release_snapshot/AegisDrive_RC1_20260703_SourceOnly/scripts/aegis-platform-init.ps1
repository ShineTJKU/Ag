param(
  [string]$ComposeFile = "infra/docker/docker-compose.platform-cloudchain.yml",
  [string]$EnvFile = "configs/env/platform.local.env"
)

docker compose -f $ComposeFile --env-file $EnvFile up -d mysql minio
Start-Sleep -Seconds 10
& "$PSScriptRoot\aegis-db-migrate.ps1"
& "$PSScriptRoot\aegis-create-admin.ps1"
Write-Host "AegisDrive platform init complete"
