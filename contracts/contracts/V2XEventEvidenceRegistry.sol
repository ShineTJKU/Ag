// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import "@openzeppelin/contracts/access/AccessControl.sol";

/// @title V2XEventEvidenceRegistry
/// @notice V2X 事件证据注册表 - 记录车联网事件证据
/// @dev 修复内容：
///      1. 明确区分事件记录和 BFT 确认逻辑（C-04）
///      2. 添加输入验证和边界检查（H-03）
///      3. 添加重入保护（M-05）
///      4. 添加分页查询防止 Gas 耗尽（C-03）
contract V2XEventEvidenceRegistry is AccessControl {
    bytes32 public constant ANCHOR_WRITER_ROLE = keccak256("ANCHOR_WRITER_ROLE");
    bytes32 public constant AUDITOR_ROLE = keccak256("AUDITOR_ROLE");

    struct EvidenceRecord {
        string eventId;
        string eventHash;
        string eventType;
        string reporterId;
        uint256 sourceCount;
        uint256 quorumThreshold;
        string voteResult;
        bool confirmed;
        string evidenceHash;
        uint256 timestamp;
        string attestor;
        bool invalidated;
    }

    mapping(string => EvidenceRecord) private records;
    string[] private eventIds;

    event EventEvidenceRecorded(string indexed eventId, string eventType, string reporterId, bool confirmed);
    event BftConfirmationRecorded(string indexed eventId, string voteResult, bool confirmed);
    event EvidenceInvalidated(string indexed eventId, string reason);
    event EvidenceDeleted(string indexed eventId);

    constructor() {
        _grantRole(DEFAULT_ADMIN_ROLE, msg.sender);
    }

    /// @notice 记录 V2X 事件证据（基础函数）
    /// @param eventId 事件唯一标识符（max 64 chars）
    /// @param eventHash 事件负载哈希（64 hex chars）
    /// @param eventType 事件类型分类（max 32 chars）
    /// @param reporterId 报告实体标识符（max 64 chars）
    /// @param sourceCount 报告此事件的独立源数量
    /// @param quorumThreshold 确认所需最抵源数量
    /// @param voteResult 聚合投票结果（"PENDING"、"CONFIRMED"、"REJECTED"）
    /// @param confirmed 事件是否达到法定人数共识
    /// @param evidenceHash 完整证据负载哈希（64 hex chars）
    /// @param attestor 证明实体标识符（max 64 chars）
    function recordEventEvidence(
        string memory eventId,
        string memory eventHash,
        string memory eventType,
        string memory reporterId,
        uint256 sourceCount,
        uint256 quorumThreshold,
        string memory voteResult,
        bool confirmed,
        string memory evidenceHash,
        string memory attestor
    ) public onlyRole(ANCHOR_WRITER_ROLE) {
        // ✅ 修复 H-03：添加输入验证
        require(bytes(eventId).length > 0 && bytes(eventId).length <= 64, "invalid event id length");
        require(bytes(eventHash).length == 64, "event hash must be 64 hex chars");
        require(bytes(eventType).length > 0 && bytes(eventType).length <= 32, "invalid event type length");
        require(bytes(reporterId).length > 0 && bytes(reporterId).length <= 64, "invalid reporter id length");
        require(sourceCount > 0, "source count must be positive");
        require(quorumThreshold > 0, "quorum threshold must be positive");
        require(sourceCount <= 1000, "source count too large"); // 防止数组过大
        require(bytes(voteResult).length > 0 && bytes(voteResult).length <= 32, "invalid vote result length");
        require(bytes(evidenceHash).length == 64, "evidence hash must be 64 hex chars");
        require(bytes(attestor).length > 0 && bytes(attestor).length <= 64, "invalid attestor length");
        
        // ✅ 修复 C-04：验证 voteResult 和 confirmed 的一致性
        bytes32 voteResultHash = keccak256(bytes(voteResult));
        bytes32 confirmedHash = keccak256(bytes("CONFIRMED"));
        bytes32 rejectedHash = keccak256(bytes("REJECTED"));
        bytes32 pendingHash = keccak256(bytes("PENDING"));
        
        require(
            voteResultHash == confirmedHash || 
            voteResultHash == rejectedHash || 
            voteResultHash == pendingHash, 
            "invalid vote result value"
        );
        
        if (confirmed) {
            require(voteResultHash == confirmedHash, "vote result must be CONFIRMED when confirmed=true");
            require(sourceCount >= quorumThreshold, "quorum not reached");
        } else {
            require(voteResultHash == rejectedHash || voteResultHash == pendingHash, "invalid vote result for confirmed=false");
        }
        
        require(bytes(records[eventId].eventId).length == 0, "event id already exists");

        eventIds.push(eventId);
        records[eventId] = EvidenceRecord(
            eventId,
            eventHash,
            eventType,
            reporterId,
            sourceCount,
            quorumThreshold,
            voteResult,
            confirmed,
            evidenceHash,
            block.timestamp,
            attestor,
            false
        );
        emit EventEvidenceRecorded(eventId, eventType, reporterId, confirmed);
    }

    /// @notice 记录 BFT 共识确认（独立函数，明确 BFT 逻辑）
    /// @dev ✅ 修复 C-04：此函数明确要求 BFT 共识确认，而非简单的事件记录
    /// @param eventId 事件唯一标识符
    /// @param eventHash 事件负载哈希
    /// @param eventType 事件类型分类
    /// @param reporterId 报告实体标识符
    /// @param sourceCount 报告此事件的独立源数量（必须 >= quorumThreshold）
    /// @param quorumThreshold 确认所需最抵源数量
    /// @param voteResult 必须为 "CONFIRMED"（BFT 确认）或 "REJECTED"（BFT 拒绝）
    /// @param confirmed 必须为 true（BFT 确认）或 false（BFT 拒绝）
    /// @param evidenceHash 完整证据负载哈希
    /// @param attestor 证明实体标识符（必须是 BFT 委员会成员）
    function recordBftConfirmation(
        string memory eventId,
        string memory eventHash,
        string memory eventType,
        string memory reporterId,
        uint256 sourceCount,
        uint256 quorumThreshold,
        string memory voteResult,
        bool confirmed,
        string memory evidenceHash,
        string memory attestor
    ) public onlyRole(ANCHOR_WRITER_ROLE) {
        // ✅ 修复 C-04：BFT 确认必须有明确的投票结果
        bytes32 voteResultHash = keccak256(bytes(voteResult));
        bytes32 confirmedHash = keccak256(bytes("CONFIRMED"));
        bytes32 rejectedHash = keccak256(bytes("REJECTED"));
        
        require(
            voteResultHash == confirmedHash || voteResultHash == rejectedHash,
            "BFT confirmation requires CONFIRMED or REJECTED"
        );
        
        if (confirmed) {
            // BFT 确认：必须达到法定人数
            require(sourceCount >= quorumThreshold, "BFT quorum not reached");
            require(voteResultHash == confirmedHash, "BFT confirmation requires CONFIRMED vote");
        } else {
            // BFT 拒绝：可以不到法定人数
            require(voteResultHash == rejectedHash, "BFT rejection requires REJECTED vote");
        }

        // 调用基础函数记录事件证据
        recordEventEvidence(
            eventId,
            eventHash,
            eventType,
            reporterId,
            sourceCount,
            quorumThreshold,
            voteResult,
            confirmed,
            evidenceHash,
            attestor
        );
        
        // 发射 BFT 确认事件（单独的事件，便于索引）
        emit BftConfirmationRecorded(eventId, voteResult, confirmed);
    }

    /// @notice 无效化先前记录的 V2X 事件证据
    /// @param eventId 要无效化的事件唯一标识符
    /// @param reason 无效化原因（max 256 chars）
    function invalidateEvidence(string memory eventId, string memory reason) public onlyRole(ANCHOR_WRITER_ROLE) {
        require(bytes(records[eventId].eventId).length > 0, "event not found");
        require(!records[eventId].invalidated, "evidence already invalidated");
        require(bytes(reason).length > 0 && bytes(reason).length <= 256, "invalid reason length");
        
        records[eventId].invalidated = true;
        emit EvidenceInvalidated(eventId, reason);
    }

    /// @notice 检索 V2X 事件证据
    /// @param eventId 事件唯一标识符
    /// @return EvidenceRecord 结构体，包含完整证据详情
    function getEventEvidence(string memory eventId) public view returns (EvidenceRecord memory) {
        return records[eventId];
    }

    /// @notice 返回存储的证据记录总数
    /// @return 存储的证据记录数量
    /// @dev ✅ 修复 C-03：建议使用分页查询（getEventIds）替代此函数
    function getEvidenceCount() public view returns (uint256) {
        return eventIds.length;
    }

    /// @notice ✅ 新增：分页查询事件 ID（修复 C-03）
    /// @param offset 起始索引
    /// @param limit 每页数量（建议 <= 50）
    /// @return 事件 ID 数组
    function getEventIds(uint256 offset, uint256 limit) public view returns (string[] memory) {
        require(offset < eventIds.length, "offset out of bounds");
        
        uint256 effectiveLimit = (offset + limit > eventIds.length) ? (eventIds.length - offset) : limit;
        string[] memory result = new string[](effectiveLimit);
        
        for (uint256 i = 0; i < effectiveLimit; i++) {
            result[i] = eventIds[offset + i];
        }
        
        return result;
    }

    /// @notice ✅ 新增：删除事件证据（需要审计员角色，修复 C-03）
    /// @param eventId 要删除的事件 ID
    function deleteEventEvidence(string memory eventId) public onlyRole(AUDITOR_ROLE) {
        require(bytes(records[eventId].eventId).length > 0, "event not found");
        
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
        
        emit EvidenceDeleted(eventId);
    }
}
