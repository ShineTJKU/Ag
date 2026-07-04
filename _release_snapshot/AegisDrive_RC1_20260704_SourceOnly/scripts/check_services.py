"""Check services are running."""
import requests
import os

# Test Gateway
try:
    resp = requests.get('http://127.0.0.1:8200/', timeout=5)
    print(f'Gateway root: {resp.status_code}')
except Exception as e:
    print(f'Gateway error: {e}')

# Check POST to gateway
try:
    resp = requests.post('http://127.0.0.1:8200/api/v1/gateway/ota/install',
                         json={'test': True}, timeout=5)
    print(f'Gateway OTA POST: {resp.status_code}')
except Exception as e:
    print(f'Gateway POST error: {e}')

# Test Cloud API
resp = requests.post('http://127.0.0.1:8001/api/v1/auth/login',
                     json={'username': 'admin', 'password': 'AegisDrive@123456'},
                     timeout=10)
print(f'Cloud API auth: {resp.status_code}')

print(f'API_BASE env: {os.environ.get("AEGIS_CLOUD_API_URL", "not set")}')
