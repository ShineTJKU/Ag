# K11 RESTART + REBUILD 证明

场景（E1 harness TestE1_RealKERIAcceptanceMatrix/K11-RESTART-REBUILD）:
icp(0) → rot(1) → ixn(2) → recovery rot(2)（同 seq 2，supersede ixn2）

1. RESTART: 新连接池 + 新 API（NewVerifierAPIWithSink）over 同一 DB
   - POST 空 event {} → 拒绝（不因空请求改变状态）
   - GET /v1/aids/{aid}/state → sequence=2, event_digest=recovery digest
     （HTTP state 端点 = DB 真值，不接受请求态）
2. REBUILD: RebuildDerivedControlState（生产 self-heal/migration 路径）
   - kel_events=4 / control_events=4 保持
   - control_states seq=2 digest=recovery digest KD=k2 NCom=k3
   - kel_slot_versions 槽2 双版本（ixn + recovery）保留 —— fork/recovery 历史不丢
   - kel_current_state digest=recovery digest
3. IDEMPOTENT: 二次 rebuild → 快照 DeepEqual
