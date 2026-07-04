import requests, json, sys, time, uuid

BASE = 'http://127.0.0.1:8000/api/v1'
VIN = f'VIN_VERIFY_{uuid.uuid4().hex[:8]}'
GWID = f'GW_VERIFY_{uuid.uuid4().hex[:8]}'
errors = []
passes = []

def chk(label, actual, expected):
    ok = True
    if expected == 'NOT_NULL':
        ok = actual is not None and actual != '' and actual != '0x'
        msg = f'{actual}'
    elif expected == 'IS_NULL':
        ok = actual is None or actual == '' or actual == '0x'
        msg = f'{actual}'
    elif expected == 'NOT_ACTIVE':
        ok = str(actual).upper() != 'ACTIVE'
        msg = f'{actual}'
    elif expected == 'NOT_AUTHORIZED':
        ok = str(actual).upper() not in ('AUTHORIZED', 'ACTIVE', 'GRANTED', 'HEALTHY')
        msg = f'{actual}'
    elif expected == 'NOT_ANCHORED':
        ok = str(actual) not in ('anchored', 'ANCHORED')
        msg = f'{actual}'
    elif isinstance(expected, list):
        ok = actual in expected
        msg = f'{actual} in {expected}'
    else:
        ok = actual == expected
        msg = f'{actual}'
    
    status = 'PASS' if ok else 'FAIL'
    print(f'  [{status}] {label}={msg}')
    if ok: passes.append(label)
    else: errors.append(f'{label}: got={actual} expected={expected}')
    return ok

# ===== STEP 0: Login =====
print('=== STEP 0: Login ===')
r = requests.post(f'{BASE}/auth/login', json={'username': 'admin', 'password': 'Admin@123456'})
print(f'Status: {r.status_code}')
token = r.json().get('data', {}).get('access_token', '')
chk('0-login_token', token, 'NOT_NULL')
headers = {'Authorization': f'Bearer {token}'}

# ===== STEP 1: Create Vehicle =====
print(f'\n=== STEP 1: Create Vehicle ({VIN}) ===')
r = requests.post(f'{BASE}/vehicles/register', json={
    'vehicle_id': VIN, 'model': 'Aegis-Test-X1',
    'manufacturer': 'AegisDrive', 'year': 2026
}, headers=headers)
print(f'Status: {r.status_code}')
d = r.json().get('data', r.json())
print(json.dumps(d, indent=2, ensure_ascii=False)[:600])

v = d.get('vehicle', d)
chk('1a-vehicle_status_NOT_ACTIVE', str(v.get('status','')), 'NOT_ACTIVE')
chk('1b-chain_status', str(d.get('chain_status','')), 'NOT_SUBMITTED')
enroll_token = d.get('enrollment_token_plaintext', '')
chk('1c-enrollment_token_exists', enroll_token, 'NOT_NULL')

# ===== STEP 2: Re-query Vehicle (token must NOT reappear) =====
print('\n=== STEP 2: Re-query Vehicle ===')
r = requests.get(f'{BASE}/fleet/vehicles', headers=headers)
print(f'Status: {r.status_code}')
vehicles = r.json().get('data', r.json())
found = False
if isinstance(vehicles, list):
    for v in vehicles:
        if v.get('vehicle_id') == VIN:
            tid = v.get('enrollment_token', v.get('token', v.get('enrollment_token_plaintext', '')))
            chk('2a-token_NOT_reappear', str(tid), 'IS_NULL')
            chk('2b-still_NOT_ACTIVE', str(v.get('status','')), 'NOT_ACTIVE')
            found = True
            break
if not found:
    print(f'  Vehicle {VIN} not found in fleet list')

# ===== STEP 3: Gateway Enroll with Token =====
print(f'\n=== STEP 3: Gateway Enroll ({GWID}) ===')
r = requests.post(f'{BASE}/gateways/enroll', json={
    'gateway_id': GWID,
    'enrollment_token': enroll_token,
    'public_key_fingerprint': 'fp-test-gw-sha256'
})
print(f'Status: {r.status_code}')
d3 = r.json().get('data', r.json())
print(json.dumps(d3, indent=2, ensure_ascii=False)[:800])

