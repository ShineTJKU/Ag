import time
import threading
from collections import OrderedDict
from typing import Optional

class NonceStore:
    """防重放 nonce 存储，支持 TTL 自动过期。"""
    
    def __init__(self, ttl_seconds: int = 300, max_size: int = 10000):
        self._ttl = ttl_seconds
        self._max_size = max_size
        self._store: OrderedDict[str, float] = OrderedDict()
        self._lock = threading.Lock()
    
    def check_and_add(self, nonce: str) -> bool:
        """检查 nonce 是否已存在。如果不存在则添加并返回 True（允许），否则返回 False（拒绝）。"""
        self._evict_expired()
        with self._lock:
            if nonce in self._store:
                return False
            self._store[nonce] = time.time()
            if len(self._store) > self._max_size:
                self._store.popitem(last=False)
            return True
    
    def is_valid(self, nonce: str) -> bool:
        """检查 nonce 是否存在且未过期。"""
        self._evict_expired()
        with self._lock:
            if nonce in self._store:
                if time.time() - self._store[nonce] <= self._ttl:
                    return True
        return False
    
    def add(self, nonce: str) -> None:
        """添加 nonce。"""
        with self._lock:
            self._store[nonce] = time.time()
            if len(self._store) > self._max_size:
                self._store.popitem(last=False)
    
    def _evict_expired(self) -> None:
        """清理过期 nonce。"""
        with self._lock:
            now = time.time()
            expired = [k for k, v in self._store.items() if now - v > self._ttl]
            for k in expired:
                del self._store[k]
    
    def clear(self) -> None:
        """清空所有 nonce。"""
        with self._lock:
            self._store.clear()

# 全局默认实例
default_store = NonceStore()
