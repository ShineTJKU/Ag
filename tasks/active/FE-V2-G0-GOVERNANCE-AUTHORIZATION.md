# TASK: FE-V2-G0-GOVERNANCE-AUTHORIZATION

## Status

| Field | Value |
|---|---|
| decision_status | RATIFIED |
| implementation_status | COMPLETED |
| validation_status | UNTESTED |
| integration_status | PENDING_COMMIT |
| acceptance_status | NOT_REVIEWED |
| final_status | READY_FOR_COMMIT |
| commit | pending G0 governance commit |
| cr | NONE; owner authorization FE-V2-AUTH-001 |
| capability | console-web-v2 governance |
| base_commit | `8efc042bbc9b66d5059577eb9b1da41371bd017c` |
| max_remediation_rounds | 2 |

## Base and Worktree

BASE_COMMIT = `8efc042bbc9b66d5059577eb9b1da41371bd017c`

Target branch = `feature/console-v2-productization`

Target worktree = `C:\Users\29170\Desktop\AegisDrive-CONSOLE-V2-WT`

The original dirty worktree and Console V1 worktrees are not part of this task
and must not be modified.

## Objective

Complete V2-G0 by documenting repository facts, freezing the independent V2
application path, recording owner authorization, defining the V1/V2 and backend
boundaries, mapping the seven approved visual references, and defining the
milestone plan. This task must not add production frontend code.

## Allowed Paths

```text
docs/frontend-v2/**
tasks/active/FE-V2-*
evidence/current/FE-V2-G0-GOVERNANCE-AUTHORIZATION/**
```

## Forbidden Paths

```text
apps/console-web/**
apps/cloud-api-go/**
apps/cloud-workers-go/**
gateway-v2/**
contracts/**
KERI/**
migrations/**
configs/chain/**
runtime deployment/**
accepted backend governance/**
API_CONTRACT_SNAPSHOT_V1 authoritative content
V1 frontend ACCEPTED evidence
apps/console-web-v2/**  # G0 has no production code
```

## G0 Acceptance Checks

The following checks are documentation/static checks and must be reproducible
from the target worktree:

```powershell
git status --short
git rev-parse HEAD
Test-Path apps/console-web
Test-Path apps/console-web-v2
Test-Path docs/frontend-v2/AEGISDRIVE_CONSOLE_V2_GOVERNANCE.md
Test-Path tasks/active/FE-V2-OWNER-AUTHORIZATION.md
rg -n "Overview|Vehicles|Tasks|Monitoring|Security Operations|Evidence|Chain / Network" docs/frontend-v2 tasks/active/FE-V2-*
rg -n "apps/console-web/\*\*|apps/console-web-v2/\*\*|AUTHORIZED BACKEND CHANGE: NO|3D GLOBE: YES, M1 ONLY" docs/frontend-v2 tasks/active/FE-V2-*
git diff --name-only `8efc042bbc9b66d5059577eb9b1da41371bd017c`..HEAD
```

Expected facts:

- `V1_PATH_IDENTIFIED = PASS`
- `V1_PROTECTED = PASS`
- `V2_PATH_FROZEN = PASS`
- `BACKEND_BOUNDARY = PASS`
- `OWNER_AUTHORIZATION = PASS`
- `7_PAGE_IA = PASS`
- `VISUAL_REFERENCE_POLICY = PASS`
- `TRUTH_INVARIANTS = PASS`
- `SIMULATION_POLICY = PASS`
- `BRANCH_POLICY = PASS`
- `WORKTREE_POLICY = PASS`
- `ALLOWED_PATHS = PASS`
- `FORBIDDEN_PATHS = PASS`
- `M0_SCOPE = PASS`
- `M1_M10_PLAN = PASS`
- `PRODUCTION_CODE_CHANGED = 0`

## Required Evidence

- repository state and dirty worktree inventory;
- V1 and new V2 path decision;
- governance files and owner authorization;
- changed paths and commit metadata;
- static check commands and outputs;
- `manifest.sha256`.

## Stop Condition

After G0 PASS, stop this task. M0 is a separate implementation milestone and
must start from the G0 governance commit in the isolated V2 worktree. Do not
create Vue/React pages, CSS, 3D engine code, backend code, or a live deployment
in G0.

