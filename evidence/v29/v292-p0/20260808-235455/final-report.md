# FIX-OTA-CHUNK final-report

## 任务
kanban t_19fe20dcb134a (backend-dev): 修复 apps/cloud-api-go/internal/http/handlers/ota_extra.go ListReleaseChunks 500 缺陷；tools/e2e OTA chunk 步真实 200；e2e 回归不降级。

## 关键发现（fail-closed，如实记录差异）
1. 源码修复在任务开始时已存在：commit 9fb4808 (fix(ota) ListReleaseChunks chunk_size 列名修复 FIX-P0-8-01) 已是 HEAD 祖先。git show HEAD:ota_extra.go 显示 SQL 已是 chunk_size。
2. 真实根因是部署未同步：运行中的 aegisdrive-cloud-api 容器是修复前镜像（含 size 缺陷），因此生产 e2e 的 chunk 步报 HTTP 500 Unknown column size。任务卡描述的 修复 size->chunk_size 在 git 侧已闭环，缺的是把修复部署到运行栈。
3. 我做的 source 改动（size->chunk_size）经核实相对 HEAD 为无净差；据此我只提交了先前缺失的回归守卫测试，未 sweep 其他文件。
4. ota_extra.go 工作树存在他人未提交的 CreateCampaign 改动（otainstalltaskssvc 集成），非本卡范围，未随本卡提交，保留在工作树待其归属 worker 处理。

## 处置
- 用正式 compose 重建 aegisdrive-cloud-api 镜像并从固定源代码重新部署：
  docker compose -p docker -f infra/docker/docker-compose.aegisdrive-final.yml build cloud-api
  docker compose -p docker -f infra/docker/docker-compose.aegisdrive-final.yml up -d --no-deps cloud-api
  容器镜像变更：3e195fa2...(旧) -> 08c73538...(新，健康)。
- 新增回归守卫测试 TestListReleaseChunksQueriesChunkSizeColumn（source 级断言，复用既有 embed ota_extra.go 模式），提交 06dc98f。

## 验证
| 检查 | 结果 |
|---|---|
| 修复前生产 e2e（旧容器） | FAIL 11 chunks HTTP 500 Unknown column size ; PASS=15 FAIL=1 (artifacts/e2e-baseline-prefix-run.txt) |
| 修复后生产 e2e（新容器） | PASS 11 release chunks list count=1 ; PASS=16 FAIL=0 OBS=0 ; exit 0 (stdout + artifacts) |
| go build ./... | exit 0 |
| go vet ./internal/http/handlers/ | exit 0 |
| go test -run TestListReleaseChunksQueriesChunkSizeColumn -v | PASS |
| go test ./internal/http/handlers/ (full) | ok |
| 完整链锚定未降级 | 6/7 grant 仍旧 live Besu anchored (tx+block) |
| 攻击/失败关闭未降级 | 12-15 unauth/unknown 均拒绝 |

## 结论
FIX-OTA-CHUNK 关闭（deployment-level）。OTA 生产链 chunk 步在真实栈从 HTTP 500 恢复为 200（count=1），e2e 全绿 16/0 无回归。新增回归守卫杜绝未来把 size 改回去。源码修改已由 9fb4808 覆盖；本卡净交付=部署同步 + 回归测试 + 七件套证据。
D8 判据：本卡范围仅 chunk 步解阻，不等同 OTA CLOSED（closedloop 由 P0-9/10/11 + FINAL 审计负责）。

## 边界/风险
- 未触碰迁移链（firmware_chunks 已随 up11 存在，无新迁移号）。
- 未触碰公共接口/协议契约/依赖版本。
- 工作树其他未提交改动（CreateCampaign 等）归属其他并行 worker，未纳入本卡提交。
