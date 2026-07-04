/**
 * AegisDrive Cloud API v12.11 区块链类型
 *
 * 对应接口文档第 5 章「区块链」。
 * 涵盖链状态、区块、交易、节点、验证者、链指标等数据结构。
 */

/** 链模式枚举 */
export type ChainMode = 'cloudchain' | 'qbft-final'

/** 共识类型枚举 */
export type ConsensusType = 'clique' | 'qbft'

/** 链状态 */
export interface ChainStatus {
  /** 是否已连接 */
  connected: boolean
  /** 最新区块号，十六进制字符串（如 "0x14"） */
  latest_block: string
  /** 链 ID */
  chain_id: number
  /** 链模式：cloudchain（单节点 Clique）或 qbft-final（多节点 QBFT 联盟链） */
  mode: ChainMode
  /** 共识类型：clique（单节点）或 qbft（联盟链） */
  consensus: ConsensusType
}

/** 区块信息 */
export interface Block {
  /** 区块号 */
  number: number
  /** 区块哈希，带 0x 前缀 */
  hash: string
  /** 父区块哈希，带 0x 前缀 */
  parent_hash: string
  /** 区块时间戳，ISO 8601 格式或 Unix 时间戳 */
  timestamp: string
  /** 区块包含的交易列表 */
  transactions: Transaction[]
  /** 出块者地址，带 0x 前缀 */
  miner: string
  /** 已使用 Gas 量 */
  gas_used: number
  /** Gas 上限 */
  gas_limit: number
}

/** 交易信息 */
export interface Transaction {
  /** 交易哈希，带 0x 前缀的 64 位十六进制字符串 */
  hash: string
  /** 发送方地址，带 0x 前缀 */
  from: string
  /** 接收方地址，带 0x 前缀 */
  to: string
  /** 转账金额（wei） */
  value: string
  /** Gas 限制 */
  gas: number
  /** Gas 价格（wei） */
  gas_price: string
  /** 发送方 nonce */
  nonce: number
  /** 交易输入数据，带 0x 前缀的十六进制字符串 */
  input: string
  /** 所在区块号 */
  block_number: number
  /** 所在区块哈希，带 0x 前缀 */
  block_hash: string
  /** 在区块中的交易索引 */
  transaction_index: number
}

/** 链节点信息 */
export interface Peer {
  /** 节点 ID */
  id: string
  /** 节点名称 */
  name: string
  /** enode URL */
  enode: string
  /** 主机地址 */
  host: string
  /** 端口 */
  port: number
  /** 客户端版本 */
  client_version: string
}

/** 验证者信息 */
export interface Validator {
  /** 验证者地址，带 0x 前缀 */
  address: string
  /** 是否活跃 */
  active: boolean
  /** 提议者优先级 */
  proposer_priority: number
}

/** 链指标摘要 */
export interface ChainMetrics {
  /** 平均出块时间（秒） */
  block_time: number
  /** 交易总数 */
  tx_count: number
  /** 节点数 */
  peer_count: number
  /** 验证者数 */
  validator_count: number
  /** 平均 Gas 价格（wei） */
  gas_price_avg: string
}

/** 合约信息 */
export interface Contract {
  /** 合约名称 */
  name: string
  /** 合约地址，带 0x 前缀 */
  address: string
  /** 合约 ABI */
  abi: unknown[]
}
