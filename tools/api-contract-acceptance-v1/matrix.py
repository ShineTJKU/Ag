# -*- coding: utf-8 -*-
# Generic contract matrix runner: auth/authz/method/unknown/token cases for EVERY production route.
import json, time, os, re
import config
from client import ApiClient
import fixtures

def subst(path, val="ACC1-PLACEHOLDER"):
    return re.sub(r"\{[^}]+\}", val, path)

def rec(results, api_id, method, path, case, expected, st, p, ok, reason=""):
    results.append({"api_id": api_id, "method": method, "path": path, "case": case,
                    "expected": expected, "actual": {"status": st, "code": (p or {}).get("code") or (p or {}).get("raw", "")[:80]},
                    "result": "PASS" if ok else "FAIL", "reason": reason,
                    "round": config.ROUND, "ts": time.strftime("%Y-%m-%dT%H:%M:%S")})

def main():
    inv = json.load(open(config.INVENTORY_PATH, encoding="utf-8"))["routes"]
    admin = fixtures.get_admin()
    noperm = fixtures.get_noperm_user()
    results = []

    def body_for(m):
        return {} if m in ("POST", "PUT", "PATCH") else None

    # per-path registered methods (cloud-api only)
    reg = {}
    for r in inv:
        if r["service"] == "cloud-api-go":
            reg.setdefault(r["path"], set()).add(r["method"])

    st, p = admin.get("/api/v1/definitely-not-a-route")
    rec(results, "SVC", "GET", "/api/v1/definitely-not-a-route", "UNKNOWN_PATH", {"status": 404}, st, p, st == 404)

    for r in inv:
        if r["service"] != "cloud-api-go":
            continue
        path = subst(r["path"])
        method = r["method"]
        auth = r["auth"]
        perm = r.get("permission") or ""
        body = body_for(method)
        methods = reg.get(r["path"], set())

        # WRONG METHOD: if the wrong method is itself registered on the same path,
        # it dispatches to the other handler (contract property — both methods exist).
        wrong = {"GET": "POST", "POST": "GET", "PUT": "GET", "PATCH": "POST", "DELETE": "GET"}[method]
        st, p = admin.request(wrong, path, body=body_for(wrong))
        if wrong in methods:
            ok = (st != 500)
            exp = {"status": "any-non-500 (alternate method registered: " + wrong + ")"}
        else:
            # 405 preferred; 404 allowed when router falls back to a {param} route
            ok = st in (404, 405)
            exp = {"status": "404|405"}
        rec(results, r["api_id"], r["method"], r["path"], "METHOD_WRONG", exp, st, p, ok, f"sent {wrong} (registered={sorted(methods)})")

        # AUTH NO TOKEN
        anon = ApiClient(config.BASE)
        st, p = anon.request(method, path, body=body)
        if auth in ("JWT", "GATEWAY_SIGNATURE"):
            ok = (st == 401)
            exp = {"status": 401}
        else:
            ok = (st != 401)
            exp = {"status": "non-401 (public/self-auth)"}
        rec(results, r["api_id"], r["method"], r["path"], "AUTH_NO_TOKEN", exp, st, p, ok)

        if auth == "JWT":
            c = ApiClient(config.BASE); c.token = "garbage.token.value"
            st, p = c.request(method, path, body=body)
            rec(results, r["api_id"], r["method"], r["path"], "TOKEN_MALFORMED", {"status": 401}, st, p, st == 401)
            c = ApiClient(config.BASE); c.token = fixtures.make_expired_token()
            st, p = c.request(method, path, body=body)
            rec(results, r["api_id"], r["method"], r["path"], "TOKEN_EXPIRED", {"status": 401}, st, p, st == 401)
            c = ApiClient(config.BASE); c.token = fixtures.make_forged_token()
            st, p = c.request(method, path, body=body)
            rec(results, r["api_id"], r["method"], r["path"], "TOKEN_FORGED", {"status": 401}, st, p, st == 401)
            # Fresh login per route: logout (which now really revokes the token,
            # F-010 fix) must not invalidate the shared noperm token for the rest
            # of the matrix run.
            noperm_fresh = ApiClient(config.BASE)
            try:
                noperm_fresh.login("acc_noperm", "Passw0rd!2026")
            except Exception:
                noperm_fresh = noperm
            st, p = noperm_fresh.request(method, path, body=body)
            if perm:
                ok = (st == 403)
                exp = {"status": 403}
            else:
                ok = (st != 403)
                exp = {"status": "non-403 (JWT-only route)"}
            rec(results, r["api_id"], r["method"], r["path"], "AUTHZ_NO_PRIV", exp, st, p, ok, f"perm={perm}")

    summary = {"round": config.ROUND, "total_cases": len(results), "pass": 0, "fail": 0, "by_case": {}, "failures": []}
    for x in results:
        summary["pass" if x["result"] == "PASS" else "fail"] += 1
        summary["by_case"][x["case"]] = summary["by_case"].get(x["case"], 0) + 1
        if x["result"] == "FAIL":
            summary["failures"].append({"api_id": x["api_id"], "path": x["path"], "case": x["case"],
                                        "expected": x["expected"], "actual": x["actual"], "reason": x["reason"]})

    outdir = config.EVIDENCE_ROOT + "\\test_matrix\\round" + str(config.ROUND)
    os.makedirs(outdir, exist_ok=True)
    with open(outdir + "\\matrix_results.jsonl", "w", encoding="utf-8") as f:
        for x in results:
            f.write(json.dumps(x, ensure_ascii=False) + "\n")
    with open(outdir + "\\matrix_summary.json", "w", encoding="utf-8") as f:
        json.dump(summary, f, ensure_ascii=False, indent=2)
    print(json.dumps(summary, ensure_ascii=False, indent=2))

if __name__ == "__main__":
    main()
