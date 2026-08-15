# -*- coding: utf-8 -*-
import config
from client import ApiClient, make_jwt, ApiError
import pymysql, time, json

ADMIN = None
NOPERM = None  # user with zero permissions
JWT_SECRET = "aegisdrive-api-accept-v1-jwt-secret-20260816-9f2c"

def dbconn():
    return pymysql.connect(host=config.DB_HOST, port=config.DB_PORT, user=config.DB_USER,
                           password=config.DB_PASS, database=config.DB_NAME, charset="utf8mb4",
                           autocommit=True, connect_timeout=10)

def query(sql, args=None):
    conn = dbconn()
    try:
        with conn.cursor() as cur:
            cur.execute(sql, args)
            cols = [d[0] for d in cur.description] if cur.description else []
            rows = cur.fetchall()
            return cols, rows
    finally:
        conn.close()

def execute(sql, args=None):
    conn = dbconn()
    try:
        with conn.cursor() as cur:
            cur.execute(sql, args)
            affected = cur.rowcount
        conn.commit()
        return affected
    finally:
        conn.close()

def ensure_user(client, username, password="Passw0rd!2026", roles=()):
    # create via API (admin); then assign roles directly in DB
    st, p = client.request("POST", "/api/v1/auth/users", {"username": username, "password": password})
    # 500 with Duplicate entry => user already exists from an earlier run (idempotent re-create)
    if st not in (200, 409, 400) and "Duplicate entry" not in str(p):
        raise RuntimeError(f"create user {username}: HTTP {st} {p}")
    # find user id
    _, rows = query("SELECT id FROM users WHERE username=%s", (username,))
    if not rows:
        raise RuntimeError(f"user {username} not found after create")
    uid = rows[0][0]
    for role in roles:
        _, rrows = query("SELECT id FROM roles WHERE role_code=%s", (role,))
        if rrows:
            execute("INSERT IGNORE INTO user_roles (user_id, role_id) VALUES (%s,%s)", (uid, rrows[0][0]))
    # login to get token with current permissions
    c = ApiClient(config.BASE)
    try:
        tok = c.login(username, password)
        return c, tok
    except ApiError as e:
        raise RuntimeError(f"login {username}: {e}")

def get_admin():
    global ADMIN
    if ADMIN is None:
        ADMIN = ApiClient(config.BASE)
        ADMIN.login(config.ADMIN_USER, config.ADMIN_PASS)
    return ADMIN

def get_noperm_user():
    global NOPERM
    if NOPERM is None:
        admin = get_admin()
        NOPERM, _ = ensure_user(admin, "acc_noperm")
    return NOPERM

def make_expired_token():
    import time
    return make_jwt(JWT_SECRET, {"exp": int(time.time()) - 3600, "sub": "1", "user_id": 1, "username": "admin", "permissions": []})

def make_forged_token():
    # signed with a WRONG secret
    return make_jwt("wrong-secret-wrong-secret-wrong", {"exp": int(time.time()) + 3600, "sub": "1", "user_id": 1, "username": "admin", "permissions": []})

def run_sql_file(sql):
    execute(sql)

def truncate_fixtures():
    # Clean fixture-scoped rows created by previous runs of THIS acceptance run (ACC1- prefix).
    for t in ["vehicles", "vehicle_gateway_bindings", "gateway_profiles", "evidence_events",
              "evidence_batches", "ota_campaigns", "ota_releases", "digital_key_authorizations",
              "digital_key_ops_requests", "digital_key_ops_grants", "v2x_candidates", "trust_events",
              "governance_entities", "governance_authorizations", "governance_revocations"]:
        try:
            execute(f"DELETE FROM {t} WHERE (vehicle_id LIKE 'ACC1-%' OR gateway_id LIKE 'ACC1-%' OR evidence_id LIKE 'ACC1-%' OR campaign_id LIKE 'ACC1-%' OR release_id LIKE 'ACC1-%' OR key_id LIKE 'ACC1-%' OR request_id LIKE 'ACC1-%' OR grant_id LIKE 'ACC1-%' OR candidate_id LIKE 'ACC1-%' OR entity_id LIKE 'ACC1-%' OR subject_id LIKE 'ACC1-%' OR operation_id LIKE 'ACC1-%' OR id LIKE 'ACC1-%')")
        except Exception:
            pass
