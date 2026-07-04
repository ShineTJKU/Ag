import time
import threading
from typing import Optional

class IdentityCache:
    """带 TTL 的身份缓存。"""
    
    def __init__(self, ttl_seconds: int = 300):
        self._ttl = ttl_seconds
        self._cache: dict[str, dict] = {}
        self._lock = threading.Lock()
        self._hits = 0
        self._misses = 0
    
    def get(self, entity_id: str) -> Optional[dict]:
        """获取缓存的身份信息。"""
        with self._lock:
            entry = self._cache.get(entity_id)
            if entry and time.time() - entry["cached_at"] <= self._ttl:
                self._hits += 1
                return entry["data"]
            self._misses += 1
            if entry:
                del self._cache[entity_id]
        return None
    
    def set(self, entity_id: str, data: dict) -> None:
        """缓存身份信息。"""
        with self._lock:
            self._cache[entity_id] = {"data": data, "cached_at": time.time()}
    
    def invalidate(self, entity_id: str) -> None:
        """使缓存失效。"""
        with self._lock:
            self._cache.pop(entity_id, None)
    
    def stats(self) -> dict:
        """返回缓存统计信息。"""
        with self._lock:
            total = self._hits + self._misses
            return {
                "size": len(self._cache),
                "hits": self._hits,
                "misses": self._misses,
                "hit_rate": round(self._hits / total * 100, 1) if total > 0 else 0.0,
                "ttl_seconds": self._ttl,
            }
    
    def clear(self) -> None:
        with self._lock:
            self._cache.clear()
            self._hits = 0
            self._misses = 0

# 全局默认实例
default_cache = IdentityCache()
