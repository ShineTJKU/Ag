# TASK-024 acceptance command record

Captured at: 2026-08-10T08:46:17+08:00

## AC-01 Markdown diff integrity

```powershell
git diff --check
```

Exit code: `0`  
Output: no errors after remediation. Initial staged run reported trailing spaces and extra EOF blank
lines in newly created Markdown; those formatting issues were removed with `apply_patch` and the
command was replayed successfully.

Commit-scoped replay:

```powershell
git diff ee5b620^ ee5b620 --check
```

Exit code: `0`  
Output: empty.

## AC-02 Required security and runtime terms

```powershell
rg -n "Authority|Gateway|VHAL|CarUxRestrictions|stale|offline|terminal_verified" docs/design/aaos_cockpit_ui_engineering_design.md docs/architecture/aaos_cockpit_runtime_architecture.md
```

Exit code: `0`.

Observed match counts from a replay with the same pattern:

```text
docs/architecture/aaos_cockpit_runtime_architecture.md:38
docs/design/aaos_cockpit_ui_engineering_design.md:34
```

Key matches include: Gateway-only business truth, VHAL vehicle-only source,
CarUxRestrictions fail-closed policy, stale/offline downgrade and terminal_verified + receipt rule.

## AC-03 Task traceability

```powershell
rg -n "TASK-025|TASK-026|TASK-027|TASK-028|TASK-029|TASK-030" docs/project-management/gateway-v2/AAOS_IMPLEMENTATION_PLAN.md tasks/blocked
```

Exit code: `0`.

Observed match counts from a replay with the same pattern:

```text
docs/project-management/gateway-v2/AAOS_IMPLEMENTATION_PLAN.md:10
tasks/blocked/TASK-025-AAOS-UI-GOVERNANCE.md:4
tasks/blocked/TASK-026-AAOS-UI-FOUNDATION.md:4
tasks/blocked/TASK-027-AAOS-GATEWAY-DATA.md:5
tasks/blocked/TASK-028-AAOS-VHAL-UX.md:4
tasks/blocked/TASK-029-AAOS-DOMAIN-SCREENS.md:4
tasks/blocked/TASK-030-AAOS-RUNTIME-ACCEPTANCE.md:5
```

## AC-04 Allowlist and link check

The staged path set was compared to the exact TASK-024 allowlist subset. The three required local
design files were checked with `Test-Path`, and TASK-025..030 were checked individually in the
implementation plan.

First wrapper run: `FAIL`, exit `1`. Cause: PowerShell treated the intentionally silent `rg -q`
result as a false value even when the native process succeeded; it reported a false
`missing TASK-025`. No document was missing.

Corrected wrapper run: `PASS`, exit `0`.

```text
PASS: staged paths match TASK-024 allowlist subset
PASS: required design files exist
PASS: TASK-025..030 traceability present
```

