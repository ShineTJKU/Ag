# RM2-12A FINAL INDEPENDENT RE-AUDIT — 独立重审报告（redo）

> 审计角色: 独立审计（只读；未修改任何代码）
> 审计时间: 2026-08-12 | 范围: 32487e4..dce903d（含 golden-oracle remediation）
> 结论: **A1-A9 全部核验通过 → RM2-12A = ACCEPTED**

## A1 — LocationIntegrityState 四态（TRUSTED/DEGRADED/SUSPECT/UNTRUSTED）
PASS。定义于 location_contract.go:30-47；被 provider（location_integrity.go:72/102/156）、gate、trajectory 真实使用；非死类型。

## A2 — SensorProvenance 表达能力
PASS。location_contract.go SensorProvenance 含：SourceType/ProviderID/TrustDomain/SensorRoot/CollectionPath/DerivationRoot/AttestationState/ObservedAt/Freshness/Simulated——六维字段 + attestation + 时间 + 诚实标注全部齐备。

## A3 — S1-S4 冻结科研边界
PASS。金标向量（GV-002 S1 → 双 UNTRUSTED；GV-003 S2 GNSS+map 同根 → main SUSPECT 单域封顶、不宣称必然检测；GV-004 S3 同 provider → main SUSPECT；GV-005 S4 whole-provider → main SUSPECT、不宣称内部数据恢复真值）+ 单测（TestSyntheticProvider_S1/S3/S4、TestProvenanceIndependence_S3/S4）。

## A4 — Sensor Consistency ≠ Sensor Independence
PASS。AssessProvenanceIndependence 三根字段塌缩 + 单域封顶 SUSPECT；金标 GV-003/004/005 有意分歧（oracle TRUSTED vs main SUSPECT）即代码级声明。

## A5 — UNTRUSTED 不进 high-impact quorum
PASS。ApplyIntegrityGate（location_integrity.go）UNTRUSTED → weight 0 / Countable=false（INV-3）；测试 TestIntegrityGate_INV3_UntrustedNeverCountable。

## A6 — INSUFFICIENT_DATA 不映射 PLAUSIBLE
PASS。TestTrajectory_T6（不足 2 点 → INSUFFICIENT_DATA）+ TestSyntheticProvider_NoProvenanceDegraded（fail-degraded 而非信任）。

## A7 — golden oracle 真正独立
PASS。DeadReckoningOracle（location_golden_oracle.go）：imports 仅 math + 冻结 contract 类型；**零引用** EvaluateTrajectory/ConsistencyDigest/AssessProvenanceIndependence/SyntheticProvider（grep 证实）；算法=段级 dead-reckoning 交叉验证（Broumandan & Lachapelle 思路），与被测规则引擎不同路径；金标向量固定（tools/golden_vectors/generate_golden_vectors.py 确定性重跑零 diff）+ 手工标注期望（非跑实现得出）。

## A8 — dce903d 审计
PASS。changed paths = 4 文件纯新增（golden_oracle_test.go / location_golden_oracle.go / golden_vectors.json / generate_golden_vectors.py），无生产代码改动；**oracle 曾真实抓出第一版 bug**（终点 drift 坐标旋转 → 金标抓到 oracle TRUSTED vs 期望 UNTRUSTED → 修复为段级偏差）——证明非 hard-coded-to-pass；金标向量由生成器确定性产出。

## A9 — fresh 命令执行（2026-08-12，全部真实输出）
```
build (workers+api)      = 0 / 0
vet   (workers+api)      = 0 / 0
unit v2x full            = ok
golden oracle            = PASS（7 vectors, 4 intentional divergences）
integration up96+factor  = PASS（真实 DB 33308）
e2e_v2x_location_integrity_test.py = PASS=9 FAIL=0
回归 physical_root       = PASS=9 FAIL=0
回归 pseudonym           = PASS=12 FAIL=0
回归 feedback            = PASS=5 FAIL=0
回归 propagation         = PASS=7 FAIL=0
回归 projection          = PASS=9 FAIL=0
回归 v2x_chain(8556)     = PASS=15 FAIL=0 OBS=1
```

## 终审结论

> **12A 独立重审：A1-A9 全部 PASS；golden oracle 为真正独立路径；fresh 全链绿色。RM2-12A = ACCEPTED。**
