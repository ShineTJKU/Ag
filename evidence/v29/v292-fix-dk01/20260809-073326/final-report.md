# FIX-V292-DK01 final report — dk canonical e2e 同步 SEC-01 PoP 认证模型（NEW-GAP-DK 消除）

- 角色：backend-dev（实现 · 工具验收同步卡）
- 看板卡：t_7ff79354（parents t_7c3a3484 REAUDIT2-V292 run 134 done FAIL）
- 依据（唯一范围来源）：kanban 卡 body + evidence/v29/v292-reaudit2/20260809-070410/audit-report.md
  （NEW-GAP-DK 定义，FAIL3/FAIL5） + evidence/v29/v292-fix-sec-01/20260809-053521/final-report.md（PoP 模型）
- BASE COMMIT：104f92c（HEAD = FIX-V292-TOOLS-04）
- 结论：**FINAL STATUS = PASS**（主卡 + 全量回归绿，产品认证面零回退）

## 0. 起点核对声明
- 开工先读：v292-reaudit2 audit-report.md（NEW-GAP-DK：dk_chain canonical e2e FAIL×2，产品面正确，纯验收脚本
  同步问题）、SEC-01 final-report + live-signed-body.json（PoP 路径 grants=ACTIVE）、SEC-02 report（JWT-free 边界）。
