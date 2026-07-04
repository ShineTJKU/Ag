# AegisDrive Docker 打包指南

## 镜像

```bash
bash scripts/build-images.sh
bash scripts/save-images.sh
```

PowerShell:

```powershell
.\scripts\build-images.ps1
.\scripts\save-images.ps1
```

## 加载

```bash
bash scripts/load-images.sh
```

## 边界

镜像构建依赖本地 Docker、Go、C++/CMake、Node 与 Python 依赖。当前生成器只创建脚本与部署包，不在无 Docker 环境中冒充镜像已构建。
