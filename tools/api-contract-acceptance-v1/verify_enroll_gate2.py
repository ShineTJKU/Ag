# -*- coding: utf-8 -*-
import sys, json, time, base64, hashlib
sys.path.insert(0, "tools/api-contract-acceptance-v1")
import config
from client import ApiClient
import fixtures
from cryptography.hazmat.primitives.asymmetric import ec
from cryptography.hazmat.primitives import serialization, hashes

N = 0xFFFFFFFF00000000FFFFFFFFFFFFFFFFBCE6FAADA7179E84F3B9CAC2FC632551
def der_encode(r, s):
    def enc_int(x):
        b = x.to_bytes((x.bit_length() + 7) // 8 or 1, "big")
        if b[0] & 0x80: b = b"\x00" + b
        return b
    def integer(x):
        b = enc_int(x)
        return b"\x02" + bytes([len(b)]) + b
    inner = integer(r) + integer(s)
    return b"\x30" + bytes([len(inner)]) + inner
def sign_low_s(key, data):
    der = key.sign(data, ec.ECDSA(hashes.SHA256()))
    i = 0
    assert der[i] == 0x30; i += 1
    ln = der[i]; i += 1
    if ln & 0x80:
        n = ln & 0x7F; ln = int.from_bytes(der[i:i+n], "big"); i += n
    def read_int(i):
        assert der[i] == 0x02
        ln = der[i+1]
        return int.from_bytes(der[i+2:i+2+ln], "big"), i+2+ln
    r, i = read_int(i)
    s, _ = read_int(i)
    if s > N // 2: s = N - s
    return der_encode(r, s).hex()

admin = ApiClient(config.BASE); admin.login(config.ADMIN_USER, config.ADMIN_PASS)
uid = str(int(time.time()))[-6:]
veh = "ACC1-VE5-" + uid
st, p = admin.post("/api/v1/vehicles/register", {"vehicle_id": veh, "vin": "V" + uid, "model": "M"})
tok1 = p.get("data", {}).get("enrollment_token_plaintext")
print("REGISTER", st, "tok?", bool(tok1))

key = ec.generate_private_key(ec.SECP256R1())
pub_bytes = key.public_key().public_bytes(serialization.Encoding.X962, serialization.PublicFormat.UncompressedPoint)
pub = "AEGIS-ECDH-P256:" + base64.b64encode(pub_bytes).decode()
fp = hashlib.sha256(pub.encode()).hexdigest()

def enroll(gwid, tok):
    nonce = "nonce-" + gwid + "-" + uid
    pop_base = "|".join([veh, gwid, fp, tok, nonce])
    sig = sign_low_s(key, pop_base.encode())
    body = {"enrollment_token": tok, "gateway_id": gwid, "public_key_fingerprint": fp,
            "public_key": pub, "software_version": "1.0", "nonce": nonce, "proof_of_possession_signature": sig}
    return admin.post("/api/v1/gateways/enroll", body)

gw1 = "ACC1-GW8-" + uid
st, p = enroll(gw1, tok1)
print("ENROLL_GW1", st, p.get("data", {}).get("binding_status"))
time.sleep(9)
cols, rows = fixtures.query("SELECT gateway_id, status FROM vehicle_gateway_bindings WHERE vehicle_id=%s", (veh,))
print("BINDING1", rows)

# register SAME vehicle again -> new token?
st, p = admin.post("/api/v1/vehicles/register", {"vehicle_id": veh, "vin": "V" + uid, "model": "M"})
tok2 = p.get("data", {}).get("enrollment_token_plaintext")
print("REGISTER_AGAIN", st, "new tok?", bool(tok2), json.dumps(p.get("data", {}), ensure_ascii=False)[:120])

gw2 = "ACC1-GW9-" + uid
st, p = enroll(gw2, tok2)
print("ENROLL_GW2_NEWTOKEN", st, json.dumps(p, ensure_ascii=False)[:220])
