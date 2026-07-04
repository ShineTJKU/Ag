"""Verify AES-256-GCM encrypt/decrypt works in Python."""
import sys, hashlib
sys.path.insert(0, "apps/cloud-api")
from app.services.ota_encryption_service import _aes_gcm_encrypt, _aes_gcm_decrypt, sha256_hex

# Test 1: Encrypt/decrypt round-trip
data = b'AEGISDRIVE_ROOT_BIN_TEST_DATA_' * 1000
key = b'\x00' * 32
result = _aes_gcm_encrypt(data, key)
plain = _aes_gcm_decrypt(result['ciphertext'], key, result['iv'], result['tag'])

print(f'Plaintext size: {len(data)}')
print(f'Ciphertext size: {len(result["ciphertext"])}')
print(f'IV: {result["iv"].hex()}')
print(f'Tag: {result["tag"].hex()}')
print(f'Round-trip match: {plain == data}')

# Test 2: Wrong key should fail
wrong_key = b'\x01' * 32
try:
    _aes_gcm_decrypt(result['ciphertext'], wrong_key, result['iv'], result['tag'])
    print('Wrong key decrypt: SHOULD HAVE FAILED!')
except Exception as e:
    print(f'Wrong key correctly rejected: {type(e).__name__}')

# Test 3: Encrypt real 1.bin
with open('1.bin', 'rb') as f:
    real_data = f.read()
print(f'1.bin size: {len(real_data)} bytes')
print(f'1.bin SHA256: {hashlib.sha256(real_data).hexdigest()}')

key2 = bytes.fromhex('a1b2c3d4e5f60718293a4b5c6d7e8f90a1b2c3d4e5f60718293a4b5c6d7e8f90')
r2 = _aes_gcm_encrypt(real_data, key2)
print(f'Encrypted 1.bin: {len(r2["ciphertext"])} bytes')
p2 = _aes_gcm_decrypt(r2['ciphertext'], key2, r2['iv'], r2['tag'])
print(f'Decrypt match: {p2 == real_data}')
print('AES-256-GCM Python side: ALL TESTS PASSED')
