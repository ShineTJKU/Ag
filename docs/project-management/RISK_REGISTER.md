# AegisDrive Risk Register

Last updated: 2026-08-09

Severity scale: Critical, High, Medium, Low.

| ID | Risk | Severity | Likelihood | Impact | Mitigation | Owner | Status |
|----|------|----------|------------|--------|------------|-------|--------|
| R-001 | The large Git delta hides accidental deletions or misplaced files. | Critical | High | Release may omit required source, docs, or assets. | Classify all changed path groups before release; avoid destructive cleanup until reviewed. | TBD | Open |
| R-002 | Release gate evidence is stale or mixed with archived evidence. | Critical | High | RC readiness claims may be invalid. | Use dated evidence records and link logs to a release evidence index. | TBD | Open |
| R-003 | Capacity is reported as PASS without actual 100/500/1000 tests. | High | Medium | Product capability is overstated. | Keep status as READY_FOR_LOADTEST until runs are complete. | TBD | Open |
| R-004 | Command worker planned items are accidentally reported as closed. | High | Medium | Release documentation becomes internally inconsistent. | Preserve AUD-09/10/11 as PLANNED in status and release docs. | TBD | Open |
| R-005 | Runtime artifacts and local tool state pollute Git history. | Medium | High | Reviews become noisy and releases become hard to reproduce. | Enforce `.gitignore`, `artifacts/`, `archive/`, and `references/` placement rules. | TBD | Open |
| R-006 | Frontend/backend contracts drift after refactors. | High | Medium | Console workflows fail despite individual components passing. | Run frontend typecheck/build/tests and backend API contract checks together. | TBD | Open |
| R-007 | Docker final stack passes config but fails under real startup/log review. | High | Medium | Release package cannot operate end to end. | Run compose config, up, ps, and log scans from the release checklist. | TBD | Open |
| R-008 | Historical reports conflict with current source state. | Medium | High | Team follows old evidence or old architecture decisions. | Mark current evidence explicitly; archive old reports with clear README maps. | TBD | Open |
| R-009 | Gateway V2 could start before CR-004 authorizes its new protocol, dependency, topology, and security boundaries. | Critical | Medium | Implementation would violate governance and create another unreviewed Gateway. | CR-004 authorized through GW-AUTH-20260809-001; retain sequential task release. | Product Owner / Planner | Mitigated 2026-08-09 |
| R-010 | Old and proposed Gateway implementations may be confused as the same capability. | High | High | Tests or demos could use the wrong runtime and produce invalid acceptance claims. | Use distinct service identity/port/profile; retain separate status; decide cutover only after TASK-020 independent audit. | Converger / Auditor | Open |

## Review Rules

- Critical risks must have an active mitigation before RC1.
- High risks must be reviewed every weekly project review.
- Closed risks must keep a link to the evidence that closed them.
