// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import "@openzeppelin/contracts/access/AccessControl.sol";

/// @title TrustGovernanceRegistry
/// @notice On-chain finality anchor for WP3 public Trust deterministic
///         governance (04 §WP3 / 06 V-TRUST). It vouches for the exact
///         TrustDecisionSnapshot hash produced by packages/trust
///         (MakeTrustDecision / AnchorPayload) and for a TrustEvent finality
///         anchor. The registry is append-only: once a decision snapshot or
///         event is vouched it cannot be modified or removed, so a cross-subject
///         auditor can rely on the chain as the trust anchor for high-risk
///         authorizations and finalized trust evidence.
///
/// @dev This is a NEW contract (per ADR-AT-008 per-contract choice, no proxy).
///      CRITICAL: the chain is a trust ANCHOR, NOT an authentication substitute.
///      Authentication/verification happens off-chain in packages/trust; the
///      registry only vouches finality/immutability of the deterministic
///      snapshot/evidence hashes (unique, append-only, role-gated).
contract TrustGovernanceRegistry is AccessControl {
    bytes32 public constant GOVERNANCE_ROLE = keccak256("GOVERNANCE_ROLE");
    bytes32 public constant OPERATOR_ROLE = keccak256("OPERATOR_ROLE");

    struct DecisionRecord {
        bytes32 trustDecisionId;    // deterministic (operation, subject) id
        bytes32 operationId;
        bytes32 subjectId;
        bytes32 decision;           // keccak256("ALLOW"/"DENY"/"FREEZE"/...)
        uint256 contextualRisk;     // 0..255
        bytes32 profileRoot;        // trust_profile_version_root
        bytes32 snapshotHash;       // deterministic snapshot digest
        uint256 validUntil;         // unix seconds
        bool revoked;
    }

    struct EventAnchorRecord {
        bytes32 trustEventId;
        bytes32 subjectId;
        bytes32 finalizedDecisionRoot; // hash of finalized decision/evidence
        uint256 finalizedAt;
        bool revoked;
    }

    mapping(bytes32 => DecisionRecord) private decisions;
    bytes32[] private decisionIds;

    mapping(bytes32 => EventAnchorRecord) private eventAnchors;
    bytes32[] private eventAnchorIds;

    event DecisionVouched(
        bytes32 indexed trustDecisionId,
        bytes32 subjectId,
        bytes32 decision,
        bytes32 snapshotHash,
        uint256 blockNumber
    );
    event EventFinalized(
        bytes32 indexed trustEventId,
        bytes32 subjectId,
        bytes32 finalizedDecisionRoot,
        uint256 blockNumber
    );

    constructor() {
        _grantRole(DEFAULT_ADMIN_ROLE, msg.sender);
        _grantRole(GOVERNANCE_ROLE, msg.sender);
        _grantRole(OPERATOR_ROLE, msg.sender);
    }

    /// @notice Vouch a frozen TrustDecisionSnapshot (high-risk authorization).
    /// @dev Requires OPERATOR_ROLE. Idempotency guard: the same snapshot_hash
    ///      defers a duplicate vouch (deterministic recompute yields the same
    ///      hash, so a re-settlement is idempotent). Append-only: once stored,
    ///      the record is immutable except the revoked flag.
    function vouchDecision(
        bytes32 trustDecisionId,
        bytes32 operationId,
        bytes32 subjectId,
        bytes32 decision,
        uint256 contextualRisk,
        bytes32 profileRoot,
        bytes32 snapshotHash,
        uint256 validUntil
    ) external onlyRole(OPERATOR_ROLE) {
        require(trustDecisionId != bytes32(0), "empty decision id");
        require(subjectId != bytes32(0), "empty subject id");
        require(decision != bytes32(0), "empty decision");
        require(snapshotHash != bytes32(0), "empty snapshot hash");
        require(contextualRisk <= 255, "risk out of range");
        require(decisions[trustDecisionId].trustDecisionId == bytes32(0), "decision already vouched");

        decisions[trustDecisionId] = DecisionRecord(
            trustDecisionId,
            operationId,
            subjectId,
            decision,
            contextualRisk,
            profileRoot,
            snapshotHash,
            validUntil,
            false
        );
        decisionIds.push(trustDecisionId);

        emit DecisionVouched(trustDecisionId, subjectId, decision, snapshotHash, block.number);
    }

    /// @notice Anchor a finalized TrustEvent (only FINALIZED events score).
    /// @dev Requires OPERATOR_ROLE. The finalizedDecisionRoot is the off-chain
    ///      deterministic hash binding the finality decision.
    function anchorFinalizedEvent(
        bytes32 trustEventId,
        bytes32 subjectId,
        bytes32 finalizedDecisionRoot
    ) external onlyRole(OPERATOR_ROLE) {
        require(trustEventId != bytes32(0), "empty event id");
        require(subjectId != bytes32(0), "empty subject id");
        require(finalizedDecisionRoot != bytes32(0), "empty final root");
        require(eventAnchors[trustEventId].trustEventId == bytes32(0), "event already anchored");

        eventAnchors[trustEventId] = EventAnchorRecord(
            trustEventId,
            subjectId,
            finalizedDecisionRoot,
            block.timestamp,
            false
        );
        eventAnchorIds.push(trustEventId);

        emit EventFinalized(trustEventId, subjectId, finalizedDecisionRoot, block.number);
    }

    /// @notice View a vouched decision snapshot (auditable, read-only).
    function getDecision(bytes32 trustDecisionId)
        external
        view
        returns (
            bytes32 operationId,
            bytes32 subjectId,
            bytes32 decision,
            uint256 contextualRisk,
            bytes32 profileRoot,
            bytes32 snapshotHash,
            uint256 validUntil,
            bool revoked
        )
    {
        DecisionRecord memory d = decisions[trustDecisionId];
        require(d.trustDecisionId != bytes32(0), "decision not found");
        return (d.operationId, d.subjectId, d.decision, d.contextualRisk,
                d.profileRoot, d.snapshotHash, d.validUntil, d.revoked);
    }

    /// @notice View a finalized event anchor.
    function getEventAnchor(bytes32 trustEventId)
        external
        view
        returns (bytes32 subjectId, bytes32 finalizedDecisionRoot, uint256 finalizedAt, bool revoked)
    {
        EventAnchorRecord memory a = eventAnchors[trustEventId];
        require(a.trustEventId != bytes32(0), "event anchor not found");
        return (a.subjectId, a.finalizedDecisionRoot, a.finalizedAt, a.revoked);
    }

    /// @notice Returns a decision id list slice (pagination guard).
    function getDecisionIds(uint256 offset, uint256 limit) external view returns (bytes32[] memory) {
        require(offset < decisionIds.length, "offset out of bounds");
        uint256 effective = (offset + limit > decisionIds.length) ? (decisionIds.length - offset) : limit;
        bytes32[] memory result = new bytes32[](effective);
        for (uint256 i = 0; i < effective; i++) {
            result[i] = decisionIds[offset + i];
        }
        return result;
    }

    function getDecisionCount() external view returns (uint256) {
        return decisionIds.length;
    }

    /// @notice Flags a vouched decision as revoked (e.g. binding error). The
    ///         row is NOT deleted (append-only audit); only the flag flips.
    function markDecisionRevoked(bytes32 trustDecisionId) external onlyRole(GOVERNANCE_ROLE) {
        require(decisions[trustDecisionId].trustDecisionId != bytes32(0), "decision not found");
        decisions[trustDecisionId].revoked = true;
    }
}