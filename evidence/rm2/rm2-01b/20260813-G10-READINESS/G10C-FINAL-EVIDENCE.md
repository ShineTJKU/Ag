# RM2-01B G10-C — Python KERI Physical Retirement 证据

**日期**：2026-08-13
**BASE**：9acc3181
**状态**：G10-C COMPLETE（Python runtime removed；Go sole authority；G0-G10 完成）
**G10 FINAL STATUS = COMPLETE**（本报告 + 独立审计）

## 1. 执行摘要

```text
Python KERI runtime/source = REMOVED（services/keri-verifier 12 文件 git rm，-1175 行）
Go keri-verifier = 唯一 canonical 服务（保留逻辑名 keri-verifier，端口 8600）
旧容器/镜像 = 清理（container removed, image untagged）
```

## 2. Hard Gates 结果（HG-C1..C10 全 PASS）

```text
HG-C1 Python KERI runtime = 0
   docker ps -a → aegisdrive-keri-verifier 已删（Exited → rm -f）
   docker images → aegisdrive-keri-verifier:latest untagged
   Python 源码 services/keri-verifier git rm ✓

HG-C2 compose: Python verifier service = 0, Go = 1
   keri-verifier 服务定义 → image aegisdrive-keri-verifier-go（Go Dockerfile）
   context = apps/cloud-workers-go，Dockerfile.keri-verifier
   container_name 保留 aegisdrive-keri-verifier（逻辑名不变）

HG-C3 production references Python KERI = 0
   git grep apps/infra/tools/scripts：无 keriverifier/kel_engine/keripy import
   唯一命中 tools/e2e_keri_control_test.py（TEST ONLY）→ 标注 LEGACY_TEST_ONLY
   gateway env 已指 keri-verifier:8600（Go）

HG-C4 Go-only clean startup = PASS
   容器启动：listening on :8600 (authority=go)
   HTTP 可达：/state 未知 AID → 404 AID_UNKNOWN（Python 兼容 fail-closed）

HG-C5 ICP/ROT/IXN/witness/recovery/state = PASS
   Go-only 集成套件（TestG6|TestG7|TestG9B|TestG9D|TestG9F|TestG10B）exit 0

HG-C6 restart + DurableKELStore reload = PASS
   TestG9D_HG6（restart state unchanged）+ TestG10B5（DB backup/restore）

HG-C7 Go/DB unavailable → fail-closed，NO Python fallback
   TestG9F_HG7（DB closed → error，no double-write）+ Python 已删（无 fallback 可能）

HG-C8 shared Python dependencies accidentally removed = 0
   keripy/falcon 仅 services/keri-verifier 使用（R6 确认）；删除后无其他服务依赖

HG-C9 legacy evidence/oracle fixtures preserved
   evidence/rm2/rm2-01b/ 全保留（G1-G10 证据、G8 differential、keripy oracle facts）
   control_event_fixture.json 迁移至 Go testdata（G1/G2 测试继续 PASS）
   G8 harness 保留（Python absent 时 SKIP，TEST_ONLY_LEGACY_ORACLE）

HG-C10 repo search production Python refs = 0
   apps/infra/tools/scripts 无 Python KERI 实现引用（逻辑名 keri-verifier 保留）
```

## 3. 执行明细

```text
C0 evidence delta（635ad63e）：8080 根因 = connection refused（未监听端口），非死循环
C1 compose/runtime replacement（76e0e48c）：Go 实现 + Dockerfile.keri-verifier
C2 删除 Python runtime/source（5156d04d）：services/keri-verifier git rm + 容器/镜像清理
C3 fallback/rollback 清理：compose env 已指 Go；无 KERI fallback 残留
C4 legacy oracle 解耦（5156d04d）：G8/G9C Python absent 时 SKIP（integration tag）
C5 clean startup（b5957df4）：Go 容器启动 + HTTP 404 fail-closed 验证
C6 Go-only rehearsal（b5957df4）：全套集成 exit 0
C7 restart/durable recovery：TestG9D_HG6 + TestG10B5 PASS
C8 dependency sweep（b5957df4）：e2e_keri_control_test.py LEGACY_TEST_ONLY，bin gitignore
```

## 4. 最终状态

```text
ACTIVE KERI AUTHORITY = GO
PYTHON KERI SOURCE/RUNTIME = REMOVED
PYTHON KERI CONTAINER = ABSENT
PRODUCTION CALLERS TO PYTHON = 0
PYTHON FALLBACK = 0

GO CLEAN START = PASS
GO RESTART = PASS
GO DURABLE RECOVERY = PASS
GO DEFECT = 0

HISTORICAL KERI EVIDENCE = PRESERVED

ADR-011 G0-G10 = COMPLETE
PYTHON → GO KERI MIGRATION = COMPLETE
```

## 5. 保留（历史材料，不删）

```text
evidence/rm2/rm2-01b/（G1-G10 全部证据）
G8 differential harness（TEST_ONLY_LEGACY_ORACLE，Python absent 时 SKIP）
control_event_fixture.json（迁移至 Go testdata）
tools/e2e_keri_control_test.py（LEGACY_TEST_ONLY，标注不可运行）
ADR-011 + 全部决策文档
```
