# Release Snapshot Plan

> Plan for producing the AegisDrive RC1 deliverable given a BROKEN local Git repository.
> Status: Git metadata BROKEN; release tag BLOCKED; clean snapshot AVAILABLE.

## 1. Status

| Item | Status |
|------|--------|
| Local Git metadata (`./.git`) | BROKEN (corrupted) |
| Release tag (`AegisDrive_RC1_YYYYMMDD`) | BLOCKED (cannot be created in this workspace) |
| Clean source-only snapshot | AVAILABLE (`AegisDrive_RC1_YYYYMMDD_SourceOnly`) |
| Canonical release (Git tag on remote) | PENDING recovery (see §5) |

The clean snapshot is a TEMPORARY deliverable. The CANONICAL release is the Git tag created after the recovery procedure in §5.

## 2. Current State

- The workspace's `.git` directory is corrupted. `git status`, `git log`, `git tag`, and `git commit` fail.
- A release tag CANNOT be created in this workspace. Any attempt will fail and must not be reported as success.
- The source tree itself is intact and has been verified independently of Git.
- Therefore the deliverable for RC1 is a source-only snapshot, not a Git release.

## 3. What the Clean Snapshot IS

- **Name**: `AegisDrive_RC1_YYYYMMDD_SourceOnly`
  - Example: `AegisDrive_RC1_20260704_SourceOnly`
- **Format**: source-only archive (`.zip` or `.tar.gz`).
- **Contents**: source files only.
- **Required metadata files**:
  - `MANIFEST.txt` — file list with relative paths, one per line.
  - `SHA256SUMS.txt` — SHA256 of every file listed in `MANIFEST.txt`, in `<sha256>  <relative-path>` format.
- **Integrity**:
  - `missing=0` — every file listed in `MANIFEST.txt` must exist in the archive.
  - Every file in the archive must have an entry in `SHA256SUMS.txt`.
  - No file in the archive may use the Windows reserved name `nul` (or any other reserved name: `CON`, `PRN`, `AUX`, `NUL`, `COM1`–`COM9`, `LPT1`–`LPT9`).
  - No two files may differ only by case (would break on case-insensitive filesystems such as default macOS APFS or Windows NTFS).

### 3.1 What the snapshot MUST NOT contain

- `.git/` (no Git history — this is a snapshot, not a clone)
- `node_modules/`
- `dist/`, `build/`, `out/`
- `runtime/` (all runtime data: vehicles, gateway-cpp runtime, besu data, test-fixtures runtime)
- `backups/`, volume dumps
- `.env`, `.env.*`, `*.key`, `*.pem`, `secrets/`
- `*.exe`, `*.dll`, `*.so`, `*.zip`, `*.tar.gz`, `*.7z`
- `*.png`, `*.jpg`, `*.jpeg` (screenshots)
- `logs/`
- `reports/GO_FINAL/` (build artifacts)

## 4. Exclusion List (Explicit)

The snapshot script MUST exclude the following patterns. This list is authoritative; if the script and this list disagree, this list wins.

| Pattern | Reason |
|---------|--------|
| `.git/` | Not a Git release; history not part of snapshot |
| `node_modules/` | Dependencies are reproducible from `package.json` / `package-lock.json` |
| `dist/`, `build/`, `out/` | Build artifacts |
| `runtime/` | Runtime data — vehicles, gateway-cpp, besu, test-fixtures |
| `backups/`, `volume dump/` | Operational backups, not source |
| `.env`, `.env.*`, `*.key`, `*.pem`, `secrets/` | Secrets — MUST NEVER ship |
| `*.exe`, `*.dll`, `*.so`, `*.zip`, `*.tar.gz`, `*.7z` | Binaries / archives |
| `*.png`, `*.jpg`, `*.jpeg` | Screenshots / non-source images |
| `logs/` | Runtime logs |
| `reports/GO_FINAL/` | Build artifacts from the Go final report |

## 5. Recovery Plan (Step-by-Step)

The canonical release is the Git tag on the remote. To produce it:

1. **Re-clone the original AegisDrive repository** from its remote.
   - The remote URL MUST be obtained from the user or CI config.
   - Do NOT run `git init` to fake the original repo. A fresh fake repo would have no shared history with the real project and the resulting tag would not be a valid release.
2. **Copy the clean snapshot** (`AegisDrive_RC1_YYYYMMDD_SourceOnly`) into the fresh clone, overlaying the source tree.
3. **Run a file-level diff** to identify all changes:
   ```
   diff -r fresh_clone aegisdrive_snapshot
   ```
   Capture the output; every difference must be explainable.
4. **Create a release branch**:
   ```
   git checkout -b release/rc1
   ```
5. **Commit the fixes** with conventional commit messages (`fix:`, `feat:`, `docs:`, etc.). One logical change per commit.
6. **Tag the release**:
   ```
   git tag -a AegisDrive_RC1_YYYYMMDD -m "Release Candidate 1"
   ```
7. **Push the branch and the tag** to the remote:
   ```
   git push origin release/rc1
   git push origin AegisDrive_RC1_YYYYMMDD
   ```

After step 7, the Git tag is the canonical release and the snapshot is no longer the deliverable.

## 6. Verification Checklist for the Snapshot

Before handing off the snapshot, every box must be checked.

- [ ] No `.git` directory present in the archive.
- [ ] No `node_modules` present.
- [ ] No `dist/`, `build/`, or `out/` present.
- [ ] No `runtime/` present.
- [ ] No `.env` or secret files present (no `*.key`, `*.pem`, `secrets/`).
- [ ] No binary/zip/screenshot files present (`*.exe`, `*.dll`, `*.so`, `*.zip`, `*.tar.gz`, `*.7z`, `*.png`, `*.jpg`, `*.jpeg`).
- [ ] `MANIFEST.txt` exists and is non-empty.
- [ ] `SHA256SUMS.txt` exists and covers all files in `MANIFEST.txt`.
- [ ] `missing=0` — every file in `MANIFEST.txt` exists in the archive.
- [ ] No `nul` (or other Windows reserved) filename present.
- [ ] No two files differ only by case.

## 7. Rules

- Do NOT execute `git init` to fake the original repo. The original remote must be re-cloned.
- Do NOT forge Git history. No `git commit-tree`, no fake merge bases, no invented parentage.
- Do NOT include private keys or secrets in the snapshot. If a private key is found in the snapshot, the snapshot is invalid and must be rebuilt.
- The snapshot is a TEMPORARY deliverable. The canonical release is the Git tag created after the recovery procedure in §5.
- The snapshot MUST NOT be represented as a Git release. It is a source-only archive.
