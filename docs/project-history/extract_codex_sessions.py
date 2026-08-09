#!/usr/bin/env python3
"""Extract per-session summaries from Codex rollout JSONL files (streaming, read-only)."""
import json
import os
import sys
from collections import Counter

BASE = r"C:\Users\29170\.codex"
DIRS = [os.path.join(BASE, "sessions"), os.path.join(BASE, "archived_sessions")]
OUT = os.path.join(os.environ.get("TEMP", "/tmp"), "codex_sessions_summary.json")

INDEX = {}
idx_path = os.path.join(BASE, "session_index.jsonl")
if os.path.exists(idx_path):
    with open(idx_path, "r", encoding="utf-8") as f:
        for line in f:
            line = line.strip()
            if not line:
                continue
            try:
                j = json.loads(line)
                INDEX[j["id"]] = j.get("thread_name", "")
            except Exception:
                pass

def trunc(s, n=220):
    s = (s or "").replace("\r", " ").replace("\n", " ").strip()
    return s if len(s) <= n else s[:n] + "…"

def extract_text(content):
    """Extract plain text from a message content list (may contain input_text/output_text/refusal)."""
    if isinstance(content, str):
        return content
    parts = []
    if isinstance(content, list):
        for c in content:
            if isinstance(c, dict):
                t = c.get("type")
                if t in ("input_text", "output_text", "text"):
                    parts.append(c.get("text", ""))
                elif t == "refusal":
                    parts.append("[refusal]")
                elif t == "input_image":
                    parts.append("[image]")
                elif t == "input_file":
                    parts.append(f"[file:{c.get('file', {}).get('name', '?')}]")
    return " ".join(p for p in parts if p)

sessions = []
for d in DIRS:
    if not os.path.isdir(d):
        continue
    for root, _dirs, files in os.walk(d):
        for fn in files:
            if not fn.endswith(".jsonl"):
                continue
            path = os.path.join(root, fn)
            try:
                size = os.path.getsize(path)
            except OSError:
                continue
            meta = {}
            user_msgs = []
            tool_calls = Counter()
            msg_count = 0
            try:
                with open(path, "r", encoding="utf-8", errors="replace") as f:
                    for line in f:
                        line = line.strip()
                        if not line:
                            continue
                        try:
                            rec = json.loads(line)
                        except Exception:
                            continue
                        rtype = rec.get("type")
                        payload = rec.get("payload") or {}
                        msg_count += 1
                        if rtype == "session_meta":
                            meta = {
                                "cwd": payload.get("cwd", ""),
                                "originator": payload.get("originator", ""),
                                "cli_version": payload.get("cli_version", ""),
                                "source": payload.get("source", ""),
                                "model_provider": payload.get("model_provider", ""),
                                "ts": rec.get("timestamp", ""),
                            }
                        elif rtype == "response_item":
                            ptype = payload.get("type")
                            if ptype == "message":
                                role = payload.get("role", "")
                                if role == "user":
                                    user_msgs.append(extract_text(payload.get("content")))
                            elif ptype == "function_call":
                                name = payload.get("name", "")
                                if name:
                                    tool_calls[name] += 1
                            elif ptype in ("function_call_output", "custom_tool_call"):
                                pass
            except Exception as e:
                tool_calls["__read_error__"] += 1
            sid = fn.replace("rollout-", "").replace(".jsonl", "").split("-")
            # session id is the last uuid-ish part
            sid_uuid = ""
            for part in fn.replace("rollout-", "").replace(".jsonl", "").split("-"):
                if len(part) >= 32 and "-" not in part:
                    sid_uuid = part
                    break
            title = INDEX.get(sid_uuid, "") or (user_msgs[0] if user_msgs else "")
            sessions.append({
                "file": fn,
                "path": path,
                "size_bytes": size,
                "session_id": sid_uuid,
                "title": trunc(title, 120),
                "cwd": meta.get("cwd", ""),
                "ts": meta.get("ts", ""),
                "originator": meta.get("originator", ""),
                "source": meta.get("source", ""),
                "msg_count": msg_count,
                "user_msg_count": len(user_msgs),
                "first_user_msg": trunc(user_msgs[0]) if user_msgs else "",
                "last_user_msg": trunc(user_msgs[-1]) if user_msgs else "",
                "tools": dict(tool_calls.most_common(12)),
            })

sessions.sort(key=lambda s: s["ts"])
with open(OUT, "w", encoding="utf-8") as f:
    json.dump(sessions, f, ensure_ascii=False, indent=1)
print(f"TOTAL_SESSIONS={len(sessions)}")
print(f"TOTAL_BYTES={sum(s['size_bytes'] for s in sessions)}")
print(f"OUT={OUT}")
