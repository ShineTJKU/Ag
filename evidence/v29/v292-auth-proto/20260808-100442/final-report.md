# AUTH-PROTOCOL-01 认证协议契约 — 完成报告

**角色:** backend-dev（实现）
**任务卡:** t_19fde8fba7e2f
**状态:** PASS（契约文档 + replay 防护契约测试，真实 MySQL 9/9 PASS）
**日期:** 2026-08-08

## 一、起点声明

- 任务卡授权：kanban t_19fde8fba7e2f 指派 backend-dev（本会话），status=running。任务体明确要求
  「契约测试（新增或对照现有）」→ 授予编写契约测试的编码权。本卡**只写契约文档 + 新增契约测试，
  不修改任何 production auth 行为**（middleware/crypto/authsvc 未动）。
- 依赖 DOC-COMMS-01 已先行完成（`docs/project-history/2026-08-08_communication-protocols-v2.md`）。

## 二、交付物

1. **契约文档（primary）** `docs/project-history/2026-08-08_auth-protocol-contract.md`（19KB，无 BOM）
   - Operator JWT 契约（HS256，签发/校验/撤销全链路逐字段对照实现）
   - GatewaySignature 契约（ECDSA P-256，AEGIS-SIGN-V1 8 字段签名基，17 关门顺序）
   - replay 防护语义（nonce_records 表全局唯一 nonce_hash）
   - 与 BINDING 文档差异矩阵（D1-D7, D9-D11，D8 时间窗 MATCH）
   - 安全缺口登记 FIND-JWT-01/02 + FIND-SIG-01..05（fail-closed，不粉饰）
2. **契约测试** `apps/cloud-api-go/internal/http/middleware/auth_protocol_integration_test.go`
   （`//go:build integration`，真实 MySQL 全链路）

## 三、审计点回答（replay 挡不挡得住）

| 攻击者动作 | 实测结果 | 测试 |
|---|---|---|
| replay 同一 nonce | 401 `GATEWAY_SIGNATURE_NONCE_REPLAY` | NonceReplay |
| 改时间戳到 10 分钟前（外窗） | 401 `GATEWAY_SIGNATURE_TIMESTAMP_STALE` | StaleTimestamp |
| 篡改 body（签名基于原 body 哈希） | 401 `GATEWAY_SIGNATURE_INVALID` | BodyTamper |
| 身份 key 已过期（expires_at 过去） | 401 `GATEWAY_SIGNATURE_EXPIRED` | ExpiredIdentity |
| 身份 key 已吊销（key_status=REVOKED） | 401 `GATEWAY_SIGNATURE_KEY_REVOKED` | RevokedIdentity |
| 缺签名头 | 401 `GATEWAY_SIGNATURE_MISSING` | MissingSignature |
| JWT 已过期 | 401 `UNAUTHORIZED` | JWT_Expired |
| JWT 用非 HMAC 算法 | 401 `UNAUTHORIZED`（allowlist 拒绝非 HMAC） | JWT_BadAlgorithm |
| **正常路径（对照）** | **200，下游执行** | NormalPath |

**结论：GatewaySignature 平面具备逐请求 nonce 重放防护（真实 DB 持久化）+ 过期/吊销门 + body 完整性绑定；
JWT 平面靠 exp 限时 + 内存撤销，无逐请求 nonce（设计语义）。**

## 四、如实标记的缺口（待后续授权修复，本卡不改生产）

- **FIND-SIG-01（MAJOR）** `ecdsa.VerifyASN1` 接受 high-S 签名，未做 low-S 强制。**已实测确认**
  （DER 解析 (r,s)→S←n-S 重编码→VerifyGatewaySignature 返回 nil）。按本卡硬边界登记不修。
- FIND-JWT-02：JWT 撤销内存态非持久、多副本不共享；logout 用 username+expiry 复合键（签发不设 jti）。
- FIND-SIG-02/03/04/05：nonce 全局非 per-gateway / query 未签名绑定 / nonce 表无清理任务 /
  identity_id 头未参与身份定位。
- 契约文档 §4 差异矩阵：BINDING 文档与实现 D1-D7, D9-D11 差异已逐条如实标注。

## 五、正式验证命令 + 结果（全 fresh，stdout 落盘）

```
go build ./...                                  -> exit 0
go build -tags=integration ./...                -> exit 0
go vet ./...                                    -> exit 0
go vet -tags=integration ./internal/http/middleware/ -> exit 0
go test -count=1 ./internal/http/middleware/ ./internal/infrastructure/crypto/ ./internal/protocol/ -> ok
go test -count=1 -tags=integration -run 'TestAuthProto' ./internal/http/middleware/ -v
                                                -> 9/9 PASS, 162s, real MySQL 127.0.0.1:33308
```

## 六、边界与风险

- 本会话并行存在 ENVELOPE-01（chain-dev）已在 main 上提交 9bdd2b1；本次 commit 将叠加于其上，
  只纳入本卡 3 个路径（契约文档 / 契约测试 / evidence 七件套），不混入仓库既有未提交大杂烩。
- high-S 探针为临时验证后即删除，**未作为提交产物**（不把「接受 high-S」写成伪造的「通过」测试）。

## 七、交接

- auditor 复核：G-COMMS（t_19fde8fba7e2f 下游 gate）核对本源代码事实（逐字段契约、差异矩阵、FIND-* 登记）与
  契约测试真实可重跑（`go test -tags=integration`）。
- **授权缺口**：FIND-SIG-01（high-S low-S 强制）等修复属新生产行为变更，需 team-lead 单独授权任务卡。
