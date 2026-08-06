const { expect } = require("chai");
const { ethers } = require("hardhat");

// WP8 on-chain upgrade governance tests (04 §WP8 / 06 V-CONTRACT-MIGRATION).
// ContractUpgradeProposal models a per-contract upgrade proposal with explicit
// target + strategy (NO default proxy), storage-layout hashing (shadow read),
// timelock, pause, state migration root, rollback, and old-write-entry closure.

describe("ContractUpgradeProposal (V-CONTRACT-MIGRATION)", function () {
  const DELAY = 60;

  let up, stranger, target;

  beforeEach(async function () {
    const F = await ethers.getContractFactory("ContractUpgradeProposal");
    up = await F.deploy(DELAY);
    const signers = await ethers.getSigners();
    stranger = signers[1];
    target = signers[2].address;
    await up.setAdminTarget(target, true);
  });

  async function plan(seed, root) {
    const lh = await up.computeLayoutHash(ethers.keccak256(ethers.toUtf8Bytes(seed)), [ethers.keccak256(ethers.toUtf8Bytes("uint256"))]);
    const startBlock = await ethers.provider.getBlockNumber();
    await (await up.planUpgrade(target, stranger.address, 1, lh, root)).wait();
    const evs = await up.queryFilter(up.filters.ProposalPlanned(), startBlock);
    return { pid: evs[evs.length - 1].args.proposalId, lh };
  }

  async function fastForward(seconds) {
    await ethers.provider.send("evm_increaseTime", [seconds]);
    await ethers.provider.send("evm_mine", []);
  }

  it("plans an explicit per-contract proposal (explicit target + strategy, no blind proxy)", async function () {
    const root = ethers.keccak256(ethers.toUtf8Bytes("state-root-A"));
    const { pid, lh } = await plan("vehicle-binding", root);
    const p = await up.getProposal(pid);
    expect(p.target).to.equal(target);
    expect(Number(p.strategy)).to.equal(1); // REPLACE_AND_MIGRATE, not NONE
    expect(p.storageLayoutHash).to.equal(lh);
    expect(p.stateRoot).to.equal(root);
    expect(Number(p.plannedAt)).to.be.greaterThan(0);
  });

  it("rejects a proposal with the default NONE strategy (explicit selection required)", async function () {
    await expect(
      up.planUpgrade(target, stranger.address, 0, ethers.keccak256(ethers.toUtf8Bytes("lh")), ethers.keccak256(ethers.toUtf8Bytes("r")))
    ).to.be.revertedWith("explicit strategy required");
  });

  it("rejects an unregistered (non-admin) target (access-controlled target selection)", async function () {
    await expect(
      up.planUpgrade(stranger.address, stranger.address, 1, ethers.keccak256(ethers.toUtf8Bytes("lh")), ethers.keccak256(ethers.toUtf8Bytes("r")))
    ).to.be.revertedWith("target not registered admin contract");
  });

  it("a non-governance account cannot plan an upgrade (access control)", async function () {
    await expect(
      up.connect(stranger).planUpgrade(target, stranger.address, 1, ethers.keccak256(ethers.toUtf8Bytes("lh")), ethers.keccak256(ethers.toUtf8Bytes("r")))
    ).to.be.reverted;
  });

  it("cannot execute before the timelock elapses", async function () {
    const { pid } = await plan("tl", ethers.keccak256(ethers.toUtf8Bytes("r")));
    await expect(up.executeProposal(pid)).to.be.revertedWith("timelock not elapsed");
  });

  it("executes after the timelock and closes the old write entry (state migration root)", async function () {
    const { pid, lh } = await plan("exec", ethers.keccak256(ethers.toUtf8Bytes("post-migration-root")));
    await fastForward(DELAY + 1);
    const startBlock = await ethers.provider.getBlockNumber();
    await (await up.executeProposal(pid)).wait();
    const evs = await up.queryFilter(up.filters.ProposalExecuted(), startBlock);
    expect(evs.length).to.be.greaterThan(0);
    const p = await up.getProposal(pid);
    expect(p.executed).to.equal(true);
    expect(Number(p.executedAt)).to.be.greaterThan(0);
    expect(await up.legacyWriterClosed(lh)).to.equal(true);
    const inv = await up.invariantHold();
    expect(inv.ok).to.equal(true);
    expect(Number(inv.executedCount)).to.equal(1);
  });

  it("a non-governance account cannot execute (access control)", async function () {
    const { pid } = await plan("exec2", ethers.keccak256(ethers.toUtf8Bytes("r")));
    await fastForward(DELAY + 1);
    await expect(up.connect(stranger).executeProposal(pid)).to.be.reverted;
  });

  it("pause blocks planning, unpause restores (pause)", async function () {
    await (await up.pause()).wait();
    await expect(
      up.planUpgrade(target, stranger.address, 1, ethers.keccak256(ethers.toUtf8Bytes("lh")), ethers.keccak256(ethers.toUtf8Bytes("r")))
    ).to.be.reverted;
    await (await up.unpause()).wait();
    await expect(
      up.planUpgrade(target, stranger.address, 1, ethers.keccak256(ethers.toUtf8Bytes("lh")), ethers.keccak256(ethers.toUtf8Bytes("r")))
    ).to.not.be.reverted;
  });

  it("a proposal id is deterministic and unique per target sequence (no collision)", async function () {
    const p1 = await plan("unique-1", ethers.keccak256(ethers.toUtf8Bytes("r1")));
    const p2 = await plan("unique-2", ethers.keccak256(ethers.toUtf8Bytes("r2")));
    expect(p1.pid).to.not.equal(p2.pid);
    expect(Number(await up.proposalCount())).to.equal(2);
  });

  it("rollback restores a prior state root within the window (rollback)", async function () {
    const { pid } = await plan("rb", ethers.keccak256(ethers.toUtf8Bytes("root-A")));
    await fastForward(DELAY + 1);
    await (await up.executeProposal(pid)).wait();
    const restored = ethers.keccak256(ethers.toUtf8Bytes("root-pre-upgrade"));
    const startBlock = await ethers.provider.getBlockNumber();
    await (await up.revertProposal(pid, restored)).wait();
    const evs = await up.queryFilter(up.filters.ProposalReverted(), startBlock);
    expect(evs.length).to.be.greaterThan(0);
    expect(evs[0].args.restoredRoot).to.equal(restored);
    const p = await up.getProposal(pid);
    expect(p.reverted).to.equal(true);
    expect(p.stateRoot).to.equal(restored);
  });

  it("rollback window expires and blocks late revert (rollback)", async function () {
    const { pid } = await plan("rbwind", ethers.keccak256(ethers.toUtf8Bytes("r")));
    await fastForward(DELAY + 1);
    await (await up.executeProposal(pid)).wait();
    await fastForward(3 * DELAY + 2);
    await expect(
      up.revertProposal(pid, ethers.keccak256(ethers.toUtf8Bytes("late")))
    ).to.be.revertedWith("rollback window expired");
  });

  it("closeLegacyWriter is access-controlled and idempotent-guarded", async function () {
    const lh = ethers.keccak256(ethers.toUtf8Bytes("legacy-layout"));
    await expect(up.connect(stranger).closeLegacyWriter(lh)).to.be.reverted;
    await (await up.closeLegacyWriter(lh)).wait();
    expect(await up.legacyWriterClosed(lh)).to.equal(true);
    await expect(up.closeLegacyWriter(lh)).to.be.revertedWith("already closed");
  });

  it("shadow-read layout hash is deterministic and recomputable (shadow read)", async function () {
    const seed = ethers.keccak256(ethers.toUtf8Bytes("binding-slot"));
    const types = [
      ethers.keccak256(ethers.toUtf8Bytes("address")),
      ethers.keccak256(ethers.toUtf8Bytes("uint256")),
      ethers.keccak256(ethers.toUtf8Bytes("bytes32")),
    ];
    const h1 = await up.computeLayoutHash(seed, types);
    const h2 = await up.computeLayoutHash(seed, types);
    expect(h1).to.equal(h2);
    const h3 = await up.computeLayoutHash(seed, types.slice(0, 2));
    expect(h3).to.not.equal(h1);
  });
});