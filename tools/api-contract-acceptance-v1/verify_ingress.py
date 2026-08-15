# -*- coding: utf-8 -*-
import hmac, hashlib, json, time, requests
base = "http://127.0.0.1:8010"
secret = "accept-test-hmac-secret"
seq_counter = [1000]
def make_env(nonce, mid):
    seq_counter[0] += 1
    payload = {"temp": 20, "gps": {"lat": 1.5, "lon": 2.5}}
    compact = json.dumps(payload, separators=(",", ":"), ensure_ascii=False)
    ph = "sha256:" + hashlib.sha256(compact.encode()).hexdigest()
    env = {"envelope_version": "aegisdrive.vehicle.v1", "message_id": mid, "idempotency_key": "ik-" + mid,
           "flow_id": "f-" + mid, "request_id": "r-" + mid, "correlation_id": "c-" + mid,
           "vehicle_id": "ACC1-VEH-001", "gateway_id": "ACC1-GW-001", "seq": seq_counter[0], "nonce": nonce,
           "timestamp": int(time.time()), "event_type": "GATEWAY_HEARTBEAT", "payload_hash": ph,
           "key_version": "default", "payload": payload}
    base_str = "|".join([env["envelope_version"], env["message_id"], env["idempotency_key"], env["flow_id"],
        env["request_id"], env["correlation_id"], env["vehicle_id"], env["gateway_id"],
        str(env["seq"]), env["nonce"], str(env["timestamp"]), env["event_type"], env["payload_hash"], env["key_version"]])
    env["signature"] = "hmac-sha256:" + hmac.new(secret.encode(), base_str.encode(), hashlib.sha256).hexdigest()
    return env

e1 = make_env("n-hello-201", "m-hello-201")
r = requests.post(base + "/vehicle/session/hello", json=e1, timeout=10)
print("HELLO_SIGNED", r.status_code, r.text[:300])

e2 = make_env("n-batch-201", "m-batch-201")
r2 = requests.post(base + "/vehicle/messages/batch", json={"messages": [e2]}, timeout=10)
print("BATCH_SIGNED", r2.status_code, r2.text[:300])

e3 = make_env("n-tamp-201", "m-tamp-201")
e3["signature"] = "hmac-sha256:" + "0"*64
r3 = requests.post(base + "/vehicle/session/hello", json=e3, timeout=10)
print("TAMPERED_SIG", r3.status_code, r3.text[:220])

r4 = requests.post(base + "/vehicle/session/hello", json=e1, timeout=10)
print("REPLAY", r4.status_code, r4.text[:200])
