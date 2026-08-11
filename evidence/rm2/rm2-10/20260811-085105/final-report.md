# RM2-10 Bounded Cross-Domain Propagation -- FINAL REPORT

BASE_COMMIT = 1c70e6677c602eeff8e718e06db16e56d4c8ce2b (HEAD, includes the RM2-10 card commit 1c70e66)

## Verdict
RM2-10 SCOPE = DEFAULT MATRIX (decision L) -- risk_propagation_rules + Propagation Engine (generates-ONLY)
IMPLEMENTATION = PASS (VALIDATED, integration-tested on real MySQL)
BOUNDED CROSS-DOMAIN PROPAGATION = PRODUCTION (default matrix, explicitly bounded per RM2_P2_SEQUENCING s7)
NEXT DEVELOPMENT AUTHORIZATION = NONE (this card does not open the next card; RM2-11 / RM2-FINAL
  remain blocked by their own gates)

## Scope delivered
- up93: risk_propagation_rules table + seeded default matrix (Gateway fork -> OTA/DK/V2X FREEZE;
  DK compromise -> DK only; V2X malicious -> V2X LOWER_TRUST only).
- internal/propagation: bounded Propagation Engine. LoadRules + Expand define blast radius;
  Propagate GENERATES + persists a TransitionRequirement per rule and delegates FREEZE / LOWER_TRUST
  to the existing 06B transition executor. The engine performs NO direct UPDATE to authoritative
  OTA/DK/V2X state (RTM R702 / RM2-D2 s75).
- Idempotency: repeat event -> ALREADY_APPLIED via uq_transition_requirement_idem.

## Acceptance evidence (all real, reproducible)
- migration.txt: up93 claimed in reserved 90..99 (next-free <=93), registry registered, real-DB PASS, max version 93.
- db.txt: rules + generated requirements + authoritative FROZEN epochs on aegisdrive_rm2_test.
- blast-radius.txt: 3-line matrix per-domain real-DB evidence.
- no-direct-update.txt: grep engine.go = 0 direct authoritative writes; locked by unit test.
- idempotency.txt: repeat event = ALREADY_APPLIED, count stays 1.
- e2e.txt: tools/e2e_propagation_test.py PASS=7 FAIL=0.
- regression.txt: tools/e2e_no_vehicle_test.py PASS=19 FAIL=0.

## Files in RM2-10 scope
apps/cloud-api-go/internal/infrastructure/migrations/up93.go (new)
apps/cloud-api-go/internal/infrastructure/migrations/up93_integration_test.go (new)
apps/cloud-api-go/internal/infrastructure/migrations/migrations.go (Version 93 entry)
apps/cloud-workers-go/internal/propagation/rule.go (new)
apps/cloud-workers-go/internal/propagation/engine.go (new)
apps/cloud-workers-go/internal/propagation/rule_test.go (new, unit)
apps/cloud-workers-go/internal/propagation/engine_integration_test.go (new, //go:build integration)
tools/e2e_propagation_test.py (new, acceptance driver)
evidence/rm2/rm2-10/20260811-085105/ (this evidence)

## Constraints honoured
- Bounded propagation, NOT a universal reputation score.
- Engine only GENERATES TransitionRequirements; actual transition delegated to 06B executor.
- No direct UPDATE of OTA/DK/V2X authoritative state by the engine.
- Reserved migration 60-62 untouched; migration 93 claimed within 90..99.
- No OTA/DK/V2X business implementation modified (07/08/09 out of scope respected).
- No existing e2e script parameters changed (new file only).