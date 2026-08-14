# E1-R3 验收矩阵结果（11/11 + 失败注入 3/3 + relay）

运行命令:
go test -p 1 -tags=integration -count=1 -v -run "TestE1_RealKERIAcceptanceMatrix|TestE1_FailureInjection" ./internal/keri/
（-p 1 串行，real DB aegisdrive_rm2_test:33308）

| 用例 | 期望 | 结果 |
|------|------|------|
| K1 VALID INCEPTION | 200 + KEL→current→control→projection 关联 | PASS |
| K2 VALID ROTATION | 200 + seq=1 推进 + 全链关联 | PASS |
| K3 DUPLICATE | tip replay 200 幂等 no-op（零 mutation）+ 历史 replay 拒绝零变更 | PASS |
| K4 STALE | seq=5 gap → 400 CONTROL_STALE + 零变更 | PASS |
| K5 INVALID SIGNATURE | 400 AUTH_SIGNATURE_INVALID + 零变更 | PASS |
| K6 PRIOR DIGEST MISMATCH | 400 CONTROL_FORKED + 零变更 | PASS |
| K7 NEXT-COMMITMENT VIO | 400 CONTROL_FORKED + 零变更 | PASS |
| K8 FORK | 同 aid 不同 icp → 400 CONTROL_FORKED + 零变更 | PASS |
| K9 VALID RECOVERY | 200 + supersede ixn2 + slot2 双版本保留 | PASS |
| K10 INVALID RECOVERY | 400 RECOVERY_REJECTED + 零变更 | PASS |
| K11 RESTART+REBUILD | fresh pool 读回 seq=2 + rebuild 收敛 + 幂等 | PASS |
| RELAY-WIRE-CONTRACT | 扁平 relay payload → 真 verifier 400 + 零 KEL | PASS |
| FI-SINK | 有效 KEL 后 sink 失败 → 500 诚实失败 + rebuild 收敛 | PASS |
| FI-DB | 不可达 DB → 启动 fail-closed | PASS |
| FI-PROJECTION | projection 表不可用 → 报错 + control_states 完好 + 恢复重建 | PASS |

VERDICT: 11/11 exercised + 失败注入 3/3 + 负向 mutation 断言全 PASS + restart/rebuild PASS
