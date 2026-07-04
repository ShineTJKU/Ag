import requests, json, base64, hashlib
from cryptography.hazmat.primitives.ciphers.aead import AESGCM

API = 'http://127.0.0.1:8000'

r = requests.post(f'{API}/api/v1/auth/login', json={'username':'admin','password':'AegisDrive@123456'})
token = r.json()['data']['token']
headers = {'Authorization': f'Bearer {token}'}

r = requests.post(f'{API}/api/v1/ota/releases/FINAL-GO-ENCAB-001/key-grant', json={'vehicle_id':'VEHICLE_001','gateway_id':'GATEWAY_001'}, headers=headers)
kg = r.json()['data']
print('=== KEY GRANT ===')
for k in ['key_grant_id', 'algorithm', 'iv_hex', 'auth_tag_hex']:
    print(f'{k}: {kg.get(k, "N/A")}')
print(f'key_material_b64: {kg.get("key_material_b64","N/A")[:40]}...')

r = requests.get(f'{API}/api/v1/ota/releases/FINAL-GO-ENCAB-001', headers=headers)
enc_meta = r.json()['data']['encryption_metadata']
iv_hex = enc_meta['iv_hex']
auth_tag_hex = enc_meta['auth_tag_hex']
print(f'\nEncryption meta iv_hex: {iv_hex}')
print(f'Encryption meta auth_tag_hex: {auth_tag_hex}')

r = requests.get(f'{API}/api/v1/ota/releases/FINAL-GO-ENCAB-001/chunks/0', headers=headers)
ciphertext = r.content

key_material = base64.b64decode(kg['key_material_b64'])
iv = bytes.fromhex(iv_hex)
auth_tag = bytes.fromhex(auth_tag_hex)

print(f'Key length: {len(key_material)} bytes')
print(f'IV length: {len(iv)} bytes')
print(f'Auth tag length: {len(auth_tag)} bytes')
print(f'Ciphertext length: {len(ciphertext)} bytes')

try:
    aesgcm = AESGCM(key_material)
    plaintext = aesgcm.decrypt(iv, ciphertext + auth_tag, None)
    pt_hash = hashlib.sha256(plaintext).hexdigest()
    expected = '65ed7f466e3a21495065cc7ba982d8e8ffe4dac02b0381015952c152aa8f0178'
    print(f'\nDECRYPTION SUCCESS!')
    print(f'Plaintext SHA-256: {pt_hash}')
    print(f'Expected:          {expected}')
    print(f'MATCH: {pt_hash == expected}')
except Exception as e:
    print(f'\nDECRYPTION FAILED: {e}')
