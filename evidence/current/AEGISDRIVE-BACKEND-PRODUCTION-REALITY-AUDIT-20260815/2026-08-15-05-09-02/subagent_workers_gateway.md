# SUBAGENT: CLOUD WORKERS + GATEWAY AUDIT (a9f114bf)

KEY FINDINGS:
- WG-01 CRITICAL: settlement-feedback-worker (shared OTA/DK/V2X governance terminal) fully wired + fail-closed but NEVER deployed (no container ever); settlement_record/settlement_outbox 0 rows → operations cannot reach SETTLED/COMPLETED via D2 path
- WG-02 HIGH: live stack runs NO workers, NO Redis; ANCHOR_PROVIDER=besu-real in qbft-final.yml but cloud-api EXITED 45h → nothing batches/anchors/settles now
- WG-03 HIGH: command-worker self-declared PLANNED (worker.go:8-19), simulated delivery (DB-only DELIVERED, :420-443), no producer route, compose profile 'planned-command' off
- WG-04 HIGH: v2x-worker production composition root uses NewSyntheticProvider location (SIMULATED, honest label)
- WG-05 MAJOR: gateway-v2 execution executors all SIMULATED (INSTALLED/UNLOCK/V2X_CONFIRMED with attestor 'simulated-ecu'); reports state=EXECUTED to cloud HTTP 200
- WG-06 MAJOR: no reproducible e2e proof now — anchor-worker historical logs prove real txs + ANCHORED receipts 45h ago on PREVIOUS chain (reset; receipts null now); DB empty
- WG-07 MAJOR: 6 of 10 workers never deployed (ota, digital-key, telemetry, command, settlement-feedback, projection) — no container ever
- WG-08 MAJOR: dead packages statemachine/trustevent/soc/resilience/retention/propagation — zero non-test callers (IMPLEMENTED_NOT_WIRED)
- WG-09 MINOR: evidence/raw.go:161-168 legacy ValidateSignature stub (PARTIAL, accepts unsigned; not on prod path — prod uses ValidateSignatureWithGateway)
- WG-10 MINOR/INFO: keri_control_outbox rows written by EXTERNAL writer (kb05-e3-worker); stage propose FAILED after 40 attempts (tx reverted, receipt 0x0); endorse/finalize/ack PENDING; NO code in this repo references keri_control_outbox → UPSTREAM_KERI_DEPENDENCY: KERI control→chain path broken at chain/outbox level, unattributable from this checkout
- WG-11 INFO: Redis down (Exited 45h) → stream consumers BLOCKED_BY_EXTERNAL if started
- WG-12 INFO: gateway-v2 journal = local SQLite; cloud↔gateway consistency depends on optional/fail-open execution-result reporter

CAPABILITY CLASSIFICATIONS:
- evidence-ingest-worker: PRODUCTION_WIRED (real ECDSA vs gateway_identities, Redis consumer; ran 45h ago)
- evidence-worker: PRODUCTION_WIRED (FOR UPDATE SKIP LOCKED claim, real RFC-6962 Merkle roots, BATCHED state)
- anchor-worker: PRODUCTION_VERIFIED (historical) — real signed txs + receipts + ANCHORED on prior chain (blocks 0x26c16..); current chain reset → not reproducible now
- settlement-feedback-worker: PRODUCTION_WIRED (never run)
- ota-worker: PRODUCTION_WIRED (never run; accept recheck gates)
- digital-key-worker: PRODUCTION_WIRED (never run)
- telemetry-worker: PRODUCTION_WIRED (never run)
- command-worker: PLANNED (simulated delivery)
- v2x-worker: PRODUCTION_WIRED (ran 45h ago; location leg MOCK_ONLY-synthetic)
- projection-worker: PRODUCTION_WIRED (never run; GovernanceMaterializer DELETE+rebuild governance_subject_projection — EXISTS in code, contradicting vehicle-subagent F15)
- keri-verifier-go: PRODUCTION_VERIFIED (live, idle; INVALID_AID correct)
- gateway-v2: PRODUCTION_WIRED (ran 2d ago; execution plane MOCK_ONLY-simulated; SQLite journal)

NOTE: projection-worker EXISTS (cmd/projection-worker/main.go wired) — vehicle subagent's "absent from checkout" claim in F15 was WRONG; correct status: exists, never run, table 0 rows.
