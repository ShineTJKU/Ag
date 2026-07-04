import pymysql
conn = pymysql.connect(host='127.0.0.1', port=3307, user='aegisdrive_app', password='aegisdrive_local_dev_password', database='aegisdrive')
cur = conn.cursor()

cur.execute("""
SELECT id, action, status, actor_id, actor_username, target_type, target_id, 
       reason, request_ip, request_method, request_path, created_at
FROM operator_audit_logs ORDER BY id
""")

issues = []
for r in cur.fetchall():
    row_id = r[0]
    actor_id = r[3]
    target_type = r[5]
    target_id = r[6]
    
    actor_type = type(actor_id).__name__
    if actor_id is not None and actor_type != 'int':
        issues.append(f'Row {row_id}: actor_id type={actor_type}')
    if target_type is None:
        issues.append(f'Row {row_id}: target_type is NULL')
    if target_id is None:
        issues.append(f'Row {row_id}: target_id is NULL')

if issues:
    for i in issues:
        print(i)
else:
    print('No scan issues found in audit rows.')
    
print(f'Total rows checked.')
conn.close()
