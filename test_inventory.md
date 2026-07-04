# Test Inventory

| 测试编号 | 测试名称 | 命令 | 覆盖模块 | 预期 | 实际 | 结果 | 日志/截图 | 备注 |
|---|---|---|---|---|---|---|---|---|
| T-001 | Vehicle Ingress Go tests | `cd apps/vehicle-ingress-go; go test ./...` | Ingress, protocol, bus, loadtest | 全部通过 | `ok ... internal/ingress`, `ok ... internal/protocol` | PASS | `reports/reconstruct_scan/test_vehicle_ingress_go.txt` | 证明单元测试通过，不证明真实车端容量。 |
| T-002 | Cloud Workers Go tests | `cd apps/cloud-workers-go; go test ./...` | anchor, evidence, v2x, digitalkey, ota, telemetry, command | 全部通过 | 多个 package `ok` | PASS | `reports/reconstruct_scan/test_cloud_workers_go.txt` | 命令下发仍有 planned 边界。 |
| T-003 | Cloud API Go tests | `cd apps/cloud-api-go; go test ./...` | handlers, keygrantsvc, evidencesvc, crypto, outbox | 全部通过 | 多个 package `ok` | PASS | `reports/reconstruct_scan/test_cloud_api_go.txt` | 不证明线上 Besu/MinIO/MySQL 均可达。 |
| T-004 | Root P0 pytest | `python -m pytest tests -q` | P0 runtime/no fake success | 通过 | `18 passed in 0.11s` | PASS | `reports/reconstruct_scan/test_root_pytest.txt` | 快速守护测试。 |
| T-005 | Console typecheck | `cd apps/console-web; npm run typecheck` | Vue/TS 类型 | 通过 | `vue-tsc --noEmit` 无错误 | PASS | `reports/reconstruct_scan/test_console_typecheck.txt` | 不证明接口实时返回有效数据。 |
| T-006 | Console build | `cd apps/console-web; npm run build` | 前端构建 | 通过 | Vite build 成功，存在 chunk >500KB 警告 | PASS with warning | `reports/reconstruct_scan/test_console_build.txt` | 性能优化可后续处理。 |
| T-007 | Contracts npm test | `cd contracts; npm test` | Hardhat 合约 | 通过 | `SKIP: contracts node_modules not found` | SKIPPED | `reports/reconstruct_scan/test_contracts_npm.txt` | 不能写合约测试通过。 |
| T-008 | Gateway CTest | `cd apps/gateway-cpp/build; ctest` | C++ Gateway | 发现并运行测试 | `No tests were found!!!` | NOT EXECUTED | `reports/reconstruct_scan/test_gateway_cpp_ctest.txt` | C++ 测试源码/构建产物存在，但本次 ctest 不可作 PASS。 |
| T-009 | Gateway C++ policy tests source | CMake/ctest 待补 | digital_key, v2x, evidence, ota policy | 应运行 | 未找到本次运行日志 | 待补验证 | `apps/gateway-cpp/tests/*.cpp`; `apps/gateway-cpp/build-evidence/Debug/*.exe` | 可说明测试资产存在。 |
| T-010 | High concurrency ingress | `scripts/test_high_concurrency_ingress.ps1` | Ingress load | 100/500/1000 网关压测 | 未找到本次运行日志 | 待补验证 | `scripts/test_high_concurrency_ingress.ps1`; `docs/architecture/high_concurrency_vehicle_cloud_design.md` | 不能写容量测试完成。 |
| T-011 | OTA gateway A/B verify | `python scripts/ota_gateway_ab_verify.py` | OTA manifest/chunk/A-B/evidence | E2E 成功 | 未找到本次运行日志 | 待补验证 | `scripts/ota_gateway_ab_verify.py` | 脚本本身写入 runtime 结果，但本次未执行。 |
| T-012 | OTA simulator flow | `scripts/test_ota_simulator_flow.ps1` | Simulator OTA | 通过 | 未找到本次运行日志 | 待补验证 | `scripts/test_ota_simulator_flow.ps1` | 仿真验证脚本存在。 |
| T-013 | OTA key grant wrapped contract | `scripts/test_ota_key_grant_wrapped_contract.ps1` | Key grant/wrap | 通过 | 未找到本次运行日志 | 待补验证 | `scripts/test_ota_key_grant_wrapped_contract.ps1`; `apps/cloud-api-go/internal/application/keygrantsvc/*_test.go` | 可写代码级存在。 |
| T-014 | OTA evidence semantics contract | `scripts/test_ota_evidence_semantics_contract.ps1` | OTA evidence | 通过 | 未找到本次运行日志 | 待补验证 | `scripts/test_ota_evidence_semantics_contract.ps1` | 脚本存在。 |
| T-015 | Digital Key flow | `scripts/test_digital_key_flow.ps1` | Digital Key | 通过 | 未找到本次运行日志 | 待补验证 | `scripts/test_digital_key_flow.ps1`; Go tests PASS | 不能证明 CCC 合规。 |
| T-016 | V2X simulator flow | `scripts/test_v2x_simulator_flow.ps1` | V2X | 通过 | 未找到本次运行日志 | 待补验证 | `scripts/test_v2x_simulator_flow.ps1`; Go v2x tests PASS | 不证明生产级多实例。 |
| T-017 | Evidence anchor integration script | `scripts/test_evidence_anchor_integration.ps1` | Evidence/Anchor/Besu | 通过 | 未找到本次运行日志 | 待补验证 | `scripts/test_evidence_anchor_integration.ps1`; worker Go tests PASS | 不证明当前链 live 已锚定所有批次。 |
| T-018 | Docker fullstack | `scripts/test_docker_fullstack.ps1` | Docker/全栈 | 通过 | 未找到本次运行日志 | 待补验证 | `scripts/test_docker_fullstack.ps1` | Docker 配置存在。 |
| T-019 | Quality gate | `scripts/aegis-quality-gate.ps1` / `.sh` | 质量门禁 | 通过 | 未找到本次运行日志 | 待补验证 | `scripts/aegis-quality-gate.*`; `docs/deployment/ci_cd_quality_gate.md` | 只能写脚本存在。 |
| T-020 | Acceptance | `scripts/aegis-acceptance.ps1` / `.sh` | 验收 | 通过 | 未找到本次运行日志 | 待补验证 | `scripts/aegis-acceptance.*`; `docs/testing/acceptance_criteria.md` | 需人工补最新日志。 |
| T-021 | Testbench suites | `python -m aegisdrive_testbench` | 多域测试框架 | 运行 suites | 未找到本次运行日志 | 代码级存在 | `apps/testbench/aegisdrive_testbench/suites/*` | 可作为后续测试框架。 |
| T-022 | Evidence Merkle tests | `go test ./...` in workers/API | Merkle root/proof, batch integrity | 通过 | 包含在 Go test PASS 中 | PASS | `test_cloud_workers_go.txt`; `test_cloud_api_go.txt` | 证明代码级 Merkle/proof 单测，不证明 live 链上证明闭环。 |
| T-023 | Gateway source tests | `apps/gateway-cpp/tests/*.cpp` | V2X, digital key, evidence, OTA policy | 应纳入 ctest | 本次 ctest 未发现测试 | 待补验证 | `apps/gateway-cpp/tests/README.md`; `test_gateway_cpp_ctest.txt` | 需要修 CMake/CTest 注册或直接运行 build-evidence exe。 |