- 授权状态：本卡 body 明确含开发授权字样（同步验收脚本到 SEC-01 PoP 模型），允许编码。
- 范围：仅修改 ALLOWED PATH 的 tools/e2e_dk_chain_test.py；产品认证面（http/**）禁改。

## 1. 根因确认
SEC-01（672717b 起）把 gateway profile 读从“admin JWT 可读完整授权面”改为
**proof-of-possession 门禁**（OptionalGatewaySignature + GetGatewayProfile.profileAuthorized）：
- 无 X-Aegis 网关签名 → 返回最小非敏感元数据 authorization_status=AUTH_REQUIRED、active_grants=[]
  （不泄漏 DIGITAL_KEY/OTA 授权材料、不泄漏 binding/key 生命周期）。
- 合法 X-Aegis 签名（绑定 gateway == 请求 gateway）→ 返回完整 profile（含活动 DK/OTA grants）。
原 dk 脚本 profile_has_dk_grant()（旧 tools/e2e_dk_chain_test.py:127-133）用 admin JWT（无网关签名）读
/api/v1/gateways/P08-GW1/profile，在新模型下正确得到 AUTH_REQUIRED/dk_grants=0 → FAIL3/FAIL5。
实验室独立重跑基线：PASS=8 FAIL=2 OBS=1（FAIL3/FAIL5），与 REAUDIT2 判定一致。

## 2. 整改实现（仅 tools/e2e_dk_chain_test.py，177+/28-）
（a）**PoP 签名器**：用 cryptography（P-256/SHA-256）复刻 gateway-sign-rig / internal/gatewaysigrig 签名格式
    —— AEGIS-SIGN-V1 规范签名基 method|path|body_hash|vehicle_id|gateway_id|identity_id|timestamp|nonce，
    ECDSA-P256-SHA256 + 强制 low-S（s<=n/2，与 VerifyGatewaySignature 一致），DER-hex。GET 空体
    body_hash=sha256_hex("")，与 middleware 计算一致。
（b）**内联注册规范测试网关 P08-GW1**：幂等 upsert 进 gateway_identities（status/binding/trust =
    ACTIVE/ACTIVE/VERIFIED、key_status=ACTIVE、ECDSA_P256、public_key_pem + fingerprint），并把
    gateways.trust_status 提到 VERIFIED。使 P08-GW1 成为已注册、可签名的规范网关（SEC-01 预登记
    SEC01-GW1 的同构做法），从而让 NORMAL/REVERSE-GOVERNANCE/FAILCLOSED 的 profile 读走真实 PoP 路径。
（c）**profile_has_dk_grant** 改为 PoP 签名读（每个签名唯一 nonce 防重放、新鲜 timestamp 在 ±5min 内）。
（d）**断言重标（不弱化）**：
    3/3a/5：NORMAL 面在 PoP 路径断言 active DK grant（含 scopes）。
    7：REVERSE-GOVERNANCE FROZEN → PoP 读 grant 被抑制（next unlock DENY）。
    8：非 PoP（admin JWT 无网关签名）读 → AUTH_REQUIRED + 0 grants = SEC-01 正确边界（显式记录）。
    9：部分 X-Aegis 头 → 强制 GatewaySignature 401（不降级为部分读）。
    10：未认证创建 DK authorization 拒绝；11：GET /operations 可达。

## 3. 正式验证（真实共享栈，可重跑，stdout 落盘）
| 命令 | 结果 |
|---|---|
| python tools/e2e_dk_chain_test.py（主卡，多次独立重跑） | **PASS=14 FAIL=0 OBS=0** exit 0（两次均 14/0，可复现） |
| python tools/e2e_no_vehicle_test.py（回归） | PASS=19 FAIL=0 exit 0 |
| python tools/e2e_v2x_chain_test.py（默认 8555）（回归） | PASS=15 FAIL=0 OBS=1（良性 CAM） exit 0 |
| AEGIS_BESU_RPC/OTA_GRANT_RPC=8555 python tools/e2e_ota_chain_test.py（回归） | PASS=16 FAIL=0 OBS=0 exit 0 |
| AEGIS_P11_MYSQL_DSN=<prod> python tools/e2e_p11_auditbundle_test.py（回归） | PASS=35 FAIL=0 OBS=0 exit 0 |

- 产品认证面零回退：git diff --name-only HEAD -- vehicle.go / router.go / optional_gateway_signature.go = **0 文件**
  （SEC-01/02 认证模型未改动）。
- P08-GW1 注册回读：gateway_identities ACTIVE/ACTIVE/VERIFIED/ACTIVE + ECDSA_P256 + fingerprint；gateways P08-GW1
  trust_status=VERIFIED/vehicle=P08-V1；运行后无残留 P09DK lease（可复现）。

## 4. 环境与数据
- 共享生产栈（docker，project=docker）：cloud-api aegisdrive-cloud-api:8000、mysql 127.0.0.1:3307、
  Besu QBFT p07-besu-validator-1:8555（net 20261209，net_peerCount 4）、Clique aegisdrive-besu-rpc:8545、
  settlement/anchor/evidence worker 部署运行。未起停其它容器、未改 DB schema、未改迁移、未改协议契约。
- 脚本运行期注册的 P08-GW1 gateway_identities 行是测试数据（与 SEC-01 注册 SEC01-GW1 同构）；它是 dk 规范
  e2e 的 PoP 签名前置，不影响生产业务流。

## 5. ROLLBACK
git revert 本卡提交（仅 tools/e2e_dk_chain_test.py，无迁移/DB 变更）；P08-GW1 注册行可删除/不动（幂等 upsert，重跑自动重建）。

## 6. 边界与交付
- 未改：apps/cloud-api-go/internal/http/**（认证面禁止）、migrations/、docs/、协议契约、DB schema。
- 工作树既有 G1 卫生积压（约 9471 未提交，TASK-002，与 REAUDIT2 §1 判定一致）：apps/cloud-api-go/internal/http/
  下 evidence_extra/evidence_merkle/ota/ota_extra/system/gateway_signature 等 6 个文件相对 HEAD 有**既有未审阅**
  差异，均非本卡引入、非 SEC-01/02 认证边界（vehicle.go/router.go/optional_gateway_signature.go 0 差异）。本卡提交
  仅含 tools/e2e_dk_chain_test.py（git add 单个文件，未 git add -A）。
- 路径纠错记录：任务 body 回归命令写 `e2e_no_vehicle_chain_test.py`，真实文件为 `e2e_no_vehicle_test.py`；按
  真实路径重跑并如实记录（见 commands.txt）。
- 交付：提交 fix(tools): FIX-V292-DK01 sync dk canonical e2e to SEC-01 PoP auth model；本证据七件套。

