# G1-WORKTREE-HYGIENE 治理决策日志 (ts=20260809-084432)

## 起点
- HEAD 起点: 6f85e1fd (冻结时), 后推进 632c54b(HYGIENE-AUTH) -> fc8c25c(HYGIENE-LEGACY)
- 冻结工作树快照: freeze_porcelain.txt (9625 行)
- 全量删除清单: deleted_paths.txt (9337 条)

## 分类汇总
- D 删除: 9337 -> 已全部 RESTORE 恢复至 HEAD（git checkout HEAD --），除 _release_snapshot（见下）
- M 修改: 134 -> 57 提交为 HYGIENE-AUTH；其余 82 分类中
- ?? 未跟踪: 154 -> 分类中

## 决策 1: _release_snapshot/ (6188 tracked) = HISTORICAL-LEGACY -> 隔离出主线
- 证据: fresh git clone 在 _release_snapshot/... 报 'Filename too long'（路径~266-280字符>Windows MAX_PATH 260）
- 违反验收条件#2(fresh clone 可构建)
- git rm --cached + .gitignore，保留磁盘文件；live AegisDrive_UI_References(197字符,健康) 保留
- 提交: fc8c25c

## 决策 2: apps/gateway-cpp, apps/qt-cockpit, apps/vehicle-simulator 等 D = RESTORE
- live C++ source 被本地删除，恢复至 HEAD（来源可信，非垃圾）

## 决策 3: AegisDrive_UI_References (2282 tracked) = KEEP（保留）
- 3D 场景参考资产、delivery_generator.py protected_prefixes 依赖；最长路径197字符（健康）
- 不做 gitignore，保留在主线

## 决策 4: 认证路径验证（HYGIENE-AUTH）
- 提交前 go build ./... + go test ./... 在 cloud-api-go 与 cloud-workers-go 全过
- 提交后 fresh clone fc8c25c: cloud-api-go build=0 + auth tests(protocol/crypto/handlers/middleware/evidencesvc) 全 ok
- 生产认证行为已不依赖未提交代码
- 提交: 632c54b (57 files, +6011/-496)

## 决策 5: secret 处理 (fail-closed)
- 恢复 configs/env/platform.qbft.local.env（*.env 禁止提交; ANCHOR_SIGNER_PRIVATE_KEY 已在 HEAD，超G1范围）
- docker-compose.platform-cloudchain.yml / start.ps1: AegisDrive@123456 为 demo 引导admin密码（项目既有约定,非生产凭据, KEEP）
- ANCHOR_SIGNER_PRIVATE_KEY 等已在 HEAD 历史（既有问题,G1不制造,报告中flag）

## 决策 6: cockpit-runtime/ (2754 files) = GENERATED（打包产物,gitignore）
- gateway-cpp Dockerfile 构建内容改为 cockpit-runtime/gateway-cpp = 回归（依赖未跟踪生成目录,违反"无构建依赖未提交文件"）
- docker-compose.qbft-final.yml 恢复为 apps/gateway-cpp（canonical tracked source）已 RESTORE
