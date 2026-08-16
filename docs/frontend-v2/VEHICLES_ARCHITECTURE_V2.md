# Vehicles Architecture V2

## Product boundary

Vehicles is the first vehicle-centric Console V2 domain. `/vehicles` answers
which registered records are visible in the bounded CPDL page and which
canonical facts are known. `/vehicles/:vehicleId` is the authoritative entry
point for the vehicle workspace.

The page is deliberately not a health dashboard. It separates:

```text
registration → gateway binding → runtime availability → effective authority
```

Each domain block also carries provenance and freshness. A record can be
registered while binding, availability, authority, location, or domain data is
unknown.

## Runtime flow

```text
V2ApiClient
  ↓ /console/* (CPDL root namespace)
typed CPDL DTO parser
  ↓
semantic vehicle normalizer
  ↓
FleetVehicleViewModel / Vehicle360ViewModel
  ↓
VehiclesPage / Vehicle360Page
```

Pages and vehicle components do not call `fetch()` and do not infer canonical
state from raw backend strings.

## `/vehicles` composition

- KPI strip: only metrics derivable from the current bounded page and explicit
  backend facts; no trend percentages.
- left rail: current-page search plus supported state filters and a truth
  note explaining the bounded scope;
- center: flat geography reusing M1 country data, with aggregate-only markers
  when a future contract supplies region data and no individual fake points;
- table: compact rows for vehicle_id, registration, binding, availability,
  authority, gateway, operation/evidence counts, and freshness;
- right rail: selected vehicle summary with canonical state groups and a
  Vehicle360 route link.

When CPDL has no location fields, the map remains a useful geographic context
surface but renders no vehicle points and says `LOCATION = NOT_AVAILABLE`.

## `/vehicles/:vehicleId` composition

Vehicle360 has a strong identity header, canonical state strip, tab navigation,
and a two-column workspace. The tabs are real local state and URL-addressable
through the `tab` query parameter. Detail and activity requests are cancelled
when the route changes or the component unmounts.

Unavailable domain areas remain visible as bounded truth states:

- OTA: `NOT_AVAILABLE`, with `SIMULATED` execution boundary visible;
- V2X: `NOT_AVAILABLE`, with `SIMULATED` location boundary visible;
- Reputation: `NOT_AVAILABLE`, no score;
- Evidence: authoritative count only until a linked-record contract exists;
- Activity: CPDL operation_id mainline, never a merged untyped event stream.

## Cross-page IDs

`vehicle_id` links to Vehicle360. `operation_id`, `evidence_id`,
`incident_id`, and `gateway_id` are preserved in view models when a future
contract exposes them. Until Tasks, Evidence, and Security routes exist,
unsupported deep links are disabled or use the existing base page rather than
creating broken routes.

## M1 reuse

M2 imports `countries` and M1 geography utilities only. It does not instantiate
another Three.js globe and does not edit Overview. Any map marker must be
backed by exact coordinates or a real region aggregate from the API.
