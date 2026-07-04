# AegisDrive Go Cloud API Migration Phase 2 Spec

## Why
Phase 1 创建了 Go Cloud API 骨架（编译通过），但未证明真实运行时能力。Phase 2 必须完成 Docker 切换、密钥管理闭环、OTA 加密解密联调、全量测试验收。

## What Changes

- **BREAKING**: Docker cloud-api 容器从 Python/uvicorn 切换为 Go binary
- **BREAKING**: `firmware_releases.encryption_key` 废弃，不再读写
- 新增 4 张迁移表：`gateway_identities`, `gateway_enrollment_tokens`, `nonce_records`, `key_rotation_events`
- env 文件新增 `OTA_KEY_WRAP_SECRET` 环境变量
- 补齐 Go handler 真实实现（替代 placeholder）
- 废弃清理旧 Python 错误方案（`_release_keys`, `add_encryption_key_col.py`, raw key 日志）
- 新增 7 个测试套件（GO-RUNTIME-001~040）
- 生成 4 份主目录报告

## Impact
- Affected specs: go-cloud-api-migration（Phase 1 延续）
- Affected code: `apps/cloud-api-go/**`, `infra/docker/docker-compose.platform-cloudchain.yml`, `configs/env/platform.local.env`, `apps/cloud-api/` (legacy), `scripts/` (cleanup)

---

## ADDED Requirements

### Requirement: 数据库迁移补齐
Go 迁移引擎 SHALL 包含全部 22 张表，新增 4 张缺失表。

#### Scenario: 迁移幂等执行
- **WHEN** 多次启动 Go Cloud API
- **THEN** 已应用的迁移不重复执行，不报错

#### Scenario: 迁移失败阻止启动
- **WHEN** 某张表创建失败
- **THEN** system health 报告 unhealthy，不假装健康

### Requirement: Docker 真实切换到 Go
Docker compose SHALL 使用 Go binary 作为 cloud-api 容器 runtime。

#### Scenario: cloud-api 容器不含 Python
- **WHEN** `docker exec cloud-api which python`
- **THEN** 找不到 python

#### Scenario: cloud-api 容器入口是 Go binary
- **WHEN** `docker inspect cloud-api`
- **THEN** Entrypoint 为 `["/app/cloud-api"]`

### Requirement: Key Grant 安全闭环
Key grant 端点 SHALL 完成 Level 1（7 项校验）完整实现。

#### Scenario: Wrong vehicle denied
- **WHEN** 请求 vehicle_id 与 release 不相关
- **THEN** 返回 403，不返回 key_material

#### Scenario: Wrapped key only in DB
- **WHEN** 查询 ota_key_grants 表
- **THEN** wrapped_data_key_b64 非空，不存在 raw key 列

### Requirement: OTA 加密上传真实可用
Go Cloud API OTA upload SHALL 执行完整的 AES-256-GCM 加密 + 分块 + MinIO 上传。

#### Scenario: Encrypted hash differs
- **WHEN** 上传 AES-256-GCM 加密 package
- **THEN** encrypted_package_sha256 != plaintext_package_sha256

#### Scenario: Raw key not persisted
- **WHEN** 上传完成后查询所有 DB 表
- **THEN** 不存在 raw data key 明文

### Requirement: C++ Gateway 联调不受影响
C++ Gateway SHALL 能从 Go Cloud API 获取 key grant 并完成 AES-GCM 解密。

#### Scenario: Auth tag verified
- **WHEN** C++ Gateway 收到正确 key grant
- **THEN** ota-install.log 包含 `AES_GCM_AUTH_TAG_VERIFIED`

### Requirement: 旧 Python 方案清理
Python FastAPI Cloud API SHALL 降级为 legacy，Docker compose 不再引用。

#### Scenario: Docker compose 无 Python
- **WHEN** `docker compose config`
- **THEN** cloud-api 服务 context 指向 apps/cloud-api-go

### Requirement: 测试套件全量验收
7 个测试套件 SHALL 覆盖 GO-RUNTIME-001 至 GO-RUNTIME-040。

#### Scenario: 无 fake PASS
- **WHEN** 所有测试运行完成
- **THEN** 每个 PASS 都有真实证据（HTTP 状态码、日志行、DB 查询、文件校验）

---

## MODIFIED Requirements

### Requirement: env 配置文件
`platform.local.env` SHALL 新增 `OTA_KEY_WRAP_SECRET` 环境变量（至少 32 字节）。

### Requirement: 迁移引擎
Migration 版本 SHALL 从 17 扩展到 21，新增 `gateway_identities`(v18)、`gateway_enrollment_tokens`(v19)、`nonce_records`(v20)、`key_rotation_events`(v21)。

---

## REMOVED Requirements

### Requirement: firmware_releases.encryption_key
**Reason**: 历史错误方案，raw key 明文入库不安全
**Migration**: Go 代码不再读写此列，Python `add_encryption_key_col.py` 标记废弃，如存在历史数据 UPDATE SET NULL

### Requirement: OtaEncryptionService._release_keys
**Reason**: 进程内内存 map 跨 worker 不可靠
**Migration**: 已用 ota_key_grants 表替代

### Requirement: Python uvicorn cloud-api runtime
**Reason**: 迁移至 Go
**Migration**: Docker compose cloud-api 服务 context 改为 Go builder
