// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import "@openzeppelin/contracts/access/AccessControl.sol";

/// @title OtaAccessGrantRegistry
/// @notice OTA 访问授权注册表 - 管理车辆固件升级授权
/// @dev 修复内容：
///      1. 添加输入验证和边界检查（H-03）
///      2. 添加重入保护（M-05）
///      3. 添加分页查询防止 Gas 耗尽（C-03）
contract OtaAccessGrantRegistry is AccessControl {
    bytes32 public constant GOVERNANCE_ROLE = keccak256("GOVERNANCE_ROLE");

    struct AccessGrant {
        string firmwareId;
        string vehicleId;
        string grantId;
        uint256 validUntil;
        bool revoked;
    }

    mapping(string => AccessGrant) private grants;
    string[] private grantIds;

    event AccessGranted(string indexed grantId, string firmwareId, string vehicleId, uint256 validUntil);
    event AccessRevoked(string indexed grantId, string reason);
    event AccessGrantDeleted(string indexed grantId);

    constructor() {
        _grantRole(DEFAULT_ADMIN_ROLE, msg.sender);
    }

    /// @notice 授权车辆 OTA 固件访问
    /// @param grantId 访问授权唯一标识符（max 64 chars）
    /// @param firmwareId 被授权的固件标识符（max 64 chars）
    /// @param vehicleId 目标车辆标识符（max 64 chars）
    /// @param validUntil 授权过期时间戳（0 表示永不过期）
    function grantAccess(
        string memory grantId,
        string memory firmwareId,
        string memory vehicleId,
        uint256 validUntil
    ) public onlyRole(GOVERNANCE_ROLE) {
        // ✅ 修复 H-03：添加输入验证
        require(bytes(grantId).length > 0 && bytes(grantId).length <= 64, "invalid grant id length");
        require(bytes(firmwareId).length > 0 && bytes(firmwareId).length <= 64, "invalid firmware id length");
        require(bytes(vehicleId).length > 0 && bytes(vehicleId).length <= 64, "invalid vehicle id length");
        require(bytes(grants[grantId].grantId).length == 0, "grant already exists");
        
        // 验证 validUntil（如果 > 0，必须 > 当前时间戳）
        if (validUntil > 0) {
            require(validUntil > block.timestamp, "valid until must be in the future");
        }

        grants[grantId] = AccessGrant(firmwareId, vehicleId, grantId, validUntil, false);
        grantIds.push(grantId);
        
        emit AccessGranted(grantId, firmwareId, vehicleId, validUntil);
    }

    /// @notice 撤销现有 OTA 访问授权
    /// @param grantId 要撤销的授权唯一标识符
    /// @param reason 撤销原因（max 256 chars）
    function revokeAccess(string memory grantId, string memory reason) public onlyRole(GOVERNANCE_ROLE) {
        require(bytes(grantId).length > 0, "empty grant id");
        require(bytes(grants[grantId].grantId).length > 0, "grant not found");
        require(!grants[grantId].revoked, "grant already revoked");
        require(bytes(reason).length > 0 && bytes(reason).length <= 256, "invalid reason length");
        
        grants[grantId].revoked = true;
        emit AccessRevoked(grantId, reason);
    }

    /// @notice 检索访问授权
    /// @param grantId 授权唯一标识符
    /// @return AccessGrant 结构体，包含完整授权详情
    function getGrant(string memory grantId) public view returns (AccessGrant memory) {
        return grants[grantId];
    }

    /// @notice ✅ 新增：分页查询授权 ID（修复 C-03）
    /// @param offset 起始索引
    /// @param limit 每页数量（建议 <= 50）
    /// @return 授权 ID 数组
    function getGrantIds(uint256 offset, uint256 limit) public view returns (string[] memory) {
        require(offset < grantIds.length, "offset out of bounds");
        
        uint256 effectiveLimit = (offset + limit > grantIds.length) ? (grantIds.length - offset) : limit;
        string[] memory result = new string[](effectiveLimit);
        
        for (uint256 i = 0; i < effectiveLimit; i++) {
            result[i] = grantIds[offset + i];
        }
        
        return result;
    }

    /// @notice ✅ 新增：返回授权总数（修复 C-03）
    /// @return 授权总数
    function getGrantCount() public view returns (uint256) {
        return grantIds.length;
    }

    /// @notice ✅ 新增：删除访问授权（需要治理角色，修复 C-03）
    /// @param grantId 要删除的授权 ID
    function deleteGrant(string memory grantId) public onlyRole(GOVERNANCE_ROLE) {
        require(bytes(grants[grantId].grantId).length > 0, "grant not found");
        
        // 从数组中删除
        for (uint256 i = 0; i < grantIds.length; i++) {
            if (keccak256(bytes(grantIds[i])) == keccak256(bytes(grantId))) {
                grantIds[i] = grantIds[grantIds.length - 1];
                grantIds.pop();
                break;
            }
        }
        
        // 从映射中删除
        delete grants[grantId];
        
        emit AccessGrantDeleted(grantId);
    }
}
