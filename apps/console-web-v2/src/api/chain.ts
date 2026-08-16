import { apiClient, type V2ApiClient } from './client'

export interface ChainStatusDto { connected: boolean; status: string; chain_mode: string; chain_id: string | number | null; block_number: string | number | null }
export interface ChainBlockDto { connected: boolean; number: number | null; hash: string; parent_hash: string; timestamp: string; tx_count: number | null; gas_used: number | null; gas_limit: number | null; miner: string }
export interface ChainNetworkDto { connected: boolean; chain_id: number | string | null; network_id: number | string | null; protocol: string; consensus: string }
export interface ChainPeersDto { connected: boolean; peer_count: number | null; peers_available: boolean; peers: Array<Record<string, unknown>> }
export interface ChainValidatorDto { address: string; status: string }
export interface ChainContractDto { name: string; address: string; version: string; code_verified: string; runtime_hash_match: string; source: string; deployment_tx_hash: string; deployment_block: number | null; runtime_code_hash: string }
export interface ChainSnapshotDto { status: ChainStatusDto; block: ChainBlockDto; network: ChainNetworkDto; peers: ChainPeersDto; validators: ChainValidatorDto[]; contracts: ChainContractDto[] }

function record(value: unknown): Record<string, unknown> { return value && typeof value === 'object' ? value as Record<string, unknown> : {} }
function payload(value: unknown): unknown { return record(value).data }
function listPayload(value: unknown): unknown[] { const data = payload(value); return Array.isArray(data) ? data : Array.isArray(record(data).items) ? record(data).items as unknown[] : [] }
function stringValue(value: unknown): string { return typeof value === 'string' ? value : '' }
function numberOrNull(value: unknown): number | null { return typeof value === 'number' && Number.isFinite(value) ? value : null }
function positiveNumber(value: unknown): number | null { const n = numberOrNull(value); return n !== null && n >= 0 ? n : null }
function boolValue(value: unknown): boolean { return value === true }

export function parseChainStatus(raw: unknown): ChainStatusDto { const data = record(payload(raw)); return { connected: boolValue(data.connected) || ['connected', 'healthy', 'up'].includes(stringValue(data.status).toLowerCase()), status: stringValue(data.status) || 'UNKNOWN', chain_mode: stringValue(data.chain_mode) || 'UNKNOWN', chain_id: typeof data.chain_id === 'string' || typeof data.chain_id === 'number' ? data.chain_id : null, block_number: typeof data.block_number === 'string' || typeof data.block_number === 'number' ? data.block_number : null } }
export function parseChainBlock(raw: unknown): ChainBlockDto { const data = record(payload(raw)); return { connected: boolValue(data.connected), number: positiveNumber(data.number), hash: stringValue(data.hash), parent_hash: stringValue(data.parent_hash), timestamp: stringValue(data.timestamp), tx_count: positiveNumber(data.tx_count), gas_used: positiveNumber(data.gas_used), gas_limit: positiveNumber(data.gas_limit), miner: stringValue(data.miner) } }
export function parseChainNetwork(raw: unknown): ChainNetworkDto { const data = record(payload(raw)); return { connected: boolValue(data.connected), chain_id: typeof data.chain_id === 'string' || typeof data.chain_id === 'number' ? data.chain_id : null, network_id: typeof data.network_id === 'string' || typeof data.network_id === 'number' ? data.network_id : null, protocol: stringValue(data.protocol) || 'UNKNOWN', consensus: stringValue(data.consensus) || 'UNKNOWN' } }
export function parseChainPeers(raw: unknown): ChainPeersDto { const data = record(payload(raw)); return { connected: boolValue(data.connected), peer_count: positiveNumber(data.peer_count), peers_available: boolValue(data.peers_available), peers: Array.isArray(data.peers) ? data.peers.map(record) : [] } }
export function parseChainValidators(raw: unknown): ChainValidatorDto[] { return listPayload(raw).map((item) => { const row = record(item); return { address: stringValue(row.address), status: stringValue(row.status) || 'UNKNOWN' } }).filter((item) => item.address) }
export function parseChainContracts(raw: unknown): ChainContractDto[] { return listPayload(raw).map((item) => { const row = record(item); return { name: stringValue(row.name), address: stringValue(row.address), version: stringValue(row.version) || 'UNKNOWN', code_verified: stringValue(row.code_verified) || 'UNKNOWN', runtime_hash_match: stringValue(row.runtime_hash_match) || 'UNKNOWN', source: stringValue(row.source) || 'UNKNOWN', deployment_tx_hash: stringValue(row.deployment_tx_hash), deployment_block: positiveNumber(row.deployment_block), runtime_code_hash: stringValue(row.runtime_code_hash) } }).filter((item) => item.name) }

export function decodeBlockNumber(value: string | number | null): number | null { if (typeof value === 'number' && Number.isFinite(value)) return value; if (typeof value === 'string' && /^0x[0-9a-f]+$/i.test(value)) return parseInt(value, 16); if (typeof value === 'string' && /^\d+$/.test(value)) return Number(value); return null }

export async function getChainSnapshot(client: Pick<V2ApiClient, 'get'> = apiClient, signal?: AbortSignal): Promise<ChainSnapshotDto> {
  const [statusRaw, blockRaw, networkRaw, peersRaw, validatorsRaw, contractsRaw] = await Promise.all([
    client.get<unknown>('/v1/chain/status', { signal }),
    client.get<unknown>('/v1/chain/block/latest', { signal }),
    client.get<unknown>('/v1/besu/network', { signal }),
    client.get<unknown>('/v1/chain/peers', { signal }),
    client.get<unknown>('/v1/besu/validators', { signal }),
    client.get<unknown>('/v1/chain/contracts', { signal })
  ])
  return { status: parseChainStatus(statusRaw), block: parseChainBlock(blockRaw), network: parseChainNetwork(networkRaw), peers: parseChainPeers(peersRaw), validators: parseChainValidators(validatorsRaw), contracts: parseChainContracts(contractsRaw) }
}
