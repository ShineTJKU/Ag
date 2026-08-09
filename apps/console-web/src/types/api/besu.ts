import type { Block, ChainMetrics, ChainStatus, Peer, Transaction, Validator } from '@/types/api/chain'

export type BesuNodeStatus = 'online' | 'offline' | 'syncing' | 'unknown'
export type BesuRpcStatus = 'healthy' | 'unhealthy' | 'unknown'
export type BesuNetworkHealth = 'healthy' | 'degraded' | 'offline' | 'unknown'
export type BesuAnchorStatus =
  | 'PENDING'
  | 'BATCHED'
  | 'TX_SUBMITTED'
  | 'PENDING_RECEIPT'
  | 'ANCHORED'
  | 'PARTIAL'
  | 'FAILED'
  | 'CHAIN_UNAVAILABLE'
  | 'MOCK_ONLY'
  | 'UNKNOWN'

export interface BesuValidatorIdentity {
  id: string
  name: string
  roleLabel: string
  containerName: string
  serviceName: string
}

export interface BesuValidatorNode extends BesuValidatorIdentity {
  address?: string
  status: BesuNodeStatus
  blockNumber?: number
  peerCount?: number
  rpcStatus: BesuRpcStatus
  consensusRole: 'validator'
  latestBlockTime?: string
  latestAnchorTxHash?: string
  latestEvidenceBatch?: string
  clientVersion?: string
  enode?: string
  proposerPriority?: number
}

export interface BesuNetworkOverview {
  networkName: string
  consensus: string
  validatorCount: number
  onlineValidators: number
  validatorSetAvailable: boolean
  topologyMode: 'cloudchain' | 'qbft-final'
  currentBlockHeight?: number
  latestAnchorEvidence?: string
  latestTxHash?: string
  networkHealth: BesuNetworkHealth
}

export interface BesuAnchorRecord {
  id: string
  evidenceId?: string
  batchId?: string
  status: BesuAnchorStatus
  txHash?: string
  blockNumber?: number
  anchoredAt?: string
  createdAt?: string
  source: 'batch' | 'event'
}

export interface BesuConsoleSnapshot {
  overview: BesuNetworkOverview
  validators: BesuValidatorNode[]
  chainStatus: ChainStatus | null
  latestBlock: Block | null
  latestBlocks: Block[]
  latestTransactions: Transaction[]
  peers: Peer[]
  validatorsRaw: Validator[]
  metrics: ChainMetrics | null
  anchorHistory: BesuAnchorRecord[]
  clientVersion?: string
  networkInfo?: unknown
  errors: string[]
}
