# CR-14 T5 OTA Campaign Lifecycle（活动生命周期新建）

| 字段 | 值 |
|------|-----|
| 状态 | SUBMITTED（待逐项评审授权） |
| 提交人 | 收敛 Agent（依据 CR-009 授权拆分） |
| 授权日期 | （待拍板） |
| 关联 | CR-009（AUTHORIZED）· 规范 §8 T5 · 协议 T5 |

## 1. 变更原因

OTA campaign 状态无任何契约管辖（ota_install_response_contract 明确只管 install response）；双状态机 STARTED vs RUNNING（OTA-F04）导致 keygrantsvc 白名单死锁（RUNNING/STARTED_WITH_ERRORS 永远拿不到 key-grant）；firmware_releases.status 双生命周期覆盖（ANCHORED 覆盖 PUBLISHED 不可恢复）；ota_access_grants 无 revoke 写者；FROZEN 阻塞 CLOSE。

## 2. 当前问题

- OTA-F04：双状态机 + 授权死锁
- firmware_releases 双生命周期（SV-04）
- ota_access_grants 无 revoke 写者（SV-02）
- FROZEN/CLOSE 冲突（OTA-SM-06）
- binding_status 列不存在被静默引用

## 3. 受影响范围

CREATE NEW：`docs/protocols/OTA_CAMPAIGN_LIFECYCLE_V1.md`；AMEND `docs/protocols/ota_install_response_contract.md`（明确 scope 仅为 install response）

## 4. 不受影响范围

- KERI 工作线（只消费 frozen output）；
- 本 CR 为协议冻结（Wave 0），不实现生产代码；
- 纯实现缺陷（规范 §11）由 Wave 1 任务包执行。

## 5. 设计决策

1. Campaign 与 Authorization 分离：OtaCampaignState（DRAFT/READY/RUNNING/PAUSED/COMPLETED/FAILED/CANCELLED）+ OtaAuthorizationState（UNKNOWN/PENDING/GRANTED/DENIED/BLOCKED）（§8.2）
2. 8 个 canonical commands，全部路由/worker/action 进入同一 command service；禁止 handler 直写 campaign status（§8.3）
3. Transition table + guard（§8.4）；STARTED/STARTED_WITH_ERRORS 不再作为 canonical token（§8.5）
4. Authorization Guard：StartCampaign 要求 GRANTED，上游未就绪=BLOCKED（§8.6）
5. Release Lifecycle 与 Anchor Finality 分离（§8.7）

## 6. 公共接口变化

Campaign API 语义统一；keygrantsvc/worker/API/前端只认新 canonical enum；release.status 不再被 ANCHORED 覆盖

## 7. 状态机变化

见规范对应章节 transition 定义；非法转换返回 STATE_CONFLICT，禁止 silently coerce。

## 8. 失败语义

按规范对应章节；关键副作用禁止静默失败（GI-05）。

## 9. 实现文件范围（Wave 0 仅文档）

```text
docs/protocols/OTA_CAMPAIGN_LIFECYCLE_V1.md（新建）
docs/protocols/ota_install_response_contract.md（scope 澄清）
```

## 10. 测试要求（Wave 0 验收）

规范 §18 T5 矩阵 6 项 + §8.9（单 transition service / 无 STARTED-RUNNING 并存 / authorization BLOCKED fail-closed / REAL_DB 多 transition + restart / 并发 start 幂等 / F4 前端只消费 canonical state）

## 11. 证据要求

```text
evidence/current/CR-14-<TASK>/<timestamp>/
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