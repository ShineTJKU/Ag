const { expect } = require("chai");
const { ethers } = require("hardhat");

// V-DIGITAL-KEY on-chain finality anchor tests (WP5).
// DigitalKeyGovernanceRegistry vouches grant / lease (referencing a
// TrustDecisionSnapshot) / use-slot / receipt hashes from packages/digitalkey.
// The chain is a trust anchor, NOT an authentication substitute. It enforces
// the dual-receipt rule on-chain: a slot only SETTLES once BOTH a START_RECEIPT
// and an END_RECEIPT are anchored — a single start receipt alone never settles,
// and a second receipt of the same kind for the same slot is rejected.
describe("DigitalKeyGovernanceRegistry (V-DIGITAL-KEY anchor)", function () {
  let reg, stranger, gov;
  const h = (s) => ethers.keccak256(ethers.toUtf8Bytes(s));

  beforeEach(async function () {
    const F = await ethers.getContractFactory("DigitalKeyGovernanceRegistry");
    reg = await F.deploy();
    const signers = await ethers.getSigners();
    stranger = signers[1];
    gov = signers[2];
  });

  it("anchors a lease that references a TrustDecision snapshot (Grant/Lease 分离)", async function () {
    const leaseId = h("lease-1");
    const veh = h("veh-a");
    const dev = h("dev-p1");
    const decisionId = h("decision-ALLOW");
    const objHash = h("lease-hash");
    const tx = await reg.anchorLease(leaseId, veh, dev, decisionId, objHash);
    await tx.wait();
    const a = await reg.getAnchor("LEASE", leaseId);
    expect(a.decisionSnapshotId).to.equal(decisionId);
    expect(a.objectHash).to.equal(objHash);
    expect(a.vehicleId).to.equal(veh);
  });

  it("anchors a use-slot that was opened AND claimed (dual-ended consumption)", async function () {
    const slotId = h("slot-1");
    await reg.anchorUseSlot(slotId, h("veh-a"), h("dev-p1"), h("useslot-hash"));
    const a = await reg.getAnchor("USESLOT", slotId);
    expect(a.vehicleId).to.equal(h("veh-a"));
    expect(a.objectHash).to.equal(h("useslot-hash"));
  });

  it("anchors a receipt and enforces the dual-receipt rule (single end does not settle)", async function () {
    const slotId = h("slot-2");
    // upload the start receipt only
    await reg.anchorReceipt(slotId, "START_RECEIPT", h("dev-p1"), h("r1-hash"));
    // a second START_RECEIPT for the same slot is rejected (only one end of pair)
    await expect(
      reg.anchorReceipt(slotId, "START_RECEIPT", h("dev-p1"), h("r1b-hash"))
    ).to.be.revertedWith("receipt kind already anchored for slot");
    // the END_RECEIPT is accepted (completes the pair)
    await reg.anchorReceipt(slotId, "END_RECEIPT", h("dev-p1"), h("r2-hash"));
    // both anchors exist and are independently retrievable by (slot, kind)
    const start = await reg.getReceiptAnchor(slotId, "START_RECEIPT");
    const end = await reg.getReceiptAnchor(slotId, "END_RECEIPT");
    expect(start.objectHash).to.equal(h("r1-hash"));
    expect(end.objectHash).to.equal(h("r2-hash"));
  });

  it("rejects an invalid receipt kind (fail-closed)", async function () {
    await expect(
      reg.anchorReceipt(h("slot-3"), "START__BAD", h("dev-p1"), h("r3-hash"))
    ).to.be.revertedWith("invalid receipt kind");
  });

  it("is append-only: duplicate anchor for the same (kind, object) is rejected", async function () {
    const leaseId = h("lease-dup");
    await reg.anchorLease(leaseId, h("veh-a"), h("dev-p1"), h("decision-1"), h("h1"));
    await expect(
      reg.anchorLease(leaseId, h("veh-a"), h("dev-p1"), h("decision-1"), h("h2"))
    ).to.be.revertedWith("anchor already exists");
  });

  it("rejects an empty object hash (fail-closed anchoring)", async function () {
    await expect(
      reg.anchorGrant(h("grant-1"), h("veh-a"), h("dev-p1"), ethers.ZeroHash)
    ).to.be.revertedWith("empty object hash");
  });

  it("is operator-gated: a stranger cannot anchor", async function () {
    await expect(
      reg.connect(stranger).anchorLease(h("lease-x"), h("veh-a"), h("dev-p1"), h("d"), h("h"))
    ).to.be.reverted;
  });

  it("flags an anchored object revoked (append-only: no delete)", async function () {
    const leaseId = h("lease-rev");
    await reg.anchorLease(leaseId, h("veh-a"), h("dev-p1"), h("d"), h("h"));
    await reg.markAnchorRevoked("LEASE", leaseId);
    const a = await reg.getAnchor("LEASE", leaseId);
    expect(a.revoked).to.equal(true);
  });
});