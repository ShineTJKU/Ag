<template>
  <div class="evidence-integrity">
    <!-- Legacy Warning -->
    <div
      v-if="isLegacy"
      class="evidence-integrity__legacy"
    >
      <span class="evidence-integrity__legacy-icon">&#x26A0;</span>
      <div class="evidence-integrity__legacy-body">
        <span class="evidence-integrity__legacy-label">LEGACY_CONCAT_HASH</span>
        <span class="evidence-integrity__legacy-msg">
          该批次为历史 concat-hash 审计批次，不提供 Merkle proof。batch_root
          保留用于历史审计兼容，不代表真实 Merkle Tree root。
        </span>
      </div>
    </div>

    <!-- True Merkle indicator -->
    <div
      v-else-if="isTrueMerkle"
      class="evidence-integrity__merkle-badge"
    >
      <span class="evidence-integrity__merkle-icon">&#x2714;</span>
      <span>TRUE MERKLE</span>
    </div>

    <!-- Root hashes -->
    <div class="evidence-integrity__rows">
      <div
        v-if="batch.batch_root"
        class="evidence-integrity__row"
      >
        <span class="evidence-integrity__tag">batch_root</span>
        <HashText
          :value="batch.batch_root"
          :head="10"
          :tail="8"
        />
      </div>
      <div
        v-if="batch.merkle_root"
        class="evidence-integrity__row"
      >
        <span class="evidence-integrity__tag">merkle_root</span>
        <HashText
          :value="batch.merkle_root"
          :head="10"
          :tail="8"
        />
      </div>
      <div
        v-if="batch.tx_hash"
        class="evidence-integrity__row"
      >
        <span class="evidence-integrity__tag">tx_hash</span>
        <HashText
          :value="batch.tx_hash"
          :head="10"
          :tail="8"
        />
      </div>
      <div
        v-if="batch.block_number !== null"
        class="evidence-integrity__row"
      >
        <span class="evidence-integrity__tag">block_number</span>
        <span class="evidence-integrity__val">{{ batch.block_number }}</span>
      </div>
    </div>

    <!-- Verify Integrity (only for non-legacy batches) -->
    <div
      v-if="!isLegacy"
      class="evidence-integrity__actions"
    >
      <button
        class="evidence-integrity__btn"
        :disabled="verifying"
        @click="onVerifyIntegrity"
      >
        <span
          v-if="verifying"
          class="evidence-integrity__spinner"
        />
        {{ verifying ? 'Verifying...' : 'Verify Integrity' }}
      </button>
    </div>

    <!-- Verification Report -->
    <div
      v-if="report"
      class="evidence-integrity__report"
    >
      <div class="evidence-integrity__report-title">
        Integrity Report
      </div>
      <div class="evidence-integrity__report-grid">
        <div class="check-row">
          <span
            class="check-row__icon"
            :class="report.off_chain_merkle_ok ? 'check-row__icon--ok' : 'check-row__icon--fail'"
          >{{ report.off_chain_merkle_ok ? '&#x2714;' : '&#x2717;' }}</span>
          <span class="check-row__label">OffChainMerkleOK</span>
          <span
            class="check-row__value"
            :class="report.off_chain_merkle_ok ? 'check-row__value--ok' : 'check-row__value--fail'"
          >{{ report.off_chain_merkle_ok }}</span>
        </div>
        <div class="check-row">
          <span
            class="check-row__icon"
            :class="report.off_chain_legacy_ok ? 'check-row__icon--ok' : 'check-row__icon--fail'"
          >{{ report.off_chain_legacy_ok ? '&#x2714;' : '&#x2717;' }}</span>
          <span class="check-row__label">OffChainLegacyOK</span>
          <span
            class="check-row__value"
            :class="report.off_chain_legacy_ok ? 'check-row__value--ok' : 'check-row__value--fail'"
          >{{ report.off_chain_legacy_ok }}</span>
        </div>
        <div class="check-row">
          <span
            class="check-row__icon"
            :class="report.proofs_ok ? 'check-row__icon--ok' : 'check-row__icon--fail'"
          >{{ report.proofs_ok ? '&#x2714;' : '&#x2717;' }}</span>
          <span class="check-row__label">ProofsOK</span>
          <span
            class="check-row__value"
            :class="report.proofs_ok ? 'check-row__value--ok' : 'check-row__value--fail'"
          >{{ report.proofs_ok }}</span>
        </div>
        <div class="check-row">
          <span
            class="check-row__icon"
            :class="report.on_chain_checked ? 'check-row__icon--ok' : 'check-row__icon--neutral'"
          >{{ report.on_chain_checked ? '&#x2714;' : '&#x25CB;' }}</span>
          <span class="check-row__label">OnChainChecked</span>
          <span
            class="check-row__value"
            :class="report.on_chain_checked ? 'check-row__value--ok' : 'check-row__value--neutral'"
          >{{ report.on_chain_checked }}</span>
        </div>
        <div
          v-if="report.on_chain_checked"
          class="check-row"
        >
          <span
            class="check-row__icon"
            :class="report.on_chain_root_match ? 'check-row__icon--ok' : 'check-row__icon--fail'"
          >{{ report.on_chain_root_match ? '&#x2714;' : '&#x2717;' }}</span>
          <span class="check-row__label">OnChainRootMatch</span>
          <span
            class="check-row__value"
            :class="report.on_chain_root_match ? 'check-row__value--ok' : 'check-row__value--fail'"
          >{{ report.on_chain_root_match }}</span>
        </div>
        <div
          v-if="!report.on_chain_checked"
          class="check-row"
        >
          <span class="check-row__icon check-row__icon--neutral">&#x25CB;</span>
          <span class="check-row__label">OnChainRootMatch</span>
          <span class="check-row__value check-row__value--neutral">not checked</span>
        </div>
      </div>
      <div
        v-if="report.failed_events.length"
        class="evidence-integrity__failed"
      >
        <span class="evidence-integrity__failed-label">Failed Events ({{ report.failed_events.length }})</span>
        <div
          v-for="eid in report.failed_events"
          :key="eid"
          class="evidence-integrity__failed-item"
        >
          <HashText
            :value="eid"
            :head="12"
            :tail="6"
          />
        </div>
      </div>
    </div>

    <!-- Verify Error -->
    <ApiErrorBlock
      v-if="verifyError"
      :code="verifyError.code"
      :message="verifyError.message"
      :request-id="verifyError.requestId"
    />
  </div>
