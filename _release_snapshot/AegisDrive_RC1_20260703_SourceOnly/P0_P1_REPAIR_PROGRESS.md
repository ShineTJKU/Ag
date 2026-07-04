# P0/P1 修复阶段进度跟踪

## 阶段 1: Besu final volume / genesis mismatch 修复
- [ ] 1.1 定位 final compose Besu 容器名/volume/genesis/nodekey
- [ ] 1.2 记录当前状态 (volume inspect, genesis sha256, nodekey, 报错日志)
- [ ] 1.3 备份 Besu volume 到 tar
- [ ] 1.4 路线 A: 删除/重建 Besu volume
- [ ] 1.5 启动 final Besu, 验证 blockNumber 增长
- [ ] 1.6 重新部署 GatewayEvidenceAnchorRegistry
- [ ] 1.7 更新 contract_addresses.besu.json
- [ ] 1.8 重跑 AUD-13 integration tests (5/5 PASS)

## 阶段 2: Docker final 栈重验收
- [ ] 2.1 docker compose up -d
- [ ] 2.2 docker compose ps
- [ ] 2.3 Cloud API /health
- [ ] 2.4 Besu RPC eth_blockNumber
- [ ] 2.5 MySQL/Redis/MinIO connectivity
- [ ] 2.6 Worker logs 无 panic/fatal

## 阶段 3: 重跑 E2E
- [ ] 3.1 Enrollment E2E
- [ ] 3.2 OTA E2E
- [ ] 3.3 Evidence Anchor E2E

## 阶段 4: Console Web npm integrity 修复
- [ ] 4.1 npm cache clean + rm node_modules + npm ci
- [ ] 4.2 npm run typecheck
- [ ] 4.3 npm run build

## 阶段 5: Git 元数据损坏处理
- [ ] 5.1 检查 .git 状态
- [ ] 5.2 git fsck 诊断

## 阶段 6: scripts scanner 扩展
- [ ] 6.1 审计 _fix_db2/4/5.py
- [ ] 6.2 移动到 test_only/deprecated
- [ ] 6.3 扩展 verify_no_direct_sql.ps1
- [ ] 6.4 重新运行 scanner exit 0
- [ ] 6.5 更新 scripts/README.md

## 阶段 7: 最终验收报告
- [ ] 7.1 输出最终报告
