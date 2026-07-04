from dataclasses import dataclass

@dataclass
class AuthorizationModel:
    subject_id: str
    domain: str
    granted: bool
