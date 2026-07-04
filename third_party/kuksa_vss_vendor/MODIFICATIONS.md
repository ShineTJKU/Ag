# Modifications

## What was changed

Only a 25-signal subset of the full COVESA VSS taxonomy was imported.
The full specification contains hundreds of signals spanning ADAS, Cabin,
Chassis, Powertrain, Body, Driver, and Safety domains.

## Selected signals

The 25 signals were chosen for relevance to the AegisDrive security
demonstration:

- **Vehicle state** (Speed, SteeringWheel, BrakePedal) — basic driving state
- **Powertrain** (Transmission gear, battery SoC) — drivetrain status
- **Body/Cabin** (Door locks, door open status) — physical access control
- **OTA** (Versions, partitions, install status, rollback) — secure update
- **Security** (Gateway/Vehicle ID, binding, identity, authorization,
  decisions) — blockchain-anchored security policy enforcement

## Format

Signal definitions are provided in two machine-readable formats:

- `vss_subset/aegisdrive_vss_signals.yaml`
- `vss_subset/aegisdrive_vss_signals.json`

Both contain identical data with type constraints, units, allowed values,
and range limits where applicable.
