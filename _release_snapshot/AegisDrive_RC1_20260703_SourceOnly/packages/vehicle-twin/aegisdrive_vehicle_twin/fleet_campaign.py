from __future__ import annotations

from copy import deepcopy
from datetime import datetime, timezone

from aegisdrive_core.hash_utils import stable_json_hash


def _utc_now() -> datetime:
    return datetime.now(timezone.utc)


def _parse_utc(value: str) -> datetime:
    return datetime.fromisoformat(value.replace("Z", "+00:00")).astimezone(timezone.utc)


def _default_campaign() -> dict:
    base = {
        "campaign_id": "ota-campaign-2026-001",
        "name": "Gateway Primary 3.2.0 Rollout",
        "target_fleet": "test-fleet-a",
        "target_vehicles": ["VEHICLE_001"],
        "target_ecus": ["gateway-primary"],
        "strategy": "direct",
        "package_type": "full",
        "base_version": "3.1.0",
        "target_version": "3.2.0",
        "risk_level": "LOW",
        "valid_from": "2026-01-01T00:00:00Z",
        "valid_until": "2036-01-01T00:00:00Z",
        "publisher_id": "OTA_PUBLISHER_001",
        "chain_release_id": "chain-release-001",
        "revoked": False,
        "status": "draft",
        "target_vehicle": "VEHICLE_001",
        "target_ecu": "gateway-primary",
        "slot_policy": "inactive_only",
    }
    base["package_hash"] = f"sha256:{stable_json_hash({'campaign_id': base['campaign_id'], 'target_version': base['target_version']})}"
    base["ciphertext_chunk_hashes"] = [f"sha256:{stable_json_hash({'campaign_id': base['campaign_id'], 'type': 'cipher', 'index': 0})}"]
    base["plaintext_chunk_hashes"] = [f"sha256:{stable_json_hash({'campaign_id': base['campaign_id'], 'type': 'plain', 'index': 0})}"]
    base["merkle_root"] = f"sha256:{stable_json_hash(base['plaintext_chunk_hashes'])}"
    return base


class FleetCampaignStore:
    def __init__(self, campaigns: list[dict] | None = None):
        self._campaigns: dict[str, dict] = {}
        seed = campaigns or [_default_campaign()]
        for item in seed:
            self.save_campaign(item)

    def list_campaigns(self) -> list[dict]:
        return [deepcopy(item) for item in self._campaigns.values()]

    def save_campaign(self, campaign: dict) -> dict:
        merged = deepcopy(campaign)
        merged.setdefault("status", "draft")
        merged.setdefault("slot_policy", "inactive_only")
        merged.setdefault("target_vehicle", (merged.get("target_vehicles") or ["VEHICLE_001"])[0])
        merged.setdefault("target_ecu", (merged.get("target_ecus") or ["gateway-primary"])[0])
        if not merged.get("package_hash"):
            merged["package_hash"] = f"sha256:{stable_json_hash({'campaign_id': merged['campaign_id'], 'target_version': merged.get('target_version')})}"
        merged.setdefault("ciphertext_chunk_hashes", [f"sha256:{stable_json_hash({'campaign_id': merged['campaign_id'], 'type': 'cipher', 'index': 0})}"])
        merged.setdefault("plaintext_chunk_hashes", [f"sha256:{stable_json_hash({'campaign_id': merged['campaign_id'], 'type': 'plain', 'index': 0})}"])
        merged.setdefault("merkle_root", f"sha256:{stable_json_hash(merged['plaintext_chunk_hashes'])}")
        self._campaigns[merged["campaign_id"]] = merged
        return deepcopy(merged)

    def get_campaign(self, campaign_id: str) -> dict | None:
        campaign = self._campaigns.get(campaign_id)
        return deepcopy(campaign) if campaign else None

    def start_campaign(self, campaign_id: str) -> dict | None:
        return self._set_status(campaign_id, "active")

    def pause_campaign(self, campaign_id: str) -> dict | None:
        return self._set_status(campaign_id, "paused")

    def revoke_campaign(self, campaign_id: str) -> dict | None:
        campaign = self._campaigns.get(campaign_id)
        if not campaign:
            return None
        campaign["revoked"] = True
        campaign["status"] = "revoked"
        return deepcopy(campaign)

    def build_manifest(self, campaign_id: str) -> dict | None:
        campaign = self.get_campaign(campaign_id)
        if not campaign:
            return None
        keys = [
            "campaign_id",
            "target_ecu",
            "slot_policy",
            "package_type",
            "base_version",
            "target_version",
            "publisher_id",
            "target_vehicle",
            "valid_from",
            "valid_until",
            "revoked",
            "package_hash",
            "ciphertext_chunk_hashes",
            "plaintext_chunk_hashes",
            "merkle_root",
        ]
        manifest = {key: campaign.get(key) for key in keys}
        manifest["campaign_strategy"] = campaign.get("strategy", "direct")
        return manifest

    def get_chunk(self, campaign_id: str, chunk_index: int) -> dict | None:
        campaign = self.get_campaign(campaign_id)
        if not campaign:
            return None
        hashes = campaign.get("plaintext_chunk_hashes", [])
        if chunk_index < 0 or chunk_index >= len(hashes):
            return None
        return {
            "campaign_id": campaign_id,
            "chunk_index": chunk_index,
            "chunk_hash": hashes[chunk_index],
            "content": f"chunk-{chunk_index}-for-{campaign_id}",
        }

    def get_key_grant(self, campaign_id: str, vehicle_id: str) -> dict:
        campaign = self.get_campaign(campaign_id)
        if not campaign:
            return {"authorized": False, "reason": "campaign_not_found"}
        if vehicle_id not in campaign.get("target_vehicles", []):
            return {"authorized": False, "reason": "vehicle_not_authorized"}
        return {"authorized": True, "key_grant": f"grant-{campaign_id}-{vehicle_id}", "reason": "authorized"}

    def get_active_campaign_for_vehicle(self, vehicle_id: str) -> dict | None:
        for campaign in self._campaigns.values():
            if vehicle_id not in campaign.get("target_vehicles", []):
                continue
            if campaign.get("revoked"):
                continue
            if campaign.get("status") not in {"draft", "active"}:
                continue
            return deepcopy(campaign)
        return None

    def is_expired(self, campaign: dict) -> bool:
        valid_until = campaign.get("valid_until")
        return bool(valid_until and _parse_utc(valid_until) < _utc_now())

    def _set_status(self, campaign_id: str, status: str) -> dict | None:
        campaign = self._campaigns.get(campaign_id)
        if not campaign:
            return None
        campaign["status"] = status
        return deepcopy(campaign)
