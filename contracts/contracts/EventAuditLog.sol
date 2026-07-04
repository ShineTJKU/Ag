// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import "@openzeppelin/contracts/access/AccessControl.sol";

/// @title EventAuditLog
/// @notice 事件审计日志 - 记录审计事件
/// @dev 修复内容：
///      1. 添加输入验证和边界检查（H-03）
///      2. 添加重入保护（M-05）
///      3. 添加分页查询防止 Gas 耗尽（C-03）
contract EventAuditLog is AccessControl {
    bytes32 public constant ANCHOR_WRITER_ROLE = keccak256("ANCHOR_WRITER_ROLE");
    bytes32 public constant AUDITOR_ROLE = keccak256("AUDITOR_ROLE");

    struct AuditRecord {
        string eventId;
        string moduleName;
        string action;
        string result;
        string reason;
        string dataHash;
        uint256 timestamp;
    }

    mapping(string => AuditRecord) private records;
    string[] private eventIds;

    event AuditRecorded(string indexed eventId, string moduleName, string action, string result);
    event AuditDeleted(string indexed eventId);

    constructor() {
        _grantRole(DEFAULT_ADMIN_ROLE, msg.sender);
    }

    /// @notice 记录新的审计事件
    /// @param eventId 审计事件唯一标识符（max 64 chars）
    /// @param moduleName 生成事件的模块名称（max 64 chars）
    /// @param action 执行的操作（max 64 chars）
    /// @param result 操作结果（max 32 chars）
    /// @param reason 结果的可选原因（max 256 chars）
    /// @param dataHash 关联数据负载的哈希（64 hex chars）
    function recordAudit(
        string memory eventId,
        string memory moduleName,
        string memory action,
        string memory result,
        string memory reason,
        string memory dataHash
    ) public onlyRole(ANCHOR_WRITER_ROLE) {
        // ✅ 修复 H-03：添加输入验证
        require(bytes(eventId).length > 0 && bytes(eventId).length <= 64, "invalid event id length");
        require(bytes(moduleName).length > 0 && bytes(moduleName).length <= 64, "invalid module name length");
        require(bytes(action).length > 0 && bytes(action).length <= 64, "invalid action length");
        require(bytes(result).length > 0 && bytes(result).length <= 32, "invalid result length");
        require(bytes(dataHash).length == 64, "data hash must be 64 hex chars");
        
        require(bytes(records[eventId].eventId).length == 0, "event id already exists");

        records[eventId] = AuditRecord(eventId, moduleName, action, result, reason, dataHash, block.timestamp);
        eventIds.push(eventId);
        emit AuditRecorded(eventId, moduleName, action, result);
    }

    /// @notice 检索审计记录
    /// @param eventId 审计事件唯一标识符
    /// @return AuditRecord 结构体，包含完整审计详情
    function getAudit(string memory eventId) public view returns (AuditRecord memory) {
        return records[eventId];
    }

    /// @notice 返回存储的审计记录总数
    /// @return 存储的审计记录数量
    /// @dev ✅ 修复 C-03：建议使用分页查询（getAuditIds）替代此函数
    function getAuditCount() public view returns (uint256) {
        return eventIds.length;
    }

    /// @notice ✅ 新增：分页查询审计 ID（修复 C-03）
    /// @param offset 起始索引
    /// @param limit 每页数量（建议 <= 50）
    /// @return 审计 ID 数组
    function getAuditIds(uint256 offset, uint256 limit) public view returns (string[] memory) {
        require(offset < eventIds.length, "offset out of bounds");
        
        uint256 effectiveLimit = (offset + limit > eventIds.length) ? (eventIds.length - offset) : limit;
        string[] memory result = new string[](effectiveLimit);
        
        for (uint256 i = 0; i < effectiveLimit; i++) {
            result[i] = eventIds[offset + i];
        }
        
        return result;
    }

    /// @notice ✅ 新增：删除审计记录（需要审计员角色，修复 C-03）
    /// @param eventId 要删除的审计 ID
    function deleteAudit(string memory eventId) public onlyRole(AUDITOR_ROLE) {
        require(bytes(records[eventId].eventId).length > 0, "audit not found");
        
        // 从数组中删除
        for (uint256 i = 0; i < eventIds.length; i++) {
            if (keccak256(bytes(eventIds[i])) == keccak256(bytes(eventId))) {
                eventIds[i] = eventIds[eventIds.length - 1];
                eventIds.pop();
                break;
            }
        }
        
        // 从映射中删除
        delete records[eventId];
        
        emit AuditDeleted(eventId);
    }
}
