"""V2X 候选池，声誉加权 BFT 投票（REFERENCE MODEL — 非生产运行时）。

本模块是 V2X 候选池的算法参考实现。生产权威实现由 Go v2x-worker 的
CandidatePool（apps/cloud-workers-go/internal/v2x/policy.go）承担。
本 Python 包仅用于算法验证、pytest 测试基准和 golden case 对齐。

改进点：
- 投票时携带声誉分数作为权重
- 达到加权阈值（而非简单计数）才确认
- 支持配置阈值
- TTL 过期清理
- 防止同一 source 重复投票
"""

import time
from typing import Optional


class CandidatePool:
    """声誉加权的 V2X 候选事件池。"""

    DEFAULT_THRESHOLD = 3  # 最少 distinct support 节点数
    DEFAULT_TTL_SEC = 60   # 候选事件 TTL
    DEFAULT_WEIGHT_THRESHOLD = 150.0  # 加权阈值（3 个 ACTIVE 节点各 50+ 分即可达到）

    def __init__(
        self,
        threshold: int = DEFAULT_THRESHOLD,
        weight_threshold: float = DEFAULT_WEIGHT_THRESHOLD,
        ttl_sec: int = DEFAULT_TTL_SEC,
    ):
        self.threshold = threshold
        self.weight_threshold = weight_threshold
        self.ttl_sec = ttl_sec
        # event_id → bucket
        self.items: dict[str, dict] = {}

    def vote(
        self,
        event_id: str,
        source_id: str,
        reputation_score: float = 50.0,
    ) -> dict:
        """对事件投票，声誉加权。

        Args:
            event_id: 事件 ID
            source_id: 投票方实体 ID
            reputation_score: 投票方声誉分数（用作权重）

        Returns:
            {
                "support_count": int,       # distinct support 节点数
                "total_weight": float,      # 加权总票数
                "confirmed": bool,          # 是否达到确认阈值
                "threshold": int,           # 最少节点数
                "weight_threshold": float,  # 加权阈值
                "expires_at": float,        # 过期时间戳
            }
        """
        self._cleanup_expired()

        if event_id not in self.items:
            self.items[event_id] = {
                "sources": {},  # source_id → weight
                "first_seen": time.time(),
                "confirmed": False,
            }

        bucket = self.items[event_id]

        # 防止同一 source 重复投票（幂等）
        if source_id not in bucket["sources"]:
            bucket["sources"][source_id] = reputation_score

        support_count = len(bucket["sources"])
        total_weight = sum(bucket["sources"].values())
        expires_at = bucket["first_seen"] + self.ttl_sec

        # 确认条件：distinct 节点数 >= threshold AND 加权总票数 >= weight_threshold
        confirmed = (
            support_count >= self.threshold
            and total_weight >= self.weight_threshold
        )
        bucket["confirmed"] = confirmed

        return {
            "support_count": support_count,
            "total_weight": round(total_weight, 2),
            "confirmed": confirmed,
            "threshold": self.threshold,
            "weight_threshold": self.weight_threshold,
            "expires_at": expires_at,
        }

    def get_candidate(self, event_id: str) -> Optional[dict]:
        """获取候选事件状态。"""
        self._cleanup_expired()
        return self.items.get(event_id)

    def is_expired(self, event_id: str) -> bool:
        """检查候选事件是否已过期。"""
        bucket = self.items.get(event_id)
        if bucket is None:
            return True
        return time.time() > bucket["first_seen"] + self.ttl_sec

    def remove(self, event_id: str) -> None:
        """移除候选事件。"""
        self.items.pop(event_id, None)

    def _cleanup_expired(self) -> None:
        """清理过期的候选事件。"""
        now = time.time()
        expired = [
            eid for eid, bucket in self.items.items()
            if now > bucket["first_seen"] + self.ttl_sec
        ]
        for eid in expired:
            del self.items[eid]

    def stats(self) -> dict:
        """返回候选池统计信息。"""
        self._cleanup_expired()
        return {
            "total_candidates": len(self.items),
            "confirmed": sum(1 for b in self.items.values() if b["confirmed"]),
            "pending": sum(1 for b in self.items.values() if not b["confirmed"]),
        }
