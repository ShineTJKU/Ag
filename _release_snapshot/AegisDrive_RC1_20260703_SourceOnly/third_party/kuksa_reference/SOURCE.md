# Source

- Eclipse KUKSA Databroker: https://github.com/eclipse-kuksa/kuksa-databroker
- COVESA Vehicle Signal Specification: https://github.com/COVESA/vehicle_signal_specification
- VSS root example: https://github.com/COVESA/vehicle_signal_specification/blob/master/spec/VehicleSignalSpecification.vspec

Use in AegisDrive:

- VSS-style signal paths are implemented in `apps/vehicle-simulator/src/signal_bus.py`.
- Runtime state is exposed via `GET /simulator/state`.
- Signal writes are local simulator writes only and do not write Cloud, MySQL, or Besu.
