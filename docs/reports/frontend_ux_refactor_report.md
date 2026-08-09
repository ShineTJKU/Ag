# AegisDrive Console Web — Frontend UX Refactor Report (Phase 1 + Phase 2)

> Date: 2026-07-04 (第二轮更新：batch_root 字段彻底删除)
> Scope: Phase 1 (common components + Merkle types/API) + Phase 2 (Evidence page Merkle integration)
> Strict constraints: No mock data, no fake PASS, no backend changes, no 3D core changes, no navigation restructure.
>
> **第二轮更新**：`batch_root` 兼容镜像字段已从前端 TypeScript 类型、API 映射、Vue 组件、CSS 中彻底删除。前端 Evidence Batch 完整性根只展示 `merkle_root`，不再展示 compatibility mirror / legacy concat-hash / OffChainLegacyOK / RecomputedBatchRoot。

---

## 1. New Components

| Component | Path | Purpose |
|-----------|------|---------|
| `HashText.vue` | `src/components/common/HashText.vue` | Short hash display (head/tail), hover full hash tooltip, click-to-copy. Reusable for tx_hash, block_hash, merkle_root, evidence_id. |
| `ApiErrorBlock.vue` | `src/components/common/ApiErrorBlock.vue` | Displays code, message, request_id, HTTP status. Optional retry button. Replaces scattered error text fragments. |
| `ConfirmAction.vue` | `src/components/common/ConfirmAction.vue` | Dangerous action confirmation dialog. Props: title, description, confirmText, danger, loading. Used for V2X clear pool, revoke, delete operations in future phases. |
| `EvidenceIntegrityPanel.vue` | `src/components/common/EvidenceIntegrityPanel.vue` | Batch integrity display: merkle_root (canonical — 唯一完整性根), tx_hash, block_number. Not-merkle-enabled warning. TRUE MERKLE indicator. Verify Integrity button with full report display. **batch_root compat mirror 展示已删除**。 |
| `ProofDrawer.vue` | `src/components/common/ProofDrawer.vue` | Right-side drawer for Merkle proof: leaf_hash, leaf_index, proof path (sibling_hash + is_left per node), merkle_root. Verify Proof button. Not-merkle-enabled (409 MERKLE_NOT_ENABLED) handling. |

---

## 2. Evidence Merkle API Integration

### 2.1 Backend Endpoints (all exist in `cloud-api-go/internal/http/router.go`)

| Method | Path | Frontend API Function | Status |
|--------|------|----------------------|--------|
| `POST` | `/api/v1/evidence/batches/{batchId}/verify-integrity` | `verifyBatchIntegrity(batchId)` | INTEGRATED |
| `GET` | `/api/v1/evidence/batches/{batchId}/events/{evidenceId}/merkle-proof` | `getMerkleProof(batchId, evidenceId)` | INTEGRATED |
| `POST` | `/api/v1/evidence/batches/{batchId}/events/{evidenceId}/verify-proof` | `verifyEventProof(batchId, evidenceId)` | INTEGRATED |

### 2.2 API Files Modified

- `src/api/evidence.ts`: Added `verifyBatchIntegrity`, `getMerkleProof`, `verifyEventProof`. `RawEvidenceBatch` **不再包含** `batch_root` / `is_legacy_merkle` 字段。`mapEvidenceBatch` 只映射 merkle_root / merkle_levels_json / event_count / status / tx_hash / block_number。
- `src/services/evidence.service.ts`: Added passthrough wrappers for the 3 Merkle API functions. 注释从 "重新计算 merkle_root 或 batch_root（legacy）" 改为 "重新计算 merkle_root"。
- `src/types/api/evidence.ts`: Added interfaces `ProofNode`, `MerkleProofResponse`, `VerifyProofResponse`, `BatchIntegrityReport`. `EvidenceBatch` **不再包含** `batch_root` / `is_legacy_merkle` 字段。`BatchIntegrityReport` **不再包含** `off_chain_legacy_ok` / `recomputed_batch_root` 字段。

---

## 3. Evidence Page Changes

### 3.1 Files Modified

| File | Changes |
|------|---------|
| `src/views/evidence/EvidenceView.vue` | Added HashText/ProofDrawer/EvidenceIntegrityPanel imports. Added batch expansion state. Updated batch list to show merkle_root with HashText, LEGACY/TRUE MERKLE badges, expandable integrity panel. Added "View Proof" button on event cards. Added ProofDrawer component. Added new CSS for batch-list header-badges, legacy-tag, merkle-tag, chevron, integrity section. **batch_root compat mirror 展示 div 已删除**。 |

### 3.2 Batch List Enhancements

- **merkle_root**: Displayed as canonical root for all batches using `HashText` (click-to-copy). Shown as the **唯一完整性根**.
- **batch_root**: **不再展示**。compat mirror 展示 div 已从 EvidenceView.vue 和 EvidenceIntegrityPanel.vue 删除。
- **NOT MERKLE-ENABLED badge**: Yellow tag shown when `!merkle_root`. Indicates the batch needs reset/rebatch.
- **TRUE MERKLE badge**: Green tag shown when `merkle_root` is non-empty.
- **Batch expansion**: Click batch header to expand `EvidenceIntegrityPanel` with Verify Integrity button.
- **tx_hash**: Now uses `HashText` with click-to-copy instead of plain text truncation.

