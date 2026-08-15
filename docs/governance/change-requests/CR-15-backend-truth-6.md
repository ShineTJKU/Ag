# CR-15 T6 Critical Side-Effect Semantics（关键副作用语义新建）

| 字段 | 值 |
|------|-----|
| 状态 | SUBMITTED（待逐项评审授权） |
| 提交人 | 收敛 Agent（依据 CR-009 授权拆分） |
| 授权日期 | （待拍板） |
| 关联 | CR-009（AUTHORIZED）· 规范 §9 T6 · 协议 T6 |

## 1. 变更原因

全仓无统一"请求成功意味着什么"规则：主副作用失败仍返回成功（EV-04/08）、审计/证据/outbox 失败被吞（OTA-F08、V2X-F07）、链尝试前写 anchored audit（OTA-F05）、nil EvidenceService 仍返回 EVIDENCED（OTA-F09）、RowsAffected 不检查（DK-F8）——静默部分成功。

## 2. 当前问题

- EV-04/EV-08：吞错/部分副作用
- OTA-F05：审计先于链尝试；OTA-F08：审计失败被吞；OTA-F09：无证据仍 EVIDENCED
- V2X-F07：evidence 写失败被吞
- DK-F8：RowsAffected 不检查（200 no-op）

## 3. 受影响范围

CREATE NEW：`docs/protocols/CRITICAL_SIDE_EFFECT_SEMANTICS_V1.md`

## 4. 不受影响范围

- KERI 工作线（只消费 frozen output）；
- 本 CR 为协议冻结（Wave 0），不实现生产代码；
- 纯实现缺陷（规范 §11）由 Wave 1 任务包执行。

## 5. 设计决策

1. 三类副作用：TRANSACTIONAL_MANDATORY / DURABLE_EXTERNAL / BEST_EFFORT_OBSERVABILITY（§9.2）
2. Canonical Business Result：APPLIED/PENDING/BLOCKED/FAILED + HTTP 映射（§9.3）
3. RowsAffected==0 不得 silent success（§9.4）
4. Audit actor 必须来自认证上下文（§9.5）；Evidence 同事务或 durable outbox（§9.6/§9.7）
5. Action Matrix（§9.8）作为各 mutation 的强制语义表

## 6. 公共接口变化

所有 governed mutation 的语义结果统一为 APPLIED/PENDING/BLOCKED/FAILED；外部最终性未完成前禁止宣称 ANCHORED/ACTIVE/COMPLETED/SETTLED/EXECUTED

## 7. 状态机变化

见规范对应章节 transition 定义；非法转换返回 STATE_CONFLICT，禁止 silently coerce。

## 8. 失败语义

按规范对应章节；关键副作用禁止静默失败（GI-05）。

## 9. 实现文件范围（Wave 0 仅文档）

```text
docs/protocols/CRITICAL_SIDE_EFFECT_SEMANTICS_V1.md（新建）
```

## 10. 测试要求（Wave 0 验收）

规范 §18 T6 矩阵 6 项 + §9.10（mandatory failure 无 silent success / external down→PENDING/BLOCKED/FAILED / restart outbox 恢复 / duplicate worker 幂等 / failure injection 覆盖 DB、Evidence、Outbox、Besu、MinIO、Gateway）

## 11. 证据要求

```text
evidence/current/CR-15-<TASK>/<timestamp>/
  git_status.txt / git_log.txt / changed_paths.txt
  contract_revision.md            # 契约修订 diff + 版本
  acceptance_matrix.md            # 规范 §18 对应矩阵逐项
  manifest.sha256
```

## 12. 回滚方案

Wave 0 仅改文档，git revert 可回滚；数据迁移遵循 NO_BLIND_REWRITE（规范 §13）。

## 13. 授权状态

NOT AUTHORIZED — 待逐项评审拍板

授权人（收敛 Agent / 人工）签名与日期：____