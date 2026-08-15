# CR-12 T3 Backend Truth Semantics（后端真值语义新建）

| 字段 | 值 |
|------|-----|
| 状态 | SUBMITTED（待逐项评审授权） |
| 提交人 | 收敛 Agent（依据 CR-009 授权拆分） |
| 授权日期 | （待拍板） |
| 关联 | CR-009（AUTHORIZED）· 规范 §6 T3 · 协议 T3 |

## 1. 变更原因

全仓无 backend-wide truth 契约；chain_confirmed:true（DK-F2）、fake +30d expiry（DK-F3）、chain_connected:true（EV-04）、peer ids/total_tx 编造（EV-05）、runtime 自检恒 PASS（VEH-F11）、trust metrics 启发式（GOV-02）、audit actor 默认 SYSTEM（AUD-02）等，都是"无权威事实被合成真值"。

## 2. 当前问题

规范 §18 T3 矩阵 6 项 + §6.11（全仓扫描无未授权 true/ACTIVE/NORMAL fallback；known false vs unknown 独立测试；dependency down 不返回正常/成功真值；configured vs observed 可区分）

## 3. 受影响范围

- DK-F2/F3：chain_confirmed / 假过期
- EV-04/EV-05：chain_connected / peer / total_tx
- VEH-F11：runtime 自检恒 PASS
- GOV-02/03、AUD-02/03：启发式指标 / 空占位 / actor 默认

## 4. 不受影响范围

- KERI 工作线（只消费 frozen output）；
- 本 CR 为协议冻结（Wave 0），不实现生产代码；
- 纯实现缺陷（规范 §11 IMPLEMENTATION_DEFECT_ONLY）不在本 CR 定义语义，由 Wave 1 任务包执行。

## 5. 设计决策

CREATE NEW：`docs/protocols/BACKEND_TRUTH_SEMANTICS_V1.md`（规范 §6 全文）；建立 Fact<T> 模型 + 权威/新鲜度/可用性分类 + canonical reason codes

## 6. 公共接口变化

1. Fact<T> = value/availability/freshness/authority/reason_code/source_ref/observed_at（§6.2）
2. Availability（AVAILABLE/UNAVAILABLE/UNKNOWN/NOT_APPLICABLE）+ Freshness（CURRENT/STALE/UNKNOWN）+ Authority（AUTHORITATIVE/DERIVED/AGGREGATED/CONFIGURED/UNKNOWN）（§6.3-6.5）
3. KNOWN FALSE != UNKNOWN；禁止 missing→true/false/ACTIVE/NORMAL/LOW/TRUSTED/expiry（§6.6-6.7）
4. Reason codes 由 PIA-01 registry 管理（§6.8）

## 7. 状态机变化

见 §6 与规范对应章节 transition/finality 定义；非法转换返回 STATE_CONFLICT / FAILED / BLOCKED，禁止静默。

## 8. 失败语义

按规范对应章节 failure semantics 表；关键副作用禁止静默失败（GI-05）。

## 9. 实现文件范围（Wave 0 仅文档）

安全字段可溯源（GI-07）；配置元数据 authority=CONFIGURED；无权威事实返回 UNKNOWN/UNAVAILABLE + reason

## 10. 测试要求（Wave 0 验收）

```text
docs/protocols/BACKEND_TRUTH_SEMANTICS_V1.md（新建）
docs/protocols/registries/error_codes.yaml（与 PIA-01 共用，新增 reason codes）
```

## 11. 证据要求

```text
evidence/current/CR-12-<TASK>/<timestamp>/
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