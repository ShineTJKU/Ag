# CPDL-0 分页契约（E1）

## 统一分页（E2 实现时落）
- limit（默认 20，max 100）+ cursor（opaque，基于 id/created_at）
- 或 page/page_size（兼容现有 offset 分页）
- 排序字段白名单 + 稳定 tie-breaker（created_at, id）
- 禁止浏览器一次拉 10,000 行
- 验收：大量 synthetic fixture → 确定性、无重复、无遗漏、filter 稳定
