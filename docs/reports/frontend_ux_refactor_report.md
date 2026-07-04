# AegisDrive Console Web — Frontend UX Refactor Report (Phase 1 + Phase 2)

> Date: 2026-07-04
> Scope: Phase 1 (common components + Merkle types/API) + Phase 2 (Evidence page Merkle integration)
> Strict constraints: No mock data, no fake PASS, no backend changes, no 3D core changes, no navigation restructure.

---

## 1. New Components

| Component | Path | Purpose |
|-----------|------|---------|
| `HashText.vue` | `src/components/common/HashText.vue` | Short hash display (head/tail), hover full hash tooltip, click-to-copy. Reusable for tx_hash, block_hash, merkle_root, batch_root, evidence_id. |
| `ApiErrorBlock.vue` | `src/components/common/ApiErrorBlock.vue` | Displays code, message, request_id, HTTP status. Optional retry button. Replaces scattered error text fragments. |
| `ConfirmAction.vue` | `src/components/common/ConfirmAction.vue` | Dangerous action confirmation dialog. Props: title, description, confirmText, danger, loading. Used for V2X clear pool, revoke, delete operations in future phases. |
| `EvidenceIntegrityPanel.vue` | `src/components/common/EvidenceIntegrityPanel.vue` | Batch integrity display: batch_root, merkle_root, is_legacy_merkle, tx_hash, block_number. Legacy warning. TRUE MERKLE indicator. Verify Integrity button with full report display. |
| `ProofDrawer.vue` | `src/components/common/ProofDrawer.vue` | Right-side drawer for Merkle proof: leaf_hash, leaf_index, proof path (sibling_hash + is_left per node), merkle_root. Verify Proof button. Legacy batch error handling. |

---

## 2. Evidence Merkle API Integration

### 2.1 Backend Endpoints (all exist in `cloud-api-go/internal/http/router.go`)

| Method | Path | Frontend API Function | Status |
|--------|------|----------------------|--------|
| `POST` | `/api/v1/evidence/batches/{batchId}/verify-integrity` | `verifyBatchIntegrity(batchId)` | INTEGRATED |
| `GET` | `/api/v1/evidence/batches/{batchId}/events/{evidenceId}/merkle-proof` | `getMerkleProof(batchId, evidenceId)` | INTEGRATED |
| `POST` | `/api/v1/evidence/batches/{batchId}/events/{evidenceId}/verify-proof` | `verifyEventProof(batchId, evidenceId)` | INTEGRATED |

### 2.2 API Files Modified

- `src/api/evidence.ts`: Added `verifyBatchIntegrity`, `getMerkleProof`, `verifyEventProof`. Updated `RawEvidenceBatch` with `batch_root`, `is_legacy_merkle`. Updated `mapEvidenceBatch` to populate new fields.
- `src/services/evidence.service.ts`: Added passthrough wrappers for the 3 Merkle API functions.
- `src/types/api/evidence.ts`: Added interfaces `ProofNode`, `MerkleProofResponse`, `VerifyProofResponse`, `BatchIntegrityReport`. Updated `EvidenceBatch` with `batch_root`, `is_legacy_merkle` fields.

---

## 3. Evidence Page Changes

### 3.1 Files Modified

| File | Changes |
|------|---------|
| `src/views/evidence/EvidenceView.vue` | Added HashText/ProofDrawer/EvidenceIntegrityPanel imports. Added batch expansion state. Updated batch list to show batch_root/merkle_root with HashText, LEGACY/TRUE MERKLE badges, expandable integrity panel. Added "View Proof" button on event cards. Added ProofDrawer component. Added new CSS for batch-list header-badges, legacy-tag, merkle-tag, chevron, integrity section. |

### 3.2 Batch List Enhancements

- **batch_root**: Displayed for all batches using `HashText` (click-to-copy).
- **merkle_root**: Displayed only when `merkle_root !== batch_root` (true Merkle batches).
- **LEGACY badge**: Yellow tag shown when `is_legacy_merkle=true` or `merkle_root === batch_root` or `!merkle_root`.
- **TRUE MERKLE badge**: Green tag shown when `merkle_root` exists and differs from `batch_root`.
- **Batch expansion**: Click batch header to expand `EvidenceIntegrityPanel` with Verify Integrity button.
- **tx_hash**: Now uses `HashText` with click-to-copy instead of plain text truncation.

