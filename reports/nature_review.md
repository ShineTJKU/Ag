# Nature 风格预审记录

## Review setup
- Input scope: 重构后的 AegisDrive 作品赛报告、事实清单、测试矩阵、图片清单和风险自检。
- Assessment boundary: 仅依据本地报告与工程证据，不评价未运行的真实车规环境、生产 QBFT 或真实车辆总线。
- Shared manuscript claim summary: 报告主张 AegisDrive 是车端可信网关、云端治理编排、链上可信注册和车辆数字孪生验证构成的竞赛级闭环原型。
- Visible evidence base: Go/Python/前端测试日志，Vehicle Ingress、Cloud API、Workers、Gateway、contracts、infra 与 docs 源码映射，12 张重绘机制图。
- Missing materials affecting confidence: 合约 hardhat 测试未运行，C++ ctest 无注册测试，Besu live receipt、V2X 多实例并发和 OTA/Digital Key 端到端演示日志仍需补充。

## Reviewer 1
- Overall assessment: 报告的工程边界明显强于旧稿，尤其是双平面架构、Gateway 最终裁决、Ingress/Workers 数据平面和链写代理边界表达清楚。
- Major strengths: 测试章节表格化，未运行项没有伪装成通过；Evidence 与 QBFT 的表述较克制。
- Major concerns: OTA、Digital Key、V2X 的端到端运行证据仍不足，C++ Gateway 缺少注册测试削弱了“车辆侧核心”的证明力度。
- Recommendation posture: 适合作品赛提交，但若用于高等级科研投稿，需要补充端到端日志和容量实验。

## Reviewer 2
- Overall assessment: 作品定位从泛化平台收敛为“车端可信网关 + 云端治理 + 链上注册 + 数字孪生验证”的闭环原型，区别于普通区块链存证系统。
- Major strengths: 研究背景加入法规标准和 Blockchain-IoT/IoV 综述，创新点能被评审记住。
- Major concerns: 与 Uptane、CCC Digital Key、SCMS 的对比仍以机制级讨论为主，尚未提供严格的特性矩阵或基准实验。
- Recommendation posture: 竞赛报告逻辑成立；科研论文还需加强对照实验。

## Reviewer 3
- Overall assessment: 图件重绘后可读性明显提升，正文不再用源码路径替代论证，附录承担证据索引功能。
- Major strengths: 12 张图均服务于正文机制解释，测试覆盖矩阵避免虚假通过率。
- Major concerns: Word 中长表较多，若现场答辩使用，建议另做一版精简 PPT 或摘要页。
- Recommendation posture: 可作为正式作品报告版本，后续可进一步压缩表格并补截图证据。

## Cross-review synthesis
- Consensus strengths: 定位准确、边界诚实、图文一致、测试不造假。
- Consensus technical risks: C++ Gateway 测试、合约测试、Besu live receipt、V2X 多实例、OTA/DK 端到端日志仍是主要短板。
- Most important issues to resolve: 补齐端到端演示日志和关键失败用例截图；为 Gateway 建立可运行 ctest 或集成测试；运行合约 compile/test 并记录部署地址与 receipt。

## Risk / unsupported claims
- 未见“生产级 QBFT 已完成”“完整生产级 Merkle 证明系统”“真实车规总线已接入”等越界表述。
- 当前报告对 merkle_root/proof 的表述采用保守口径，符合本次证据边界。
