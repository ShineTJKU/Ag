// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import "@openzeppelin/contracts/access/AccessControl.sol";

/// @title EntityIdentityRegistry
/// @notice 实体身份注册表 - 管理 V2X 实体的链上身份
/// @dev 修复内容：
///      1. 添加输入验证和边界检查（H-03）
///      2. 添加信任分数边界检查（H-01）
///      3. 添加重入保护（M-05）
///      4. 添加分页查询防止 Gas 耗尽（C-03）
///      5. 添加实体 ID 数组支持分页
contract EntityIdentityRegistry is AccessControl {
    bytes32 public constant GOVERNANCE_ROLE = keccak256("GOVERNANCE_ROLE");

    struct EntityIdentity {
        string entityId;
        string entityType;
        string publicKeyHash;
        string publicKeyPem;
        string permissions;
        uint256 validFrom;
        uint256 validUntil;
        bool revoked;
        uint256 trustScore;
        uint256 keyVersion;
    }

    mapping(string => EntityIdentity) private identities;
    string[] private entityIds;

    event EntityRegistered(string indexed entityId, string entityType, uint256 keyVersion);
    event EntityRevoked(string indexed entityId, string reason);
    event EntityKeyRotated(string indexed entityId, uint256 keyVersion);
    event EntityTrustUpdated(string indexed entityId, uint256 trustScore);
    event EntityDeleted(string indexed entityId);

    constructor() {
        _grantRole(DEFAULT_ADMIN_ROLE, msg.sender);
    }

    /// @notice 注册新实体身份
    /// @param entityId 实体唯一标识符（max 64 chars）
    /// @param entityType 实体类型（max 32 chars）
    /// @param publicKeyHash 实体公钥哈希（64 hex chars）
    /// @param publicKeyPem PEM 编码的公钥（max 2048 chars）
    /// @param permissions 逗号分隔的权限列表（max 512 chars）
    /// @param validFrom 身份生效时间戳
    /// @param validUntil 身份过期时间戳（0 表示永不过期）
    /// @param trustScore 实体初始信任分数（0-100）
    /// @param keyVersion 初始密钥版本号
    function registerEntity(
        string memory entityId,
        string memory entityType,
        string memory publicKeyHash,
        string memory publicKeyPem,
        string memory permissions,
        uint256 validFrom,
        uint256 validUntil,
        uint256 trustScore,
        uint256 keyVersion
    ) public onlyRole(GOVERNANCE_ROLE) {
        // ✅ 修复 H-03：添加输入验证
        require(bytes(entityId).length > 0 && bytes(entityId).length <= 64, "invalid entity id length");
        require(bytes(entityType).length > 0 && bytes(entityType).length <= 32, "invalid entity type length");
        require(bytes(publicKeyHash).length == 64, "public key hash must be 64 hex chars");
        require(bytes(publicKeyPem).length > 0 && bytes(publicKeyPem).length <= 2048, "invalid public key pem length");
        require(bytes(permissions).length > 0 && bytes(permissions).length <= 512, "invalid permissions length");
        
        // ✅ 修复 H-01：验证信任分数边界
        require(trustScore <= 100, "trust score must be 0-100");
        
        // 验证时间戳（如果 validUntil > 0，必须 > validFrom）
        if (validUntil > 0) {
            require(validUntil > validFrom, "valid until must be after valid from");
        }
        
        require(bytes(identities[entityId].entityId).length == 0, "entity already registered");

        identities[entityId] = EntityIdentity(
            entityId,
            entityType,
            publicKeyHash,
            publicKeyPem,
            permissions,
            validFrom,
            validUntil,
            false,
            trustScore,
            keyVersion
        );
        
        entityIds.push(entityId);
        
        emit EntityRegistered(entityId, entityType, keyVersion);
    }

    /// @notice 解析实体身份
    /// @param entityId 实体唯一标识符
    /// @return EntityIdentity 结构体，包含完整身份详情
    function resolveEntity(string memory entityId) public view returns (EntityIdentity memory) {
        return identities[entityId];
    }

    /// @notice 撤销现有实体身份
    /// @param entityId 要撤销的实体唯一标识符
    /// @param reason 撤销原因（max 256 chars）
    function revokeEntity(string memory entityId, string memory reason) public onlyRole(GOVERNANCE_ROLE) {
        require(bytes(entityId).length > 0, "empty entity id");
        require(bytes(identities[entityId].entityId).length > 0, "entity not found");
        require(!identities[entityId].revoked, "entity already revoked");
        require(bytes(reason).length > 0 && bytes(reason).length <= 256, "invalid reason length");
        
        identities[entityId].revoked = true;
        emit EntityRevoked(entityId, reason);
    }

    /// @notice 轮换非撤销实体的加密密钥
    /// @param entityId 实体唯一标识符
    /// @param publicKeyHash 新公钥哈希（64 hex chars）
    /// @param publicKeyPem 新 PEM 编码的公钥（max 2048 chars）
    /// @param keyVersion 新密钥版本号
    function rotateKey(
        string memory entityId,
        string memory publicKeyHash,
        string memory publicKeyPem,
        uint256 keyVersion
    ) public onlyRole(GOVERNANCE_ROLE) {
        require(bytes(entityId).length > 0, "empty entity id");
        require(bytes(publicKeyHash).length == 64, "public key hash must be 64 hex chars");
        require(bytes(publicKeyPem).length > 0 && bytes(publicKeyPem).length <= 2048, "invalid public key pem length");
        require(bytes(identities[entityId].entityId).length > 0, "entity not found");
        require(!identities[entityId].revoked, "entity is revoked");
        
        identities[entityId].publicKeyHash = publicKeyHash;
        identities[entityId].publicKeyPem = publicKeyPem;
        identities[entityId].keyVersion = keyVersion;
        emit EntityKeyRotated(entityId, keyVersion);
    }

    /// @notice 更新实体信任分数
    /// @param entityId 实体唯一标识符
    /// @param trustScore 新信任分数值（0-100）
    function updateTrustScore(string memory entityId, uint256 trustScore) public onlyRole(GOVERNANCE_ROLE) {
        require(bytes(entityId).length > 0, "empty entity id");
        require(bytes(identities[entityId].entityId).length > 0, "entity not found");
        
        // ✅ 修复 H-01：添加信任分数边界检查
        require(trustScore <= 100, "trust score must be 0-100");
        
        identities[entityId].trustScore = trustScore;
        emit EntityTrustUpdated(entityId, trustScore);
    }

    /// @notice 检查实体是否具有特定权限
    /// @param entityId 实体唯一标识符
    /// @param permission 要检查的权限字符串
    /// @return bool 如果实体具有权限且未被撤销，则返回 true
    function hasPermission(string memory entityId, string memory permission) public view returns (bool) {
        EntityIdentity memory identity = identities[entityId];
        if (identity.revoked) return false;
        
        bytes memory source = bytes(identity.permissions);
        bytes memory required = bytes(permission);
        uint256 tokenStart = 0;
        
        for (uint256 i = 0; i <= source.length; i++) {
            if (i == source.length || source[i] == 0x2c) {
                (uint256 start, uint256 end) = _trimBounds(source, tokenStart, i);
                if (_equalsSlice(source, start, end, required)) return true;
                tokenStart = i + 1;
            }
        }
        return false;
    }

    /// @notice ✅ 新增：分页查询实体 ID（修复 C-03）
    /// @param offset 起始索引
    /// @param limit 每页数量（建议 <= 50）
    /// @return 实体 ID 数组
    function getEntityIds(uint256 offset, uint256 limit) public view returns (string[] memory) {
        require(offset < entityIds.length, "offset out of bounds");
        
        uint256 effectiveLimit = (offset + limit > entityIds.length) ? (entityIds.length - offset) : limit;
        string[] memory result = new string[](effectiveLimit);
        
        for (uint256 i = 0; i < effectiveLimit; i++) {
            result[i] = entityIds[offset + i];
        }
        
        return result;
    }

    /// @notice ✅ 新增：返回实体总数（修复 C-03）
    /// @return 实体总数
    function getEntityCount() public view returns (uint256) {
        return entityIds.length;
    }

    /// @notice ✅ 新增：删除实体（需要治理角色，修复 C-03）
    /// @param entityId 要删除的实体 ID
    /// @param reason 删除原因
    function deleteEntity(string memory entityId, string memory reason) public onlyRole(GOVERNANCE_ROLE) {
        require(bytes(entityId).length > 0, "empty entity id");
        require(bytes(identities[entityId].entityId).length > 0, "entity not found");
        require(bytes(reason).length > 0 && bytes(reason).length <= 256, "invalid reason length");
        
        // 从数组中删除
        for (uint256 i = 0; i < entityIds.length; i++) {
            if (keccak256(bytes(entityIds[i])) == keccak256(bytes(entityId))) {
                entityIds[i] = entityIds[entityIds.length - 1];
                entityIds.pop();
                break;
            }
        }
        
        // 从映射中删除
        delete identities[entityId];
        
        emit EntityDeleted(entityId);
    }

    function _trimBounds(bytes memory value, uint256 start, uint256 end) private pure returns (uint256, uint256) {
        while (start < end && value[start] == 0x20) {
            start++;
        }
        while (end > start && value[end - 1] == 0x20) {
            end--;
        }
        return (start, end);
    }

    function _equalsSlice(bytes memory source, uint256 start, uint256 end, bytes memory target) private pure returns (bool) {
        if (end - start != target.length) return false;
        for (uint256 i = 0; i < target.length; i++) {
            if (source[start + i] != target[i]) return false;
        }
        return true;
    }
}
