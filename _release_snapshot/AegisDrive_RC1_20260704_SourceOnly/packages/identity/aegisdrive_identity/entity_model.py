from dataclasses import dataclass

@dataclass
class EntityModel:
    entity_id: str
    entity_type: str
    permissions: list[str]
    revoked: bool = False
    trust_score: int = 100
