# FIX-WP6-01 最终报告 — Settlement 出处/独立平台强制

> 日期：2026-08-07 | 任务：kanban t_19fdaf6e4951e | 角色：chain-dev（实现）
> 分支：main | BASE COMMIT = 2b28709a4170502064413fe1f783027920c62035 | HEAD = 2b28709（本改未提交）
> 范围：packages/evidencev29 仅此包（硬边界，未改其他包、未改迁移、未改公共接口契约之外的库内字段外无重构）
> 依据：G4 gate-approval §GAP-1（MAJOR）+ evidence/v29/audit/audit-report-wp6.md §3.3 / §6 GAP-1
> 证据根：evidence/v29/fix-wp6-01/20260807-144709/（七件套）

## 0. 核对起点声明
- 开工前已读：G4 gate-approval.md（GAP-1 独立复验 §3）+ audit-report-wp6.md（§3.3/§6 GAP-1）+ packages/evidencev29 源码逐行确认。
- 授权：本任务卡 body 为开发授权（第3条"修复要求" + 第5条"提交"），范围=packages/evidencev29。无迁移变更（均为库内内存结构字段），未触发新 up 登记。
- 基准（改前）：HEAD=2b28709，evidencev29 工作区干净，go build exit=0 / go vet exit=0 / go test -count=1 = 26 PASS。

## 1. 缺陷复验（改前，独立于审计报告的代码级确认）
G4 判定 Settlement 库只做"形状校验"，未做"出处/独立平台强制"，与 WP6 重点项「同平台自证=FAIL」直接冲突：

| 缺陷点 | 改前行为 | 后果 |
|---|---|---|
| settlement.go:69 `AuthDomain` | 声明但全包 grep 零读取/零强制 | 结算域不作为出处依据 |
| ApplyAnchor | 仅 `a.Anchored()`（形状）+ evidence_root 自洽 | 同平台可自造形状合法回执通过 |
| BuildLocalAnchorReceipt | 接受调用方自填 `receiptSuccess/finalized/onChainRoot` | 同平台便捷自证路径 |
| audit_bundle.go:98-110 `Anchored()` | `Finalized:true` 硬编码，ReceiptSuccess/RootEqual 由同平台字段自派生 | 审计包可被同平台字段自证锚定 |
| settlement_test anchorFor | 自证路径直接 PASS | 库内无出处否定用例 |

## 2. 修复内容（diff 摘要，6 文件 +195/-22）
### 2.1 anchor_receipt.go（+1）
- `AnchorReceipt` 新增 `Source string` 字段：锚定出处（独立平台/网关标识），是"锚定来源独立于结算域"的数据载体。§45 形状谓词 `Anchored()` 保持（receipt success + block>0 + finality + root 相等），出处作为结算边界强制。

### 2.2 settlement.go（+29/-4）
- `AuthDomain` 字段注释补充：现由 ApplyAnchor/Finalize 强制，anchor Source 必须不同于本域（跨平台独立性）。
- `ApplyAnchor` 增加出处强制（主强制点，fail-closed 三连）：
  1. `s.AuthDomain == ""` → 拒绝（无结算域则无法证明跨平台独立，fail-closed）；
  2. `a.Source == ""` → 拒绝（无出处锚定不可信）；
  3. `a.Source == s.AuthDomain` → 拒绝并明确 DENIED（同平台自证=FAIL，G4 GAP-1）。
  任一失败：不写入 `s.Anchor`，不会到达 StateAnchored，无法 Finalize(SETTLED_TRUSTED)。
- `Finalize` 增加纵深防御（defense-in-depth）：对 `SETTLED_TRUSTED` 终态，即使 state 被强制置 ANCHORED，仍需 `Source != "" && AuthDomain != "" && Source != AuthDomain`，否则拒绝。非可信终态（UNTRUSTED/EFFECT_UNKNOWN/DISPUTED/RECOVERY）不以锚为信任依据，不要求该出处。
- `BuildLocalAnchorReceipt` 签名新增 `source string` 参数并写入 `r.Source`（来源=独立锚定/网关平台）。

### 2.3 audit_bundle.go（+18/-11）
- `AuditReconstructionBundle` 新增 `AnchorSource string` 字段（出处）。
- `FromSettlement` 从 `s.Anchor.Source` 拷贝到 `b.AnchorSource`（锚出处随结算权威链传递）。
- `Anchored()` 不再硬编码 `Finalized:true`、不再自派生 ReceiptSuccess/RootEqual；改为要求：出处存在（AnchorSource != ""）+ 真实确认（AnchorTxHash != "" && AnchorBlockNumber > 0）+ 根匹配（OnChainRoot == EvidenceSetRoot），三者齐备才 anchored。

