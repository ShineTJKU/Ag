from __future__ import annotations

from copy import deepcopy


class ECUSlotSimulator:
    def __init__(self):
        self._ecus = {
            "gateway-primary": self._build_ecu("gateway-primary", "3.1.0"),
            "adas-domain": self._build_ecu("adas-domain", "2.4.0"),
            "body-domain": self._build_ecu("body-domain", "1.9.1"),
        }

    def _build_ecu(self, ecu_id: str, version: str) -> dict:
        return {
            "ecu_id": ecu_id,
            "active_slot": "A",
            "install_state": "idle",
            "latest_attestation": None,
            "latest_evidence_id": None,
            "anchor_status": "NONE",
            "failure_reason": None,
            "last_install_report": None,
            "slot_A": {
                "version": version,
                "bootable": True,
                "last_boot_status": "OK",
                "package_hash": None,
            },
            "slot_B": {
                "version": None,
                "bootable": False,
                "last_boot_status": "EMPTY",
                "package_hash": None,
            },
        }

    def list_ecus(self) -> list[dict]:
        return [self.get_slot_state(ecu_id) for ecu_id in self._ecus]

    def get_ecu(self, ecu_id: str) -> dict | None:
        ecu = self._ecus.get(ecu_id)
        return deepcopy(ecu) if ecu else None

    def mark_state(self, ecu_id: str, install_state: str, failure_reason: str | None = None) -> dict:
        ecu = self._ecus[ecu_id]
        ecu["install_state"] = install_state
        ecu["failure_reason"] = failure_reason
        return self.get_slot_state(ecu_id)

    def stage_to_inactive_slot(self, ecu_id: str, target_version: str, package_hash: str) -> dict:
        ecu = self._ecus[ecu_id]
        inactive_slot = "B" if ecu["active_slot"] == "A" else "A"
        slot = ecu[f"slot_{inactive_slot}"]
        slot["version"] = target_version
        slot["bootable"] = True
        slot["last_boot_status"] = "STAGED"
        slot["package_hash"] = package_hash
        ecu["install_state"] = "staged_to_inactive_slot"
        ecu["failure_reason"] = None
        return self.get_slot_state(ecu_id)

    def activate_inactive_slot(self, ecu_id: str, boot_success: bool = True) -> dict:
        ecu = self._ecus[ecu_id]
        current_active = ecu["active_slot"]
        inactive_slot = "B" if current_active == "A" else "A"
        inactive = ecu[f"slot_{inactive_slot}"]
        active = ecu[f"slot_{current_active}"]
        ecu["install_state"] = "activation_pending"
        if boot_success and inactive.get("bootable"):
            ecu["active_slot"] = inactive_slot
            inactive["last_boot_status"] = "OK"
            active["last_boot_status"] = "ROLLBACK_READY"
            ecu["install_state"] = "activated"
            ecu["failure_reason"] = None
        else:
            inactive["last_boot_status"] = "BOOT_FAILED"
            ecu["install_state"] = "boot_failed"
            ecu["failure_reason"] = "boot_failed"
        return self.get_slot_state(ecu_id)

    def rollback(self, ecu_id: str) -> dict:
        ecu = self._ecus[ecu_id]
        active_slot = ecu["active_slot"]
        inactive_slot = "B" if active_slot == "A" else "A"
        current = ecu[f"slot_{active_slot}"]
        inactive = ecu[f"slot_{inactive_slot}"]
        rollback_slot = active_slot
        if current.get("last_boot_status") not in {"OK", "ROLLBACK_READY"} and inactive.get("version"):
            rollback_slot = inactive_slot
        ecu["active_slot"] = rollback_slot
        ecu[f"slot_{rollback_slot}"]["last_boot_status"] = "OK"
        inactive["last_boot_status"] = "ROLLED_BACK"
        ecu["install_state"] = "rollback_done"
        ecu["failure_reason"] = "boot_failed"
        return self.get_slot_state(ecu_id)

    def attach_attestation(self, ecu_id: str, attestation: str, evidence_id: str, anchor_status: str) -> dict:
        ecu = self._ecus[ecu_id]
        ecu["latest_attestation"] = attestation
        ecu["latest_evidence_id"] = evidence_id
        ecu["anchor_status"] = anchor_status
        ecu["install_state"] = "install_attested"
        ecu["last_install_report"] = {
            "latest_attestation": attestation,
            "latest_evidence_id": evidence_id,
            "anchor_status": anchor_status,
        }
        return self.get_slot_state(ecu_id)

    def set_evidence_pending(self, ecu_id: str, evidence_id: str) -> dict:
        ecu = self._ecus[ecu_id]
        ecu["latest_evidence_id"] = evidence_id
        ecu["anchor_status"] = "PENDING"
        ecu["install_state"] = "evidence_pending"
        return self.get_slot_state(ecu_id)

    def anchor_evidence(self, ecu_id: str) -> dict:
        ecu = self._ecus[ecu_id]
        ecu["anchor_status"] = "ANCHORED"
        ecu["install_state"] = "evidence_anchored"
        return self.get_slot_state(ecu_id)

    def get_slot_state(self, ecu_id: str) -> dict:
        ecu = self.get_ecu(ecu_id)
        if not ecu:
            return {}
        slot_a = ecu["slot_A"]
        slot_b = ecu["slot_B"]
        return {
            "status": "ok",
            "vehicle_id": "VEHICLE_001",
            "ecu_id": ecu_id,
            "active_slot": ecu["active_slot"],
            "slot_A_version": slot_a.get("version"),
            "slot_B_version": slot_b.get("version"),
            "install_state": ecu["install_state"],
            "last_boot_status": ecu[f"slot_{ecu['active_slot']}"]["last_boot_status"],
            "latest_attestation": ecu.get("latest_attestation"),
            "latest_evidence_id": ecu.get("latest_evidence_id"),
            "anchor_status": ecu.get("anchor_status"),
            "failure_reason": ecu.get("failure_reason"),
            "slot_A": deepcopy(slot_a),
            "slot_B": deepcopy(slot_b),
        }
