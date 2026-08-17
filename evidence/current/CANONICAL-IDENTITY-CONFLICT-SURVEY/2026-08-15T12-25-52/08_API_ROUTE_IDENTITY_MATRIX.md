# 08 — API ROUTE IDENTITY MATRIX（AREA H）

> CANONICAL-IDENTITY-CONFLICT-SURVEY / H-I-J-ROUTE-GOV-CAP · STRICT READ-ONLY 调查产物
> 调查时点: 2026-08-15T12:25:52 · 主仓库 HEAD: 67e8ef23eaaf677e0de11481db22a884f4d8d135 (feature/rm2-01b-keri-go)
> 身份定义: **HTTP_METHOD + NORMALIZED_PATH**（路由级身份）。
> 规则: 本矩阵只登记冲突与分歧，不指定 canonical；canonical 归属由 owner 治理决定。
> 复核方法: 逐行读 router.go 全文（395 行），程序化统计路由注册数；比对 4 份 API 文档/注册表；grep 各 runtime 路由注册。

## 0. 证据源（path @ ref : commit : sha256）

| # | 源 | 身份面 | commit | sha256 |
|---|----|--------|--------|--------|
| S1 | apps/cloud-api-go/internal/http/router.go | 生产 Cloud API 路由（Go/chi） | 67e8ef23 | 5890577c179a19b2eeffa76d4edceb0d46da6b88cfca6df2943c88a4b9d22441 |
| S2 | docs/api_interface_registry.md | API 注册表（v1.0, 2026-06-27） | 67e8ef23 | 614a8fd100859370cc3eee55f7d41c63a7a0597d3e3d3775357e625766210ba4 |
| S3 | docs/API_REFERENCE.md | API 参考（37 个唯一路由文档节） | 67e8ef23 | 1d2e26dc6b632bfb3cd17e0e209c077f3295bc08582c33de5ce8fbf24f4a55a0 |
| S4 | apps/console-web/src/config/apiRegistry.ts | 前端接口注册表（129 条目） | 67e8ef23 | 963a651d01d4d7acda8e9c82f8934707d91757b598e4fa82a3dc45b0484f98b6 |
| S5 | docs/api/AegisDrive_Backend_API_Reference.md | 旧后端接口文档（v0.1.0-audit-20260622，扁平旧布局） | 67e8ef23 | ea380e93ef75cdeda5b1c03136cf1d52e911ceee5a4a6ebcac12dca0b0556e1f |
| S6 | apps/gateway-cpp/src/gateway_api_routes.cpp | C++ Gateway 自有路由面（/gateway/* + /api/v1/gateway/*） | 67e8ef23 | f187c51d732847b8a5bb31b987b1036fda7022f39ce9cd818fdd6569be5af1dd |
| S7 | apps/aegistrust-gateway-go/internal/service/service.go | Go Gateway 路由面（/api/v2/gateway/*, /health/live, /health/ready） | 67e8ef23 | eb9fe5f247bb8bdd4b7dd1fc7aa8362b768a2dce0e94f613456a12025e8ce764 |
| S8 | apps/cloud-api-go/internal/http/middleware/optional_gateway_signature.go | OptionalGatewaySignature 语义 | 67e8ef23 | c95022c85055879aa1767cdd2c048ef9a004cec456ec7530bf4c515798dc8f55 |
| S9 | apps/cloud-api-go/internal/http/handlers/runtime.go | 运行时健康矩阵探测面（9 服务） | 67e8ef23 | b94971aca26b68654d1af4debf66a9ea51e10e10bd32cfd953fa01fdf4b3e6ab |
| S10 | apps/cloud-api-go/internal/http/handlers/ota_supplier.go, ota_oem.go, ota_ecu.go | 无中间件网关路由的 handler 内鉴权 | 67e8ef23 | （见各文件；本矩阵引用 FILE:LINE） |

## 1. 路由数事实（独立复核，程序统计）

| 源 | 路由数 | 说明 |
|----|--------|------|
| S1 router.go | **162**（GET 100 / POST 59 / PATCH 1 / DELETE 2） | 程序统计 r.Get/r.Post/r.Patch/r.Delete 注册行；与 2026-08-15 生产现实审计的 162 一致（独立复核通过） |
| S2 api_interface_registry.md | **124**（Cloud API 96 / Gateway 16 / Simulator 12；ACTIVE 115 / INTERNAL 9 / DEPRECATED 0 / **PLANNED 0**） | 声称 Cloud API 96 条，实际 S1 单 Cloud 面 162 条 |
| S3 API_REFERENCE.md | **37** 个唯一路由文档节（41 个标题行） | 仅覆盖 S1 的约 23% |
| S4 apiRegistry.ts | **129** 条目（ACTIVE 111 / INTERNAL 10 / DEPRECATED 1 / PLANNED 7） | 混入 gateway-cpp/simulator 面；缺 /api/v2 全组等 |
| S5 旧后端文档 | Cloud 表约 90 行（旧扁平布局） | 多数路径在当前 router.go 不存在 |
| S6 C++ Gateway | 11 条自有 server 路由（/gateway/* 7 + /api/v1/gateway/* 9，含 2 条 profile 别名） | 与 S1 不重叠但共用 /api/v1 前缀 |
| S7 Go Gateway | 5 条（/health/live, /health/ready, POST+GET /api/v2/gateway/operations(,/id), GET /api/v2/gateway/presentation/snapshot） | 与 S1 的 /api/v2 组同前缀不同路径 |

## 2. 冲突矩阵

| ID | 身份 (METHOD + PATH) | 冲突双方 | 分类 | 严重度 | Owner | refs（path@ref:commit:sha256 或 FILE:LINE） | runtime_impact | required_decision |
|----|----------------------|----------|------|--------|-------|----------------------------------------------|----------------|-------------------|
| H-01 | 注册表面：全部 Cloud 路由 | S1(162) vs S2(124/Cloud 96, 0 PLANNED) | REGISTRY_DRIFT | MAJOR | API 契约 owner（API team） | S1 router.go@67e8ef23:5890577c… ; S2 docs/api_interface_registry.md@67e8ef23:614a8fd1… L42-45 | 注册表声称 124 路由 / 0 PLANNED，实际 162 路由；dashboard 契约以 S2 为准时会漏掉 /api/v2、/console、ops 聚合、evidence merkle 等 40+ 路由 | 决定 API 注册表的权威范围（Cloud 单面 vs 全 runtime 面）并重建统计；不指定 canonical |
| H-02 | 注册表面：前端 registry | S1(162) vs S4(129) | REGISTRY_DRIFT | MAJOR | console-web owner | S4 apiRegistry.ts@67e8ef23:963a651d… ; S1 router.go@67e8ef23:5890577c… | S4 缺 /api/v2/*（8 条）、/ops/entities/{id}/panorama、/operations/{id}、/system/ops/health-matrix、/audit/unified、/audit/aud-status、/v2x/ops/*（7）、/digital-key/ops/*（7）、/governance/ops/*（6）、/evidence/batches/*（3）、/governance/trust-events(+/ {subject_id})、/ota/campaigns/{id}/ops-detail|tasks|actions、/ota/campaigns/precheck、/v2x/reputation、/governance/ops/trust-events 等；同时多出 S1 不存在的 /api/v1/gateway/*（9）与 /gateway/*、/simulator/* 条目 | 前端按 registry 规划能力时会漏调已实现端点或调用不属于 Cloud 面的端点 | 决定前端 registry 的覆盖范围与跨 runtime 命名空间边界 |
| H-03 | 文档面：API_REFERENCE | S1(162) vs S3(37) | DOC_DRIFT | MAJOR | API 文档 owner | S3 API_REFERENCE.md@67e8ef23:1d2e26dc…（37 节） | 参考文档只覆盖 23% 生产路由；/api/v2、/console、ops、campaigns、merkle、besu 全组、fleet 子集等无文档 | 决定 API_REFERENCE 的覆盖目标与生成机制（建议源码导出） |
| H-04 | 文档面：旧后端参考 | S5(旧扁平布局) vs S1(当前) | STALE_COPY | MAJOR | API 文档 owner | S5 docs/api/AegisDrive_Backend_API_Reference.md@67e8ef23:ea380e93… L54-142 | 记录 POST /api/v1/anchor、/api/v1/audit、/api/v1/events、/api/v1/login、/api/v1/upload、/api/v1/{release_id}、/api/v1/block/latest 等当前 router 不存在的路径；源码行号引用（如 router.go:26/60/67/162）与现文件不符（现 router.go:162=POST /ota/ecus） | 按旧文档集成/排障会得到不存在端点 | 决定旧文档处置（归档/标注 superseded）；不指定 canonical |
| H-05 | POST /api/v1/evidence/events | S1: GatewaySignature 强制（router.go:87） vs S3: Auth Required **No**（API_REFERENCE L866） | AUTH_DRIFT | HIGH | cloud-api-go + 文档 owner | S1 router.go@67e8ef23:5890577c…:87; S3 API_REFERENCE.md@67e8ef23:1d2e26dc…:862-866 | 文档宣称匿名可写证据事件，实际要求网关签名；按文档实现客户端会 401 | 统一证据事件写入口的鉴权契约表述（签名 vs JWT vs 无） |
| H-06 | POST /api/v1/ota/releases/{release_id}/key-grant | S1: GatewaySignature（router.go:89） vs S3: Auth Required **No**（L785） | AUTH_DRIFT | HIGH | cloud-api-go + 文档 owner | S1 router.go@67e8ef23:5890577c…:89; S3 API_REFERENCE.md@67e8ef23:1d2e26dc…:781-785 | 文档宣称无鉴权即可取解密材料，实际需签名；文档误导安全评估 | 统一 key-grant 鉴权契约表述 |
| H-07 | GET /api/v1/ota/releases/{release_id}/chunks/{index} | S1: GatewaySignature（router.go:90） vs S3: Auth Required **No**（L762） | AUTH_DRIFT | HIGH | cloud-api-go + 文档 owner | S1 router.go@67e8ef23:5890577c…:90; S3 API_REFERENCE.md@67e8ef23:1d2e26dc…:758-762 | 固件分块下载文档宣称公开，实际签名保护 | 统一分块下载鉴权契约表述 |
| H-08 | POST /api/v1/gateways/enroll | S1: 无 JWT/签名中间件，仅 handler 内 PoP（router.go:66; gateway_identity_manager.cpp:468 以明文 POST） vs S3: Auth Required **Yes**（L1321） | AUTH_DRIFT | HIGH | cloud-api-go + 文档 owner | S1 router.go@67e8ef23:5890577c…:66; S3 API_REFERENCE.md@67e8ef23:1d2e26dc…:1317-1321 | 文档宣称需鉴权，实际中间件层匿名可达（handler 内凭 token/PoP 校验）；文档与实现的鉴权模型不同 | 决定 enroll 的鉴权模型表述（PoP 内校 vs 中间件） |
| H-09 | GET /api/v1/gateways/{gateway_id}/profile | S1: OptionalGatewaySignature（匿名通过+最小元数据，见 S8 全文） vs S4 notes 'Gateway 鉴权'（apiRegistry.ts L82） vs S5 未列（旧文档只列 runtime） | AUTH_DRIFT | MAJOR | cloud-api-go + console owner | S1 router.go@67e8ef23:5890577c…:69; S8 optional_gateway_signature.go@67e8ef23:c95022c8…; S4 apiRegistry.ts@67e8ef23:963a651d…:82 | 前端注册表宣称 Gateway 鉴权，实际无签名头时匿名通过（仅最小元数据）；安全模型为"可选签名" | 决定 profile 读取的安全契约表述（可选签名 vs 强制） |
| H-10 | POST /api/v1/gateways/heartbeat | S1: GatewaySignature（router.go:86） vs S5: JWT/RBAC（旧文档 L95） | AUTH_DRIFT | MAJOR | cloud-api-go + 文档 owner | S1 router.go@67e8ef23:5890577c…:86; S5 docs/api/AegisDrive_Backend_API_Reference.md@67e8ef23:ea380e93…:95 | 同一路由两文档两套鉴权词汇（签名 vs JWT） | 统一 heartbeat 鉴权表述 |
| H-11 | GET /api/v1/ota/releases/{release_id}/manifest | S1: 公开（router.go:76） vs S3: No（L739） vs S5: JWT/RBAC（L112） | DOC_DRIFT | MAJOR | API 文档 owner | S1 router.go@67e8ef23:5890577c…:76; S3 API_REFERENCE.md@67e8ef23:1d2e26dc…:735-739; S5 ea380e93…:112 | 同一路由两份文档鉴权表述矛盾（公开 vs JWT） | 统一 manifest 鉴权表述（当前实现=公开+OTA 运行时二次验签） |
| H-12 | 逻辑路由"gateway profile" | 3 条路径身份：GET /api/v1/gateways/{gateway_id}/profile（S1）、GET /gateway/profile（S6 L104）、GET /api/v1/gateway/profile（S6 L565） | MULTI_CANONICAL | MAJOR | Gateway 面 owner | S1 router.go@67e8ef23:5890577c…:69; S6 gateway_api_routes.cpp@67e8ef23:f187c51d…:104,565 | 同一逻辑能力三个路径身份（Cloud 1 + C++ 2）；S4 同时登记 gateway-profile（/api/v1/gateways/{id}/profile）与 gateway-profile-get（/gateway/profile）两条 ACTIVE | 决定 gateway profile 的单一规范路径（跨 runtime）；不指定 canonical |
| H-13 | /api/v1/gateway/* 组（9 条：ota/install, ota/verify-install, signals/evaluate, context/evaluate, digital-key/request, v2x/evaluate, evidence/events, context/latest, risks） | S6 C++ 注册且无 JWT 鉴权（S5 标注 None） vs S1 Cloud router 不注册 vs S4 以 ACTIVE 登记 | MULTI_CANONICAL | HIGH | Gateway/安全 owner | S6 gateway_api_routes.cpp@67e8ef23:f187c51d…:207,228,315,334,352,510,569,593,597; S5 ea380e93…:148-155; S4 apiRegistry.ts@67e8ef23:963a651d…:192-200 | 与 Cloud /api/v1 同前缀；若共用 ingress 暴露则形成匿名可写面；前端 registry 视其为统一 API 成员 | 决定 /api/v1/gateway/* 的暴露边界与鉴权要求（内网/签名/JWT） |
| H-14 | 5 条网关 POST 路由（ota/suppliers/precheck-proposal, ota/oem/approve, ota/oem/release-proposals, ota/ecus/bind-target, ota/ecus/execute-sim） | S1 router.go 注释（L60-65）声称"以下网关路由要求有效请求签名"，但 L77-81 未挂任何签名/JWT 中间件；handler 内自行验签（ota_supplier.go:97 PrecheckSupplierProposal 低-S ES256；ota_oem.go:150 ApplyOEMApproval 低-S ES256；ota_ecu.go:105,169 需核对）；S3/S4/S5 均未登记这 5 条 | HANDLER_DRIFT + DOC_DRIFT | MAJOR | cloud-api-go owner | S1 router.go@67e8ef23:5890577c…:60-65,77-81; handlers/ota_supplier.go:97-123; handlers/ota_oem.go:150-187; handlers/ota_ecu.go:105,169 | 注释/实现/注册三方不一致；5 条端点在任何文档/注册表缺失，审计与客户端无法发现 | 决定这 5 条路由的中间件封装方式与文档登记 |
| H-15 | GET/POST /api/v1/governance/audit | 现 router.go:200-201 双方法都在 vs docs/reports/release_gate_final_fix_report.md P1-4 声称"路由只有 GET /governance/audit，无 POST" | DOC_DRIFT | MINOR | 文档 owner | S1 router.go@67e8ef23:5890577c…:200-201; docs/reports/release_gate_final_fix_report.md（历史报告） | 历史报告与当前代码不一致（历史快照） | 标注历史报告为 superseded；无需行为变更 |
| H-16 | PLANNED 路由 vs 实际路径 | S4 PLANNED /api/v1/digital-key/grants|requests|decisions、/api/v1/v2x/events|decisions、/api/v1/ota/tasks vs 实际已实现 /api/v1/digital-key/ops/grants|requests、/v2x/ops/events 等（不同路径）；另有 {id} vs {release_id} 参数名漂移（ota-manifest/ota-chunk/ota-key-grant L76-78） | NAMESPACE_SAFE_REUSE（路径形状）/ ORDERING_CONFLICT | MINOR | console owner | S4 apiRegistry.ts@67e8ef23:963a651d…:149,217-222; S1 router.go@67e8ef23:5890577c…:294-321 | PLANNED 身份与实际实现路径不同，未来按 PLANNED 路径开发不会命中现有实现 | 决定 PLANNED 路径命名是否对齐已实现 ops 路径 |
| H-17 | GET /api/v1/fleet/vehicles | S1: 路由存在且 ACTIVE（router.go:114） vs S4: DEPRECATED（apiRegistry.ts:99, MIGRATE_TO_CONSOLE） | AUTH/生命周期漂移（ACTIVE vs DEPRECATED） | MINOR | console + cloud owner | S1 router.go@67e8ef23:5890577c…:114; S4 apiRegistry.ts@67e8ef23:963a651d…:99 | 代码未标注弃用仍服务，前端 registry 已弃用；两方生命周期状态不一致 | 决定 fleet-vehicles 的正式生命周期状态 |
| H-18 | GET /health | 三个 runtime 各自注册 /health（S1 L28, S6 L187, S7 /health/live+/health/ready） | MULTI_CANONICAL | MINOR | 部署 owner | S1 router.go@67e8ef23:5890577c…:28; S6 gateway_api_routes.cpp@67e8ef23:f187c51d…:187; S7 service.go@67e8ef23:eb9fe5f2…:103-104 | 健康检查身份无命名空间区分；S9 只探测 gateway-cpp:8200/health，不探测 aegistrust-gateway-go | 决定多 runtime 健康路由的命名空间约定 |
| H-19 | 测试 router mirror | 仓库内不存在独立 router mirror 测试文件（glob 无 router_test.go）；集成测试（pre_cpdl_*_integration_test.go 等）直接 NewRouter 打真实路由 | TEST_MIRROR_DRIFT（不存在镜像；无漂移可证） | MINOR | 测试 owner | apps/cloud-api-go/internal/http/handlers/*_integration_test.go@67e8ef23 | 先前审计"162 vs 124"实为 S1 vs S2 注册表漂移（见 H-01），非测试镜像漂移；无独立镜像即无镜像漂移风险 | 决定是否需要独立路由镜像测试；不指定 canonical |

## 3. 特殊问题回答

**Q9（同 API route 不同 auth policy？）— 有，7 组：**
1. POST /api/v1/evidence/events — 实现=GatewaySignature 强制；API_REFERENCE=No（H-05，HIGH）
2. POST /api/v1/ota/releases/{release_id}/key-grant — 实现=GatewaySignature；API_REFERENCE=No（H-06，HIGH）
3. GET /api/v1/ota/releases/{release_id}/chunks/{index} — 实现=GatewaySignature；API_REFERENCE=No（H-07，HIGH）
4. POST /api/v1/gateways/enroll — 实现=无中间件（handler 内 PoP）；API_REFERENCE=Yes（H-08，HIGH）
5. GET /api/v1/gateways/{gateway_id}/profile — 实现=OptionalGatewaySignature（匿名+最小元数据）；前端 registry='Gateway 鉴权'（H-09，MAJOR）
6. POST /api/v1/gateways/heartbeat — 实现=GatewaySignature；旧文档=JWT/RBAC（H-10，MAJOR）
7. GET /api/v1/ota/releases/{release_id}/manifest — 实现=公开；旧文档=JWT/RBAC；API_REFERENCE=No（H-11，MAJOR）
另：/api/v1/gateway/* 9 条在 C++ runtime 无鉴权（H-13，HIGH）——跨 runtime 同前缀不同鉴权策略。

## 4. 计数汇总（AREA H）

- 冲突登记数: 19（H-01..H-19）
- CRITICAL: 0
- HIGH: 5（H-05, H-06, H-07, H-08, H-13）
- MAJOR: 9（H-01, H-02, H-03, H-04, H-09, H-10, H-11, H-12, H-14）
- MINOR: 5（H-15, H-16, H-17, H-18, H-19）
- 阻塞: 无硬阻塞；H-05..H-08 为文档/实现鉴权契约分歧（不影响当前运行，但影响安全评估与客户端集成）
- 需要 governance decision 的 owner: API 契约 owner（H-01,02,03,04）、cloud-api-go owner（H-05..H-14 相关鉴权契约）、Gateway/安全 owner（H-12,13）、console owner（H-16,17）、部署 owner（H-18）、测试 owner（H-19）
