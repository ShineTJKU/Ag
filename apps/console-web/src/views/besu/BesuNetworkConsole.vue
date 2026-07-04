<template>
  <DashboardLayout>
    <template #left>
      <aside class="besu-side">
        <div class="besu-actions">
          <button
            class="nav-btn"
            type="button"
            @click="goDashboard"
          >
            <span>‹</span>
            返回总览
          </button>
          <button
            class="refresh-btn"
            type="button"
            :disabled="besuStore.loading"
            @click="refresh"
          >
            <span :class="{ 'is-spinning': besuStore.loading }">↻</span>
            {{ besuStore.loading ? '刷新中' : '刷新' }}
          </button>
        </div>

        <section class="side-card side-card--primary">
          <span class="side-card__eyebrow">console scope</span>
          <h2>Besu 四节点联盟链管理</h2>
          <p>只读查看 validator 在线状态、区块高度、peer、RPC 健康、最新交易和 Evidence 锚定记录。</p>
        </section>

        <section class="side-card">
          <h3>安全边界</h3>
          <ul class="guard-list">
            <li>不提供新增 / 删除 validator</li>
            <li>不提供重启 Docker 容器</li>
            <li>不提供清空链数据</li>
            <li>不展示密钥材料或私钥</li>
          </ul>
        </section>

        <section
          v-if="besuStore.error"
          class="side-card side-card--warn"
        >
          <h3>接口提示</h3>
          <p>{{ besuStore.error }}</p>
        </section>

        <section class="side-card">
          <h3>关联页面</h3>
          <nav class="link-stack">
            <RouterLink to="/evidence">
              Evidence 详情
            </RouterLink>
            <RouterLink to="/blockchain">
              通用链浏览
            </RouterLink>
            <RouterLink to="/governance">
              治理与授权
            </RouterLink>
          </nav>
        </section>

        <section class="side-card side-card--status">
          <h3>刷新状态</h3>
          <dl>
            <div>
              <dt>上次刷新</dt>
              <dd>{{ formatTime(besuStore.lastUpdated) || '--' }}</dd>
            </div>
            <div>
              <dt>客户端版本</dt>
              <dd :title="besuStore.clientVersion || ''">
                {{ besuStore.clientVersion || '--' }}
              </dd>
            </div>
          </dl>
        </section>
      </aside>
    </template>

    <template #center>
      <section class="besu-console">
        <header class="besu-console__header">
          <div>
            <span>Besu network console</span>
            <h1>联盟链可信审计与节点运行态</h1>
          </div>
          <div class="header-metrics">
            <span>
              <strong>{{ besuStore.overview.onlineValidators }}/{{ besuStore.overview.validatorCount }}</strong>
              online
            </span>
            <span>
              <strong>{{ formatMaybeNumber(besuStore.overview.currentBlockHeight) }}</strong>
              block
            </span>
            <span>
              <strong>{{ besuStore.overview.networkHealth }}</strong>
              health
            </span>
          </div>
        </header>

        <BesuHealthPanel :overview="besuStore.overview" />
        <BesuNetworkGraph
          :validators="besuStore.validators"
          :overview="besuStore.overview"
        />
        <BesuValidatorGrid :validators="besuStore.validators" />
      </section>
    </template>

    <template #right>
      <aside class="besu-right">
        <BesuLatestBlocks
          :blocks="besuStore.latestBlocks"
          :transactions="besuStore.latestTransactions"
        />
        <BesuAnchorHistory :records="besuStore.anchorHistory" />

        <section class="right-card">
          <header>
            <span>network runtime</span>
            <strong>链路摘要</strong>
          </header>
          <dl>
            <div>
              <dt>Chain ID</dt>
              <dd>{{ besuStore.chainStatus?.chain_id ?? '--' }}</dd>
            </div>
            <div>
              <dt>Mode</dt>
              <dd>{{ besuStore.chainStatus?.mode || '--' }}</dd>
            </div>
            <div>
              <dt>Peer Count</dt>
              <dd>{{ formatMaybeNumber(besuStore.metrics?.peer_count ?? besuStore.peers.length) }}</dd>
            </div>
            <div>
              <dt>Validator Count</dt>
              <dd>{{ formatMaybeNumber(besuStore.metrics?.validator_count ?? besuStore.rawValidators.length) }}</dd>
            </div>
            <div>
              <dt>Tx Count</dt>
              <dd>{{ formatMaybeNumber(besuStore.metrics?.tx_count) }}</dd>
            </div>
            <div>
              <dt>Avg Block Time</dt>
              <dd>{{ typeof besuStore.metrics?.block_time === 'number' ? `${besuStore.metrics.block_time}s` : '--' }}</dd>
            </div>
          </dl>
        </section>
      </aside>
    </template>
  </DashboardLayout>
