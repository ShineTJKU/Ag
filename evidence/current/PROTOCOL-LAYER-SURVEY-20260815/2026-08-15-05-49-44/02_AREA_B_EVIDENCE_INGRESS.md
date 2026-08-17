# AREA B — Evidence Ingress / Single-Writer

HEAD 5e55621f | read-only | 2026-08-15

## 1. Every evidence_events writer (production-relevant), file:line

| # | Writer | file:line | seq | payload_hash | prev_hash | event_hash | Failure behavior |
|---|---|---|---|---|---|---|---|
| 1 | evidencesvc.PostEvent (HTTP PostEvidenceEvent + DK/V2X adapters) | evidencesvc/service.go:113 | server: MAX(seq)+1 global (service.go:84-99); event.Seq ignored | server: canonical JSON sha256 (computePayloadHash) | server: last row's current_hash or '-' | server: 7-field protocol / 6-field legacy (service.go:108-127) | insert error -> 500; evidence is part of the op for DK ops (fail-closed) |
| 2 | ingest worker (evidence-ingest) | evidence/raw.go:376 (InsertNormalizedEventWithDedup); normalization raw.go:66-147 | sender-supplied (raw.SequenceNumber, line 142) | sender-supplied verbatim (raw.go:74-80; computed only if empty) | sender-supplied verbatim (raw.go:71-77) | sender-supplied verbatim (raw.go:86-94; computed only if empty) | signature verified over sender-committed values; NO server recompute/validation; dedup via uniq_evidence_vehicle_event_hash (vehicle_id,current_hash) + ON DUPLICATE KEY |
| 3 | reputationsvc (production, wired to DK+V2X ops) | reputationsvc/service.go:313 (raw INSERT IGNORE) | 0 | EMPTY '' | NULL | NULL (column untouched) | inside reputation tx; error non-fatal (comment: best-effort); row is NOT hash-chained and NOT merkle-eligible (V2X-F06) |
| 4 | digitalkeyopssvc legacy fallback | digitalkeyopssvc/service.go:932-949 | 0 | '' | NULL | NULL | TEST_ONLY: production path uses PostDKEvidence adapter -> PostEvent (fail-closed, service.go:916-933) |
| 5 | v2xopssvc legacy fallback | v2xopssvc/service.go:612-627 | 0 | '' | NULL | NULL | TEST_ONLY: production path uses PostV2XEvidence adapter; but callers use _,_ = s.writeEvidence (IngestCandidate/AddSupport) and guarded-write in EvaluateCandidate (service.go:157,243,293) -> errors swallowed (V2X-F07) |
| 6 | digital-key-worker | digitalkey/worker.go:805-843 (+856) | 0 | - | NULL | sha256(payload JSON) | error -> op fails |
| 7 | v2x-worker | v2x/worker.go:863-900 | 0 | - | NULL | sha256(message) (computeMessageHash) | in caller tx; error -> tx fails |
| 8 | v2x root_governance | v2x/root_governance.go:207-226 | 0 | - | NULL | evID (non-hex string) | error -> tx rollback |
| 9 | telemetry-worker | telemetry/worker.go:606-643 | tm.Seq | - | NULL | sha256(rawPayload + '|' + evidenceID) | error -> op fails |
| 10 | command-worker | command/worker.go:548-585 | 0 | - | NULL | sha256(payload + '|' + evidenceID) | error -> op fails |
| 11 | ota e2e store | ota/e2e_store.go:71 | - | - | - | - | test/e2e path only |
| 12 | test inserts | anchor/worker_integration_test.go:240; settlement/worker_*_test.go; operationssvc/service_integration_test.go:150,295 | - | - | - | - | test-only |

Plus batch/status writers (not event rows but part of the pipeline): evidence-worker ClaimBatch (evidence/worker.go:170-372) sets BATCHED + merkle fields (skips events whose event_hash is not 64-hex, worker.go:111-127); anchor-worker and the manual BatchAnchor/RecoverPending handlers promote anchor_status (see Area A).

## 2. Is there an existing formal single-writer rule in ANY contract?

