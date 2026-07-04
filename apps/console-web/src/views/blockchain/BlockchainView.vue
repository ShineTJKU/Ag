<template>
  <DashboardLayout>
    <template #left>
      <div class="blockchain__left">
        <div class="topbar">
          <button
            class="back-btn"
            @click="goBack"
          >
            <span class="back-btn__arrow">‹</span>
            <span>返回监控中心</span>
          </button>
          <div class="topbar__right">
            <div
              v-if="chainError"
              class="chain-error-notice"
            >
              <AppIcon
                name="circle-alert"
                :size="12"
              />
              <span>{{ chainError }}</span>
            </div>
            <button
              class="refresh-btn"
              :disabled="refreshing"
              @click="onRefresh"
            >
              <span
                class="refresh-btn__icon"
                :class="{ 'is-spinning': refreshing }"
              >↻</span>
              <span>{{ refreshing ? '刷新中' : '刷新' }}</span>
            </button>
          </div>
        </div>

        <PanelCard
          title="链状态"
          :extra="status ? (status.connected ? 'ONLINE' : 'OFFLINE') : ''"
        >
          <div
            v-if="status"
            class="chain-status"
          >
            <div
              class="chain-status__indicator"
              :class="{ 'is-online': status.connected, 'is-offline': !status.connected }"
            >
              <span class="chain-status__pulse" />
              <span class="chain-status__core" />
              <span class="chain-status__text">{{ status.connected ? '在线' : '离线' }}</span>
            </div>
            <div class="chain-status__grid">
              <div class="info-item info-item--full">
                <span class="info-item__label">最新区块</span>
                <span class="info-item__value info-item__value--mono">
                  {{ formatNumber(parseHexBlock(status.latest_block)) }}
                  <span class="info-item__sub">({{ status.latest_block }})</span>
                </span>
              </div>
              <div class="info-item">
                <span class="info-item__label">链 ID</span>
                <span class="info-item__value info-item__value--mono">{{ status.chain_id }}</span>
              </div>
              <div class="info-item">
                <span class="info-item__label">共识算法</span>
                <span class="info-item__value">{{ consensusText(status.consensus) }}</span>
              </div>
              <div class="info-item info-item--full">
                <span class="info-item__label">链模式</span>
                <span class="info-item__value">{{ modeText(status.mode) }}</span>
              </div>
            </div>
          </div>
          <div
            v-else
            class="skeleton-box"
          >
            <div class="skeleton skeleton--indicator" />
            <div class="skeleton skeleton--line" />
            <div class="skeleton skeleton--line" />
            <div class="skeleton skeleton--line" />
          </div>
        </PanelCard>
      </div>
    </template>

    <template #center>
      <div class="blockchain__center">
        <PanelCard
          title="最新区块"
          :extra="latestBlock ? `#${formatNumber(latestBlock.number)}` : ''"
        >
          <div
            v-if="latestBlock"
            class="block-detail"
          >
            <div class="block-detail__header">
              <span class="block-detail__number">#{{ formatNumber(latestBlock.number) }}</span>
              <span class="block-detail__time">{{ formatTime(latestBlock.timestamp) || '--' }}</span>
            </div>
            <div class="block-detail__grid">
              <div class="info-item info-item--full">
                <span class="info-item__label">区块哈希</span>
                <span
                  class="info-item__value info-item__value--mono"
                  :title="latestBlock.hash"
                >{{ latestBlock.hash }}</span>
              </div>
              <div class="info-item info-item--full">
                <span class="info-item__label">父区块哈希</span>
                <span
                  class="info-item__value info-item__value--mono"
                  :title="latestBlock.parent_hash"
                >{{ latestBlock.parent_hash }}</span>
              </div>
              <div class="info-item info-item--full">
                <span class="info-item__label">出块者</span>
                <span
                  class="info-item__value info-item__value--mono"
                  :title="latestBlock.miner"
                >{{ latestBlock.miner }}</span>
              </div>
              <div class="info-item">
                <span class="info-item__label">交易数量</span>
                <span class="info-item__value info-item__value--mono">{{ formatNumber(latestBlock.transactions.length) }}</span>
              </div>
              <div class="info-item">
                <span class="info-item__label">Gas 使用率</span>
                <span class="info-item__value info-item__value--mono">{{ gasUsedPercent }}%</span>
              </div>
            </div>
            <div class="gas-bar">
              <div class="gas-bar__header">
                <span class="gas-bar__label">Gas 用量</span>
                <span class="gas-bar__value">{{ formatNumber(latestBlock.gas_used) }} / {{ formatNumber(latestBlock.gas_limit) }}</span>
              </div>
              <div class="progress-bar">
                <div
                  class="progress-bar__fill"
                  :style="{ width: `${gasUsedPercent}%` }"
                />
              </div>
            </div>
          </div>
          <div
            v-else
            class="skeleton-box"
          >
            <div class="skeleton skeleton--line" />
            <div class="skeleton skeleton--line" />
            <div class="skeleton skeleton--line" />
            <div class="skeleton skeleton--line" />
          </div>
        </PanelCard>

        <PanelCard
          title="区块交易"
          :extra="latestBlock ? `${formatNumber(latestBlock.transactions.length)} 笔` : ''"
        >
          <div
            v-if="latestBlock"
            class="tx-list"
          >
            <div
              v-if="latestBlock.transactions.length === 0"
              class="placeholder"
            >
              该区块暂无交易
            </div>
            <div
              v-for="tx in latestBlock.transactions"
              :key="tx.hash"
              class="tx-list__item"
            >
              <button
                class="tx-list__hash"
                :title="`点击查看交易详情: ${tx.hash}`"
                @click="openTxDetail(tx.hash)"
              >
                {{ tx.hash }}
                <AppIcon
                  name="external-link"
                  :size="10"
                  class="tx-list__hash-icon"
                />
              </button>
              <div class="tx-list__row">
                <span class="tx-list__party">
                  <span class="tx-list__tag">FROM</span>
                  <span
                    class="tx-list__addr"
                    :title="tx.from"
                  >{{ tx.from }}</span>
                </span>
                <span class="tx-list__arrow">→</span>
                <span class="tx-list__party">
                  <span class="tx-list__tag">TO</span>
                  <span
                    class="tx-list__addr"
                    :title="tx.to"
                  >{{ tx.to }}</span>
                </span>
              </div>
              <div class="tx-list__footer">
                <span class="tx-list__value">{{ formatWei(tx.value) }}</span>
                <span class="tx-list__index">#{{ tx.transaction_index }}</span>
              </div>
            </div>
          </div>
          <div
            v-else
            class="skeleton-box"
          >
            <div class="skeleton skeleton--line" />
            <div class="skeleton skeleton--line" />
            <div class="skeleton skeleton--line" />
          </div>
        </PanelCard>
      </div>
    </template>

    <template #right>
      <div class="blockchain__right">
        <!-- 交易详情面板 -->
        <PanelCard
          v-if="txDetail || txDetailLoading || txDetailError"
          title="交易详情"
        >
          <div
            v-if="txDetailLoading"
            class="skeleton-box"
          >
            <div class="skeleton skeleton--line" />
            <div class="skeleton skeleton--line" />
            <div class="skeleton skeleton--line" />
          </div>
          <div
            v-else-if="txDetailError"
            class="placeholder"
            style="color: $color-danger"
          >
            {{ txDetailError }}
          </div>
          <div
            v-else-if="txDetail"
            class="tx-detail"
          >
            <button
              class="tx-detail__close"
              @click="closeTxDetail"
            >
              &times;
            </button>
            <div class="tx-detail__grid">
              <div class="info-item info-item--full">
                <span class="info-item__label">交易哈希</span>
                <span
                  class="info-item__value info-item__value--mono"
                  :title="txDetail.hash"
                >{{ txDetail.hash }}</span>
              </div>
              <div class="info-item">
                <span class="info-item__label">区块号</span>
                <span class="info-item__value info-item__value--mono">#{{ formatNumber(txDetail.block_number) }}</span>
              </div>
              <div class="info-item">
                <span class="info-item__label">索引</span>
                <span class="info-item__value info-item__value--mono">#{{ txDetail.transaction_index }}</span>
              </div>
              <div class="info-item info-item--full">
                <span class="info-item__label">发送方</span>
                <span
                  class="info-item__value info-item__value--mono"
                  :title="txDetail.from"
                >{{ txDetail.from }}</span>
              </div>
              <div class="info-item info-item--full">
                <span class="info-item__label">接收方</span>
                <span
                  class="info-item__value info-item__value--mono"
                  :title="txDetail.to"
                >{{ txDetail.to }}</span>
              </div>
              <div class="info-item">
                <span class="info-item__label">金额</span>
                <span class="info-item__value info-item__value--mono">{{ formatWei(txDetail.value) }}</span>
              </div>
              <div class="info-item">
                <span class="info-item__label">Nonce</span>
                <span class="info-item__value info-item__value--mono">{{ txDetail.nonce }}</span>
              </div>
              <div class="info-item">
                <span class="info-item__label">Gas 限额</span>
                <span class="info-item__value info-item__value--mono">{{ formatNumber(txDetail.gas) }}</span>
              </div>
              <div class="info-item">
                <span class="info-item__label">Gas 价格</span>
                <span class="info-item__value info-item__value--mono">{{ formatWei(txDetail.gas_price) }}</span>
              </div>
              <div class="info-item info-item--full">
                <span class="info-item__label">Input Data</span>
                <span
                  class="info-item__value info-item__value--mono tx-detail__input"
                  :title="txDetail.input"
                >{{ txDetail.input || '0x' }}</span>
              </div>
            </div>
          </div>
        </PanelCard>

        <PanelCard
          title="链节点"
          :extra="`${formatNumber(peers.length)} 个`"
        >
          <div
            v-if="loading"
            class="skeleton-box"
          >
            <div class="skeleton skeleton--line" />
            <div class="skeleton skeleton--line" />
          </div>
          <div
            v-else-if="peers.length"
            class="peer-list"
          >
            <div
              v-for="peer in peers"
              :key="peer.id"
              class="peer-list__item"
            >
              <div class="peer-list__header">
                <span
                  class="peer-list__name"
                  :title="peer.name"
                >{{ peer.name }}</span>
                <span class="peer-list__dot" />
              </div>
              <div
                class="peer-list__id"
                :title="peer.id"
              >
                {{ peer.id }}
              </div>
              <div class="peer-list__endpoint">
                {{ peer.host }}:{{ peer.port }}
              </div>
              <div
                class="peer-list__client"
                :title="peer.client_version"
              >
                {{ peer.client_version }}
              </div>
            </div>
          </div>
          <div
            v-else
            class="placeholder"
          >
            暂无节点
          </div>
        </PanelCard>

        <PanelCard
          title="验证者"
          :extra="`${formatNumber(validators.length)} 个`"
        >
          <div
            v-if="loading"
            class="skeleton-box"
          >
            <div class="skeleton skeleton--line" />
            <div class="skeleton skeleton--line" />
          </div>
          <div
            v-else-if="validators.length"
            class="validator-list"
          >
            <div
              v-for="v in validators"
              :key="v.address"
              class="validator-list__item"
            >
              <div class="validator-list__header">
                <span
                  class="validator-list__addr"
                  :title="v.address"
                >{{ v.address }}</span>
                <span
                  class="badge"
                  :class="v.active ? 'badge--active' : 'badge--inactive'"
                >{{ v.active ? '活跃' : '停用' }}</span>
              </div>
              <div class="validator-list__priority">
                <span class="validator-list__priority-label">提议优先级</span>
                <span class="validator-list__priority-value">{{ formatNumber(v.proposer_priority) }}</span>
              </div>
            </div>
          </div>
          <div
            v-else
            class="placeholder"
          >
            暂无验证者
          </div>
        </PanelCard>
      </div>
    </template>
  </DashboardLayout>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import DashboardLayout from '@/layouts/DashboardLayout.vue'
