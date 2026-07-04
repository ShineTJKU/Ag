# Source

- CagriCatik Automotive-OTA / OTA: https://github.com/CagriCatik/OTA

Use in AegisDrive:

- A/B partition and rollback runtime: `apps/vehicle-simulator/src/ota_runtime.py`
- Gateway-mediated OTA install API: `POST /gateway/ota/install`
- Simulator install executor: `POST /simulator/ota/install`

The simulator rejects installs unless the Gateway decision is `ALLOW`.
