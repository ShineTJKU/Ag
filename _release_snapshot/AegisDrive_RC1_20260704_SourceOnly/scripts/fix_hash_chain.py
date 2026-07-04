import hashlib, json

events_path = r'c:\Users\29170\Desktop\AegisDrive\runtime\evidence\events.jsonl'

with open(events_path, 'r') as f:
    lines = f.readlines()

events = [json.loads(line) for line in lines]
print(f'Total events: {len(events)}')

def sha256_hex(value):
    raw = value.encode("utf-8") if isinstance(value, str) else value
    return hashlib.sha256(raw).hexdigest()

def stable_json_hash(payload):
    return sha256_hex(json.dumps(payload, sort_keys=True, separators=(",", ":")))

def payload_hash(payload_summary):
    return stable_json_hash(payload_summary or {})

def event_hash(envelope):
    return stable_json_hash({
        "seq": envelope["seq"],
        "prev_event_hash": envelope["prev_event_hash"],
        "event_type": envelope["event_type"],
        "domain": envelope["domain"],
        "risk_level": envelope["risk_level"],
        "policy_id": envelope["policy_id"],
        "vehicle_id": envelope["vehicle_id"],
        "gateway_id": envelope["gateway_id"],
        "payload_hash": envelope["payload_hash"],
        "timestamp": envelope["timestamp"],
    })

# Recalculate all events' payload_hash and event_hash, chaining prev_event_hash
prev = "GENESIS"
for i, ev in enumerate(events):
    ev['prev_event_hash'] = prev
    ev['payload_hash'] = payload_hash(ev['payload_summary'])
    ev['event_hash'] = event_hash(ev)
    prev = ev['event_hash']
    print(f"seq={ev['seq']} {ev['evidence_id']}: payload_hash={ev['payload_hash'][:16]}... event_hash={ev['event_hash'][:16]}...")

with open(events_path, 'w') as f:
    for ev in events:
        f.write(json.dumps(ev, ensure_ascii=False) + '\n')

print('\nAll hashes recalculated!')