import PanelCard from '@/components/panel/PanelCard.vue'
import AppIcon from '@/components/common/AppIcon.vue'
import { useChainStore } from '@/stores/chain.store'
import { formatTime, formatNumber } from '@/utils/format'
import * as chainService from '@/services/chain.service'
import type { ChainMode, ConsensusType, Transaction } from '@/types/api/chain'

const router = useRouter()
const chainStore = useChainStore()

const loading = ref(true)
const refreshing = ref(false)
const chainError = ref<string | null>(null)

// 交易详情
const txDetail = ref<Transaction | null>(null)
const txDetailLoading = ref(false)
const txDetailError = ref<string | null>(null)

const status = computed(() => chainStore.status)
const latestBlock = computed(() => chainStore.latestBlock)
const peers = computed(() => chainStore.peers)
const validators = computed(() => chainStore.validators)

const gasUsedPercent = computed(() => {
  const block = latestBlock.value
  if (!block || !block.gas_limit || block.gas_limit <= 0) return 0
  const pct = (block.gas_used / block.gas_limit) * 100
  return Math.min(100, Math.max(0, Number(pct.toFixed(2))))
})

const MODE_LABELS: Record<ChainMode, string> = {
  cloudchain: 'AegisDrive Besu 兼容链（单节点 Clique）',
  'qbft-final': 'AegisDrive Besu QBFT Permissioned Network'
}

