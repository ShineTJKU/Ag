"""Run ENCAB test suite."""
import sys, json, os
os.environ["AEGIS_CLOUD_API_URL"] = "http://127.0.0.1:8001"
sys.path.insert(0, "apps/testbench")
from pathlib import Path
from aegisdrive_testbench.suites.ota_root_bin_encrypted_ab import run_ota_root_bin_encrypted_ab

root = Path(".")
results = run_ota_root_bin_encrypted_ab(root)

passed = sum(1 for r in results if r["status"] == "PASS")
partial = sum(1 for r in results if r["status"] == "PARTIAL")
failed = sum(1 for r in results if r["status"] == "FAIL")
skipped = sum(1 for r in results if r["status"] == "SKIP")

print("=" * 60)
for r in results:
    reason = r["reason"][:100] if r["reason"] else ""
    print(f"{r['case_id']}: {r['status']:7s} | {reason}")

print("=" * 60)
print(f"RESULTS: {passed} PASS, {partial} PARTIAL, {failed} FAIL, {skipped} SKIP")
print(f"TOTAL: {len(results)}")

# Save results
Path("runtime").mkdir(exist_ok=True)
with open("runtime/test_results_encab.json", "w") as f:
    json.dump({
        "suite": "OTA_ROOT_BIN_ENCRYPTED_AB",
        "results": results,
        "summary": {"pass": passed, "partial": partial, "fail": failed, "skip": skipped, "total": len(results)}
    }, f, indent=2)
