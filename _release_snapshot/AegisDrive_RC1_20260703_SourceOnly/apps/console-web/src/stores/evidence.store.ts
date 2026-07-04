/**
 * AegisDrive 3D 数字孪生前端 - 证据 Store
 */
import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import * as evidenceService from '@/services/evidence.service'
import type { EvidenceEvent, EvidenceBatch, EvidenceStatus } from '@/types/api/evidence'
import { mapAPIErrorToDisplay, type DisplayStatus } from '@/utils/statusMapper'

export const useEvidenceStore = defineStore('evidence', () => {
  const status = ref<EvidenceStatus | null>(null)
  const events = ref<EvidenceEvent[]>([])
  const batches = ref<EvidenceBatch[]>([])
  const pendingEvents = ref<EvidenceEvent[]>([])
  const error = ref<Error | null>(null)
  const displayStatus = ref<DisplayStatus>('UNKNOWN')
  const lastUpdated = ref<string | null>(null)

  const anchorRate = computed(() =>
    status.value ? evidenceService.calculateAnchorRate(status.value) : 0
  )

  async function loadStatus() {
    try {
      const newStatus = await evidenceService.getEvidenceStatus()
      status.value = newStatus
      error.value = null
      displayStatus.value = 'HEALTHY'
      lastUpdated.value = new Date().toISOString()
    } catch (err) {
      const e = err as Error
      error.value = e
      displayStatus.value = mapAPIErrorToDisplay(e)
      // Don't overwrite existing status with zeros on error
      if (!status.value) {
        status.value = {
          total_events: 0,
          pending_count: 0,
          anchored_count: 0,
          batch_count: 0,
          last_anchor_time: null
        }
      }
      throw err
    }
  }
  async function loadEvents() { 
    try {
      events.value = await evidenceService.getEvidenceEvents()
    } catch (err) {
      displayStatus.value = mapAPIErrorToDisplay(err)
    }
  }
  async function loadBatches() { 
    try {
      batches.value = await evidenceService.getEvidenceBatches()
    } catch (err) {
      displayStatus.value = mapAPIErrorToDisplay(err)
    }
  }
  async function loadPending() { 
    try {
      pendingEvents.value = await evidenceService.getPendingEvidence()
    } catch (err) {
      displayStatus.value = mapAPIErrorToDisplay(err)
    }
  }

  async function refreshStatus() {
    try { await loadStatus() } catch { /* status tracked via displayStatus */ }
  }

  return {
    status, events, batches, pendingEvents, error, displayStatus, lastUpdated,
    anchorRate,
    loadStatus, loadEvents, loadBatches, loadPending, refreshStatus
  }
})
