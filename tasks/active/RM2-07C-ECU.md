# TASK: RM2-07C Multi-ECU Target Binding（OTA 治理第三步）

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED |
| implementation_status | IN_PROGRESS→IMPLEMENTED_VERIFIED |
| validation_status | VALIDATED（real-DB unit+integration+HTTP PASS） |
| integration_status | COMMITTED（本卡 commit） |
| acceptance_status | NOT_REVIEWED（待 auditor 独立重放） |
| final_status | NOT_STARTED |
| cr | RM2_07_OTA_GOVERNANCE_SPLIT（07C 卡 + B2 边界） |
| 能力切片 | ota/multi-ecu-target-binding |
| 授权 | kanban RM2-07C claimed by backend-dev；开发授权 = YES（本卡与 07A/07B 同渠道） |
| migration | up88（RM2 RESERVED 80..82∪84..89 域内，下一自由号，登记 claim，不撞 86/87 已用号） |
| max_remediation_rounds | 2 |

## 任务目标（RM2_07_OTA_GOVERNANCE_SPLIT 07C；B2 边界）

**结论上限: `MULTI-ECU TARGET BINDING = PRODUCTION`**

### 边界 B2（锁死，禁止违反）
治理对象必须真多 ECU 模型：
```
vehicle → gateway → ecu-adas / ecu-body / ecu-ivi
```
Release 必须明确 target_vehicle / target_ecu / hardware_profile_sha256 /
from_version / to_version；compatibility_digest 服务端计算。执行可 SIMULATED。

### 必须实现
1. **多 ECU 模型**：`ota_vehicle_ecus`（vehicle_id/gateway_id/ecu_id/ecu_role/
   hardware_profile_sha256/current_version/status；PK(vehicle_id, ecu_id)；
   CHECK ecu_role ∈ ecu-adas/body/ivi）。
2. **Release→TargetECU 绑定**：`ota_target_ecus`（release_id/release_digest/
   supplier_id/target_vehicle/target_ecu/hardware_profile_sha256/from_version/
   to_version/compatibility_digest/status；UNIQUE(release_digest,target_vehicle,
   target_ecu) replay 守卫；CHECK status ∈ BOUND/UNBOUND/EXECUTED）。
3. **fail-closed gate**（authorityruntime/ecu_target_binding_gate.go）：
   - vehicle/gateway 一致性（vehicle 未绑 gateway=NULL → BINDING_INVALID，非 internal error）
   - target ECU 存在性（vehicle→gateway→ecu）
   - hardware_profile 匹配（HARDWARE_MISMATCH）
   - from_version == ECU current_version（VERSION_MISMATCH）；no-op(to==from) DENY
   - replay（同 release+vehicle+ECU 二次绑定 → REPLAY_DETECTED；DB UNIQUE 兜底）
   - compatibility_digest 服务端 sha256 计算持久化，不信任客户端
4. **SIMULATED_ECU_PROVIDER**：ECUExecutionProvider 接口 + SimulatedECUProvider
   （校验 target BOUND 且同 release/vehicle/ECU；BOUND→EXECUTED；不 live 拒绝）。
5. **HTTP**：POST /ota/ecus（admin 注册 ECU 清单）+ /ota/ecus/bind-target +
   /ota/ecus/execute-sim。

## 允许修改
```
apps/cloud-api-go/internal/infrastructure/migrations/migrations.go（注册 up88，仅加行）
apps/cloud-api-go/internal/infrastructure/migrations/up88.go（新）
apps/cloud-api-go/internal/infrastructure/migrations/up88_integration_test.go（新）
apps/cloud-api-go/internal/authorityruntime/ecu_target_binding_gate.go（新）
apps/cloud-api-go/internal/authorityruntime/ecu_provider.go（新）
apps/cloud-api-go/internal/authorityruntime/ecu_target_binding_gate_test.go（新）
apps/cloud-api-go/internal/authorityruntime/ecu_target_binding_gate_integration_test.go（新）
apps/cloud-api-go/internal/http/handlers/ota_ecu.go（新）
apps/cloud-api-go/internal/http/router.go（仅加 3 条路由）
apps/cloud-api-go/internal/http/handlers/ota_ecu_http_integration_test.go（新）
evidence/rm2/rm2-07c/**（证据）
tasks/active/RM2-07C-ECU.md（本卡）
```

## 禁止修改
```
docs/baseline/**、docs/governance/policies/**、evidence/archive/**
tasks/completed/**、已有 e2e 脚本参数（新增文件除外）
07D..07G 范围（Permit/Accept/First-Step/Full E2E）不越界
并行未提交变更（迁移 BOM 归一化、contracts artifacts、aaos/gateway-v2）混入本卡 commit
```

## 验收命令（全部 PASS，fresh serial）
```
cd apps/cloud-api-go
go build ./...
go test -run 'TestCompatDigest|TestBindTargetECU' ./internal/authorityruntime/ -v
$env:AEGIS_TEST_MYSQL_DSN="aegis_rm2_test:rm2_test_pw_2026@tcp(127.0.0.1:33308)/aegisdrive_rm2_test?parseTime=true&multiStatements=true"
go test -p 1 -tags=integration -count=1 -run TestUp88RealDB ./internal/infrastructure/migrations/
go test -p 1 -tags=integration -count=1 -run TestECUTargetBindingRealDB ./internal/authorityruntime/
go test -p 1 -tags=integration -count=1 -run TestECUTargetHTTP ./internal/http/handlers/
```

## 必须产生的证据
- evidence/rm2/rm2-07c/<ts>/：git/build.txt/migration.txt(输出)/migration-numbering.txt/
  db.txt/gate.txt/http.txt/tests.txt/negative-tests.txt（负向矩阵在 gate.txt 用例注释+final-report §5）/
  production-callers.md/final-report.md/manifest.sha256

## 提交条件
全 PASS + B2 边界实证（hardware/version/replay/vehicle-gateway coherence fail-closed +
SIMULATED provider 执行链）→ VALIDATED → COMMITTED（独立干净 commit，不含并行变更）。

## 审计要求
重放：hardware/version/replay/vehicle-gateway coherent 边界 DENY；兼容 digest 服务端计算不信任客户端；
SIMULATED provider BOUND→EXECUTED 且不 live 拒绝；迁移号 88 在 reserved 内不撞已用号；无"客户端 digest 信任"捷径。

## 停止条件
max_remediation_rounds = 2。