const CONSENSUS_LABELS: Record<ConsensusType, string> = {
  clique: 'Clique（PoA）',
  qbft: 'QBFT（PoA）'
}

function modeText(mode: ChainMode): string {
  return MODE_LABELS[mode] ?? mode
}

function consensusText(consensus: ConsensusType): string {
  return CONSENSUS_LABELS[consensus] ?? consensus
}

function parseHexBlock(hex: string): number {
  if (!hex) return 0
  const n = parseInt(hex, 16)
  return isNaN(n) ? 0 : n
}

function formatWei(wei: string): string {
  if (!wei) return '0 ETH'
  const num = Number(wei)
  if (!isFinite(num)) return wei
  if (num === 0) return '0 ETH'
  const eth = num / 1e18
  if (eth >= 0.000001) return `${eth.toFixed(6)} ETH`
  return `${formatNumber(num)} wei`
}

function goBack(): void {
  router.push('/dashboard')
}

async function onRefresh(): Promise<void> {
  if (refreshing.value) return
  refreshing.value = true
  chainError.value = null
  try {
    const results = await Promise.allSettled([chainStore.refreshStatus(), chainStore.loadLatestBlock()])
    const firstFail = results.find(r => r.status === 'rejected')
    if (firstFail && firstFail.status === 'rejected') {
      chainError.value = (firstFail.reason as Error)?.message || '刷新失败'
    }
  } catch (e) {
    chainError.value = (e as Error)?.message || '刷新失败'
  } finally {
    refreshing.value = false
  }
}

