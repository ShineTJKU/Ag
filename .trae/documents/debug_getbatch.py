#!/usr/bin/env python3
"""Debug: call GatewayEvidenceAnchorRegistry.getBatch(batchId) and print raw hex."""
import json
import urllib.request

RPC = "http://127.0.0.1:8545"
REGISTRY = "0x23c294a664e79e9024a5a89d7282757225d4d221"
BATCH_ID = "BATCH-1783152559510010688-evidence-worker"

# getBatch(string) selector = first 4 bytes of keccak256("getBatch(string)")
# We'll just hardcode the known selector: 0xe7ad8d33
# Compute it from scratch in case:
from hashlib import sha3_256  # NOTE: keccak256 != sha3_256 in Python defaults
# Use a manual keccak if needed; for now try the known selector.
# Actually, let's just use the same value the Go code would produce.

# Manual keccak256 implementation is complex; instead use eth_call via web3-style
# Let me use a different approach: encode the call manually using the known selector.

# Function selector for getBatch(string) — let me compute it using sha3 (Keccak)
# Python's hashlib doesn't have Keccak by default, but pysha3 does.
try:
    import sha3
    k = sha3.keccak_256()
    k.update(b"getBatch(string)")
    selector = k.digest()[:4]
except ImportError:
    # Fallback: hardcode known selector (verify with Go client later)
    selector = bytes.fromhex("e7ad8d33")  # placeholder; will verify

# Encode batchId as ABI string
# head: 32-byte offset (0x20)
# tail: 32-byte length + padded data
batch_id_bytes = BATCH_ID.encode()
head = (32).to_bytes(32, 'big')  # offset = 32
length_word = len(batch_id_bytes).to_bytes(32, 'big')
padded_len = ((len(batch_id_bytes) + 31) // 32) * 32
padded = batch_id_bytes + b'\x00' * (padded_len - len(batch_id_bytes))
tail = length_word + padded
call_data = '0x' + selector.hex() + head.hex() + tail.hex()

# eth_call
payload = {
    "jsonrpc": "2.0",
    "method": "eth_call",
    "params": [{"to": REGISTRY, "data": call_data}, "latest"],
    "id": 1
}
req = urllib.request.Request(RPC, data=json.dumps(payload).encode(),
                              headers={"Content-Type": "application/json"})
resp = json.loads(urllib.request.urlopen(req).read())
result = resp.get("result", "")
print(f"raw result length: {len(result)} chars")
print(f"raw result (first 200 chars): {result[:200]}")
print(f"raw result (full): {result}")

# Decode head section assuming struct starts at byte 32 (after outer offset word)
data = bytes.fromhex(result[2:] if result.startswith("0x") else result)
print(f"\nDecoded data length: {len(data)} bytes")

# Print first 14 32-byte slots
for i in range(min(20, len(data) // 32)):
    slot = data[i*32:(i+1)*32]
    val = int.from_bytes(slot, 'big')
    print(f"  slot[{i:2d}] bytes [{i*32:4d}:{(i+1)*32:4d}] = {slot.hex()}  uint={val}")

# Try to decode assuming outer offset word at slot[0]
if len(data) >= 32:
    outer_offset = int.from_bytes(data[0:32], 'big')
    print(f"\nOuter offset (slot 0): {outer_offset}")
    if outer_offset == 0x20:
        print("  -> struct encoding starts at byte 32")
        struct_data = data[32:]
        print(f"  struct_data length: {len(struct_data)}")
        for i in range(min(20, len(struct_data) // 32)):
            slot = struct_data[i*32:(i+1)*32]
            val = int.from_bytes(slot, 'big')
            print(f"  struct_slot[{i:2d}] bytes [{i*32:4d}:{(i+1)*32:4d}] = {slot.hex()}  uint={val}")
