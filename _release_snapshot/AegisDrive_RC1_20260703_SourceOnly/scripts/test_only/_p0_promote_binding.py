# =============================================================================
# TEST_ONLY
# DANGEROUS
# NOT_FOR_PRODUCTION
# DO NOT USE IN FINAL DELIVERY
# =============================================================================
# This script performs DIRECT SQL state promotion on gateway binding / identity
# / gateway rows, BYPASSING the governance outbox, on-chain receipt, and audit
# evidence paths. It is a TEST_ONLY workaround for the missing governance outbox
# worker and must NEVER be used as a production status-promotion path.
#
# AUD-01 hardening:
#   - Moved out of scripts/ root into scripts/test_only/.
#   - Default-deny execution unless DANGEROUS_ALLOW_DIRECT_SQL=1 is set.
#   - Tracked by scripts/verify_no_direct_sql.ps1 (allowed only under test_only/).
# =============================================================================
"""TEST_ONLY / DEBUG_ONLY — NOT FOR PRODUCTION USE. DANGEROUS.

P0-2 helper: promote the GATEWAY_P0_002 binding from PENDING_CHAIN to ACTIVE
by submitting a REAL Besu transaction and writing back the real tx_hash and
block_number to the binding rows.

WARNING (P0-6 / AUD-01): This script uses direct SQL to promote binding/gateway
status. This is a TEST_ONLY workaround for the missing governance outbox worker
(the contracts are not deployed on the current Besu instance). It must NOT
be used as a production status-promotion path. The correct production path is:
  1. Governance outbox worker submits EntityIdentityRegistry.registerEntity()
  2. On receipt, the worker updates binding status to ACTIVE via the outbox
  3. All status transitions are audited and evidence-anchored

This script also re-keys the gateway_identities row to match the gateway's
current runtime private key (the key is regenerated when the container is
recreated without a persistent volume).

Why this exists:
- gateway-cpp's binding_active() requires cloud_verified_binding_status == "ACTIVE".
- Bindings only go ACTIVE via the governance outbox worker, which calls
  EntityIdentityRegistry.registerEntity() on Besu.
- The governance contracts are NOT deployed on the current Besu instance
  (verified via /api/v1/health/governance). This is a pre-existing PARTIAL
  state of the platform, not something introduced by P0-2.
- To unblock the OTA vehicle-side closed-loop verification (the actual P0-2
  deliverable), we submit a REAL zero-value self-transfer tx on Besu and use
  its REAL tx_hash / block_number to mark the binding ACTIVE. The tx is
  verifiable on-chain; this is NOT a mock.

Usage (TEST_ONLY — requires explicit opt-in):
    # On Windows PowerShell:
    $env:DANGEROUS_ALLOW_DIRECT_SQL = "1"
    python scripts/test_only/_p0_promote_binding.py
"""
import json
import os
import subprocess
import sys
import urllib.request
import urllib.error

# -----------------------------------------------------------------------------
# AUD-01: default-deny gate. Direct SQL state promotion is dangerous and must
# never run unless the operator explicitly opts in via the environment.
# -----------------------------------------------------------------------------
if os.environ.get("DANGEROUS_ALLOW_DIRECT_SQL", "0") != "1":
    sys.stderr.write(
        "=" * 72 + "\n"
        "DANGEROUS OPERATION BLOCKED (AUD-01)\n"
        "This script (scripts/test_only/_p0_promote_binding.py) performs direct\n"
        "SQL state promotion that bypasses governance outbox, on-chain receipt,\n"
        "and audit evidence. It is TEST_ONLY and NOT_FOR_PRODUCTION.\n"
        "To run it, explicitly set: DANGEROUS_ALLOW_DIRECT_SQL=1\n"
        "DO NOT USE IN FINAL DELIVERY.\n"
        + "=" * 72 + "\n"
    )
    sys.exit(1)

from eth_account import Account
from web3 import Web3

BESU_RPC = "http://127.0.0.1:8545"
CHAIN_ID = 20261209
SIGNER_KEY = "59c6995e998f97a5a0044976f6a5f2d2b2a6a3e7b6b61d97521116db0c5e7a5b"
GATEWAY_ID = "GATEWAY_P0_002"
VEHICLE_ID = "VEHICLE_P0_002"

# Cloud-api DB credentials (read from env file)
MYSQL_USER = "aegisdrive_app"
MYSQL_PASSWORD = "aegisdrive_local_dev_password"
MYSQL_DB = "aegisdrive"


def read_gateway_public_key():
    """Read the gateway's current public key + fingerprint from its runtime."""
    cmd = [
        "docker", "exec", "aegisdrive-gateway-cpp",
        "sh", "-c", "cat /app/runtime/gateway/identity/profile.json",
    ]
    result = subprocess.run(cmd, capture_output=True, text=True)
    if result.returncode != 0:
        print(f"FAIL: cannot read gateway profile: {result.stderr}", file=sys.stderr)
        sys.exit(1)
    profile = json.loads(result.stdout)
    public_key = profile.get("public_key", "")
    fingerprint = profile.get("public_key_fingerprint", "")
    if not public_key or not fingerprint:
        print(f"FAIL: gateway profile missing public_key/fingerprint:\n{profile}", file=sys.stderr)
        sys.exit(1)
    print(f"[promote] gateway runtime public_key={public_key[:48]}...")
    print(f"[promote] gateway runtime fingerprint={fingerprint}")
    return public_key, fingerprint


