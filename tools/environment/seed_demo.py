#!/usr/bin/env python3
# -*- coding: utf-8 -*-
"""AegisTrust V2.9.2 / ISE-R demo-dev 环境 seed loader.

Part of DEMO-ENV-RESET (trustbase_plan.md step 4). Reads the fixed
seed/demo/*.json structure and drives the PRODUCTION HTTP API to establish the
minimal reproducible demo baseline. It NEVER writes directly to DB / Redis and
NEVER fabricates OTA/digital-key/V2X results — those scenario artefacts must be
created by the canonical production-path e2e tools (D8 criteria), not by seed.

Seed applies:
  * admin (existing; migration up22, AEGIS_BOOTSTRAP_ADMIN_PASSWORD)
  * vehicles.json -> POST /api/v1/vehicles/register (idempotent)

Demo gateway / digital-key / OTA / V2X descriptors in seed/demo/*.json are
declared as e2e-driven scenario inputs, NOT auto-created here (no fake closed
loop). Running them is the job of tools/e2e_*.py after DEMO_READY.

Usage:
  python tools/environment/seed_demo.py [--base http://127.0.0.1:8000]
"""
import json, os, sys, glob, argparse, urllib.request, urllib.error

PASS = 0
FAIL = 0
RESULTS = []

def req(method, url, payload=None, token=None, timeout=40):
    data = None
    h = {"Content-Type": "application/json"}
    if payload is not None:
        data = json.dumps(payload).encode()
    if token:
        h["Authorization"] = "Bearer " + token
    r = urllib.request.Request(url, data=data, headers=h, method=method)
    try:
        with urllib.request.urlopen(r, timeout=timeout) as x:
            body = x.read().decode()
            try:
                return x.status, json.loads(body)
            except Exception:
                return x.status, {"text": body[:400]}
    except urllib.error.HTTPError as e:
        body = e.read().decode()
        try:
            return e.code, json.loads(body)
        except Exception:
            return e.code, {"text": body[:400]}
    except Exception as e:
        return None, {"error": str(e)}

def check(name, ok, detail=""):
    global PASS, FAIL
    if ok:
        PASS += 1
        RESULTS.append(("PASS", name, detail))
    else:
        FAIL += 1
        RESULTS.append(("FAIL", name, detail))

def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--base", default=os.environ.get("SEED_BASE", "http://127.0.0.1:8000"))
    ap.add_argument("--seed-dir", default=os.path.join(os.path.dirname(__file__), "..", "..", "seed", "demo"))
    args = ap.parse_args()
    BASE = args.base.rstrip("/")
    seed_dir = os.path.abspath(args.seed_dir)

    seed_files = sorted(glob.glob(os.path.join(seed_dir, "*.json")))
    if not seed_files:
        check("seed files present", False, f"no *.json in {seed_dir}")
        return _summary()

    check("seed/demo fixed structure (6 files)",
          len(seed_files) == 6 and all(
              os.path.basename(f) in ("identities.json","vehicles.json","gateways.json",
                                      "ota.json","digital-key.json","v2x.json")
              for f in seed_files), f"{len(seed_files)} files: {[os.path.basename(f) for f in seed_files]}")

    data = {}
    for f in seed_files:
        name = os.path.splitext(os.path.basename(f))[0]
        with open(f, "r", encoding="utf-8") as fh:
            data[name] = json.load(fh)
        check(f"seed/{os.path.basename(f)} parses", True)

    # --- admin login -------------------------------------------------------
    adm = data["identities"]["admin"]
    user = adm["username"]
    pwd = os.environ.get("AEGIS_BOOTSTRAP_ADMIN_PASSWORD", "AegisDrive@123456")
    st, lg = req("POST", BASE + "/api/v1/auth/login", {"username": user, "password": pwd})
    token = ""
    payload = lg.get("data", lg)
    token = (payload.get("access_token") or payload.get("token") or "") if isinstance(payload, dict) else ""
    if st == 200 and token:
        check("admin login", True, f"HTTP {st}")
    else:
        check("admin login", False, f"HTTP {st}: {lg}")
        return _summary()

    # --- vehicles (idempotent) --------------------------------------------
    for v in data["vehicles"].get("vehicles", []):
        payload = {"vehicle_id": v["vin"], "vin": v.get("vin", v["vin"]), "model": v.get("model", "")}
        st, r = req("POST", BASE + "/api/v1/vehicles/register", payload, token=token)
        ok = st in (200, 201, 409)  # 409 = already exists (idempotent for repeat resets)
        check(f"register vehicle {v['vin']}", ok, f"HTTP {st}: {r}")

    # --- verify baseline via production read routes -----------------------
    st, fleet = req("GET", BASE + "/api/v1/fleet/vehicles", token=token)
    fdata = fleet.get("data", []) if isinstance(fleet, dict) else (fleet if isinstance(fleet, list) else [])
    vids = [x.get("vehicle_id") for x in fdata] if isinstance(fdata, list) else []
    demo_present = all(v["vin"] in vids for v in data["vehicles"].get("vehicles", []))
    check("fleet/vehicles returns registered demo vehicles", st == 200 and demo_present, f"HTTP {st}: {vids}")

    st, gws = req("GET", BASE + "/api/v1/fleet/gateways", token=token)
    check("fleet/gateways readable (baseline read)", st == 200, f"HTTP {st}")

    # --- domain scenario descriptors are e2e-driven (no fake closed loop) --
    check("gateway/dk/ota/v2x descriptors present (e2e-driven, not auto-seeded)",
          all(k in data for k in ("gateways","digital-key","ota","v2x")), "declared, run via tools/e2e_*.py")

    return _summary()

def _summary():
    print("=" * 64)
    for status, name, detail in RESULTS:
        print(f"  [{status}] {name}  {detail}")
    print("=" * 64)
    print(f"seed_demo RESULT: PASS={PASS} FAIL={FAIL}")
    return 0 if FAIL == 0 else 1

if __name__ == "__main__":
    sys.exit(main())
