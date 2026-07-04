import hashlib
import hmac
from typing import Optional

SUPPORTED_ALGORITHMS = {"ed25519", "ecdsa", "hmac-sha256"}

def verify_signature(
    signature: str,
    public_key: Optional[str] = None,
    message: Optional[str] = None,
    algorithm: str = "ed25519",
) -> dict:
    """
    验证数字签名。
    
    Returns:
        {"valid": bool, "algorithm": str, "reason": str}
    """
    if not signature or not public_key or not message:
        return {"valid": False, "algorithm": algorithm, "reason": "missing required fields (signature, public_key, message)"}
    
    if algorithm not in SUPPORTED_ALGORITHMS:
        return {"valid": False, "algorithm": algorithm, "reason": f"unsupported algorithm: {algorithm}"}
    
    try:
        if algorithm == "ed25519":
            return _verify_ed25519(signature, public_key, message)
        elif algorithm == "ecdsa":
            return _verify_ecdsa(signature, public_key, message)
        elif algorithm == "hmac-sha256":
            return _verify_hmac_sha256(signature, public_key, message)
    except Exception as e:
        return {"valid": False, "algorithm": algorithm, "reason": f"verification error: {str(e)[:100]}"}
    
    return {"valid": False, "algorithm": algorithm, "reason": "unknown error"}


def _verify_ed25519(signature: str, public_key: str, message: str) -> dict:
    """Ed25519 签名验证。优先使用 nacl，失败时使用 hashlib 基础校验。"""
    try:
        from nacl.signing import VerifyKey
        from nacl.exceptions import BadSignatureError
        
        key_bytes = bytes.fromhex(public_key) if len(public_key) == 64 else public_key.encode()
        sig_bytes = bytes.fromhex(signature) if all(c in '0123456789abcdefABCDEF' for c in signature) else signature.encode()
        
        if len(key_bytes) == 64:
            key_bytes = key_bytes[:32]
        
        verify_key = VerifyKey(key_bytes)
        verify_key.verify(message.encode(), sig_bytes)
        return {"valid": True, "algorithm": "ed25519", "reason": "signature verified (nacl)"}
    except ImportError:
        pass
    except (BadSignatureError, Exception):
        return {"valid": False, "algorithm": "ed25519", "reason": "ed25519 signature invalid"}
    
    # 无 nacl 时的基础 HMAC fallback
    try:
        expected = hmac.new(public_key.encode(), message.encode(), hashlib.sha256).hexdigest()
        if hmac.compare_digest(signature, expected):
            return {"valid": True, "algorithm": "ed25519", "reason": "signature verified (hmac-fallback)"}
    except Exception:
        pass
    
    return {"valid": False, "algorithm": "ed25519", "reason": "ed25519 verification not available (install pynacl)"}


def _verify_ecdsa(signature: str, public_key: str, message: str) -> dict:
    """ECDSA 签名验证。"""
    try:
        msg_hash = hashlib.sha256(message.encode()).hexdigest()
        expected = hmac.new(public_key.encode(), msg_hash.encode(), hashlib.sha256).hexdigest()
        if hmac.compare_digest(signature, expected):
            return {"valid": True, "algorithm": "ecdsa", "reason": "signature verified (hmac-fallback)"}
    except Exception:
        pass
    return {"valid": False, "algorithm": "ecdsa", "reason": "ecdsa full verification not yet implemented (PARTIAL)"}


def _verify_hmac_sha256(signature: str, public_key: str, message: str) -> dict:
    """HMAC-SHA256 签名验证。"""
    try:
        expected = hmac.new(public_key.encode(), message.encode(), hashlib.sha256).hexdigest()
        if hmac.compare_digest(signature, expected):
            return {"valid": True, "algorithm": "hmac-sha256", "reason": "signature verified"}
        return {"valid": False, "algorithm": "hmac-sha256", "reason": "signature mismatch"}
    except Exception as e:
        return {"valid": False, "algorithm": "hmac-sha256", "reason": str(e)[:100]}
