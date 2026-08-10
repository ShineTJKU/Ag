# RM2-08H-RM1 Offline DK Key Snapshot Resolution（A+ 拍板）

> 状态: **RATIFIED** | 2026-08-10 | 决策者: 甲方技术负责人（用户）| 记录: Hermes Agent team-lead
> 关联: RM2_P2_SEQUENCING_FULL_CLOSURE §3、RM2-ADR-001、RM2_MIGRATION_LINE_DECISION
> 性质: RM2-08H PARTIAL → DONE 的修复方案冻结

## 决策（A+：Lease 固化签发时设备验证密钥快照）

**不选**：原样 A（当前 key registry）、孤立 device_key_registry。
**拍板 A+**：Offline DK 验证语义 = "这张 Lease 签发时绑定哪把设备操作密钥 → 离线使用时是不是这把密钥签的 → Lease/key/checkpoint 当时是否有效"。

### 数据关系（offline_dk_leases 扩展）

```text
offline_dk_leases
├── lease_id
├── device_id
├── device_key_id
├── device_key_algorithm
├── device_public_key_snapshot   ← 签发时公钥快照（canonical bytes，非 PEM 文本）
├── device_public_key_digest     ← SHA256(canonical_public_key_bytes)
├── binding_digest
├── authority_checkpoint
├── capability_epoch
├── valid_from / valid_until
└── lease_digest / signature
```

- `device_public_key_snapshot` 只是签发时快照，**不是**新的身份权威源
- 权威关系：Identity/Device Binding → 验证 device_key_id 当前可用 → Lease issuance → 冻结 key snapshot + digest
- Reconcile：Load Lease → parse snapshot → SHA256(canonical) == digest → verify DeviceReceipt → verify lease/binding/checkpoint/counter/use-slot
- `OfflineDKResolveKey` = production resolver：`lease_id + device_id → issuance-key snapshot → ECDSA public key`（不再 nil/mock）

### migration 纪律（严禁修改 up90）

- up90 = immutable historical migration，**禁止 ALTER**
- 用 next-free migration（开工时查 registry，不硬假设 91）
- 新 migration 只做：ALTER offline_dk_leases ADD device_key_id / device_key_algorithm / device_public_key_snapshot / device_public_key_digest + 必要索引/约束

### canonical key representation

- 保存规范化公钥字节（P-256 SEC1 uncompressed 或 SPKI DER）
- `device_public_key_digest = SHA256(canonical_public_key_bytes)`
- **禁止** SHA256(PEM text)（换行/header/编码差异会导致同 key 不同 digest）

### 签发路径（禁止客户端提交公钥）

```text
device_id → BindingPort.Resolve() → device_key_id → 验证 key ACTIVE/CURRENT
→ 取 public key → 生成 immutable snapshot → 生成 lease digest → 签发
```
客户端不得提交 device_pubkey 由服务端原样入库（防攻击者自指密钥）。

## RM2-08H-RM1 修复链（13 步）

```text
1. next-free migration
2. lease issuance-key snapshot schema
3. issuance path 从真实 Device Binding/Identity 获取 key
4. OfflineDKResolveKey production wiring
5. rebuild formal cloud-api image
6. DeviceReceipt real verification
7. GatewayReceipt verification
8. reconciliation
9. Evidence
10. Anchor worker（启动真实栈）
11. REAL QBFT
12. Settlement
13. Transition
```

## PENDING_CHAIN 纪律

禁止手工推进 settlement_record。必须观察：
```text
PENDING_CHAIN → anchor request → real tx → receipt.status=1 → block_number>0
→ expected chain/genesis/contract → expected evidence root → finality → SETTLED
```
anchor worker 未启动时 PENDING_CHAIN 是正确状态，测试不得替改 SETTLED。

## E2E 固定 case（至少 7 个）

```text
CASE 1: valid lease + valid DeviceReceipt + valid GatewayReceipt → MATCHED → Evidence → QBFT → SETTLED
CASE 2: wrong device key → signature verification failure → DISPUTED/DENY
CASE 3: receipt signed by rotated current key but lease bound old issuance key → DENY（证明不用 current key）
CASE 4: public-key snapshot digest tampered → DENY
CASE 5: lease/device mismatch → DENY
CASE 6: duplicate reconciliation → no duplicate Settlement
CASE 7: DeviceReceipt/GatewayReceipt conflict → DISPUTED → never auto-SETTLED
```

## 完成判据

```text
RM2-08H = PARTIAL → DONE
OFFLINE DK FULL PRODUCTION CLOSURE = PASS
```

— 甲方技术负责人（用户）拍板 | Hermes Agent 记录 | 2026-08-10
