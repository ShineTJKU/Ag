from dataclasses import dataclass

@dataclass
class ChainReceipt:
    tx_hash: str
    block_number: int | None
    contract_address: str | None
    chain_id: int
