/**
 * AegisDrive Cloud API v12.11 区块链 API
 *
 * 对应接口文档第 5 章「区块链」。
 * 涵盖链状态、区块、交易、节点、验证者、链指标，以及 Besu 联盟链接口组。
 * baseURL 已含 `/api/v1`，故路径写 `/chain/...` 或 `/besu/...`。
 */
import { request, requestWithRetry } from './http'
import type {
  ChainStatus,
  Block,
  Transaction,
  Peer,
  ChainMetrics,
  Validator
} from '@/types/api/chain'

/**
 * 后端 /chain/status 原始响应类型
 * 后端返回: { status, block_number, chain_id, chain_mode, rpc_url }
 */
export interface RawChainStatus {
  status: string
  block_number: string
  chain_id: string | number
  chain_mode: string
  rpc_url?: string
}

/**
 * 将后端链状态响应映射为前端 ChainStatus 类型
 * 导出供 besu.ts 复用
 */
export function mapChainStatus(raw: RawChainStatus): ChainStatus {
  const mode = (raw.chain_mode || 'qbft-final') as ChainStatus['mode']
  return {
    connected: raw.status === 'connected',
    latest_block: raw.block_number || '',
    chain_id: typeof raw.chain_id === 'number' ? raw.chain_id : parseInt(raw.chain_id, 10) || 0,
    mode,
    consensus: mode === 'qbft-final' ? 'qbft' : 'clique',
  }
}

/**
 * 后端 /chain/block/latest 原始响应类型
 * 后端返回: { number, hash, timestamp, tx_count, gas_used, gas_limit }
 */
export interface RawBlock {
  number: number
  hash: string
  timestamp: string
  tx_count?: number
  gas_used?: number
  gas_limit?: number
  parent_hash?: string
  miner?: string
  transactions?: Transaction[]
}

/**
 * 将后端区块响应映射为前端 Block 类型
 * 导出供 besu.ts 复用
 */
export function mapBlock(raw: RawBlock): Block {
  return {
    number: raw.number || 0,
    hash: raw.hash || '',
    parent_hash: raw.parent_hash || '',
    timestamp: raw.timestamp || '',
    transactions: raw.transactions || [],
    miner: raw.miner || '',
    gas_used: raw.gas_used || 0,
    gas_limit: raw.gas_limit || 0,
  }
}

/**
 * 获取链状态
 *
 * 含连接状态、最新区块号、链 ID、链模式与共识类型，常用于大屏轮询。
 * - 接口：GET /chain/status
 * - 方法：GET
 * - 权限：需登录
 * @returns 链状态
 */
export function getChainStatus(): Promise<ChainStatus> {
  return requestWithRetry<RawChainStatus>({
    method: 'GET',
    url: '/chain/status'
  }).then(mapChainStatus)
}

/**
 * 获取合约列表
 *
 * - 接口：GET /chain/contracts
 * - 方法：GET
 * - 权限：需登录
 * @returns 合约列表
 */
export function getContracts(): Promise<unknown[]> {
  return request<unknown[]>({
    method: 'GET',
    url: '/chain/contracts'
  })
}

/**
 * 获取最新区块
 *
 * - 接口：GET /chain/block/latest
 * - 方法：GET
 * - 权限：需登录
 * @returns 最新区块信息
 */
export function getLatestBlock(): Promise<Block> {
  return request<RawBlock>({
    method: 'GET',
    url: '/chain/block/latest'
  }).then(mapBlock)
}

/**
 * 获取交易详情
 *
 * - 接口：GET /chain/tx/{txHash}
 * - 方法：GET
 * - 权限：需登录
 * @param txHash - 交易哈希（带 0x 前缀）
 * @returns 交易信息
 */
export function getTransaction(txHash: string): Promise<Transaction> {
  return request<Transaction>({
    method: 'GET',
    url: `/chain/tx/${txHash}`
  })
}

/**
 * 后端 Peer 原始响应类型
 * 后端返回: { enode, id, ip, status }
 */
export interface RawPeer {
  id?: string
  name?: string
  enode?: string
  ip?: string
  host?: string
  port?: number
  client_version?: string
  status?: string
}

/**
 * 将后端节点映射为前端 Peer 类型
 */
export function mapPeer(raw: RawPeer): Peer {
  return {
    id: raw.id ?? '',
    name: raw.name ?? raw.id ?? '',
    enode: raw.enode ?? '',
    host: raw.host ?? raw.ip ?? '',
    port: raw.port ?? 0,
    client_version: raw.client_version ?? '',
  }
}

/**
 * 后端 Validator 原始响应类型
 * 后端返回: { address, status }
 */
export interface RawValidator {
  address?: string
  status?: string
  active?: boolean
  proposer_priority?: number
}

/**
 * 将后端验证者映射为前端 Validator 类型
 */
export function mapValidator(raw: RawValidator): Validator {
  return {
    address: raw.address ?? '',
    active: raw.active ?? raw.status === 'active',
    proposer_priority: raw.proposer_priority ?? 0,
  }
}

/**
 * 后端 ChainMetrics 原始响应类型
 * 后端返回: { avg_block_time, avg_gas_price, peer_count, total_tx, validator_count }
 */
export interface RawChainMetrics {
  avg_block_time?: number
  block_time?: number
  avg_gas_price?: number | string
  gas_price_avg?: string
  peer_count?: number
  total_tx?: number
  tx_count?: number
  validator_count?: number
}

/**
 * 将后端链指标映射为前端 ChainMetrics 类型
 */
