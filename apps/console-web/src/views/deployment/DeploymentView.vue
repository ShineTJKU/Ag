<template>
  <DashboardLayout>
    <template #left>
      <section class="rail">
        <button
          class="nav-btn"
          @click="router.push('/dashboard')"
        >
          ‹ 返回总览
        </button>
        <PanelCard title="Docker/K8s 检查">
          <ApiStateNotice
            :loading="loading"
            :error="error"
            :empty="!loading && !error && !state"
          />
          <div
            v-if="state"
            class="metric-grid"
          >
            <div class="metric">
              <span>状态</span><StatusPill :status="state.status" />
            </div>
            <div class="metric">
              <span>检查项</span><strong>{{ state.checks.length }}</strong>
            </div>
          </div>
        </PanelCard>
      </section>
    </template>
    <template #center>
      <section class="surface">
        <header class="surface__header">
          <span>deployment</span><h1>Docker Compose / Kubernetes 交付检查</h1>
        </header>
        <ApiStateNotice
          :loading="loading"
          :error="error"
          :empty="!loading && !error && checks.length === 0"
          empty-text="后端未返回部署检查项。"
        />
        <div
          v-if="checks.length"
          class="table"
        >
          <div class="table__head">
            <span>check</span><span>status</span><span>path</span><span>modified</span><span>message</span>
          </div>
          <div
            v-for="check in checks"
            :key="check.name"
            class="table__row"
          >
            <span>{{ check.name }}</span>
            <StatusPill :status="check.status" />
            <span :title="check.path">{{ check.path }}</span>
            <span>{{ formatTime(check.modified_at) || '--' }}</span>
            <span>{{ check.error || `${check.size_bytes ?? 0} bytes` }}</span>
          </div>
        </div>
      </section>
    </template>
    <template #right>
      <section class="rail">
        <PanelCard title="报告目录">
          <div class="mini-list">
            <div><strong>{{ state?.reports_dir || '--' }}</strong></div>
          </div>
        </PanelCard>
      </section>
    </template>
  </DashboardLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import DashboardLayout from '@/layouts/DashboardLayout.vue'
import PanelCard from '@/components/panel/PanelCard.vue'
import ApiStateNotice from '@/components/runtime/ApiStateNotice.vue'
import StatusPill from '@/components/runtime/StatusPill.vue'
import { toApiFailure, type ApiFailureView } from '@/api/http'
import * as deploymentApi from '@/api/deployment'
import type { DeploymentStatus } from '@/types/api/runtime'
import { formatTime } from '@/utils/format'

const router = useRouter()
const loading = ref(false)
const error = ref<ApiFailureView | null>(null)
const state = ref<DeploymentStatus | null>(null)
const checks = computed(() => state.value?.checks ?? [])

async function load(): Promise<void> {
  loading.value = true
  error.value = null
  try { state.value = await deploymentApi.getDeploymentStatus() }
  catch (e) { error.value = toApiFailure(e) }
  finally { loading.value = false }
}
onMounted(load)
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
.rail, .surface { height: 100%; min-height: 0; overflow-y: auto; padding: 12px; display: flex; flex-direction: column; gap: 10px; }
.surface { background: rgba(11, 15, 20, 0.94); }
.surface__header span { color: rgba(74,158,255,.78); font-family: Consolas,'SFMono-Regular',monospace; font-size: 11px; text-transform: uppercase; }
.surface__header h1 { margin: 4px 0 0; color: #e8fbff; font-size: 24px; }
.nav-btn { min-height: 34px; border: 1px solid rgba(74,158,255,.22); border-radius: 8px; color: #4A9EFF; background: rgba(18,24,33,.78); cursor: pointer; }
.metric-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 8px; }
.metric { display: grid; gap: 5px; padding: 10px; border: 1px solid rgba(74,158,255,.14); border-radius: 8px; background: rgba(11,15,20,.58); }
.metric span { color: $text-tertiary; font-size: 11px; }
.metric strong { color: #e8fbff; font-size: 18px; }
.table { display: grid; gap: 4px; }
.table__head, .table__row { display: grid; grid-template-columns: 1.1fr .7fr 1.7fr .9fr 1.2fr; gap: 8px; align-items: center; min-height: 36px; padding: 0 10px; border-radius: 8px; }
.table__head { color: #4A9EFF; background: rgba(74,158,255,.08); font-size: 12px; }
.table__row { color: $text-secondary; background: rgba(255,255,255,.025); font-size: 12px; }
.table__row span { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.mini-list div { padding: 10px; border-left: 2px solid rgba(74,158,255,.26); background: rgba(255,255,255,.025); border-radius: 8px; }
.mini-list strong { color: $text-tertiary; font-size: 11px; word-break: break-all; }
</style>