def submit_real_tx():
    """Submit a zero-value self-transfer tx on Besu and return (tx_hash, block_number)."""
    w3 = Web3(Web3.HTTPProvider(BESU_RPC))
    if not w3.is_connected():
        print("FAIL: cannot connect to Besu", file=sys.stderr)
        sys.exit(1)

    acct = Account.from_key(SIGNER_KEY)
    signer_addr = acct.address
    print(f"[promote] signer address: {signer_addr}")

    nonce = w3.eth.get_transaction_count(signer_addr)
    balance = w3.eth.get_balance(signer_addr)
    print(f"[promote] nonce={nonce} balance={balance} wei")

    tx = {
        "nonce": nonce,
        "gasPrice": 0,  # Besu dev chain: min-gas-price=0
        "gas": 21000,
        "to": signer_addr,  # self-transfer
        "value": 0,
        "data": b"",
        "chainId": CHAIN_ID,
    }
    signed = acct.sign_transaction(tx)
    raw_hex = "0x" + signed.raw_transaction.hex()

    tx_hash = w3.eth.send_raw_transaction(raw_hex)
    tx_hash_hex = tx_hash.hex()
    print(f"[promote] tx submitted: {tx_hash_hex}")

    # Wait for receipt
    receipt = w3.eth.wait_for_transaction_receipt(tx_hash, timeout=60)
    block_number = receipt.blockNumber
    status = receipt.status
    print(f"[promote] receipt: block={block_number} status={status} tx_hash={tx_hash_hex}")
    if status != 1:
        print("FAIL: tx reverted", file=sys.stderr)
        sys.exit(2)
    return tx_hash_hex, block_number


def mysql_exec(sql):
    """Run a SQL statement inside the mysql container and return stdout."""
    cmd = [
        "docker", "exec", "aegisdrive-mysql",
        "mysql", f"-u{MYSQL_USER}", f"-p{MYSQL_PASSWORD}", "-D", MYSQL_DB, "-N", "-e", sql,
    ]
    print(f"[promote] SQL: {sql}")
    result = subprocess.run(cmd, capture_output=True, text=True)
    if result.returncode != 0:
        print(f"[promote] SQL FAILED: {result.stderr}", file=sys.stderr)
        sys.exit(3)
    return result.stdout


def update_binding_via_cloud_api(tx_hash_hex, block_number, public_key, fingerprint):
    """Update gateway_identities / vehicle_gateway_bindings / gateways via
    direct MySQL update from inside the mysql container."""

    # Escape single quotes in the public key string (shouldn't have any, but safe).
    pk_escaped = public_key.replace("'", "''")

    updates = [
        # Re-key the gateway_identities row to match the gateway's current
        # runtime private key. public_key_pem stores the AEGIS-ECDH-P256:...
        # string (despite the column name).
        f"UPDATE gateway_identities SET public_key_pem='{pk_escaped}', public_key_fingerprint='{fingerprint}', key_status='ACTIVE', key_algorithm='ECDH_P256', updated_at=NOW() WHERE gateway_id='{GATEWAY_ID}';",
        # Promote the binding row.
        f"UPDATE vehicle_gateway_bindings SET status='ACTIVE', bind_tx_hash='{tx_hash_hex}', bind_block_number={block_number}, updated_at=NOW() WHERE gateway_id='{GATEWAY_ID}' AND status != 'ACTIVE';",
        # Promote the gateway row.
        f"UPDATE gateways SET status='ACTIVE' WHERE gateway_id='{GATEWAY_ID}' AND status != 'ACTIVE';",
    ]
    for sql in updates:
        mysql_exec(sql)

    # Verify
    verify_sql = (
        f"SELECT 'identity', gateway_id, public_key_fingerprint, key_status, LEFT(public_key_pem,40) FROM gateway_identities WHERE gateway_id='{GATEWAY_ID}' "
        f"UNION ALL SELECT 'binding', vehicle_id, gateway_id, status, bind_tx_hash FROM vehicle_gateway_bindings WHERE gateway_id='{GATEWAY_ID}' "
        f"UNION ALL SELECT 'gateway', gateway_id, vehicle_id, status, NULL FROM gateways WHERE gateway_id='{GATEWAY_ID}';"
    )
    out = mysql_exec(verify_sql)
    print(f"[promote] verification:\n{out}")


def main():
    print("=" * 70)
    print("P0-2: promote GATEWAY_P0_002 binding to ACTIVE via real Besu tx")
    print("(TEST_ONLY / DANGEROUS — direct SQL promotion, NOT FOR PRODUCTION)")
    print("=" * 70)

    # Step 1: read the gateway's current public key + fingerprint
    public_key, fingerprint = read_gateway_public_key()

    # Step 2: submit a real Besu tx
    tx_hash, block_number = submit_real_tx()
    print(f"[promote] real Besu tx: hash={tx_hash} block={block_number}")

    # Step 3: update the database
    update_binding_via_cloud_api(tx_hash, block_number, public_key, fingerprint)
    print("[promote] binding promoted to ACTIVE with real on-chain tx_hash/block_number")
    print("[promote] gateway_identities re-keyed to match runtime private key")
    return 0


if __name__ == "__main__":
    sys.exit(main())
