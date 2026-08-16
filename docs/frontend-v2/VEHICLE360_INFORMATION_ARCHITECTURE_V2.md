# Vehicle360 Information Architecture V2

## Header

The header exposes the canonical vehicle ID, available identity/model facts,
registration, binding/gateway, availability, effective authority, region or
location availability, and freshness before the operator opens a tab.

## Sections

1. **Overview** — identity, binding, runtime availability, authority, active
   operations, security attention boundary, evidence count, and recent activity.
2. **Identity & Key** — CPDL identity projection, control status, sequence,
   event digest, and the explicit distinction between KERI/control validity
   and business authority.
3. **Authorization / Digital Key** — governance grant counts where exposed;
   Digital Key detail is `NOT_AVAILABLE` until a vehicle-scoped contract exists.
4. **OTA** — unavailable data with the `SIMULATED` execution-provider badge;
   no campaign/version is invented.
5. **V2X** — unavailable data with the `SIMULATED` location-provider badge;
   no physical position is shown.
6. **Reputation** — `NOT_AVAILABLE` unless an accepted reputation field exists;
   no weighted score.
7. **Evidence** — authoritative evidence count and link boundary; no evidence
   row or anchored state is fabricated from a hash or count.
8. **Activity** — operation_id-based activity from CPDL, preserving domain,
   status, timestamp, and evidence count.

## State treatment

Every section can be `CURRENT`, `STALE`, `UNKNOWN`, `UNAVAILABLE`,
`PERMISSION_DENIED`, `NOT_FOUND`, or `ERROR`. These are visible states, not
silent empty-success fallbacks.

## Navigation

Tabs are keyboard-operable. The active tab is reflected in `?tab=` for stable
refresh/direct links. Vehicle ID remains in the route and is never replaced by
an array index or display label.
