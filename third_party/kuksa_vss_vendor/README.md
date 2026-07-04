# KUKSA / VSS Vendor Subset

## Status

| Component              | Status       | Notes                                      |
|------------------------|--------------|--------------------------------------------|
| KUKSA Databroker       | **PLANNED**  | Full runtime integration in a future release |
| VSS signal subset      | **INTEGRATED** | 25-signal subset for AegisDrive security demo |

## Contents

- `SOURCE.md` — upstream attribution (COVESA VSS, MPL-2.0)
- `LICENSE` — Mozilla Public License 2.0 full text
- `NOTICE.md` — copyright and attribution notice
- `MODIFICATIONS.md` — description of the 25-signal subset
- `PATCHES.md` — selection criteria and adaptation notes
- `vss_subset/aegisdrive_vss_signals.yaml` — signal definitions (YAML)
- `vss_subset/aegisdrive_vss_signals.json` — signal definitions (JSON)

## Signal domains

The 25 signals span five domains:

| Domain      | Count | Examples                                        |
|-------------|-------|-------------------------------------------------|
| Vehicle     | 1     | Vehicle.Speed                                    |
| Powertrain  | 3     | Transmission gear, battery SoC (Current/Target)  |
| Body/Cabin  | 5     | Door locks, door open status                    |
| Chassis     | 2     | Brake pedal position, steering wheel angle       |
| OTA         | 6     | Versions, partitions, install status, rollback   |
| Security    | 8     | Gateway/Vehicle ID, binding, identity, auth, decisions |

## Architecture note

AegisDrive currently uses an in-process `AegisVehicleSignalBus` with
VSS-style paths and HTTP APIs. The signal naming and structure are
intentionally aligned with COVESA VSS so that KUKSA Databroker (or a
KUKSA client bridge) can replace the in-process bus without changing
cockpit or gateway contracts.