async function openTxDetail(txHash: string): Promise<void> {
  txDetail.value = null
  txDetailError.value = null
  txDetailLoading.value = true
  try {
    const tx = await chainService.getTransaction(txHash)
    txDetail.value = tx
  } catch (e) {
    txDetailError.value = (e as Error)?.message || '获取交易详情失败'
  } finally {
    txDetailLoading.value = false
  }
}

function closeTxDetail(): void {
  txDetail.value = null
  txDetailError.value = null
}

onMounted(async () => {
  loading.value = true
  chainError.value = null
  try {
    const results = await Promise.allSettled([
      chainStore.loadStatus(),
      chainStore.loadLatestBlock(),
      chainStore.loadPeers(),
      chainStore.loadValidators()
    ])
    const firstFail = results.find(r => r.status === 'rejected')
    if (firstFail && firstFail.status === 'rejected') {
      chainError.value = (firstFail.reason as Error)?.message || '数据加载失败'
    }
  } catch (e) {
    chainError.value = (e as Error)?.message || '数据加载失败'
  } finally {
    loading.value = false
  }
})
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.blockchain {
  &__left, &__center, &__right {
    @include flex(column, flex-start, stretch);
    gap: $spacing-sm;
    height: 100%;
    padding: $spacing-sm;
    overflow-y: auto;
    @include custom-scrollbar;
  }
  &__center { gap: $spacing-md; }
}

