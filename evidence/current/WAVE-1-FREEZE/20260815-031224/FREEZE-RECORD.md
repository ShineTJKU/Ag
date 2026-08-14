# WAVE-1 FREEZE（A3）
- 日期: 2026-08-15 20260815-031224
- 判定: **PRE-CPDL Wave-1 = ACCEPTED**（A1 PASS + A2 BROKEN_LOOP=0 PASS）

## canonical commit
- HEAD: **ec406362**（evidence 提交后冻结点）
- 分支: feature/rm2-01b-keri-go
- 冻结前基线: 95b853f9（用户指定起点）

## commit 链（Wave-1 完整记录）
- 95b853f9 test(keri): RM1 E2E 容错（冻结起点）
- b8fc8d5f fix(keri): durable KEL replay no-op（KERI-02-RM2）
- 53fd2ddd test(keri): E1 harness itoa + G9C oracle guard
- 10cbf3b7 docs(tasks): PRE-CPDL 任务卡
- ec406362 evidence(keri): E1-R2 FAIL + E1-R3 PASS + Wave-1 证据

## accepted tasks（Wave-1）
| 任务 | 判定 | 证据 |
|---|---|---|
| PRE-CPDL-SEC-01（v2 安全边界） | ACCEPTED | evidence/current/PRE-CPDL-SEC-01/20260815-001709/ |
| PRE-CPDL-KERI-02（KERI 权威链） | ACCEPTED | evidence/current/PRE-CPDL-KERI-02/20260815-011944/ |
| PRE-CPDL-RBAC-03（后端权限） | ACCEPTED | evidence/current/PRE-CPDL-RBAC-03/20260815-010730/ |
| PRE-CPDL-AUDIT-04（审计 actor） | ACCEPTED | evidence/current/PRE-CPDL-AUDIT-04/20260815-011231/ |
| PRE-CPDL-KERI-02-E1（真实密码学验收） | ACCEPTED（R3b PASS） | evidence/current/PRE-CPDL-KERI-02-E1/R3b-20260815-030452/ |
| PRE-CPDL-KERI-02-RM1（R1 接线修复） | ACCEPTED | evidence/current/PRE-CPDL-KERI-02-RM1/20260815-023524/ |
| PRE-CPDL-KERI-02-RM2（replay 幂等修复） | ACCEPTED（E1-R3b 独立验收） | evidence/current/PRE-CPDL-KERI-02-E1/R2-*/reproduction + R3b/ |

## accepted evidence 汇总
- E1-R3b 11/11 + FI 3/3（K1-K11 + relay + verifier unavailable + DB + sink + projection）
- cloud-workers keri 全套件 ok（g1-g10 + e1，G9C 正确 skip）
- cloud-api 回归全 PASS（KeriAuthority 5/5, RBAC 4/4, SEC 5/5, RM1E2E 4/4, AuditActor 4/4, APIV2Projection）
- 16链复审 BROKEN_LOOP=0（evidence/current/PRE-CPDL-WAVE1-16CHAIN-AUDIT/20260815-031150/）

## known PARTIAL chains（不阻塞，Wave-2 任务书已显式规划）
- C/E: DK evidence 直插（TASK-07）
- H: V2X candidate↔evidence（TASK-08）
- P: Authorize* 持久化（TASK-09）
- N: DK 在线 operation 线程化（TASK-06）
- M: 状态机双轨（TASK-05）
- D/F: issue/upload 无 evidence（后续）
- O: DK 离线双路径审计债（后续）

## known non-blocking debt（记录不改）
- A: 成功路径 audit/evidence 债
- L: verify-integrity OnChainChecked 链视图注入
- /digital-key/status 错误真值（TASK-10）
- audit_reconstruction_bundle 无生产写入方
- chain_anchors/evidence_anchors 双账本
- /governance/trusted-nodes 语义（gateways 表，非链上验证者）
- TestRM1RealE2E RM-K1 占位 fixture（真实密码学由 E1 证明）
