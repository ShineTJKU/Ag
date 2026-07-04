#!/usr/bin/env bash
# Clean AegisDrive local runtime artifacts (AUD-14 safety guard). DRY-RUN by default.
# Without --force, only reports what WOULD be removed. With --force, removes the
# bind-mount runtime/ tree and reports/test-runs after explicit confirmation.
# Does NOT touch Docker named volumes (use infra/docker/reset.sh for that).
set -euo pipefail

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
FORCE=0
if [[ "${1:-}" == "--force" || "${1:-}" == "-f" ]]; then FORCE=1; fi

TARGETS=("$REPO_ROOT/runtime" "$REPO_ROOT/reports/test-runs")

if [[ $FORCE -eq 0 ]]; then
  echo "[clean] mode=DRY-RUN"
else
  echo "[clean] mode=EXECUTE"
fi
echo "[clean] Target paths (bind-mount data, NOT docker volumes):"
for t in "${TARGETS[@]}"; do
  if [[ -e "$t" ]]; then echo "  - $t (exists)"; else echo "  - $t (absent)"; fi
done

if [[ $FORCE -eq 0 ]]; then
  echo ""
  echo "[clean] DRY-RUN: nothing was removed."
  echo "[clean] Re-run with --force to actually delete runtime/ and reports/test-runs."
  exit 0
fi

read -r -p "Type 'DELETE' to remove runtime/ and reports/test-runs (destroys gateway identity, nodekey, vehicle profiles): " CONFIRM
if [[ "$CONFIRM" != "DELETE" ]]; then
  echo "[clean] Aborted. Nothing was removed."
  exit 0
fi

for t in "${TARGETS[@]}"; do
  rm -rf "$t"
  mkdir -p "$t"
done
echo "[clean] runtime/ and reports/test-runs cleared and recreated."
