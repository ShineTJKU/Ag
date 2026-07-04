"""Run GO-MIG test suite for Go Cloud API migration verification."""
import sys, json, os
os.environ["AEGIS_CLOUD_API_URL"] = "http://127.0.0.1:8000"
sys.path.insert(0, "apps/testbench")
from pathlib import Path
from aegisdrive_testbench.suites.go_cloud_api_migration import run_go_cloud_api_migration

root = Path(".")
results = run_go_cloud_api_migration(root)

passed = sum(1 for r in results if r["status"] == "PASS")
partial = sum(1 for r in results if r["status"] == "PARTIAL")
failed = sum(1 for r in results if r["status"] == "FAIL")
skipped = sum(1 for r in results if r["status"] == "SKIP")

print("=" * 60)
for r in results:
    reason = r["reason"][:120] if r["reason"] else ""
    print(f"{r['case_id']}: {r['status']:7s} | {reason}")

print("=" * 60)
print(f"RESULTS: {passed} PASS, {partial} PARTIAL, {failed} FAIL, {skipped} SKIP")
print(f"TOTAL: {len(results)}")

# Save results
Path("runtime").mkdir(exist_ok=True)
with open("runtime/test_results_go_migration.json", "w") as f:
    json.dump({
        "suite": "GO_CLOUD_API_MIGRATION",
        "results": results,
        "summary": {"pass": passed, "partial": partial, "fail": failed, "skip": skipped, "total": len(results)}
    }, f, indent=2)

print(f"\nResults saved to runtime/test_results_go_migration.json")
