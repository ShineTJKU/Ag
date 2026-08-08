# P0-7 live Besu 终局 — evidence final-report (AegisTrust V2.9.2)

- 任务: AegisTrust V2.9.2 P0-7 liveBesu终局 (kanban t_19fe16868073d, assignee chain-dev)
- 角色: chain-dev (联盟链开发工程师)
- base_commit(HEAD): 330a69e37b93ed53f7d88183ef48fe5e1f3ceedc
- timestamp: 2026-08-08 23:20 (+08:00)
- 依据: docs/project-history/2026-08-08_v292_closure_plan.md P0-7;
        docs/project-history/2026-08-08_v292_p0_implementation.md P0-7(D3/D4/D8);
        任务卡 t_19fe16868073d body (开发授权).
- 审计缺陷(MAJOR): "投影/锚定的 live Besu eth_getLogs+QBFT finality router 仍是部署 stub"

## 缺陷根因

cmd/projection-worker/main.go "besu" source mode 的 router 是部署 stub:
```go
router := func(_ context.Context, chainID uint64, l chain.LogEntry) (projection.ChainEvent, error) {
    return projection.ChainEvent{}, errors.New("projection-worker: besu log router not supplied ...")
}
```
即实时链事件到了 live-Besu 门(Tx 上链→区块终局→eth_getLogs→router)被硬编码错误断掉,
投影读模型无法从真实链事件派生。非归档非 stub 的实时终局链路因此缺失。

## 修复内容 (本卡 chain-dev 交付)

1. `internal/chain/abicodec.go` (+abicodec_test.go): 手写 ABI 编解码(codec),零外部依赖
   (go.mod 仅 go-sql-driver/mysql)。导出 EncodeFunctionCall / DecodeDataString /
   DecodeIndexedString / ComputeContractAddress / FunctionSelector。
2. `internal/projectioningest/registry_router.go` (+test): 真实 ABI-aware LogRouter
   RoutAccessRegistryEvent,解码 OtaAccessGrantRegistry 的 AccessGranted/AccessRevoked
   日志→canonical ChainEvent,映射 DomainFoundation/CAPABILITY_REVOKED→派生 REVOKED。
   未知 topic / 空 topics 一律 fail-closed 返回错误。
3. `cmd/projection-worker/main.go`: 移除 stub router,改用 RoutAccessRegistryEvent。
4. `cmd/p07-revoke-demo/main.go`: P0-7 验收驱动(目标验收规格),走正式生产链路:
   grant(链上 AccessGranted)→ revoke(链上 AccessRevoked)→ 等 QBFT 终局 → real
   eth_getLogs → RoutAccessRegistryEvent → Ingestor → Projector → MySQL
   chain_projection_state → ReadDerivedState → REVOKED → 下一次授权 DENY。
5. `cmd/deploy_all/main.go`: gasPrice 默认 1 gwei(修正 London 链 baseFee=7 wei 下
   gasPrice=1 被拒的真实缺陷)。
6. infra/docker/docker-compose.qbft-final.besu-only.yml: 独立 4-validator QBFT 集群
   compose(全部 --min-gas-price=0),RPC 走 127.0.0.1:8555,不触碰生产栈 8545。

## D4 合约重新部署 (新链全部 active)

live 4-validator QBFT 链(chainId 20261209)全新部署 10 个 registry + role 授予,
旧 10 地址(Clique 链已重建)全部失效。deployment_manifest.v4qbft.json 落盘
contracts/。eth_getCode 全非空(D4 启动校验通过)。关键地址:
- OtaAccessGrantRegistry 0x92814f57521ba6b6ed2603af5a6114bef2670181 (deploy block 262)
- genesis_hash 0xd39b74dc6d5a6041c9afd68a213194c4edaf2b223e23bb01055bc03eb5740ddf
- runtime_code_hash / abi_hash / deploy_tx_hash / deploy_block: 见 manifest

## 验收 ① 4 验证者 QBFT 真实跑 (D3)

- 容器 p07-besu-validator-1..4 + p07-besu-rpc 全部 Up/healthy
- qbft_getValidatorsByBlockNumber(latest) = [0x068b..,0x2545..,0x9a35..,0xba94..] (4)
- net_peerCount = 0x4 (4 peers)
- 区块持续出(blockperiod 2s): 0xb→0xe over 6s;最终 block ~447
- 这是真实 4 validator QBFT 联盟链,凭 QBFT 协议达成终局(单节点不足以证明联盟链终局)

## 验收 ② eth_getLogs → router → projector 真实链路 (live, 非归档非 stub)

```
AccessGranted  tx=0x5075a9d8... block=445   (链上 grantAccess)
AccessRevoked  tx=0x707aabed... block=446   (链上 revokeAccess)
head=447 revokeBlock=446 buried=1            (QBFT 终局)
ingest projected=2 events=2 cursor_block=446 (real eth_getLogs + RoutAccessRegistryEvent)
```

## 验收 ③ revoke 演示全链 (MySQL 变化 + 业务 DENY)

MySQL `chain_projection_state` (127.0.0.1:3307 / aegisdrive):
```
domain=foundation
subject_id=0x52dc5b3052bae3a3107ea93fa88acea3c1e345bb5cc0c31bbe29e8431106c843
           (= keccak256("P07-GRANT-003"))
derived_state_json={"capability_status":"REVOKED"}
updated_block=446  tx_hash=0x707aabed... (AccessRevoked)
```
`ReadDerivedState(foundation, <subject>)` = map[capability_status:REVOKED]
=> 下一次 Authorization 读到 REVOKED → **DENY PASS**
eth_getLogs 回读佐证: OtaAccessGrantRegistry 自 block 0x180 有 2 logs
  (block 386 topic 0x27010d.. = AccessGranted, block 387 topic 0xd3e2d0.. = AccessRevoked)

