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
        <PanelCard title="测试报告总览">
          <ApiStateNotice
            :loading="loading"
            :error="error"
            :empty="!loading && !error && !response"
          />
          <div
            v-if="response"
            class="metric-grid"
          >
            <div class="metric">
              <span>状态</span><StatusPill :status="response.status" />
            </div>
            <div class="metric">
              <span>运行批次</span><strong>{{ response.runs.length }}</strong>
            </div>
          </div>
        </PanelCard>
      </section>
    </template>
    <template #center>
      <section class="surface">
        <header class="surface__header">
          <span>reports</span><h1>验收测试报告与证据记录</h1>
        </header>
        <ApiStateNotice
          :loading="loading"
          :error="error"
          :empty="!loading && !error && runs.length === 0"
          empty-text="未发现 reports/test-runs/*/summary.json。"
        />
        <div
          v-if="runs.length"
          class="table"
        >
          <div class="table__head">
            <span>run</span><span>status</span><span>checks</span><span>pass</span><span>fail</span><span>partial</span><span>skipped</span>
          </div>
          <div
            v-for="run in runs"
            :key="run.name"
            class="table__row"
          >
            <span :title="run.name">{{ run.name }}</span>
            <StatusPill :status="run.status" />
            <span>{{ run.checks }}</span><span>{{ run.passed }}</span><span>{{ run.failed }}</span><span>{{ run.partial }}</span><span>{{ run.skipped }}</span>
          </div>
        </div>
      </section>
    </template>
    <template #right>
      <section class="rail">
        <PanelCard title="来源目录">
          <div class="mini-list">
            <div
              v-for="dir in response?.source_dirs || []"
              :key="dir"
            >
              <strong>{{ dir }}</strong>
            </div>
            <ApiStateNotice
              :empty="!loading && !error && (response?.source_dirs?.length ?? 0) === 0"
              empty-text="没有可读报告目录。"
            />
          </div>
        </PanelCard>
        <PanelCard title="证据文件">
          <div class="mini-list">
            <div
              v-for="run in runs"
              :key="`${run.name}-e`"
            >
              <strong>{{ run.evidence_path || '--' }}</strong>
              <span>{{ run.report_path || '--' }}</span>
            </div>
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
import * as reportsApi from '@/api/reports'
import type { TestRunsResponse } from '@/types/api/runtime'

const router = useRouter()
const loading = ref(false)
const error = ref<ApiFailureView | null>(null)
const response = ref<TestRunsResponse | null>(null)
const runs = computed(() => response.value?.runs ?? [])

async function load(): Promise<void> {
  loading.value = true
  error.value = null
  try { response.value = await reportsApi.getTestRuns() }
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
.table__head, .table__row { display: grid; grid-template-columns: 1.7fr .8fr .6fr .6fr .6fr .7fr .7fr; gap: 8px; align-items: center; min-height: 36px; padding: 0 10px; border-radius: 8px; }
.table__head { color: #4A9EFF; background: rgba(74,158,255,.08); font-size: 12px; }
.table__row { color: $text-secondary; background: rgba(255,255,255,.025); font-size: 12px; }
.table__row span { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.mini-list { display: grid; gap: 8px; }
.mini-list div { display: grid; gap: 3px; padding: 10px; border-left: 2px solid rgba(74,158,255,.26); background: rgba(255,255,255,.025); border-radius: 8px; }
.mini-list strong, .mini-list span { color: $text-tertiary; font-size: 11px; word-break: break-all; }
</style>
