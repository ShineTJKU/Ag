import json
import logging
import sys
from aegisdrive_core.time_utils import utc_now_iso

def get_logger(service: str) -> logging.Logger:
    logger = logging.getLogger(service)
    if logger.handlers:
        return logger
    handler = logging.StreamHandler(sys.stdout)
    handler.setFormatter(logging.Formatter("%(message)s"))
    logger.addHandler(handler)
    logger.setLevel(logging.INFO)
    logger.propagate = False
    return logger

def log_event(logger: logging.Logger, service: str, event: str, message: str, request_id: str = "system", trace_id: str = "trace-local", level: str = "INFO", **extra):
    payload = {
        "timestamp": utc_now_iso(),
        "level": level,
        "service": service,
        "request_id": request_id,
        "trace_id": trace_id,
        "event": event,
        "message": message,
    }
    payload.update(extra)
    logger.info(json.dumps(payload, ensure_ascii=True))
