# TASK: RM2-00A 安全前置（Security Prerequisites）

## 状态（五维分离）

| 字段 | 值 |
|------|-----|
| decision_status | RATIFIED |
| implementation_status | IN_PROGRESS |
| validation_status | PARTIALLY_VALIDATED |
| integration_status | NOT_COMMITTED |
| acceptance_status | NOT_REVIEWED |
| final_status | IN_PROGRESS |
| cr | RM2-ADR-001（CapabilityEpoch + KERI 决策）关联 |
| 能力切片 | security/secret-management、governance/chain-identity |
| base_commit | 2c2f6b93e90a343cf6740c32d5f2c886dd71ff56 |
| max_remediation_rounds | 2 |

## 基础提交

BASE_COMMIT = 2c2f6b93e90a343cf6740c32d5f2c886dd71ff56

实现 Agent 必须从该提交创建干净 worktree；本任务已在此 commit 上直接推进（无并发 worktree）。

## 任务目标（RM2-D2 §88/§89 + CA F-01/F-02/F-09 关闭）

1. **F-01 默认 JWT 密钥（CRITICAL）关闭**：
   - `config.ValidateSecrets()` 拒绝已知默认密钥（JWT_SECRET=change-me-local-demo、
     OTA_KEY_WRAP_SECRET=aegisdrive-kek-32-bytes-dev-key!!、
     AEGIS_BOOTSTRAP_ADMIN_PASSWORD=AegisDrive@123456），启动 fail-closed
   - `cmd/cloud-api/main.go` 启动时调用 ValidateSecrets
   - `configs/env/platform.local.env` 从 git 跟踪移除（.gitignore 加入），
     本地使用随机密钥；example 模板去掉默认密钥并加说明
   - 验收脚本（tools/e2e_*.py）硬编码 admin 密码改为从 env 读取（_env_val）
   - 工具（evidence-submit-tool / ota-verify-tool）硬编码默认密码 fallback 改为 fail-closed
2. **F-02 manifest fail-closed（MAJOR）关闭**：
   - compose cloud-api 增加 DEPLOYMENT_MANIFEST_PATH 挂载 + AEGIS_REQUIRE_CHAIN_MANIFEST=true
   - 启动日志出现 "chain identity verified against deployment manifest"（10 合约）
   - fail-closed 负向测试：wrong genesis_hash / wrong chain_id / no-code contract → BLOCKED
3. **F-09 匿名车队读**：AEGIS_DEV_ALLOW_ANON_FLEET_READ 默认 0（env 文件）

## 允许修改

```text
apps/cloud-api-go/internal/config/config.go
apps/cloud-api-go/internal/config/config_rm2_test.go
apps/cloud-api-go/cmd/cloud-api/main.go
apps/cloud-api-go/cmd/evidence-submit-tool/main.go
apps/cloud-api-go/cmd/ota-verify-tool/main.go
configs/env/platform.local.env（本文件 git rm --cached + 随机密钥）
configs/env/platform.local.example.env
.gitignore
infra/docker/docker-compose.aegisdrive-final.yml（cloud-api 服务块）
tools/e2e_dk_chain_test.py
tools/e2e_no_vehicle_test.py
tools/e2e_ota_chain_test.py
tools/e2e_p11_auditbundle_test.py
evidence/rm2/rm2-00a/**（证据）
docs/project-history/**（基线/ADR 已落盘）
```

## 禁止修改

```text
docs/baseline/**、docs/governance/policies/**
evidence/archive/**
tasks/completed/**
公共协议契约（docs/protocols/**）、数据模型（未在允许列表的 migration）
其他测试参数、依赖版本、构建配置（compose cloud-api 服务块除外）
```

## 验收命令

```text
cd apps/cloud-api-go
go build ./...                        # EXIT 0
go test ./internal/config/ -run ValidateSecrets -count=1 -v   # 3 拒绝 + 1 放行 PASS
go test ./internal/infrastructure/besu/ -run "FailClosed|Manifest|ChainIdentity" -count=1 -v  # 3 BLOCKED PASS

# live fail-closed 验证：
# JWT_SECRET=change-me-local-demo 启动 → exit 1（拒绝）
# 旧默认密钥伪造 token → HTTP 401
# 旧 admin 密码登录 → 401；新 env 密码登录 → OK

cd infra/docker && docker compose -f docker-compose.aegisdrive-final.yml up -d cloud-api
docker logs aegisdrive-cloud-api | grep "chain identity verified"   # 10 合约

# 回归（用新 env）：
cd C:\Users\29170\Desktop\AegisDrive
python tools/e2e_dk_chain_test.py        # 14/0 PASS
python tools/e2e_no_vehicle_test.py      # 19/0 PASS
```

## 必须产生的证据

- evidence/rm2/rm2-00a/<ts>/：timestamp、git.txt、build.txt、tests.txt、
  security-probes.txt（伪造 token 401 / 默认密钥启动拒绝）、reg-dk.txt、reg-no_vehicle.txt、
  compose-diff.txt、manifest.sha256
- changed-paths 清单 + git diff

## 提交条件

- 全部验收 PASS → 允许提交，validation_status = VALIDATED，integration_status = COMMITTED
- 任一失败 → validation_status = REJECTED，进入修复轮次（上限 2）

## 审计要求

审计 Agent 独立重放：伪造默认密钥 token 必须 401；默认密钥启动必须 exit≠0；
configs/env/platform.local.env 不在 git 跟踪内；回归 14/0 + 19/0 与存档一致。

## 停止条件

max_remediation_rounds = 2。
