# Patches / Subset Selection

## Selection criteria

Signals were selected from the COVESA VSS taxonomy based on the following
criteria:

1. **AegisDrive relevance** — the signal is consumed or produced by at
   least one AegisDrive component (Gateway, Simulator, or Dashboard).

2. **Security focus** — signals in `Vehicle.Security.*` are used to
   demonstrate blockchain-anchored identity, binding, authorization, and
   decision logging.

3. **OTA lifecycle** — signals in `Vehicle.OTA.*` model the A/B partition
   OTA update flow with gateway-mediated install authorization.

4. **Minimal viable vehicle** — basic vehicle state signals (speed,
   steering, brake, gear, battery, doors) enable a realistic dashboard
   demonstration.

## Adaptation notes

- Signal names and hierarchy follow upstream COVESA VSS conventions
  exactly.
- Type constraints (float, boolean, string), unit annotations, min/max
  ranges, and `allowed` enum values are consistent with upstream
  definitions where applicable.
- No upstream `.vspec` source files were copied directly. Signal
  definitions were transcribed into simplified YAML and JSON formats
  suitable for lightweight in-process use.

## Future work

When KUKSA Databroker is integrated as the runtime, the native `.vspec`
files from the upstream COVESA repo should be used directly. This subset
serves as a bridge during the interim development phase.
