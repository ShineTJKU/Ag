# Limitation Inventory

| 能力 | 当前真实状态 | 为什么不能写成已完成 | 正确写法 | 后续工作 |
|---|---|---|---|---|
| 生产级车规系统 | 竞赛级原型/工程验证平台 | 未找到车规认证、真实 ECU/HIL、功能安全、量产运维证据 | 竞赛级原型验证平台 | 车规硬件、功能安全、网络安全合规验证。 |
| 真实 CAN/SOME-IP/KUKSA/QNX | 未找到完整接入证据 | 源码主路径以 Gateway/Simulator/HTTP/Redis 为主 | 后续接入真实车载总线和车规 OS | CAN/SOME-IP/KUKSA adapter、QNX 部署。 |
| 生产 PKI/mTLS | 未找到完整生产 PKI/mTLS 闭环 | 当前有 HMAC/signature/key wrapping，但不等于生产 PKI | 原型级身份与签名机制 | CA、证书生命周期、mTLS、硬件密钥。 |
| Uptane 完整实现 | 未找到 Uptane 全角色/元数据/委托完整实现 | OTA 有安全机制但不能等同 Uptane | 借鉴安全 OTA 思路，具备 manifest、hash、key-grant、Gateway 校验 | Uptane roles、metadata、repository、director/image repo。 |
| CCC Digital Key 生产规范 | 未找到 CCC 合规/互操作证据 | 只有授权模型和 Gateway 判定代码 | 数字钥匙授权判定原型 | CCC 规范映射、移动端/车端互通、安全认证。 |
| 生产级 V2X trust management | 部分完成 | 有 candidate/reputation/threshold 代码，但多实例真实并发和生产 PKI/SCMS 未证 | V2X 候选池与声誉权重原型机制 | 多实例 DB 压测、证书/撤销列表、路侧设备接入。 |
| 生产级 QBFT 联盟链 | QBFT 配置存在，默认链为 Clique/dev | 未找到生产 QBFT 集群验收日志 | 具备 Besu/QBFT 配置基础，默认演示链为开发链 | 多节点 QBFT 部署、故障切换、权限治理。 |
| 完整 Merkle 证明生产系统 | 代码级 Merkle root/proof 存在，legacy batch_root 保留 | 未找到本次 live proof + anchor 全链路验收日志 | 新批次有代码级 Merkle root/proof，legacy batch_root 兼容；生产闭环待验证 | 端到端 proof 获取、验证、链上根对账测试。 |
| 所有高频数据上链 | 未实现/不应实现 | 架构是链下实时处理、链上低频可信摘要 | Besu 保存低频可信注册和 evidence 摘要 | 明确链上/链下数据分层。 |
| Console 直接安全判定 | 未找到证据 | Console 是可视化/管理，安全判定在 Gateway/Workers | Console 只展示和管理，不替代 Gateway/Worker 判定 | 权限边界和审计强化。 |
| Cloud API 车辆动作最终裁决 | 不成立 | Gateway 源码中进行 profile、binding、授权和安装校验 | Cloud API 治理编排，Gateway 车辆侧裁决 | 云-车策略同步一致性验证。 |
| Besu 实时控制数据库 | 不成立 | Besu 用于注册/锚定，实时控制在 Gateway/链下 | 低频可信注册和审计锚定 | 链上对象最小化。 |
| 100/500/1000 网关压测 | 未找到本次通过日志 | 只有脚本/设计/部分并发守护测试 | 容量测试待执行 | 执行并保存日志、指标、机器配置。 |
| 多实例 worker 并发 | 部分源代码/测试 | 未找到真实多实例 MySQL/Redis 并发压测 | 部分完成，需补实测 | 多 worker 部署、锁竞争、吞吐/延迟报告。 |
| 硬件在环 OTA | 未找到证据 | 当前以仿真器、Gateway runtime、脚本为主 | 仿真/原型验证 | HIL、ECU、真实分区、断电恢复测试。 |
| 合约测试全部通过 | 未找到 | `contracts node_modules not found` 导致 npm test skip | 合约源码和测试文件存在，本次未执行通过 | 安装依赖并运行 Hardhat test。 |
| Gateway C++ 全量测试通过 | 未找到本次 ctest | `ctest` 日志显示 No tests were found | C++ 测试源码和构建产物存在，需修正 ctest 注册/补运行日志 | 修 CMake/CTest 并保存结果。 |
| OTA rollback 完整闭环 | 部分字段/状态存在 | 未找到完整回滚测试日志 | 保留 rollback_available/slot 状态，回滚闭环待验证 | 增加失败回滚、断电恢复和版本回退测试。 |
| Command dispatcher | 计划中 | Ingress `commandsPoll` 返回 PLANNED，command worker 注释说明无 Cloud API enqueue path | 命令下发仍为计划/占位能力 | 实现 Cloud command producer、poll、ack、evidence 闭环。 |
| 前端页面等于功能完成 | 不成立 | 页面 build/typecheck 通过不证明后端闭环和实时数据存在 | 页面用于展示/管理，功能完成需结合 API、日志、测试 | 做端到端演示截图和 API 结果留档。 |
| 接口存在等于闭环完成 | 不成立 | 多个接口/脚本存在但缺少本次 live 日志 | 接口/脚本存在，运行结果待补验证 | 保存每条闭环的请求、响应、DB/链回执日志。 |
