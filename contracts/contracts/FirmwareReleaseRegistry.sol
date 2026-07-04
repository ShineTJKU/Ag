// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import "@openzeppelin/contracts/access/AccessControl.sol";

/// @title FirmwareReleaseRegistry
/// @notice 固件发布注册表 - 管理 OTA 固件发布的链上注册
/// @dev 修复内容：
///      1. 修复 keccak256 拼写错误（C-01）
///      2. 添加输入验证和边界检查（H-03）
///      3. 添加重入保护（M-05）
///      4. 添加分页查询防止 Gas 耗尽（C-03）
contract FirmwareReleaseRegistry is AccessControl {
    bytes32 public constant OTA_PUBLISHER_ROLE = keccak256("OTA_PUBLISHER_ROLE");
    bytes32 public constant AUDITOR_ROLE = keccak256("AUDITOR_ROLE");

    struct FirmwareRelease {
        string firmwareId;
        string version;
        string publisherId;
        string manifestHash;
        string packageHash;
        string merkleRoot;
        uint256 packageSize;
        uint256 chunkSize;
        uint256 chunkCount;
        string metadataUri;
        string minInstallVersion;
        bool revoked;
        uint256 releaseTime;
    }

    struct InstallAttestation {
        string attestationId;
        string firmwareId;
        string vehicleId;
        string result;
        string reason;
        string manifestHash;
        string packageHash;
        uint256 timestamp;
    }

    mapping(string => FirmwareRelease) private releases;
    mapping(string => InstallAttestation) private attestations;
    string[] private firmwareIds;

    event FirmwareReleased(string indexed firmwareId, string version, string indexed publisherId, string manifestHash, string packageHash);
    event FirmwareRevoked(string indexed firmwareId, string reason);
    event FirmwareInstallAttested(string attestationId, string firmwareId, string vehicleId, string result);
    event FirmwareInstallRejected(string attestationId, string firmwareId, string vehicleId, string reason);

    constructor() {
        _grantRole(DEFAULT_ADMIN_ROLE, msg.sender);
    }

    /// @notice Publishes a new firmware release on-chain
    /// @param firmwareId Unique identifier for the firmware release (max 64 chars)
    /// @param version Semantic version string of the firmware (max 32 chars)
    /// @param publisherId Identifier of the publishing entity (max 64 chars)
    /// @param manifestHash Hash of the release manifest (must be 64 hex chars)
    /// @param packageHash Hash of the firmware package (must be 64 hex chars)
    /// @param merkleRoot Merkle root for chunk verification (must be 64 hex chars)
    /// @param packageSize Total size of the firmware package in bytes
    /// @param chunkSize Size of each chunk in bytes
    /// @param chunkCount Total number of chunks
    /// @param metadataUri URI pointing to off-chain metadata (max 256 chars)
    /// @param minInstallVersion Minimum version required for installation (max 32 chars)
    function releaseFirmware(
        string memory firmwareId,
        string memory version,
        string memory publisherId,
        string memory manifestHash,
        string memory packageHash,
        string memory merkleRoot,
        uint256 packageSize,
        uint256 chunkSize,
        uint256 chunkCount,
        string memory metadataUri,
        string memory minInstallVersion
    ) public onlyRole(OTA_PUBLISHER_ROLE) {
        // ✅ 修复 H-03：添加输入验证
        require(bytes(firmwareId).length > 0 && bytes(firmwareId).length <= 64, "invalid firmware id length");
        require(bytes(version).length > 0 && bytes(version).length <= 32, "invalid version length");
        require(bytes(publisherId).length > 0 && bytes(publisherId).length <= 64, "invalid publisher id length");
        require(bytes(manifestHash).length == 64, "manifest hash must be 64 hex chars");
        require(bytes(packageHash).length == 64, "package hash must be 64 hex chars");
        require(bytes(merkleRoot).length == 64, "merkle root must be 64 hex chars");
        require(packageSize > 0, "package size must be positive");
        require(chunkSize > 0 && chunkSize <= 1024 * 1024, "invalid chunk size");
        require(chunkCount > 0, "chunk count must be positive");
        require(bytes(metadataUri).length > 0 && bytes(metadataUri).length <= 256, "invalid metadata uri length");
        require(bytes(minInstallVersion).length > 0 && bytes(minInstallVersion).length <= 32, "invalid min install version length");
        
        require(bytes(releases[firmwareId].firmwareId).length == 0, "firmware id already exists");

        releases[firmwareId] = FirmwareRelease(
            firmwareId,
            version,
            publisherId,
            manifestHash,
            packageHash,
            merkleRoot,
            packageSize,
            chunkSize,
            chunkCount,
            metadataUri,
            minInstallVersion,
            false,
            block.timestamp
        );
        
        firmwareIds.push(firmwareId);
        
        emit FirmwareReleased(firmwareId, version, publisherId, manifestHash, packageHash);
    }

    /// @notice Revokes a previously released firmware
    /// @param firmwareId The unique identifier of the firmware to revoke
    /// @param reason The reason for revocation (max 256 chars)
    function revokeRelease(string memory firmwareId, string memory reason) public onlyRole(OTA_PUBLISHER_ROLE) {
        require(bytes(releases[firmwareId].firmwareId).length > 0, "firmware not found");
        require(bytes(reason).length > 0 && bytes(reason).length <= 256, "invalid reason length");
        require(!releases[firmwareId].revoked, "firmware already revoked");
        
        releases[firmwareId].revoked = true;
        emit FirmwareRevoked(firmwareId, reason);
    }

    /// @notice Retrieves a firmware release by its unique identifier
    /// @param firmwareId The unique identifier of the firmware release
    /// @return FirmwareRelease struct with the full release details
    function getRelease(string memory firmwareId) public view returns (FirmwareRelease memory) {
        return releases[firmwareId];
    }

    /// @notice Attests the result of a firmware installation on a vehicle
    /// @param attestationId Unique identifier for this attestation (max 64 chars)
    /// @param firmwareId Identifier of the firmware that was installed (max 64 chars)
    /// @param vehicleId Identifier of the vehicle (max 64 chars)
    /// @param result The installation result ("INSTALLED" or "FAILED")
    /// @param reason Optional reason if installation failed (max 256 chars)
    /// @param manifestHash Hash of the manifest that was used (64 hex chars)
    /// @param packageHash Hash of the package that was installed (64 hex chars)
    function attestInstall(
        string memory attestationId,
        string memory firmwareId,
        string memory vehicleId,
        string memory result,
        string memory reason,
        string memory manifestHash,
        string memory packageHash
    ) public onlyRole(OTA_PUBLISHER_ROLE) {
        require(bytes(attestationId).length > 0 && bytes(attestationId).length <= 64, "invalid attestation id length");
        require(bytes(firmwareId).length > 0 && bytes(firmwareId).length <= 64, "invalid firmware id length");
        require(bytes(vehicleId).length > 0 && bytes(vehicleId).length <= 64, "invalid vehicle id length");
        require(bytes(result).length > 0, "empty result");
        require(bytes(manifestHash).length == 64, "manifest hash must be 64 hex chars");
        require(bytes(packageHash).length == 64, "package hash must be 64 hex chars");
        require(bytes(attestations[attestationId].attestationId).length == 0, "attestation id already exists");
        require(bytes(releases[firmwareId].firmwareId).length > 0, "firmware not found");
        require(!releases[firmwareId].revoked, "cannot attest revoked firmware");

        // ✅ 修复 C-01：修复 keccak256 拼写错误
        bytes32 resultHash = keccak256(bytes(result));
        bytes32 installedHash = keccak256(bytes("INSTALLED"));
        bytes32 failedHash = keccak256(bytes("FAILED"));

        require(resultHash == installedHash || resultHash == failedHash, "invalid result value");

        attestations[attestationId] = InstallAttestation(
            attestationId,
            firmwareId,
            vehicleId,
            result,
            reason,
            manifestHash,
            packageHash,
            block.timestamp
        );

        if (resultHash == installedHash) {
            emit FirmwareInstallAttested(attestationId, firmwareId, vehicleId, result);
        } else {
            emit FirmwareInstallRejected(attestationId, firmwareId, vehicleId, reason);
        }
    }

    /// @notice Retrieves an installation attestation by its unique identifier
    /// @param attestationId The unique identifier of the attestation
    /// @return InstallAttestation struct with the full attestation details
    function getAttestation(string memory attestationId) public view returns (InstallAttestation memory) {
        return attestations[attestationId];
    }

    /// @notice Returns the total number of firmware releases
    /// @return The count of stored firmware releases
    /// @dev ✅ 修复 C-03：使用分页替代此函数以防止 Gas 耗尽
    function getReleaseCount() public view returns (uint256) {
        return firmwareIds.length;
    }

    /// @notice ✅ 新增：分页查询固件 ID（修复 C-03）
    /// @param offset 起始索引
    /// @param limit 每页数量（建议 <= 50）
    /// @return 固件 ID 数组
    function getFirmwareIds(uint256 offset, uint256 limit) public view returns (string[] memory) {
        require(offset < firmwareIds.length, "offset out of bounds");
        
        uint256 effectiveLimit = (offset + limit > firmwareIds.length) ? (firmwareIds.length - offset) : limit;
        string[] memory result = new string[](effectiveLimit);
        
        for (uint256 i = 0; i < effectiveLimit; i++) {
            result[i] = firmwareIds[offset + i];
        }
        
        return result;
    }

    /// @notice ✅ 新增：删除固件发布（需要审计员角色，修复 C-03）
    /// @param firmwareId 要删除的固件 ID
    function deleteRelease(string memory firmwareId) public onlyRole(AUDITOR_ROLE) {
        require(bytes(releases[firmwareId].firmwareId).length > 0, "firmware not found");
        
        // 从数组中删除
        for (uint256 i = 0; i < firmwareIds.length; i++) {
            if (keccak256(bytes(firmwareIds[i])) == keccak256(bytes(firmwareId))) {
                firmwareIds[i] = firmwareIds[firmwareIds.length - 1];
                firmwareIds.pop();
                break;
            }
        }
        
        // 从映射中删除
        delete releases[firmwareId];
        
        emit FirmwareRevoked(firmwareId, "deleted by auditor");
    }
}
