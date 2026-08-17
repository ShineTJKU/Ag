# Vehicle Truth Model V2

## Independent facts

| Fact | Meaning | Safe positive condition | Missing value |
|---|---|---|---|
| `VehicleRegistrationState` | vehicle exists in the authoritative vehicle registry | CPDL vehicle record exists → `REGISTERED` | `UNKNOWN` |
| `GatewayBindingState` | vehicle has a supported gateway binding | binding status `BOUND`/`ACTIVE` and gateway_id present → `BOUND` | `UNKNOWN` |
| `VehicleAvailability` | runtime vehicle availability | only an accepted runtime availability field | `UNKNOWN` |
| `EffectiveAuthorityStatus` | business authorization decision | only canonical authorization field | `UNKNOWN` |

The implementation must never convert the following into one another:

```text
REGISTERED → BOUND       forbidden
BOUND → AVAILABLE        forbidden
AVAILABLE → AUTHORIZED   forbidden
KERI_VALID → AUTHORIZED  forbidden
```

## Provenance versus authority

The CPDL `authority` field describes the source/provenance of a block. It is
not an authorization decision. `AUTHORITATIVE` on the vehicle registry or
binding block can support the fact that the record exists, but it cannot set
Effective Authority to `ALLOW`.

## Evidence anchor discipline

`tx_hash` is a transaction reference. Only an authoritative evidence contract
with anchor state may display `ANCHORED`. Vehicle360 currently has no linked
evidence-record block, so the UI keeps anchor state `NOT_AVAILABLE`.

## Simulation discipline

OTA execution and V2X location remain provider boundaries. The UI labels them
`SIMULATED` and does not turn simulation into production vehicle position,
execution result, or authority.
