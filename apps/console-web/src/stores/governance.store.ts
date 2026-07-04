/**
 * AegisDrive 3D 数字孪生前端 - 治理 Store
 *
 * 管理链治理实体、身份、授权、即将过期授权与信任视图，
 * 提供各维度数据加载能力。
 */
import { defineStore } from 'pinia'
import { ref } from 'vue'
import * as governanceService from '@/services/governance.service'
import type { GovernanceEntity, Identity, Authorization, TrustView } from '@/types/api/governance'

export const useGovernanceStore = defineStore('governance', () => {
  const entities = ref<GovernanceEntity[]>([])
  const identities = ref<Identity[]>([])
  const authorizations = ref<Authorization[]>([])
  const expiringAuthorizations = ref<Authorization[]>([])
  const trustView = ref<TrustView[]>([])
  const error = ref<Error | null>(null)
  const stale = ref(false)

  async function loadEntities() {
    try { entities.value = await governanceService.getEntities(); stale.value = false } catch (err) { error.value = err as Error; stale.value = true }
  }
  async function loadIdentities() {
    try { identities.value = await governanceService.getIdentities(); stale.value = false } catch (err) { error.value = err as Error; stale.value = true }
  }
  async function loadAuthorizations() {
    try { authorizations.value = await governanceService.getAuthorizations(); stale.value = false } catch (err) { error.value = err as Error; stale.value = true }
  }
  async function loadExpiringAuthorizations() {
    try { expiringAuthorizations.value = await governanceService.getExpiringAuthorizations(); stale.value = false } catch (err) { error.value = err as Error; stale.value = true }
  }
  async function loadTrustView() {
    try { trustView.value = await governanceService.getTrustView(); stale.value = false } catch (err) { error.value = err as Error; stale.value = true }
  }

  return {
    entities, identities, authorizations, expiringAuthorizations, trustView,
    error, stale,
    loadEntities, loadIdentities, loadAuthorizations, loadExpiringAuthorizations, loadTrustView
  }
})
