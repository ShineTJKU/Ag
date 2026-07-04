# AegisDrive Vehicle Simulator

Vehicle-side runtime for the AegisDrive open-source simulator layer.

Open-source basis:

- VSS/KUKSA-style signal paths
- Automotive-OTA-inspired A/B partition and rollback runtime
- Gateway-mediated Digital Key, OTA, and V2X decisions

Run:

```powershell
scripts/run_vehicle_simulator.ps1
```

Default HTTP port: `8400`.

Important boundary:

- `POST /simulator/signals` writes only local simulator state.
- `POST /simulator/digital-key/request` changes locks only after Gateway `ALLOW`.
- `POST /simulator/ota/install` requires `gateway_decision=ALLOW`.
- `POST /simulator/v2x/message` never confirms trust by itself.
