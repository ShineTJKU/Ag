// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import "@openzeppelin/contracts/access/AccessControl.sol";

/// @title IdentityLifecycleRegistry
/// @notice On-chain finality anchor for WP2 identity lifecycle receipts
///         (vehicle commissioning, ownership transfer, and key-destruction
///         receipts). The registry is append-only: a receipt, once recorded, is
///         immutable and cannot be modified or removed, so a cross-subject
///         auditor can rely on the chain as the trust anchor for lifecycle
///         terminal events (e.g. KeyDestructionReceipt).
///
/// @dev This is a NEW contract (per ADR-AT-008 per-contract choice, no proxy).
///      It complements the existing EntityIdentityRegistry (identity state)
///      with an audit trail of lifecycle *finality* events. The receipt_hash
///      is the deterministic digest produced by the lifecycle library
///      (packages/lifecycle FinalizeReceipt) so the chain vouches for the
///      exact off-chain receipt.
contract IdentityLifecycleRegistry is AccessControl {
    bytes32 public constant GOVERNANCE_ROLE = keccak256("GOVERNANCE_ROLE");
    bytes32 public constant OPERATOR_ROLE = keccak256("OPERATOR_ROLE");

    struct ReceiptRecord {
        string receiptId;        // stable caller-generated id (immutable key)
        string subjectId;        // device/vehicle/org being terminated
        string subjectKind;      // DEVICE | VEHICLE | ORGANIZATION
        string operatorId;       // governance operator performing the action
        bytes32 destroyedKeysHash; // keccak256 of the destroyed key fingerprints
        string scope;            // reason / scoping note
        uint256 destroyedAt;     // unix seconds (authoritative off-chain time)
        bytes32 receiptHash;     // deterministic lifecycle receipt digest
    }

    mapping(string => ReceiptRecord) private records;
    string[] private receiptIds;

    event LifecycleReceiptRecorded(
        string indexed receiptId,
        string subjectId,
        string subjectKind,
        bytes32 receiptHash,
        uint256 blockNumber
    );
    event LifecycleReceiptRevoked(string indexed receiptId, string reason);

    constructor() {
        _grantRole(DEFAULT_ADMIN_ROLE, msg.sender);
        _grantRole(GOVERNANCE_ROLE, msg.sender);
        _grantRole(OPERATOR_ROLE, msg.sender);
    }

    /// @notice Record a lifecycle finality receipt (e.g. a KeyDestructionReceipt).
    /// @dev Requires OPERATOR_ROLE. idempotency guard: same receipt_id twice is
    ///      rejected (immutable, append-only). destroyedKeysHash is computed
    ///      off-chain as keccak256 of the sorted key list.
    function recordReceipt(
        string calldata receiptId,
        string calldata subjectId,
        string calldata subjectKind,
        string calldata operatorId,
        bytes32 destroyedKeysHash,
        string calldata scope,
        uint256 destroyedAt,
        bytes32 receiptHash
    ) external onlyRole(OPERATOR_ROLE) {
        require(bytes(receiptId).length > 0 && bytes(receiptId).length <= 128, "invalid receipt id");
        require(bytes(subjectId).length > 0 && bytes(subjectId).length <= 128, "invalid subject id");
        require(bytes(subjectKind).length > 0 && bytes(subjectKind).length <= 32, "invalid subject kind");
        require(bytes(operatorId).length > 0 && bytes(operatorId).length <= 128, "invalid operator id");
        require(bytes(records[receiptId].receiptId).length == 0, "receipt already recorded");
        require(receiptHash != bytes32(0), "empty receipt hash");
        require(destroyedKeysHash != bytes32(0), "empty destroyed keys hash");

        records[receiptId] = ReceiptRecord(
            receiptId,
            subjectId,
            subjectKind,
            operatorId,
            destroyedKeysHash,
            scope,
            destroyedAt,
            receiptHash
        );
        receiptIds.push(receiptId);

        emit LifecycleReceiptRecorded(receiptId, subjectId, subjectKind, receiptHash, block.number);
    }

    /// @notice View a recorded receipt (auditable, read-only).
    function getReceipt(string calldata receiptId)
        external
        view
        returns (
            string memory subjectId,
            string memory subjectKind,
            string memory operatorId,
            bytes32 destroyedKeysHash,
            string memory scope,
            uint256 destroyedAt,
            bytes32 receiptHash
        )
    {
        ReceiptRecord memory r = records[receiptId];
        require(bytes(r.receiptId).length > 0, "receipt not found");
        return (
            r.subjectId,
            r.subjectKind,
            r.operatorId,
            r.destroyedKeysHash,
            r.scope,
            r.destroyedAt,
            r.receiptHash
        );
    }

    /// @notice Returns a receipt id list slice (pagination guard, C-03).
    function getReceiptIds(uint256 offset, uint256 limit) external view returns (string[] memory) {
        require(offset < receiptIds.length, "offset out of bounds");
        uint256 effective = (offset + limit > receiptIds.length) ? (receiptIds.length - offset) : limit;
        string[] memory result = new string[](effective);
        for (uint256 i = 0; i < effective; i++) {
            result[i] = receiptIds[offset + i];
        }
        return result;
    }

    function getReceiptCount() external view returns (uint256) {
        return receiptIds.length;
    }

    /// @notice Marks a recorded receipt as revoked (e.g. erroneous record).
    ///         The row is NOT deleted (append-only audit): it is only flagged.
    function revokeReceipt(string calldata receiptId, string calldata reason)
        external
        onlyRole(GOVERNANCE_ROLE)
    {
        require(bytes(receiptId).length > 0, "empty receipt id");
        require(bytes(records[receiptId].receiptId).length > 0, "receipt not found");
        require(bytes(reason).length > 0 && bytes(reason).length <= 256, "invalid reason");
        // revokation keeps the immutable record; only emits an audit event.
        emit LifecycleReceiptRevoked(receiptId, reason);
    }
}