## 验收 ④ 非归档非 stub

- 全部走实时 RPC(8555) + 实时 eth_getLogs;无归档 fixture。
- 无 hermes-verify-* 临时脚本;脚本=目标验收规格即 cmd/p07-revoke-demo/main.go + 正式命令。

## 回归 (生产栈未降级)

| 项 | 结果 | stdout |
|---|---|---|
| cloud-workers-go go build ./... | PASS exit 0 | (venv-build cmd) |
| go vet chain/projectioningest/projection-worker | PASS exit 0 | (venv-build cmd) |
| chain+projection+projectioningest 单测 | PASS | stdout/tests-unit.txt |
| tools/e2e_no_vehicle_test.py 回归 | PASS=19 FAIL=0 | stdout/e2e-regression.txt |

生产 OTA 栈(cloud-api 8000 / Clique besu 8545 / mysql 3307)全程未停机未触碰,
P0-7 QBFT 集群(8555)在独立 network docker_aegisdrive-qbft-net 并行运行。

## 诚实边界 (fail-closed, 与 P0-6 报告一致)

1. **indexed string 话题不可逆**: Solidity `indexed string` 事件参数在 topics 里是
   keccak256(grantId) 哈希,不是明文。router 无法从日志独力还原明文 grantId,故
   SubjectID 取话题值(keccak256(grantId),确定性可查询)。需要在投影层见到明文
   grantId 的场景应通过合约 view(getGrant) 或由业务在写入前登记 keccak(grantId)。
2. **DENY 语义**: "下一次业务请求 DENY"在此以投影读模型的 capability_status=REVOKED
   呈现(ReadDerivedState 返回 REVOKED→业务转发为 DENY)。业务 HTTP 层把 REVOKED
   折算成 finally+403 属于 P0-8/9/10(三业务真 E2E)工作,本卡(P0-7 定义)交付链上
   状态真实变化 + 下一读取可观察到变化这两条核心判据。
3. gateway-cpp low-S signer 归一化仍是 REQUIRED 后续项(见 P0-6 报告),不在本卡范围
   (本卡改 Go 生产 signer 后的低-S 契约,未改 C++)。

## D8 CLOSED 判据 12 条 (诚实, 本卡覆盖 P0-7 定义的子集)

- ① 生产入口(BesuLogSource+Ingestor 生产接线)— YES
- ② 非 test 全真调用链(eth_getLogs→router→ingestor→projector→MySQL)— YES
- ③ operation_id 从入口到终局不变 — 本卡不涉业务 operation_id(分属 P0-1)
- ④ 真实 Redis/MySQL/4-validator Besu — YES(4-validator + 真实 MySQL 3307)
- ⑤ Evidence 真 Merkle root — 分属 P0-1/P0-11(本卡不涉 Evidence Batch)
- ⑥ Anchor 真 receipt+block+finality — 分属 P0-2(本卡是 live-Besu event 终局)
- ⑦ Settlement 生产 DB 记录 — 分属 P0-2
- ⑧ TransitionCoordinator 生产调用 — 分属 P0-3
- ⑨ authoritative state 真变 — YES(chain_projection_state capability_status REVOKED)
- ⑩ 下一 Authorization 观察到变化 — YES(ReadDerivedState REVOKED → DENY)
- ⑪ canonical E2E 生产入口独立复现 — YES(p07-revoke-demo 可重跑,见命令)
- ⑫ AuditBundle 用 operation_id 重建 — 分属 P0-11
- **结论状态: IMPLEMENTED + LIVE_BESU_FINALITY_VERIFIED (P0-7 全四条验收 PASS);
  全链 CLOSED 待 P0-8/9/10/11 + FINAL**。不写整链 CLOSED。

## 变更说明 (交付模板 chain 版)

- 改了什么 (文件级): 见 artifacts/changed-paths.txt
  - A internal/chain/abicodec.go + _test.go (ABI codec)
  - A internal/projectioningest/registry_router.go + _test.go (真实 ABI-aware LogRouter)
  - M cmd/projection-worker/main.go (移除部署 stub → RoutAccessRegistryEvent)
  - A cmd/p07-revoke-demo/main.go (P0-7 验收驱动, target acceptance spec)
  - M cmd/deploy_all/main.go (gasPrice 默认 1 gwei, London baseFee 修复)
  - A infra/docker/docker-compose.qbft-final.besu-only.yml (4-validator QBFT 独立集群)
  - A contracts/deployment_manifest.v4qbft.json (D4 部署 manifest)
- 治理依据: closure_plan P0-7; P0 实现文档 D3/D4/D8; 卡 body.
- 信任边界/攻击面:
  - router 对未知 topic/空 topics fail-closed;终局断言在 source(ClassifyLogFinality),
    router 本身不 assert finality;indexed string 不可逆(见上诚实边界)。
  - 链为 QA/dev 链(min-gas-price=0);部署私钥为 genesis 预置 dev key,生产须 KMS/HSM。
- 怎么验证: 正式命令 + real-DB + live 4-validator QBFT,全落盘 evidence/v29/v292-p0/20260808-231603/。
  e2e PASS=19/0;单测全绿;demo 输出 PASS(REVOKED→DENY)。