</template>

<script setup lang="ts">
import { onMounted, onUnmounted } from 'vue'
import { RouterLink, useRouter } from 'vue-router'
import DashboardLayout from '@/layouts/DashboardLayout.vue'
import BesuAnchorHistory from '@/components/besu/BesuAnchorHistory.vue'
import BesuHealthPanel from '@/components/besu/BesuHealthPanel.vue'
import BesuLatestBlocks from '@/components/besu/BesuLatestBlocks.vue'
import BesuNetworkGraph from '@/components/besu/BesuNetworkGraph.vue'
import BesuValidatorGrid from '@/components/besu/BesuValidatorGrid.vue'
import { useBesuStore } from '@/stores/besu.store'
import { formatNumber, formatTime } from '@/utils/format'

const router = useRouter()
const besuStore = useBesuStore()
let pollTimer: number | undefined

function goDashboard(): void {
  router.push('/dashboard')
}

async function refresh(): Promise<void> {
  if (besuStore.loading) return
  await besuStore.refresh()
}

function formatMaybeNumber(value?: number): string {
  return typeof value === 'number' ? formatNumber(value) : '--'
}

function onVisibilityChange() {
  if (document.hidden) {
    if (pollTimer) {
      window.clearInterval(pollTimer)
      pollTimer = undefined
    }
  } else {
    if (!pollTimer) {
      // Resume: fetch immediately, then resume interval
      void refresh()
      pollTimer = window.setInterval(() => {
        void besuStore.refresh()
      }, 15000)
    }
  }
}

onMounted(async () => {
  await refresh()
  pollTimer = window.setInterval(() => {
    if (besuStore.loading) return  // in-flight dedup
    void besuStore.refresh()
  }, 15000)

  document.addEventListener('visibilitychange', onVisibilityChange)
})

onUnmounted(() => {
  if (pollTimer) window.clearInterval(pollTimer)
  document.removeEventListener('visibilitychange', onVisibilityChange)
})
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.besu-side,
.besu-right,
.besu-console {
  height: 100%;
  min-height: 0;
  overflow-y: auto;
  @include custom-scrollbar;
}

