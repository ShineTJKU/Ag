import os
import json
import urllib.request
import urllib.error
from typing import Optional

def _rpc_call(method: str, params: list) -> dict:
    """执行 JSON-RPC 调用。"""
    rpc_url = os.environ.get("AEGIS_CHAIN_RPC_URL", "http://127.0.0.1:8545")
    payload = json.dumps({"jsonrpc": "2.0", "method": method, "params": params, "id": 1}).encode()
    try:
        req = urllib.request.Request(rpc_url, data=payload, headers={"Content-Type": "application/json"})
        with urllib.request.urlopen(req, timeout=10) as resp:
            return json.loads(resp.read())
    except urllib.error.URLError as e:
        return {"error": {"message": f"RPC_UNAVAILABLE: {str(e)[:100]}"}}
    except Exception as e:
        return {"error": {"message": f"RPC_ERROR: {str(e)[:100]}"}}


def query_transaction(tx_hash: str) -> dict:
    """查询交易详情。"""
    if not tx_hash or not tx_hash.startswith("0x"):
        return {"status": "VALIDATION_ERROR", "message": "invalid tx_hash format"}
    
    result = _rpc_call("eth_getTransactionByHash", [tx_hash])
    if "error" in result:
        return {"status": "RPC_UNAVAILABLE" if "UNAVAILABLE" in str(result["error"]) else "RPC_ERROR",
                "message": result["error"].get("message", str(result["error"]))}
    
    tx = result.get("result")
    if not tx:
        return {"status": "NOT_FOUND", "message": "transaction not found on chain"}
    
    return {"status": "FOUND", "transaction": tx}


def query_receipt(tx_hash: str) -> dict:
    """查询交易回执。"""
    if not tx_hash or not tx_hash.startswith("0x"):
        return {"status": "VALIDATION_ERROR", "message": "invalid tx_hash format"}
    
    result = _rpc_call("eth_getTransactionReceipt", [tx_hash])
    if "error" in result:
        return {"status": "RPC_UNAVAILABLE" if "UNAVAILABLE" in str(result["error"]) else "RPC_ERROR",
                "message": result["error"].get("message", str(result["error"]))}
    
    receipt = result.get("result")
    if not receipt:
        return {"status": "NOT_FOUND", "message": "receipt not found on chain"}
    
    return {"status": "FOUND", "receipt": receipt}


def query_chain_id() -> dict:
    """查询链 ID。"""
    result = _rpc_call("eth_chainId", [])
    if "error" in result:
        return {"status": "RPC_UNAVAILABLE" if "UNAVAILABLE" in str(result["error"]) else "RPC_ERROR",
                "chain_id": None}
    return {"status": "OK", "chain_id": result.get("result")}
