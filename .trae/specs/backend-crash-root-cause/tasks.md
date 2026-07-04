# Tasks: Backend Crash Root Cause Analysis & Stability Fix

- [x] **Task 1: 服务状态诊断 — 确认哪个服务崩溃**
  - [x] 1.1 执行 `docker ps -a` + `docker stats --no-stream` 检查 Docker 容器状态
  - [x] 1.2 执行 `netstat -ano` 检查 8000/8200/8400/8545 端口占用
  - [x] 1.3 执行 `tasklist` 检查 Gateway/Simulator/Cloud API/Besu 进程存活
  - [x] 1.4 curl 每个服务 health endpoint 并记录状态码、响应时间、错误信息
  - [x] 1.5 输出服务状态诊断表（进程/端口/HTTP/响应时间/是否崩溃）

- [x] **Task 2: 收集 Docker 与本地进程日志**
  - [x] 2.1 收集 Docker 容器日志（cloud-api / qbft / mysql / minio / console-web / reverse-proxy）tail 300 行
  - [x] 2.2 记录是否 OOMKilled / panic / connection refused / timeout / restart
  - [x] 2.3 检查 Gateway/Simulator 本地是否有旧日志文件

- [x] **Task 3: 新增带日志的启动脚本**
  - [x] 3.1 创建 `scripts/run_gateway_with_logs.ps1`：杀旧进程→检查端口→传 env→启动→轮询 health→日志文件
  - [x] 3.2 创建 `scripts/run_simulator_with_logs.ps1`：杀旧进程→检查端口→传 PYTHONPATH→启动→轮询 health→日志文件
  - [x] 3.3 创建 `scripts/check_runtime_ports.ps1`：输出端口占用/进程存活状态表
  - [x] 3.4 Gateway 日志记录：启动时间/PID/端口/AEGIS_CLOUD_BASE_URL/profile_source/每个请求 method+path+status+latency_ms/异常栈/退出码
  - [x] 3.5 Simulator 日志记录：启动时间/PID/端口/GATEWAY_BASE_URL/每个请求 method+path+status+latency_ms/事件数量/异常栈/退出码

- [x] **Task 4: 修复 Simulator event_log 无限增长**
  - [x] 4.1 `event_log.py`：新增 MAX_EVENTS=500，超过时自动丢弃旧事件
  - [x] 4.2 `main.py` `/simulator/events`：默认 limit=100，支持 `?limit=N` 参数
  - [x] 4.3 `main.py` `/simulator/cockpit/state`：events/timeline 只返回最近 30 条
  - [x] 4.4 验证：注入 2000 个事件后 `/simulator/cockpit/state` < 500ms，`/simulator/events?limit=50` < 500ms

- [x] **Task 5: 修复 Gateway Cloud profile 拉取阻塞**
  - [x] 5.1 `cloud_profile_client.cpp`：Cloud HTTP 请求超时设为 2 秒
  - [x] 5.2 `cloud_profile_client.cpp`：profile 内存缓存 TTL 5 秒
  - [x] 5.3 `gateway_api_routes.cpp` `/gateway/health`：不同步拉取 Cloud profile（仅返回本地状态）
  - [x] 5.4 `gateway_api_routes.cpp` `/gateway/profile`：返回 profile_source / profile_age_ms / cloud_latency_ms / last_error
  - [x] 5.5 Cloud 不可用时 profile_source 返回 DEGRADED，不伪造 ACTIVE

- [x] **Task 6: 修复 Cloud API health 过重**
  - [x] 6.1 检查 `apps/cloud-api-go/internal/http/handlers/` 中 health handler
  - [x] 6.2 `/health`：改为 light health，每个依赖检查独立 timeout 2 秒，结果缓存 3 秒
  - [x] 6.3 `/health/governance`：每个依赖（Besu/receipt/outbox）独立 timeout 2 秒，单个慢返回 degraded 不拖死
  - [x] 6.4 每个 check 返回 latency_ms

- [x] **Task 7: 修复 Console Web 高频轮询**
  - [x] 7.1 DashboardView 健康轮询间隔 >= 5 秒（当前若 < 5 秒则改）
  - [x] 7.2 同类请求未完成时不重复发送（加 in-flight 标志）
  - [x] 7.3 页面隐藏时暂停轮询（document.visibilitychange）
  - [x] 7.4 多接口并行调用从 Promise.all 改为 Promise.allSettled
  - [x] 7.5 Runtime cockpit 状态轮询保持 1 秒，但 events 必须加 limit

- [x] **Task 8: 新增崩溃复现脚本**
  - [x] 8.1 创建 `scripts/reproduce_backend_crash.ps1`：支持 -DurationMinutes -IntervalSeconds 参数
  - [x] 8.2 每轮请求：所有服务 health + DK ACTIVE + V2X Normal + V2X High + OTA Missing
  - [x] 8.3 每 10 轮执行 OTA Full Install
  - [x] 8.4 记录 CSV：timestamp / service / url / status / latency_ms / body_size / error
  - [x] 8.5 崩溃时立即记录：崩溃服务 / 最后 20 个请求 / 端口状态 / 进程状态 / 日志 tail
  - [x] 8.6 输出 summary.md 报告

- [x] **Task 9: 修复 PowerShell 启动方式问题**
  - [x] 9.1 确保 `run_gateway_with_logs.ps1` 中 AEGIS_CLOUD_BASE_URL 明确设为 `http://127.0.0.1:8000`（不带 /api/v1）
  - [x] 9.2 确保 Gateway 子进程能拿到环境变量（使用 Start-Process -ArgumentList + env 传递）
  - [x] 9.3 确保 Simulator 启动前 PYTHONPATH 设置为项目根目录
  - [x] 9.4 启动后 health 轮询最多 10 次（10 秒），失败则打印日志退出

- [x] **Task 10: Gateway 重新编译 + 构建验证**
  - [x] 10.1 `cmake --build apps\gateway-cpp\build-evidence --config Debug --target aegisdrive_gateway`
  - [x] 10.2 `python -m compileall apps\vehicle-simulator\src`
  - [x] 10.3 `npm --prefix apps\console-web run typecheck`
  - [x] 10.4 `npm --prefix apps\console-web run build`

- [x] **Task 11: 长稳验证**
  - [x] 11.1 用新启动脚本启动所有服务
  - [x] 11.2 执行 `reproduce_backend_crash.ps1 -DurationMinutes 5`
  - [x] 11.3 若 5 分钟通过，输出 LONGRUN_SMOKE_ONLY
  - [x] 11.4 最终结论判定

# Task Dependencies
- Task 1（服务状态诊断）无依赖，首先执行
- Task 2（日志收集）依赖 Task 1（先知道哪些服务有问题）
- Task 3（启动脚本）无依赖，可与 Task 1 并行
- Task 4（event_log 修复）无依赖，可并行
- Task 5（Gateway Cloud profile 修复）无依赖，可并行
- Task 6（Cloud API health 修复）无依赖，可并行
- Task 7（前端轮询修复）无依赖，可并行
- Task 8（崩溃复现脚本）依赖 Task 3（需要启动脚本）
- Task 9（启动方式修复）在 Task 3 中一并修复
- Task 10（构建验证）依赖 Task 4+5+6+7 的代码修改完成
- Task 11（长稳验证）依赖 Task 1-10 全部完成
