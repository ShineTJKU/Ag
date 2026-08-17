# SUBAGENT: EVIDENCE + SETTLEMENT + CHAIN AUDIT (0515cda0)

COORDINATOR VERIFIED: eth_getCode on live Besu = 0x for ALL manifest/compiled registry addresses (GatewayEvidenceAnchorRegistry, EntityIdentityRegistry, EventAuditLog, DigitalKeyRegistry, OtaAccessGrantRegistry, V2XTrustRegistry all 0 bytes); manifest deploy tx 0x60a78d... NOT FOUND; block 58 has 0 txs. Only 0x0a379869ec5ae6af8377f55addd4496d1f555cd6 has code (23296 bytes; NOT in manifest — control-state contract).

KEY FINDINGS:
- EV-01 CRITICAL: NO registry contract code on live Besu; anchor-worker promotes ANCHORED on receipt.status==0x1 && block>0 with NO code-existence guard → would record fake ANCHORED (real tx hash + block, zero on-chain persistence). Chain reset/re-deployed without registry contracts; repo manifest stale (deployedAt 2026-08-14 txs absent)
- EV-02 CRITICAL: POST /evidence/anchor (evidence.go:276-282) sends anchor tx to ZERO ADDRESS (system.go:519 var toAddr [20]byte never assigned) — never invokes any registry
- EV-03 MAJOR: THREE write paths into evidence_events (HTTP PostEvent uuid+global-seq+prev-hash; ingest worker direct INSERT trusts sender hashes/seq deterministic EVID-<v>-<t>-<seq>; batch/anchor workers) — no single EvidenceWriter
- EV-04 MAJOR: GetEvidenceStatus hardcodes chain_connected:true (evidence_extra.go:63); Scan errors swallowed; pending count only PENDING misses UPLOADED/BATCHED; ListEvidenceBatches 200 [] on error; TamperCheck tampered=false on error
- EV-05 MAJOR: chain telemetry fabricated peer-N ids (chain.go:113-118, besu.go:121-126), GetChainContracts hardcoded version/deployed_at/chain_id, GetBesuMetricsSummary total_tx=totalBlocks, Besu permissioning POSTs no-op fake 'proposed'
- EV-06 MAJOR: anchor registerBatch uses placeholderHash (64 zeros) for gatewayIDHash/policyHash/gatewaySignatureHash (anchor/worker.go:418,448,451) — on-chain record lacks gateway identity binding
- EV-07: no runtime verification possible (api down, workers down, Redis down, DB/MinIO empty)
- EV-08 MINOR: PostEvidenceEvent persists before side-effects; orphan REQUESTED operations possible; audit errors swallowed
- EV-09 INFO: settlement is honest fail-closed half (no-code chain → BLOCKED never SETTLED; trigger up79 real)
- EV-10 INFO: merkle verify real off-chain; on-chain leg unwired in HTTP (ChainBatchViewer nil)
- EV-11: (b) no evidence_id without row from PostEvent paths; (c) direct INSERTs exist (ingest worker, admin BatchAnchor/RecoverPending); (d) failure-swallows returning success: EV-04 items; (e) anchors NOT outbox-driven (poll-based); only settlement is outbox-driven

HONEST PARTS: PostEvent real canonical hash chain; VerifyChain real recompute; receipts honest (PENDING_RECEIPT→ANCHORED only success+block>0); settlement fail-closed; control-state contract live (0x0a3798...).
