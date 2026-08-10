# RM2-07C Multi-ECU Target Binding — 实施 + 验收报告（DELIVER 附 evidence）

> run-id: 20260810-105059 | 2026-08-10 | backend-dev（kanban RM2-07C, run31, PID 28808）
> 范围源：RM2_07_OTA_GOVERNANCE_SPLIT.md（07C 卡 + B2 边界）
> 权威卡：RM2_07_OTA_GOVERNANCE_SPLIT 07C（B2）：真多 ECU 治理对象（vehicle→gateway→ecu-adas/body/ivi）；
>         Release 必须明确 target_vehicle/target_ecu/hardware_profile/from_version/to_version；
>         execution 可 SIMULATED（SIMULATED_ECU_PROVIDER）
> 授权：kanban RM2-07C claimed by backend-dev（本会话即 RM2-07C 授权 worker）；开发授权 = YES
>        （07A/07B/07D..07G 各卡开发授权字样；本卡为 RM2_07 split 授意的 07C 线性后续）

## 0. 开工先读
- 阅读：RM2_07_OTA_GOVERNANCE_SPLIT.md（07C B2）、RM2_MIGRATION_LINE_DECISION.md（迁移号治理）、
  tasks/active/RM2-07B-OEM.md（模式模板）、evidence/rm2/rm2-07b（07B final-report + gate/test 模式）、
  supplier_gate.go / oem_approval_gate.go（fail-closed gate 模式）。
- 声明起点：HEAD=d1f5757（main）；本卡改动独立提交。仓库工作树含大量并行未提交变更
  （aaos/gateway-v2 + 迁移 BOM 归一化 + 各卡），本卡 commit 只含本卡范围文件 + registry/router 加行。

## 1. 结论
**MULTI-ECU TARGET BINDING = PRODUCTION**（B2：真多 ECU 模型 vehicle→gateway→ecu-adas/body/ivi；
Release→TargetECU 显式绑定 hardware_profile/from_version/to_version + server-computed compatibility_digest；
SIMULATED_ECU_PROVIDER 可执行。迁移号 up88 在 RM2 reserved 域内 = 下一自由号）。

## 2. 实现交付（本卡范围）
- migration **up88**（RM2 RESERVED 递交序在下个自由号 88；registry max 前=87）：
  - `ota_vehicle_ecus`（vehicle→gateway→ecu 多 ECU 清单；PK(vehicle_id,ecu_id)；CHECK ecu_role
    ∈ ecu-adas/body/ivi；status ACTIVE/SUSPENDED/REVOKED/EXPIRED）
  - `ota_target_ecus`（Release→TargetECU 绑定；compatibility_digest；UNIQUE(release_digest,
    target_vehicle,target_ecu) replay 守卫；status BOUND/UNBOUND/EXECUTED）
- authorityruntime.ECUTargetBindingGate.BindTargetECU（fail-closed：vehicle/gateway 一致性、
  ECU 存在性、hardware-profile 匹配、from_version==ECU current_version、no-op 拒绝、replay 守卫；
  compatibility_digest 服务端计算持久化，不信任客户端）
- authorityruntime.CompatDigest（纯函数 sha256 规范绑定基）
- authorityruntime.ECUExecutionProvider 接口 + SimulatedECUProvider（SIMULATED_ECU_PROVIDER：
  校验 target BOUND 且同 release/vehicle/ECU，BOUND→EXECUTED）
- http/handlers/ota_ecu.go：RegisterVehicleECU / BindTargetECU / ExecuteSimulatedInstall
- router.go：/ota/ecus(admin) + /ota/ecus/bind-target + /ota/ecus/execute-sim
- 测试：ecu_target_binding_gate_test.go（unit）、up88_integration_test.go（real-DB migration）、
  ecu_target_binding_gate_integration_test.go（real-DB 11 用例矩阵）、ota_ecu_http_integration_test.go（real-DB HTTP 5 用例）

## 3. 修复的真实缺陷（rule: 修复真实缺陷优先于通过测试）
1. **vehicles.gateway_id NULL scan bug**：gate 初版把 `SELECT gateway_id FROM vehicles` 扫描进
   `string`。未绑定 gateway 的 vehicle（gateway_id=NULL）触发 `converting NULL to string` 报错
   而非 fail-closed DENY。已修为 `sql.NullString`：NULL→BINDING_INVALID（fail-closed，不是 internal error）。
   （gate real-DB case6 暴露。）
