# Gateway V2 Decision Register

本文件记录子项目决策视图。真正改变基线或安全边界的决定必须进入 CR/ADR；本表不能自行授权。

## 已批准（CR-004，2026-08-09）

| ID | 决策 | 理由 | 后果 | 状态 |
|----|------|------|------|------|
| GW-DN-001 | 新建 Go Gateway V2，不继续扩展旧 C++ 路由 | 复用 AegisTrust Go canonical/typed model，消除旧路由分裂 | 新服务、新构建和迁移成本 | RATIFIED |
| GW-DN-002 | 并行替换，系统验收前不删除旧 Gateway | 降低不可逆风险并保持可回退 | 需防止双服务误接 | RATIFIED |
| GW-DN-003 | Cloud AuthorityRuntime 是治理权威，Gateway 是车辆执行权威 | 避免复制 SQL 权威；保留执行前本地安全门禁 | 需要签名 AuthorityPermit | RATIFIED |
| GW-DN-004 | 使用短时、单 operation AuthorityPermit | 将权威快照安全传递到车端并限制重放 | 需要 signer trust anchor/expiry/cache | RATIFIED |
| GW-DN-005 | Gateway 本地状态使用 SQLite 事务日志 | 支持离线 DK、nonce、outbox 和崩溃恢复 | 引入依赖、migration、磁盘安全要求 | RATIFIED |
| GW-DN-006 | AAOS 只连接 Gateway；VHAL 只提供车辆属性 | 防止 UI 绕过 Gateway 或成为 Authority | Gateway 要提供 Presentation API | RATIFIED |
| GW-DN-007 | Legacy adapter 默认关闭且不能直达执行器 | 防止旧无签名接口进入 V2 | 兼容工具需显式迁移 | RATIFIED |

## 已冻结的上游决策

| ID | 来源 | 内容 | 对 Gateway V2 的约束 |
|----|------|------|-----------------------|
| UP-001 | RM2-ADR-001 | Capability 使用 records+heads+CAS | Permit/local gate 必须绑定 current epoch |
| UP-002 | RM2-ADR-001 | KERI 使用 keripy verifier | Gateway 不重写 KERI，只消费 VerifiedControlState |
| UP-003 | RM2-00B | Hard gate 固定顺序 | Gateway/Cloud 都不得让 Trust/Risk 覆盖 hard failure |
| UP-004 | RM2-00B | Projection 非 Authority | AAOS/Presentation 只展示，不裁决 |
| UP-005 | RM2-D2 | OTA 三 Gate | Gate B/C 必须在 Gateway 生产路径可达 |

## 待决问题

| ID | 问题 | 最迟决策点 | 建议默认 |
|----|------|------------|----------|
| OQ-01 | SQLite 驱动与版本 | CLOSED 2026-08-09 | `modernc.org/sqlite v1.46.1`；匹配其 libc；SBOM |
| OQ-02 | Gateway↔Cloud mTLS 证书签发与轮换 | TASK-014 开始前 | 独立 Gateway workload identity |
| OQ-03 | AuthorityPermit 签名是独立 key 还是治理 key | TASK-014 设计评审 | 独立短期签发 key，链到治理 trust anchor |
| OQ-04 | AAOS 最低 API/镜像版本 | TASK-019 开始前 | 使用稳定 AAOS API 34/35，实施时核实 |
| OQ-05 | SQLite 文件加密/磁盘保护演示范围 | CLOSED 2026-08-09 | 不引入 SQLCipher；秘密不入 DB；文件权限+主机磁盘保护 |
| OQ-06 | 旧 Gateway 最终归档、兼容或删除 | TASK-020 审计后 | 独立 CR，不在 V2 实现提交中处理 |
