# C 盘空间审计（2026-08-11）

## 结论

刚才删除的游戏对应的空间已经释放，但回收站为空，因此不是“文件还在回收站占用”。
TASK-049 的两次只读快照显示：可用空间从 **35.37 GB** 增加到 **103.97 GB**，净变化约
**68.60 GB**。这与一款大型游戏被直接卸载/永久删除相符。

本次没有执行任何删除、清空回收站或 Docker prune。下面的数字来自 Windows 文件遍历和
VHDX 文件属性，目录可能包含稀疏文件，不能简单相加替代系统“已用空间”。

## 主要占用

| 位置 | 约占用 | 判断 |
|---|---:|---|
| `C:\Users\29170\AppData\Local\Docker\wsl\disk\docker_data.vhdx` | 97.23 GB | Docker Desktop WSL 数据盘，当前最大单文件；镜像、层和卷都在这里 |
| `C:\Users\29170\AppData\Local\Temp` | 34.03 GB | 大量历史临时目录；已发现 `wp8_head_check\head.tar` 2.74 GB，其余为许多构建/工具临时目录 |
| `C:\Program Files (x86)\Steam` | 56.99 GB | Steam 客户端及游戏库 |
| `C:\Program Files\Epic Games` | 27.78 GB | Epic 游戏目录 |
| `C:\Users\29170\AppData\Local\NVIDIA` | 20.69 GB | NVIDIA 缓存/安装残留候选 |
| `C:\Users\29170\AppData\Local\Programs` | 16.81 GB | 用户级开发工具与桌面应用 |
| `C:\Users\29170\AppData\Roaming` | 30.39 GB | SodaMusic、TRAE、Kingsoft、Tencent 等应用数据 |
| `C:\Users\29170\Desktop` | 39.89 GB | AegisDrive 10.05 GB、OpenVehicleBench 9.54 GB 及多个交付副本/归档 |
| `C:\hiberfil.sys` + `C:\pagefile.sys` | 38.55 GB | 系统休眠与分页文件，属于系统保留空间，不是垃圾文件 |

其他已确认的大目录还包括 `C:\Program Files\Tuanjie` 18.82 GB、`C:\Windows\WinSxS`
15.20 GB、`C:\Program Files\Microsoft Visual Studio` 11.45 GB、`C:\Program Files\Unity`
9.30 GB、`C:\ProgramData\Microsoft` 8.18 GB 和 `C:\Program Files\JetBrains` 5.92 GB。

Docker CLI 的只读统计进一步显示：103 个镜像占 84.36 GB（可回收约 3.785 GB），892
个构建缓存占 78.22 GB（可回收约 13.93 GB），45 个卷占 4.459 GB（可回收约 2.254 GB）。
这解释了为什么宿主机的 `docker_data.vhdx` 约 97.23 GB，并且构建活动会让 C 盘快速回涨。

## 为什么会“很快爆”

空间主要由几个会自动增长的容器叠加：Docker 的 VHDX 不会随着删除镜像立即缩回宿主机，
临时目录会保留构建和下载中间产物，Steam/Epic 游戏库和 Windows 分页/休眠文件又是
独立的大块占用。此前 35 GB 的剩余空间只是触发了告警；删除游戏后释放约 68.6 GB，
因此当前恢复到约 104 GB 可用，并不代表 Docker、Temp 或游戏目录已经治理。

## 后续处置建议（仍未自动执行的项目）

1. 在 Docker Desktop 中确认无用镜像/卷后使用其内置清理和磁盘迁移功能；只读统计显示
   当前可回收量约 19.97 GB。不要直接删除 `docker_data.vhdx`。
2. 关闭正在运行的构建、IDE 和下载工具后，再按文件年龄审阅 `AppData\Local\Temp`，
   仅清理确认不再被占用的临时目录。
3. 将 Steam/Epic 游戏库、AOSP checkout 和后续 `out/` 构建目录迁移到非系统盘；
   AOSP 全量同步与编译不应在当前 C 盘启动。
4. `hiberfil.sys`、`pagefile.sys` 不在本次清理范围；如需调整必须单独评估系统稳定性。

## 已执行清理（2026-08-11）

按用户授权完成了两类清理：

- 删除 Steam `steamapps\common` 下 6 个明确游戏目录，共约 **52.85 GB**；Steam 客户端、
  `Steamworks Shared` 和 Epic 的 `UE_5.7` 开发引擎保留。
- 删除用户 Temp 下超过 7 天的 173 个顶层临时项，共约 **7.06 GB**；正在使用的项保留。
- 执行 `docker system prune -af`，回收 Docker 内部约 **78.41 GB** 的未使用容器、镜像和
  构建缓存；没有删除卷，17 个运行中容器仍在。由于 Docker 使用动态 WSL VHDX，Windows
  文件层的 `docker_data.vhdx` 仍约 97.23 GB，逻辑回收量不会立即等比例反映为 C 盘空闲量。

清理前 C 盘可用约 **110.07 GB**，游戏和 Temp 清理后约 **170.18 GB**，随后 Docker
清理期间运行环境产生少量波动，当前约 **169.73 GB**。未修改休眠文件、分页文件、工程
目录或 Docker 卷。

## AOSP 工作影响

当前 C 盘可用约 103.97 GB，较之前改善，但本机仍缺少 AOSP checkout、`repo` 和
Android 15 AAOS product 源码。因此 TASK-049 继续保持 `BLOCKED_PRECONDITION`；本轮只
完成 product/device/RRO 骨架和 dated preflight，未把 APK 安装结果冒充原生镜像验收。
