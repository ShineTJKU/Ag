# Gateway Cloud Profile 正式联动 Spec

## Why
当前 Gateway 使用硬编码 `default_profile()`（`profile_source: "LOCAL_RUNTIME_PROFILE"`）进行 Digital Key/OTA/V2X 判定。Cloud API 已有正式 `/api/v1/gateways/{gateway_id}/profile` 端点，返回数据库中的 binding_status、identity_status、active_grants。Gateway 的 `load_profile()` 已包含 Cloud API 拉取逻辑但失败时静默降级到 `default_profile()`，导致运行时实际上从未使用真实 Cloud governance profile。

## What Changes
- Gateway 启动时配置 `AEGIS_CLOUD_BASE_URL` 指向 Cloud API 8000
- **BREAKING**: `default_profile()` 改为仅在无 Cloud URL 时使用（纯 DEV fallback）
- Cloud API 可达但返回非 2xx / 网络超时 → Gateway 返回 `PROFILE_UNAVAILABLE` / `DEGRADED`，**不允许伪造 ACTIVE**
- Cloud profile 必须包含 `binding_status`、`identity_status`、`active_grants`（含 revoked/expired 状态）
- Digital Key / OTA / V2X 判定优先使用 Cloud profile
- 需要先确保 Cloud API 8000 + MySQL + Besu Docker 全栈运行，数据库中有真实 gateway/vehicle/binding/grant 记录
- 重新验证 ACTIVE 授权 ALLOW、REVOKED/EXPIRED/MISSING DENY
- **禁止**：新增功能、修改 Cloud API 治理状态机、Besu 合约地址

## Impact
- Affected specs: `runtime-vendor-verification` (Gateway profile upgrade)
- Affected code: `apps/gateway-cpp/src/cloud_profile_client.cpp`, Gateway 启动脚本/环境变量, Cloud API Docker 栈

## ADDED Requirements

### Requirement: Gateway Cloud Profile Fetch
系统 SHALL 在配置了 `AEGIS_CLOUD_BASE_URL` 时从 Cloud API 拉取正式 gateway profile。

#### Scenario: Cloud profile loaded successfully
- **WHEN** `AEGIS_CLOUD_BASE_URL=http://cloud-api:8000` 且 Cloud API 返回 200
- **THEN** Gateway profile 的 `profile_source` 字段为 `"CLOUD_API"`
- **AND** profile 包含数据库中的 binding_status, identity_status, active_grants

### Requirement: Cloud Unavailable → DEGRADED (No Silent Fallback)
系统 SHALL 在 Cloud API 配置但不可达时返回 DEGRADED，不得静默使用 default_profile。

#### Scenario: Cloud API unreachable
- **WHEN** `AEGIS_CLOUD_BASE_URL` 已设置但 HTTP 请求失败（超时/连接拒绝/非 2xx）
- **THEN** `load_profile()` 返回包含 `"profile_source": "DEGRADED"` 的 profile
- **AND** `binding_status` 不为 "ACTIVE"（拒绝所有判定）
- **AND** 不返回 `default_profile()` 的伪造 ACTIVE/ALLOW

#### Scenario: No Cloud URL configured (DEV mode)
- **WHEN** `AEGIS_CLOUD_BASE_URL` 未设置
- **THEN** 仍可使用 `default_profile()`（profile_source: LOCAL_RUNTIME_PROFILE）
- **AND** Gateway 日志提示 using development profile

### Requirement: Digital Key / OTA / V2X with Cloud Profile
系统 SHALL 在 Cloud profile 加载后使用其 binding_status、identity_status、active_grants 进行安全判定。

#### Scenario: ACTIVE binding + ACTIVE grant → ALLOW
- **WHEN** Cloud profile 中 binding_status=ACTIVE, identity_status=ACTIVE, grant KEY-001 ACTIVE
- **THEN** Digital Key evaluate 返回 ALLOW

#### Scenario: REVOKED grant → DENY
- **WHEN** grant 的 revoked=true
- **THEN** Digital Key evaluate 返回 DENY AUTH_REVOKED

#### Scenario: Cloud profile unavailable → PROFILE_UNAVAILABLE
- **WHEN** Cloud API 不可达
- **THEN** Gateway 所有 evaluate 端点返回 503 含 decision=DENY reason_code=PROFILE_UNAVAILABLE

### Requirement: Verification Acceptance
系统 SHALL 输出 Gateway 实际使用的 profile_source 并重新验证全部 flow。

#### Scenario: Acceptance report
- **WHEN** 验证完成
- **THEN** 输出 Gateway 使用的 profile_source（CLOUD_API 或 LOCAL_RUNTIME_PROFILE 或 DEGRADED）
- **AND** 重新验证 ACTIVE/REVOKED/EXPIRED/MISSING 四种 Digital Key 场景
- **AND** 最终结论为 GATEWAY_CLOUD_PROFILE VERIFIED 或 PARTIAL
