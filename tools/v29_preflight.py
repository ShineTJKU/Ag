# -*- coding: utf-8 -*-
"""AegisTrust V2.9.1 改造 preflight 检查（防止治理/审批/文件类阻塞）
铺新卡前、或巡检发现异常时运行；任何 FAIL 项必须先修复再铺卡/放行。
运行：python tools/v29_preflight.py
"""
import os
import subprocess
import sys

HERMES_HOME = r"C:\Users\29170\AppData\Local\Hermes Agent CN Desktop\data\hermes-home"
EXE = r"C:\Users\29170\AppData\Local\Hermes Agent CN Desktop\data\versions\0.19.0-cn.7\hermes-agent-cn-runtime-win32-x64.exe"
AEGIS = r"C:\Users\29170\Desktop\AegisDrive"

def _task_ok():
    try:
        r = subprocess.run(["schtasks", "/Query", "/TN", "HermesGatewayWatchdog"],
                           capture_output=True, text=True, timeout=15)
        return r.returncode == 0 and "Ready" in r.stdout
    except Exception:
        return False


def _gateway_ok():
    env = dict(os.environ)
    env["HERMES_HOME"] = HERMES_HOME
    try:
        r = subprocess.run([EXE, "gateway", "status"], capture_output=True, text=True,
                           timeout=20, encoding="utf-8", errors="replace", env=env)
        return "running" in ((r.stdout or "") + (r.stderr or ""))
    except Exception:
        return False


def _skills_synced():
    roles = ["auditor", "backend-dev", "chain-dev", "docwriter", "integrator", "supervisor"]
    for r in roles:
        base = os.path.join(HERMES_HOME, "profiles", r, "skills", "software-development", "aegistrust-v29-remodel")
        if not (os.path.isfile(os.path.join(base, "SKILL.md"))
                and os.path.isfile(os.path.join(base, "references", "blocker-resolution.md"))):
            return False
    return True


def main():
    results = [
        ("evidence 根目录", os.path.isdir(os.path.join(AEGIS, "evidence", "v29"))),
        ("预批准文件（正确路径）", os.path.isfile(os.path.join(AEGIS, "evidence", "v29", "governance-preapprovals.md"))),
        ("预批准不在错误位置", not os.path.isfile(r"C:\Users\29170\Desktop\preview_extracted\evidence\v29\governance-preapprovals.md")),
        ("拆包规划", os.path.isfile(os.path.join(AEGIS, "docs", "project-history", "2026-08-07_v29_workbreakdown_plan.md"))),
        ("SOP 主技能", os.path.isfile(os.path.join(HERMES_HOME, "skills", "software-development", "aegistrust-v29-remodel", "SKILL.md"))),
        ("SOP references/workflow-specs", os.path.isfile(os.path.join(HERMES_HOME, "skills", "software-development", "aegistrust-v29-remodel", "references", "workflow-specs.md"))),
        ("SOP references/blocker-resolution", os.path.isfile(os.path.join(HERMES_HOME, "skills", "software-development", "aegistrust-v29-remodel", "references", "blocker-resolution.md"))),
        ("看板 db", os.path.isfile(os.path.join(HERMES_HOME, "kanban", "boards", "aegistrust-v29", "kanban.db"))),
        ("看门狗计划任务", _task_ok()),
        ("gateway 运行中", _gateway_ok()),
        ("SOP 同步 6 profiles（含 blocker-resolution）", _skills_synced()),
    ]
    print("=" * 60)
    print("AegisTrust V2.9.1 preflight 检查")
    print("=" * 60)
    failed = 0
    for name, ok in results:
        mark = "PASS" if ok else "FAIL"
        if not ok:
            failed += 1
        print(f"  [{mark}] {name}")
    print("=" * 60)
    if failed:
        print(f"FAILED: {failed} 项未通过——先修复再铺卡/放行（教训：文件错位置致链条停 6h）")
        return 1
    print("ALL PASS —— 可安全铺卡/放行")
    return 0


if __name__ == "__main__":
    sys.exit(main())
