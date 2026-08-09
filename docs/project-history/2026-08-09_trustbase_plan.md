# AegisTrust V2.9.2 可信底座整改 — 工作流规划（2026-08-09）

> 用户方案（2026-08-09）：按"仓库可信度 → 环境可复现 → 演示闭环 → 策略语义 → 科研实验"顺序收掉
> 排除项：答辩材料、真实车端接入（另行处理）
> 原则：不为消灭 GAP 修改合理设计；fail-closed；可重复验证；禁止演示专用假闭环

## 整改顺序（严格串行）

```
1. G1-WORKTREE-HYGIENE（9623 行脏工作树分类治理）
   ↓
2. fresh-clone reproducibility（干净环境可重复构建）
   ↓
3. QBFT + contract deployment persistence（链/合约持久化）
   ↓
4. demo/dev environment reset + seed（环境可重置可复现）
   ↓
5. Demo Runner（演示闭环，走同一生产路径）
   ↓
6. V2X OBS policy formalization（策略语义形式化）
   ↓
7. V2X ingress adapter boundary（无线适配层边界）
   ↓
8. G8 research experiment suite（三组科研实验）
```

## 各步核心要求

### 1. G1-WORKTREE-HYGIENE
- 冻结当前 HEAD + 工作区清单；变化分类四类：KEEP（漏提交）/ RESTORE（恢复 HEAD）/ GENERATED（加 .gitignore 或清理）/ HISTORICAL-UNKNOWN（隔离不进主线）
- 认证相关路径单独审计：clean checkout @ HEAD → build → auth tests → E2E 全通过（生产认证行为不得依赖未提交代码）
- 按模块拆最少必要提交：HYGIENE-AUTH / HYGIENE-CONFIG / HYGIENE-GENERATED / HYGIENE-LEGACY-RESTORE
- 验收四条件：git status --porcelain 空；fresh clone 可构建；P0 canonical E2E 通过；无"测试依赖未提交文件"
- 来源说不清宁可 RESTORE，不把历史垃圾合法化

### 2. fresh-clone reproducibility
- fresh clone → build → migrations → canonical E2E 全绿（与 G1 验收联动）

### 3. QBFT + contract persistence
- deploy/besu/{genesis.json,validators/,docker-compose.yml} + deploy/contracts/deployment-manifest.json
- manifest 字段：network_id/chain_id/genesis_hash/contract_name/contract_address/deploy_tx_hash/deploy_block_number/runtime_code_hash/abi_hash
- Cloud API 启动校验：chain_id 一致 + genesis_hash 一致 + eth_getCode!=empty + runtime_code_hash==manifest → 任一不一致 BLOCKED（禁 warning continue）
- 4 节点 Docker named volumes（besu-validator-1..4-data）+ backup_chain_state/restore_chain_state 脚本
- 权威资产 = genesis + validator keys + manifest（非 volume 本身）；volume 全丢也可重建确定性环境

### 4. demo/dev environment reset + seed
- acceptance env（正式验收证据，不动）vs demo/dev env（可反复 reset）
- tools/environment/reset_demo_environment 顺序：停止业务写入 → 清 Redis stream/pending → 重建 demo MySQL schema → 迁移 1..latest → 检查 Besu chain identity → 校验 contract manifest → seed 最小基础数据 → 启动 workers → health check → DEMO_READY
- seed/demo/{identities,vehicles,gateways,ota,digital-key,v2x}.json 固定；私钥不提交仓库（开发环境临时 keypair）
- 用"重建 schema + seed"而非大量 DELETE（可复现）

### 5. Demo Runner
- tools/demo-runner/：只做两件事——①调 production API 发起业务 ②通过 operation_id 查询全过程
- 输出格式：REQUEST→AUTHORIZATION→EXECUTION→EVIDENCE→BESU→SETTLEMENT→TRANSITION→SECOND AUTHORIZATION→AUDIT BUNDLE
- 固定 scenario：ota-success / ota-revoked-before-accept / digital-key-valid / digital-key-replay / digital-key-revoked / v2x-trusted / v2x-low-reputation / v2x-malicious-feedback
- 禁止：直插 DB / 调 internal Go package / 自造 Settlement / 改状态 / 模拟 tx receipt

### 6. V2X OBS policy formalization
- 状态机形式化：OBSERVED → ACTIVE_WITH_MONITORING →（足够多源/时间/一致性证据）→ TRUST_DECISION → emitTrustEvent=true
- 阈值：min_source_count / min_observation_window / min_confidence_score；policy：sources>=threshold AND confidence>=threshold AND identity valid
- 四类测试：单源正常→MONITORING 无 reputation transition；多源一致→CONFIRMED；多源冲突→DISPUTED；合法身份持续恶意→settlement 后 reputation 降低
- OBS=1 不是瑕疵，是设计语义（单源证据不足只监控）

### 7. V2X ingress adapter boundary
- V2XIngressPort：HttpV2XAdapter / ReplayV2XAdapter / FuturePC5Adapter
- 正式声明：HTTP/Replay = supported simulation ingress；PC5/802.11p = external adapter boundary
- Replay Adapter 输入标准化 trace：timestamp/sender_id/message_type/payload/signature/position
- 研究真实对象：V2X security decision/identity/reputation/candidate aggregation/evidence/settlement（不假装模拟 PHY/MAC）

### 8. G8 research experiment suite
- 组1 Settlement 反馈价值：Baseline（Evidence→Blockchain 只存证）vs AegisTrust（→Settlement→Transition→next Authorization）；攻击一次后 Baseline 仍 ALLOW vs AegisTrust DENY/FREEZE/DEGRADE
- 组2 消融：完整系统 vs -Settlement / -reputation feedback / -Binding / -CapabilityEpoch / -chain finality validation；指标：错误授权率/撤销生效延迟/重复攻击成功次数/跨域误伤率/审计重建完整率
- 组3 攻击：nonce replay/high-S/revoked key/stale epoch/binding clone/fake anchor/root tampering/V2X Sybil/malicious legitimate/OTA revoke-before-accept
- 指标：authorization latency/settlement latency/state propagation latency/false deny rate/false trust rate/evidence completeness/audit reconstruction success rate + **Blast Radius**（V2X 信誉问题不错误冻结 DigitalKey/OTA；该冻结的域受影响，不相关域不受影响）
