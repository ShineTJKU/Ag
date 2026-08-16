# AegisDrive Console V2 Governance

Status: G0 governance and authorization package

Date: 2026-08-16

## Purpose

Create a second, independent AegisDrive Cloud Console frontend based on the
approved seven-page visual direction. Console V2 is a productization candidate
and must be evaluated independently from the accepted Console V1.

## Scope

This program covers the new application at `apps/console-web-v2/**`, its
frontend-v2 governance documents, FE-V2 task packages, and current FE-V2
acceptance evidence. It covers a new shell, seven formal routes, shared design
tokens/components, typed backend adapters, truth-preserving page view models,
and later milestone work through independent acceptance.

The current G0 milestone is documentation-only. G0 does not create Vue/React
pages, CSS, production components, 3D code, or backend changes.

## V1 / V2 Boundary

| Product | Path | Status | Mutability in this program |
|---|---|---|---|
| Console V1 | `apps/console-web/**` | ACCEPTED / FROZEN | Read and reference only |
| Console V2 | `apps/console-web-v2/**` | AUTHORIZED candidate | New implementation boundary |

V2 must not copy the V1 directory and rewrite it in place. V2 may reuse
authoritative contract/type packages only when the reuse is explicit and does
not require changing V1.

V2 must not delete, redirect, replace, rename, reformat, migrate, or deploy
over V1. V2 remains CANDIDATE ONLY until V2-M10 and a later cutover decision.

## Authoritative Sources

1. `docs/baseline/**` and approved governance decisions.
2. The frozen backend runtime and API contract accepted by the repository.
3. `API_CONTRACT_SNAPSHOT_V1` or another repository-authoritative frontend
   contract package, once located for the implementation milestone.
4. V1's verified truth and semantic adapter behavior, read-only as reference.
5. The seven owner-supplied visual references, which define visual direction
   only and never define backend truth.

Agent reports and visual samples cannot override code, contracts, or evidence.

## Truth Invariants

These invariants are binding for every V2 milestone:

- `UNKNOWN` must not become success.
- `UNAVAILABLE` must not become healthy.
- `STALE` must not become current.
- HTTP 200 does not equal business success.
- `tx_hash` does not equal `ANCHORED`.
- `KERI_VALID` does not equal `AUTHORIZED`.
- `BOUND` does not equal `AVAILABLE`.
- `AVAILABLE` does not equal `AUTHORIZED`.
- `SIMULATED` does not equal REAL.
- The frontend is not an authority.

## Simulation Policy

While the backend capability remains unchanged, OTA execution provider and V2X
location provider must be visibly labelled `SIMULATED`. V2 must never present
these capabilities as real ECU execution or real physical location.

## Backend Change Policy

No V2 milestone authorizes changes to cloud-api, cloud-workers, databases,
migrations, Besu contracts, KERI, CPDL backend semantics, or the frozen API
contract. A missing field is represented as `UNKNOWN`, `NOT_AVAILABLE`, or
`UNAVAILABLE`. A backend defect requires a separate backend change request.

## Data Policy

The counts, health scores, TPS, alerts, validator counts, and integrity values
shown in the visual references are SAMPLE DATA for layout direction only. The
production adapter may display a value only when the authoritative backend
provides it. Storybook/demo fixtures, if later needed, must be isolated behind
an explicit `DEMO_MODE` / `SAMPLE_DATA` boundary and cannot enter the production
adapter.

## Visual Policy

V2 follows the approved dark automotive technology console direction: deep navy
and black surfaces, cyan/blue/teal accents, green success, yellow/orange
pending or degraded, red real alert/failure, gray unknown/unavailable, and
limited purple secondary-domain accent.

The visual system must remain information-dense but readable. It must not turn
into a game HUD, cheap cyberpunk treatment, continuous-animation wall, or
over-glowed neon frame system. Overview uses the U-shaped composition with a
central global-earth focal point; real 3D interaction is an M1 concern, not G0
or M0.

## Security Policy

V2 must not store private keys, print JWTs, hardcode secrets, bypass
permissions, create XSS sinks, fabricate authority, hide simulation, or put
secrets in URLs. Backend 401/403 responses remain visible as authorization
failures and are not converted into empty success states.

## Branch / Worktree Policy

- Base commit: `8efc042bbc9b66d5059577eb9b1da41371bd017c`.
- Target branch: `feature/console-v2-productization`.
- Target worktree: `C:\Users\29170\Desktop\AegisDrive-CONSOLE-V2-WT`.
- Existing dirty worktree: `C:\Users\29170\Desktop\AegisDrive`; do not touch.
- V1 worktree(s): read-only for this program.
- V2 must remain independently runnable and must not occupy V1's live port.

The V2 application will use the repository-compatible Vue 3 + Vite + TypeScript
toolchain. The existing V1 application uses npm scripts and a package-lock;
V2 will use its own application manifest and lockfile when M0 begins. No root
workspace change is made by G0.

## Allowed Paths

```text
apps/console-web-v2/**
docs/frontend-v2/**
tasks/active/FE-V2-*
evidence/current/FE-V2-*
```

Root workspace configuration may be changed only in a later milestone if an
independent V2 workspace/package entry is technically necessary, and then only
with a V1 non-regression check.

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
```

The repository-wide defaults also remain in force: no baseline/policy changes,
no evidence archive rewrites, no secrets, and no destructive Git operations.

## Evidence Policy

Every G0/M0+ acceptance run is stored under
`evidence/current/FE-V2-<TASK>/<UTC-RUN-ID>/` with machine-readable metadata,
commands, outputs, changed paths, commit range, residue checks, and
`manifest.sha256`. Failed or blocked runs are retained with the matching result
and failed checks.

## Acceptance

G0 acceptance requires V1 identification/protection, V2 path freeze, backend
boundary, owner authorization, seven-page IA, visual-reference mapping, truth
and simulation policies, branch/worktree policy, allowed/forbidden path policy,
M0 scope, and M1-M10 plan to pass. `PRODUCTION_CODE_CHANGED` must equal `0`.

M0 and later milestones require their own explicit base, scope, done criteria,
tests, evidence, and final verdict. V2 cannot be called accepted from a G0 or
M0 pass alone.

## Replacement Policy

V2 completion does not replace V1. Replacement requires V2-M10 PASS, real
backend browser E2E PASS, truth PASS, security PASS, independent audit PASS,
OPEN P0=0, OPEN P1=0, and a separately authorized `CONSOLE-V2-CUTOVER` decision.

