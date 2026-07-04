from dataclasses import dataclass, field
from typing import Any

@dataclass
class ServiceCheck:
    name: str
    status: str
    reason: str
    details: dict[str, Any] = field(default_factory=dict)
