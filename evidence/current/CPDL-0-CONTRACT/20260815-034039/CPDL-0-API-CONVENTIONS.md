# CPDL-0 API 约定（E1）

## namespace
- /console/*（最终 CPDL 稳定 namespace）；页面不得直连 domain API
- F1 数据客户端只认 /console/*

## 约定
- 每个响应块带 authority/freshness/availability
- 错误不猜；分页统一；ID 重启可读回
- 高危动作走 RBAC + Actor Audit（Wave-1 已就绪）
