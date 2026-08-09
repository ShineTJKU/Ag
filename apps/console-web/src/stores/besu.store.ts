/**
 * Besu 四节点联盟链管理控制台 Store
 *
 * 聚合链状态、验证者、peer、最新区块和 Evidence 批次记录。
 * 展示层保持只读，不提供节点增删或容器控制能力。
 */
import { computed, ref } from 'vue'
import { defineStore } from 'pinia'
import * as besuApi from '@/api/besu'
import type { Block, ChainMetrics, ChainStatus, Peer, Transaction, Validator } from '@/types/api/chain'
import type {
  BesuAnchorRecord,
  BesuNetworkHealth,
  BesuNetworkOverview,
  BesuRpcStatus,
  BesuValidatorIdentity,
  BesuValidatorNode
} from '@/types/api/besu'

export const BESU_VALIDATOR_IDENTITIES: BesuValidatorIdentity[] = [
  {
    id: 'validator-01',
    name: 'Validator-01',
    roleLabel: '车企信任节点',
    containerName: 'aegisdrive-besu-validator-01',
    serviceName: 'besu-validator-01'
  },
  {
    id: 'validator-02',
    name: 'Validator-02',
    roleLabel: '云端审计节点',
    containerName: 'aegisdrive-besu-validator-02',
    serviceName: 'besu-validator-02'
  },
  {
    id: 'validator-03',
    name: 'Validator-03',
    roleLabel: '网关证据节点',
    containerName: 'aegisdrive-besu-validator-03',
    serviceName: 'besu-validator-03'
  },
  {
    id: 'validator-04',
    name: 'Validator-04',
    roleLabel: '监管见证节点',
    containerName: 'aegisdrive-besu-validator-04',
    serviceName: 'besu-validator-04'
  }
]

