$Version = if ($env:AEGISDRIVE_VERSION) { $env:AEGISDRIVE_VERSION } else { '0.1.0' }
New-Item -ItemType Directory -Force dist | Out-Null
docker save aegisdrive/cloud-api-go:$Version aegisdrive/gateway-cpp:$Version aegisdrive/signal-hub:$Version aegisdrive/vehicle-digital-twin:$Version aegisdrive/console-web:$Version -o dist/aegisdrive-images-$Version.tar
