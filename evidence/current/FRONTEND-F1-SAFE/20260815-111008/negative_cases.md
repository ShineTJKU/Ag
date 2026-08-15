# NEGATIVE_CASES（SEMANTIC-CONTROL-R1 防回归清单）

| 规则 | 实现/验证 |
|---|---|
| missing → NORMAL/ACTIVE/TRUSTED 禁止 | mapVehicle 修 UNKNOWN；parse* 缺字段 → UNKNOWN；semantic 测试断言 |
| UNAVAILABLE 不被掩盖为成功 | fleet.service.getVehicles 抛 CONSOLE_UNAVAILABLE；console.service unavailable=true |
| tx_hash 非空 ≠ ANCHORED | evidenceStatePresentation：TX_SUBMITTED→PENDING_RECEIPT |
| KERI VERIFIED ≠ Effective ACTIVE | 无 effectiveAuthority 字段；EFFECTIVE_AUTHORITY_R2_ONLY='UNKNOWN' |
| control_states ACTIVE ≠ trusted | /console identity 块仅展示投影元数据，无 trusted 推导 |
| 未知 reason/status 不归类 NORMAL | UNKNOWN_REASON(<code>) + UNKNOWN outcome |
| 页面不得自行设 freshness 阈值 | parseFreshness 只认后端 CURRENT/STALE；否则 UNKNOWN |
| PLANNED fake route 不得为产品真值 | apiRegistry lifecycle=PLANNED + inventory 核查 |
