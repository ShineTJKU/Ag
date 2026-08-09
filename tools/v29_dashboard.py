# -*- coding: utf-8 -*-
"""AegisTrust V2.9.1 改造 — HTML 实时看板生成器
每 5 秒重新生成 dashboard/index.html，浏览器打开自动刷新。
数据源：kanban.db + 进程列表 + evidence 目录 + cron 状态 + gateway 状态。
运行：python tools/v29_dashboard.py（常驻）
"""
import json
import os
import re
import sqlite3
import subprocess
import time

HERMES_HOME = r"C:\Users\29170\AppData\Local\Hermes Agent CN Desktop\data\hermes-home"
DB = os.path.join(HERMES_HOME, "kanban", "boards", "aegistrust-v29", "kanban.db")
EXE = r"C:\Users\29170\AppData\Local\Hermes Agent CN Desktop\data\versions\0.19.0-cn.7\hermes-agent-cn-runtime-win32-x64.exe"
EVIDENCE = r"C:\Users\29170\Desktop\AegisDrive\evidence\v29"
OUT = r"C:\Users\29170\Desktop\AegisDrive\evidence\v29\dashboard\index.html"

STATUS_ZH = {"done": "✓ 完成", "running": "▶ 运行中", "ready": "⏳ 待派发", "todo": "◻ 待依赖",
             "blocked": "⛔ 阻塞", "triage": "⚠ 复核", "cancelled": "✕ 取消"}
ROLE_ZH = {"auditor": "审计", "backend-dev": "后端开发", "chain-dev": "链开发",
           "integrator": "集成", "docwriter": "文档", "supervisor": "监督"}


def cli(args, timeout=25):
    env = dict(os.environ)
    env["HERMES_HOME"] = HERMES_HOME
    try:
        r = subprocess.run([EXE] + args, capture_output=True, text=True, timeout=timeout,
                           encoding="utf-8", errors="replace", env=env)
        return (r.stdout or "") + (r.stderr or "")
    except Exception:
        return ""


def board_rows():
    rows = []
    try:
        c = sqlite3.connect(DB)
        tasks = c.execute(
            "SELECT id, title, status, assignee FROM tasks ORDER BY rowid").fetchall()
        links = c.execute("SELECT parent_id, child_id FROM task_links").fetchall()
        c.close()
        for tid, title, st, assignee in tasks:
            parents = [p for p, ch in links if ch == tid]
            rows.append({"id": tid, "title": title, "status": st,
                         "assignee": assignee, "parents": parents})
    except Exception as e:
        rows.append({"id": "?", "title": f"db error: {e}", "status": "blocked", "assignee": "", "parents": []})
    return rows


def worker_procs():
    out = []
    try:
        r = subprocess.run(["powershell", "-NoProfile", "-Command",
                            "Get-CimInstance Win32_Process -Filter \"Name LIKE '%hermes-agent-cn-runtime%'\" | Select-Object ProcessId,CreationDate,CommandLine | ConvertTo-Json -Compress"],
                           capture_output=True, text=True, timeout=25, encoding="utf-8", errors="replace")
        txt = r.stdout.strip()
        if not txt:
            return out
        data = json.loads(txt)
        items = data if isinstance(data, list) else [data]
        for it in items:
            cmd = it.get("CommandLine", "") or ""
            pid = it.get("ProcessId")
            m = re.search(r"-p (\S+)", cmd)
            prof = m.group(1) if m else "?"
            m2 = re.search(r"kanban[_-]?(\w+)|TASK[_-]?(\w+)|t_[0-9a-f]+", cmd)
            task = m2.group(0) if m2 else ""
            out.append({"pid": pid, "profile": prof, "task": task[:40]})
    except Exception:
        pass
    return out


def evidence_tail():
    out = []
    try:
        for root, dirs, files in os.walk(EVIDENCE):
            for f in files:
                if f in ("final-report.md", "gate-approval.md", "gap-matrix.md", "audit-report.md"):
                    p = os.path.join(root, f)
                    mtime = os.path.getmtime(p)
                    rel = os.path.relpath(p, EVIDENCE)
                    out.append({"path": rel, "mtime": mtime, "size": os.path.getsize(p)})
    except Exception:
        pass
    out.sort(key=lambda x: x["mtime"], reverse=True)
    return out[:12]


def gateway_status():
    txt = cli(["gateway", "status"], timeout=20)
    if "running" in txt.lower():
        return "🟢 运行中"
    return "🔴 已停止"


def cron_status():
    txt = cli(["cron", "list"], timeout=25)
    jobs = []
    name = None
    for line in txt.splitlines():
        s = line.strip()
        if s.startswith("Name:"):
            name = s.split(":", 1)[1].strip()
        elif s.startswith("Schedule:") and name:
            jobs.append({"name": name, "schedule": s.split(":", 1)[1].strip()})
    return jobs