### 2.4 测试（settlement_test.go +109/-3，anchor_receipt_test.go +7/-4，audit_bundle_test.go +31）
- `anchorFor` 独立来源 `BESU_GATEWAY`（≠ 结算域 SETTLEMENT）。
- 新增 5 项回归测试（§4），锁定「同平台自证=FAIL」。

## 3. 出处语义对照（改前 → 改后）
| 场景 | 改前 | 改后 |
|---|---|---|
| 同平台自造回执（Source==AuthDomain） | ApplyAnchor 通过 → SETTLED_TRUSTED（缺陷） | ApplyAnchor DENIED，无法 ANCHORED/Finalize（FAIL=正确） |
| 无 Source 的完整形状回执 | 通过 | ApplyAnchor 拒绝（fail-closed） |
| 结算域 AuthDomain 未声明 | 不报错 | ApplyAnchor 拒绝（无法证明独立，fail-closed） |
| 独立来源（BESU_GATEWAY ≠ SETTLED） | 通过 | 通过（正常可信路径保留） |
| 审计包无出处 | Anchored() 硬编码 true 自证 | Anchored()=false（须真实出处+块+根匹配） |
| 审计包根不匹配 | 自派生 RootEqual 可能为 true | Anchored()=false（根必须等于证据根） |
| 非可信终态（DISPUTED 等）结算 | — | 不要求锚出处（不以锚为信任依据） |

## 4. 回归测试输出（正式命令 go test -count=1 -v ./...）
**31 RUN / 31 PASS / 0 FAIL / 0 SKIP，exit=0**（base 26 PASS 无回归 + 新增 5 项）：
- TestSettlement_SamePlatformSelfProofRejected —— 核心回归：同平台自证 → DENIED
- TestSettlement_MissingProvenanceRejected —— 空出处 → 拒绝
- TestSettlement_AuthDomainUnsetRejected —— 结算域缺失（fail-closed）→ 拒绝
- TestSettlement_FinalizeBlocksBadProvenance —— 纵深防御：强制 ANCHORED 坏出处 → Finalize 拒绝；独立来源 → 通过
- TestAuditBundle_NoProvenanceNotAnchored —— 审计包无出处 → 不 anchored；有出处+根匹配 → anchored；根不匹配 → 不 anchored

完整逐条输出：stdout/evidencev29-tests-v.txt（6926 B，含 31 条 --- PASS）。build/vet 另见 stdout/build.txt（exit=0）与 stdout/vet.txt（exit=0），stderr/ 三件为空（成功）。

## 5. 验证命令与退出码
| 命令 | exit | 输出文件 |
|---|---|---|
| go build ./... | 0 | stderr/build_exit_0.txt |
| go vet ./... | 0 | stderr/vet_exit_0.txt |
| go test -count=1 -v ./... | 0 | stdout/evidencev29-tests-v.txt（31 PASS） |
| gofmt -l <files> | 0（空=全格式化） | 命令内 |
| git diff --check -- packages/evidencev29/ | 0 | 命令内 |

## 6. 治理/硬边界核对
- 未改其他包；未改迁移（无新列，库内内存结构字段）；未创建 hermes-verify-* 脚本；无公共接口契约之外的破坏（`BuildLocalAnchorReceipt` 为库内构造函数，调用方仅本包测试，已同步更新）。
- 区块链定位不变：锚定仍是跨主体信任锚，认证/校验在端；本次是库级"同平台自证=FAIL"语义闭合，非替代认证。
- 遵循 §8 禁止事项；证据为正式命令真实输出，非注水。

## 7. 遗留/边界（fail-closed 诚实声明）
- 真实部署下 SETTLED_TRUSTED 的可信度仍依赖云端编排（WP7）接线时把真实链（Besu）交叉核验信息落入 `AnchorReceipt.Source` 并保证 Source≠结算域。库级语义已 fail-closed：无论编排如何，Source 空/同域都无法产生 SETTLED_TRUSTED。
- `AnchorReceipt.Source` 目前是开放字符串标识；若需密码学签名级出处，须引入独立 Verifier 签名（超出本项目库范围，见 audit 建议"或独立 Verifier 签名"分支，未实现，标记为后续可选加固）。
