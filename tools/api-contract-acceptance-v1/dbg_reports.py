# -*- coding: utf-8 -*-
import sys, json
sys.path.insert(0, "tools/api-contract-acceptance-v1")
import config
from client import ApiClient
admin = ApiClient(config.BASE); admin.login(config.ADMIN_USER, config.ADMIN_PASS)
for path in ["/api/v1/reports/runs", "/api/v1/reports/latest", "/api/v1/reports/files/acc-report.txt"]:
    st, p = admin.get(path)
    print(path, "=>", st, json.dumps(p, ensure_ascii=False)[:200])
