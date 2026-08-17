# 17 — UPSTREAM BOUNDARY MATRIX（KERI 上游边界矩阵）

```text
AUDIT_HEAD   = 67e8ef23eaaf677e0de11481db22a884f4d8d135
BRANCH       = feature/rm2-01b-keri-go
READ_ONLY    = YES
GENERATED    = 2026-08-15
```

**KERI/KEL 规范所有者 = KERI WORKLINE**（禁止后端重新设计 KERI；本轮只审计后端如何消费/持久化/投影上游结果）。
证据来源：DIRECT（CR-009 §1.2、ADR-012 存在）/ ARCHIVED-20260815 / UNKNOWN。

| UPSTREAM OBJECT | OWNER | BACKEND INPUT CONTRACT | BACKEND MAY CACHE? | BACKEND MAY PROJECT? | BACKEND MAY REDEFINE? | BACKEND FAIL-CLOSED BEHAVIOR | 现状核验 | EVIDENCE |
|---|---|---|---|---|---|---|---|---|
| KEL state / KEL valid | KERI WORKLINE | verifier relay（GET /v1/aids/{aid}/state @:8600） | 可缓存（kel_current_state 表 2 行） | 可投影（control_states） | **MUST NOT** | 上游不可达 → UNKNOWN/UNAVAILABLE，不得降级 VERIFIED | relay fail-closed PASS（测试）；cache 未发现越权重解释 | ARCHIVED：verifier live；relay 测试 PASS |
| KERI key | KERI WORKLINE | 上游管理 | 否（不得改写） | 否 | **MUST NOT rewrite** | 不得本地改写 | 未发现仓库代码改写 KERI key | ARCHIVED NONE-FOUND 项 |
| KERI VERIFIED / validity | KERI WORKLINE | relay 结果 | 可缓存 | 可投影 | **MUST NOT synthesize** | 禁止本地合成 VERIFIED | 未发现合成路径；但 control_states 合成行可被标 AUTHORITATIVE（VEH-F10）——投影层违规风险 | ARCHIVED VEH-F10 |
| RootControlEpoch | KERI WORKLINE | 上游（CR-009 §1.2 out of scope） | 可缓存 | 可投影 | **MUST NOT** | 未就绪 → UNKNOWN | 后端消费证据 UNKNOWN（未在代码定位消费点） | DIRECT：CR-009 §1.2 |
| CapabilityEpoch | KERI WORKLINE | 上游 | 可缓存 | 可投影 | **MUST NOT** | 未就绪 → UNKNOWN | 同上 UNKNOWN | DIRECT：CR-009 §1.2 |
| EffectiveAuthority | KERI WORKLINE | 上游 canonical output | 可缓存 | 可投影 | **MUST NOT** | 未就绪 → UNKNOWN/BLOCKED_BY_EXTERNAL | 投影标注风险（VEH-F10） | DIRECT：CR-009 §1.2；ARCHIVED VEH-F10 |
| KERI control outbox（keri_control_outbox） | KERI WORKLINE（外部写者 kb05-e3-worker） | 上游写、后端读/结算 | 否 | 否 | **MUST NOT** | 仓库代码无引用（FS-10） | 8-4 行 PENDING/FAILED；propose FAILED 40 次 | ARCHIVED FS-10 |

## 后端 MUST NOT 清单核验

| 禁令 | 核验结果 | EVIDENCE |
|---|---|---|
| create fake KEL state | 未发现仓库代码直接伪造 KEL 行；但 kel_current_state 存在 2 行（来源为外部写者/测试残留，非后端伪造） | ARCHIVED：kel_current_state=2 |
| rewrite KERI key | 未发现 | ARCHIVED NONE-FOUND |
| reinterpret KERI validity | 未发现直接重解释；**控制面投影标注 AUTHORITATIVE 且不重验（VEH-F10）** 是间接重解释风险 | ARCHIVED VEH-F10 |
| synthesize KERI VERIFIED | 未发现合成 VERIFIED 路径 | ARCHIVED |
| bypass upstream result | relay fail-closed PASS（未绕过）；但 verifier 在 8600 的 DAKO aid 返回 ACTIVE-but-empty，投影层未校验空键/空 digest | ARCHIVED：DAKO ACTIVE-but-empty |

## COUNT SUMMARY

```text
UPSTREAM_OBJECT_COUNT = 7
KERI_BOUNDARY_VIOLATION_COUNT = 0（直接违反）
KERI_PROJECTION_RISK_COUNT = 2（VEH-F10 AUTHORITATIVE 误标；DAKO 空状态未校验）
BACKEND_CAN_REDEFINE_COUNT = 0（全部 MUST NOT）
UNKNOWN_BACKEND_CONSUMPTION_COUNT = 2（RootControlEpoch/CapabilityEpoch 消费点未定位）
KERI_BOUNDARY_CLEAR = NO（投影边界未冻结）
```