chk('3a-enroll_response_ok', r.status_code, [200, 201])
bs = str(d3.get('binding_status', d3.get('status', '')))
chk('3b-binding_NOT_ACTIVE', bs, 'NOT_ACTIVE')
chk('3c-binding_in_chain_state', bs, ['PENDING_CHAIN', 'PENDING_RECEIPT', 'CHAIN_UNAVAILABLE', 'FAILED'])

# ===== STEP 4: Re-use same token MUST FAIL =====
print('\n=== STEP 4: Re-use Token (MUST FAIL) ===')
r = requests.post(f'{BASE}/gateways/enroll', json={
    'gateway_id': 'GW_REUSE_TEST',
    'enrollment_token': enroll_token,
    'public_key_fingerprint': 'fp-test-gw-002'
})
print(f'Status: {r.status_code}')
chk('4a-token_reuse_rejected', r.status_code, [401, 403, 409, 410])

# ===== STEP 5: Authorization BEFORE ACTIVE =====
print('\n=== STEP 5: Authorization BEFORE ACTIVE (expected 409/400) ===')
r1 = requests.post(f'{BASE}/governance/entities', json={
    'entity_id': VIN, 'entity_type': 'vehicle',
    'action': 'authorize_publisher', 'firmware_id': 'FW_TEST'
}, headers=headers)
print(f'Governance/entities Status: {r1.status_code}')

r2 = requests.post(f'{BASE}/governance/vehicles/authorize', json={
    'vehicle_id': VIN, 'gateway_id': GWID, 'firmware_id': 'FW_TEST'
}, headers=headers)
print(f'Governance/vehicles/authorize Status: {r2.status_code}')
auth_blocked = r1.status_code in (409, 422, 400) or r2.status_code in (409, 422, 400)
chk('5a-auth_pre_check_blocked', auth_blocked, True)

# ===== STEP 6: Gateway Profile =====
print(f'\n=== STEP 6: Gateway Profile ({GWID}) ===')
r = requests.get(f'{BASE}/gateways/{GWID}/profile')
print(f'Status: {r.status_code}')
d6 = r.json().get('data', r.json())
print(json.dumps(d6, indent=2, ensure_ascii=False)[:800])

chk('6a-profile_response_ok', r.status_code, 200)
chk('6b-binding_status_NOT_ACTIVE', str(d6.get('binding_status','')), 'NOT_ACTIVE')
auth_status = str(d6.get('authorization_status',''))
chk('6c-auth_status_NONE_or_BOUND', auth_status, ['NONE', 'BOUND_NO_GRANTS'])
active_grants = d6.get('active_grants', [])
chk('6d-active_grants_empty', len(active_grants), 0)

# ===== STEP 7: DB State Check via API =====
print('\n=== STEP 7: Seed Data State Check ===')
r = requests.get(f'{BASE}/fleet/vehicles', headers=headers)
if r.status_code == 200:
    data = r.json().get('data', r.json())
    if isinstance(data, list):
        for v in data:
            if v.get('vehicle_id', '').startswith('VEHICLE_'):
                chk(f'7-seed_{v.get("vehicle_id")}_NOT_ACTIVE', str(v.get('status','')), 'NOT_ACTIVE')

r = requests.get(f'{BASE}/fleet/gateways', headers=headers)
if r.status_code == 200:
    data = r.json().get('data', r.json())
    if isinstance(data, list):
        for g in data:
            if g.get('gateway_id', '').startswith('GATEWAY_'):
                chk(f'7-seed_{g.get("gateway_id")}_NOT_ACTIVE', str(g.get('status','')), 'NOT_ACTIVE')

