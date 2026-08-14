# Phase-3 最终产品查询需求（D3）

## 查询组（Cloud Console 需要后端回答）

### Vehicle
车辆基本信息 / Gateway Binding / Identity+KERI / DK / OTA / V2X / Reputation / Evidence / Activity

### Activity（主轴 operation_id）
发生了什么 / 谁执行的 / 对谁 / 结果 / reason / evidence / operation / time

### Evidence
Operation → Decision → Evidence → Merkle → Anchor → Settlement

### OTA
复用已 CLOSED 业务能力（campaigns/tasks/actions/evidence）

### Network
真实 Besu validator 信息（注意 /governance/trusted-nodes 语义 = gateways 表，非验证者）

## 暂不强制（后续产品投影）
Risk / Case / Confidence（后端无真实统一 confidence）

## 现状对照
| 查询 | 状态 |
|---|---|
| Vehicle list 分页 | 无正式分页 API（E2 需补） |
| Vehicle360 | 无 CPDL 聚合（E3 需建） |
| Activity | 无 operation_id 主轴聚合（E3 需建） |
| Evidence 全链 | 可查（operations + evidence + batch + anchor） |
| Governance grant 重启读回 | **不满足（TASK-09 未做）→ E4 gate 第 7 项 FAIL** |
