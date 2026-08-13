# RM2-01B G8 — Python ↔ Go System Differential Parity Policy (S1-S6)

**日期**：2026-08-13
**BASE**：2076af83
**状态**：G8-A parity policy gate（harness 前冻结）

## G8 GOAL

证明现有业务调用从 Python KERI 服务迁移到 Go KERI 服务后，在**冻结协议语义
和 HTTP contract** 范围内保持行为等价。

## 权威优先级（frozen）

```text
1. ADR-011 frozen decisions
2. keripy 1.3.6 protocol semantics
3. frozen G7 HTTP contract
4. legacy Python implementation behavior

如果 4 与 1/2 冲突 → 记录 LEGACY_PYTHON_DEFECT，不要求 Go 复制 bug
```

## S1 — Python/Go 两套 HTTP 服务如何完全隔离运行？

```text
Python：aegisdrive-keri-verifier 容器（keripy 1.3.6 + kel_engine + falcon）
  独立 HTTP 端口（容器内 8600 / host 映射）
  内存 kel_store（无 MySQL）——Python 侧不持久化（真实架构）
  clean state = 新进程/新容器实例

Go：内部 keri 包 VerifierAPI（api.go）
  独立 HTTP 端口（httptest.Server 或独立 listener）
  DurableKELStore → MySQL aegisdrive_rm2_test（独立 kel_* 表）
  clean state = DROP kel_* 表 + 新 schema（kelTestBootstrap）

隔离保证：
  不共享 mutable KEL state
  不共享 DB 连接（Python 无 DB / Go 独立表）
  每 scenario 前强制 clean state
```

## S2 — 哪些响应字段允许 normalization？

```text
允许归一化（不参与 exact compare）：
  verified_at            —— 时间戳，必然不同
  detail（内部 wording）  —— Python traceback 文本 vs Go error 文本
  transaction IDs / uuid —— 无（当前 API 无此字段）
  witness_state_digest   —— Python 的 digest 语义与 Go 可能不同
                            （Python: kel_engine 具体实现，非规范）
  next_commitment        —— Python 是字符串形式，Go 也是；语义比较
                            （multi-key 场景按权威优先级分类）

禁止归一化（必须 exact）：
  HTTP status
  machine error code（reason / error 字段）
  aid
  sequence / seq
  event_digest
  ilk
  keys
  status（ACTIVE/FORKED/DISPUTED）
  valid（bool）
  recovery（bool）
  verification_source（按 contract 恒为 "keri-verifier"）
```

## S3 — 哪些字段必须 byte/semantic exact？

```text
semantic exact（值必须一致，格式允许等价）：
  HTTP status
  machine error code（reason/error）
  aid
  sequence
  event_digest
  keys（数组元素逐一相等）
  next_commitment（1-key 场景；multi-key 按权威优先级）
  witness state（toad 满足/不足 的 accept/reject 判定）
  authoritative current state（/state 的 sequence/ilk/keys）
```

## S4 — intentional divergence 如何表示？

```text
分类枚举：
  PARITY                 —— 完全一致
  EXPECTED_DIVERGENCE    —— 已知有意差异（带 reason + normative_oracle）
  PYTHON_DEFECT          —— Python 行为违反 oracle/ADR（如 kel_engine concat bug）
  GO_DEFECT              —— Go 行为违反 oracle/contract（需 remediation）
  ORACLE_AMBIGUITY       —— oracle 未定义/无法判定
  NOT_COMPARABLE         —— 架构性不可比（如 Python 非 durable）
```

## S5 — 每个 scenario 如何保证 clean state？

```text
Python：每次 scenario 用新 Habery（temp=True）进程内引擎，或重启容器
        —— harness 内每个 scenario 重建 KELEngine（内存）
Go：每次 scenario 前：
    DROP TABLE kel_events, kel_slot_versions, kel_first_seen,
             kel_current_state, schema_metadata
    NewDurableKELStore（重建 schema）
    保证无跨 scenario 状态残留
```

## S6 — restart 场景如何比较？

```text
Python：非 durable（内存 kel_store）
  → restart 比较标记 NOT_COMPARABLE / ARCHITECTURAL_DIVERGENCE
  → 不伪造 parity（HG-4 要求）

Go：durable（MySQL）
  restart = 重新 open DB + NewDurableKELStore + GET /state
  比较 restart 前后 /state 是否一致（HG-4）
```

## Comparator 输出格式（机器可读）

```json
{
  "scenario": "S24-backward-recovery",
  "python": { "status": 200, "code": "..." },
  "go": { "status": 200, "code": "..." },
  "classification": "PARITY"
}
```

```json
{
  "scenario": "S14-2key-rotation",
  "classification": "EXPECTED_DIVERGENCE",
  "reason": "LEGACY_PYTHON_MULTIKEY_NEXT_COMMITMENT_BUG",
  "normative_oracle": "keripy-1.3.6",
  "go_action_required": false
}
```

## Mismatch 处理纪律（重要）

```text
发现 mismatch 后不立即改代码：

Mismatch
   ↓
protocol oracle violation?
HTTP contract violation?
legacy Python defect?
normalization issue?
test harness issue?
   ↓
classification
   ↓
只有 GO_DEFECT 才修改 Go
```

避免 differential harness 反过来把已正确的 G1-G7 改坏。

## 场景矩阵（S01-S32）

```text
A 基础：      S01 valid ICP / S02 exact replay / S03 valid ROT /
              S04 ICP→ROT→ROT / S05 unknown AID state
B 签名输入：  S06 bad sig / S07 index OOB / S08 malformed JSON /
              S09 SAID tamper / S10 wrong prior
C Fork：      S11 same (aid,sn) diff event / S12 replay accepted
D Multi-key： S13 2-key ICP / S14 2-key rot kt=2 / S15 only 1/2 sigs /
              S16 duplicate signer / S17 uncommitted future key
E Witness：   S18 toad satisfied / S19 insufficient / S20 duplicate receipt /
              S21 non-witness receipt / S22 wrong-event receipt
F Recovery：  S23 same-sn recovery / S24 backward sn3→rot2 /
              S25 current=rot recovery / S26 recovery<=lastEst /
              S27 wrong prior / S28 uncommitted key
G Persist：   S29 chain restart / S30 recovery restart /
              S31 historical sn3 survives / S32 slot2 multi-version restart
```

## G8 Hard Gates

```text
HG-1 普通单 key API parity：ICP→ROT，Python/Go status+code+/state 全一致
HG-2 2-key 正确语义：keripy=ACCEPT Go=ACCEPT legacy Python=REJECT
     → EXPECTED_DIVERGENCE / LEGACY_PYTHON_DEFECT / GO ACTION=NONE
HG-3 Recovery authoritative tip：ICP0..IXN3→ROT2，/state sequence=2 ilk=rot
     （durable history 保留 sn3）
HG-4 restart：Go /state before == after；Python → NOT_COMPARABLE
HG-5 错误映射：bad sig/fork/unknown/malformed/illegal recovery
     比较 status + machine code，不比 detail 逐字
```

## 最终报告必答

```text
TOTAL SCENARIOS / PARITY / EXPECTED DIVERGENCE / PYTHON DEFECT /
GO DEFECT / ORACLE AMBIGUITY /
HTTP CONTRACT PARITY / PROTOCOL PARITY / RECOVERY PARITY /
WITNESS PARITY / PERSISTENCE-RESTART PARITY / UNRESOLVED GO DEFECTS
```

```text
仅当 GO_DEFECT=0 且 ORACLE_AMBIGUITY=0 且所有 HG PASS
→ G8 FINAL STATUS = COMPLETE
```
