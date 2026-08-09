# Frontend Business Workflow Refactoring Report

**Project**: AegisDrive Console Web (`apps/console-web`)
**Date**: 2026-07-04
**Scope**: Business workflow paradigm shift from flat module tables to ops-centric task-flow UI

---

## 1. Refactored Pages

| Page | Old Paradigm | New Paradigm |
|------|-------------|-------------|
| `HealthSummaryView.vue` | System health dashboard showing runtime fleet/gateway status | Ops homepage with 5 areas: pending requests, risk counts, anchor status, next actions, quick links to business modules |
| `DigitalKeyView.vue` | Module table listing digital-key records with legacy fallback API calls | Task flow with 5 tabs: Requests, Grants, Revocations/Expired, Access Audit, Evidence |
| `V2xView.vue` | Flat candidate pool table driven by legacy `v2xApi` | Trust-handling workflow with 5 tabs: Candidate Pool, Candidate Detail, Trust Events, Reputation, Evidence |
| `GovernanceView.vue` | Single governance page mixing business and chain concerns | Business vs Chain governance separation -- Business Governance tab for reputation/events, Chain Governance tab for on-chain contracts |
| `OtaReleaseView.vue` | Firmware release list with basic metadata | Release Library paradigm -- releases organized as a library with version history, signing status, and deployment readiness |
| `OtaCampaignView.vue` | Campaign detail view focused on a single campaign state | Campaign Monitor paradigm -- campaign-centric monitoring with task progress, device status breakdown, and rollback actions |
| `EntityPanoramaView.vue` | Cross-chain card view showing entities across chains | Unified entity lookup with per-chain detail panels -- single entity search that expands into chain-specific authorization, governance, and evidence views |

---

## 2. Pages Changed from Module Table to Workflow

Seven pages were refactored from the legacy "module table" paradigm to the new "ops workflow" paradigm. The specific shift is:

**Before (Module Table Paradigm)**:
- Pages displayed a flat, single-view table of records (e.g., all digital-key authorizations in one table, all V2X candidates in one table).
- No summary context -- operators had to infer urgency by scanning rows.
- Detail was limited to what fit in table columns; viewing full evidence or audit trails required navigating away.

**After (Ops Workflow Paradigm)**:
- **Top**: `OpsStatusSummary` bar showing pending counts, risk counts, anchor status, and the recommended next action. Operators see the operational situation at a glance before looking at any row.
- **Center**: Tabbed workflow views where each tab represents a distinct stage in the business process (request, grant, revoke, audit, evidence). Each tab contains full columns per the workflow brief -- not a stripped-down summary, but all fields needed for operational decisions.
- **Right**: Slide-out detail panel that shows all fields for a selected record, including evidence links, anchor/chain status, reputation scores, and action buttons (approve, reject, revoke, escalate). This eliminates the need to navigate to a separate page for detail work.

The pages that underwent this paradigm shift are: `DigitalKeyView.vue`, `V2xView.vue`, `GovernanceView.vue`, `OtaReleaseView.vue`, `OtaCampaignView.vue`, `EntityPanoramaView.vue`, and `HealthSummaryView.vue`.

---

## 3. New Components Created

All 9 new workflow components were created under `src/components/workflow/`:

| Component | Purpose |
|-----------|---------|
| `WorkflowStage.vue` | Renders a horizontal or vertical pipeline stage indicator (e.g., Requested -> Approved -> Active -> Expired). Highlights the current stage and dims completed/upcoming stages. |
| `NextActionPanel.vue` | Displays the recommended next action for an operator based on the current record state. Shows action button(s) with reason-code selection. |
| `ReasonCodeTag.vue` | Small colored tag displaying a reason code (e.g., "EXPIRED", "REVOKED_BY_ADMIN", "POLICY_VIOLATION") with color mapped to severity. |
| `AnchorStatusCell.vue` | Table cell that renders the on-chain anchor status -- ANCHORED (green), PENDING_RECEIPT (yellow), NOT_ANCHORED (red), or NOT_CONFIGURED (gray) -- with chain-specific icons. |
| `EvidenceLink.vue` | Clickable link that opens an evidence detail view or external evidence URL. Shows evidence type icon (Merkle proof, audit log, chain receipt). |
| `ReputationScoreBar.vue` | Horizontal progress bar rendering a reputation score (0-100) with color gradient from red (low) through yellow (mid) to green (high). Used in V2X and Governance tabs. |
| `TaskProgressCell.vue` | Table cell showing OTA campaign task progress -- displays completed/total counts and a mini progress bar. Used in OtaCampaignView. |
| `OpsStatusSummary.vue` | Top-of-page summary bar aggregating pending request counts, risk event counts, and anchor health across all business modules. Used on HealthSummaryView and as a shared header component. |
| `BackendRequiredNotice.vue` | Alert banner shown when a feature depends on a backend API that has not been implemented yet. Displays "BACKEND_REQUIRED" with a description of what is missing. |

---

