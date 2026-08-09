/**
 * AegisDrive Besu 四节点联盟链只读 API
 *
 * 这个 client 只暴露管理控制台需要的查询接口，不导出节点增删、
 * Docker 重启、清空链数据等高风险操作。
 */
import { request } from './http'
import { mapBlock, mapChainStatus, mapPeer, mapValidator, mapChainMetrics } from './chain'
import type { RawBlock, RawChainStatus, RawPeer, RawValidator, RawChainMetrics } from './chain'
import type { Block, ChainMetrics, ChainStatus, Peer, Transaction, Validator } from '@/types/api/chain'
import { mapEvidenceBatch, mapEvidenceEvent } from './evidence'
import type { RawEvidenceBatch, RawEvidenceEvent } from './evidence'
import type { EvidenceBatch, EvidenceEvent } from '@/types/api/evidence'
import type { BesuAnchorRecord } from '@/types/api/besu'

const BESU_READ_TIMEOUT_MS = 6000

type BesuPeersResponse = RawPeer[] | {
  connected?: boolean
  peer_count?: number
  peers?: RawPeer[]
}

type BesuValidatorsResponse = RawValidator[] | {
  validators?: RawValidator[]
}

export function getBesuChainStatus(): Promise<ChainStatus> {
  return request<RawChainStatus>({
    method: 'GET',
    url: '/chain/status',
    timeout: BESU_READ_TIMEOUT_MS
  }).then(mapChainStatus)
}

export function getBesuClientVersion(): Promise<{ version: string }> {
  return request<{ version: string }>({
    method: 'GET',
    url: '/besu/client-version',
    timeout: BESU_READ_TIMEOUT_MS
  })
}

export function getBesuNetwork(): Promise<unknown> {
  return request<unknown>({
    method: 'GET',
    url: '/besu/network',
    timeout: BESU_READ_TIMEOUT_MS
  })
}

export function getBesuLatestBlock(): Promise<Block> {
  return request<RawBlock>({
    method: 'GET',
    url: '/besu/block/latest',
    timeout: BESU_READ_TIMEOUT_MS
  }).then(mapBlock)
}

export async function getBesuLatestBlocks(): Promise<Block[]> {
  const block = await getBesuLatestBlock()
  return block ? [block] : []
}

export async function getBesuLatestTransactions(): Promise<Transaction[]> {
  const block = await getBesuLatestBlock()
  return block?.transactions ?? []
}

export function getBesuPeers(): Promise<Peer[]> {
  return request<BesuPeersResponse>({
    method: 'GET',
    url: '/besu/peers',
    timeout: BESU_READ_TIMEOUT_MS
  }).then(payload => {
    const list = Array.isArray(payload) ? payload : (payload.peers ?? [])
    return list.map(mapPeer)
  })
}

export function getBesuValidators(): Promise<Validator[]> {
  return request<BesuValidatorsResponse>({
    method: 'GET',
    url: '/besu/validators',
    timeout: BESU_READ_TIMEOUT_MS
  }).then(payload => {
    const list = Array.isArray(payload) ? payload : (payload.validators ?? [])
    return list.map(mapValidator)
  })
}

export async function getValidatorDetail(validatorId: string): Promise<Validator | null> {
  const validators = await getBesuValidators()
  return validators.find((validator) => validator.address === validatorId) ?? null
}

export function getBesuMetrics(): Promise<ChainMetrics> {
  return request<RawChainMetrics>({
    method: 'GET',
    url: '/besu/metrics/summary',
    timeout: BESU_READ_TIMEOUT_MS
  }).then(mapChainMetrics)
}

export function getBesuPermissioningNodes(): Promise<unknown[]> {
  return request<unknown[]>({
    method: 'GET',
    url: '/besu/permissioning/nodes',
    timeout: BESU_READ_TIMEOUT_MS
  })
}

export function getEvidenceBatchesForBesu(): Promise<EvidenceBatch[]> {
  return request<RawEvidenceBatch[]>({
    method: 'GET',
    url: '/evidence/batches',
    timeout: BESU_READ_TIMEOUT_MS
  }).then(list => list.map(mapEvidenceBatch))
}

export function getEvidenceEventsForBesu(): Promise<EvidenceEvent[]> {
  return request<RawEvidenceEvent[]>({
    method: 'GET',
    url: '/evidence/events',
    params: { limit: 50 },
    timeout: BESU_READ_TIMEOUT_MS
  }).then(list => list.map(mapEvidenceEvent))
}

export async function getBesuAnchorHistory(): Promise<BesuAnchorRecord[]> {
  const batches = await getEvidenceBatchesForBesu()
  return batches.map((batch) => ({
    id: batch.batch_id,
    batchId: batch.batch_id,
    status: batch.status ?? 'UNKNOWN',
    txHash: batch.tx_hash ?? undefined,
    blockNumber: batch.block_number ?? undefined,
    anchoredAt: undefined,
    createdAt: batch.created_at,
    source: 'batch'
  }))
}