2. **HTTP 测试 digest 超长（1406）**：初版 HTTP 测试 release_digest 用 66/70 字符字符串，超
   VARCHAR(66) 抛 `Data too long`。修为 64 字符 sha256 输入。是测试缺陷，非代码缺陷。

## 4. 验收门禁（全部 PASS，fresh serial run，DSN=aegisdrive_rm2_test@127.0.0.1:33308）
| 门禁 | 命令（真实路径） | 结果 | evidence 文件 |
|---|---|---|---|
| build | cd apps/cloud-api-go && go build ./... | PASS exit 0（空输出） | build.txt |
| unit | go test -run TestCompatDigest\|TestBindTargetECU ./internal/authorityruntime/ -v | PASS 2/2 | tests.txt |
| migration real-DB | go test -p 1 -tags=integration -count=1 -run TestUp88RealDB ./internal/infrastructure/migrations/ | PASS (42.8s) | migration.txt |
| gate real-DB | go test -p 1 -tags=integration -count=1 -run TestECUTargetBindingRealDB ./internal/authorityruntime/ | PASS 11 用例 | gate.txt |
| HTTP real-DB | go test -p 1 -tags=integration -count=1 -run TestECUTargetHTTP ./internal/http/handlers/ | PASS 5 用例 | http.txt |
| DB 状态 | schema_migrations.version=88 已登记；ota_vehicle_ecus=6、ota_target_ecus=3 | PASS | db.txt |
| 编码 | gofmt -l 全清 + 新文件无 BOM | PASS | — |

## 5. 关键负向实证（B2 / fail-closed / replay / SIMULATED provider）
- case1：coherent vehicle→gateway→ecu-adas + hardware match + from_version match → **BIND ALLOW**
  （compat digest 服务端计算且持久化一致）
- case2：vehicle 无该 ECU → **DENY TARGET_ECU_UNKNOWN**
- case3：hardware_profile 不匹配 → **DENY HARDWARE_MISMATCH**
- case4：from_version != ECU current_version → **DENY VERSION_MISMATCH**
- case5：no-op 升级（to==from）→ **DENY VERSION_MISMATCH**
- case6：vehicle 未绑 gateway（NULL）→ **DENY BINDING_INVALID**（fail-closed，非 internal error）
- case7：同 release+vehicle+ECU 二次绑定 → **DENY REPLAY_DETECTED**（DB UNIQUE 兜底）
- case8：SIMULATED_ECU_PROVIDER 在 BOUND target → **SIMULATED_EXECUTED**；binding BOUND→EXECUTED
- case9：已 EXECUTED target 再执行 → **DENY TARGET_ECU_UNKNOWN**（not live）
- case10：provider 跨 vehicle 执行 → **DENY BINDING_INVALID**
- case11：provider 未知 target → **DENY TARGET_ECU_UNKNOWN**

## 6. 环境说明
- 隔离测试 MySQL `aegisdrive-rm2-mysql`（127.0.0.1:33308，库 aegisdrive_rm2_test，TEST-ONLY creds）healthy。
- 本卡所有 real-DB 测试串行（-p 1）运行；无并发 go-test 进程（遵守 go-mysql-integration-testing rules）。
- 无临时脚本；验证全用正式命令（go build / go test real-DB）。

## 7. 已知/转交（不遮蔽）
- 本卡仅做 release→target-ECU 绑定 + SIMULATED provider，不 issuing OTAPermit（那是 07D，经 permit_issuer）。
- 未接 real 车端（车端暂不改）；provider 为 SIMULATED，real hardware provider 是 07G+ 未来槽位。
- RAM 迁移号 88 = 本卡 claim；07D/07E/07F/07G 若需 schema change 按 RM2_MIGRATION_LINE_DECISION 从
  剩余 reserved（80/81/82/84/89）claim 并登记，不撞本卡 88。

## 8. NEXT DEVELOPMENT AUTHORIZATION
本卡实现完成，待 auditor 独立重放（正式门禁 + B2 多 ECU 边界 + replay/hardware/version 边界 + up88
号治理核验 + SIMULATED provider 执行链）。commit pending（本卡 commit 将独立干净，不含并行未提交变更）。
— backend-dev | 2026-08-10
