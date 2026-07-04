# Signal Integration Status

Status: PARTIAL

Current runtime uses Vehicle Simulator and local signal adapters. Real VSS/KUKSA and SOME/IP production integration is not complete and must not be shown as `DONE`.

Current state:

- VSS/KUKSA: PARTIAL
- SOME/IP: PLANNED
- Vehicle Simulator/local signal adapter: ACTIVE test/runtime source

Planned VSS/KUKSA signals:

- `Vehicle.Speed`
- `Vehicle.Powertrain.Transmission.CurrentGear`
- `Vehicle.Body.Doors`
- `Vehicle.OBD.StateOfCharge`

Planned SOME/IP contract:

- OTA service: service id TBD, install status method id TBD
- Door lock service: service id TBD, lock/unlock method id TBD
- V2X event service: service id TBD, emergency/risk candidate method id TBD

Safety boundary:

- Gateway remains the decision point for OTA, Digital Key, and V2X.
- Signal adapters provide vehicle state only; they do not mark security actions successful.
