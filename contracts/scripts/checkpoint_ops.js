const fs = require("fs");
const path = require("path");
const hre = require("hardhat");

// RM2-02 chain write driver for the deployed KeyStateCheckpointRegistry.
// Performs one on-chain operation (propose/finalize/dispute/supersede) and
// prints + optionally writes the tx/block/receipt JSON.
//
// Env:
//   BESU_RPC_URL / BESU_CHAIN_ID / CHAIN_PRIVATE_KEY
//   OP            = propose|finalize|dispute|supersede
//   CKPT_ADDR     = deployed contract address (required unless in deploy-out)
//   ID_HEX        = checkpointId (64 hex)  [propose/finalize/dispute/supersede]
//   SUBJ_HEX      = subjectHash (64 hex)   [propose]
//   SEQ           = sequenceNumber         [propose]
//   DIGEST_HEX    = stateDigest (64 hex)   [propose]
//   EV_ROOT_HEX   = evidenceRoot (64 hex)  [propose]
//   POL_VER_HEX   = policyVersionHash      [propose]
//   SRC           = source enum            [propose/dispute]
//   CKPT_OUT      = write result JSON path
function env(k, d="") { return process.env[k] || d; }
function mustHex(k) {
  let v = env(k, "");
  if (!v) throw new Error("missing env " + k);
  v = v.trim();
  if (!v.startsWith("0x")) v = "0x" + v;
  if (!/^0x[0-9a-fA-F]{64}$/.test(v)) throw new Error("invalid hex for " + k);
  return v;
}
function overrides(gas = 2000000n) { return { type: 0, gasPrice: 1000000000n, gasLimit: gas }; }

async function main() {
  const privKey = (env("BESU_PRIVATE_KEY") || env("CHAIN_PRIVATE_KEY")).trim();
  if (!/^0x[0-9a-fA-F]{64}$/.test(privKey) && !/^[0-9a-fA-F]{64}$/.test(privKey)) {
    throw new Error("invalid signer private key");
  }
  const signer = new hre.ethers.Wallet(privKey.startsWith("0x") ? privKey : "0x" + privKey, hre.ethers.provider);

  let addr = env("CKPT_ADDR");
  if (!addr || !/^0x[0-9a-fA-F]{40}$/.test(addr)) {
    const dOut = env("CKPT_DEPLOY_JSON");
    if (!dOut || !fs.existsSync(dOut)) throw new Error("CKPT_ADDR or CKPT_DEPLOY_JSON required");
    const d = JSON.parse(fs.readFileSync(path.resolve(dOut), "utf8"));
    addr = d.contract_address;
  }

  const op = env("OP");
  const cp = await hre.ethers.getContractAt("KeyStateCheckpointRegistry", addr, signer);
  let tx;
  let label = "";

  if (op === "propose") {
    const id = mustHex("ID_HEX");
    const subj = mustHex("SUBJ_HEX");
    const seq = parseInt(env("SEQ", "0"), 10);
    const digest = mustHex("DIGEST_HEX");
    const evRoot = mustHex("EV_ROOT_HEX");
    const polVer = mustHex("POL_VER_HEX");
    const src = parseInt(env("SRC", "1"), 10);
    tx = await cp.propose(id, subj, BigInt(seq), digest, evRoot, polVer, BigInt(src), overrides());
    label = "propose";
  } else if (op === "finalize") {
    const id = mustHex("ID_HEX");
    tx = await cp.finalize(id, overrides());
    label = "finalize";
  } else if (op === "dispute") {
    const id = mustHex("ID_HEX");
    const src = parseInt(env("SRC", "1"), 10);
    tx = await cp.dispute(id, BigInt(src), overrides());
    label = "dispute";
  } else if (op === "supersede") {
    const id = mustHex("ID_HEX");
    const orig = mustHex("DIGEST_HEX");
    tx = await cp.supersede(id, orig, overrides());
    label = "supersede";
  } else {
    throw new Error("unknown OP " + op);
  }

  const receipt = await tx.wait();
  const result = {
    op: label,
    contract_address: addr,
    tx_hash: tx.hash,
    block_number: receipt.blockNumber,
    status: receipt.status === 1 ? "ok" : "revert",
  };
  console.log(`[checkpoint_ops] ${label} addr=${addr} tx=${tx.hash} block=${receipt.blockNumber}`);
  const out = env("CKPT_OUT");
  if (out) fs.writeFileSync(path.resolve(out), JSON.stringify(result, null, 2));
  else console.log(JSON.stringify(result, null, 2));
  if (receipt.status !== 1) process.exitCode = 1;
}

main().catch((err) => { console.error("[checkpoint_ops] ERROR:", err); process.exitCode = 1; });