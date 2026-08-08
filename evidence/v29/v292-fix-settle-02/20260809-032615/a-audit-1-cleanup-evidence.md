# A-AUDIT-1 cleanup evidence (FIX-V292-SETTLE-02)
> date 2026-08-09, production MySQL aegisdrive (aegisdrive-mysql), HEAD f79f617

## Scope
3 OTA operations (all COMPLETED 2026-08-08 18:10): 89acaaa3..., 2b2fe606..., 1b35390a...
had fabricated anchor/settlement projections that the audit (A-AUDIT-1) flagged as GAP-1 residual:
- audit_reconstruction_bundle (3 rows): anchor_tx_hash=9dac3120/8c40cd1c/95a53f2b (not on any chain),
  anchor_block_number=1234567 (synthetic fixture), settlement_result=SETTLED_TRUSTED/SETTLED_UNTRUSTED (fabricated)
- evidence_anchors (9 rows, 3 evidence_ids x 3 projection timestamps): tx_hash=9dac3120/8c40cd1c/95a53f2b,
  block_number=500, chain_mode=archived-besu, chain_id=besu-gb44495, anchor_status=PENDING

## Cleanup performed (same-row UPDATE, backup first)
1. BACKUP to evidence/v29/v292-fix-settle-02/<ts>/pre-cleanup-backup/:
   - audit_reconstruction_bundle_fake_anchor_backup.sql (3 INSERT rows)
   - evidence_anchors_fake_anchor_backup.sql (9 INSERT rows)
2. UPDATE audit_reconstruction_bundle SET anchor_tx_hash='', anchor_block_number=0, anchor_block_hash='',
   on_chain_root='', settlement_id='', settlement_result='', transition_requirement_root='', trust_event_root='', chain_tx_hash=''
   WHERE operation_id IN (the 3)
   -> removes fabricated SETTLED claim + 500-vs-1234567 contradiction; keeps operation ledger row
3. UPDATE evidence_anchors SET tx_hash=NULL, block_number=NULL, block_hash=NULL,
   failure_reason='FAKE_ANCHOR_CLEANED: tx not on any live chain (8545/8555), anchor never genuine; original in pre-cleanup-backup'
   WHERE tx_hash IN (the 3 fake)

## Verified final DB state (read-only SELECT)
arb_total=3 arb_fake_tx=0 arb_settled=0 arb_block1234567=0 eva_fake=0 settlement_record=0
- No fake tx 9dac3120/8c40cd1c/95a53f2b in audit_reconstruction_bundle or evidence_anchors
- No SETTLED_* settlement_result, no anchor_block_number=1234567 anywhere in audit_reconstruction_bundle
- Live eth_getTransactionByHash(0x9dac3120...) on 8545 AND 8555 => null (fake tx confirmed absent)
- settlement_record remains 0 rows (clean)

## Rationale
These 3 operations were real COMPLETED OTA operations, but their 'settlement' was a fabricated projection:
the anchor tx went to an EOA/no-code address (no registerBatch executed), so they were never genuinely
settled. Resetting the fabricated anchor/settlement fields to their NOT-generated defaults makes the
projection truthful (NOT settled, no false SETTLED, no block contradiction). Evidence rows preserved in backup.
