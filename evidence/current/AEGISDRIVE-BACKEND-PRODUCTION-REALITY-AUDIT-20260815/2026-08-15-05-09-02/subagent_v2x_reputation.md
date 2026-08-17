# SUBAGENT: V2X + REPUTATION AUDIT (b90b1c2e)
All chains PRODUCTION_WIRED (runtime not verified; v2x-worker/cloud-api/redis down; all tables 0 rows).

KEY FINDINGS:
- FIND-01 MAJOR: MARK_RISK action = audit-only, NO risk_level UPDATE anywhere (v2x_ops.go:149-157) → PLACEHOLDER
- FIND-02 MINOR: legacy /v2x/candidates/clear = in-memory timestamp (not durable)
- FIND-03 MINOR: legacy /v2x/candidates derives candidates from evidence_events LIKE-match + inferred status
- FIND-04 MAJOR: ops-path decisions (EvaluateCandidate) never write trust_events, while /governance/trust-events is documented as canonical reputation-transition audit source → operator decision invisible to timeline
- FIND-05 MAJOR: worker CandidatePool in-memory (restart loses quorum); single-event path self-vouch supporterID=sourceID
- FIND-06 MAJOR: reputationsvc.ApplyReputationEvent raw INSERT evidence_events with EMPTY payload_hash (bypasses PostEvent; not merkle-eligible)
- FIND-07 MINOR: V2X evidence failures silently swallowed (best-effort, invisible)
- FIND-08 MAJOR: v2x_witness_evidence has NO production writer (only SIMULATED seeder/tests) → witness leg inert
- FIND-09 MAJOR: LocationIntegrityProvider = SyntheticProvider SIMULATED in production wiring (honest label)
- FIND-10 MAJOR: up72 V2X closed-loop tables (trust_views/checkpoints/comm_grants/observation/evidence_batches/event_claims/pseudonym) schema-only, no writer anywhere
- FIND-11 MINOR: trustevent package zero production consumers; RedactForAudit no-op
- FIND-12 HIGH: schema_migrations live max=104 vs working-tree migrations end at 102 (103/104 absent; 60-63 absent from source) → DB migrated from different revision; workers/redis/cloud-api Exited 255 45h ago

ANCHORED honesty: verified enforced (ANCHORED w/o tx → PENDING_RECEIPT; chain_checkpoint_status=NOT_CONFIGURED never fabricates).
Evidence write-back: decisions write REAL evidence_id from PostEvent via v2xEvidenceWriterAdapter.
RBAC: v2x:read/manage, governance:read/write, audit:read all present.
