import requests

class BesuClient:
    def __init__(self, rpc_url: str, timeout: int = 5):
        self.rpc_url = rpc_url
        self.timeout = timeout

    def rpc(self, method: str, params: list | None = None):
        try:
            response = requests.post(
                self.rpc_url,
                json={"jsonrpc": "2.0", "method": method, "params": params or [], "id": 1},
                timeout=self.timeout,
            )
            response.raise_for_status()
            return response.json().get("result")
        except requests.RequestException:
            return None

    def block_number(self) -> int | None:
        result = self.rpc("eth_blockNumber")
        return int(result, 16) if isinstance(result, str) and result.startswith("0x") else None

    def chain_id(self) -> int | None:
        result = self.rpc("eth_chainId")
        return int(result, 16) if isinstance(result, str) and result.startswith("0x") else None

    def tx_receipt(self, tx_hash: str) -> dict | None:
        return self.rpc("eth_getTransactionReceipt", [tx_hash])