.topbar {
  @include flex(row, space-between, center);
  gap: $spacing-sm;

  &__right {
    @include flex(row, flex-end, center);
    gap: $spacing-sm;
  }
}

.chain-error-notice {
  @include flex(row, flex-start, center);
  gap: 4px;
  padding: 4px 10px;
  font-size: $font-size-xs;
  color: $color-danger;
  background: $color-danger-muted;
  border: 1px solid rgba($color-danger, 0.25);
  border-radius: $radius-sm;
  max-width: 240px;
  @include text-ellipsis(1);
}

.back-btn {
  @include flex(row, flex-start, center);
  gap: $spacing-xs;
  @include panel-bg;
  padding: $spacing-xs $spacing-md;
  border: 1px solid $border-color;
  border-radius: $radius-sm;
  color: $color-primary;
  font-size: $font-size-xs;
  cursor: pointer;
  transition: $transition-base;
  &__arrow { font-size: $font-size-lg; line-height: 1; }
  &:hover { background: rgba($color-primary, 0.12); @include box-glow($color-primary, 0.3); }
}

.refresh-btn {
  @include flex(row, flex-start, center);
  gap: $spacing-xs;
  @include panel-bg;
  padding: $spacing-xs $spacing-md;
  border: 1px solid $border-color;
  border-radius: $radius-sm;
  color: $color-success;
  font-size: $font-size-xs;
  cursor: pointer;
  transition: $transition-base;
  &__icon { display: inline-block; font-size: $font-size-sm; line-height: 1; }
  &__icon.is-spinning { animation: spin 0.8s linear infinite; }
  &:hover:not(:disabled) { background: rgba($color-success, 0.12); @include box-glow($color-success, 0.3); }
  &:disabled { opacity: 0.5; cursor: not-allowed; }
}

.chain-status {
  @include flex(column, flex-start, stretch);
  gap: $spacing-md;
  &__indicator {
    @include panel-bg;
    @include tech-corners($color-primary, 10px);
    position: relative;
    @include flex-center;
    flex-direction: column;
    gap: $spacing-sm;
    padding: $spacing-lg 0;
    background: rgba($color-danger, 0.06);
    border-color: rgba($color-danger, 0.3);
    &.is-online {
      background: rgba($color-success, 0.06);
      border-color: rgba($color-success, 0.3);
    }
  }
  &__pulse {
    position: absolute;
    top: 22px;
    width: 56px;
    height: 56px;
    border-radius: 50%;
    border: 2px solid rgba($color-danger, 0.5);
    animation: pulse-ring 1.8s ease-out infinite;
    .is-online & { border-color: rgba($color-success, 0.5); }
  }
  &__core {
    width: 56px;
    height: 56px;
    border-radius: 50%;
    background: rgba($color-danger, 0.15);
    border: 2px solid $color-danger;
    @include box-glow($color-danger, 0.5);
    .is-online & {
      background: rgba($color-success, 0.15);
      border-color: $color-success;
      @include box-glow($color-success, 0.5);
    }
  }
  &__text {
    font-size: $font-size-lg;
    font-weight: 600;
    letter-spacing: 2px;
    color: $color-danger;
    @include text-glow($color-danger, 0.4);
    .is-online & {
      color: $color-success;
      @include text-glow($color-success, 0.4);
    }
  }
  &__grid {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: $spacing-xs $spacing-md;
  }
}

@keyframes pulse-ring {
  0% { transform: scale(0.8); opacity: 1; }
  100% { transform: scale(1.6); opacity: 0; }
}

.info-item {
  @include flex(column, flex-start, flex-start);
  gap: 2px;
  min-width: 0;
  &--full { grid-column: 1 / -1; }
  &__label { font-size: $font-size-xs; color: $text-tertiary; }
  &__value {
    font-size: $font-size-sm;
    color: $text-secondary;
    @include text-ellipsis(1);
    max-width: 100%;
    &--mono { font-family: $font-family-mono; }
  }
  &__sub { font-size: $font-size-xs; color: $text-tertiary; }
}

