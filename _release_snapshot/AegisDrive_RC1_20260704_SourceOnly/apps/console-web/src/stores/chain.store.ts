/**
 * AegisDrive 3D 数字孪生前端 - 区块链 Store
 *
 * 管理链状态、最新区块、节点列表与验证者列表，
 * 提供各维度数据加载及状态刷新（轮询）能力。
 */
import { defineStore } from 'pinia'
import { ref } from 'vue'
import * as chainService from '@/services/chain.service'
import type { ChainStatus, Block, Peer, Validator } from '@/types/api/chain'

export const useChainStore = defineStore('chain', () => {
  const status = ref<ChainStatus | null>(null)
  const latestBlock = ref<Block | null>(null)
  const peers = ref<Peer[]>([])
  const validators = ref<Validator[]>([])
  const error = ref<Error | null>(null)

  async function loadStatus() {
    try {
      status.value = await chainService.getChainStatus()
      error.value = null
    } catch (err) {
      error.value = err as Error
      status.value = {
        connected: false,
        latest_block: '0x0',
        chain_id: 0,
        mode: 'qbft-final',
        consensus: 'qbft'
      }
      throw err
    }
  }
  async function loadLatestBlock() { latestBlock.value = await chainService.getLatestBlock() }
  async function loadPeers() { peers.value = await chainService.getPeers() }
  async function loadValidators() { validators.value = await chainService.getValidators() }

  async function refreshStatus() {
    try { await loadStatus() } catch { /* status is explicitly offline */ }
  }

  return {
    status, latestBlock, peers, validators, error,
    loadStatus, loadLatestBlock, loadPeers, loadValidators, refreshStatus
  }
})
