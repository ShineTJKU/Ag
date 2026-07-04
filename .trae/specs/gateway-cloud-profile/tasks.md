# Tasks

## Phase 1: Gateway Cloud Profile 逻辑改造
- [x] Task 1: 修改 cloud_profile_client.cpp Cloud 不可达时返回 DEGRADED
  - [x] 1.1 Cloud URL 已设置但 HTTP 请求失败/超时/非 2xx → 返回 DEGRADED profile（profile_source="DEGRADED", binding_status="PROFILE_UNAVAILABLE"）
  - [x] 1.2 default_profile() 仅在 `AEGIS_CLOUD_BASE_URL` 为空时使用
  - [x] 1.3 Gateway 启动日志打印实际使用的 profile_source
  - [x] 1.4 重新编译 Gateway

## Phase 2: 启动 Cloud API Docker 栈 + 准备测试数据
- [x] Task 2: 启动 Docker 全栈（MySQL + Besu + Cloud API）
  - [x] 2.1 `docker compose up -d` 启动所有服务
  - [x] 2.2 确认 Cloud API 8000 health
  - [x] 2.3 确认 MySQL 可连接，gateways/bindings/grants 表有测试数据
  - [x] 2.4 通过直接 DB insert 创建 5 个 grants（3 DK + 1 V2X + 1 OTA）

## Phase 3: 启动 Gateway 连接 Cloud
- [x] Task 3: 启动 Gateway 配置 Cloud URL
  - [x] 3.1 设置 `AEGIS_CLOUD_BASE_URL=http://127.0.0.1:8000` 启动 Gateway
  - [x] 3.2 `GET /gateway/profile` 确认 profile_source = "CLOUD_API"
  - [x] 3.3 确认 profile 包含 binding_status, identity_status, active_grants

## Phase 4: 验证 DEGRADED 行为
- [x] Task 4: 验证 Cloud 不可达时 Gateway 降级为 DEGRADED
  - [x] 4.1 停止 Cloud API
  - [x] 4.2 Gateway profile 应为 DEGRADED（非 LOCAL_RUNTIME_PROFILE）
  - [x] 4.3 Digital Key evaluate 返回 409 PROFILE_NOT_ACTIVE
  - [x] 4.4 恢复 Cloud API，profile 恢复为 CLOUD_API

## Phase 5: 重新验证 Digital Key / OTA / V2X
- [x] Task 5: 用 Cloud profile 重新跑全部 flow
  - [x] 5.1 Digital Key: ACTIVE ALLOW
  - [x] 5.2 Digital Key: REVOKED DENY
  - [x] 5.3 Digital Key: EXPIRED DENY
  - [x] 5.4 Digital Key: MISSING DENY
  - [x] 5.5 V2X: CANDIDATE / CONFIRMED / REPLAY / EXPIRED / UNKNOWN
  - [x] 5.6 OTA: install 通过 Gateway 判定

## Phase 6: 最终报告
- [x] Task 6: 输出最终报告
  - [x] 6.1 输出 Gateway profile_source
  - [x] 6.2 输出所有测试结果表
  - [x] 6.3 结论：GATEWAY_CLOUD_PROFILE VERIFIED

# Task Dependencies
- Task 1 独立（代码修改）
- Task 2 独立（Docker 栈启动）
- Task 3 依赖 Task 1 + Task 2（代码改完 + Cloud 就绪才能启动）
- Task 4 依赖 Task 3（先验证正常，再验证降级）
- Task 5 依赖 Task 3（Cloud profile 正常加载后验证 flow）
- Task 6 依赖全部
