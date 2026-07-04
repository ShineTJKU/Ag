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
        <PanelCard title="候选池摘要">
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
              <span>支持票</span><strong>{{ state.support_count }}</strong>
            </div>
            <div class="metric">
              <span>节点数</span><strong>{{ state.node_count }}</strong>
            </div>
            <div class="metric">
              <span>阈值</span><strong>{{ state.threshold }}</strong>
            </div>
          </div>
        </PanelCard>
        <PanelCard title="操作">
          <button
            class="action-btn"
            :disabled="loading || clearing"
            @click="clearPool"
          >
            {{ clearing ? '清空中' : '清空候选池' }}
          </button>
          <p
            v-if="actionText"
            class="action-result"
          >
            {{ actionText }}
          </p>
        </PanelCard>
      </section>
    </template>

    <template #center>
      <section class="surface">
        <header class="surface__header">
          <span>V2X trust</span>
          <h1>多源候选确认与异常清理</h1>
        </header>

        <div class="tab-bar">
          <button
            v-for="tab in tabs"
            :key="tab.key"
            class="tab-btn"
            :class="{ 'is-active': activeTab === tab.key }"
            @click="activeTab = tab.key"
          >
            {{ tab.label }}
            <span
              v-if="tab.count !== undefined"
              class="tab-btn__badge"
            >{{ tab.count }}</span>
          </button>
        </div>

        <template v-if="activeTab === 'candidates'">
          <ApiStateNotice
            :loading="loading"
            :error="error"
            :empty="!loading && !error && candidates.length === 0"
            empty-text="候选池为空，不能显示为 PASS；等待 V2X 事件或 Evidence 中出现 v2x/hazard 记录。"
          />
          <div
            v-if="candidates.length"
            class="table"
          >
            <div class="table__head">
              <span>candidate</span><span>event</span><span>support</span><span>threshold</span><span>status</span><span>last seen</span>
            </div>
            <div
              v-for="item in candidates"
              :key="item.candidate_id"
              class="table__row"
            >
              <span :title="item.candidate_id">{{ item.candidate_id }}</span>
              <span>{{ item.event_type }}</span>
              <span>{{ item.support_count }} / {{ item.node_count }}</span>
              <span>{{ item.threshold }}</span>
              <StatusPill :status="item.status" />
              <span>{{ formatTime(item.last_seen_at) || '--' }}</span>
            </div>
          </div>
        </template>

        <template v-else-if="activeTab === 'sources'">
          <div
            v-if="candidates.length"
            class="source-matrix"
          >
            <div
              v-for="item in candidates"
              :key="`${item.candidate_id}-matrix`"
              class="source-matrix__item"
            >
              <div>
                <strong>{{ item.candidate_id }}</strong>
                <span>{{ item.event_type }}</span>
              </div>
              <div class="source-matrix__sources">
                <span
                  v-for="src in item.sources"
                  :key="src"
                >{{ src }}</span>
                <em v-if="item.sources.length === 0">NO_SOURCE_DETAIL</em>
              </div>
            </div>
          </div>
          <ApiStateNotice
            :empty="!loading && !error && candidates.length === 0"
            empty-text="暂无来源记录。"
          />
        </template>
      </section>
    </template>

    <template #right>
      <section class="rail">
        <PanelCard title="数据来源">
          <div class="source-list">
            <div
              v-for="item in candidates"
              :key="`${item.candidate_id}-src`"
            >
              <strong>{{ item.candidate_id }}</strong>
              <span>{{ item.sources.join(', ') || '--' }}</span>
            </div>
            <ApiStateNotice
              :empty="!loading && !error && candidates.length === 0"
              empty-text="暂无来源记录。"
            />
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
import * as v2xApi from '@/api/v2x'
import type { V2xCandidateState } from '@/types/api/runtime'
import { formatTime } from '@/utils/format'

const router = useRouter()
const loading = ref(false)
const clearing = ref(false)
const error = ref<ApiFailureView | null>(null)
const state = ref<V2xCandidateState | null>(null)
const actionText = ref('')
const candidates = computed(() => state.value?.candidates ?? [])
const activeTab = ref<'candidates' | 'sources'>('candidates')

const tabs = computed(() => [
  { key: 'candidates' as const, label: '候选池', count: candidates.value.length },
  { key: 'sources' as const, label: '多源确认', count: candidates.value.reduce((sum, item) => sum + item.sources.length, 0) },
])

async function load(): Promise<void> {
  loading.value = true
  error.value = null
  try {
    state.value = await v2xApi.getV2xCandidates()
  } catch (e) {
    error.value = toApiFailure(e)
  } finally {
    loading.value = false
  }
}

async function clearPool(): Promise<void> {
  clearing.value = true
  actionText.value = ''
  try {
    const result = await v2xApi.clearV2xCandidates()
    actionText.value = `候选池已清空: ${result.cleared_at}`
    await load()
  } catch (e) {
    const failure = toApiFailure(e)
    actionText.value = `${failure.code}: ${failure.message}`
  } finally {
    clearing.value = false
  }
}

