# 失败注入证明（TestE1_FailureInjection）

## FI-SINK（有效 KEL 后 sink 写失败）
- 注入: e1FailingSink（RecordVerified 恒报错）
- 期望: KEL 保留事件（kel_events=1），派生态不写，请求 500 DERIVED_STATE_WRITE_FAILED
- 实测: 500 + kel_events=1 + control_events=0 + control_states=0
- self-heal: RebuildDerivedControlState → control_events=1（收敛，幂等）

## FI-DB（DB 不可达）
- 注入: DSN 指向 127.0.0.1:1
- 实测: NewVerifierAPIWithSink 启动即失败（dial tcp 拒绝）→ fail-closed，无部分态

## FI-PROJECTION（control-state 持久化后投影失败）
- 注入: RENAME governance_subject_projection → 备份表
- 实测: MaterializeAll 报错（不静默成功）；control_states 完好（seq=0 ACTIVE）
- 恢复: RENAME 还原 + 重建 → projection ACTIVE seq=0

判定: 无乐观 fallback；每个失败都诚实暴露；可恢复路径收敛且幂等
