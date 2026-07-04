from __future__ import annotations

from aegisdrive_core.hash_utils import stable_json_hash


class DeltaUpdateSimulator:
    def validate_delta_metadata(self, current_version: str, manifest: dict) -> dict:
        if manifest.get("package_type") != "delta":
            return {"decision": "REJECT", "reason": "invalid_package_type"}
        if manifest.get("base_version") != current_version:
            return {"decision": "REJECT", "reason": "base_version_mismatch"}
        if not manifest.get("delta_hash"):
            return {"decision": "REJECT", "reason": "delta_hash_mismatch"}
        if not manifest.get("result_package_hash"):
            return {"decision": "REJECT", "reason": "result_package_hash_mismatch"}
        return {"decision": "ALLOW", "reason": "delta_metadata_valid"}

    def simulate_apply_delta(self, base_hash: str, delta_hash: str) -> str:
        return f"sha256:{stable_json_hash({'base_hash': base_hash, 'delta_hash': delta_hash})}"

    def verify_result_hash(self, result_package_hash: str, expected_hash: str) -> dict:
        if result_package_hash != expected_hash:
            return {"decision": "REJECT", "reason": "result_package_hash_mismatch"}
        return {"decision": "ALLOW", "reason": "delta_result_verified"}
