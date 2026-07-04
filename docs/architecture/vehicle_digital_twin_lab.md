# Vehicle Digital Twin Lab

Vehicle Digital Twin is a simulation lab for vehicle state, OTA campaigns, and ECU slot behavior. It is not a security decision-maker.

## Boundaries

- Gateway is the only component allowed to make final OTA safety decisions.
- Vehicle Twin can request `verify-install`, stage slots after `ALLOW`, simulate boot, and emit evidence/report state.
- Cloud API cannot bypass Gateway to force an install.

## Implemented

- Vehicle registry with `VEHICLE_001`, `GATEWAY_001`, and fleet `test-fleet-a`
- ECU A/B slot simulator for `gateway-primary`, `adas-domain`, and `body-domain`
- OTA agent flow for campaign detection, manifest/chunk download, staging, activation, rollback, and reporting

## Honest Gaps

- Live Gateway HTTP availability depends on a running gateway process; otherwise Vehicle Twin reports `gateway_unavailable`
- Vehicle traffic/environment simulation remains minimal for this step