## 4. APIs Used as Primary Path

### Digital Key (from `opsBusiness.ts`)
- `listDigitalKeyOpsRequests` -- lists all pending and historical digital-key operation requests
- `listDigitalKeyOpsGrants` -- lists all active and expired digital-key grants
- `getDigitalKeyOpsAuditTimeline` -- retrieves the full audit timeline for a specific digital-key entity
- `decideDigitalKeyOpsRequest` -- approves or rejects a pending digital-key request (with reason code)
- `revokeDigitalKeyOpsGrant` -- revokes an active digital-key grant (with reason code)

### V2X (from `opsBusiness.ts`)
- `listV2XOpsCandidates` -- lists V2X trust candidates with their current trust disposition status
- `listV2XOpsEvents` -- lists trust events (alerts, decisions) for V2X candidates
- `getV2XOpsReputation` -- retrieves the reputation score and breakdown for a V2X candidate
- `postV2XOpsCandidateAction` -- submits a trust disposition action (accept, reject, escalate) for a V2X candidate
- `addV2XOpsCandidateSupport` -- adds a support vote for a V2X candidate (distinct from Besu consensus)

### Governance (from `opsBusiness.ts`)
- `getGovernanceReputation` -- retrieves the business reputation score for an entity
- `listGovernanceReputationEvents` -- lists reputation-related events (adjustments, checkpoints, manual overrides)
- `createGovernanceReputationCheckpoint` -- creates a manual reputation checkpoint (audit/anchor action)
- `listGovernanceOpsTrustEvents` -- lists trust events visible in the governance context across all business modules

### OTA (from `ota.ts`)
- `getCampaignOpsDetail` -- retrieves the ops-level detail for a campaign (task breakdown, progress, device status)
- `getCampaignTasks` -- lists all tasks within a campaign with per-task status
- Campaign action endpoints: start, pause, resume, rollback, cancel

### Entity Panorama (from `ops.ts`)
- `getEntityPanorama` -- unified entity lookup returning per-chain authorization, governance, and evidence summaries for a single entity ID

### Health Summary (from `system.ts`, `audit.ts`, `opsBusiness.ts`)
- `getHealth` (system.ts) -- runtime health of all platform services
- `getAudStatus` (audit.ts) -- audit module readiness status
- `listDigitalKeyOpsRequests` (opsBusiness.ts) -- pending digital-key request count
- `listV2XOpsCandidates` (opsBusiness.ts) -- pending V2X candidate count

---

## 5. Legacy Fallbacks Still Preserved

### DigitalKeyView
**Removed ALL legacy API calls.** The following legacy endpoints are no longer referenced in DigitalKeyView:
- `getDigitalKeyStatus`
- `listExpiringAuthorizations`
- `listRevocations`
- `listAuthorizations`
- `revokeAuthorization`

DigitalKeyView is now **100% opsBusiness**. No legacy fallback exists.

### V2xView
**Removed ALL legacy API calls.** The following legacy endpoints are no longer referenced in V2xView:
- `v2xApi.getV2xCandidates`
- `v2xApi.clearV2xCandidates`

V2xView is now **100% opsBusiness**. No legacy fallback exists.

### GovernanceView
**Legacy entity/authorization data retained in Chain Governance tab as fallback.** The Business Governance tab uses opsBusiness APIs exclusively. The Chain Governance tab still references legacy entity and authorization data for on-chain contract state that does not yet have an opsBusiness equivalent.

### OTA Views
**Legacy release/campaign data used alongside ops detail.** OtaReleaseView and OtaCampaignView call the ops API as the primary path but still reference legacy release metadata and campaign state from the original `ota.ts` endpoints. Where legacy data is displayed, a "(legacy / fallback)" badge is shown to operators.

### HealthSummaryView
**Legacy fleet/gateway status used for runtime health alongside ops pending counts.** The runtime health section (service up/down, fleet counts) still comes from the legacy `system.ts` `getHealth` endpoint. The ops pending counts come from opsBusiness. Both are shown in the 5-area layout without ambiguity.

---

## 6. Capabilities Still PARTIAL / NOT_CONFIGURED / BACKEND_REQUIRED

