"""Explicit, reproducible configuration for the OpenVehicleBench adapter.

Business code never hard-codes CAN IDs, DBC paths, topology names, or
diagnostic endpoints. Everything is loaded from a JSON config file
(AEGIS_OVB_CONFIG) with per-key environment overrides. The default config
matches the frozen CR-020 runtime conventions (topology over
vcan_ovb_a/vcan_ovb_b, UDS endpoint 0x7E0/0x7E8).
"""

from __future__ import annotations

import json
import os
from dataclasses import dataclass, field
from typing import Any, Dict, Optional

from .errors import ConfigurationError

_DEFAULT_CONFIG_PATH = os.path.join(
    os.path.dirname(os.path.abspath(__file__)), "..", "..", "..",
    "packages", "ovb-adapter", "assets", "ovb_config.json",
)


@dataclass(frozen=True)
class TopologyConfig:
    route_id: str
    source_channel: str
    destination_channel: str
    ingress_interface: str
    egress_interface: str
    source_can_id: int


@dataclass(frozen=True)
class UdsEndpointConfig:
    tx_can_id: int
    rx_can_id: int
    is_extended: int = 0


@dataclass(frozen=True)
class OvbAdapterConfig:
    runtime_lib: str = "libovb_runtime_api_shared.so"
    api_version: int = 1
    dbc_path: str = ""
    dbc_id: str = "aegisdrive-v1"
    mapping_path: str = ""
    topology: TopologyConfig = field(
        default_factory=lambda: TopologyConfig(
            route_id="R1",
            source_channel="channel-a",
            destination_channel="channel-b",
            ingress_interface="vcan_ovb_a",
            egress_interface="vcan_ovb_b",
            source_can_id=0x7E0,
        )
    )
    uds_endpoint: UdsEndpointConfig = field(
        default_factory=lambda: UdsEndpointConfig(tx_can_id=0x7E0, rx_can_id=0x7E8)
    )
    trace_dir: str = ""

    def __post_init__(self) -> None:
        if not self.dbc_path:
            raise ConfigurationError("OVB DBC asset path is required (config: dbc_path)")
        if not os.path.isfile(self.dbc_path):
            raise ConfigurationError(
                f"OVB DBC asset not found at {self.dbc_path!r}"
            )
        if not self.mapping_path:
            raise ConfigurationError("VSS->OVB mapping file is required (config: mapping_path)")
        if not os.path.isfile(self.mapping_path):
            raise ConfigurationError(
                f"VSS->OVB mapping file not found at {self.mapping_path!r}"
            )
        if self.api_version != 1:
            raise ConfigurationError(
                f"unsupported OVB Runtime API version {self.api_version}; only v1 is supported"
            )


def _env_int(name: str, fallback: int) -> int:
    value = os.environ.get(name)
    if value is None or value == "":
        return fallback
    try:
        return int(value)
    except ValueError as exc:
        raise ConfigurationError(f"{name} must be an integer, got {value!r}") from exc


def load_config(config_path: Optional[str] = None) -> OvbAdapterConfig:
    path = config_path or os.environ.get("AEGIS_OVB_CONFIG") or _DEFAULT_CONFIG_PATH
    if not os.path.isfile(path):
        raise ConfigurationError(f"OVB adapter config file not found: {path}")

    with open(path, "r", encoding="utf-8") as stream:
        raw: Dict[str, Any] = json.load(stream)
    base_dir = os.path.dirname(os.path.abspath(path))

    def resolve(value: str) -> str:
        if not value or os.path.isabs(value):
            return value
        return os.path.abspath(os.path.join(base_dir, value))

    topology_raw = raw.get("topology", {})
    uds_raw = raw.get("uds_endpoint", {})

    runtime_lib = (
        os.environ.get("AEGIS_OVB_RUNTIME_LIB")
        or raw.get("runtime_lib")
        or "libovb_runtime_api_shared.so"
    )
    api_version = _env_int("AEGIS_OVB_API_VERSION", int(raw.get("api_version", 1)))
    dbc_path = resolve(
        os.environ.get("AEGIS_OVB_DBC_PATH") or raw.get("dbc_path") or ""
    )
    dbc_id = (
        os.environ.get("AEGIS_OVB_DBC_ID")
        or raw.get("dbc_id")
        or "aegisdrive-v1"
    )
    mapping_path = resolve(
        os.environ.get("AEGIS_OVB_MAPPING_PATH") or raw.get("mapping_path") or ""
    )

    config = OvbAdapterConfig(
        runtime_lib=runtime_lib,
        api_version=api_version,
        dbc_path=dbc_path,
        dbc_id=dbc_id,
        mapping_path=mapping_path,
        topology=TopologyConfig(
            route_id=os.environ.get("AEGIS_OVB_ROUTE_ID", topology_raw.get("route_id", "R1")),
            source_channel=os.environ.get(
                "AEGIS_OVB_SOURCE_CHANNEL", topology_raw.get("source_channel", "channel-a")
            ),
            destination_channel=os.environ.get(
                "AEGIS_OVB_DESTINATION_CHANNEL",
                topology_raw.get("destination_channel", "channel-b"),
            ),
            ingress_interface=os.environ.get(
                "AEGIS_OVB_INGRESS_INTERFACE",
                topology_raw.get("ingress_interface", "vcan_ovb_a"),
            ),
            egress_interface=os.environ.get(
                "AEGIS_OVB_EGRESS_INTERFACE",
                topology_raw.get("egress_interface", "vcan_ovb_b"),
            ),
            source_can_id=_env_int(
                "AEGIS_OVB_SOURCE_CAN_ID",
                int(topology_raw.get("source_can_id", "0x7E0"), 0),
            ),
        ),
        uds_endpoint=UdsEndpointConfig(
            tx_can_id=_env_int(
                "AEGIS_OVB_UDS_TX_CAN_ID", int(uds_raw.get("tx_can_id", "0x7E0"), 0)
            ),
            rx_can_id=_env_int(
                "AEGIS_OVB_UDS_RX_CAN_ID", int(uds_raw.get("rx_can_id", "0x7E8"), 0)
            ),
            is_extended=_env_int("AEGIS_OVB_UDS_IS_EXTENDED", int(uds_raw.get("is_extended", 0))),
        ),
        trace_dir=resolve(os.environ.get("AEGIS_OVB_TRACE_DIR", raw.get("trace_dir", ""))),
    )
    return config