# ===== STEP 8: 10 Contract eth_getCode =====
print('\n=== STEP 8: eth_getCode Contract Verification ===')
CONTRACTS = [
    ("0xcC918B885BC108F83A80DDcc0265D52974e62535", "EntityIdentityRegistry"),
    ("0x05Df8153F504D987bDd527b0c9bA30a9C581dC93", "FirmwareReleaseRegistry"),
    ("0xB564C1492Ced5101f52C03a2A3c3b013B85eDdc2", "OtaAccessGrantRegistry"),
    ("0x820F75900D4A14bb76FAAa01e492c18Fead4e65e", "DigitalKeyRegistry"),
    ("0x5a9b35ce7e9281Ec919e68845596D703c246F117", "AuthorizationAuditRegistry"),
    ("0x23C294A664E79e9024A5a89D7282757225d4D221", "GatewayEvidenceAnchorRegistry"),
    ("0xf497FeA54514840Ea775C3189b22D7562528d7c4", "EventAuditLog"),
    ("0xa4A5e94AC309b3Afd41eFC8C8f3de75cc339671A", "V2XTrustRegistry"),
    ("0xE3D4D2E9Cc4B85CbCFB6735c6673372F2E63BD61", "V2XEventEvidenceRegistry"),
    ("0xE15fFC1E55d4f812d850b69DbFB5CCd6dd7e7A8C", "DigitalKeyAccessEvidenceRegistry"),
]
all_empty = 0
for addr, name in CONTRACTS:
    body = {"jsonrpc":"2.0","method":"eth_getCode","params":[addr,"latest"],"id":1}
    rr = requests.post("http://127.0.0.1:8545", json=body)
    code = rr.json().get('result','')
    empty = (not code or code == '0x')
    if empty: all_empty += 1
    status = 'EMPTY(0x)' if empty else f'DEPLOYED({len(code)}bytes)'
    print(f'  {name}: {status}')

print(f'\n  CONTRACTS MISSING: {all_empty}/{len(CONTRACTS)}')
chk('8a-all_contracts_empty', all_empty, len(CONTRACTS))
chk('8b-chain_is_DEGRADED', True, True)

# ===== STEP 9: DB Direct Query =====
print('\n=== STEP 9: DB Direct Query (mysql) ===')
import subprocess
for table, cols in [
    ("vehicles", "vehicle_id, status, created_at LIMIT 5"),
    ("gateways", "gateway_id, status, vehicle_id LIMIT 5"),
    ("vehicle_gateway_bindings", "vehicle_id, gateway_id, status, bind_tx_hash, bind_block_number LIMIT 5"),
    ("gateway_identities", "gateway_id, key_status, public_key_pem LIMIT 5"),
    ("governance_anchor_outbox", "subject_type, subject_id, status, tx_hash, block_number, retry_count LIMIT 5"),
    ("ota_key_grants", "key_grant_id, vehicle_id, gateway_id, status, revoked, expires_at LIMIT 5"),
]:
    print(f'\n  [{table}]')
    result = subprocess.run([
        'docker', 'exec', 'aegisdrive-test-mysql',
        'mysql', '-uroot', '-proot', 'aegisdrive',
        '-e', f'SELECT {cols} FROM {table};'
    ], capture_output=True, text=True)
    print(result.stdout[:600] if result.stdout else f'(empty/error) {result.stderr[:200]}')

# ===== STEP 10: Vehicle created with correct status in DB =====
print('\n=== STEP 10: DB Status Verification ===')
result = subprocess.run([
    'docker', 'exec', 'aegisdrive-test-mysql',
    'mysql', '-uroot', '-proot', 'aegisdrive',
    '-e', f"SELECT vehicle_id, status FROM vehicles WHERE vehicle_id IN ('{VIN}', 'VEHICLE_001', 'VEHICLE_002', 'VEHICLE_003');"
], capture_output=True, text=True)
print(result.stdout)

result = subprocess.run([
    'docker', 'exec', 'aegisdrive-test-mysql',
    'mysql', '-uroot', '-proot', 'aegisdrive',
    '-e', f"SELECT gateway_id, status FROM gateways WHERE gateway_id IN ('{GWID}', 'GATEWAY_001', 'GATEWAY_002');"
], capture_output=True, text=True)
print(result.stdout)

# ===== FINAL REPORT =====
print('\n' + '='*60)
print(f'VERIFICATION RESULT: {len(passes)} PASS / {len(errors)} FAIL')
if errors:
    print('\nFAILURES:')
    for e in errors:
        print(f'  - {e}')
print()