.block-detail {
  @include flex(column, flex-start, stretch);
  gap: $spacing-sm;
  &__header {
    @include flex(row, space-between, center);
    padding: $spacing-xs $spacing-sm;
    background: rgba($color-primary, 0.08);
    border-radius: $radius-sm;
    border-left: 2px solid $color-primary;
  }
  &__number {
    font-family: $font-family-mono;
    font-size: $font-size-lg;
    color: $color-primary;
    @include text-glow($color-primary, 0.3);
  }
  &__time { font-size: $font-size-xs; color: $text-tertiary; }
  &__grid {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: $spacing-xs $spacing-md;
  }
}

.gas-bar {
  @include flex(column, flex-start, stretch);
  gap: $spacing-xs;
  padding: $spacing-sm;
  background: rgba($color-primary, 0.04);
  border: 1px solid $border-color;
  border-radius: $radius-sm;
  &__header { @include flex(row, space-between, center); }
  &__label { font-size: $font-size-xs; color: $text-tertiary; }
  &__value { font-family: $font-family-mono; font-size: $font-size-xs; color: $text-secondary; }
}

.progress-bar {
  width: 100%;
  height: 6px;
  background: rgba(255, 255, 255, 0.06);
  border-radius: $radius-full;
  overflow: hidden;
  &__fill {
    height: 100%;
    background: $color-primary;
    border-radius: $radius-full;
    transition: width 0.4s ease;
    @include box-glow($color-primary, 0.4);
  }
}

.tx-list {
  @include flex(column, flex-start, stretch);
  gap: $spacing-xs;
  max-height: 100%;
  overflow-y: auto;
  @include custom-scrollbar;
  &__item {
    @include flex(column, flex-start, stretch);
    gap: $spacing-xs;
    padding: $spacing-sm;
    background: rgba(255, 255, 255, 0.02);
    border-radius: $radius-sm;
    border-left: 2px solid $border-color;
    transition: $transition-base;
    &:hover { background: rgba($color-primary, 0.05); border-left-color: $color-primary; }
  }
  &__hash {
    font-family: $font-family-mono;
    font-size: $font-size-xs;
    color: $color-primary;
    @include text-ellipsis(1);
    background: none;
    border: none;
    cursor: pointer;
    padding: 0;
    text-align: left;
    width: 100%;
    display: flex;
    align-items: center;
    gap: 4px;
    text-decoration: underline;
    text-decoration-color: rgba($color-primary, 0.3);
    text-underline-offset: 3px;

    &:hover {
      color: $color-primary-hover;
      text-decoration-color: $color-primary;
    }
  }

  &__hash-icon {
    opacity: 0;
    transition: opacity 0.15s ease;
    flex-shrink: 0;
  }

  &__item:hover &__hash-icon {
    opacity: 0.6;
  }
  &__row { @include flex(row, flex-start, center); gap: $spacing-xs; }
  &__party {
    @include flex(row, flex-start, center);
    gap: $spacing-xs;
    min-width: 0;
    flex: 1;
  }
  &__tag {
    font-size: 10px;
    color: $text-tertiary;
    padding: 1px 4px;
    border: 1px solid $border-color;
    border-radius: $radius-sm;
    flex-shrink: 0;
  }
  &__addr {
    font-family: $font-family-mono;
    font-size: $font-size-xs;
    color: $text-secondary;
    @include text-ellipsis(1);
  }
  &__arrow { color: $color-primary; font-size: $font-size-sm; flex-shrink: 0; }
  &__footer { @include flex(row, space-between, center); }
  &__value { font-family: $font-family-mono; font-size: $font-size-xs; color: $color-success; }
  &__index { font-family: $font-family-mono; font-size: $font-size-xs; color: $text-tertiary; }
}

