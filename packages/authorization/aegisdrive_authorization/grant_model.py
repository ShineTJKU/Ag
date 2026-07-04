from dataclasses import dataclass

@dataclass
class GrantModel:
    grant_id: str
    subject_id: str
    domain: str