.besu-side,
.besu-right {
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.besu-console {
  display: grid;
  grid-template-rows: auto auto auto auto;
  gap: 10px;
  padding: 12px;
  background:
    radial-gradient(circle at 50% 0%, rgba(74, 158, 255, 0.12), transparent 34%),
    rgba(11, 15, 20, 0.94);
}

.besu-actions {
  display: grid;
  grid-template-columns: minmax(0, 1fr) auto;
  gap: 8px;
}

.nav-btn,
.refresh-btn {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  gap: 6px;
  min-height: 34px;
  padding: 0 10px;
  border: 1px solid rgba(74, 158, 255, 0.22);
  border-radius: 8px;
  color: #4A9EFF;
  background: rgba(18, 24, 33, 0.78);
  cursor: pointer;
  transition: border-color 0.2s ease, background 0.2s ease;

  &:hover:not(:disabled) {
    border-color: rgba(74, 158, 255, 0.52);
    background: rgba(74, 158, 255, 0.1);
  }

  &:disabled {
    color: $text-tertiary;
    cursor: not-allowed;
  }
}

.nav-btn span {
  font-size: 18px;
  line-height: 1;
}

.refresh-btn span {
  display: inline-block;
}

.refresh-btn .is-spinning {
  animation: spin 0.8s linear infinite;
}

.side-card,
.right-card {
  padding: 12px;
  border: 1px solid rgba(74, 158, 255, 0.16);
  border-radius: 8px;
  background: rgba(18, 24, 33, 0.74);

  h2,
  h3,
  p {
    margin: 0;
  }

  h2 {
    color: #e8fbff;
    font-size: 18px;
    line-height: 1.25;
  }

  h3 {
    color: $text-primary;
    font-size: 14px;
  }

  p {
    margin-top: 8px;
    color: $text-tertiary;
    font-size: 12px;
    line-height: 1.6;
  }
}

.side-card--primary {
  border-color: rgba(74, 158, 255, 0.32);
  background:
    linear-gradient(135deg, rgba(7, 35, 65, 0.86), rgba(18, 24, 33, 0.8));
}

.side-card--warn {
  border-color: rgba(245, 158, 11, 0.32);
  background: rgba(58, 42, 8, 0.18);
}

.side-card__eyebrow {
  display: block;
  margin-bottom: 5px;
  color: rgba(74, 158, 255, 0.78);
  font-family: Consolas, 'SFMono-Regular', monospace;
  font-size: 11px;
  text-transform: uppercase;
}

.guard-list {
  display: grid;
  gap: 7px;
  margin: 9px 0 0;
  padding: 0;
  list-style: none;
  color: $text-tertiary;
  font-size: 12px;
}

.guard-list li {
  padding-left: 12px;
  border-left: 2px solid rgba(74, 158, 255, 0.36);
}

.link-stack {
  display: grid;
  gap: 8px;
  margin-top: 10px;

  a {
    display: flex;
    align-items: center;
    min-height: 34px;
    padding: 0 10px;
    border: 1px solid rgba(74, 158, 255, 0.14);
    border-radius: 8px;
    color: $text-secondary;
    font-size: 12px;
    text-decoration: none;
    background: rgba(11, 15, 20, 0.58);

    &:hover {
      color: #4A9EFF;
      border-color: rgba(74, 158, 255, 0.34);
    }
  }
}

.side-card--status dl,
.right-card dl {
  display: grid;
  gap: 8px;
  margin: 10px 0 0;
}

.side-card--status div,
.right-card div {
  min-width: 0;
}

.side-card--status dt,
.right-card dt {
  color: $text-tertiary;
  font-size: 10px;
}

.side-card--status dd,
.right-card dd {
  overflow: hidden;
  margin: 3px 0 0;
  color: $text-secondary;
  font-family: Consolas, 'SFMono-Regular', monospace;
  font-size: 11px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.besu-console__header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 16px;

  span {
    display: block;
    color: rgba(74, 158, 255, 0.78);
    font-family: Consolas, 'SFMono-Regular', monospace;
    font-size: 11px;
    text-transform: uppercase;
  }

  h1 {
    margin: 3px 0 0;
    color: #e8fbff;
    font-size: 24px;
    line-height: 1.2;
  }
}

.header-metrics {
  display: flex;
  gap: 8px;

  span {
    display: grid;
    min-width: 84px;
    gap: 3px;
    padding: 8px 10px;
    border: 1px solid rgba(74, 158, 255, 0.18);
    border-radius: 8px;
    color: $text-tertiary;
    background: rgba(11, 15, 20, 0.66);
    text-transform: none;
  }

  strong {
    color: #4A9EFF;
    font-family: Consolas, 'SFMono-Regular', monospace;
    font-size: 16px;
  }
}

.right-card {
  display: grid;
  gap: 10px;

  header {
    span {
      display: block;
      color: $text-tertiary;
      font-family: Consolas, 'SFMono-Regular', monospace;
      font-size: 11px;
      text-transform: uppercase;
    }

    strong {
      display: block;
      margin-top: 3px;
      color: $text-primary;
      font-size: 15px;
    }
  }
}

@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}
</style>
