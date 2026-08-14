# Wave-1 跨链缺口复审（Wave1_CrossChain_Gaps）

对照 Phase-1 §3.1 跨链关系检查，Wave-1 后的变化：

| 关系 | Phase-1 | Wave-1 后 | 证据 |
|---|---|---|---|
| KERI → Governance projection | 🔴 不可信链 | ✅ **真链** | E1-R3b: KEL→sink→control→projection 全实证；读回 V2GetGovernance |
| DK → Reputation | ✅ 真链 | ✅ | 未改 |
| V2X → Reputation | ✅ 真链 | ✅ | 未改 |
| OTA → Evidence | ✅ 真链 | ✅ | 未改 |
| Binding → Chain | ✅ 真链 | ✅ | 未改 |
| V2X Candidate → Evidence | 🔴 断裂 | 🔴 断裂（TASK-08） | v2x_candidates evidence_id 仍不回写 |
| DK Online → Settlement | ❌ 断裂 | ❌ 断裂（TASK-06/07 后评估） | 在线路径无 operations/evidence 链 |
| Reputation → trust_events | ❌ 断裂 | ❌ 断裂（CPDL 决策: 不用 trust_events 作统一基座） | reputationsvc 不写 trust_events |
| OTA → trust_events | ❌ 断裂 | ❌ 断裂（同上） | OTA 不写 trust_events |
| Case → Action | ❌ 文档概念 | ❌ 未接线（后续 Risk/Incident） | incident_cases 无生产 API |

## Wave-1 后仍需关闭的跨链缺口（Wave-2 顺序）
1. **DK Evidence 直插 vs PostEvent 双路径**（C）：同一业务域两条证据路径不一致 → TASK-07 归一
2. **V2X Candidate → Evidence 回写**（H）→ TASK-08
3. **Governance Authorize → 持久化 grant → 链锚定**（P）→ TASK-09
4. **DK 在线 → Operations 线程化**（N）→ TASK-06
5. **/digital-key/status 真值**（读取 ota_key_grants 寄生）→ TASK-10

## 已消除的缺口
- /api/v2 匿名访问（安全边界）→ SEC-01 认证全组覆盖
- KERI 投影被 30s PENDING 覆盖 → KERI-02 后投影为真实派生，E1 实证
- control_states 生产无写者 → VerifiedControlStateSink 生产接线（main.go）
- 审计 actor NULL → AUDIT-04 恒填充 + up100 actor_type
