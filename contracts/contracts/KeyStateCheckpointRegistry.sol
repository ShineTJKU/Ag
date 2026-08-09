// SPDX-License-Identifier: MIT
pragma solidity ^0.8.24;

import "@openzeppelin/contracts/access/AccessControl.sol";

/// @title KeyStateCheckpointRegistry
/// @notice RM2 KeyStateCheckpoint 链上锚定注册表（RM2-D2 §13 + RM2_P2_SCOPE_DECISIONS D/E）。
///
/// 定位（信任模型，强制）：
///   链上是跨主体信任锚，不是认证替代。KERI 的认证 / 完整 KEL 事件序列不在本合约内，
///   完整 KEL 不上链（RM2-D2 §13）。链上只锚定可验证的 checkpoint 摘要事实，供任何
///   审计者在链上独立验证一条 checkpoint 的存在与终局状态。
///
/// 生成链（RM2_P2_SCOPE_DECISIONS）：
///   KEL -> verify(keripy) -> VerifiedControlState -> KeyStateCheckpoint -> QBFT Finalized
///
/// 攻击面说明（对抗性设计）：
///   - 仅 CHECKPOINT_WRITER_ROLE 可 propose/finalize/dispute/supersede，杜绝任意地址伪造。
///   - propose 幂等（同 checkpointId 不能重复注册），重放受限于 checkpointId 唯一性。
///   - status 从 PROPOSED 只能流向 FINALIZED / DISPUTED / SUPERSEDED（无重入/无回退到 PROPOSED）。
///   - 事件参数清晰暴露 checkpointId/subjectHash/sequenceNumber/stateDigest/src，供链下读回。
///   - 无 fallback / receive 付费函数；不持有 ETH 的转移语义（除内建 EVM）。
contract KeyStateCheckpointRegistry is AccessControl {
    bytes32 public constant CHECKPOINT_WRITER_ROLE = keccak256("CHECKPOINT_WRITER_ROLE");

    // On-chain checkpoint status (RM2-D2 §13 合约侧子集；VERIFIED 为链下 DB 状态，不上链)。
    uint8 public constant S_PROPOSED   = 1;
    uint8 public constant S_FINALIZED  = 2;
    uint8 public constant S_DISPUTED   = 3;
    uint8 public constant S_SUPERSEDED = 4;

    // 链上只存 checkpoint 摘要事实（RM2-D2 §13）。全部为 bytes32 / uint256 定长，
    // 避免动态字符串存储与随之而来的 gas/占用面。
    struct CheckpointAnchor {
        bool      exists;                 // mapping 探测：0 地址哈希无法区分"未设置"与"全零"值
        bytes32   subjectHash;            // keccak256(规范化 subject_id)
        uint256   sequenceNumber;
        bytes32   stateDigest;            // canonical SHA256 链下独立重算的摘要
        bytes32   evidenceRoot;
        bytes32   policyVersionHash;
        uint8     status;                 // S_PROPOSED / S_FINALIZED / S_DISPUTED / S_SUPERSEDED
        uint256   proposedAt;             // 上链时间戳（block.timestamp）
        uint256   updatedAt;
        address   proposer;
    }

    mapping(bytes32 => CheckpointAnchor) private _anchors;

    event CheckpointProposed(
        bytes32 indexed checkpointId,
        bytes32 indexed subjectHash,
        uint256 indexed sequenceNumber,
        bytes32 stateDigest,
        uint256 src
    );
    event CheckpointFinalized(
        bytes32 indexed checkpointId,
        bytes32 indexed subjectHash,
        uint256 indexed sequenceNumber
    );
    event CheckpointDisputed(
        bytes32 indexed checkpointId,
        bytes32 indexed subjectHash,
        uint256 src
    );
    event CheckpointSuperseded(
        bytes32 indexed checkpointId,
        bytes32 indexed subjectHash,
        uint256 indexed sequenceNumber,
        bytes32 originalStateDigest
    );

    constructor() {
        _grantRole(DEFAULT_ADMIN_ROLE, msg.sender);
    }

    /// @notice 登记一条 checkpoint（PROPOSED）。checkpointId 必须是 32 字节哈希
    ///         （通常 = keccak256(subjectHash, sequenceNumber)），并保证唯一。
    /// 重新以相同 checkpointId 提交 -> revert（幂等防护，重放无法覆盖）。
    /// @param checkpointId     唯一 checkpoint 标识（32 字节）
    /// @param subjectHash      keccak256(规范化 subject_id)（RM2 checkpoint 主体）
    /// @param sequenceNumber   KERI 事件序列号（与 control_state.sequence 一致）
    /// @param stateDigest      canonical SHA256 state_digest（链下独立重算，链上不校验——它不是
    ///                         认证，只是锚定事实）
    /// @param evidenceRoot     approval 证据根（32 字节哈希，可为 0 当无）
    /// @param policyVersionHash  策略版本哈希（32 字节）
    /// @param src              CheckpointSource 枚举 ID（1=RKERI, 2=MANUAL；仅作事件溯源，非安全边界）
    function propose(
        bytes32 checkpointId,
        bytes32 subjectHash,
        uint256 sequenceNumber,
        bytes32 stateDigest,
        bytes32 evidenceRoot,
        bytes32 policyVersionHash,
        uint256 src
    ) external onlyRole(CHECKPOINT_WRITER_ROLE) {
        require(checkpointId != bytes32(0), "KSCR: empty checkpointId");
        require(_anchors[checkpointId].exists == false, "KSCR: checkpoint exists (idempotent)");
        // subjectHash 不能为裸 0 —— 我们要求调用方提交真实 hash（从不接受未设置值）。
        require(subjectHash != bytes32(0), "KSCR: empty subjectHash");

        _anchors[checkpointId] = CheckpointAnchor({
            exists: true,
            subjectHash: subjectHash,
            sequenceNumber: sequenceNumber,
            stateDigest: stateDigest,
            evidenceRoot: evidenceRoot,
            policyVersionHash: policyVersionHash,
            status: S_PROPOSED,
            proposedAt: block.timestamp,
            updatedAt: block.timestamp,
            proposer: msg.sender
        });
        emit CheckpointProposed(checkpointId, subjectHash, sequenceNumber, stateDigest, src);
    }

    /// @notice 终局化一条已登记 checkpoint（PROPOSED -> FINALIZED）。
    ///         QBFT FINALIZED 的链下判定由调用方完成；合约自身只保证状态机的合法推进，
    ///         不替代终局性证明。
    function finalize(bytes32 checkpointId) external onlyRole(CHECKPOINT_WRITER_ROLE) {
        CheckpointAnchor storage a = _anchors[checkpointId];
        require(a.exists, "KSCR: unknown checkpoint");
        require(a.status == S_PROPOSED, "KSCR: only PROPOSED can finalize");
        a.status = S_FINALIZED;
        a.updatedAt = block.timestamp;
        emit CheckpointFinalized(checkpointId, a.subjectHash, a.sequenceNumber);
    }

    /// @notice 标记争议（任意非 FINALIZED -> DISPUTED；冲突证据时业务冻结 DISPUTED）。
    function dispute(bytes32 checkpointId, uint256 src) external onlyRole(CHECKPOINT_WRITER_ROLE) {
        CheckpointAnchor storage a = _anchors[checkpointId];
        require(a.exists, "KSCR: unknown checkpoint");
        require(a.status != S_FINALIZED, "KSCR: finalized cannot be disputed");
        a.status = S_DISPUTED;
        a.updatedAt = block.timestamp;
        emit CheckpointDisputed(checkpointId, a.subjectHash, src);
    }

    /// @notice 使一条 checkpoint 过时（FINALIZED -> SUPERSEDED），用于更高 sequence 的新
    ///         checkpoint 取代它。保留 originalStateDigest 以便链下审计链可追。
    function supersede(bytes32 checkpointId, bytes32 originalStateDigest)
        external
        onlyRole(CHECKPOINT_WRITER_ROLE)
    {
        CheckpointAnchor storage a = _anchors[checkpointId];
        require(a.exists, "KSCR: unknown checkpoint");
        require(a.status == S_FINALIZED, "KSCR: only finalized can supersede");
        a.status = S_SUPERSEDED;
        a.updatedAt = block.timestamp;
        emit CheckpointSuperseded(checkpointId, a.subjectHash, a.sequenceNumber, originalStateDigest);
    }

    /// @notice 只读：返回链上锚定的一条 checkpoint（含 exists 标志）。
    function getCheckpoint(bytes32 checkpointId)
        external
        view
        returns (
            bool exists,
            bytes32 subjectHash,
            uint256 sequenceNumber,
            bytes32 stateDigest,
            bytes32 evidenceRoot,
            bytes32 policyVersionHash,
            uint8 status,
            uint256 proposedAt,
            uint256 updatedAt
        )
    {
        CheckpointAnchor storage a = _anchors[checkpointId];
        exists = a.exists;
        subjectHash = a.subjectHash;
        sequenceNumber = a.sequenceNumber;
        stateDigest = a.stateDigest;
        evidenceRoot = a.evidenceRoot;
        policyVersionHash = a.policyVersionHash;
        status = a.status;
        proposedAt = a.proposedAt;
        updatedAt = a.updatedAt;
    }

    /// @notice 只读：该 checkpoint 是否已经 FINALIZED（审计/读回的便捷断言）。
    function isFinalized(bytes32 checkpointId) external view returns (bool) {
        CheckpointAnchor storage a = _anchors[checkpointId];
        return a.exists && a.status == S_FINALIZED;
    }
}
