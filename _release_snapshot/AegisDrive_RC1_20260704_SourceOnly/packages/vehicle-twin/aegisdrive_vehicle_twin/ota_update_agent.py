from __future__ import annotations

from copy import deepcopy
from dataclasses import dataclass
import uuid

import requests

from aegisdrive_core.hash_utils import stable_json_hash

from .models import EvidenceEvent, InstallReport


class GatewayUnavailableError(RuntimeError):
    pass


class GatewayDecisionClient:
    def verify_install(self, payload: dict) -> dict:
        raise NotImplementedError


@dataclass
class HttpGatewayDecisionClient(GatewayDecisionClient):
    gateway_url: str

    def verify_install(self, payload: dict) -> dict:
        if not self.gateway_url:
            raise GatewayUnavailableError("gateway_url_missing")
        try:
            response = requests.post(
                self.gateway_url.rstrip("/") + "/api/v1/gateway/ota/verify-install",
                json=payload,
                timeout=5,
            )
            response.raise_for_status()
            data = response.json()
            return data.get("data", data)
        except Exception as exc:
            raise GatewayUnavailableError(str(exc)) from exc


class OTAUpdateAgent:
    def __init__(self, runtime, campaign_store, gateway_client: GatewayDecisionClient):
        self.runtime = runtime
        self.campaign_store = campaign_store
        self.gateway_client = gateway_client
        self._downloads: dict[str, dict] = {}
        self._events: dict[str, EvidenceEvent] = {}

    def check_campaign(self, vehicle_id: str) -> dict:
        campaign = self.campaign_store.get_active_campaign_for_vehicle(vehicle_id)
        if not campaign:
            self.runtime.update_campaign_state(vehicle_id, None, "idle")
            return {"status": "no_campaign", "vehicle_id": vehicle_id}
        self.runtime.update_campaign_state(vehicle_id, campaign["campaign_id"], "campaign_detected")
        self.runtime.ecu_simulator.mark_state(campaign["target_ecu"], "campaign_detected")
        return {"status": "campaign_detected", "vehicle_id": vehicle_id, "campaign": campaign}

    def download_manifest(self, vehicle_id: str, campaign_id: str) -> dict:
        manifest = self.campaign_store.build_manifest(campaign_id)
        self._downloads.setdefault(vehicle_id, {})["manifest"] = manifest
        target_ecu = manifest["target_ecu"]
        self.runtime.ecu_simulator.mark_state(target_ecu, "manifest_downloaded")
        self.runtime.update_campaign_state(vehicle_id, campaign_id, "manifest_downloaded")
        return {"status": "manifest_downloaded", "vehicle_id": vehicle_id, "campaign_id": campaign_id, "manifest": manifest}

    def download_chunks(self, vehicle_id: str, campaign_id: str) -> dict:
        manifest = self._downloads.setdefault(vehicle_id, {}).get("manifest") or self.campaign_store.build_manifest(campaign_id)
        chunks = [self.campaign_store.get_chunk(campaign_id, index) for index, _ in enumerate(manifest.get("plaintext_chunk_hashes", []))]
        self._downloads[vehicle_id]["chunks"] = chunks
        target_ecu = manifest["target_ecu"]
        self.runtime.ecu_simulator.mark_state(target_ecu, "chunks_downloaded")
        self.runtime.update_campaign_state(vehicle_id, campaign_id, "chunks_downloaded")
        return {"status": "chunks_downloaded", "vehicle_id": vehicle_id, "campaign_id": campaign_id, "chunks": chunks}

    def install(self, vehicle_id: str, campaign_id: str) -> dict:
        campaign = self.campaign_store.get_campaign(campaign_id)
        if not campaign:
            return {"status": "campaign_not_found", "vehicle_id": vehicle_id, "campaign_id": campaign_id}
        manifest = self._downloads.setdefault(vehicle_id, {}).get("manifest") or self.campaign_store.build_manifest(campaign_id)
        ecu_state = self.runtime.ecu_simulator.get_slot_state(campaign["target_ecu"])
        payload = {
            "request_id": f"req-ota-{uuid.uuid4().hex[:8]}",
            "trace_id": f"trace-{uuid.uuid4().hex[:8]}",
            "vehicle_id": vehicle_id,
            "gateway_id": self.runtime.get_vehicle(vehicle_id)["gateway_id"],
            "input_source": "VEHICLE_TWIN",
            "input_protocol": "VEHICLE_TWIN_EVENT",
            "campaign": {
                "campaign_id": campaign["campaign_id"],
                "target_ecu": campaign["target_ecu"],
                "package_type": campaign["package_type"],
                "base_version": campaign["base_version"],
                "target_version": campaign["target_version"],
                "publisher_id": campaign["publisher_id"],
                "valid_until": campaign["valid_until"],
                "revoked": campaign["revoked"],
            },
            "manifest": {
                "package_hash": manifest["package_hash"],
                "merkle_root": manifest["merkle_root"],
                "ciphertext_chunk_hashes": manifest["ciphertext_chunk_hashes"],
                "plaintext_chunk_hashes": manifest["plaintext_chunk_hashes"],
            },
            "ecu_state": {
                "ecu_id": campaign["target_ecu"],
                "active_slot": ecu_state["active_slot"],
                "current_version": ecu_state[f"slot_{ecu_state['active_slot']}_version"],
            },
        }
        try:
            decision = self.gateway_client.verify_install(payload)
        except GatewayUnavailableError as exc:
            self.runtime.ecu_simulator.mark_state(campaign["target_ecu"], "gateway_unavailable", str(exc))
            self.runtime.update_gateway_decision(vehicle_id, "UNAVAILABLE", str(exc))
            return {"status": "gateway_unavailable", "vehicle_id": vehicle_id, "campaign_id": campaign_id, "failure_reason": str(exc)}

        if decision.get("decision") != "ALLOW":
            self.runtime.ecu_simulator.mark_state(campaign["target_ecu"], "gateway_rejected", decision.get("failure_reason"))
            self.runtime.update_gateway_decision(vehicle_id, decision.get("decision", "REJECT"), decision.get("failure_reason"))
            return {
                "status": "gateway_rejected",
                "vehicle_id": vehicle_id,
                "campaign_id": campaign_id,
                "failure_reason": decision.get("failure_reason"),
                "evidence_id": decision.get("evidence_id"),
            }

        staged = self.runtime.ecu_simulator.stage_to_inactive_slot(campaign["target_ecu"], campaign["target_version"], manifest["package_hash"])
        self.runtime.ecu_simulator.mark_state(campaign["target_ecu"], "gateway_verified")
        self.runtime.ecu_simulator.mark_state(campaign["target_ecu"], "staged_to_inactive_slot")
        self.runtime.update_gateway_decision(vehicle_id, "ALLOW", None)
        evidence_id = decision.get("evidence_id") or f"evd-{uuid.uuid4().hex[:8]}"
        self.runtime.ecu_simulator.set_evidence_pending(campaign["target_ecu"], evidence_id)
        return {
            "status": "staged_to_inactive_slot",
            "vehicle_id": vehicle_id,
            "campaign_id": campaign_id,
            "ecu_id": campaign["target_ecu"],
            "slot_state": staged,
            "evidence_id": evidence_id,
            "anchor_status": decision.get("anchor_status", "PENDING"),
        }

    def activate(self, vehicle_id: str, ecu_id: str, boot_success: bool = True) -> dict:
        slot_state = self.runtime.ecu_simulator.activate_inactive_slot(ecu_id, boot_success=boot_success)
        if not boot_success:
            slot_state = self.runtime.ecu_simulator.rollback(ecu_id)
            rollback_event = self._emit_event("rollback", vehicle_id, ecu_id, slot_state)
            return {
                "status": "rollback_done",
                "vehicle_id": vehicle_id,
                "ecu_id": ecu_id,
                "slot_state": slot_state,
                "evidence": rollback_event.to_dict(),
            }
        install_event = self._emit_event("install_attestation", vehicle_id, ecu_id, slot_state)
        attestation = f"attestation:{stable_json_hash({'vehicle_id': vehicle_id, 'ecu_id': ecu_id, 'version': slot_state['slot_B_version'] or slot_state['slot_A_version']})}"
        slot_state = self.runtime.ecu_simulator.attach_attestation(ecu_id, attestation, install_event.evidence_id, install_event.anchor_status)
        self.runtime.ecu_simulator.anchor_evidence(ecu_id)
        return {
            "status": "activated",
            "vehicle_id": vehicle_id,
            "ecu_id": ecu_id,
            "slot_state": slot_state,
            "evidence": install_event.to_dict(),
        }

    def report(self, vehicle_id: str, campaign_id: str, ecu_id: str) -> dict:
        slot_state = self.runtime.ecu_simulator.get_slot_state(ecu_id)
        report = InstallReport(
            vehicle_id=vehicle_id,
            campaign_id=campaign_id,
            ecu_id=ecu_id,
            status=slot_state["install_state"],
            active_slot=slot_state["active_slot"],
            installed_version=slot_state[f"slot_{slot_state['active_slot']}_version"],
            latest_attestation=slot_state["latest_attestation"],
            latest_evidence_id=slot_state["latest_evidence_id"],
            anchor_status=slot_state["anchor_status"],
            failure_reason=slot_state["failure_reason"],
        )
        self.runtime.attach_report(vehicle_id, report.to_dict())
        return {"status": "report_generated", "report": report.to_dict()}

    def _emit_event(self, event_type: str, vehicle_id: str, ecu_id: str, slot_state: dict) -> EvidenceEvent:
        evidence_id = f"evd-{uuid.uuid4().hex[:8]}"
        event = EvidenceEvent(
            evidence_id=evidence_id,
            event_type=event_type,
            anchor_status="PENDING",
            detail={
                "vehicle_id": vehicle_id,
                "ecu_id": ecu_id,
                "active_slot": slot_state["active_slot"],
                "installed_version": slot_state[f"slot_{slot_state['active_slot']}_version"],
            },
        )
        self._events[evidence_id] = event
        return event
