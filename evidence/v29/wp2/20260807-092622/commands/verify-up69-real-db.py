import pymysql
c = pymysql.connect(host="127.0.0.1", port=33308, user="aegis_rm2_test", password="rm2_test_pw_2026", database="aegisdrive_rm2_test")
cur = c.cursor()
tables = ["legitimacy_chain_events","legitimacy_subjects","legitimacy_profiles","unified_trust_profiles","trust_decision_snapshots","trust_restriction_sets","trust_recovery_cases"]
cur.execute("SELECT table_name FROM information_schema.tables WHERE table_schema=DATABASE()")
present = {r[0] for r in cur.fetchall()}
missing = [t for t in tables if t not in present]
print("up69 tables present:", all(t in present for t in tables))
if missing: print("MISSING:", missing)
for t in ["legitimacy_profiles","unified_trust_profiles","trust_decision_snapshots","trust_recovery_cases"]:
    cur.execute("SELECT COUNT(*) FROM information_schema.columns WHERE table_schema=DATABASE() AND table_name=%s AND column_name='chain_tx_hash'", (t,))
    n=cur.fetchone()[0]
    print(f"{t}.chain_tx_hash present:", n==1)
cur.execute("SELECT version FROM schema_migrations WHERE version=69")
print("schema_migrations version=69 recorded:", cur.fetchone())
c.close()