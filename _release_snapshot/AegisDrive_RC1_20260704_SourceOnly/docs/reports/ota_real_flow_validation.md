# OTA Real Flow Validation

## Validation Goal

Validate that the production OTA path remains intact after Console Web cleanup and protocol contract alignment.

## Required Flow

The validated OTA path is:

1. Cloud upload release package.
2. Cloud publish release.
3. Cloud create campaign with batch authorization scope.
4. Gateway fetch profile.
5. Gateway fetch manifest and chunks.
6. Gateway request key grant.
7. Cloud authorize request and return Gateway-wrapped release key.
8. Gateway unwrap key and decrypt package with AES-256-GCM.
9. Gateway verify plaintext hash / Merkle expectations.
10. Gateway submit package to Simulator / ECU install flow.
11. Gateway / Simulator emit install evidence.
12. Cloud records evidence and anchors receipts to Besu.

## Boundary Assertions

1. Cloud does not own Simulator rollback execution.
2. Console Web does not infer per-vehicle factual install state.
3. Formal UI does not expose `/api/v1/ota/tasks`, task retry, or task rollback as product operations.
4. Formal UI does not present `PLANNED`, `TARGET`, or `RESERVED` report cards.

## Acceptance Notes

After UI cleanup, acceptance requires:

1. Formal product pages show only real OTA operations and real API-backed state.
2. Dev / protocol / architecture material is isolated from formal navigation.
3. Existing OTA end-to-end runtime behavior is not regressed.
