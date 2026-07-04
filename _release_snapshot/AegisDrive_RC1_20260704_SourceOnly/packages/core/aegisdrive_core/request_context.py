import uuid
from dataclasses import dataclass, field
from aegisdrive_core.time_utils import utc_now_iso

@dataclass
class RequestContext:
    request_id: str = field(default_factory=lambda: f"req-{uuid.uuid4().hex[:12]}")
    trace_id: str = field(default_factory=lambda: f"trace-{uuid.uuid4().hex[:12]}")
    timestamp: str = field(default_factory=utc_now_iso)