### 3.3 Event "View Proof" Button

- Added "View Proof" button in event expanded payload section.
- Button is disabled when batch_id cannot be determined (backend `EvidenceEvent` model does not include `batch_id`).
- When only one ANCHORED batch exists, auto-selects it. Multiple batches require manual batch selection.
- Opens `ProofDrawer` which calls real backend API.

---

## 4. Legacy Batch Display Rules

### Condition: `is_legacy_merkle=true` OR `merkle_root === batch_root` OR `!merkle_root`

- **Display**: Yellow `LEGACY_CONCAT_HASH` badge on batch item.
- **Integrity panel**: Yellow warning box with text:
  > "该批次为历史 concat-hash 审计批次，不提供 Merkle proof。batch_root 保留用于历史审计兼容，不代表真实 Merkle Tree root。"
- **Verify Integrity button**: Hidden (only shown for non-legacy batches).
- **Proof request**: If user attempts proof via event, backend returns `MERKLE_PROOF_NOT_FOUND` (404). Drawer displays "Legacy batch has no Merkle proof" yellow message, NOT a system error.

### Condition: `merkle_root` non-empty AND `merkle_root !== batch_root`

- **Display**: Green `TRUE MERKLE` badge on batch item.
- **Integrity panel**: "Verify Integrity" button available.
- **Proof request**: Full Merkle proof path displayed in drawer.

---

## 5. OnChainChecked Display Rules

- `OnChainChecked=true`: Green checkmark, value `true`.
- `OnChainChecked=false`: Neutral circle indicator, value `false`. Text "not checked" shown for OnChainRootMatch.
- **NEVER** displayed as PASS/green when `OnChainChecked=false`.
- OnChainRootMatch is only shown with a colored icon when `OnChainChecked=true`. When `OnChainChecked=false`, OnChainRootMatch shows neutral "not checked" text.

---

## 6. Not Done (Deferred to Phase 3+)

| Item | Reason |
|------|--------|
| Navigation restructure (8 groups) | Explicitly deferred per user instructions |
| statusMapper.ts deletion | Not deleted; only compatible wrapping. Full migration requires all consumers updated. |
| Dashboard full optimization | Deferred per user instructions |
| Besu validator identity mapping change | Deferred |
| Gateway API unification (fetch -> Axios) | Deferred; requires proxy verification |
| Digital Key API route migration | Deferred; requires backend router.go cross-verification |
| Full-site status color unification | Deferred; current phase only adds Merkle-specific colors |
| Large-scale SCSS refactor | Deferred |
| 3D page core changes | Forbidden per hard constraints |

---

## 7. Test & Build Results

| Command | Exit Code | Details |
|---------|-----------|---------|
| `npm run typecheck` | **0** | `vue-tsc --noEmit` passed. Zero type errors. |
| `npm run build` | **0** | Built in 15.29s. Pre-existing chunk size warning (DashboardView > 500KB). No new warnings. |
| `npm test -- --run` | **0** | 33/33 tests passed (statusMapper.spec.ts). |
| `eslint` (changed files only) | **0** | 0 errors, 3 warnings (optional prop defaults, pre-existing unused param). Pre-existing 1087 errors in unmodified files not regressed. |

---

## 8. What This Report Does NOT Claim

- Does NOT claim FULL PASS for any verification category.
- Does NOT claim Merkle on-chain verification PASS (unless backend returns `OnChainChecked=true`).
- Does NOT claim K8s verification.
- Does NOT claim capacity load test PASS.
- Does NOT claim all pages optimized.
- Does NOT claim navigation restructured.
- Does NOT claim Dashboard redesigned.
- Does NOT claim Digital Key or Gateway API unified.

---

## 9. Backend Source Verification

All 3 Merkle endpoints verified in:
- `apps/cloud-api-go/internal/http/router.go` — routes registered under evidence group
- `apps/cloud-api-go/internal/http/handlers/evidence_merkle.go` — handler implementations
- `apps/cloud-api-go/internal/application/evidencesvc/service.go` — service layer
- `apps/cloud-api-go/internal/domain/evidence/models.go` — domain models (ProofNode, etc.)

No frontend-facing endpoint was fabricated. All paths match backend route definitions exactly.
