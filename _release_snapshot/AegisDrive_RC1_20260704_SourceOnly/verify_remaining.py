import requests, json, subprocess

BASE = 'http://127.0.0.1:8000'
print("=== Health Check ===")
r = requests.get(f'{BASE}/health')
print(f'Status: {r.status_code} {r.text[:100]}')

# Get VIN for the already-created gateway  
r = subprocess.run([
    'docker','exec','aegisdrive-test-mysql','mysql','-uroot','-proot','aegisdrive',
    '-N','-e','SELECT vehicle_id FROM gateways WHERE gateway_id="GW_VERIFY_ddd958a0"'
], capture_output=True, text=True)
vin = r.stdout.strip()
gateway_id = "GW_VERIFY_ddd958a0"
print(f'\nGateway {gateway_id} -> Vehicle {vin}')

# Gateway Profile
print('\n=== Gateway Profile ===')
r = requests.get(f'{BASE}/api/v1/gateways/{gateway_id}/profile')
d = r.json().get('data', r.json())
print(f'Status: {r.status_code}')
print(json.dumps(d, indent=2, ensure_ascii=False)[:800])

bind_status = d.get('binding_status', '')
auth_status = d.get('authorization_status', '')
key_id_status = d.get('key_identity_status', '')
print(f'\n  binding_status:      {bind_status}')
print(f'  authorization_status: {auth_status}')
print(f'  key_identity_status:  {key_id_status}')
print(f'  active_grants:        {d.get("active_grants", [])}')

# Check: NOT ACTIVE
if bind_status.upper() == 'ACTIVE':
    print('  FAIL: binding_status is ACTIVE (should be PENDING_*)')
else:
    print('  PASS: binding_status NOT ACTIVE')

if auth_status in ('NONE', 'BOUND_NO_GRANTS'):
    print('  PASS: authorization_status is NOT ACTIVE')
elif auth_status == 'ACTIVE':
    print('  FAIL: authorization_status is ACTIVE without chain confirmation')
else:
    print(f'  WARN: authorization_status={auth_status}')

if len(d.get('active_grants', [])) == 0:
    print('  PASS: no active grants (no ACTIVE auths leaked)')
else:
    print(f'  FAIL: {len(d["active_grants"])} grants leaked as ACTIVE')

# Login and test Authorization pre-check
print('\n=== Authorization Pre-Check ===')
token_r = requests.post(f'{BASE}/api/v1/auth/login', json={'username':'admin','password':'Admin@123456'})
token = token_r.json()['data']['access_token']
h = {'Authorization': f'Bearer {token}'}

r = requests.post(f'{BASE}/api/v1/governance/vehicles/authorize', json={
    'vehicle_id': vin, 'gateway_id': gateway_id, 'firmware_id': 'FW_TEST_001'
}, headers=h)
print(f'Status: {r.status_code}')
print(json.dumps(r.json(), indent=2, ensure_ascii=False)[:400])
if r.status_code >= 400:
    print('  PASS: Authorization blocked for non-ACTIVE entity')
else:
    print('  FAIL: Authorization allowed on non-ACTIVE entity!')

# DB Status Summary
print('\n=== DB Status Summary ===')
for table in ['vehicles','gateways','vehicle_gateway_bindings','gateway_identities','governance_anchor_outbox']:
    r = subprocess.run([
        'docker','exec','aegisdrive-test-mysql','mysql','-uroot','-proot','aegisdrive',
        '-e', f'SELECT * FROM {table} LIMIT 5;'
    ], capture_output=True, text=True)
    print(f'\n[{table}]:')
    print(r.stdout[:400] if r.stdout else f'(error) {r.stderr[:100]}')
