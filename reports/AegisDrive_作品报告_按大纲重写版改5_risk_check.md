# risk_check.md

## 禁止词检查
| 禁止表达 | 处理结果 |
|---|---|
| 完整Merkle证明系统 | 正文未使用 |
| 生产级QBFT已完成 | 正文未使用 |
| 真实车规总线已打通 | 正文未使用 |
| 所有高频数据上链 | 正文未使用 |

## 降格措辞
- 标题使用“设计与原型验证”。
- 摘要使用“平台原型”“原型设计与仿真验证结果”。
- 3.5 使用“主要原型闭环”。
- 2.5 统一使用“批次摘要（非完整 Merkle tree）”。

## 需要绑定证据的论断
| 论断 | 当前证据路径 | 风险 |
|---|---|---|
| HMAC、nonce、seq、限流、拒绝流 | apps/vehicle-ingress-go/internal/ingress/server.go；apps/vehicle-ingress-go/internal/protocol/protocol.go | 仍需附拒绝流日志或单测截图 |
| OTA AES-GCM、key grant、A/B slot | apps/cloud-api-go/internal/ota；apps/gateway-cpp/src/gateway_ota_runtime.cpp；apps/gateway-cpp/src/ota_decryptor.cpp | 仍需附安装日志与哈希不一致测试 |
| 批次摘要与真实链上回执 | apps/cloud-workers-go/internal/evidence/worker.go；apps/cloud-workers-go/internal/anchor/worker.go | 已降格为批次摘要，仍需附 tx receipt |
| V2X 候选池与声誉权重 | apps/cloud-workers-go/internal/v2x/policy.go；apps/cloud-workers-go/internal/v2x/worker.go；apps/gateway-cpp/src/v2x_policy.cpp | 多实例并发仍待补测 |
| 数字钥匙授权源可信 | apps/gateway-cpp/src/digital_key_policy.cpp；apps/gateway-cpp/src/gateway_api_routes.cpp；apps/cloud-api-go/internal/http/router.go | 仍需附授权过期、撤销测试记录 |
| 链写白名单代理 | docs/security/cloud_api_chain_write_boundary.md；apps/cloud-api-go/internal/http/router.go；contracts/contracts/*.sol | Besu 开发链不能写成生产 QBFT |

## 结论
改5版可以作为竞赛作品报告提交。若用于更正式的学术投稿或评审材料，应补充运行日志、测试截图、压测结果和配置文件证据。
