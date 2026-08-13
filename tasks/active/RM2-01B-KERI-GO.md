# TASK: RM2-01B-KERI-GO — KERI 验证核心 Go 替换（消除生产 Python）

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | **RATIFIED（ADR-011 ACCEPTED，2026-08-13；D-1..D-9 全冻结）** |
| implementation_status | IN_PROGRESS（G1 ✅、G2 ✅、G3 ✅、G4 ✅、G5 ✅、G6 ✅、G7 ✅、G8 ✅、G9 ✅、G10-A ✅、G10-B ✅；G10-C 删除 HOLD） |
| validation_status | IN_PROGRESS（G2 差分 8/8；G3 差分 9/9；G4 差分 6/6；G5 差分 6/6 + Gates 11/11；G6 持久化 10/10；G7 HTTP 8/8；G8 差分 21 场景 15 PARITY + 6 EXPECTED_DIVERGENCE；G9 Gates HG-1..10） |
| integration_status | NOT_STARTED |
| acceptance_status | NOT_REVIEWED |
| final_status | **IN_PROGRESS（G1）** |
| cr | **ADR-011（KERI Go 替换，D-1..D-9 冻结）+ 承接 RM2-01（keripy 版本）** |
| 能力切片 | control-plane/keri（生产 Python 消除 = WS3 边界达成） |
| base_commit | main HEAD（bd63d82 已交付；新工作从 main 新分支） |
| max_remediation_rounds | 2 |

## 冻结决策（ADR-011）

```text
D-1 = A+（internal/keri 核心库 + 薄 Go HTTP service，3 端点 100% 兼容）
D-2 = YES，oracle 固定 keripy 1.3.6
D-3 = YES，仅 compatibility gate；cutover 前收敛单一持久化
D-4 = YES，crypto/ed25519 + zeebo/blake3 + 受限 CESR layer（不自造密码）
D-5 = AegisDrive KERI Verification Profile v1（非完整 KERI 实现）
D-6 = 未实现语义 fail-closed → UNSUPPORTED_*
D-7 = 差分测试（keripy vs Go 全字段对比）是 G7 硬门槛
D-8 = 生产 Python = 生产 request path 运行时依赖；测试/科研保留 keripy 允许
D-9 = Go KEL state 收敛 MySQL 单一权威后才 cutover
```

## 路线（Gate 门禁，冻结）

```text
G0 specification/oracle freeze（ADR-011）✅
G1 Go primitives（qb64/derivation dispatch/blake3 digest/ed25519 wrapper）← 当前
G2 Serder/SAID（事件解析 + SAID canonicalization）
G3 signature + threshold（indexed sigs、controller/witness、integer kt/nt）
G4 KEL transition engine（seq/prior/next-commitment/fork/recovery）
G5 witness/fork/recovery（effectiveWitnesses/witnessThreshold 历史）
G6 HTTP compatibility（薄 Go service，3 端点等价）
G7 differential test（硬门槛：keripy vs Go 全字段对比）
G8 production shadow（双跑验证）
G9 Go cutover（生产切 Go）
G10 delete production Python（compose 移除 keri-verifier；测试/科研保留 keripy）
```

## 任务边界（冻结草案）

```text
ACTIVE PROJECT = AegisDrive
TASK = RM2-01B-KERI-GO

目标 = KERI 验证核心 Go 实现，消除生产链 Python（keri-verifier/keripy）
验收基准 = 与 keripy 1.3.6 行为等价（golden vectors 逐条复现）
禁止 = 修改 KERI wire 契约 / ControlStatePort 语义 / 未验证前删 Python 容器
```

## 阶段（Gate 门禁）

```text
G0 设计冻结：ADR 拍板形态（A/B/A+）→ 任务卡 baseline 更新
G1 Go 核心库：internal/keri/** 原语（qb64/serder/siger/tholder/blake3digest/kel）
              + golden vectors 单元测试（与 keripy fixture 对齐）
G2 服务替换：按形态（A+：services/keri-verifier-go 薄 HTTP；B：adapter 直连）
G3 生产 Python 消除：删除/归档 services/keri-verifier/**，compose 移除 Python 服务
G4 全量验收：e2e_keri_go + e2e_keri_control + e2e_no_vehicle 回归 + WS3 Python-free 证据
```

## 允许修改（草案）

```text
internal/keri/**（新增）
services/keri-verifier-go/**（形态 A/A+ 新增；B 则不建）
services/keri-verifier/**（G3 删除/归档）
apps/cloud-workers-go/internal/controlstate/**（按形态调整）
apps/cloud-workers-go/go.mod（新增 blake3 等最小依赖）
infra/docker/docker-compose.aegisdrive-final.yml（服务替换）
tools/e2e_keri_go_test.py、tools/e2e_keri_control_test.py（验收脚本）
evidence/rm2/rm2-01b/**（证据）
docs/project-history/design/2026-08-13_KERI-GO-REPLACEMENT_design.md（已落盘）
```

## 禁止修改

```text
docs/baseline/**、docs/governance/policies/**、evidence/archive/**、tasks/completed/**
KERI wire 契约（aid/event/signatures/receipts 形状）、ControlStatePort 接口语义
keri-verifier Python 容器在 Go 实现未验证前删除
既有 e2e 脚本参数（新增文件除外）
```

## 验收命令（草案，G4 后冻结）

```text
cd apps/cloud-workers-go && go build ./... && go vet ./...
cd apps/cloud-workers-go && go test ./internal/keri/... -count=1   # golden vectors 全 PASS
python tools/e2e_keri_go_test.py                                    # Go 实现等价性
python tools/e2e_keri_control_test.py                               # 生产 e2e 全 PASS
python tools/e2e_no_vehicle_test.py                                 # 回归 19/0
# WS3 证据：docker ps 无 Python keri-verifier；grep 生产代码无 Python
```

## 停止条件

```text
max_remediation_rounds = 2；任何 gate 失败 → BLOCKED，报告根因不 improvise
```

## 待用户拍板

```text
D-1 形态：A（独立 Go 服务）/ B（库内嵌）/ A+（库 + 薄服务，推荐）
D-2 验收基准：与 keripy 1.3.6 行为等价 —— 建议 YES
D-3 KEL 存储：先内存等价（同现 Python）→ 建议 YES
D-4 签名库：crypto/ed25519 + 自实现 KERI qb64/siger 包装 —— 建议 YES
```
