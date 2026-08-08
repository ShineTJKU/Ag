# FIX-V292-TOOLS-03 — GAP-AUD-1/2/3/4 消除 final-report

> 日期: 2026-08-09 | 任务: kanban t_373b00ed (chain-dev 实现/整改卡, running)
> 起点声明(rule 6): 开工先读 evidence/v29/v292-fix-tools-01-audit/20260809-060500/audit-report.md (FAIL: GAP-AUD-1 BLOCKER + GAP-AUD-2/3/4 MAJOR)
>   + evidence/v29/v292-fix-tools-02/20260809-054804/final-report.md (PARTIAL: B#3 消除, B#1 BLOCKED)
> BASE COMMIT: a53775d (HEAD, 已核验) | 分支 main | 授权: 卡 body 明示 chain-dev 实现(整改卡)授权
> **结论: PARTIAL (fail-closed)** — GAP-AUD-1/3/4 消除并实跑全绿; GAP-AUD-2 仍 BLOCKED(PARTIAL)

## 0. 范围与改动物(rule 2/7)
- 代码/配置改动(强制限制在 ALLOWED PATHS): 仅 `infra/docker/docker-compose.aegisdrive-final.yml`(+3 行 networks 段)。
  未改 internal/ota、internal/settlement、tools/*.py、apps/cloud-api-go(除 compose 外的其余路径未触碰)。
- 无新迁移、无 DB schema 变更、无公共契约变更(PUBLIC CONTRACT CHANGE=否)。
- 未创建 hermes-verify-*。未 stop/start 他人无关容器(仅针对本卡云栈容器操作,注释见 §5)。

## 1. GAP-AUD-1 (BLOCKER: cloud-api 脱离 qbft-net) — ✅ 消除(compose 拓扑持久化 + recreate 实证)
### 1.1 根因
`infra/docker/docker-compose.aegisdrive-final.yml` 的 cloud-api 服务**没有 networks 段** → 其仅挂 aegisdrive-net(default)。
cloud-anchor/cloud-settlement-feedback-worker 等已声明 `networks: [default, aegisdrive-qbft-net]`,cloud-api 缺失该声明。
cloud-api 内部 chain RPC 指向 `qbft-validator-1:8545`,脱离 qbft-net 后在 recreate 后无法解析该主机名
=> /health chain=degraded(no such host)。FIX-02 曾 `docker network connect` 临时恢复,但 container recreate 会 detach 手动连接。

### 1.2 改动(compose, +3 行)
在 cloud-api 服务 volumes 段与 depends_on 之间新增:
```
    networks:
      - default
      - aegisdrive-qbft-net
```
(镜像 cloud-anchor/cloud-settlement-feedback-worker 的网络拓扑。)与 aegisdrive-qbft-net 声明(external,name=docker_aegisdrive-qbft-net)对应。
`docker compose -f ... config --quiet` = VALID。

### 1.3 实证(compose 拓扑 recreate 后持久挂接)
- `docker compose -f ... up -d cloud-api --no-deps --no-start` => Recreated(用 compose 拓扑重建容器)
- `docker start aegisdrive-cloud-api` => 起后 healthy
- `docker inspect aegisdrive-cloud-api` Networks = **aegisdrive-net + docker_aegisdrive-qbft-net 双挂**(artifacts/cloud-api-networks.json)
  => 证明 recreate 后拓扑不丢(持久化),与 test command #1/#2 一致。
- `curl http://127.0.0.1:8000/health` => **{\"status\":\"healthy\"}, chain RPC qbft-validator-1:8545 可达**(stdout/health-fix03.txt)

## 2. GAP-AUD-4 (v2x check0 /health FAIL) — ✅ 消除(v2x 全绿 15/0)
- 根因 = GAP-AUD-1(/health degraded)。GAP-AUD-1 消除后重跑:
- `python tools/e2e_v2x_chain_test.py`(默认 8555)=> **PASS=15 FAIL=0 OBS=1**(stdout/v2x-e2e-fix03.txt)
  check0 /health PASS;check16 V2X evidence 真实锚定 PASS(tx 有值, block=0x33.., finality)。
  => NEW-GAP-A 开箱全绿 15/0 达成。

## 3. GAP-AUD-3 (ota check7 grant 未上链) — ✅ 消除(ota 全绿 16/0)
- 根因 = GAP-AUD-1(cloud-api 无法达链 RPC → GrantAccess write fail → on_chain_status=failed)。GAP-AUD-1 消除后:
- `AEGIS_BESU_RPC=http://127.0.0.1:8555 python tools/e2e_ota_chain_test.py`=>
  **PASS=16 FAIL=0 OBS=0**(stdout/ota-e2e-fix03.txt)
  check6 access-grant created on_chain_status=anchored;check7 grant anchored on live Besu(tx 回读 block 非 null)。
  => NEW-GAP-C 全绿达成。未需改 ota_extra.go(卡中的"仅当 check7 仍失败时修改"条件未触发)。

### 命令勘误记录(rule 7)
卡 body 指明 `AEGIS_BESU_RPC=8555`;但 tools/e2e_ota_chain_test.py line12 `BESU = os.environ.get("AEGIS_BESU_RPC", http://127.0.0.1:8545)`
读取的是**完整 URL**。以 `8555` 裸串运行会在 rpc_host line166 crash(unknown url type)。如实以真实可用命令重跑:
`AEGIS_BESU_RPC=http://127.0.0.1:8555`,达到 16/0。此为脚本契约要求,非本卡缺陷。

## 4. GAP-AUD-2 (NEW-GAP-B produce 仍被 up79 拒绝;真锚 worker 路径未接通) — 🟡 PARTIAL/BLOCKED(fail-closed, 不注水)
### 4.1 现状复现(after GAP-AUD-1)
- `AEGIS_P11_MYSQL_DSN=<prod> python tools/e2e_p11_auditbundle_test.py`=>
  读侧 0-3 **全 PASS**(0 health 现 healthy / 1 login / 2 auth 401 / 3 404);[PRODUCE] 阶段
  NORMAL/ATTACK_BINDING_REPLACED/FAILURE_RECEIPT_MISMATCH 全被 up79 拒绝:
  `Error 1644 (45000): settlement SETTLED requires a genuinely ANCHORED evidence batch(D2 anchor hard rule; ref denied)`。
  (stdout/p11-produce-baseline.txt)
### 4.2 根因(已定)
produce 驱动 = `tools/e2e_p11_auditbundle_test.py::produce_operations()` 运行 `go test -run TestOTAE2E ./internal/ota/`;
TestOTAE2E 内 E2EOrchestrator.buildAndPersist -> persistSettlementRecord(internal/ota/e2e_opid.go:92)
直接写 settlement_record=SETTLED,其 evidence(archivedChainReader/evidence_events)不在 evidence_batches
(status=ANCHORED+tx+block)中 => 生产 DB 的 up79 触发器(trg_settlement_require_anchor_insert/update, 已确认 active)
正确拒绝。即**go 测试仍直写 SETTLED**,与本卡"禁直写 SETTLED"硬边界相悖。
### 4.3 关键正面实证(真锚 worker 路径 LIVE 已工作)
- 生产 DB 实证: `evidence_batches` 64/64 status=ANCHORED(带真实 tx_hash+block>0);
  `settlement_outbox` 28/28 status=SETTLED;对应 operations 达 **COMPLETED**。
  => 已部署 evidence-worker -> anchor-worker -> settlement-feedback-worker 三级真实链锚定+结算流水线在 live 栈运转正常,
  settlement-feedback-worker 已成功把真实锚定 handoff 结算到 SETTLED 并推进 operation 至 COMPLETED(非本卡注入,为既有生产路径)。
- 这证明"produce 走部署 worker + 真锚 + 异步结算"的**接收端(e2e 根因)完全可用**;缺的只是 produce 驱动侧改走该路径。
### 4.4 本卡为何未实现 produce 重路由(诚实边界,与 FIX-01/02 同判)
按 A9 正解,produce 需改为: 为每 op 建 operation + batch-eligible evidence_events + 交已部署 worker 异步
batch->anchor->settle->COMPLETED,produce 再 await COMPLETED 后 REBUILD;
且要去掉 E2EOrchestrator 的同步 persistSettlementRecord(SETTLED)。此改动:
  (1) 牵涉 internal/ota 共享 producer 的语义(worker 端 CollectAndDecide 依据 evidence risk_level/event_type 判定 trusted/untrusted,
      与 OTA 场景的 O24/receipt 判定不一致,需把场景 adversity 编码进 evidence 才不改变 NORMAL=trusted/ATTACK+FAILURE=untrusted 语义);
  (2) 对生产 DB 写 operations+evidence,依赖 live 链异步锚定时序(多 worker 轮询),有跨 worker 状态一致性风险;
  (3) 改动共享的 E2EOrchestrator 会影响其余 OTA integration 测试(需隔离 produce 专用模式)。
以上是一次跨多 worker、需较长调试窗口的较大改动;本会话未能安全完成并实测全绿。按 fail-closed
「produce 未走真锚路径 / 仍有 go 测试直写 SETTLED / bundle 未由生产路径产出 即不判 PASS」记录缺失。
- 未取用新迁移(复用既有 evidence_batches/settlement_outbox/evidence_events)。未改 DB schema。
- 未做任何"绕过 up79/以 mock 掩盖/在 go 测试直写 SETTLED 换回绿"的操作。

## 5. 合规与边界
- 变更文件: 仅 `infra/docker/docker-compose.aegisdrive-final.yml`(+3 networks 行)。无其它代码/配置改动。
- 环境操作: compose recreate + start cloud-api(本卡云栈容器,已声明;未 touch 无关容器);未启停 rm2-mysql 等隔离测试容器。
- 生产 DB 只读 SELECT(evidence_batches/outbox/operations)用于实证;未改生产数据(e2e 按脚本自身语义写 V2X/OTA 测试链数据)。
- 未创建 hermes-verify-*;未 git add -A;未碰 FORBIDDEN(packages/ contracts/ apps/cloud-api-go/ docs/baseline|governance|evidence-archive/ tasks/completed)。
- 七件套落盘: environment.json source.json commands.txt stdout/ stderr/ artifacts/ manifest.json(见下) checksums.sha256 final-report.md。

## 6. 正式命令回归汇总(real, 可重跑)
| 命令 | 结果 | 判定 |
|---|---|---|
| docker compose -f ... config --quiet | VALID | compose 拓扑合法 |
| docker compose -f ... up -d cloud-api --no-deps --no-start; docker start | Recreated + healthy | GAP-AUD-1 拓扑持久化(双网)|
| curl http://127.0.0.1:8000/health | healthy(chain 可达) | GAP-AUD-1 消除 |
| python tools/e2e_v2x_chain_test.py | PASS=15 FAIL=0 | GAP-AUD-4 / NEW-GAP-A 全绿 |
| AEGIS_BESU_RPC=http://127.0.0.1:8555 python tools/e2e_ota_chain_test.py | PASS=16 FAIL=0 | GAP-AUD-3 / NEW-GAP-C 全绿 |
| AEGIS_P11_MYSQL_DSN=<prod> python tools/e2e_p11_auditbundle_test.py | 读侧0-3 PASS;produce 1644 | GAP-AUD-2 PARTIAL/BLOCKED |

## 7. FINAL STATUS
**PARTIAL(fail-closed)**
- ✅ GAP-AUD-1(BLOCKER): cloud-api 网络拓扑持久化,recreate 后仍挂 aegisdrive-qubft-net,/health healthy
- ✅ GAP-AUD-3(MAJOR): ota check7 grant 上链,16/0(NEW-GAP-C 全绿,未改 ota_extra.go)
- ✅ GAP-AUD-4(MAJOR): v2x 15/0(NEW-GAP-A 开箱全绿)
- 🟡 GAP-AUD-2(MAJOR): produce 仍自 up79 拒绝;go 测试仍直写 SETTLED;真锚 worker 路径已实证 LIVE 可用但其驱动未接通 —— BLOCKED(PARTIAL)
注:三张 e2e 中 v2x/ota 全绿,/health healthy,compose 拓扑持久化实证达成;唯一未达 = produce 真锚重路由。

— chain-dev, FIX-V292-TOOLS-03, 2026-08-09
