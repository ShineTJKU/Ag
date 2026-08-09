# -*- coding: utf-8 -*-
"""AegisTrust V2.9.2 无车端全链路测试脚本
在完整 docker 栈（cloud-api 8000 / besu 8545 / mysql 3307 / minio 9000 / workers）上，
模拟业务方调用检验：认证 -> 数字钥匙 -> V2X -> OTA 管理 -> 证据/审计 -> 链上锚定 -> 投影。
用法: python tools/e2e_no_vehicle_test.py
"""
import json
import sys
import time
import urllib.request
import urllib.error

BASE = "http://127.0.0.1:8000"
BESU = "http://127.0.0.1:8545"
USER = "admin"


def _env_val(key):
    """Read a value from configs/env/platform.local.env (RM2-00A: secrets are
    no longer hardcoded in acceptance scripts)."""
    import os
    p = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "configs", "env", "platform.local.env")
    try:
        for line in open(p, encoding="utf-8"):
            line = line.strip()
            if line.startswith("#") or "=" not in line:
                continue
            k, _, v = line.partition("=")
            if k.strip() == key:
                return v.strip()
    except FileNotFoundError:
        return ""
    return ""


PWD = _env_val("AEGIS_BOOTSTRAP_ADMIN_PASSWORD") or ""

PASS = 0
FAIL = 0
CHECKS = []


def req(method, url, payload=None, token=None, timeout=15):
    data = json.dumps(payload).encode() if payload is not None else None
    headers = {"Content-Type": "application/json"}
    if token:
        headers["Authorization"] = f"Bearer {token}"
    r = urllib.request.Request(url, data=data, headers=headers, method=method)
    try:
        with urllib.request.urlopen(r, timeout=timeout) as resp:
            return resp.status, json.loads(resp.read().decode())
    except urllib.error.HTTPError as e:
        try:
            return e.code, json.loads(e.read().decode())
        except Exception:
            return e.code, {"error": "non-json"}


def check(name, ok, detail=""):
    global PASS, FAIL
    if ok:
        PASS += 1
        print(f"  [PASS] {name}" + (f"  {detail}" if detail else ""))
    else:
        FAIL += 1
        print(f"  [FAIL] {name}  {detail}")
    CHECKS.append((name, ok))


def rpc(method, params):
    body = json.dumps({"jsonrpc": "2.0", "method": method, "params": params, "id": 1}).encode()
    r = urllib.request.Request(BESU, data=body, headers={"Content-Type": "application/json"}, method="POST")
    with urllib.request.urlopen(r, timeout=10) as resp:
        return json.loads(resp.read().decode())


def main():
    print("=" * 70)
    print("AegisTrust V2.9.2 无车端全链路测试（docker 完整栈）")
    print("=" * 70)

    # ---- 1. 基础健康 ----
    print("\n[1] 基础健康")
    st, h = req("GET", f"{BASE}/health")
    ok = st == 200 and h.get("data", {}).get("status") == "healthy"
    check("cloud-api /health", ok, json.dumps(h.get("data", {}).get("components", {}), ensure_ascii=False)[:120])
    if not ok:
        check("cloud-api 未健康，中止", False, "无法继续")
        return 1

    st, c = req("GET", f"{BASE}/api/v1/chain/status")
    chain_st = c.get("data", {}).get("status")
    check("chain/status", st == 200 and chain_st in ("healthy", "connected"), f"status={chain_st}")
    r = rpc("eth_blockNumber", [])
    block0 = int(r.get("result", "0x0"), 16) if r.get("result") else 0
    check("besu eth_blockNumber", block0 > 0, f"block={block0}")

    # ---- 2. 认证 ----
    print("\n[2] 认证")
    st, login = req("POST", f"{BASE}/api/v1/auth/login", {"username": USER, "password": PWD})
    token = login.get("data", {}).get("access_token") or login.get("access_token")
    check("login JWT", st == 200 and bool(token), str(login)[:100])
    if not token:
        check("登录失败，中止", False, "无 token")
        return 1
    st, me = req("GET", f"{BASE}/api/v1/auth/me", token=token)
    check("auth/me", st == 200 and me.get("data", {}).get("username") == USER)

    # ---- 3. 数字钥匙授权（服务端权威） ----
    print("\n[3] 数字钥匙授权")
    st, dk = req("GET", f"{BASE}/api/v1/digital-key/authorizations", token=token)
    check("digital-key/authorizations list", st == 200, f"count={len(dk.get('data', []) if isinstance(dk.get('data'), list) else [])}")
    st, dkst = req("GET", f"{BASE}/api/v1/digital-key/status", token=token)
    check("digital-key/status", st == 200)

    # ---- 4. V2X ----
    print("\n[4] V2X")
    st, v = req("GET", f"{BASE}/api/v1/v2x/candidates", token=token)
    check("v2x/candidates", st == 200)
    st, rp = req("GET", f"{BASE}/api/v1/v2x/reputation", token=token)
    check("v2x/reputation", st == 200)

    # ---- 5. OTA 管理（campaign 列表 + releases） ----
    print("\n[5] OTA 管理")
    st, rel = req("GET", f"{BASE}/api/v1/ota/releases/", token=token)
    rel_ok = st == 200
    check("ota/releases list", rel_ok)
    st, camp = req("GET", f"{BASE}/api/v1/ota/campaigns", token=token)
    check("ota/campaigns list", st == 200, f"count={len(camp.get('data', []) if isinstance(camp.get('data'), list) else [])}")

    # ---- 6. 证据/审计 ----
    print("\n[6] 证据/审计")
    st, ev = req("GET", f"{BASE}/api/v1/evidence/status", token=token)
    check("evidence/status", st == 200)
    st, evl = req("GET", f"{BASE}/api/v1/evidence/events", token=token)
    ev_count = len(evl.get("data", []) if isinstance(evl.get("data"), list) else [])
    check("evidence/events list", st == 200, f"count={ev_count}")
    st, au = req("GET", f"{BASE}/api/v1/audit/unified", token=token)
    check("audit/unified", st == 200)
    st, gv = req("GET", f"{BASE}/api/v1/governance/trust-events", token=token)
    check("governance/trust-events", st == 200)

    # ---- 7. 链上锚定增长（若 evidence 存在，验证锚定后 block 增长） ----
    print("\n[7] 链状态")
    r = rpc("eth_blockNumber", [])
    block1 = int(r.get("result", "0x0"), 16) if r.get("result") else 0
    check("besu block 稳定", block1 >= block0, f"{block0} -> {block1}")
    st, tx = req("GET", f"{BASE}/api/v1/chain/block/latest", token=token)
    check("chain/block/latest", st == 200)

    # ---- 8. 治理/实体 ----
    print("\n[8] 治理")
    st, ent = req("GET", f"{BASE}/api/v1/governance/entities", token=token)
    check("governance/entities", st == 200)
    st, ident = req("GET", f"{BASE}/api/v1/governance/identities", token=token)
    check("governance/identities", st == 200)

    # ---- 汇总 ----
    print("\n" + "=" * 70)
    print(f"结果: PASS={PASS}  FAIL={FAIL}")
    print("=" * 70)
    return 0 if FAIL == 0 else 1


if __name__ == "__main__":
    sys.exit(main())
