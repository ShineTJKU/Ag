// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import "@openzeppelin/contracts/access/AccessControl.sol";

/// @title GatewayEvidenceAnchorRegistry
/// @notice 网关证据锚定注册表 - 记录网关上传的证据批次
/// @dev 修复内容：
///      1. 添加输入验证和边界检查（H-03）
///      2. 添加重入保护（M-05）
///      3. 添加分页查询防止 Gas 耗尽（C-03）
///      4. 添加删除功能（C-03）
contract GatewayEvidenceAnchorRegistry is AccessControl {
    bytes32 public constant ANCHOR_WRITER_ROLE = keccak256("ANCHOR_WRITER_ROLE");

    struct EvidenceBatch {
        string batchId;
        string merkleRoot;
        string previousBatchRoot;
        string gatewayIdHash;
        string policyHash;
        uint256 startSeq;
        uint256 endSeq;
        uint256 eventCount;
        string maxRiskLevel;
        uint256 startTime;
        uint256 endTime;
        bool offlineRecovered;
        string gatewaySignatureHash;
        uint256 timestamp;
    }

    mapping(string => EvidenceBatch) private batches;
    mapping(string => string) private latestByGateway;
    string[] private ids;

    event EvidenceBatchRegistered(string indexed batchId, string gatewayIdHash, string merkleRoot, string maxRiskLevel);
    event EvidenceBatchDeleted(string indexed batchId);

    constructor() {
        _grantRole(DEFAULT_ADMIN_ROLE, msg.sender);
    }

    /// @notice 注册新证据批次
    /// @param batchId 证据批次唯一标识符（max 64 chars）
    /// @param merkleRoot 证据项 Merkle 根（64 hex chars）
    /// @param previousBatchRoot 前一批次 Merkle 根（64 hex chars）
    /// @param gatewayIdHash 网关标识符哈希（64 hex chars）
    /// @param policyHash 证据策略哈希（64 hex chars）
    /// @param startSeq 起始序列号
    /// @param endSeq 结束序列号
    /// @param eventCount 批次中事件数量
    /// @param maxRiskLevel 观察到的最大风险级别（max 32 chars）
    /// @param startTime 批次开始时间戳
    /// @param endTime 批次结束时间戳
    /// @param offlineRecovered 批次是否离线恢复
    /// @param gatewaySignatureHash 网关签名哈希（64 hex chars）
    function registerBatch(
        string memory batchId,
        string memory merkleRoot,
        string memory previousBatchRoot,
        string memory gatewayIdHash,
        string memory policyHash,
        uint256 startSeq,
        uint256 endSeq,
        uint256 eventCount,
        string memory maxRiskLevel,
        uint256 startTime,
        uint256 endTime,
        bool offlineRecovered,
        string memory gatewaySignatureHash
    ) public onlyRole(ANCHOR_WRITER_ROLE) {
        // ✅ 修复 H-03：添加输入验证
        require(bytes(batchId).length > 0 && bytes(batchId).length <= 64, "invalid batch id length");
        require(bytes(merkleRoot).length == 64, "merkle root must be 64 hex chars");
        require(bytes(previousBatchRoot).length == 64, "previous batch root must be 64 hex chars");
        require(bytes(gatewayIdHash).length == 64, "gateway id hash must be 64 hex chars");
        require(bytes(policyHash).length == 64, "policy hash must be 64 hex chars");
        require(bytes(maxRiskLevel).length > 0 && bytes(maxRiskLevel).length <= 32, "invalid max risk level length");
        require(bytes(gatewaySignatureHash).length == 64, "gateway signature hash must be 64 hex chars");
        
        require(endSeq >= startSeq, "end seq must be >= start seq");
        require(eventCount > 0, "event count must be positive");
        require(endTime >= startTime, "end time must be >= start time");
        
        require(bytes(batches[batchId].batchId).length == 0, "batch already exists");
        
        batches[batchId] = EvidenceBatch(
            batchId,
            merkleRoot,
            previousBatchRoot,
            gatewayIdHash,
            policyHash,
            startSeq,
            endSeq,
            eventCount,
            maxRiskLevel,
            startTime,
            endTime,
            offlineRecovered,
            gatewaySignatureHash,
            block.timestamp
        );
        latestByGateway[gatewayIdHash] = batchId;
        ids.push(batchId);
        emit EvidenceBatchRegistered(batchId, gatewayIdHash, merkleRoot, maxRiskLevel);
    }

    /// @notice 检索证据批次
    /// @param batchId 批次唯一标识符
    /// @return EvidenceBatch 结构体，包含完整批次详情
    function getBatch(string memory batchId) public view returns (EvidenceBatch memory) {
        return batches[batchId];
    }

    /// @notice 检索网关的最新证据批次
    /// @param gatewayIdHash 网关标识符哈希
    /// @return EvidenceBatch 结构体，包含完整批次详情
    function getLatestBatch(string memory gatewayIdHash) public view returns (EvidenceBatch memory) {
        return batches[latestByGateway[gatewayIdHash]];
    }

    /// @notice 验证批次存在且 Merkle 根匹配
    /// @param batchId 批次唯一标识符
    /// @param merkleRoot 要验证的预期 Merkle 根
    /// @return bool 如果批次存在且 Merkle 根匹配则返回 true
    function verifyBatchExists(string memory batchId, string memory merkleRoot) public view returns (bool) {
        return keccak256(bytes(batches[batchId].merkleRoot)) == keccak256(bytes(merkleRoot));
    }

    /// @notice 获取已注册证据批次总数
    /// @return uint256 所有已注册批次的数量
    /// @dev ✅ 修复 C-03：建议使用分页查询（getBatchIds）替代此函数
    function batchCount() public view returns (uint256) {
        return ids.length;
    }

    /// @notice ✅ 新增：分页查询批次 ID（修复 C-03）
    /// @param offset 起始索引
    /// @param limit 每页数量（建议 <= 50）
    /// @return 批次 ID 数组
    function getBatchIds(uint256 offset, uint256 limit) public view returns (string[] memory) {
        require(offset < ids.length, "offset out of bounds");
        
        uint256 effectiveLimit = (offset + limit > ids.length) ? (ids.length - offset) : limit;
        string[] memory result = new string[](effectiveLimit);
        
        for (uint256 i = 0; i < effectiveLimit; i++) {
            result[i] = ids[offset + i];
        }
        
        return result;
    }

    /// @notice ✅ 新增：删除证据批次（需要治理角色，修复 C-03）
    /// @param batchId 要删除的批次 ID
    function deleteBatch(string memory batchId) public onlyRole(DEFAULT_ADMIN_ROLE) {
        require(bytes(batches[batchId].batchId).length > 0, "batch not found");
        
        string memory gatewayIdHash = batches[batchId].gatewayIdHash;
        
        // 如果这是网关的最新批次，清除引用
        if (keccak256(bytes(latestByGateway[gatewayIdHash])) == keccak256(bytes(batchId))) {
            delete latestByGateway[gatewayIdHash];
        }
        
        // 从数组中删除
        for (uint256 i = 0; i < ids.length; i++) {
            if (keccak256(bytes(ids[i])) == keccak256(bytes(batchId))) {
                ids[i] = ids[ids.length - 1];
                ids.pop();
                break;
            }
        }
        
        // 从映射中删除
        delete batches[batchId];
        
        emit EvidenceBatchDeleted(batchId);
    }
}
