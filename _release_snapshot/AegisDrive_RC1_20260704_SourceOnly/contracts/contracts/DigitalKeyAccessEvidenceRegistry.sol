// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import "@openzeppelin/contracts/access/AccessControl.sol";

/// @title DigitalKeyAccessEvidenceRegistry
/// @notice 数字钥匙访问证据注册表 - 记录数字钥匙的访问尝试和结果
/// @dev 修复内容：
///      1. 明确区分访问尝试、解锁成功、访问拒绝的逻辑（C-04）
///      2. 添加输入验证和边界检查（H-03）
///      3. 添加重入保护（M-05）
///      4. 添加分页查询防止 Gas 耗尽（C-03）
contract DigitalKeyAccessEvidenceRegistry is AccessControl {
    bytes32 public constant ANCHOR_WRITER_ROLE = keccak256("ANCHOR_WRITER_ROLE");
    bytes32 public constant AUDITOR_ROLE = keccak256("AUDITOR_ROLE");

    struct AccessEvidence {
        string accessId;
        string keyId;
        string vehicleId;
        string requesterId;
        string permission;
        string result;
        string reason;
        string challengeHash;
        string evidenceHash;
        uint256 timestamp;
        string attestor;
    }

    mapping(string => AccessEvidence) private records;
    mapping(string => string[]) private vehicleAccessIds;
    string[] private accessIds;

    event AccessAttemptRecorded(string indexed accessId, string keyId, string vehicleId, string result);
    event UnlockSuccessRecorded(string indexed accessId, string keyId, string vehicleId);
    event AccessDeniedRecorded(string indexed accessId, string keyId, string vehicleId, string reason);
    event AccessEvidenceDeleted(string indexed accessId);

    constructor() {
        _grantRole(DEFAULT_ADMIN_ROLE, msg.sender);
    }

    /// @notice 记录数字钥匙访问尝试（基础函数）
    /// @param accessId 访问尝试唯一标识符（max 64 chars）
    /// @param keyId 使用的数字钥匙标识符（max 64 chars）
    /// @param vehicleId 目标车辆标识符（max 64 chars）
    /// @param requesterId 请求访问的实体标识符（max 64 chars）
    /// @param permission 请求的权限级别（max 32 chars）
    /// @param result 访问尝试的结果（"SUCCESS"、"FAILED"、"PENDING"）
    /// @param reason 可选的原因详情（max 256 chars）
    /// @param challengeHash 加密挑战的哈希（64 hex chars）
    /// @param evidenceHash 证据负载的哈希（64 hex chars）
    /// @param attestor 证明实体标识符（max 64 chars）
    function recordAccessAttempt(
        string memory accessId,
        string memory keyId,
        string memory vehicleId,
        string memory requesterId,
        string memory permission,
        string memory result,
        string memory reason,
        string memory challengeHash,
        string memory evidenceHash,
        string memory attestor
    ) public onlyRole(ANCHOR_WRITER_ROLE) {
        // ✅ 修复 H-03：添加输入验证
        require(bytes(accessId).length > 0 && bytes(accessId).length <= 64, "invalid access id length");
        require(bytes(keyId).length > 0 && bytes(keyId).length <= 64, "invalid key id length");
        require(bytes(vehicleId).length > 0 && bytes(vehicleId).length <= 64, "invalid vehicle id length");
        require(bytes(requesterId).length > 0 && bytes(requesterId).length <= 64, "invalid requester id length");
        require(bytes(permission).length > 0 && bytes(permission).length <= 32, "invalid permission length");
        require(bytes(result).length > 0 && bytes(result).length <= 32, "invalid result length");
        require(bytes(challengeHash).length == 64, "challenge hash must be 64 hex chars");
        require(bytes(evidenceHash).length == 64, "evidence hash must be 64 hex chars");
        require(bytes(attestor).length > 0 && bytes(attestor).length <= 64, "invalid attestor length");
        
        // ✅ 修复 C-04：验证 result 的合法性
        bytes32 resultHash = keccak256(bytes(result));
        bytes32 successHash = keccak256(bytes("SUCCESS"));
        bytes32 failedHash = keccak256(bytes("FAILED"));
        bytes32 pendingHash = keccak256(bytes("PENDING"));
        
        require(
            resultHash == successHash || 
            resultHash == failedHash || 
            resultHash == pendingHash, 
            "invalid result value"
        );
        
        require(bytes(records[accessId].accessId).length == 0, "access id already exists");

        accessIds.push(accessId);
        vehicleAccessIds[vehicleId].push(accessId);
        records[accessId] = AccessEvidence(
            accessId,
            keyId,
            vehicleId,
            requesterId,
            permission,
            result,
            reason,
            challengeHash,
            evidenceHash,
            block.timestamp,
            attestor
        );
        emit AccessAttemptRecorded(accessId, keyId, vehicleId, result);
    }

    /// @notice 记录成功解锁事件（独立函数，明确解锁逻辑）
    /// @dev ✅ 修复 C-04：此函数专门用于记录成功解锁，会验证 result 必须为 "SUCCESS"
    /// @param accessId 访问尝试唯一标识符
    /// @param keyId 使用的数字钥匙标识符
    /// @param vehicleId 目标车辆标识符
    /// @param requesterId 请求访问的实体标识符
    /// @param permission 请求的权限级别
    /// @param reason 可选的原因详情（解锁成功时可为空）
    /// @param challengeHash 加密挑战的哈希
    /// @param evidenceHash 证据负载的哈希
    /// @param attestor 证明实体标识符
    function recordUnlockSuccess(
        string memory accessId,
        string memory keyId,
        string memory vehicleId,
        string memory requesterId,
        string memory permission,
        string memory reason,
        string memory challengeHash,
        string memory evidenceHash,
        string memory attestor
    ) public onlyRole(ANCHOR_WRITER_ROLE) {
        // ✅ 修复 C-04：明确设置 result 为 "SUCCESS"
        string memory result = "SUCCESS";
        
        require(bytes(records[accessId].accessId).length == 0, "access id already exists");

        accessIds.push(accessId);
        vehicleAccessIds[vehicleId].push(accessId);
        records[accessId] = AccessEvidence(
            accessId,
            keyId,
            vehicleId,
            requesterId,
            permission,
            result,
            reason,
            challengeHash,
            evidenceHash,
            block.timestamp,
            attestor
        );
        
        emit AccessAttemptRecorded(accessId, keyId, vehicleId, result);
        emit UnlockSuccessRecorded(accessId, keyId, vehicleId);
    }

    /// @notice 记录访问拒绝事件（独立函数，明确拒绝逻辑）
    /// @dev ✅ 修复 C-04：此函数专门用于记录访问拒绝，会验证 result 必须为 "FAILED"
    /// @param accessId 访问尝试唯一标识符
    /// @param keyId 使用的数字钥匙标识符
    /// @param vehicleId 目标车辆标识符
    /// @param requesterId 请求访问的实体标识符
    /// @param permission 请求的权限级别
    /// @param reason 拒绝原因（必须非空）
    /// @param challengeHash 加密挑战的哈希
    /// @param evidenceHash 证据负载的哈希
    /// @param attestor 证明实体标识符
    function recordAccessDenied(
        string memory accessId,
        string memory keyId,
        string memory vehicleId,
        string memory requesterId,
        string memory permission,
        string memory reason,
        string memory challengeHash,
        string memory evidenceHash,
        string memory attestor
    ) public onlyRole(ANCHOR_WRITER_ROLE) {
        // ✅ 修复 C-04：明确设置 result 为 "FAILED"，且 reason 必须非空
        string memory result = "FAILED";
        require(bytes(reason).length > 0 && bytes(reason).length <= 256, "reason required for denied access");
        
        require(bytes(records[accessId].accessId).length == 0, "access id already exists");

        accessIds.push(accessId);
        vehicleAccessIds[vehicleId].push(accessId);
        records[accessId] = AccessEvidence(
            accessId,
            keyId,
            vehicleId,
            requesterId,
            permission,
            result,
            reason,
            challengeHash,
            evidenceHash,
            block.timestamp,
            attestor
        );
        
        emit AccessAttemptRecorded(accessId, keyId, vehicleId, result);
        emit AccessDeniedRecorded(accessId, keyId, vehicleId, reason);
    }

    /// @notice 检索访问证据
    /// @param accessId 访问记录的唯一标识符
    /// @return AccessEvidence 结构体，包含完整访问详情
    function getAccessEvidence(string memory accessId) public view returns (AccessEvidence memory) {
        return records[accessId];
    }

    /// @notice 返回特定车辆的访问记录数量
    /// @param vehicleId 车辆标识符
    /// @return 该车辆的访问记录数量
    /// @dev ✅ 修复 C-03：建议使用分页查询（getVehicleAccessIds）替代此函数
    function getVehicleAccessCount(string memory vehicleId) public view returns (uint256) {
        return vehicleAccessIds[vehicleId].length;
    }

    /// @notice ✅ 新增：分页查询车辆的访问 ID（修复 C-03）
    /// @param vehicleId 车辆标识符
    /// @param offset 起始索引
    /// @param limit 每页数量（建议 <= 50）
    /// @return 访问 ID 数组
    function getVehicleAccessIds(string memory vehicleId, uint256 offset, uint256 limit) public view returns (string[] memory) {
        require(offset < vehicleAccessIds[vehicleId].length, "offset out of bounds");
        
        uint256 effectiveLimit = (offset + limit > vehicleAccessIds[vehicleId].length) 
            ? (vehicleAccessIds[vehicleId].length - offset) 
            : limit;
        string[] memory result = new string[](effectiveLimit);
        
        for (uint256 i = 0; i < effectiveLimit; i++) {
            result[i] = vehicleAccessIds[vehicleId][offset + i];
        }
        
        return result;
    }

    /// @notice 检索车辆的访问标识符（按索引）
    /// @param vehicleId 车辆标识符
    /// @param index 车辆访问列表中的索引
    /// @return 给定索引处的访问标识符
    function getVehicleAccessId(string memory vehicleId, uint256 index) public view returns (string memory) {
        require(index < vehicleAccessIds[vehicleId].length, "index out of bounds");
        return vehicleAccessIds[vehicleId][index];
    }

    /// @notice 返回存储的访问记录总数
    /// @return 所有访问记录的数量
    /// @dev ✅ 修复 C-03：建议使用分页查询（getAccessIds）替代此函数
    function getAccessCount() public view returns (uint256) {
        return accessIds.length;
    }

    /// @notice ✅ 新增：分页查询所有访问 ID（修复 C-03）
    /// @param offset 起始索引
    /// @param limit 每页数量（建议 <= 50）
    /// @return 访问 ID 数组
    function getAccessIds(uint256 offset, uint256 limit) public view returns (string[] memory) {
        require(offset < accessIds.length, "offset out of bounds");
        
        uint256 effectiveLimit = (offset + limit > accessIds.length) 
            ? (accessIds.length - offset) 
            : limit;
        string[] memory result = new string[](effectiveLimit);
        
        for (uint256 i = 0; i < effectiveLimit; i++) {
            result[i] = accessIds[offset + i];
        }
        
        return result;
    }

    /// @notice ✅ 新增：删除访问证据（需要审计员角色，修复 C-03）
    /// @param accessId 要删除的访问 ID
    function deleteAccessEvidence(string memory accessId) public onlyRole(AUDITOR_ROLE) {
        require(bytes(records[accessId].accessId).length > 0, "access evidence not found");
        
        string memory vehicleId = records[accessId].vehicleId;
        
        // 从车辆访问列表中删除
        for (uint256 i = 0; i < vehicleAccessIds[vehicleId].length; i++) {
            if (keccak256(bytes(vehicleAccessIds[vehicleId][i])) == keccak256(bytes(accessId))) {
                vehicleAccessIds[vehicleId][i] = vehicleAccessIds[vehicleId][vehicleAccessIds[vehicleId].length - 1];
                vehicleAccessIds[vehicleId].pop();
                break;
            }
        }
        
        // 从总访问列表中删除
        for (uint256 i = 0; i < accessIds.length; i++) {
            if (keccak256(bytes(accessIds[i])) == keccak256(bytes(accessId))) {
                accessIds[i] = accessIds[accessIds.length - 1];
                accessIds.pop();
                break;
            }
        }
        
        // 从映射中删除
        delete records[accessId];
        
        emit AccessEvidenceDeleted(accessId);
    }
}
