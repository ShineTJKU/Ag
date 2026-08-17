# 12 — DEPLOYMENT / SERVICE IDENTITY MATRIX (AREA L)

调查范围: compose files (infra/docker/*.yml 多套)、Docker service 名、container 名、ports、health endpoints、worker 名、deployment docs、scripts。
模式: STRICT READ-ONLY 调查; 不修复、不选 canonical; canonical 归属由 owner 治理决定。
ref → commit 同 06 矩阵。

方法: 全 ref × 全部 compose 文件 blob 矩阵 + service/container/image/port/health 拓扑提取 (git show HEAD:...) + scripts/RUNBOOK/docs 引用审计 + git log 取证。

## 1. 服务身份拓扑 (service logical name → 各 compose 定义)

| SERVICE 逻辑名 | docker-compose.yml (409b1cb9) | qbft-final.yml (3299d1b8, 全 ref 一致) | aegisdrive-final.yml (a5dc4612@HEAD) | platform-production.yml (de90a701) | platform-qbft.yml (96e78feb) | cloud-chain.yml (bfe3fb54) | deploy/besu/docker-compose.yml (b711bed1) | infra/besu/docker-compose.yml (84e1abe3) |
|---|---|---|---|---|---|---|---|---|
| besu / qbft-rpc | aegisdrive-besu, hyperledger/besu:24.5.2, 8545 | qbft-rpc: aegisdrive/besu:24.5.2-qbft-final, 8545:8545 | besu: aegisdrive-besu-rpc, hyperledger/besu:24.12.0, 8545 | - | qbft-rpc: hyperledger/besu:24.12.0 | aegisdrive-besu-rpc, aegisdrive/besu:24.5.2-cloudchain-final, 8545 | 4×validator + besu-rpc, aegisdrive/besu:24.5.2-qbft-final, 8555→8545 | aegisdrive-besu, hyperledger/besu:24.5.2, clique, 8545 |
| cloud-api | aegisdrive-cloud-api | qbft-cloud-api: aegisdrive/cloud-api:12.10-qbft-final, 8000 | cloud-api: aegisdrive-cloud-api-go, 8000:8000 | cloud-api (无 image 标签) | cloud-api | cloud-api (见 cloud.yml) | - | - |
| console-web | aegisdrive-console-web | aegisdrive-qbft-console-web, 5173 | aegisdrive-console-web | console-web | console-web | console-web | - | - |
| mysql | aegisdrive-mysql | aegisdrive-qbft-mysql (mysql:8.4, 无宿主端口) | aegisdrive-mysql (mysql:8.4) | mysql (mysql:8.4) | mysql (mysql:8.4) | mysql | - | - |
| minio | aegisdrive-minio | aegisdrive-qbft-minio | aegisdrive-minio | minio | minio | minio | - | - |
| keri-verifier | - | - | HEAD: aegisdrive-keri-verifier-go (Go, apps/cloud-workers-go/Dockerfile.keri-verifier, KERI_GO_DSN), 8600 | - | - | - | - | - |
| gateway-cpp | - | aegisdrive-qbft-gateway-cpp | aegisdrive-gateway-cpp | - | - | - | - | - |
| workers (ota/evidence/anchor/...) | - | - | cloud-*-worker ×10 (WORKER_NAME: ota-worker/evidence-worker/anchor-worker/...) | - | - | - | - | - |
| qbft-init / qbft-rpc-check | - | qbft-init: python:3.12-slim | - | - | qbft-init: alpine:3.20 | besu-rpc-check: python:3.12-slim | - | - |

## 2. compose 文件身份矩阵 (blob 变体 → ref)

| 文件 | 变体数 | 变体 (blob 前8) | 说明 |
|---|---|---|---|
| infra/docker/docker-compose.qbft-final.yml | 1 | 3299d1b8[全部 28 ref] | 自 2026-07-04 initial upload 后未改 (git log: 0347eb8e) |
| infra/docker/docker-compose.aegisdrive-final.yml | 4 | a5dc4612[HEAD,main,g10,bfx,k01..k10,gc01,pa,pkt,prb,tag] | 3a726cf1[r11,r12a,r12b,r12c,r12cc,wip] | 2c78836e[g2m13] | 672a0dde[om,ise] | 活跃维护 (git log: 76e0e48c 2026-08-13 keri-verifier Go 化) |
| infra/docker/docker-compose.platform-production.yml | 1 | de90a701[全部含 om/ise] | 5 服务 "production" 命名 |
| infra/docker/docker-compose.platform-qbft.yml | 1 | 96e78feb[全部含 om/ise] | 全平台 + 4 validator |
| infra/docker/docker-compose.yml (base) | 2 | 409b1cb9[除 om,ise] | 7d774928[om,ise] | RUNBOOK 引用 |
| infra/docker/docker-compose.server.yml | 2 | 17467f61[除 om,ise] | 5c7c94fd[om,ise] | gateway-cpp build context 变更: apps/gateway-cpp vs cockpit-runtime/gateway-cpp |
| infra/docker/docker-compose.cloud.yml | 2 | 9bf67861[除 om,ise] | 36aea6e5[om,ise] | |
| infra/docker/docker-compose.runtime.yml | 2 | 78d82b40[除 om,ise] | 2fabe482[om,ise] | |
| infra/docker/docker-compose.platform-cloudchain.yml | 2 | c664cb62[除 om,ise] | 7ab21928[om,ise] | scripts/entrypoints/start-aegisdrive-local 引用 |
| infra/docker/docker-compose.cloud-chain.yml | 1 | bfe3fb54[全部含 om/ise] | |
| infra/docker/docker-compose.qbft-final.besu-only.yml | 1 | f9cf5c72[除 om,ise] (om MISSING) | container: p07-besu-validator-{1..4}/p07-besu-rpc |
| infra/docker/docker-compose.chain.yml == console.yml == edge-gateway.yml | 1 | fd7a3722[全部含 om/ise] | 三个文件名同一 blob |
| deploy/besu/docker-compose.yml | 1 | b711bed1[全部] (om 也有? 见下注) | "Canonical 4-validator network" (deploy/README) |
| infra/besu/docker-compose.yml | 1 | 84e1abe3[全部含 om/ise] | 单节点 clique |
| infra/docker/docker-compose.audit-test.yml / .test.yml / .v24-drill.yml / .qbft-preview.yml / .gwv2-test-override.yml | 1 各 | b9ed5adf / 724d20b0 / 6cae1dc4 / 1ad02767 / 1d5b8d22[wip only] | 测试/预览用 |

注: deploy/besu/docker-compose.yml 在 group-short 中列出的 ref 集合未包含 om/ise —— v1 矩阵显示 om/ise 该文件 MISSING (origin/main 无 deploy/ 目录)。deploy/besu 整套 (genesis/validators/docker-compose) 只在 main 线存在。

## 3. FINDINGS

### L-1 CRITICAL — 双 "final" compose 并存且互相矛盾 (MULTI_PRODUCTION_AUTHORITY)
- infra/docker/docker-compose.qbft-final.yml (3299d1b8, 全 ref 一致, 自 initial upload 未改, 4 validator QBFT, 自定义镜像 aegisdrive/besu:24.5.2-qbft-final + aegisdrive/cloud-api:12.10-qbft-final) vs infra/docker/docker-compose.aegisdrive-final.yml (4 变体, 活跃维护, 单 besu 节点 hyperledger/besu:24.12.0 + keri-verifier + 10 workers)。
- docs/deployment/besu_qbft_final_release.md 自称 "QBFT Final 是 AegisDrive 的多节点联盟链**本地预览**" 并引用 configs/env/qbft-final.*.example.env; docs/deployment/docker_network_contract.md 声明 "final Docker stack (docker-compose.aegisdrive-final.yml)"; deploy/README.md 称 deploy/besu/docker-compose.yml 为 "Canonical 4-validator network"。
- 三份文档各自指定不同 compose 为 final/canonical → 无单一生产权威。
- sha256: qbft-final.yml=34da3a2705d9..., aegisdrive-final@HEAD=d5192227c704..., @om=daee2bc15d29..., @r11=540718e5dc6f...
- runtime_impact: 运维按不同文档起栈会得到不同链拓扑 (4 validator QBFT vs 单节点 besu 24.12.0)、不同安全姿态 (见 G-5/G-6) 与不同镜像 tag。
- required_decision: 裁决生产拓扑单一权威; 明确各 "final" 命名文件的生命周期 (STALE_TOPOLOGY 标注)。

### L-2 HIGH — 同一 service 逻辑名 "besu/qbft-rpc" 映射到 4 种不同镜像/拓扑 (SAME_SERVICE_NAME_DIFFERENT_RUNTIME)
- hyperledger/besu:24.5.2 (base/chain/infra-besu, clique) vs aegisdrive/besu:24.5.2-qbft-final (qbft-final/besu-only/deploy-besu) vs aegisdrive/besu:24.5.2-cloudchain-final (cloud-chain) vs hyperledger/besu:24.12.0 (aegisdrive-final/platform-qbft)。
- container 名: aegisdrive-besu / aegisdrive-besu-rpc / aegisdrive-besu-qbft-rpc / p07-besu-rpc / besu-validator-{1..4} / qbft-rpc(compose 默认) → 同一逻辑角色 6 种 container 名。
- runtime_impact: 依赖 service 名的健康检查/监控/脚本在错误栈上指向错误节点。
- required_decision: 统一 service/container 命名约定并按拓扑分类 (CANONICAL/ALTERNATE/STALE)。

### L-3 HIGH — keri-verifier 服务身份: 同 logical name 两种实现 (RUNTIME_SOURCE_DRIFT)
- HEAD 线 (a5dc4612): image aegisdrive-keri-verifier-go, build apps/cloud-workers-go/Dockerfile.keri-verifier, env KERI_GO_DSN, port 8600; r11 线 (3a726cf1): image aegisdrive-keri-verifier (Python), build services/keri-verifier/Dockerfile, port 8600; 且 r11 线 gateway-v2 的 AEGIS_KERI_VERIFIER_URL 默认指向 :8080 而服务绑定 8600 → 自相矛盾。
- git log 76e0e48c (2026-08-13): "feat(keri): G10-C C1 compose replacement — keri-verifier service = Go implementation (logical name/port preserved)" → 明确记录实现替换但保持逻辑名。
- runtime_impact: 同一 compose 逻辑名在不同分支拉起不同实现 (Python vs Go), 依赖方 (healthcheck 语义、KERI_GO_DSN) 不同。
- required_decision: 实现替换需在同一 compose 版本内原子完成并删除旧路径 (避免逻辑名复用残留)。

### L-4 HIGH — "production" 命名的最小栈与完整栈并存 (MULTI_CANONICAL)
- docker-compose.platform-production.yml (de90a701, 5 服务: reverse-proxy/console-web/cloud-api/mysql/minio, 无 besu/workers/keri) 自称 production; 完整栈 (aegisdrive-final/qbft-final) 亦自称 final。
- runtime_impact: "production" 词义歧义 → 部署范围决策混乱 (缺链/缺验证服务)。
- required_decision: 重命名或明确分层 (platform = 平台面, final = 端到端面)。

### L-5 HIGH — qbft-final 栈自 initial upload 未更新 (STALE_TOPOLOGY)
- docker-compose.qbft-final.yml 最后提交 = 0347eb8e (2026-07-04 "Initial upload"); 其 cloud-api 镜像 tag 12.10 落后于其他栈 12.11; 无 keri-verifier/无 fail-closed env (G-5/G-6)。
- runtime_impact: 按 qbft-final 文档起栈 = 运行陈旧拓扑且无 KERI 组件。
- required_decision: 标注 STALE 或重建为与 aegisdrive-final 对齐。

### L-6 MAJOR — origin/main/ise 线保留老一代 compose (STALE_TOPOLOGY)
- docker-compose.yml/server/cloud/runtime/platform-cloudchain 在 om/ise 均为老 blob (7d774928/5c7c94fd/36aea6e5/2fabe482/7ab21928); gateway-cpp build context cockpit-runtime/gateway-cpp (om) vs apps/gateway-cpp (HEAD)。
- runtime_impact: 从 origin/main 部署 = 老构建路径/老拓扑。
- required_decision: 明确 origin/main 状态 (origin/main 停在 initial upload, 本地 main 已推进)。

### L-7 MAJOR — 部署文档互相矛盾 (OWNER_CONFLICT)
- besu_qbft_final_release.md → qbft-final.yml (本地预览); docker_network_contract.md → aegisdrive-final.yml (final stack); deploy/README.md → deploy/besu/docker-compose.yml (Canonical 4-validator, RPC 8555); RUNBOOK.md → docker-compose.yml (base); scripts/entrypoints/start-aegisdrive-local → platform-cloudchain.yml。
- runtime_impact: 新成员按不同文档操作得到不同环境。
- required_decision: 文档权威单一化 + 每份 compose 标注用途/生命周期。

### L-8 MINOR — 多 compose 复用同一文件 (NAMESPACE_SAFE_REUSE / IDENTICAL_COPY)
- docker-compose.chain.yml == docker-compose.console.yml == docker-compose.edge-gateway.yml (同一 blob fd7a3722) — 内容相同, 语义上分别为链/控制台/边缘, 属 namespace 复用; 但文件内容仅含 cloud-api/signal-hub/console-web/besu, 与文件名语义部分不符 (chain 文件也起 console) → 需 owner 复核。
- gwv2-test-override.yml 仅 wip 分支存在 (1d5b8d22) → 分支特有文件未合并。

## 4. Q6/Q7 补充 (服务/部署身份侧)

- 服务侧 Q6 等价问题: 同 service logical name (besu/qbft-rpc/keri-verifier/cloud-api) 在不同 compose/分支存在不同 image/command/port/env/healthcheck/依赖 → 是 (L-1..L-3, L-5)。
- 端口身份: qbft-rpc 8545 (qbft-final/platform-qbft) vs 8555→8545 (deploy/besu) vs 8545 (base/cloud-chain/aegisdrive-final); mysql 无宿主端口 (qbft-final) vs 33308 (实况容器); keri-verifier 8600; console 5173/4173 (chain.yml 5173:4173 与 aegisdrive-final 5173 不同映射)。

## 5. 计数汇总 (AREA L)

- 冲突数: 8 (L-1..L-8)
- CRITICAL: 1 (L-1) / HIGH: 4 (L-2, L-3, L-4, L-5) / MAJOR: 2 (L-6, L-7) / MINOR: 1 (L-8)
- 是否阻塞: 部分阻塞 — L-1 (双 final 拓扑 + 双 besu 镜像/共识) 使 "生产栈是哪套" 无法判定; L-2/L-3 影响跨栈互操作与监控。
- 需要的 governance decision: ① 生产拓扑单一权威 (qbft-final vs aegisdrive-final vs platform-*) 及各自生命周期标注; ② service/container 命名规范; ③ keri-verifier 实现替换收敛; ④ 部署文档权威化; ⑤ origin/main/ise 老栈处置。
