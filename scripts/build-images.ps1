$Version = if ($env:AEGISDRIVE_VERSION) { $env:AEGISDRIVE_VERSION } else { '0.1.0' }
docker build -t aegisdrive/cloud-api-go:$Version -f apps/cloud-api-go/Dockerfile apps/cloud-api-go
docker build -t aegisdrive/gateway-cpp:$Version -f cockpit-runtime/gateway-cpp/Dockerfile cockpit-runtime/gateway-cpp
docker build -t aegisdrive/signal-hub:$Version -f apps/signal-hub/Dockerfile apps/signal-hub
docker build -t aegisdrive/vehicle-digital-twin:$Version -f apps/vehicle-digital-twin/Dockerfile apps/vehicle-digital-twin
docker build -t aegisdrive/console-web:$Version -f infra/docker/Dockerfile.console-web .
