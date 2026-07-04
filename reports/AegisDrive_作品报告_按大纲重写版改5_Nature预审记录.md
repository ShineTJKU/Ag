# Nature 风格预审记录

## Review setup
- Input scope: AegisDrive 作品报告改5稿，含法规与研究背景、双平面架构、权责边界、可信接入、Redis Streams 工人、OTA、证据、V2X、数字钥匙、成熟度矩阵、证据要求和引用核验。
- Assessment boundary: 该材料证明竞赛原型和仿真验证闭环，不证明量产车规系统已经完成。
- Shared manuscript claim summary: AegisDrive 将车端可信网关、云端治理编排、链上可信注册和车辆数字孪生验证组织为车联网安全实验平台。
- Visible evidence base: 源码中的 Cloud API、Vehicle Ingress、C++ Gateway policy、Go workers、Besu 合约和控制台页面。
- Missing materials affecting confidence: 真实车载接口、生产 PKI/mTLS、QBFT 联盟链、真实大规模压测与硬件在环测试仍需补充。

## Reviewer 1
- Overall assessment: 改5稿在改4基础上进一步降低了过度声称风险，能解释为什么网关是最终安全决策点，也说明哪些结论需要代码、测试或日志支撑。
- Who would be interested in the results, and why: 车联网安全教学、竞赛评审和原型系统研究者会关注其可复现实验链路。
- Major strengths: 双平面架构、入口分流、链写边界、成熟度矩阵和每节证据要求减少了过度声称风险。
- Major concerns: 性能部分仍缺真实 100/500/1000 网关压测数据。
- Technical failings that need to be addressed before the case is established: 需要补充真实并发实验、真实硬件接口和生产级密钥体系。
- Assessment against Nature-style criteria: 技术可靠性边界清楚，但广泛科学意义主要停留在工程原型层面。
- Recommendation posture: 适合作品赛报告，不宜表述为生产级研究论文结论。

## Reviewer 2
- Overall assessment: 法规与标准背景真实，新增 Blockchain-IoT 与 IoV 研究进展后，作品与近期研究的关系更清楚。
- Who would be interested in the results, and why: 对合规驱动的车云安全平台设计感兴趣的读者会关注权责边界。
- Major strengths: 不把前端、云 API 和链上写操作混为一谈，避免了常见架构误写。
- Major concerns: GitHub 写作技巧引用已删除，但本项目与已有系统的定量对照仍不足。
- Technical failings that need to be addressed before the case is established: 需要把测试结果转化为可重复指标。
- Assessment against Nature-style criteria: 写法更接近高影响力论文的机制说明，但证据等级仍是竞赛原型。
- Recommendation posture: 建议保留诚实边界，避免使用“生产可用”“全面验证”等措辞。

## Reviewer 3
- Overall assessment: 图组承担了代码字段与机制关系的解释，正文没有直接堆代码，证据要求段能帮助评审区分源码支持与待补日志。
- Who would be interested in the results, and why: 非本项目开发者可以通过图理解消息、工人、证据和链上回执的关系。
- Major strengths: V2X、数字钥匙、OTA 和证据机制均形成独立图示。
- Major concerns: 图较多，答辩版可再压缩为 4 张核心图。
- Technical failings that need to be addressed before the case is established: 截图仍主要来自演示环境，后续应增加运行日志和测试报告证据。
- Assessment against Nature-style criteria: 可读性较好，但需要更多数据支撑其工程强度。
- Recommendation posture: 作为作品报告可提交，若投学术会议需补充定量实验。

## Cross-review synthesis
- Consensus strengths: 定位、架构边界、成熟度表达、引用核验和证据要求较清晰。
- Consensus technical risks: 真实硬件、生产链、PKI/mTLS、高并发和真实 Merkle tree 尚未完成。
- Where emphasis differs: Reviewer 1 关注技术验证，Reviewer 2 关注法规和标准背景，Reviewer 3 关注可读性和图表。
- Broad-interest / significance readout: 作品的价值在于把车联网多域安全机制组织为可演示闭环，而非提出单一新算法。
- Most important issues to resolve before a strong Nature-style case is established: 增加真实规模实验、硬件在环验证、基线对照和故障恢复测试。

## Risk / unsupported claims
- 不应声称已经完成生产级 QBFT、生产 PKI、mTLS、真实车载总线接入或完整 Merkle tree。
- 不应把 Python 仿真器写成安全决策核心。
- 不应把 Console Web 写成链写入口或车辆动作判定点。