### 3.3 Event "View Proof" Button

- Added "View Proof" button in event expanded payload section.
- Button is disabled when batch_id cannot be determined (backend `EvidenceEvent` model does not include `batch_id`).
- When only one ANCHORED batch exists, auto-selects it. Multiple batches require manual batch selection.
- Opens `ProofDrawer` which calls real backend API.

---

## 4. Not-Merkle-Enabled Batch Display Rules (batch_root 字段彻底删除)

> **策略变更（第二轮）**：`batch_root` 兼容镜像字段已从前端彻底删除。前端 `EvidenceBatch` 类型不再包含 `batch_root` / `is_legacy_merkle` 字段，`BatchIntegrityReport` 不再包含 `off_chain_legacy_ok` / `recomputed_batch_root` 字段。`merkle_root` 是前端展示的**唯一完整性根**。

### Condition: `!merkle_root`

- **Display**: Yellow `NOT MERKLE-ENABLED` badge on batch item.
- **Integrity panel**: Yellow warning box with text:
  > "Not Merkle-enabled; reset/rebatch required. merkle_root 缺失或该批次未启用 Merkle proof 能力，无法验证完整性。"
- **Verify Integrity button**: Hidden (only shown for merkle-enabled batches).
- **Proof request**: If user attempts proof via event, backend returns `MERKLE_NOT_ENABLED` (409). Drawer displays "batch is not merkle-enabled; reset/rebatch required" yellow message, NOT a system error.

### Condition: `merkle_root` non-empty (新批次)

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
| `npm run typecheck` | **0** | `vue-tsc --noEmit` passed. Zero type errors. **batch_root / is_legacy_merkle / off_chain_legacy_ok / recomputed_batch_root 类型已全部删除**。 |
| `npm run build` | **0** | 598 modules transformed. Pre-existing chunk size warning (DashboardView > 500KB). No new warnings. |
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

---

## 10. batch_root 字段彻底删除清单（第二轮迁移）

### 10.1 TypeScript 类型删除

| 文件 | 删除字段 |
|------|----------|
| `src/types/api/evidence.ts` | `EvidenceBatch.batch_root`, `EvidenceBatch.is_legacy_merkle`, `BatchIntegrityReport.off_chain_legacy_ok`, `BatchIntegrityReport.recomputed_batch_root` |
| `src/api/evidence.ts` | `RawEvidenceBatch.batch_root?`, `RawEvidenceBatch.is_legacy_merkle?`，`mapEvidenceBatch` 不再映射这些字段，移除 `rawLegacy` 变量 |

### 10.2 Vue 组件展示删除

| 文件 | 删除内容 |
|------|----------|
| `src/views/evidence/EvidenceView.vue` | batch_root compat mirror 展示 div（v-if="batch.batch_root && batch.batch_root === batch.merkle_root"）；`isBatchLegacy` 函数签名简化为 `(batch: { merkle_root: string })`，body 改为 `!batch.merkle_root`；CSS `&__row--compat-mirror` 和 `&__compat-hint` |
| `src/components/common/EvidenceIntegrityPanel.vue` | batch_root compat mirror 展示 div；`isLegacy` computed 从 `props.batch.is_legacy_merkle \|\| !props.batch.merkle_root` 改为 `!props.batch.merkle_root`；CSS `&__row--compat` 和 `&__compat-hint` |

### 10.3 服务层注释更新

| 文件 | 变更 |
|------|------|
| `src/services/evidence.service.ts` | 注释从 "重新计算 merkle_root 或 batch_root（legacy）" 改为 "重新计算 merkle_root" |

### 10.4 前端验证结果

- `npm run typecheck` exit 0 — 无类型错误（删除的字段不再被引用）
- `npm run build` exit 0 — 598 modules transformed
- `npm test -- --run` exit 0 — 33 tests passed
- 前端响应中不再出现 `batch_root` / `is_legacy_merkle` / `off_chain_legacy_ok` / `recomputed_batch_root`

### 10.5 后端响应一致性

后端 API 响应已确认不含 batch_root（参见 `docs/reports/evidence_merkle_full_migration_report.md` §6）。前端类型与后端响应字段一致：
- `verify-integrity` data 字段：`batch_id`, `is_legacy`, `off_chain_merkle_ok`, `proofs_ok`, `on_chain_root_match`, `on_chain_checked`, `event_count`, `recomputed_merkle_root`, `on_chain_merkle_root`, `failed_events`
- `merkle-proof` data 字段：`batch_id`, `evidence_id`, `leaf_hash`, `leaf_index`, `proof`, `merkle_root`, `is_legacy`
- `verify-proof` data 字段：`verified`
