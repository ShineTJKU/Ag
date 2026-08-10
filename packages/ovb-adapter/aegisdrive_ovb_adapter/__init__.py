"""aegisdrive_ovb_adapter - the OpenVehicleBench production adapter for
AegisDrive (G2-M13).

This package is the ONLY AegisDrive <-> OpenVehicleBench integration
boundary. It consumes the frozen OVB Runtime API v1 C ABI and exposes
semantic operations (vehicle sessions, VSS signals, diagnostics, traffic,
record/replay, results, evidence) to AegisDrive application modules.
"""

from .adapter import OpenVehicleBenchAdapter
from .config import OvbAdapterConfig, TopologyConfig, UdsEndpointConfig, load_config
from .errors import (
    BackendUnavailableError,
    ConfigurationError,
    OperationResult,
    OvbAdapterError,
    SignalNotMappedError,
    UdsDiagnosticResult,
    VersionUnsupportedError,
)
from .mapping import MappedSignal, SignalMapping
from .ovb_capi import OvbCapi, OvbCapiError

__all__ = [
    "OpenVehicleBenchAdapter",
    "OvbAdapterConfig",
    "TopologyConfig",
    "UdsEndpointConfig",
    "load_config",
    "OperationResult",
    "UdsDiagnosticResult",
    "BackendUnavailableError",
    "ConfigurationError",
    "OvbAdapterError",
    "SignalNotMappedError",
    "VersionUnsupportedError",
    "MappedSignal",
    "SignalMapping",
    "OvbCapi",
    "OvbCapiError",
]
