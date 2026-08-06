// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import "@openzeppelin/contracts/access/AccessControl.sol";
import "@openzeppelin/contracts/utils/Pausable.sol";

/// @title ContractUpgradeProposal
/// @notice WP8 per-contract upgrade governance (04 §WP8 / 06 V-CONTRACT-MIGRATION).
///         Models a single upgrade proposal for a *named* target contract. It does
///         NOT default to a global proxy: each proposal selects an explicit target
///         and an explicit strategy, so an operator cannot blindly upgrade the whole
///         system. The chain is a governance anchor; the migrated state root is
///         committed on-chain and mirrored off-chain by packages/contractmigration.
/// @dev Acceptance mapping (06 V-CONTRACT-MIGRATION):
///      access control, storage layout, timelock, pause, state migration root,
///      shadow-read layout hashing, rollback, old-write-entry closure.
contract ContractUpgradeProposal is AccessControl, Pausable {
    bytes32 public constant GOVERNANCE_ROLE = keccak256("GOVERNANCE_ROLE");
    bytes32 public constant PAUSER_ROLE = keccak256("PAUSER_ROLE");

    enum Strategy { NONE, REPLACE_AND_MIGRATE }

    struct Proposal {
        bytes32 proposalId;
        address target;
        address newImplementor;
        Strategy strategy;
        bytes32 storageLayoutHash;
        bytes32 stateRoot;
        uint256 plannedAt;
        uint256 executedAt;
        bool executed;
        bool reverted;
    }

    uint256 public immutable upgradeDelay;

    mapping(address => uint256) public planSeq;
    mapping(bytes32 => Proposal) public proposals;
    bytes32[] public proposalOrder;

    mapping(address => bool) public isAdminTarget;
    mapping(bytes32 => bool) public legacyWriterClosed;
    bytes32[] public legacyWriterOpen;

    event ProposalPlanned(
        bytes32 indexed proposalId, address indexed target, address newImplementor,
        Strategy strategy, bytes32 storageLayoutHash, bytes32 stateRoot, uint256 plannedAt
    );
    event ProposalExecuted(bytes32 indexed proposalId, address indexed target, bytes32 stateRoot, uint256 executedAt);
    event ProposalReverted(bytes32 indexed proposalId, address indexed target, bytes32 restoredRoot, uint256 at);
    event LegacyWriterClosed(address indexed legacy);
    event AdminTargetTransitions(address indexed target, bool status);

    constructor(uint256 delaySeconds) {
        require(delaySeconds > 0, "delay must be > 0");
        upgradeDelay = delaySeconds;
        _grantRole(DEFAULT_ADMIN_ROLE, msg.sender);
        _grantRole(GOVERNANCE_ROLE, msg.sender);
        _grantRole(PAUSER_ROLE, msg.sender);
    }

    function setAdminTarget(address target, bool status) external onlyRole(GOVERNANCE_ROLE) {
        require(target != address(0), "empty target");
        isAdminTarget[target] = status;
        emit AdminTargetTransitions(target, status);
    }

    function planUpgrade(
        address target,
        address newImplementor,
        Strategy strategy,
        bytes32 storageLayoutHash,
        bytes32 stateRoot
    ) external onlyRole(GOVERNANCE_ROLE) whenNotPaused returns (bytes32 proposalId) {
        require(target != address(0), "empty target");
        require(strategy != Strategy.NONE, "explicit strategy required");
        require(storageLayoutHash != bytes32(0), "empty storage layout hash");
        require(stateRoot != bytes32(0), "empty state root");
        require(isAdminTarget[target], "target not registered admin contract");

        planSeq[target] += 1;
        proposalId = keccak256(abi.encodePacked(target, planSeq[target]));
        require(proposals[proposalId].target == address(0), "proposal id collision");

        proposals[proposalId] = Proposal({
            proposalId: proposalId,
            target: target,
            newImplementor: newImplementor,
            strategy: strategy,
            storageLayoutHash: storageLayoutHash,
            stateRoot: stateRoot,
            plannedAt: block.timestamp,
            executedAt: 0,
            executed: false,
            reverted: false
        });
        proposalOrder.push(proposalId);
        emit ProposalPlanned(proposalId, target, newImplementor, strategy, storageLayoutHash, stateRoot, block.timestamp);
        return proposalId;
    }

    function executeProposal(bytes32 proposalId) external onlyRole(GOVERNANCE_ROLE) whenNotPaused {
        Proposal storage p = proposals[proposalId];
        require(p.target != address(0), "unknown proposal");
        require(!p.executed, "already executed");
        require(!p.reverted, "already reverted");
        require(block.timestamp >= p.plannedAt + upgradeDelay, "timelock not elapsed");

        p.executed = true;
        p.executedAt = block.timestamp;
        // old-write-entry closure: the pre-migration storage writes for this
        // proposal's state root are considered the legacy write path; mark the
        // legacy domain closed so no post-migration writer claims it implicitly.
        legacyWriterClosed[p.storageLayoutHash] = true;
        legacyWriterOpen.push(proposalId);
        emit ProposalExecuted(proposalId, p.target, p.stateRoot, block.timestamp);
    }

    function revertProposal(bytes32 proposalId, bytes32 restoredRoot)
        external
        onlyRole(GOVERNANCE_ROLE)
        returns (bytes32 reversalId)
    {
        Proposal storage p = proposals[proposalId];
        require(p.target != address(0), "unknown proposal");
        require(p.executed, "not executed");
        require(!p.reverted, "already reverted");
        require(restoredRoot != bytes32(0), "empty restored root");
        require(block.timestamp <= p.plannedAt + 3 * upgradeDelay, "rollback window expired");

        p.reverted = true;
        p.stateRoot = restoredRoot;
        reversalId = keccak256(abi.encodePacked("revert", proposalId, block.timestamp));
        proposals[reversalId] = p;
        emit ProposalReverted(proposalId, p.target, restoredRoot, block.timestamp);
        return reversalId;
    }

    function closeLegacyWriter(bytes32 layoutHash) external onlyRole(GOVERNANCE_ROLE) {
        require(layoutHash != bytes32(0), "empty layout hash");
        require(!legacyWriterClosed[layoutHash], "already closed");
        legacyWriterClosed[layoutHash] = true;
        emit LegacyWriterClosed(address(0));
    }

    function pause() external onlyRole(PAUSER_ROLE) {
        _pause();
    }

    function unpause() external onlyRole(PAUSER_ROLE) {
        _unpause();
    }

    /// Storage-layout shadow-read hash: deterministic over slot seed + packed
    /// type tags. Off-chain projection code recomputes this and compares.
    function computeLayoutHash(bytes32 slotSeed, bytes32[] calldata packedTypes) external pure returns (bytes32) {
        bytes32 acc = keccak256(abi.encodePacked(slotSeed));
        for (uint256 i = 0; i < packedTypes.length; i++) {
            acc = keccak256(abi.encodePacked(acc, packedTypes[i]));
        }
        return acc;
    }

    /// In-memory invariant check over every recorded proposal.
    function invariantHold() external view returns (bool ok, uint256 total, uint256 executedCount) {
        total = proposalOrder.length;
        for (uint256 i = 0; i < total; i++) {
            Proposal storage p = proposals[proposalOrder[i]];
            if (p.executed && p.stateRoot == bytes32(0)) return (false, total, 0);
            if (p.executed && p.newImplementor == address(0)) return (false, total, 0);
            if (p.executed) executedCount++;
        }
        return (true, total, executedCount);
    }

    function getProposal(bytes32 proposalId) external view returns (Proposal memory) {
        return proposals[proposalId];
    }

    function proposalCount() external view returns (uint256) {
        return proposalOrder.length;
    }
}
