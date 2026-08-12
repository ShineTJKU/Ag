# MANIFEST_POLICY — RM1-R3 CANONICAL BLOB HASH DOMAIN

**MANIFEST VERSION** = RM1-R3-CANONICAL-BLOB-v1

**SOURCE COMMIT** = dc47ef1586f8854e3717a522f8c50deb3c88bbbe

**HASH DOMAIN** =
exact Git blob bytes stored at SOURCE COMMIT
(obtained via `git cat-file blob dc47ef1:<path>`, raw stdout bytes)

**WORKTREE EOL CONVERSION** =
NOT PART OF HASH DOMAIN
(core.autocrlf / checkout platform / editor EOL MUST NOT affect the hash)

**ALGORITHM** = SHA-256

**MANIFEST SELF-HASH** = EXCLUDED
(manifest.sha256 does not list itself)

**SOURCE EVIDENCE CONTENT MODIFICATION** = FORBIDDEN
(20260812-200101/** immutable; RM1-R3 only ADDS this erratum directory)

**VERIFICATION COMMAND (canonical, any platform)** =
```
git cat-file blob dc47ef1:<path> | sha256sum
```
(or the equivalent bytes-stream SHA-256 in any language; Windows PowerShell
users MUST pipe the raw bytes, not Get-Content text, to avoid EOL re-encoding)

---

## Why Git blob bytes (not worktree checkout bytes)

- Git stores blobs with LF line endings regardless of platform.
- `core.autocrlf=true` (this repo) expands blobs to CRLF on checkout on Windows,
  but leaves them LF in the object database.
- Manifest entries computed from *worktree checkout bytes* are therefore
  platform/configuration dependent — exactly the defect diagnosed in
  ERRATUM.md / old-manifest-diagnosis.txt.
- Hashing the Git blob bytes makes the manifest reproducible on any OS, any
  `core.autocrlf`, any checkout.

---

## Files covered (15, at SOURCE COMMIT, sorted)

FIX_REPORT.md
HEAD.txt
anchor-eligibility.txt
build-workers.txt
git-status.txt
integration.txt
production-e2e.txt
regression-12a.txt
regression-12b.txt
regression-12c.txt
regression-chain.txt
regression-feedback.txt
regression-pseudonym.txt
timestamp.txt
vet-workers.txt

(manifest.sha256 itself is EXCLUDED by policy.)

---

## Auditor verification rules

1. Recompute each hash from Git blob bytes at dc47ef1 (NOT worktree files).
2. Compare every entry to manifest.sha256 in this directory.
3. Any mismatch in any file → RM1_R3_MANIFEST = MISMATCH.
4. Do not "repair" or "normalize" any file to force a match.
5. Historical old manifest (20260812-200101/manifest.sha256) stays MISMATCH
   under its own (mixed) convention — that is the expected historical fact,
   recorded in ERRATUM.md, and must not be rewritten.