onMounted(load)
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
.rail, .surface { height: 100%; min-height: 0; overflow-y: auto; padding: 12px; display: flex; flex-direction: column; gap: 10px; }
.surface { background: rgba(11, 15, 20, 0.94); }
.surface__header span { color: rgba(74, 158, 255, 0.78); font-family: Consolas, 'SFMono-Regular', monospace; font-size: 11px; text-transform: uppercase; }
.surface__header h1 { margin: 4px 0 0; color: #e8fbff; font-size: 24px; }
.nav-btn, .action-btn { min-height: 34px; border: 1px solid rgba(74, 158, 255, 0.22); border-radius: 8px; color: #4A9EFF; background: rgba(18, 24, 33, 0.78); cursor: pointer; }
.action-btn:disabled { opacity: .55; cursor: not-allowed; }
.metric-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 8px; }
.metric { display: grid; gap: 5px; padding: 10px; border: 1px solid rgba(74,158,255,.14); border-radius: 8px; background: rgba(11,15,20,.58); }
.metric span { color: $text-tertiary; font-size: 11px; }
.metric strong { color: #e8fbff; font-size: 18px; }
.table { display: grid; gap: 4px; }
.table__head, .table__row { display: grid; grid-template-columns: 1.5fr 1fr .8fr .7fr .7fr 1fr; gap: 8px; align-items: center; min-height: 36px; padding: 0 10px; border-radius: 8px; }
.table__head { color: #4A9EFF; background: rgba(74,158,255,.08); font-size: 12px; }
.table__row { color: $text-secondary; background: rgba(255,255,255,.025); font-size: 12px; }
.table__row span { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.tab-bar { display: flex; gap: 4px; flex-wrap: wrap; border-bottom: 1px solid rgba(74,158,255,.14); padding-bottom: 8px; }
.tab-btn { display: inline-flex; align-items: center; gap: 6px; min-height: 32px; padding: 0 10px; border: 1px solid rgba(74,158,255,.16); border-radius: 999px; color: $text-tertiary; background: rgba(255,255,255,.025); cursor: pointer; }
.tab-btn.is-active { color: #4A9EFF; border-color: rgba(74,158,255,.46); background: rgba(74,158,255,.1); }
.tab-btn__badge { font-family: Consolas, 'SFMono-Regular', monospace; font-size: 10px; color: #e8fbff; }
.closure-list, .source-matrix { display: grid; gap: 8px; }
.closure-item { display: grid; gap: 4px; padding: 10px; border-left: 2px solid rgba(120,144,156,.38); background: rgba(255,255,255,.025); border-radius: 8px; }
.closure-item.is-ok { border-left-color: rgba(34,197,94,.58); }
.closure-item.is-planned { border-left-color: rgba(245,158,11,.58); }
.closure-item strong { color: #e8fbff; font-size: 12px; }
.closure-item span { color: $text-tertiary; font-size: 11px; line-height: 1.5; }
.closure-item code, .planned-panel code { color: #4A9EFF; font-size: 10px; word-break: break-all; }
.source-matrix__item { display: grid; gap: 8px; padding: 12px; border: 1px solid rgba(74,158,255,.12); border-radius: 10px; background: rgba(255,255,255,.025); }
.source-matrix__item strong { display: block; color: #e8fbff; font-size: 12px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.source-matrix__item span { color: $text-tertiary; font-size: 11px; }
.source-matrix__sources { display: flex; gap: 6px; flex-wrap: wrap; }
.source-matrix__sources span, .source-matrix__sources em { padding: 2px 7px; border-radius: 999px; border: 1px solid rgba(74,158,255,.22); color: #4A9EFF; font-size: 10px; font-style: normal; }
.planned-panel { display: grid; gap: 10px; padding: 18px; border: 1px dashed rgba(245,158,11,.38); border-radius: 12px; background: rgba(245,158,11,.055); }
.planned-panel__tag { width: fit-content; padding: 2px 8px; border-radius: 999px; border: 1px solid rgba(245,158,11,.5); color: #F59E0B; font-size: 10px; font-family: Consolas, 'SFMono-Regular', monospace; }
.planned-panel h2 { margin: 0; color: #e8fbff; font-size: 18px; }
.planned-panel p { margin: 0; color: $text-tertiary; font-size: 12px; line-height: 1.6; }
.source-list { display: grid; gap: 8px; }
.source-list div { display: grid; gap: 3px; padding: 10px; border-left: 2px solid rgba(74,158,255,.26); background: rgba(255,255,255,.025); border-radius: 8px; }
.source-list strong { color: #e8fbff; font-size: 12px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.source-list span, .action-result { color: $text-tertiary; font-size: 11px; word-break: break-all; }
</style>
