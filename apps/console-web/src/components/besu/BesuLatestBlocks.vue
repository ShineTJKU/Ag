<template>
  <section class="latest-blocks">
    <header class="latest-blocks__header">
      <div>
        <span>latest chain data</span>
        <strong>最新区块与交易</strong>
      </div>
      <small>{{ blocks.length }} blocks</small>
    </header>

    <div
      v-if="blocks.length"
      class="block-stack"
    >
      <article
        v-for="block in blocks"
        :key="block.hash"
        class="block-card"
      >
        <div class="block-card__head">
          <strong>#{{ formatNumber(block.number) }}</strong>
          <span>{{ formatTime(block.timestamp) || '--' }}</span>
        </div>
        <dl>
          <div>
            <dt>hash</dt>
            <dd :title="block.hash">
              {{ shortHash(block.hash) }}
            </dd>
          </div>
          <div>
            <dt>miner</dt>
            <dd :title="block.miner">
              {{ shortHash(block.miner) }}
            </dd>
          </div>
          <div>
            <dt>tx count</dt>
            <dd>{{ formatNumber(block.transactions.length) }}</dd>
          </div>
          <div>
            <dt>gas used</dt>
            <dd>{{ formatNumber(block.gas_used) }}</dd>
          </div>
        </dl>
      </article>
    </div>
    <div
      v-else
      class="empty-state"
    >
      后端未返回最新区块
    </div>

    <div class="tx-section">
      <div class="tx-section__title">
        <span>最近交易</span>
        <small>{{ transactions.length }} tx</small>
      </div>
      <div
        v-if="transactions.length"
        class="tx-list"
      >
        <div
          v-for="tx in transactions.slice(0, 6)"
          :key="tx.hash"
          class="tx-row"
        >
          <strong :title="tx.hash">{{ shortHash(tx.hash) }}</strong>
          <span>{{ shortHash(tx.from) }} -> {{ shortHash(tx.to) }}</span>
        </div>
      </div>
      <div
        v-else
        class="empty-state empty-state--compact"
      >
        最新区块暂无交易
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
import { formatNumber, formatTime } from '@/utils/format'
import type { Block, Transaction } from '@/types/api/chain'

defineProps<{
  blocks: Block[]
  transactions: Transaction[]
}>()

function shortHash(hash?: string): string {
  if (!hash) return '--'
  if (hash.length <= 18) return hash
  return `${hash.slice(0, 10)}...${hash.slice(-6)}`
}
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;

.latest-blocks {
  display: grid;
  gap: 10px;
  padding: 12px;
  border: 1px solid rgba(74, 158, 255, 0.18);
  border-radius: 8px;
  background: rgba(18, 24, 33, 0.72);
}

.latest-blocks__header,
.tx-section__title,
.block-card__head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 10px;
}

.latest-blocks__header {
  span,
  small {
    color: $text-tertiary;
    font-size: 11px;
  }

  span {
    display: block;
    font-family: Consolas, 'SFMono-Regular', monospace;
    text-transform: uppercase;
  }

  strong {
    display: block;
    margin-top: 3px;
    color: $text-primary;
    font-size: 15px;
  }
}

.block-stack,
.tx-list {
  display: grid;
  gap: 8px;
}

.block-card {
  padding: 10px;
  border: 1px solid rgba(74, 158, 255, 0.14);
  border-radius: 8px;
  background: rgba(11, 15, 20, 0.7);

  strong {
    color: #4A9EFF;
    font-family: Consolas, 'SFMono-Regular', monospace;
  }

  span {
    color: $text-tertiary;
    font-size: 11px;
  }

  dl {
    display: grid;
    grid-template-columns: repeat(2, minmax(0, 1fr));
    gap: 8px;
    margin: 10px 0 0;
  }

  dt {
    color: $text-tertiary;
    font-size: 10px;
  }

  dd {
    overflow: hidden;
    margin: 3px 0 0;
    color: $text-secondary;
    font-family: Consolas, 'SFMono-Regular', monospace;
    font-size: 11px;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
}

.tx-section {
  display: grid;
  gap: 8px;
  padding-top: 2px;
}

.tx-section__title {
  color: $text-secondary;
  font-size: 12px;

  small {
    color: $text-tertiary;
    font-family: Consolas, 'SFMono-Regular', monospace;
  }
}

.tx-row {
  display: grid;
  gap: 3px;
  padding: 8px 9px;
  border: 1px solid rgba(74, 158, 255, 0.12);
  border-radius: 8px;
  background: rgba(255, 255, 255, 0.02);

  strong,
  span {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  strong {
    color: #4A9EFF;
    font-family: Consolas, 'SFMono-Regular', monospace;
    font-size: 12px;
  }

  span {
    color: $text-tertiary;
    font-family: Consolas, 'SFMono-Regular', monospace;
    font-size: 11px;
  }
}

.empty-state {
  padding: 20px 10px;
  border: 1px dashed rgba(74, 158, 255, 0.18);
  border-radius: 8px;
  color: $text-tertiary;
  font-size: 12px;
  text-align: center;

  &--compact {
    padding: 12px 10px;
  }
}
</style>
