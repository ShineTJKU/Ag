import pymysql
conn = pymysql.connect(host='127.0.0.1', port=3307, user='aegisdrive_app', password='aegisdrive_local_dev_password', database='aegisdrive')
cur = conn.cursor()

cur.execute('SELECT id, action, result, actor_id, reason, created_at FROM operator_audit_logs LIMIT 5')
print('=== operator_audit_logs rows ===')
for r in cur.fetchall():
    print(r)

cur.execute("SHOW COLUMNS FROM operator_audit_logs WHERE Field = 'result'")
print('\n=== result column ===')
for r in cur.fetchall():
    print(r)

cur.execute("SHOW COLUMNS FROM operator_audit_logs WHERE Field = 'reason'")
print('\n=== reason column ===')
for r in cur.fetchall():
    print(r)

cur.execute('SELECT release_id, status FROM firmware_releases')
print('\n=== firmware_releases status ===')
for r in cur.fetchall():
    print(r)

conn.close()
