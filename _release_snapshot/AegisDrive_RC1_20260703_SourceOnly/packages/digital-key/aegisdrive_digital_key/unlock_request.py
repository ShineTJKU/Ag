from dataclasses import dataclass

@dataclass
class UnlockRequest:
    key_id: str
    nonce: str
    signature: str
