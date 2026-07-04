<template>
  <section class="anchor-history">
    <header class="anchor-history__header">
      <div>
        <span>evidence anchor</span>
        <strong>Evidence 锚定记录</strong>
      </div>
      <RouterLink
        class="anchor-history__link"
        to="/evidence"
      >
        证据详情
      </RouterLink>
    </header>

    <div
      v-if="records.length"
      class="anchor-list"
    >
      <article
        v-for="record in records.slice(0, 8)"
        :key="record.id"
        class="anchor-row"
        :class="`anchor-row--${displayState(record)}`"
      >
        <div class="anchor-row__top">
          <strong :title="record.batchId || record.evidenceId || record.id">
            {{ record.batchId || record.evidenceId || record.id }}
          </strong>
          <span>{{ statusText(record) }}</span>
        </div>
        <dl>
          <div>
            <dt>tx_hash</dt>
            <dd :title="record.txHash || ''">
              {{ shortHash(record.txHash) }}
            </dd>
          </div>
          <div>
            <dt>block_number</dt>
            <dd>{{ typeof record.blockNumber === 'number' ? record.blockNumber : '--' }}</dd>
          </div>
          <div>
            <dt>created_at</dt>
            <dd>{{ formatTime(record.createdAt) || '--' }}</dd>
          </div>
        </dl>
      </article>
    </div>

    <div
      v-else
      class="empty-state"
    >
      后端未返回 Evidence 锚定记录
    </div>
  </section>
</template>

<script setup lang="ts">
import { RouterLink } from 'vue-router'
import { formatTime } from '@/utils/format'
import type { BesuAnchorRecord } from '@/types/api/besu'

defineProps<{
  records: BesuAnchorRecord[]
}>()

function displayState(record: BesuAnchorRecord): 'anchored' | 'pending' | 'failed' | 'unknown' {
  if (record.status === 'FAILED') return 'failed'
  if (record.txHash && typeof record.blockNumber === 'number') return 'anchored'
  if (record.status === 'PENDING' || record.status === 'BATCHED' || record.status === 'PARTIAL') return 'pending'
  return 'unknown'
}

function statusText(record: BesuAnchorRecord): string {
  if (record.status === 'ANCHORED' && (!record.txHash || typeof record.blockNumber !== 'number')) {
    return '后端未返回链上回执'
  }
  return record.status || 'UNKNOWN'
}

function shortHash(hash?: string): string {
  if (!hash) return '--'
  if (hash.length <= 18) return hash
  return `${hash.slice(0, 10)}...${hash.slice(-6)}`
}
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;

.anchor-history {
  display: grid;
  gap: 10px;
  padding: 12px;
  border: 1px solid rgba(74, 158, 255, 0.18);
  border-radius: 8px;
  background: rgba(18, 24, 33, 0.72);
}

.anchor-history__header,
.anchor-row__top {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.anchor-history__header {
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

.anchor-history__link {
  flex-shrink: 0;
  color: #4A9EFF;
  font-size: 12px;
  text-decoration: none;
}

.anchor-list {
  display: grid;
  gap: 8px;
}

.anchor-row {
  padding: 9px;
  border: 1px solid rgba(74, 158, 255, 0.14);
  border-left-width: 3px;
  border-radius: 8px;
  background: rgba(11, 15, 20, 0.72);

  &--anchored {
    border-left-color: #22C55E;
  }

  &--pending {
    border-left-color: #F59E0B;
  }

  &--failed {
    border-left-color: #EF4444;
  }

  &--unknown {
    border-left-color: rgba(146, 162, 185, 0.7);
  }
}

.anchor-row__top {
  strong {
    overflow: hidden;
    color: #e8fbff;
    font-size: 12px;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  span {
    flex-shrink: 0;
    color: $text-tertiary;
    font-size: 10px;
  }
}

dl {
  display: grid;
  gap: 7px;
  margin: 8px 0 0;
}

dt {
  color: $text-tertiary;
  font-size: 10px;
}

dd {
  overflow: hidden;
  margin: 2px 0 0;
  color: $text-secondary;
  font-family: Consolas, 'SFMono-Regular', monospace;
  font-size: 11px;
  text-overflow: ellipsis;
  white-space: nowrap;
}

.empty-state {
  padding: 22px 10px;
  border: 1px dashed rgba(74, 158, 255, 0.18);
  border-radius: 8px;
  color: $text-tertiary;
  font-size: 12px;
  text-align: center;
}
</style>
