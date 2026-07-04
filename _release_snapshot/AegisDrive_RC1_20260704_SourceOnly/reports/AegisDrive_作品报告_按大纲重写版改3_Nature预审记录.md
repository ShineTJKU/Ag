# Nature 风格预审记录

## Review setup
- Input scope: AegisDrive 作品报告改3稿，含学术化正文、文献综述、机制图、证据链图和控制台截图。
- Assessment boundary: 该材料证明工程原型与竞赛展示闭环，不证明量产级车辆安全系统。
- Shared manuscript claim summary: AegisDrive 将可信接入、车端网关判定、链上注册锚定和控制台审计组织为车联网安全验证平台，并用相关研究说明该设计的依据。
- Visible evidence base: 报告给出了文献到设计映射图、体系架构图、接入机制图、网关策略图、证据锚定图和实验界面截图。
- Missing materials affecting confidence: 缺真实硬件、真实道路环境、高并发、多节点故障恢复和生产级密钥治理实验。

## Reviewer 1
- Overall assessment: 技术边界比上一版更清楚，正文避免了代码转述，机制图承担了实现细节解释。
- Major concern: 缺少定量性能指标，成熟度和覆盖矩阵属于归纳表达。
- Technical failings: 需要后续补充真实硬件、并发和故障恢复数据。

## Reviewer 2
- Overall assessment: 作品贡献是系统性集成和安全边界设计，不是单一算法突破。
- Major concern: broad-impact 表述需要保持竞赛原型边界。
- Technical failings: 生产级 PKI 和 QBFT 运行证据仍不足。

## Reviewer 3
- Overall assessment: 图文结构更接近高影响力论文写法，先给问题和机制，再给实验。
- Major concern: 部分界面截图仍是演示佐证，不能替代实验统计。
- Technical failings: 建议在后续版本加入指标表和更多对照实验。

## Cross-review synthesis
- Consensus strengths: 学术化表达更完整，相关研究与设计机制之间建立了清晰映射，代码依赖从正文移入图件，报告整体更连贯。
- Consensus risks: 真实部署证据、性能数据和生产安全治理仍不足。
- Priority revision: 若用于更正式投稿，应补充量化评测、消融实验、对比基线和更严格的文献覆盖审计。

## Risk / unsupported claims
- 不应声称系统已达到量产车辆安全产品标准。
- 不应声称所有 V2X 或数字钥匙攻击均已覆盖。
- 不应把演示链环境等同于生产联盟链治理。
