"""Check MySQL connectivity."""
import pymysql

creds = [
    ("root", ""),
    ("root", "root"),
    ("admin", "admin"),
    ("aegisdrive_app", "aegisdrive_local_dev_password"),
]

for user, pwd in creds:
    for port in [3306, 3307]:
        try:
            conn = pymysql.connect(host='127.0.0.1', port=port, user=user, password=pwd, connect_timeout=3)
            cur = conn.cursor()
            cur.execute("SHOW DATABASES")
            dbs = [r[0] for r in cur.fetchall()]
            print(f"SUCCESS: {user}:{pwd} on port {port} -> databases: {dbs}")
            conn.close()
        except Exception as e:
            print(f"FAIL: {user} on port {port} -> {type(e).__name__}: {e}")
