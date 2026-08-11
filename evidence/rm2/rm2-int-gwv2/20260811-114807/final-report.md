# RM2-INT-GWV2 — Gateway-v2 Integration Acceptance (Layer 2) progress report
> run-id: evidence/rm2/rm2-int-gwv2/20260811-114807 @2026-08-11 11:48 (+08)
> 角色: backend-dev（云端后端开发）| 任务: kanban RM2-INT-GWV2 (assignee=backend-dev, status=running)
> 分支/HEAD: main @ c9b419d（本 run 新增 1 提交）
> 授权: 任务卡 tasks/active/RM2-INT-GWV2-LAYER2.md 声明 开发授权 = YES

## 0. 起点声明（开工先读）
- 权威范围来源:
  - tasks/active/RM2-INT-GWV2-LAYER2.md（开发授权 YES；3 缺口定义；允许修改路径；验收命令）
  - docs/governance/RM2_P2_SEQUENCING_FULL_CLOSURE.md §2（Layer 2 分层验收定义）
  - 前置只读核对: evidence/rm2/rm2-int-gwv2/20260811-104520/final-report.md（前一轮 BLOCKED，3 缺口）
  - 前置 RM2-11: evidence/rm2/rm2-11/20260811-103207（DONE → 解锁本卡）
- 授权判定: 本卡明确授权实现 Gateway-v2 集成验收（修复 build + e2e 工具 + live E2E + CUTOVER）。
  本 run 按授权执行了允许路径 apps/aegistrust-gateway-go/**（build 修复）。

## 1. 结论摘要（fail-closed，诚实状态）
| 缺口 | 状态 | 说明 |
|---|---|---|
| #1 go.sum 卫生 / clean build | CLOSED（已验证+提交） | 单行 go.sum 修复；build+vet+test EXIT 0；commit c9b419d |
| #2 e2e 工具命中生产接口 8081 | BLOCKED | gateway-v2 容器缺有效 trust anchor + keri-verifier 端口错配；无法进入 ready 态 |
| #3 TASK-020 CUTOVER（三域 live compose E2E） | BLOCKED | 依赖 #2；另需 cloud OTA_PERMIT_SIGNER 键 + 真实 KERI ACTIVE 态 |

整体 Layer 2 = 未完（NOT_YET_ACCEPTED）。本 run 仅闭合缺口 #1（真实缺陷修复），
缺口 #2/#3 因环境与接线缺口如实标记 BLOCKED，未伪造 PASS。任务卡提交条件（全 PASS）未成立。

## 2. 缺口 #1 修复与验证（CLOSED）
根因: apps/aegistrust-gateway-go/go.sum 缺 golang.org/x/sys@v0.6.0/go.mod 模块图条目
（go-isatty v0.0.20 依赖该最低版本），导致 clean checkout 下 go build ./... 报
"golang.org/x/sys@v0.6.0: missing go.sum entry for go.mod file"。

修复: 新增权威 go.sum 图条目
golang.org/x/sys v0.6.0/go.mod h1:oPkhp1MJrh7nUepCBck5+mAzfO9JrbApNNgaTdGDITg=
（h1 经 sum.golang.org 权威核验）。未升级任何依赖版本（modernc.org/sqlite 仍 v1.46.1，
golang.org/x/sys 仍 v0.37.0），未改动 go.mod。

验证（正式命令，原始输出见本目录 *.txt）:
| 项 | 命令 | 结果 |
|---|---|---|
| gateway-go build | go build ./... | build_exit=0 |
| gateway-go vet | go vet ./... | vet_exit=0 |
| gateway-go test | go test ./... | all packages ok, test_exit=0 |
| cloud-api-go build | go build ./... | build_exit=0 |
| cloud-api-go vet | go vet ./... | vet_exit=0 |
| 干净构建（CI 语义） | 拷贝 go.mod/go.sum/src → 全新 GOMODCACHE | build EXIT 0 |

注意（环境）: 本机默认 GOPATH/pkg/mod 存在先前会话遗留的依赖缓存损坏
（modernc.org/sqlite@v1.56.0 残留，非 go.mod 锁定版本），与本卡无关的缺陷。已用全新
GOMODCACHE（mod-clean-gwv2）复现并证明从零构建通过——即 CI 语义下仓库 go.mod/go.sum
本身是正确完备的。审计重放建议用干净 modcache。

提交: c9b419d fix(aegistrust-gateway-go): restore clean go.sum build block（仅 1 文件 1 行）。

## 3. 缺口 #2/#3 阻塞事实（fail-closed，如实 BLOCKED）
为驱动真实生产链（gateway-v2 8081 → 云 AuthorizeTyped → execution → evidence → settlement →
transition），实测发现以下接线/环境缺口（详见 environment.txt）:

1. gateway-v2 容器配置错误（infra/docker/docker-compose.aegisdrive-final.yml, gateway-v2 服务）:
   - AEGIS_KERI_VERIFIER_URL: http://keri-verifier:8080 — 实际 keri-verifier 监听 8600
     （services/keri-verifier __main__.py 默认 --port 8600；容器 127.0.0.1:8600->8600）。
     端口错配 → HTTPControlState 连接错端口 → ErrControlUnavailable。
   - AEGIS_AUTHORITY_TRUST_ANCHOR: ""（空）— gateway-v2 config.Validate() fail-closed 拒绝启动，
     实测 host 运行报 "fail-closed configuration missing: AEGIS_AUTHORITY_TRUST_ANCHOR"。
     必须提供云侧 permit 签名者的公钥 PEM（对应 OTA_PERMIT_SIGNER 私钥）。
2. 云侧 OTA permit 签名者未配置: running cloud-api 容器 env 无 OTA_PERMIT_SIGNER_PRIVATE_KEY
   （配置库 configs/env/* 亦无 dev 默认）→ 无法从生产路径签发 authorityprotocol.AuthorityPermit
   供 gateway-v2 验签。缺 key = 缺真实 permit = 无法驱动 ALLOW。
3. 无真实 KERI ACTIVE 控制态: demo AID EBvNZjP0xB4A0YcBWx1XZkqV0nWwBkM0wXr1X8HYbXJ
   GET /v1/aids/{aid}/state 返回 404（未 seed inception 事件）。gateway-v2 HTTPControlState
   返回非 2xx → ErrControlUnavailable → AUTHORITY_UNAVAILABLE。需先经生产接口
   POST /v1/events/verify 提交真实 KERI inception 事件使 control_state=ACTIVE。
4. Docker 容器构建网络限制: daemon 到 docker.io 直接 egress 超时；base 镜像经 docker client
   proxy(127.0.0.1:7890) 拉取；容器内 go mod download 需 --build-arg
   HTTP(S)_PROXY=http://host.docker.internal:7890。image aegisdrive-gateway-v2:latest 已成功构建。
   注: Dockerfile.gateway-v2 内含 RUN go mod tidy，该步骤在容器内同样有依赖升级风险，需复核。

## 4. 解除 #2/#3 BLOCK 所需（供治理/后续）
1. 配置云侧 OTA_PERMIT_SIGNER 私钥（或既有可签发 authorityprotocol.AuthorityPermit 的签名路径），
   将其对等公钥设为 gateway-v2 的 AEGIS_AUTHORITY_TRUST_ANCHOR。
2. 修正 compose gateway-v2 AEGIS_KERI_VERIFIER_URL 为 http://keri-verifier:8600。
3. 经生产接口向 keri-verifier 提交真实 KERI inception/rotation 事件，使目标 actor AID 控制态 ACTIVE，
   并让 envelope/permit 的 key_state_sequence 与之一致。
4. 由云生产路径（PermitIssuer/OTA permit gate）签发真实 authorityprotocol.AuthorityPermit，
   POST 到 gateway-v2 8081 /api/v2/gateway/operations，验证 permit-verify+consume（首攻后重放 CONFLICT），
   再接入云 evidence/anchor/settlement/transition worker 完成三域 live CUTOVER。
5. 复核 Dockerfile.gateway-v2 的 go mod tidy 步骤，避免容器内依赖漂移。

未满足上述 → Layer 2 保持 NOT_ACCEPTED（诚实状态，未伪造 PASS）。

## 5. 变更说明（本 run 交付）
- 改了什么: apps/aegistrust-gateway-go/go.sum 增 1 行（x/sys v0.6.0/go.mod 图条目）。
- 为什么: 修复 clean-build 失败（缺 graph go.sum 条目），不升级任何依赖（任务卡 Gap #1）。
- 怎么验证: go build/vet/test ./... EXIT 0（gateway-go、cloud-api-go）+ 全新 modcache 干净构建通过。

## 6. 建议状态
- kanban RM2-INT-GWV2: 保持 running（Gap #1 已闭合并提交；Gap #2/#3 需上述接线继续）。
  建议治理裁定是否授权下述接线改动（compose env + keri seeding + cloud signer key）后继续 Gap #2/#3。

## 7. 补充核实（no-copy + production-path 真相）
- 生产 HTTP 表面（service.go）只做 permit-verify+consume + journal RECEIVED；execution→evidence→
  settlement→transition 在 8081 路径**未接线**（ota/digitalkey/v2x 引擎无生产调用方）。这进一步
  印证 Layer 2 全链缺口：不是配置问题就能闭合，gateway-v2 生产接口当前根本没实现执行/证据/结算/变更步骤。
- no-copy: 生产接口层面 gateway-v2 未复制云权威语义（Eligibility/Capability/AuthorizeTyped/RiskPolicy
  /TransitionRequirement 均 NONE）。但存在**未接线的** internal/v2x ApplySettlement（本地 TrustScale 变更），
  若未来接入生产即为 no-copy 违约，需治理裁定。详见 no-copy.txt。
