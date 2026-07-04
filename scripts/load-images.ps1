$Version = if ($env:AEGISDRIVE_VERSION) { $env:AEGISDRIVE_VERSION } else { '0.1.0' }
docker load -i dist/aegisdrive-images-$Version.tar
