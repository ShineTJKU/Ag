# Qt Vehicle Cockpit Contract

Status: PLANNED

The Qt cockpit is not implemented in this repository. It must not be presented as complete until a real Qt application reads vehicle state from the Gateway or Vehicle Simulator APIs.

Planned read-only data contract:

- Vehicle identity: `vehicle_id`, `vin`, `model`
- Motion state: `Vehicle.Speed`, current gear, powertrain mode
- Energy state: `Vehicle.OBD.StateOfCharge`, charging state
- Door state: lock/unlock result from Vehicle Simulator
- OTA state: active slot, staged slot, current version, staged version, install result
- V2X state: latest candidate/confirmed/rejected events from Gateway evidence

Safety boundary:

- Qt does not perform OTA, Digital Key, V2X, or evidence security decisions.
- Qt only displays state produced by Vehicle Simulator, Gateway, Cloud API, and Evidence Audit.
- If Gateway profile is stale or Cloud is unavailable, Qt must display `PROFILE_STALE` or `UNAVAILABLE`, not success.
