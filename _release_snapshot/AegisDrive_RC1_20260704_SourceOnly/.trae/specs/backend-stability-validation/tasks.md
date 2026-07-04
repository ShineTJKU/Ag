# Tasks: Backend Stability Validation

- [x] **Task 1: 修复 Cloud API runtime/matrix 串行探测**
  - [x] 1.1 读取 `apps/cloud-api-go/internal/http/handlers/runtime.go`，理解当前 RuntimeMatrix 实现
  - [x] 1.2 将 8 个 service probe 改为并发 goroutine（使用 sync.WaitGroup + channel）
  - [x] 1.3 每个子服务添加独立 2s timeout（使用 context.WithTimeout）
  - [x] 1.4 添加 3s 短缓存（matrixCacheMu + matrixCached + matrixCachedAt）
  - [x] 1.5 每个子服务返回 latency_ms 和 last_error 字段
  - [x] 1.6 单服务超时时只标记该项 degraded，不拖死整体
  - [x] 1.7 `go build -buildvcs=false ./...` 编译通过

- [x] **Task 2: 新增 probe_runtime_matrix.ps1 探测脚本**
  - [x] 2.1 创建 `scripts/probe_runtime_matrix.ps1`
  - [x] 2.2 连续请求 `/api/v1/runtime/matrix` 100 次，间隔 2 秒
  - [x] 2.3 记录 timestamp / status_code / latency_ms / body_size_kb / core_status / runtime_status / slow_subcheck / error
  - [x] 2.4 输出统计：p50/p95/max latency、slow count (>3000ms)、timeout count (>8000ms)、fail count
  - [x] 2.5 输出 CSV 日志文件

- [x] **Task 3: 新增 stress_simulator_events.ps1 压力测试脚本**
  - [x] 3.1 创建 `scripts/stress_simulator_events.ps1`
  - [x] 3.2 连续注入 2000 个 SIGNAL_UPDATE 事件到 Simulator
  - [x] 3.3 测试 `/simulator/events?limit=50` 延迟和 body size
  - [x] 3.4 测试 `/simulator/cockpit/state` 延迟和 body size
  - [x] 3.5 输出通过/失败判定：events < 500ms, cockpit < 500ms, event count <= 500

- [x] **Task 4: 更新 reproduce_backend_crash.ps1 长稳脚本**
  - [x] 4.1 每轮增加 `GET /api/v1/runtime/matrix` 探测
  - [x] 4.2 每轮增加 Besu `eth_blockNumber` JSON-RPC 探测
  - [x] 4.3 每轮增加 `GET /simulator/events?limit=50` 探测
  - [x] 4.4 增加 body_size_kb 列记录
  - [x] 4.5 summary.md 增加每个接口的 p50/p95/max latency 和响应体 min/max

- [x] **Task 5: 修复 Console Web 状态分类**
  - [x] 5.1 在 `DashboardView.vue` 中实现 core/runtime 分离逻辑
  - [x] 5.2 状态分类规则：Cloud/health 失败→API_FAILED，Besu 失败→CHAIN_DEGRADED，Core 正常+Runtime 慢→CORE_PASS_RUNTIME_DEGRADED，Core 正常+Runtime 未启动→CORE_PASS_RUNTIME_NOT_STARTED
  - [x] 5.3 runtime timeout 不再显示为全局 API_FAILED
  - [x] 5.4 `vue-tsc --noEmit` typecheck 通过

- [x] **Task 6: 构建验证**
  - [x] 6.1 Go Cloud API `go build -buildvcs=false ./...` 通过
  - [x] 6.2 Docker Cloud API 镜像重建 `docker compose -f infra\docker\docker-compose.platform-qbft.yml build cloud-api`
  - [x] 6.3 Console Web `npm --prefix apps\console-web run typecheck && npm run build` 通过

- [x] **Task 7: 执行顺序验证流程**
  - [x] 7.1 重启 Docker Cloud API 容器（加载新镜像）
  - [x] 7.2 用启动脚本重启 Gateway + Simulator
  - [x] 7.3 执行 `probe_runtime_matrix.ps1` 100 次探测
  - [x] 7.4 执行 `stress_simulator_events.ps1` 压力测试
  - [x] 7.5 执行 `reproduce_backend_crash.ps1 -DurationMinutes 20`
  - [x] 7.6 长稳结束后检查 Docker stats 和资源使用

- [x] **Task 8: 最终结论判定**
  - [x] 8.1 整理最终报告（26 项必须内容）
  - [x] 8.2 根据 CLOSED/PARTIAL/REGRESSED 规则判定最终结论

# Task Dependencies
- Task 1（runtime/matrix 修复）无依赖，首先执行
- Task 2（probe 脚本）无依赖，可与 Task 1 并行
- Task 3（stress 脚本）无依赖，可与 Task 1 并行
- Task 4（更新长稳脚本）无依赖，可与 Task 1 并行
- Task 5（Console Web 分类）无依赖，可与 Task 1 并行
- Task 6（构建验证）依赖 Task 1 + Task 5 完成
- Task 7（执行验证流程）依赖 Task 1-6 全部完成
- Task 8（最终结论）依赖 Task 7 完成
