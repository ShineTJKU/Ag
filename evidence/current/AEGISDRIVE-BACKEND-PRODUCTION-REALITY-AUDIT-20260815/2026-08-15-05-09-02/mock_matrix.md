# MOCK DEPENDENCY MATRIX (§21)
Per-capability test-level reality. Do NOT merge levels into one PASS.
PASS=verified this round | NOT_RUN=not executed | N/A=not applicable | BROKEN=verified failing | SIM=simulated by design (honest label)

| CAPABILITY | UNIT MOCK | INTEGRATION REAL DB | REAL PROCESS | REAL EXTERNAL | RESTART | FAILURE INJECTION | FINAL ACCEPTANCE |
|---|---|---|---|---|---|---|---|
| Vehicle register | PASS | PASS (integration) | NOT_RUN (api down) | N/A | PASS (MySQL) | PASS (conflict 409 tests) | NOT_THIS_ROUND |
| CPDL list/detail/activity | PASS | PASS (E23 RealDB) | NOT_RUN | N/A | PASS | PASS (404 NOT_FOUND test) | NOT_THIS_ROUND |
| Gateway enroll+binding | PASS | PASS (integration) | NOT_RUN | SIM/FAIL (outbox→Besu no code) | PASS | PASS (PoP failure tests) | NOT_THIS_ROUND |
| DK P0-3 authz create/revoke | PASS | PASS (soft-delete tests) | NOT_RUN | N/A (gate blocks) | PASS | PASS | NOT_THIS_ROUND |
| DK ops request/decision/grant | PASS | PASS (opthread06) | NOT_RUN | N/A | PASS | PASS | NOT_THIS_ROUND |
| DK status | PASS | **BROKEN live** (1054) | NOT_RUN | N/A | — | — | **BROKEN** |
| DK offline lease issue | PASS (BLOCK legs) | PARTIAL (no SUCCESS test) | NOT_RUN | KERI checkpoint: **FAIL/NOT_RUN** (0 rows) | PASS | PASS (DENY legs) | NOT_THIS_ROUND |
| DK offline reconcile | PASS | PASS (RECONCILED+evidence integration) | NOT_RUN | KERI checkpoint FAIL | PASS | PASS (INVALID/rollback) | NOT_THIS_ROUND |
| OTA upload | PASS | PASS (unit) | NOT_RUN | MinIO: **NOT_RUN** (empty bucket) | — | PASS | NOT_THIS_ROUND |
| OTA manifest/chunk/key-grant | PASS | PASS (keygrant wiring) | NOT_RUN | MinIO empty → 404 today | — | PASS | NOT_THIS_ROUND |
| OTA campaigns/actions | PASS | PASS (unit) | NOT_RUN | N/A | PASS | PARTIAL (dual vocab F-04 untested) | NOT_THIS_ROUND |
| OTA permit/pre-state | PASS | PASS (deny legs) | NOT_RUN | KERI checkpoint: **FAIL** (0 rows) | — | PASS (CHECKPOINT_INVALID) | NOT_THIS_ROUND |
| OTA install result | PASS | PASS (execution-result ingress) | NOT_RUN | ECU: **SIM** (by design) | — | PARTIAL (F-09 nil-evidence) | NOT_THIS_ROUND |
| V2X ingest/support | PASS | PASS | NOT_RUN (worker never run now) | Redis: **DOWN** | PARTIAL (in-memory pool F-05) | PASS (gates fail-closed) | NOT_THIS_ROUND |
| V2X decision/reputation | PASS | PASS (opthread06) | NOT_RUN | V2X_CONFIRM gate; location: **SIM** (F-09) | PASS | PASS | NOT_THIS_ROUND |
| Evidence PostEvent | PASS | PASS (hash-chain tests) | NOT_RUN | N/A | PASS | PARTIAL (side-effect 409 EV-08) | NOT_THIS_ROUND |
| Evidence batch/merkle | PASS | PASS (unit) | NOT_RUN (worker Exited) | N/A | — | PASS | NOT_THIS_ROUND |
| Evidence anchor | PASS | PASS (unit) | SIM (historical only) | Besu: **FAIL** (no contract code) | — | — | **BROKEN** |
| Settlement | PASS | PASS (unit) | **NEVER DEPLOYED** | Besu: **FAIL** (fail-closed BLOCK) | — | PASS (fail-closed) | **BROKEN/NOT_RUN** |
| Governance authorize | PASS | PASS (govauth09: persisted+restart+receipt-gated) | NOT_RUN | Besu grant tx: **FAIL** (no code on live chain) | PASS | PASS | NOT_THIS_ROUND |
| Governance reads | PASS | PASS | NOT_RUN | N/A | PASS | PASS | NOT_THIS_ROUND |
| Operations ledger | PASS | PASS | NOT_RUN | settlement worker down | PASS | PASS (404) | NOT_THIS_ROUND |
| Audit writer/unified | PASS | PASS | NOT_RUN | N/A | PASS | PARTIAL (actor defaults) | NOT_THIS_ROUND |
| Auth login/JWT/RBAC | PASS | PASS (RBAC live seed) | NOT_RUN | N/A | PARTIAL (JWT revocation in-memory) | PASS (401/403 tests) | NOT_THIS_ROUND |
| KERI control relay | PASS | PASS (keri02 5/5) | PASS (verifier live) | PASS (real verifier) | — | PASS (503 fail-closed) | NOT_THIS_ROUND |

LEGEND NOTES: SIM = honest simulated-by-design (execution/location), NOT fake. FAIL = dependency verified absent/broken this round.
