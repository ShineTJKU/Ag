# scripts/acceptance/start.ps1
# Start the Go Cloud API server natively for acceptance testing against the test stack.
# Prerequisites:
#   docker compose -f infra/docker/docker-compose.test.yml up -d
# Usage:
#   cd apps/cloud-api-go
#   powershell -ExecutionPolicy Bypass -File ../../scripts/acceptance/start.ps1
#
# This is for local development/test only. For full Docker deployment, use:
#   docker compose -f infra/docker/docker-compose.platform-qbft.yml --env-file configs/env/platform.qbft.local.env up -d --build

$env:DATABASE_URL = "mysql+pymysql://root:root@127.0.0.1:3307/aegisdrive"
$env:JWT_SECRET = "aegisdrive-acceptance-test-jwt-secret-2025"
$env:BESU_RPC_URL = "http://127.0.0.1:8545"
$env:CHAIN_ID = "20261209"
$env:ANCHOR_SIGNER_PRIVATE_KEY = "cade718ebeee57f45196f2c9d8948815e472808c63bb8eb805e5b75ed67d14be"
$env:SERVER_PORT = "8099"
$env:MINIO_ENDPOINT = "127.0.0.1:9000"
$env:MINIO_ACCESS_KEY = "minioadmin"
$env:MINIO_SECRET_KEY = "minioadmin"
$env:MINIO_BUCKET = "aegisdrive"
$env:AEGIS_BOOTSTRAP_ADMIN_PASSWORD = "AegisDrive@123456"
$env:ENVIRONMENT = "development"

go run -buildvcs=false ./cmd/cloud-api
