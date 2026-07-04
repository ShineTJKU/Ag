# AegisDrive 实现状态矩阵

| 模块 | 状态 | 证据 | 边界 |
|---|---|---|---|
| Go Cloud API | IMPLEMENTED/PARTIAL | 扫描到 89 个路由 | 外部 MySQL/MinIO/Besu 未在本生成器中启动 |
| Gateway C++ | IMPLEMENTED/PARTIAL | 扫描到 8 个路由和策略模块 | 需结合 C++ 测试与硬件输入 |
| Signal Hub | IMPLEMENTED/PARTIAL | 扫描到 8 个 FastAPI 路由 | CAN/SOME/IP 完整栈为 PARTIAL/PLANNED |
| Vehicle Twin | IMPLEMENTED/PARTIAL | 扫描到 12 个 FastAPI 路由 | 仿真环境，不等于真实车辆 |
| Besu/QBFT | PARTIAL | 合约与部署文件存在 | 本生成器未执行真实交易 |
| Console Web | IMPLEMENTED/PARTIAL | 前端项目存在 | 类型检查问题需单独收口 |
| K8s | IMPLEMENTED/PARTIAL | `infra/k8s` 已生成 | 需真实集群 dry-run/部署 |
