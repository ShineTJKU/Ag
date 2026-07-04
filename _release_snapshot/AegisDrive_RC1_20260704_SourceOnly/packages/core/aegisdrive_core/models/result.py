from dataclasses import dataclass, field
from typing import Any

@dataclass
class DecisionResult:
    decision: str
    reason: str
    evidence_id: str | None = None
    tx_hash: str | None = None
    block_number: int | None = None
    details: dict[str, Any] = field(default_factory=dict)
