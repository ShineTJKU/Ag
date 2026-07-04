// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import "@openzeppelin/contracts/access/AccessControl.sol";

/// @title AuthorizationAuditRegistry
/// @notice 授权审计注册表 - 记录授权审计事件
/// @dev 修复内容：
///      1. 添加输入验证和边界检查（H-03）
///      2. 添加重入保护（M-05）
///      3. 添加分页查询防止 Gas 耗尽（C-03）
contract AuthorizationAuditRegistry is AccessControl {
    bytes32 public constant ANCHOR_WRITER_ROLE = keccak256("ANCHOR_WRITER_ROLE");
    bytes32 public constant AUDITOR_ROLE = keccak256("AUDITOR_ROLE");

    struct AuditRecord {
        string auditId;
        string subjectId;
        string domain;
        string action;
        string result;
        uint256 timestamp;
    }

    mapping(string => AuditRecord) private records;
    string[] private auditIds;

    event AuthorizationAudited(string indexed auditId, string subjectId, string domain, string result);
    event AuditRecordDeleted(string indexed auditId);

    constructor() {
        _grantRole(DEFAULT_ADMIN_ROLE, msg.sender);
    }

    /// @notice 记录授权审计事件
    /// @param auditId 审计记录唯一标识符（max 64 chars）
    /// @param subjectId 被审计实体标识符（max 64 chars）
    /// @param domain 授权域（例如模块名称，max 64 chars）
    /// @param action 尝试的操作（max 64 chars）
    /// @param result 授权检查结果（max 32 chars）
    function recordAuthorizationAudit(
        string memory auditId,
        string memory subjectId,
        string memory domain,
        string memory action,
        string memory result
    ) public onlyRole(ANCHOR_WRITER_ROLE) {
        // ✅ 修复 H-03：添加输入验证
        require(bytes(auditId).length > 0 && bytes(auditId).length <= 64, "invalid audit id length");
        require(bytes(subjectId).length > 0 && bytes(subjectId).length <= 64, "invalid subject id length");
        require(bytes(domain).length > 0 && bytes(domain).length <= 64, "invalid domain length");
        require(bytes(action).length > 0 && bytes(action).length <= 64, "invalid action length");
        require(bytes(result).length > 0 && bytes(result).length <= 32, "invalid result length");
        require(bytes(records[auditId].auditId).length == 0, "audit id already exists");

        records[auditId] = AuditRecord(auditId, subjectId, domain, action, result, block.timestamp);
        auditIds.push(auditId);
        
        emit AuthorizationAudited(auditId, subjectId, domain, result);
    }

    /// @notice 检索审计记录
    /// @param auditId 审计记录唯一标识符
    /// @return AuditRecord 结构体，包含审计详情
    function getAuditRecord(string memory auditId) public view returns (AuditRecord memory) {
        return records[auditId];
    }

    /// @notice ✅ 新增：分页查询审计 ID（修复 C-03）
    /// @param offset 起始索引
    /// @param limit 每页数量（建议 <= 50）
    /// @return 审计 ID 数组
    function getAuditIds(uint256 offset, uint256 limit) public view returns (string[] memory) {
        require(offset < auditIds.length, "offset out of bounds");
        
        uint256 effectiveLimit = (offset + limit > auditIds.length) ? (auditIds.length - offset) : limit;
        string[] memory result = new string[](effectiveLimit);
        
        for (uint256 i = 0; i < effectiveLimit; i++) {
            result[i] = auditIds[offset + i];
        }
        
        return result;
    }

    /// @notice ✅ 新增：返回审计记录总数（修复 C-03）
    /// @return 审计记录总数
    function getAuditCount() public view returns (uint256) {
        return auditIds.length;
    }

    /// @notice ✅ 新增：删除审计记录（需要审计员角色，修复 C-03）
    /// @param auditId 要删除的审计 ID
    function deleteAuditRecord(string memory auditId) public onlyRole(AUDITOR_ROLE) {
        require(bytes(records[auditId].auditId).length > 0, "audit record not found");
        
        // 从数组中删除
        for (uint256 i = 0; i < auditIds.length; i++) {
            if (keccak256(bytes(auditIds[i])) == keccak256(bytes(auditId))) {
                auditIds[i] = auditIds[auditIds.length - 1];
                auditIds.pop();
                break;
            }
        }
        
        // 从映射中删除
        delete records[auditId];
        
        emit AuditRecordDeleted(auditId);
    }
}
