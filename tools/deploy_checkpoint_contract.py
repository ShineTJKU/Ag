# -*- coding: utf-8 -*-
"""RM2-02 KeyStateCheckpointRegistry deploy driver (RM2-D2 §13 + RM2_P2_SCOPE
DECISIONS D/E). Deploys the contract to the real 4-validator QBFT chain (the
p07 besu stack: default 127.0.0.1:8555) and grants CHECKPOINT_WRITER_ROLE so an
adjudicating caller can propose/finalize/dispute/supersede.

The contract source lives under contracts/contracts/KeyStateCheckpointRegistry.sol
and is compiled by the hardhat toolchain (contracts/). The actual signing /
deployment uses the node deployer script (contracts/scripts/deploy_checkpoint.js)
via `npx hardhat run --network besu`, reusing the established deploy mechanism
for the besu stack (same guarantee as scripts/deploy_besu.js).

Usage:
    python tools/deploy_checkpoint_contract.py [--out <json>] [--rpc <url>]

Env (overrides): BESU_RPC_URL, BESU_CHAIN_ID, CHAIN_PRIVATE_KEY / BESU_PRIVATE_KEY.
Default RPC target: the real 4-validator QBFT at http://127.0.0.1:8555
(chainId 20261209). chmod 0x1352959 matches genesis.
"""
import json
import os
import re
import subprocess
import sys

PATH_CONTRACTS = os.path.abspath(os.path.join(os.path.dirname(__file__), "..", "contracts"))
DEFAULT_RPC = "http://127.0.0.1:8555"
DEFAULT_CHAIN_ID = "20261209"


def load_env(contracts_dir):
    """Load contracts/.env into env (KEY=VALUE lines)."""
    env = dict(os.environ)
    env_file = os.path.join(contracts_dir, ".env")
    if os.path.exists(env_file):
        for line in open(env_file, encoding="utf-8", errors="replace"):
            line = line.strip()
            if not line or line.startswith("#") or "=" not in line:
                continue
            k, v = line.split("=", 1)
            k = k.strip()
            v = v.strip()
            if k and k not in os.environ:
                env[k] = v
    return env


def run_deploy(out_path, rpc, chain_id):
    env = load_env(PATH_CONTRACTS)
    env["BESU_RPC_URL"] = rpc
    env["CHAIN_RPC_URL"] = rpc
    env["BESU_CHAIN_ID"] = chain_id
    env["CHAIN_ID"] = chain_id
    env["CHECKPOINT_DEPLOY_OUT"] = out_path

    if not (env.get("CHAIN_PRIVATE_KEY") or env.get("BESU_PRIVATE_KEY")):
        print("FATAL: CHAIN_PRIVATE_KEY / BESU_PRIVATE_KEY not found in contracts/.env")
        sys.exit(2)

    print(f"[deploy_checkpoint_contract.py] contracts dir = {PATH_CONTRACTS}")
    print(f"[deploy_checkpoint_contract.py] target RPC      = {rpc}")
    print(f"[deploy_checkpoint_contract.py] chain id        = {chain_id}")
    print("[deploy_checkpoint_contract.py] running npx hardhat run scripts/deploy_checkpoint.js --network besu")
    sys.stdout.flush()

    # On Windows npx is npx.cmd; shell=True lets cmd.exe resolve it reliably.
    cmdline = "npx hardhat run scripts/deploy_checkpoint.js --network besu"
    proc = subprocess.run(cmdline, shell=True, cwd=PATH_CONTRACTS, env=env, stdout=subprocess.PIPE, stderr=subprocess.STDOUT)
    text = proc.stdout.decode("utf-8", errors="replace")
    print(text)
    if proc.returncode != 0:
        print("DEPLOY FAILED (rc=%d)" % proc.returncode)
        return False

    if not os.path.exists(out_path):
        print(f"FATAL: deploy output not found at {out_path}")
        return False
    with open(out_path, encoding="utf-8") as f:
        payload = json.load(f)
    if payload.get("status") != "ok":
        print("FATAL: deploy status != ok")
        return False

    print("[deploy_checkpoint_contract.py] DEPLOY OK")
    print("  contract_address = %s" % payload.get("contract_address"))
    print("  deploy_tx        = %s (block %s)" % (payload.get("deploy_tx_hash"), payload.get("deploy_block_number")))
    print("  role             = %s -> %s" % (payload.get("role"), payload.get("role_grantee")))
    return True


def main():
    args = [a for a in sys.argv[1:]]
    out_path = None
    rpc = DEFAULT_RPC
    chain_id = os.environ.get("BESU_CHAIN_ID", DEFAULT_CHAIN_ID)
    i = 0
    while i < len(args):
        if args[i] == "--out" and i + 1 < len(args):
            out_path = args[i + 1]; i += 2
        elif args[i] == "--rpc" and i + 1 < len(args):
            rpc = args[i + 1]; i += 2
        else:
            i += 1
    if out_path is None:
        out_path = os.path.abspath(os.path.join(os.path.dirname(__file__), "checkpoint-deploy.json"))
    out_path = os.path.abspath(out_path)
    ok = run_deploy(out_path, rpc, chain_id)
    sys.exit(0 if ok else 1)


if __name__ == "__main__":
    main()
