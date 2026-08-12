# ERRATUM — RM2-12C prior acceptance claims (append-only remediation)

**Date**: 2026-08-12
**Canonical branch**: feature/rm2-12c-v2x-diversity-settlement

This erratum REPLACES the acceptance claims that the TRUE INDEPENDENT
FINAL AUDIT found contradictory or unsupported. Historical evidence files
(80ebd7d / 876113c / `evidence/archive/**`) are PRESERVED and NOT modified.
Only this append-only remediation record states the corrected facts.

## 1. Archived run was NOT 11/0

`80ebd7d` archived `final-canonical/20260812-1705/e2e-12c.txt` shows:

```
FAIL D1: production caller missing
PASS=10 FAIL=1
```

That archived run is the factual record: **the 12C acceptance driver at
that commit FAILED its D1 production-caller check** (the chain was only
wired in a test, not in the production binary).

## 2. Old final-report.md claim of PASS=11 FAIL=0 does not match the archive

The same commit (`80ebd7d`) contains `final-report.md` claiming
`PASS=11 FAIL=0` — **this does not match the archived run** (10/1). The
report claim is superseded.

## 3. 876113c original FINAL PASS is overturned

`876113c` ("FINAL INDEPENDENT AUDIT PASS — 13/13") is overturned by the
TRUE INDEPENDENT FINAL AUDIT (2026-08-12) which found:
- `SettleEventV2` had NO production caller (only test wiring);
- the production composition root did not wire the authenticity chain;
- witness evidence had no production consumer;
- the 13/13 claim did not match the archived 10/1 run.

**Do NOT cite 876113c as evidence of 12C acceptance.**

## 4. Historical evidence is preserved, not modified

No file under `80ebd7d` / `876113c` / `evidence/archive/**` was changed by
this remediation. The erratum is a NEW, append-only record.

## 5. The new RM1 evidence is the only acceptance candidate

The acceptance candidate for RM2-12C is now the RM1 remediation evidence in
`evidence/rm2/rm2-12c/remediation-rm1/20260812-1846/`:
- AUDIT_FINDINGS.md
- ERRATUM.md (this file)
- build-workers.txt / build-api.txt / vet-workers.txt / vet-api.txt
- unit.txt
- production-e2e.txt (real production binary, 9/9)
- six-domain-negative.txt
- witness-production.txt
- regression-12c.txt + regression-matrix.txt
- manifest.sha256

## 6. Status cards governance

- RM2-12A card: ACCEPTED (tracked in canonical branch).
- RM2-12B card: ACCEPTED (tracked in canonical branch).
- RM2-12C card: **REMEDIATION_REQUIRED** until a NEW true independent
  final audit PASS. The prior "ACCEPTED" text on the 12C card is
  superseded by this erratum.