.peer-list {
  @include flex(column, flex-start, stretch);
  gap: $spacing-xs;
  &__item {
    @include flex(column, flex-start, stretch);
    gap: 2px;
    padding: $spacing-sm;
    background: rgba(255, 255, 255, 0.02);
    border-radius: $radius-sm;
    border-left: 2px solid $border-color;
  }
  &__header { @include flex(row, space-between, center); gap: $spacing-xs; }
  &__name { font-size: $font-size-sm; color: $text-primary; font-weight: 600; @include text-ellipsis(1); }
  &__dot {
    width: 8px; height: 8px; border-radius: 50%;
    background: $color-success; @include box-glow($color-success, 0.5); flex-shrink: 0;
  }
  &__id { font-family: $font-family-mono; font-size: $font-size-xs; color: $text-tertiary; @include text-ellipsis(1); }
  &__endpoint { font-family: $font-family-mono; font-size: $font-size-xs; color: $color-primary; }
  &__client { font-size: $font-size-xs; color: $text-tertiary; @include text-ellipsis(1); }
}

.validator-list {
  @include flex(column, flex-start, stretch);
  gap: $spacing-xs;
  &__item {
    @include flex(column, flex-start, stretch);
    gap: $spacing-xs;
    padding: $spacing-sm;
    background: rgba(255, 255, 255, 0.02);
    border-radius: $radius-sm;
    border-left: 2px solid $border-color;
  }
  &__header { @include flex(row, space-between, center); gap: $spacing-xs; }
  &__addr {
    font-family: $font-family-mono; font-size: $font-size-xs;
    color: $text-primary; @include text-ellipsis(1); min-width: 0;
  }
  &__priority { @include flex(row, space-between, center); }
  &__priority-label { font-size: $font-size-xs; color: $text-tertiary; }
  &__priority-value { font-family: $font-family-mono; font-size: $font-size-xs; color: $color-primary; }
}

.badge {
  display: inline-flex;
  align-items: center;
  padding: 2px $spacing-sm;
  font-size: $font-size-xs;
  border: 1px solid;
  border-radius: $radius-full;
  white-space: nowrap;
  background: rgba(255, 255, 255, 0.03);
  flex-shrink: 0;
  &--active { color: $color-success; border-color: rgba($color-success, 0.4); }
  &--inactive { color: $color-info; border-color: rgba($color-info, 0.4); }
}

// ===== Transaction Detail Panel =====
.tx-detail {
  position: relative;
  @include flex(column, flex-start, stretch);
  gap: $spacing-sm;

  &__close {
    position: absolute;
    top: -8px;
    right: -8px;
    width: 24px;
    height: 24px;
    @include flex-center;
    background: $bg-overlay;
    border: 1px solid $border-color;
    border-radius: 50%;
    color: $text-tertiary;
    font-size: 16px;
    cursor: pointer;
    transition: all $transition-fast;
    line-height: 1;

    &:hover {
      color: $text-primary;
      background: $bg-hover;
      border-color: $border-strong;
    }
  }

  &__grid {
    display: grid;
    grid-template-columns: 1fr 1fr;
    gap: $spacing-xs $spacing-md;
  }

  &__input {
    max-height: 40px;
    overflow: hidden;
    word-break: break-all;
  }
}

.placeholder {
  @include flex-center;
  padding: $spacing-lg 0;
  font-size: $font-size-sm;
  color: $text-disabled;
}

.skeleton-box {
  @include flex(column, flex-start, stretch);
  gap: $spacing-sm;
  padding: $spacing-sm 0;
}

.skeleton {
  height: 14px;
  border-radius: $radius-sm;
  background: linear-gradient(90deg, rgba($color-primary, 0.05) 0%, rgba($color-primary, 0.15) 50%, rgba($color-primary, 0.05) 100%);
  background-size: 200% 100%;
  animation: skeleton-shimmer 1.4s ease-in-out infinite;
  &--line { width: 100%; }
  &--indicator { width: 80px; height: 80px; border-radius: 50%; align-self: center; }
}

@keyframes skeleton-shimmer {
  0% { background-position: 200% 0; }
  100% { background-position: -200% 0; }
}

@keyframes spin { to { transform: rotate(360deg); } }
</style>
