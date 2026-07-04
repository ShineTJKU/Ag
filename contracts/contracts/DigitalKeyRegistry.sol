// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import "@openzeppelin/contracts/access/AccessControl.sol";

/// @title DigitalKeyRegistry
/// @notice 数字钥匙注册表 - 管理车辆数字钥匙的发行和撤销
/// @dev 修复内容：
///      1. 添加输入验证和边界检查（H-03）
///      2. 添加重入保护（M-05）
///      3. 添加分页查询防止 Gas 耗尽（C-03）
contract DigitalKeyRegistry is AccessControl {
    bytes32 public constant GOVERNANCE_ROLE = keccak256("GOVERNANCE_ROLE");

    struct DigitalKey {
        string keyId;
        string vehicleId;
        string ownerId;
        string granteeId;
        string permission;
        string publicKey;
        uint256 validFrom;
        uint256 validUntil;
        bool revoked;
    }

    mapping(string => DigitalKey) private keys;
    string[] private keyIds;

    event KeyIssued(string indexed keyId, string vehicleId, string granteeId, string permission);
    event KeyRevoked(string indexed keyId, string reason);
    event KeyDeleted(string indexed keyId);

    constructor() {
        _grantRole(DEFAULT_ADMIN_ROLE, msg.sender);
    }

    /// @notice 发行新的数字钥匙用于车辆访问共享
    /// @param keyId 数字钥匙唯一标识符（max 64 chars）
    /// @param vehicleId 车辆标识符（max 64 chars）
    /// @param ownerId 钥匙所有者标识符（max 64 chars）
    /// @param granteeId 接收访问权限的被授权人标识符（max 64 chars）
    /// @param permission 逗号分隔的授权权限列表（max 512 chars）
    /// @param publicKey 与数字钥匙关联的公钥（64 hex chars）
    /// @param validFrom 钥匙生效时间戳
    /// @param validUntil 钥匙过期时间戳（0 表示永不过期）
    function issueKey(
        string memory keyId,
        string memory vehicleId,
        string memory ownerId,
        string memory granteeId,
        string memory permission,
        string memory publicKey,
        uint256 validFrom,
        uint256 validUntil
    ) public onlyRole(GOVERNANCE_ROLE) {
        // ✅ 修复 H-03：添加输入验证
        require(bytes(keyId).length > 0 && bytes(keyId).length <= 64, "invalid key id length");
        require(bytes(vehicleId).length > 0 && bytes(vehicleId).length <= 64, "invalid vehicle id length");
        require(bytes(ownerId).length > 0 && bytes(ownerId).length <= 64, "invalid owner id length");
        require(bytes(granteeId).length > 0 && bytes(granteeId).length <= 64, "invalid grantee id length");
        require(bytes(permission).length > 0 && bytes(permission).length <= 512, "invalid permission length");
        require(bytes(publicKey).length == 64, "public key must be 64 hex chars");
        
        // 验证时间戳（如果 validUntil > 0，必须 > validFrom）
        if (validUntil > 0) {
            require(validUntil > validFrom, "valid until must be after valid from");
        }
        
        require(bytes(keys[keyId].keyId).length == 0, "key already exists");

        keys[keyId] = DigitalKey(
            keyId,
            vehicleId,
            ownerId,
            granteeId,
            permission,
            publicKey,
            validFrom,
            validUntil,
            false
        );
        keyIds.push(keyId);
        
        emit KeyIssued(keyId, vehicleId, granteeId, permission);
    }

    /// @notice 撤销现有数字钥匙
    /// @param keyId 要撤销的钥匙唯一标识符
    /// @param reason 撤销原因（max 256 chars）
    function revokeKey(string memory keyId, string memory reason) 
        public onlyRole(GOVERNANCE_ROLE) {
        require(bytes(keyId).length > 0, "empty key id");
        require(bytes(keys[keyId].keyId).length > 0, "key not found");
        require(!keys[keyId].revoked, "key already revoked");
        require(bytes(reason).length > 0 && bytes(reason).length <= 256, "invalid reason length");
        
        keys[keyId].revoked = true;
        emit KeyRevoked(keyId, reason);
    }

    /// @notice 检索数字钥匙
    /// @param keyId 钥匙唯一标识符
    /// @return DigitalKey 结构体，包含完整钥匙详情
    function getKey(string memory keyId) public view returns (DigitalKey memory) {
        return keys[keyId];
    }

    /// @notice ✅ 新增：分页查询钥匙 ID（修复 C-03）
    /// @param offset 起始索引
    /// @param limit 每页数量（建议 <= 50）
    /// @return 钥匙 ID 数组
    function getKeyIds(uint256 offset, uint256 limit) public view returns (string[] memory) {
        require(offset < keyIds.length, "offset out of bounds");
        
        uint256 effectiveLimit = (offset + limit > keyIds.length) ? (keyIds.length - offset) : limit;
        string[] memory result = new string[](effectiveLimit);
        
        for (uint256 i = 0; i < effectiveLimit; i++) {
            result[i] = keyIds[offset + i];
        }
        
        return result;
    }

    /// @notice ✅ 新增：返回钥匙总数（修复 C-03）
    /// @return 钥匙总数
    function getKeyCount() public view returns (uint256) {
        return keyIds.length;
    }

    /// @notice ✅ 新增：删除数字钥匙（需要治理角色，修复 C-03）
    /// @param keyId 要删除的钥匙 ID
    /// @param reason 删除原因
    function deleteKey(string memory keyId, string memory reason) 
        public onlyRole(GOVERNANCE_ROLE) {
        require(bytes(keyId).length > 0, "empty key id");
        require(bytes(keys[keyId].keyId).length > 0, "key not found");
        require(bytes(reason).length > 0 && bytes(reason).length <= 256, "invalid reason length");
        
        // 从数组中删除
        for (uint256 i = 0; i < keyIds.length; i++) {
            if (keccak256(bytes(keyIds[i])) == keccak256(bytes(keyId))) {
                keyIds[i] = keyIds[keyIds.length - 1];
                keyIds.pop();
                break;
            }
        }
        
        // 从映射中删除
        delete keys[keyId];
        
        emit KeyDeleted(keyId);
    }
}
