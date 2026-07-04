from dataclasses import dataclass

@dataclass
class ServiceStatus:
    service: str
    healthy: bool
    maturity: str
    message: str
