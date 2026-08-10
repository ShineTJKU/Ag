# TASK-043 SystemUI 验收工具根因报告

Status: BLOCKED / TOOLING_ROOT_CAUSE

Date: 2026-08-10

## 结论

AAOS 运行时整改本身已生效：两个预装 SystemUI translucent overlay 在 user 0 为
ENABLED，SystemUI 进程正常，user 10 的默认 Home 仍为 AegisDrive，主显示只读截图中
上下黑栏已消失。

TASK-043 仍必须标记 BLOCKED，因为正式验收脚本在两个 remediation rounds 后仍未完整
运行到 PASS。失败属于工具分类，不是 SystemUI 资源不可覆盖或运行时功能失败。

## 复现与根因

### 初始运行

证据：`20260810T144213Z`

脚本把字符串数组作为位置参数传给 PowerShell function，`shell` 未被正确绑定。运行已经
关闭 overlay 并重启，但在记录 disabled 状态时中止。人工恢复了两个 overlay。

### Remediation round 1

证据：`20260810T144607Z`

部分调用改为命名数组，但 `am start --user 10 -a ... -c ...` 仍以裸参数传入；PowerShell
把 `-a/-c` 解释成 function 参数。异常处理成功恢复 overlay 为 ENABLED。

### Remediation round 2

证据：`20260810T144906Z`

所有 ADB 参数已改为显式数组。Windows PowerShell 5.1 在
`$ErrorActionPreference = Stop` 下把 ADB 写入 stderr 的非失败提示
`Warning: Activity not started, intent has been delivered...` 转换为
`NativeCommandError`，尽管 ADB 进程的业务语义是“目标 Home 已经在前台”。异常处理再次
恢复 overlay 为 ENABLED。

## 为什么不能继续在 TASK-043 修

任务包规定 `max_remediation_rounds = 2`。继续修改脚本并把下一次运行写成 TASK-043 PASS
会违反治理停止条件，也会掩盖前面三个失败运行。因此当前任务停止，不生成实现提交。

## 运行时只读核对

最后一次失败后的独立只读核对：

```text
sys.boot_completed = 1
current user = 10
com.android.systemui pid = 2232
statusbar translucent overlay = ENABLED
navbar translucent overlay = ENABLED
HOME = com.aegisdrive.cockpit/.MainActivity
```

截图：`evidence/current/TASK-043-AAOS-SYSTEMUI-TARGET-FREEZE/20260810T144906Z/final-readonly-verification.png`

## 修复建议

创建独立 remediation task，并只修改验收 harness：

1. 不以 stderr 是否有内容判断 ADB 失败，只以进程退出码判断。
2. 将 stdout/stderr 分开记录；把 `Warning: Activity not started...` 归类为非失败提示。
3. `am start` 前先解析/检查前台 Home；已在前台时不重复启动。
4. 先做无重启 smoke test，再完整跑 disabled → reboot → enabled → reboot。
5. 失败时始终恢复两个 overlay 为 ENABLED，并单独生成 ERROR metadata 与 manifest。

该修复不需要新 CR；它不改变产品、SystemUI 或验收条件，只修正验收工具实现。