export const useBesuStore = defineStore('besu', () => {
  const loading = ref(false)
  const lastUpdated = ref<string | null>(null)
  const errors = ref<string[]>([])
  const chainStatus = ref<ChainStatus | null>(null)
  const latestBlock = ref<Block | null>(null)
  const peers = ref<Peer[]>([])
  const rawValidators = ref<Validator[]>([])
  const metrics = ref<ChainMetrics | null>(null)
  const anchorHistory = ref<BesuAnchorRecord[]>([])
  const clientVersion = ref<string | null>(null)
  const networkInfo = ref<unknown>(null)

  const latestBlocks = computed<Block[]>(() => latestBlock.value ? [latestBlock.value] : [])
  const latestTransactions = computed<Transaction[]>(() => latestBlock.value?.transactions ?? [])
  const error = computed(() => errors.value.length ? errors.value.join('；') : null)

  const validators = computed<BesuValidatorNode[]>(() => {
    const height = currentBlockHeight.value
    const peerCount = metrics.value?.peer_count ?? peers.value.length
    const rpcStatus = resolveRpcStatus()
    const latestAnchor = newestAnchoredRecord.value

    return BESU_VALIDATOR_IDENTITIES.map((identity, index) => {
      const validator = rawValidators.value[index]
      const peer = peers.value[index]
      const status = resolveValidatorStatus(validator)

      return {
        ...identity,
        address: validator?.address,
        status,
        blockNumber: height,
        peerCount: typeof peerCount === 'number' ? peerCount : undefined,
        rpcStatus,
        consensusRole: 'validator',
        latestBlockTime: latestBlock.value?.timestamp,
        latestAnchorTxHash: latestAnchor?.txHash,
        latestEvidenceBatch: latestAnchor?.batchId,
        clientVersion: peer?.client_version || clientVersion.value || undefined,
        enode: peer?.enode,
        proposerPriority: validator?.proposer_priority
      }
    })
  })

  const onlineValidators = computed(() =>
    validators.value.filter((validator) => validator.status === 'online').length
  )

  const currentBlockHeight = computed(() => {
    if (typeof latestBlock.value?.number === 'number') return latestBlock.value.number
    const latest = chainStatus.value?.latest_block
    if (!latest) return undefined
    const parsed = Number.parseInt(latest, 16)
    return Number.isFinite(parsed) ? parsed : undefined
  })

  const newestAnchoredRecord = computed(() =>
    anchorHistory.value.find((record) => Boolean(record.txHash) && typeof record.blockNumber === 'number')
  )

  const overview = computed<BesuNetworkOverview>(() => ({
    networkName: chainStatus.value?.mode === 'cloudchain'
      ? 'AegisDrive Besu CloudChain Local Network'
      : 'AegisDrive Besu QBFT Permissioned Network',
    consensus: chainStatus.value?.consensus?.toUpperCase?.() || 'QBFT',
    validatorCount: BESU_VALIDATOR_IDENTITIES.length,
    onlineValidators: onlineValidators.value,
    validatorSetAvailable: rawValidators.value.length > 0,
    topologyMode: chainStatus.value?.mode === 'cloudchain' ? 'cloudchain' : 'qbft-final',
    currentBlockHeight: currentBlockHeight.value,
    latestAnchorEvidence: newestAnchoredRecord.value?.batchId || newestAnchoredRecord.value?.evidenceId,
    latestTxHash: newestAnchoredRecord.value?.txHash,
    networkHealth: resolveNetworkHealth()
  }))

  async function refresh(): Promise<void> {
    loading.value = true
    errors.value = []
    try {
      const [
        statusResult,
        versionResult,
        networkResult,
        latestBlockResult,
        peersResult,
        validatorsResult,
        metricsResult,
        anchorsResult
      ] = await Promise.allSettled([
        besuApi.getBesuChainStatus(),
        besuApi.getBesuClientVersion(),
        besuApi.getBesuNetwork(),
        besuApi.getBesuLatestBlock(),
        besuApi.getBesuPeers(),
        besuApi.getBesuValidators(),
        besuApi.getBesuMetrics(),
        besuApi.getBesuAnchorHistory()
      ])

      applyResult(statusResult, (value) => { chainStatus.value = value }, '链状态')
      applyResult(versionResult, (value) => { clientVersion.value = value.version }, 'Besu 客户端版本')
      applyResult(networkResult, (value) => { networkInfo.value = value }, 'Besu 网络信息')
      applyResult(latestBlockResult, (value) => { latestBlock.value = value }, '最新区块')
      applyResult(peersResult, (value) => { peers.value = value }, 'Peer 列表')
      applyResult(validatorsResult, (value) => { rawValidators.value = value }, 'Validator 列表')
      applyResult(metricsResult, (value) => { metrics.value = value }, '链指标')
      applyResult(anchorsResult, (value) => { anchorHistory.value = value }, 'Evidence 锚定记录')

      lastUpdated.value = new Date().toISOString()
    } finally {
      loading.value = false
    }
  }

  function resolveRpcStatus(): BesuRpcStatus {
    if (!chainStatus.value) return 'unknown'
    return chainStatus.value.connected ? 'healthy' : 'unhealthy'
  }

  function resolveValidatorStatus(validator?: Validator): BesuValidatorNode['status'] {
    if (!chainStatus.value) return 'unknown'
    if (!chainStatus.value.connected) return 'offline'
    if (chainStatus.value.mode === 'cloudchain') return 'online'
    if (!rawValidators.value.length) return 'unknown'
    if (!validator) return 'syncing'
    return validator.active ? 'online' : 'offline'
  }

  function resolveNetworkHealth(): BesuNetworkHealth {
    if (!chainStatus.value) return 'unknown'
    if (!chainStatus.value.connected) return 'offline'
    if (chainStatus.value.mode === 'cloudchain' && currentBlockHeight.value != null) return 'healthy'
    if (onlineValidators.value === BESU_VALIDATOR_IDENTITIES.length) return 'healthy'
    return 'degraded'
  }

  function applyResult<T>(
    result: PromiseSettledResult<T>,
    apply: (value: T) => void,
    label: string
  ): void {
    if (result.status === 'fulfilled') {
      apply(result.value)
      return
    }
    errors.value.push(`${label}：${formatError(result.reason)}`)
  }

  function formatError(reason: unknown): string {
    if (reason instanceof Error) return reason.message
    return String(reason || 'unknown')
  }

  return {
    loading,
    lastUpdated,
    errors,
    error,
    chainStatus,
    latestBlock,
    latestBlocks,
    latestTransactions,
    peers,
    rawValidators,
    validators,
    metrics,
    anchorHistory,
    clientVersion,
    networkInfo,
    overview,
    refresh
  }
})