</template>

<script setup lang="ts">
import { ref, computed } from 'vue'
import HashText from '@/components/common/HashText.vue'
import ApiErrorBlock from '@/components/common/ApiErrorBlock.vue'
import * as evidenceApi from '@/api/evidence'
import type { EvidenceBatch, BatchIntegrityReport } from '@/types/api/evidence'
import { toApiFailure } from '@/api/http'

const props = defineProps<{
  batch: EvidenceBatch
}>()

const verifying = ref(false)
const report = ref<BatchIntegrityReport | null>(null)
const verifyError = ref<{ code: string; message: string; requestId?: string } | null>(null)

const isLegacy = computed(() => {
  if (!props.batch) return false
  return props.batch.is_legacy_merkle || props.batch.merkle_root === props.batch.batch_root || !props.batch.merkle_root
})

const isTrueMerkle = computed(() => {
  if (!props.batch) return false
  return !isLegacy.value && props.batch.merkle_root && props.batch.merkle_root !== props.batch.batch_root
})

async function onVerifyIntegrity() {
  verifying.value = true
  verifyError.value = null
  report.value = null
  try {
    const result = await evidenceApi.verifyBatchIntegrity(props.batch.batch_id)
    report.value = result
  } catch (err) {
    verifyError.value = toApiFailure(err)
  } finally {
    verifying.value = false
  }
}
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.evidence-integrity {
  @include flex(column, flex-start, stretch);
  gap: $spacing-sm;

  // Legacy warning
  &__legacy {
    display: flex;
    align-items: flex-start;
    gap: $spacing-sm;
    padding: $spacing-sm $spacing-md;
    background: rgba($color-warning, 0.06);
    border: 1px solid rgba($color-warning, 0.2);
    border-radius: $radius-sm;
  }
  &__legacy-icon {
    flex-shrink: 0;
    color: $color-warning;
    font-size: $font-size-sm;
    line-height: 1.4;
  }
  &__legacy-body {
    @include flex(column, flex-start, flex-start);
    gap: 2px;
    min-width: 0;
  }
  &__legacy-label {
    font-size: $font-size-xs;
    font-weight: 700;
    color: $color-warning;
    font-family: $font-family-mono;
  }
  &__legacy-msg {
    font-size: $font-size-xs;
    color: $text-secondary;
    line-height: 1.45;
    word-break: break-word;
  }

  // True Merkle badge
  &__merkle-badge {
    @include flex(row, flex-start, center);
    gap: $spacing-xs;
    padding: $spacing-xs $spacing-sm;
    background: rgba($color-success, 0.08);
    border: 1px solid rgba($color-success, 0.25);
    border-radius: $radius-sm;
    font-size: $font-size-xs;
    font-weight: 700;
    color: $color-success;
    font-family: $font-family-mono;
  }
  &__merkle-icon {
    font-size: $font-size-sm;
  }

  // Root hash rows
  &__rows {
    @include flex(column, flex-start, stretch);
    gap: 2px;
  }
  &__row {
    @include flex(row, flex-start, center);
    gap: $spacing-xs;
  }
  &__tag {
    flex-shrink: 0;
    font-size: 10px;
    color: $text-muted;
    font-family: $font-family-mono;
    width: 80px;
  }
  &__val {
    font-size: $font-size-xs;
    color: $text-secondary;
    font-family: $font-family-mono;
  }

  // Actions
  &__actions {
    margin-top: $spacing-xs;
  }
  &__btn {
    @include flex(row, center, center);
    gap: $spacing-xs;
    padding: $spacing-xs $spacing-md;
    background: rgba($color-primary, 0.08);
    border: 1px solid rgba($color-primary, 0.3);
    border-radius: $radius-sm;
    color: $color-primary;
    font-size: $font-size-xs;
    font-weight: 600;
    cursor: pointer;
    transition: $transition-base;
    &:hover:not(:disabled) { background: rgba($color-primary, 0.18); }
    &:disabled { opacity: 0.5; cursor: not-allowed; }
  }
  &__spinner {
    display: inline-block;
    width: 10px;
    height: 10px;
    border: 1.5px solid transparent;
    border-top-color: currentColor;
    border-radius: 50%;
    animation: spin 0.6s linear infinite;
  }

  // Report
  &__report {
    padding: $spacing-sm $spacing-md;
    background: rgba(255, 255, 255, 0.02);
    border: 1px solid $border-color;
    border-radius: $radius-sm;
  }
  &__report-title {
    font-size: $font-size-xs;
    font-weight: 700;
    color: $text-secondary;
    margin-bottom: $spacing-xs;
  }
  &__report-grid {
    @include flex(column, flex-start, stretch);
    gap: 4px;
  }
  &__failed {
    margin-top: $spacing-sm;
    padding-top: $spacing-sm;
    border-top: 1px solid $border-color;
  }
  &__failed-label {
    font-size: 10px;
    font-weight: 700;
    color: $color-danger;
    font-family: $font-family-mono;
    margin-bottom: $spacing-xs;
    display: block;
  }
  &__failed-item {
    margin-bottom: 2px;
  }
}

// Inline check row component
.check-row {
  display: flex;
  align-items: center;
  gap: $spacing-sm;
  font-size: $font-size-xs;
  font-family: $font-family-mono;
}
.check-row__icon {
  font-size: $font-size-sm;
  flex-shrink: 0;
}
.check-row__icon--ok { color: $color-success; }
.check-row__icon--fail { color: $color-danger; }
.check-row__icon--neutral { color: $text-muted; }
.check-row__label { color: $text-tertiary; }
.check-row__value--ok { color: $color-success; font-weight: 600; }
.check-row__value--fail { color: $color-danger; font-weight: 600; }
.check-row__value--neutral { color: $text-muted; font-style: italic; }

@keyframes spin { to { transform: rotate(360deg); } }
</style>
