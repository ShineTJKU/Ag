@echo off
chcp 65001 >nul
setlocal
cd /d "%~dp0"

echo [INFO] Current directory: %CD%
echo [INFO] Running AegisDrive source-only exporter v3...

powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0Export-AegisDrive-SourceOnly-v3.ps1"

echo.
echo [INFO] Done.
pause
