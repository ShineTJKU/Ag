from pathlib import Path
from aegisdrive_chain.besu_client import BesuClient
from aegisdrive_chain.contract_addresses import load_contract_addresses

def get_chain_status(root: Path, rpc_url: str, chain_id: int) -> dict:
    client = BesuClient(rpc_url)
    block = client.block_number()
    rpc_chain_id = client.chain_id()
    addresses = load_contract_addresses(root)
    contracts = addresses.get("contracts", {}) if isinstance(addresses, dict) else {}
    evidence_anchor_contract = contracts.get("GatewayEvidenceAnchorRegistry") or addresses.get("GatewayEvidenceAnchorRegistry")
    return {
        "chain_id": rpc_chain_id or chain_id,
        "connected": block is not None,
        "latest_block": block,
        "contracts_loaded": bool(addresses),
        "contract_count": len(addresses),
        "contract_addresses_loaded": bool(contracts or addresses),
        "evidence_anchor_contract": evidence_anchor_contract,
        "rpc_endpoint_source": "configured" if rpc_url else "unset",
        "maturity": "IMPLEMENTED",
    }