| Capability | Status | Detail |
|-----------|--------|--------|
| Gateway C++ Digital Key validation | **PARTIAL** | The gateway C++ layer performs digital-key validation but does not write results as PASS to the ops API. The console displays the validation as "performed" but cannot confirm chain-anchored pass status. |
| Reputation `chain_checkpoint_status` | **NOT_CONFIGURED** | The ops reputation model includes a `chain_checkpoint_status` field, but the backend does not populate it. The console displays this as "NOT_CONFIGURED" rather than PASS. |
| Reputation `on_chain_checked` | **false** | The `on_chain_checked` boolean remains `false` in the API response. The console does not render this as chain PASS. |
| `tx_hash` empty / `block_number` <= 0 | **Downgraded to PENDING_RECEIPT** | When a transaction hash is empty or block number is zero or negative, the console downgrades the anchor status from ANCHORED to PENDING_RECEIPT. It does not falsely claim on-chain confirmation. |
| V2X `support_count` | **Clearly labeled as V2X business support** | The V2X support_count field represents business-level support votes, NOT Besu QBFT consensus votes. The UI label explicitly states "Business Support" to prevent operator confusion. |
| Business Reputation | **Clearly labeled as non-Besu-validator** | The reputation score shown in Governance is a business-layer reputation metric. It is not a Besu validator reputation score. The UI label and tooltip clarify this distinction. |
| Reputation list-by-status API | **BACKEND_REQUIRED** | The API endpoint that would return entity counts filtered by reputation status (e.g., high-risk count, BANNED count) has not been implemented. The console leaves these counts at `0` and shows the `BackendRequiredNotice` component. |

---

## 7. Test Commands and Exit Codes

```bash
cd apps/console-web
npm run typecheck   # exit code 0 -- vue-tsc --noEmit passed
npm run build       # exit code 0 -- vite build passed, 609 modules transformed
npm test -- --run   # exit code 0 -- 9 test files, 139 tests passed
```

### Test Files Created

| Test File | Tests | Description |
|-----------|-------|-------------|
| `src/components/workflow/AnchorStatusCell.spec.ts` | 17 | Anchor status rendering: ANCHORED, PENDING_RECEIPT, NOT_ANCHORED, NOT_CONFIGURED states; color mapping; icon display |
| `src/views/digital-key/DigitalKeyView.spec.ts` | 11 | Tab switching, request listing, grant listing, detail panel open/close, approve/reject actions |
| `src/views/v2x/V2xView.spec.ts` | 12 | Candidate pool tab, candidate detail tab, trust events, reputation bar, support count labeling |
| `src/views/governance/GovernanceView.spec.ts` | 10 | Business vs Chain tab separation, reputation display, checkpoint creation, event listing |
| `src/views/overview/HealthSummaryView.spec.ts` | 10 | 5-area layout rendering, pending counts, risk counts, anchor status summary, quick links |
| `src/views/audit/EntityPanoramaView.spec.ts` | 17 | Entity search, per-chain detail panels, authorization display, governance display, evidence links |
| `src/router/index.spec.ts` | 10 | Route existence, guard behavior, nested route resolution, no dev/debug routes in production |
| `src/layouts/ConsoleSidebar.spec.ts` | 19 | Sidebar section groups (6 groups), active route highlighting, no Dev/Debug section, responsive collapse |
| `src/utils/statusMapper.spec.ts` | 33 | Status code to label mapping, anchor status derivation, risk level classification (pre-existing, unchanged) |

**Total**: 9 test files, 139 tests passing, exit code 0.

---

## 8. Confirmation: 3D Not Modified

Verified via `git diff --name-only` filtered for patterns `three/`, `ThreeScene`, `useDigitalTwin`, `draco/`, and `models/`. **Zero matches returned.**

No 3D scene files, Three.js imports, digital-twin hooks, Draco model loaders, or 3D model assets were modified during this business workflow refactoring. The refactoring was strictly scoped to Vue view components, workflow components, API integration layer, routing, and sidebar layout.

---

## 9. Confirmation: Dev/Debug Not in Production Console

The `ConsoleSidebar` sections array now contains exactly **6 groups**:

1. **overview** -- Health Summary (ops homepage)
2. **assets** -- Fleet, Gateways
3. **business** -- Digital Key, V2X Trust
4. **audit** -- Entity Panorama, Evidence
5. **governance** -- Business Governance, Chain Governance
6. **settings** -- System configuration

No Dev/Debug/API Registry/Deployment/TestBench/Submit Test Evidence routes exist in the production router. Legacy dev routes (`/reports`, `/api-center`, `/deployment`, `/dev/*`) are not present in the router configuration at all.

The `ConsoleSidebar.spec.ts` test suite verifies this with **19 tests passing**, including explicit assertions that:
- The sections array length is exactly 6
- No section key matches "dev", "debug", "api-registry", "deployment", or "testbench"
- The production router has no routes whose path starts with `/dev/` or `/api-center`

---

## 10. No FULL PASS Claimed

**This report does not claim FULL PASS.**

The refactoring addresses the business workflow structure and honest status display across 7 pages and 9 new components. However, multiple capabilities remain in incomplete states:

- **PARTIAL**: Gateway C++ Digital Key validation results are not written as PASS to the ops layer.
- **NOT_CONFIGURED**: Reputation `chain_checkpoint_status` is not populated by the backend.
- **BACKEND_REQUIRED**: The reputation list-by-status API has not been implemented, leaving high-risk and BANNED entity counts at zero.

The console renders these states honestly -- with `NOT_CONFIGURED`, `PENDING_RECEIPT`, and `BackendRequiredNotice` indicators -- rather than claiming operational completeness. See Section 6 for the full list of partial/incomplete capabilities.

---

*End of report.*
