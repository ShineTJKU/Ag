const { expect } = require("chai");
const { ethers } = require("hardhat");

// V-TRUST on-chain finality anchor tests (WP3).
// The TrustGovernanceRegistry vouches TrustDecisionSnapshot hashes (from
// packages/trust MakeTrustDecision / AnchorPayload) and finalizes TrustEvent
// anchors. The chain is a trust anchor, NOT an authentication substitute.

describe("TrustGovernanceRegistry (V-TRUST on-chain anchor)", function () {
  let reg, stranger, gov;

  beforeEach(async function () {
    const F = await ethers.getContractFactory("TrustGovernanceRegistry");
    reg = await F.deploy();
    const signers = await ethers.getSigners();
    stranger = signers[1];
    gov = signers[2];
  });

  it("vouches a decision snapshot and stores it auditable with a real block number", async function () {
    const decId = ethers.keccak256(ethers.toUtf8Bytes("decision-1"));
    const opId = ethers.keccak256(ethers.toUtf8Bytes("op-1"));
    const subj = ethers.keccak256(ethers.toUtf8Bytes("subject-1"));
    const decision = ethers.keccak256(ethers.toUtf8Bytes("ALLOW_WITH_LIMITS"));
    const profileRoot = ethers.keccak256(ethers.toUtf8Bytes("profile-root"));
    const snap = ethers.keccak256(ethers.toUtf8Bytes("snapshot-hash"));

    const startBlock = await ethers.provider.getBlockNumber();
    const tx = await reg.vouchDecision(decId, opId, subj, decision, 40, profileRoot, snap, 1783000000);
    await tx.wait();

    const events = await reg.queryFilter(reg.filters.DecisionVouched(), startBlock);
    expect(events.length).to.be.greaterThan(0);
    expect(events[0].args.snapshotHash).to.equal(snap);
    expect(Number(events[0].args.blockNumber)).to.be.greaterThan(0);

    const d = await reg.getDecision(decId);
    expect(d.subjectId).to.equal(subj);
    expect(d.decision).to.equal(decision);
    expect(d.snapshotHash).to.equal(snap);
    expect(Number(d.contextualRisk)).to.equal(40);
  });

  it("is append-only: a duplicate decision id is rejected", async function () {
    const subjD = ethers.keccak256(ethers.toUtf8Bytes("subj-dup"));
    const decD = ethers.keccak256(ethers.toUtf8Bytes("ALLOW"));
    const decId = ethers.keccak256(ethers.toUtf8Bytes("decision-dup"));
    const snap = ethers.keccak256(ethers.toUtf8Bytes("snap"));
    await reg.vouchDecision(decId, ethers.ZeroHash, subjD, decD, 0, ethers.ZeroHash, snap, 0);
    await expect(
      reg.vouchDecision(decId, ethers.ZeroHash, subjD, decD, 0, ethers.ZeroHash, snap, 0)
    ).to.be.revertedWith("decision already vouched");
  });

  it("rejects an empty snapshot hash (fail-closed anchoring)", async function () {
    const decId = ethers.keccak256(ethers.toUtf8Bytes("decision-3"));
    await expect(
      reg.vouchDecision(decId, ethers.ZeroHash, ethers.keccak256(ethers.toUtf8Bytes("s")), ethers.keccak256(ethers.toUtf8Bytes("DENY")), 0, ethers.ZeroHash, ethers.ZeroHash, 0)
    ).to.be.revertedWith("empty snapshot hash");
  });

  it("anchors a finalized trust event with a real block number", async function () {
    const evId = ethers.keccak256(ethers.toUtf8Bytes("event-1"));
    const subj = ethers.keccak256(ethers.toUtf8Bytes("subject-1"));
    const finalRoot = ethers.keccak256(ethers.toUtf8Bytes("final-root"));
    const tx = await reg.anchorFinalizedEvent(evId, subj, finalRoot);
    await tx.wait();
    const a = await reg.getEventAnchor(evId);
    expect(a.subjectId).to.equal(subj);
    expect(a.finalizedDecisionRoot).to.equal(finalRoot);
  });

  it("governance can flag a decision revoked without deleting the audit row", async function () {
    const decId = ethers.keccak256(ethers.toUtf8Bytes("decision-4"));
    const snap = ethers.keccak256(ethers.toUtf8Bytes("snap4"));
    await reg.vouchDecision(decId, ethers.ZeroHash, ethers.keccak256(ethers.toUtf8Bytes("s4")), ethers.keccak256(ethers.toUtf8Bytes("FREEZE")), 0, ethers.ZeroHash, snap, 0);
    await reg.markDecisionRevoked(decId);
    const d = await reg.getDecision(decId);
    expect(d.revoked).to.equal(true);
    // row still present (append-only audit)
    expect(Number(await reg.getDecisionCount())).to.be.greaterThan(0);
  });

  it("a non-operator cannot vouch a decision (RBAC gate)", async function () {
    const decId = ethers.keccak256(ethers.toUtf8Bytes("decision-5"));
    const snap = ethers.keccak256(ethers.toUtf8Bytes("snap5"));
    await expect(
      reg.connect(stranger).vouchDecision(decId, ethers.ZeroHash, ethers.keccak256(ethers.toUtf8Bytes("s5")), ethers.keccak256(ethers.toUtf8Bytes("ALLOW")), 0, ethers.ZeroHash, snap, 0)
    ).to.be.reverted; // AccessControl onlyRole(OPERATOR_ROLE)
  });

  it("rejects a contextual risk outside 0..255", async function () {
    const decId = ethers.keccak256(ethers.toUtf8Bytes("decision-6"));
    const snap = ethers.keccak256(ethers.toUtf8Bytes("snap6"));
    await expect(
      reg.vouchDecision(decId, ethers.ZeroHash, ethers.keccak256(ethers.toUtf8Bytes("s")), ethers.keccak256(ethers.toUtf8Bytes("ALLOW")), 256, ethers.ZeroHash, snap, 0)
    ).to.be.revertedWith("risk out of range");
  });
});