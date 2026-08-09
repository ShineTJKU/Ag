# Gateway V2 Authorization Record

| 字段 | 值 |
|------|-----|
| decision_id | GW-AUTH-20260809-001 |
| date | 2026-08-09 |
| result | AUTHORIZED |
| authority | Product Owner 明确委托 Codex 规划/收敛 Agent 自主规划并授权 |
| governed_change | CR-004 AegisTrust Gateway V2 |
| implementation_state | TASK-013 ACCEPTED / TASK-014 ACCEPTED / TASK-015 ACCEPTED / TASK-016 ACCEPTED / TASK-017 ACCEPTED / TASK-018 ACCEPTED / TASK-019 ACCEPTED / TASK-020 IMPLEMENTED_BLOCKED / TASK-023 ACCEPTED |

## 集成记录

| 项目 | 值 |
|------|-----|
| governance_commit | `c9b27930d41352d1c859d29503c385b33ae9b95d` |
| evidence_commit | `e5b3fffbd54fb3f20764ce156796ba4303935356` |
| TASK-013 base_commit | `e5b3fffbd54fb3f20764ce156796ba4303935356` |
| product source changed | NO |

## 授权结论

1. CR-004 的整体设计方向和 GW-DN-001..007 获得批准。
2. TASK-013..020 的任务范围获得批准，但执行权按前置门禁逐项释放。
3. 本次只释放 TASK-013 Foundation；TASK-014..020 继续 BLOCKED。
4. 旧 Gateway 保留，切流、归档或删除必须等待 TASK-020 独立审计和后续决定。
5. 本授权不提升任何产品能力状态，不代表代码已实现、已验证或已接受。

## 2026-08-10 续行释放

TASK-013 已通过独立重放并提交 `6a2820b`，正式证据补充提交为 `6b6ca97`。
依据 Product Owner 明确“继续做到交付”的指令，释放 TASK-014；TASK-014 已以
`988897c` ACCEPTED，证据位于 `evidence/current/TASK-014-GATEWAY-V2-AUTHORITY/20260810T010000Z/`。
因此释放 TASK-015；TASK-015 已以 `de0a70d` ACCEPTED，证据位于
`evidence/current/TASK-015-GATEWAY-V2-OTA/20260810T013000Z/`。据此释放 TASK-016，
TASK-016 已以 `e385d71` ACCEPTED，证据位于
`evidence/current/TASK-016-GATEWAY-V2-DIGITALKEY/20260810T020000Z/`。据此释放 TASK-017，
TASK-018..020 继续等待前置任务接受。释放不改变 Cloud AuthorityRuntime 为唯一权威，
也不允许修改旧 Gateway。TASK-017 已以 `fb42230` ACCEPTED，证据位于
`evidence/current/TASK-017-GATEWAY-V2-V2X/20260810T023000Z/`，据此释放 TASK-018。
TASK-018 已以 `0cbeea1` ACCEPTED，证据位于
`evidence/current/TASK-018-GATEWAY-V2-EVIDENCE/20260810T030000Z/`，据此释放 TASK-019。
TASK-019 已以 `70ad164` ACCEPTED，证据位于
`evidence/current/TASK-019-GATEWAY-V2-AAOS/20260809T183340Z/`，据此释放 TASK-020。
TASK-020 的系统门禁更新为 `70ad164`；证据位于
`evidence/current/TASK-020-GATEWAY-V2-CUTOVER/20260809T183340Z/`。结果仍为
`AUDIT_PASSED_WITH_LIMITATIONS`，未满足独立 `AUDIT_PASSED` 的运行时/部署外部门禁，故不切换旧 Gateway。
为修复系统构建门禁中暴露的 checksum/context 问题，依据 CR-004 释放 TASK-023；
TASK-023 已以 `2732a43` ACCEPTED，证据位于
`evidence/current/TASK-023-GATEWAY-V2-IMAGE-BUILD/20260809T190000Z/`。

## 授权理由

- 新 Gateway 会同时改变公共协议、数据、状态机、服务拓扑、安全边界和 AAOS 接入，必须先有一个
  明确、可审计的 CR，不能继续在旧 Gateway 上零散打补丁。
- AegisTrust 已冻结 hard-gate、CapabilityEpoch、KERI、TypedAuthorization 和证据反馈语义，Gateway
  应消费这些权威模型，不应建立第二套 Cloud Authority。
- 并行服务、独立端口和独立状态目录可在最终切换前保留回退路径，也不会改写已经发生的车辆事实。
- 逐任务释放能把基础协议、Authority、三业务域、证据闭环和 AAOS 展示分别验证，避免“全套授权”被误解为
  “全部同时开工”。

## 授权时关闭的问题

| ID | 决定 | 依据 |
|----|------|------|
| OQ-01 | 使用 `modernc.org/sqlite v1.46.1`，锁定其匹配的 `modernc.org/libc` | 该版本是已核实兼容仓库 Go 1.24 基线的稳定纯 Go 版本；v1.47.0 起要求 Go 1.25 |
| OQ-05 | TASK-013 不引入 SQLCipher；秘密不入 DB；文件使用最小权限并依赖主机磁盘保护 | 限制第一阶段供应链和密钥管理范围，同时保留 fail-closed 日志能力 |

依赖核查来源：

- `https://gitlab.com/cznic/sqlite/-/raw/v1.46.1/go.mod`
- `https://gitlab.com/cznic/sqlite/-/raw/v1.47.0/go.mod`

## 后续条件

- OQ-02/OQ-03：TASK-014 开始前关闭。
- OQ-04：TASK-019 开始前结合可复现的 Android SDK/AAOS 镜像关闭。
- OQ-06：TASK-020 审计后决定，不在实现提交中删除旧 Gateway。
- 任一任务只有代码、测试、证据、提交和独立审计全部满足时，后继任务才可释放。