export function mapChainMetrics(raw: RawChainMetrics): ChainMetrics {
  return {
    block_time: raw.block_time ?? raw.avg_block_time ?? 0,
    tx_count: raw.tx_count ?? raw.total_tx ?? 0,
    peer_count: raw.peer_count ?? 0,
    validator_count: raw.validator_count ?? 0,
    gas_price_avg: raw.gas_price_avg ?? String(raw.avg_gas_price ?? 0),
  }
}

/**
 * 获取链节点列表
 *
 * - 接口：GET /chain/peers
 * - 方法：GET
 * - 权限：需登录
 * @returns 节点列表
 */
export function getPeers(): Promise<Peer[]> {
  return request<RawPeer[]>({
    method: 'GET',
    url: '/chain/peers'
  }).then(list => list.map(mapPeer))
}

/**
 * 获取链指标摘要
 *
 * 含平均出块时间、交易总数、节点数、验证者数、平均 Gas 价格。
 * - 接口：GET /chain/metrics/summary
 * - 方法：GET
 * - 权限：需登录
 * @returns 链指标摘要
 */
export function getChainMetrics(): Promise<ChainMetrics> {
  return request<RawChainMetrics>({
    method: 'GET',
    url: '/chain/metrics/summary'
  }).then(mapChainMetrics)
}

// ===================== Besu 联盟链接口组 =====================

/**
 * 获取 Besu 客户端版本
 *
 * - 接口：GET /besu/client-version
 * - 方法：GET
 * - 权限：需登录
 * @returns 客户端版本信息
 */
export function getBesuClientVersion(): Promise<{ version: string }> {
  return request<{ version: string }>({
    method: 'GET',
    url: '/besu/client-version'
  })
}

/**
 * 获取 Besu 网络信息
 *
 * - 接口：GET /besu/network
 * - 方法：GET
 * - 权限：需登录
 * @returns 网络信息
 */
export function getBesuNetwork(): Promise<unknown> {
  return request<unknown>({
    method: 'GET',
    url: '/besu/network'
  })
}

/**
 * 获取 Besu 最新区块
 *
 * - 接口：GET /besu/block/latest
 * - 方法：GET
 * - 权限：需登录
 * @returns 最新区块信息
 */
export function getBesuLatestBlock(): Promise<Block> {
  return request<RawBlock>({
    method: 'GET',
    url: '/besu/block/latest'
  }).then(mapBlock)
}

/**
 * 获取 Besu 节点列表
 *
 * - 接口：GET /besu/peers
 * - 方法：GET
 * - 权限：需登录
 * @returns 节点列表
 */
export function getBesuPeers(): Promise<Peer[]> {
  return request<RawPeer[]>({
    method: 'GET',
    url: '/besu/peers'
  }).then(list => list.map(mapPeer))
}

/**
 * 获取 Besu 验证者列表
 *
 * - 接口：GET /besu/validators
 * - 方法：GET
 * - 权限：需登录
 * @returns 验证者列表
 */
export function getBesuValidators(): Promise<Validator[]> {
  return request<RawValidator[]>({
    method: 'GET',
    url: '/besu/validators'
  }).then(list => list.map(mapValidator))
}

/**
 * 获取 Besu 待处理投票
 *
 * - 接口：GET /besu/pending-votes
 * - 方法：GET
 * - 权限：需登录
 * @returns 待处理投票列表
 */
export function getBesuPendingVotes(): Promise<unknown[]> {
  return request<unknown[]>({
    method: 'GET',
    url: '/besu/pending-votes'
  })
}

/**
 * 获取 Besu 节点许可名单
 *
 * - 接口：GET /besu/permissioning/nodes
 * - 方法：GET
 * - 权限：需登录
 * @returns 节点许可名单
 */
export function getBesuPermissioningNodes(): Promise<unknown[]> {
  return request<unknown[]>({
    method: 'GET',
    url: '/besu/permissioning/nodes'
  })
}

/**
 * 获取 Besu 账户许可名单
 *
 * - 接口：GET /besu/permissioning/accounts
 * - 方法：GET
 * - 权限：需登录
 * @returns 账户许可名单
 */
export function getBesuPermissioningAccounts(): Promise<unknown[]> {
  return request<unknown[]>({
    method: 'GET',
    url: '/besu/permissioning/accounts'
  })
}

/**
 * 获取 Besu 链指标摘要
 *
 * - 接口：GET /besu/metrics/summary
 * - 方法：GET
 * - 权限：需登录
 * @returns 链指标摘要
 */
export function getBesuMetrics(): Promise<ChainMetrics> {
  return request<RawChainMetrics>({
    method: 'GET',
    url: '/besu/metrics/summary'
  }).then(mapChainMetrics)
}

/**
 * 提议添加节点（节点许可投票）
 *
 * - 接口：POST /besu/permissioning/nodes/propose-add
 * - 方法：POST
 * - 权限：需 system:admin 权限
 * @param enode - 待添加节点的 enode URL
 * @returns 提议结果
 */
export function proposeAddNode(enode: string): Promise<unknown> {
  return request<unknown>({
    method: 'POST',
    url: '/besu/permissioning/nodes/propose-add',
    data: { enode }
  })
}

/**
 * 提议移除节点（节点许可投票）
 *
 * - 接口：POST /besu/permissioning/nodes/propose-remove
 * - 方法：POST
 * - 权限：需 system:admin 权限
 * @param enode - 待移除节点的 enode URL
 * @returns 提议结果
 */
export function proposeRemoveNode(enode: string): Promise<unknown> {
  return request<unknown>({
    method: 'POST',
    url: '/besu/permissioning/nodes/propose-remove',
    data: { enode }
  })
}
