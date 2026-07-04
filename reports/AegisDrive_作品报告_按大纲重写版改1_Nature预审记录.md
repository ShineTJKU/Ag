# Nature 风格预审记录

## Review setup
- Input scope: AegisDrive 作品报告整合稿，含摘要、五章正文、代码依据表、机制图和控制台截图。
- Assessment boundary: 当前材料主要证明工程原型和竞赛展示闭环，不等同于生产级车联网安全产品或真实车辆道路试验。
- Shared manuscript claim summary: AegisDrive 将可信接入、车端网关最终判定、链上注册锚定和控制台审计整合为车联网安全验证平台。
- Visible evidence base: Go 接入协议与校验代码、C++ 网关策略、Python 仿真器、Solidity 注册表、Vue 控制台、截图与生成图。
- Missing materials affecting confidence: 缺真实硬件网关、真实 CAN/SOME/IP/KUKSA 接入、高并发车队测试、生产 QBFT 部署与统计性能数据。

## Reviewer 1
- Overall assessment: 技术链条清晰，最强点是把安全入口、网关策略和证据链放在同一条执行路径上。
- Major concern: 性能和生产稳定性证据仍以结构和演示为主，缺真实并发和故障恢复数据。
- Technical failings to address: 增加真实数据库/Redis/Besu 多实例测试、Gateway 集成测试和硬件接口验证。

## Reviewer 2
- Overall assessment: 作品的原创性来自系统组合和边界定义，而不是单一算法突破。
- Major concern: 需要避免把竞赛原型表述为完整生产系统。
- Technical failings to address: 明确 PLANNED 能力和部分实现能力的边界，保留后续扩展清单。

## Reviewer 3
- Overall assessment: 对非车联网安全读者而言，稿件需要先解释“为什么网关是最终决策点”，再进入模块细节。
- Major concern: 截图不能替代机制图和证据路径图。
- Technical failings to address: 用多面板图呈现入口、策略、链上锚定和验证矩阵。

## Cross-review synthesis
- Consensus strengths: 贡献边界比旧稿更清楚，工程事实可追溯到具体代码。
- Consensus technical risks: 真实硬件、生产部署和高并发测试仍未建立。
- Most important revision: 把“平台已完成什么”和“仍待验证什么”分开写，并用机制图减少口号式表述。

## Risk / unsupported claims
- 不应写“生产级全链路安全已完成”。
- 不应声称所有攻击已被系统覆盖。
- 不应把演示环境中的链上状态等同于真实生产联盟链治理。
