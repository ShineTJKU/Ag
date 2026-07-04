from pathlib import Path
from aegisdrive_core.json_utils import read_json

def load_contract_addresses(root: Path) -> dict:
    return read_json(root / "configs" / "chain" / "contract_addresses.besu.json", default={})
