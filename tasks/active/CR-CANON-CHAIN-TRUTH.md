# TASK: CR-CANON-CHAIN-TRUTH 链/合约真值收敛

## 状态
| decision_status | RATIFIED（D6） | implementation_status | NOT_STARTED |
| registry 依据 | CLASS.CONTRACT + CLASS.CHAIN + chain_truth{} |

## 目标
形成单向链：deployment artifact → canonical registry → runtime resolution。2026-08-15 live 链 = NEW_DEPLOYMENT_BASELINE：previous deployment identity 显式 RETIRED/HISTORICAL 并记录 transition/ref；contract addresses = deployment-scoped 单一 manifest；chain id/genesis/validator set/contracts 绑定同一 deployment identity。

## 范围
- 部署身份记录（新旧 deployment identity、transition ref、RETIRED 标记）
- 单一地址权威 manifest（五家族收敛）+ 删除 contracts.go 静默回退（f-2）
- 运行配置（RPC/合约地址/chain id）改为从 registry 解析（f-9 生成式消费）
- 旧 manifest 作废流程（f-4）

## 禁止
- 静默覆盖旧链真值；"当前 live"自动使历史文档失效

## 验收
1. 部署身份链文档（previous=RETIRED/HISTORICAL + transition/ref）；2. 单地址 manifest + 生成式消费；3. fail-closed 校验基于新 baseline 通过；4. 无多地址家族存活于运行路径。