def render(rows, workers, evd, gws, crons):
    now = time.strftime("%Y-%m-%d %H:%M:%S")
    order = {"done": 0, "running": 1, "ready": 2, "blocked": 3, "triage": 4, "todo": 5, "cancelled": 6}
    rows.sort(key=lambda r: (order.get(r["status"], 9), r["id"]))
    trs = []
    for r in rows:
        zh = STATUS_ZH.get(r["status"], r["status"])
        color = {"done": "#1a7f37", "running": "#1f6feb", "ready": "#9a6700",
                 "todo": "#57606a", "blocked": "#cf222e", "triage": "#bf8700"}.get(r["status"], "#57606a")
        role = ROLE_ZH.get(r["assignee"], r["assignee"])
        trs.append(
            f"<tr><td class='id'>{r['id']}</td><td class='title'>{r['title']}</td>"
            f"<td><span class='badge' style='background:{color}'>{zh}</span></td>"
            f"<td>{role}</td><td class='parents'>{','.join(r['parents'])}</td></tr>")
    wtrs = "".join(
        f"<tr><td>{w['pid']}</td><td>{w['profile']}</td><td>{w['task']}</td></tr>" for w in workers) or "<tr><td colspan=3>无 worker</td></tr>"
    evds = "".join(
        f"<tr><td>{e['path']}</td><td>{time.strftime('%m-%d %H:%M', time.localtime(e['mtime']))}</td><td>{e['size']}b</td></tr>" for e in evd) or "<tr><td colspan=3>暂无</td></tr>"
    crs = "".join(f"<tr><td>{j['name']}</td><td>{j['schedule']}</td></tr>" for j in crons) or "<tr><td colspan=2>无</td></tr>"
    stats = {}
    for r in rows:
        stats[r["status"]] = stats.get(r["status"], 0) + 1
    stat_cells = "".join(f"<span class='stat'>{STATUS_ZH.get(k,k)}: {v}</span>" for k, v in sorted(stats.items()))
    html = f"""<!DOCTYPE html><html lang="zh"><head><meta charset="utf-8">
<meta http-equiv="refresh" content="5">
<title>AegisTrust V2.9.1 改造看板</title>
<style>
body{{font-family:'Segoe UI',Microsoft YaHei,sans-serif;background:#0d1117;color:#e6edf3;margin:0;padding:16px}}
h1{{font-size:20px}} .meta{{color:#8b949e;font-size:13px;margin-bottom:8px}}
.grid{{display:grid;grid-template-columns:repeat(auto-fit,minmax(320px,1fr));gap:12px}}
.card{{background:#161b22;border:1px solid #30363d;border-radius:8px;padding:12px;margin-bottom:12px}}
.card h2{{font-size:15px;margin:0 0 8px;color:#58a6ff}}
table{{width:100%;border-collapse:collapse;font-size:13px}}
th,td{{text-align:left;padding:4px 6px;border-bottom:1px solid #21262d}}
.id{{color:#8b949e;font-size:12px}} .title{{font-weight:600}}
.parents{{color:#57606a;font-size:11px}}
.badge{{color:#fff;padding:1px 8px;border-radius:10px;font-size:12px}}
.stat{{display:inline-block;background:#21262d;border-radius:10px;padding:2px 10px;margin:2px 4px;font-size:12px}}
.running{{color:#3fb950}} .down{{color:#f85149}}
</style></head><body>
<h1>🚗 AegisTrust V2.9.1 闭环改造 — 实时看板</h1>
<div class="meta">刷新时间 {now}（每 5 秒自动刷新）| Gateway: {gws} | 当前板: aegistrust-v29</div>
<div>{stat_cells}</div>
<div class="grid">
<div class="card"><h2>📋 任务板</h2><table><tr><th>ID</th><th>任务</th><th>状态</th><th>角色</th><th>依赖</th></tr>{''.join(trs)}</table></div>
<div class="card"><h2>🤖 Worker 进程</h2><table><tr><th>PID</th><th>Profile</th><th>任务</th></tr>{wtrs}</table></div>
<div class="card"><h2>📁 最新 Evidence</h2><table><tr><th>文件</th><th>时间</th><th>大小</th></tr>{evds}</table></div>
<div class="card"><h2>⏰ Cron 任务</h2><table><tr><th>名称</th><th>调度</th></tr>{crs}</table></div>
</div>
</body></html>"""
    os.makedirs(os.path.dirname(OUT), exist_ok=True)
    with open(OUT, "w", encoding="utf-8") as f:
        f.write(html)
    return len(rows)


if __name__ == "__main__":
    print("v29 dashboard generator started:", OUT)
    while True:
        try:
            n = render(board_rows(), worker_procs(), evidence_tail(), gateway_status(), cron_status())
            print(f"{time.strftime('%H:%M:%S')} rendered {n} tasks -> {OUT}")
        except Exception as e:
            print(f"render error: {e}")
        time.sleep(5)
