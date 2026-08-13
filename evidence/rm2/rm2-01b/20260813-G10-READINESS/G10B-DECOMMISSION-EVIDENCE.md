# RM2-01B G10-B — Python-OFF Decommission Rehearsal 证据

**日期**：2026-08-13
**BASE**：78814e58（G10-A）
**状态**：G10-B COMPLETE（Python runtime OFF；Go sole authority；rollback RETIRED）
**G10-C PHYSICAL REMOVAL = HOLD（待用户授权）**

## 0. 决策（用户拍板）

```text
B1 = NO Python replay / RETIRE runtime rollback / USE Go durable recovery
     （单向前进；不扩大旧系统代码面）
B2 = FIX/NORMALIZE ports before rehearsal（CONTAINER_PORT=8600 统一）
```

## 1. B0 Port/Routing Normalization（fd69e666）

```text
核查 7 项 listener（详见 G10B-B0-PORT-NORMALIZATION.md）：
  漂移：gateway AEGIS_KERI_VERIFIER_URL 默认 http://keri-verifier:8080
       （8080 是 gateway 自身端口 → 默认配置死循环，从未正确连上 verifier）
  修复：Go LISTEN_ADDR 默认 :8700 → :8600（CONTAINER_PORT 统一）
        compose gateway env 默认 8080 → 8600
  冻结：CONTAINER_PORT=8600（Python/Go 统一），HOST_TEST_PORT=8600
  → HG-6（无端口漂移）PASS
```

## 2. B1 Go Authoritative Checkpoint（8e180ef8）

```text
checkpoint 生成器（buildCheckpoint）：
  authority=GO / schema_version=1 / AID count / per-AID
  tip digest / sequence / ilk / KEL history count / slot-version count /
  backup id / timestamp
  实测：AID=1, sn=1, ilk=rot, tip=EHTEQ9hGz2..., history=2, slots=2
  → 恢复基础 = Go DB backup → DurableKELStore → authoritative reconstruction
```

## 3. B2 Python rollback 正式退役（本证据）

```text
PRE-G10:   Python = rollback-retained
G10-B 后:  Python = legacy comparison target only
            Python runtime rollback capability = RETIRED
            恢复路径 = Go DB backup → DurableKELStore（不再回 Python）

设计变化明确：Go 出问题 → 从 Go durable state 恢复，NOT 回 Python。
```

## 4. B3 Python KERI container STOPPED（HG-1）

```text
停止前：Up 3 hours (healthy)  127.0.0.1:8600->8600/tcp
docker stop aegisdrive-keri-verifier → Exited (137)
确认：docker ps -a --filter name=keri → Exited（NOT RUNNING）
```

## 5. B4 Go-only Production-path Rehearsal（HG-1/HG-2/HG-3）

```text
Python OFF 下（go test -run "TestG9B|TestG9D|TestG9F"）exit 0：
  HG-1: Python process NOT RUNNING ✓
  ICP/ROT/IXN/Witness/Recovery//state/Restart/Durable reload 全 PASS
  G9C（MODE-0 Python-primary）→ SKIP（TEST_ONLY_LEGACY_ORACLE，MODE 0 退役）
  HG-2: production callers = Go（G9C 是 TEST ONLY，非生产依赖）
  HG-3: fail-closed 保持（G9F HG-7：Go/DB 不可用 → 错误，无 fallback）
```

## 6. B5 DB Backup/Restore 灾备演练（HG-4/HG-5）

```text
G10B5_DBRecoveryRehearsal PASS：
  建立 ICP→ROT 链 → "crash"（close store）→ "restore"（fresh store 同 DB）
  → tip/sn/ilk/keys 不变，slot1 保留，history 保留
  → checkpoint tip == restored tip
  HG-4（persistence recovery）/ HG-5（backup/restore）PASS
```

## 7. B6 Dependency/Caller Observation（HG-7）

```text
Python OFF 下完整 Go-only 套件 exit 0：
  TestG6|TestG7|TestG9B|TestG9D|TestG9F|TestG10B → ok（14.4s）
  无 connection refused to Python / 无 hidden Python dependency /
  无 fallback attempt / 无 startup wait-for-python / 无 healthcheck 依赖
  → HG-7 PASS
```

## 8. 最终状态

```text
PYTHON_RUNTIME = OFF
PRODUCTION_CALLERS_TO_PYTHON = 0
PYTHON_ROLLBACK = FORMALLY RETIRED
GO_AUTHORITY = SOLE
GO_DURABLE_RECOVERY = PASS
GO_DB_BACKUP_RESTORE = PASS
HIDDEN_PYTHON_DEPENDENCY = 0
PORT/ROUTING_DRIFT = 0
GO_DEFECT = 0

G10-B STATUS = COMPLETE
G10-C PHYSICAL REMOVAL = HOLD（待用户授权）
```

## 9. 保留清单（G10-B 不删除）

```text
services/keri-verifier/（源码 + Dockerfile）
keripy / Falcon 依赖（requirements.lock）
G8 Python differential harness（TEST_ONLY_LEGACY_ORACLE）
历史 fixtures / evidence
```