**NONE.** Verified by grep over docs/ for single-writer/唯一写入/单一写入 terms: the only hit is docs/audit/authorization_lifecycle_audit.md:284 about v2x_reputation.identity_status (唯一写入点是 migration 默认值), unrelated to evidence_events. No contract (protocols/, architecture/, security/) defines:
- who may write evidence_events,
- which writer owns sequence assignment,
- which hash basis is canonical for rows in the table,
- whether callers may supply payload_hash/prev_hash/event_hash/seq.

The de-facto single writer is evidencesvc.PostEvent (in-process evidenceWriteMu mutex, service.go:23,55-58) — an implementation detail, not a contract. The table is shared by at least 11 writer code paths with incompatible conventions (rows 1-11 above).

## 3. Who assigns sequence/payload_hash/prev_hash/event_hash — can callers supply values?

- HTTP PostEvent (handler evidence.go PostEvidenceEvent + service): server assigns ALL of evidence_id/seq/prev_hash/payload_hash/event_hash; body identity is stamped from middleware-verified gateway context (evidence.go:33-53, P0-1). Caller-supplied hash/seq values are ignored.
- Ingest worker (raw.go): the gateway/vehicle sender supplies seq, prev_event_hash, event_hash, payload_hash in the signed RawEvidence; the worker stores them verbatim (only computes when absent) — the ingest worker trusts sender hashes/seq. The signature binds these values (ValidateSignatureWithGateway signs a base containing payload_hash + sequence_number), but the cloud never recomputes or cross-validates them against the protocol formula or against DB state.
- Worker inserts (6-10): the worker computes an ad-hoc hash (sha256 of payload/message) and writes seq=0/prev=NULL — no caller involvement, no protocol formula.
- reputationsvc: writes no hash at all (payload_hash='').

Consequences of the multi-writer state:
- evidencesvc.VerifyChain (service.go:169-241) recomputes only the 7-field/6-field formulas and compares to stored current_hash. Ingest rows carry sender hashes over a different base (data column = full RawEvidence JSON, while payload_hash covered only raw.Payload) and worker rows use sha256-of-payload — these rows fail VerifyChain, i.e. the verification function can only verify rows produced by writer #1.
- Merkle ordering (evidence_integrity_contract S2.1: SequenceNumber ASC) mixes two seq universes: PostEvent global seq vs ingest per-vehicle sender seq.
- reputation rows (empty payload_hash, NULL event_hash) are skipped by the evidence worker's 64-hex filter -> never batched/anchored (V2X-F06 confirmed at evidence/worker.go:111-127).
- root_governance rows use a non-hex event_hash -> also skipped.

## 4. Classification

- **PRIMARY: CONTRACT_MISSING** — there is no writer-ownership / single-writer / hash-authority contract for evidence_events; nothing states which writer may assign seq/payload_hash/prev_hash/event_hash or that senders may supply them.
- **CONTRACT_CONFLICT / SEMANTIC_DRIFT (secondary)** — at least four incompatible definitions of event_hash/seq coexist in one table (protocol 7-field, sender-verbatim, worker ad-hoc sha256, empty). This is the evidence-side of EV-03 (three evidence writers; hash chains computed on different bases; chain continuity rests on sender truthfulness).
- evidence_integrity_contract.md S2.1.1's strict 64-hex requirement is *enforced* by the evidence worker as a SKIP (not a fail) — events that cannot be batched are silently parked in UPLOADED forever; the contract defines the leaf rule but not the handling of non-compliant rows (minor CONTRACT_AMBIGUOUS).

## 5. Area B conclusion
EXISTING CONTRACT = evidence_integrity_contract.md (merkle-only; verification-time) — does NOT cover ingress ownership
COVERAGE = NONE (no single-writer rule anywhere; hash authority undefined; 11 writer paths)
NEEDS_NEW_PROTOCOL? = YES — an evidence-ingress protocol: (1) single writer / writer-ownership (who may INSERT), (2) server-authoritative hash/seq assignment (recompute always, never trust sender hashes), (3) canonical hash-base per event family, (4) handling of non-merkle-eligible rows (fail vs quarantine vs skip).
NEEDS_REVISION? = YES — evidence_integrity_contract.md S2.1/2.2 must state the writer rule and the payload_hash/event_hash/seq authority; alternatively consolidate all writers onto evidencesvc.PostEvent.
