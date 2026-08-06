const { expect } = require("chai");
const { ethers } = require("hardhat");

// V-IDENTITY-LIFECYCLE on-chain finality anchor tests (WP2).
// Mirrors packages/lifecycle FinalizeReceipt: the deterministic digest is
//   sha256("AEGIS:LIFECYCLE:KEYDESTRUCTION:v1\0" + <payload lines>)
// so the IdentityLifecycleRegistry can vouch (cross-subject) for the exact
// off-chain KeyDestructionReceipt.

describe("IdentityLifecycleRegistry (V-IDENTITY-LIFECYCLE on-chain anchor)", function () {
  let reg, stranger;

  // Deterministic receipt hash mirroring packages/lifecycle.FinalizeReceipt.
  function receiptHash(receiptId, subjectId, subjectKind, operatorId, keys, scope, destroyedAtIso) {
    const sorted = keys.slice().sort();
    const payload = [
      receiptId,
      subjectId,
      subjectKind,
      operatorId,
      sorted.join(","),
      scope,
      destroyedAtIso,
    ].join("\n");
    const pre = ethers.concat([
      ethers.toUtf8Bytes("AEGIS:LIFECYCLE:KEYDESTRUCTION:v1\0"),
      ethers.toUtf8Bytes(payload),
    ]);
    return ethers.sha256(pre);
  }

  beforeEach(async function () {
    const F = await ethers.getContractFactory("IdentityLifecycleRegistry");
    reg = await F.deploy();
    const signers = await ethers.getSigners();
    stranger = signers[1];
  });

  it("records a lifecycle receipt and emits a finality event with block number", async function () {
    const destroyedAtIso = "2026-08-01T00:00:00Z";
    const hash = receiptHash("r-101", "dev-1", "DEVICE", "op-1", ["keyB", "keyA"], "scrap", destroyedAtIso);
    const keysHash = ethers.keccak256(ethers.toUtf8Bytes("keyA,keyB"));

    const startBlock = await ethers.provider.getBlockNumber();
    const tx = await reg.recordReceipt("r-101", "dev-1", "DEVICE", "op-1", keysHash, "scrap", 1783000000, hash);
    await tx.wait();

    // Finality event emitted with the deterministic hash + a real block number.
    const events = await reg.queryFilter(reg.filters.LifecycleReceiptRecorded(), startBlock);
    expect(events.length).to.be.greaterThan(0);
    expect(events[0].args.receiptHash).to.equal(hash);
    expect(Number(events[0].args.blockNumber)).to.be.greaterThan(0);

    // Receipt stored under the id (auditable).
    const rec = await reg.getReceipt("r-101");
    expect(rec.receiptHash).to.equal(hash);
    expect(rec.subjectId).to.equal("dev-1");
  });

  it("is append-only: a duplicate receipt id is rejected (immutable audit)", async function () {
    const hash = receiptHash("r-dup", "dev-1", "DEVICE", "op-1", ["keyA"], "scrap", "2026-08-01T00:00:00Z");
    const keysHash = ethers.keccak256(ethers.toUtf8Bytes("keyA"));
    await reg.recordReceipt("r-dup", "dev-1", "DEVICE", "op-1", keysHash, "scrap", 1783000000, hash);
    await expect(
      reg.recordReceipt("r-dup", "dev-2", "DEVICE", "op-1", keysHash, "scrap", 1783000000, hash)
    ).to.be.revertedWith("receipt already recorded");
  });

  it("receipt is retrievable (auditable with cross-subject hash)", async function () {
    const destroyedAtIso = "2026-08-02T00:00:00Z";
    const hash = receiptHash("r-102", "veh-9", "VEHICLE", "op-2", ["k1"], "end-of-lease", destroyedAtIso);
    const keysHash = ethers.keccak256(ethers.toUtf8Bytes("k1"));
    await reg.recordReceipt("r-102", "veh-9", "VEHICLE", "op-2", keysHash, "end-of-lease", 1783000000, hash);
    const rec = await reg.getReceipt("r-102");
    expect(rec.subjectId).to.equal("veh-9");
    expect(rec.subjectKind).to.equal("VEHICLE");
    expect(rec.receiptHash).to.equal(hash);
    expect(rec.destroyedKeysHash).to.equal(keysHash);
  });

  it("non-operator cannot record a receipt (role gate)", async function () {
    const hash = receiptHash("r-103", "dev-3", "DEVICE", "op-1", ["k1"], "scrap", "2026-08-01T00:00:00Z");
    const keysHash = ethers.keccak256(ethers.toUtf8Bytes("k1"));
    await expect(
      reg.connect(stranger).recordReceipt("r-103", "dev-3", "DEVICE", "op-1", keysHash, "scrap", 1783000000, hash)
    ).to.be.reverted;
  });

  it("empty receipt hash is rejected (fail-closed)", async function () {
    const keysHash = ethers.keccak256(ethers.toUtf8Bytes("k1"));
    await expect(
      reg.recordReceipt("r-104", "dev-4", "DEVICE", "op-1", keysHash, "scrap", 1783000000, ethers.ZeroHash)
    ).to.be.revertedWith("empty receipt hash");
  });
});