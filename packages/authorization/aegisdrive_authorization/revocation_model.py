from dataclasses import dataclass

@dataclass
class RevocationModel:
    subject_id: str
    reason: str
