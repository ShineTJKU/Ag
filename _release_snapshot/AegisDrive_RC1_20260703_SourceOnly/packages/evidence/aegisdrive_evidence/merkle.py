import hashlib
from typing import List, Optional

def sha256(data: str | bytes) -> str:
    if isinstance(data, str):
        data = data.encode()
    return hashlib.sha256(data).hexdigest()

def merkle_root(items: List[str]) -> Optional[str]:
    """计算 Merkle Tree 根哈希。"""
    if not items:
        return None
    
    # 单节点直接哈希
    if len(items) == 1:
        return sha256(items[0])
    
    hashes = [sha256(item) for item in items]
    
    while len(hashes) > 1:
        if len(hashes) % 2 == 1:
            hashes.append(hashes[-1])  # 奇数节点复制最后一个
        
        next_level = []
        for i in range(0, len(hashes), 2):
            combined = hashes[i] + hashes[i + 1]
            next_level.append(sha256(combined))
        hashes = next_level
    
    return hashes[0] if hashes else None


def merkle_proof(items: List[str], index: int) -> dict:
    """为指定索引的节点生成 Merkle proof。"""
    if not items or index < 0 or index >= len(items):
        return {"valid": False, "reason": "invalid index"}
    
    hashes = [sha256(item) for item in items]
    root = merkle_root(items)
    proof = []
    idx = index
    
    while len(hashes) > 1:
        if len(hashes) % 2 == 1:
            hashes.append(hashes[-1])
        
        sibling_idx = idx + 1 if idx % 2 == 0 else idx - 1
        if sibling_idx < len(hashes):
            proof.append({"position": "left" if sibling_idx < idx else "right", "hash": hashes[sibling_idx]})
        
        idx = idx // 2
        next_level = []
        for i in range(0, len(hashes), 2):
            combined = hashes[i] + hashes[i + 1]
            next_level.append(sha256(combined))
        hashes = next_level
    
    return {"root": root, "proof": proof, "index": index, "valid": True}


def verify_merkle_proof(leaf: str, proof: list, root: str) -> bool:
    """验证 Merkle proof。"""
    current = sha256(leaf)
    for step in proof:
        if step["position"] == "left":
            current = sha256(step["hash"] + current)
        else:
            current = sha256(current + step["hash"])
    return current == root
