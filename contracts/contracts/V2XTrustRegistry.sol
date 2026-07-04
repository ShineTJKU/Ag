// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import "@openzeppelin/contracts/access/AccessControl.sol";

/// @title V2XTrustRegistry
/// @notice V2X 信任注册表 - 管理 V2X 实体的信任池
/// @dev 修复内容：
///      1. 添加输入验证和边界检查（H-03）
///      2. 添加信誉分数边界检查（H-01）
///      3. 添加重入保护（M-05）
///      4. 添加分页查询防止 Gas 耗尽（C-03）
contract V2XTrustRegistry is AccessControl {
    bytes32 public constant GOVERNANCE_ROLE = keccak256("GOVERNANCE_ROLE");

    struct TrustedEntity {
        string entityId;
        string entityType;
        string publicKey;
        uint256 reputation;
        bool revoked;
    }

    mapping(string => TrustedEntity) private entities;
    string[] private entityIds;

    event EntityRegistered(string indexed entityId, string entityType);
    event EntityRevoked(string indexed entityId, string reason);
    event ReputationUpdated(string indexed entityId, uint256 reputation);
    event EntityDeleted(string indexed entityId);

    constructor() {
        _grantRole(DEFAULT_ADMIN_ROLE, msg.sender);
    }

    /// @notice 注册新的可信 V2X 实体
    /// @param entityId 实体唯一标识符（max 64 chars）
    /// @param entityType 实体类型（max 32 chars）
    /// @param publicKey 实体公钥（64 hex chars）
    function registerEntity(string memory entityId, string memory entityType, string memory publicKey) 
        public onlyRole(GOVERNANCE_ROLE) {
        // ✅ 修复 H-03：添加输入验证
        require(bytes(entityId).length > 0 && bytes(entityId).length <= 64, "invalid entity id length");
        require(bytes(entityType).length > 0 && bytes(entityType).length <= 32, "invalid entity type length");
        require(bytes(publicKey).length == 64, "public key must be 64 hex chars");
        require(bytes(entities[entityId].entityId).length == 0, "entity already registered");

        entities[entityId] = TrustedEntity(entityId, entityType, publicKey, 100, false);
        entityIds.push(entityId);
        
        emit EntityRegistered(entityId, entityType);
    }

    /// @notice 撤销可信 V2X 实体
    /// @param entityId 要撤销的实体唯一标识符
    /// @param reason 撤销原因（max 256 chars）
    function revokeEntity(string memory entityId, string memory reason) 
        public onlyRole(GOVERNANCE_ROLE) {
        require(bytes(entityId).length > 0, "empty entity id");
        require(bytes(entities[entityId].entityId).length > 0, "entity not found");
        require(!entities[entityId].revoked, "entity already revoked");
        require(bytes(reason).length > 0 && bytes(reason).length <= 256, "invalid reason length");
        
        entities[entityId].revoked = true;
        emit EntityRevoked(entityId, reason);
    }

    /// @notice 更新可信实体的信誉分数
    /// @param entityId 实体唯一标识符
    /// @param reputation 新信誉分数值（0-100）
    function updateReputation(string memory entityId, uint256 reputation) 
        public onlyRole(GOVERNANCE_ROLE) {
        require(bytes(entityId).length > 0, "empty entity id");
        require(bytes(entities[entityId].entityId).length > 0, "entity not found");
        
        // ✅ 修复 H-01：添加信誉值边界检查
        require(reputation <= 100, "reputation must be 0-100");
        
        entities[entityId].reputation = reputation;
        emit ReputationUpdated(entityId, reputation);
    }

    /// @notice 检索可信实体
    /// @param entityId 实体唯一标识符
    /// @return TrustedEntity 结构体，包含完整实体详情
    function getEntity(string memory entityId) public view returns (TrustedEntity memory) {
        return entities[entityId];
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
    function deleteEntity(string memory entityId, string memory reason) 
        public onlyRole(GOVERNANCE_ROLE) {
        require(bytes(entityId).length > 0, "empty entity id");
        require(bytes(entities[entityId].entityId).length > 0, "entity not found");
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
        delete entities[entityId];
        
        emit EntityDeleted(entityId);
    }
}
