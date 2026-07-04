# Checklist: Backend Crash Root Cause Analysis & Stability Fix

## 服务状态诊断
- [x] Task 1.1: `docker ps -a` + `docker stats --no-stream` 已执行，容器状态已记录
- [x] Task 1.2: `netstat -ano` 已检查 8000/8200/8400/8545 端口，占用情况已记录
- [x] Task 1.3: `tasklist` 已确认各进程存活状态
- [x] Task 1.4: 每个服务 health endpoint curl 返回状态码、响应时间、错误信息已记录
- [x] Task 1.5: 服务状态诊断表已输出（进程/端口/HTTP/响应时间/是否崩溃）

## 日志收集
- [x] Task 2.1: Docker 容器日志 tail 300 已收集（cloud-api / qbft / mysql / minio）
- [x] Task 2.2: OOMKilled / panic / connection refused / timeout / restart 状态已记录
- [x] Task 2.3: Gateway/Simulator 本地旧日志已检查

## 启动脚本
- [x] Task 3.1: `scripts/run_gateway_with_logs.ps1` 已创建，可正常启动 Gateway 并输出日志
- [x] Task 3.2: `scripts/run_simulator_with_logs.ps1` 已创建，可正常启动 Simulator 并输出日志
- [x] Task 3.3: `scripts/check_runtime_ports.ps1` 已创建，可输出端口/进程状态表
- [x] Task 3.4: Gateway 日志包含启动时间/PID/端口/Cloud URL/profile_source/请求记录/退出码
- [x] Task 3.5: Simulator 日志包含启动时间/PID/端口/Gateway URL/请求记录/事件数量/退出码

## Simulator event_log 修复
- [x] Task 4.1: event_log.py MAX_EVENTS=500，超限自动丢弃旧事件
- [x] Task 4.2: /simulator/events 默认 limit=100，支持 ?limit=N
- [x] Task 4.3: /simulator/cockpit/state events/timeline 只返回最近 30 条
- [x] Task 4.4: 注入 2000 事件后响应时间 < 500ms

## Gateway Cloud profile 修复
- [x] Task 5.1: Cloud HTTP timeout 2 秒
- [x] Task 5.2: profile 缓存 TTL 5 秒
- [x] Task 5.3: /gateway/health 不同步拉 Cloud
- [x] Task 5.4: /gateway/profile 返回 profile_source / profile_age_ms / cloud_latency_ms / last_error
- [x] Task 5.5: Cloud 不可用时返回 DEGRADED，不伪造 ACTIVE

## Cloud API health 修复
- [x] Task 6.1: health handler 已检查
- [x] Task 6.2: /health light health，依赖独立 timeout 2 秒，缓存 3 秒
- [x] Task 6.3: /health/governance 依赖独立 timeout，单个慢不拖死
- [x] Task 6.4: 每个 check 返回 latency_ms

## 前端轮询修复
- [x] Task 7.1: Dashboard 健康轮询 >= 5 秒
- [x] Task 7.2: 同类请求 in-flight 去重
- [x] Task 7.3: 页面隐藏时暂停轮询
- [x] Task 7.4: Promise.all → Promise.allSettled
- [x] Task 7.5: Runtime cockpit events 带 limit

## 崩溃复现脚本
- [x] Task 8.1: `scripts/reproduce_backend_crash.ps1` 已创建，支持参数
- [x] Task 8.2: 每轮 health + DK + V2X + OTA 请求正确执行
- [x] Task 8.3: 每 10 轮 OTA Full Install 触发
- [x] Task 8.4: CSV 日志格式正确
- [x] Task 8.5: 崩溃时记录最后 20 请求 + 端口 + 进程 + 日志
- [x] Task 8.6: summary.md 报告已生成

## 启动方式修复
- [x] Task 9.1: AEGIS_CLOUD_BASE_URL 明确为 http://127.0.0.1:8000
- [x] Task 9.2: Gateway 子进程环境变量正确传递
- [x] Task 9.3: Simulator PYTHONPATH 正确
- [x] Task 9.4: health 轮询最多 10 次，失败打印日志

## 构建验证
- [x] Task 10.1: Gateway cmake build 成功
- [x] Task 10.2: Simulator Python compileall 成功
- [x] Task 10.3: Console Web typecheck 通过
- [x] Task 10.4: Console Web build 通过

## 长稳验证
- [x] Task 11.1: 新启动脚本启动所有服务成功
- [x] Task 11.2: 5 分钟长稳测试已执行
- [x] Task 11.3: 结果已记录（LONGRUN_SMOKE_ONLY 或具体崩溃信息）
- [x] Task 11.4: 最终结论已判定
