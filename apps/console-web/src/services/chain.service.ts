/**
 * AegisDrive 3D 数字孪生前端 - 区块链服务
 *
 * 封装区块链相关 API 调用、Besu 联盟链管理与区块号格式转换。
 */
import * as chainApi from '@/api/chain'
import type { ChainStatus, Block, Transaction, Peer, Validator, ChainMetrics } from '@/types/api/chain'

/**
 * 获取链状态
 *
 * 含连接状态、最新区块号、链 ID、链模式与共识类型。
 * @returns 链状态
 */
export async function getChainStatus(): Promise<ChainStatus> {
  return chainApi.getChainStatus()
}

/**
 * 获取最新区块
 * @returns 最新区块信息
 */
export async function getLatestBlock(): Promise<Block> {
  return chainApi.getLatestBlock()
}

/**
 * 获取交易详情
 * @param txHash - 交易哈希（带 0x 前缀）
 * @returns 交易信息
 */
export async function getTransaction(txHash: string): Promise<Transaction> {
  return chainApi.getTransaction(txHash)
}

/**
 * 获取链节点列表
 * @returns 节点列表
 */
export async function getPeers(): Promise<Peer[]> {
  return chainApi.getPeers()
}

/**
 * 获取链指标摘要
 *
 * 含平均出块时间、交易总数、节点数、验证者数、平均 Gas 价格。
 * @returns 链指标摘要
 */
export async function getChainMetrics(): Promise<ChainMetrics> {
  return chainApi.getChainMetrics()
}

/**
 * 获取验证者列表
 * @returns 验证者列表
 */
export async function getValidators(): Promise<Validator[]> {
  return chainApi.getBesuValidators()
}

/**
 * Besu 管理
 *
 * 提供 Besu 联盟链客户端版本、网络、区块、节点、验证者、
 * 待处理投票、许可名单、链指标查询，以及节点许可投票操作。
 */
export const besuService = {
  /** 获取 Besu 客户端版本 */
  clientVersion: () => chainApi.getBesuClientVersion(),
  /** 获取 Besu 网络信息 */
  network: () => chainApi.getBesuNetwork(),
  /** 获取 Besu 最新区块 */
  latestBlock: () => chainApi.getBesuLatestBlock(),
  /** 获取 Besu 节点列表 */
  peers: () => chainApi.getBesuPeers(),
  /** 获取 Besu 验证者列表 */
  validators: () => chainApi.getBesuValidators(),
  /** 获取 Besu 待处理投票 */
  pendingVotes: () => chainApi.getBesuPendingVotes(),
  /** 获取 Besu 节点许可名单 */
  permissioningNodes: () => chainApi.getBesuPermissioningNodes(),
  /** 获取 Besu 账户许可名单 */
  permissioningAccounts: () => chainApi.getBesuPermissioningAccounts(),
  /** 获取 Besu 链指标摘要 */
  metrics: () => chainApi.getBesuMetrics(),
  /** 提议添加节点（节点许可投票） */
  proposeAddNode: (enode: string) => chainApi.proposeAddNode(enode),
  /** 提议移除节点（节点许可投票） */
  proposeRemoveNode: (enode: string) => chainApi.proposeRemoveNode(enode)
}

/**
 * 格式化区块号（hex → decimal）
 *
 * 将十六进制字符串形式的区块号（如 "0x14"）转换为十进制数字。
 * @param hexBlock - 十六进制区块号字符串
 * @returns 十进制区块号
 */
export function formatBlockNumber(hexBlock: string): number {
  return parseInt(hexBlock, 16)
}
