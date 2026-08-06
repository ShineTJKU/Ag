// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import "@openzeppelin/contracts/access/AccessControl.sol";

/// @title DigitalKeyGovernanceRegistry
/// @notice On-chain finality anchor for the WP5 digital-key governance engine
///         (04 §WP5 / 06 V-DIGITAL-KEY, CR-AT-009 APPROVED). It vouches for the
///         deterministic grant / lease / use-slot / receipt hashes produced by
///         packages/digitalkey, so a cross-subject auditor can rely on the chain
///         as the trust anchor for digital-key authorization and settlement
///         terminal events.
///
/// @dev This is a NEW contract (per ADR-AT-008 per-contract choice, no proxy);
///      it COMPLEMENTS the legacy DigitalKeyRegistry (persistent key issuance)
///      without touching it. CRITICAL: the chain is a trust ANCHOR, NOT an
///      authentication substitute — authentication/verification happens
///      off-chain in packages/digitalkey; this registry only vouches finality /
///      immutability of grant/lease/useslot/receipt hashes.
///
///      Receipts enforce the dual-receipt rule on-chain: the same slot may carry
///      at most one START_RECEIPT and one END_RECEIPT. A single-end receipt never
///      settles the slot; only the presence of BOTH kinds constitutes settlement,
///      and a duplicate of a kind is rejected.
contract DigitalKeyGovernanceRegistry is AccessControl {
    bytes32 public constant GOVERNANCE_ROLE = keccak256("GOVERNANCE_ROLE");
    bytes32 public constant OPERATOR_ROLE = keccak256("OPERATOR_ROLE");

    struct AnchorRecord {
        string kind;          // GRANT | LEASE | USESLOT | RECEIPT
        string objectId;      // lease_id / slot_id (0x64 hex)
        string vehicleId;     // 0x64
        string deviceId;      // device binding id / grantee id (0x64)
        string trustDecisionSnapshotId; // referenced decision (0x64), for leases
        bytes32 objectHash;   // deterministic hash of the object (packages/digitalkey)
        uint256 anchoredAt;   // block.timestamp
        bool revoked;
    }

    mapping(bytes32 => AnchorRecord) private anchors;
    bytes32[] private anchorKeys;

    event GovernanceAnchored(
        string kind,
        string indexed objectId,
        string vehicleId,
        bytes32 objectHash,
        uint256 blockNumber
    );

    constructor() {
        _grantRole(DEFAULT_ADMIN_ROLE, msg.sender);
        _grantRole(GOVERNANCE_ROLE, msg.sender);
        _grantRole(OPERATOR_ROLE, msg.sender);
    }

    /// @notice Anchor a grant.
    function anchorGrant(
        string calldata grantId,
        string calldata vehicleId,
        string calldata deviceId,
        bytes32 objectHash
    ) external onlyRole(OPERATOR_ROLE) {
        _anchor("GRANT", grantId, vehicleId, deviceId, "", objectHash);
    }

    /// @notice Anchor a lease that REFERENCES a TrustDecisionSnapshot.
    function anchorLease(
        string calldata leaseId,
        string calldata vehicleId,
        string calldata deviceId,
        string calldata decisionSnapshotId,
        bytes32 objectHash
    ) external onlyRole(OPERATOR_ROLE) {
        _anchor("LEASE", leaseId, vehicleId, deviceId, decisionSnapshotId, objectHash);
    }

    /// @notice Anchor a use-slot that was opened AND claimed (dual-ended).
    function anchorUseSlot(
        string calldata slotId,
        string calldata vehicleId,
        string calldata deviceId,
        bytes32 objectHash
    ) external onlyRole(OPERATOR_ROLE) {
        _anchor("USESLOT", slotId, vehicleId, deviceId, "", objectHash);
    }

    /// @notice Anchor a single-end receipt. A slot does NOT settle until BOTH a
    ///         START_RECEIPT and an END_RECEIPT have been anchored; the registry
    ///         rejects a second receipt of the same kind for the same slot.
    function anchorReceipt(
        string calldata slotId,
        string calldata kind,
        string calldata deviceId,
        bytes32 objectHash
    ) external onlyRole(OPERATOR_ROLE) {
        require(
            keccak256(bytes(kind)) == keccak256(bytes("START_RECEIPT")) ||
                keccak256(bytes(kind)) == keccak256(bytes("END_RECEIPT")),
            "invalid receipt kind"
        );
        bytes32 anchorKey = keccak256(abi.encodePacked("RECEIPT", kind, slotId));
        require(anchors[anchorKey].objectHash == bytes32(0), "receipt kind already anchored for slot");
        AnchorRecord storage a = anchors[anchorKey];
        a.kind = "RECEIPT";
        a.objectId = slotId;
        a.vehicleId = "";
        a.deviceId = deviceId;
        a.trustDecisionSnapshotId = "";
        a.objectHash = objectHash;
        a.anchoredAt = block.timestamp;
        anchorKeys.push(anchorKey);
        emit GovernanceAnchored("RECEIPT", slotId, "", objectHash, block.number);
    }

    // --- internal -----------------------------------------------------------

    function _anchor(
        string memory kind,
        string memory objectId,
        string memory vehicleId,
        string memory deviceId,
        string memory decisionSnapshotId,
        bytes32 objectHash
    ) internal {
        require(bytes(objectId).length > 0 && bytes(objectId).length <= 128, "invalid object id");
        require(bytes(kind).length > 0 && bytes(kind).length <= 16, "invalid kind");
        require(objectHash != bytes32(0), "empty object hash");
        bytes32 anchorKey = keccak256(abi.encodePacked(kind, objectId));
        require(anchors[anchorKey].objectHash == bytes32(0), "anchor already exists");
        AnchorRecord storage a = anchors[anchorKey];
        a.kind = kind;
        a.objectId = objectId;
        a.vehicleId = vehicleId;
        a.deviceId = deviceId;
        a.trustDecisionSnapshotId = decisionSnapshotId;
        a.objectHash = objectHash;
        a.anchoredAt = block.timestamp;
        anchorKeys.push(anchorKey);
        emit GovernanceAnchored(kind, objectId, vehicleId, objectHash, block.number);
    }

    /// @notice Read a governance anchor by (kind, objectId).
    function getAnchor(string calldata kind, string calldata objectId)
        external
        view
        returns (
            string memory outKind,
            string memory vehicleId,
            string memory deviceId,
            string memory decisionSnapshotId,
            bytes32 objectHash,
            uint256 anchoredAt,
            bool revoked
        )
    {
        bytes32 anchorKey = keccak256(abi.encodePacked(kind, objectId));
        AnchorRecord memory a = anchors[anchorKey];
        require(a.objectHash != bytes32(0), "anchor not found");
        return (a.kind, a.vehicleId, a.deviceId, a.trustDecisionSnapshotId, a.objectHash, a.anchoredAt, a.revoked);
    }

    /// @notice Read a receipt anchor by (slotId, kind). Both ends of the pair
    ///         are independently auditable.
    function getReceiptAnchor(string calldata slotId, string calldata kind)
        external
        view
        returns (
            string memory deviceId,
            bytes32 objectHash,
            uint256 anchoredAt,
            bool revoked
        )
    {
        bytes32 anchorKey = keccak256(abi.encodePacked("RECEIPT", kind, slotId));
        AnchorRecord memory a = anchors[anchorKey];
        require(a.objectHash != bytes32(0), "anchor not found");
        return (a.deviceId, a.objectHash, a.anchoredAt, a.revoked);
    }

    /// @notice Returns a slice of anchored object keys (pagination guard).
    function getAnchorKeys(uint256 offset, uint256 limit) external view returns (bytes32[] memory) {
        require(offset < anchorKeys.length, "offset out of bounds");
        uint256 effective = (offset + limit > anchorKeys.length) ? (anchorKeys.length - offset) : limit;
        bytes32[] memory result = new bytes32[](effective);
        for (uint256 i = 0; i < effective; i++) {
            result[i] = anchorKeys[offset + i];
        }
        return result;
    }

    function getAnchorCount() external view returns (uint256) {
        return anchorKeys.length;
    }

    /// @notice Flags an anchor as revoked (binding error). Rows are NOT deleted
    ///         (append-only audit); only the revoked flag flips.
    function markAnchorRevoked(string calldata kind, string calldata objectId)
        external
        onlyRole(GOVERNANCE_ROLE)
    {
        bytes32 anchorKey = keccak256(abi.encodePacked(kind, objectId));
        require(anchors[anchorKey].objectHash != bytes32(0), "anchor not found");
        anchors[anchorKey].revoked = true;
    }
}