# KUKSA / VSS reference

This folder records the open-source basis used by AegisDrive's VSS-style signal
runtime.

- Eclipse KUKSA Databroker: in-vehicle VSS server architecture, Apache-2.0.
- COVESA Vehicle Signal Specification: vehicle signal taxonomy, MPL-2.0.

AegisDrive currently uses an in-process `AegisVehicleSignalBus` with VSS-style
paths and HTTP APIs. It is intentionally shaped so it can later be replaced by
KUKSA Databroker or a KUKSA client bridge without changing cockpit or gateway
contracts.
