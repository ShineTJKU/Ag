<template>
  <Teleport to="body">
    <Transition name="drawer-slide">
      <div
        v-if="visible"
        class="proof-drawer-overlay"
        @click.self="$emit('close')"
      >
        <div class="proof-drawer">
          <!-- Header -->
          <div class="proof-drawer__header">
            <span class="proof-drawer__title">Merkle Proof</span>
            <button
              class="proof-drawer__close"
              @click="$emit('close')"
            >
              &times;
            </button>
          </div>

          <!-- Content -->
          <div class="proof-drawer__content">
            <!-- Loading -->
            <div
              v-if="loading"
              class="proof-drawer__loading"
            >
              <span class="proof-drawer__spinner" />
              <span>Loading proof...</span>
            </div>

            <!-- Legacy Warning -->
            <div
              v-else-if="legacyError"
              class="proof-drawer__legacy"
            >
              <span class="proof-drawer__legacy-icon">&#x26A0;</span>
              <div>
                <span class="proof-drawer__legacy-label">Legacy Batch</span>
                <p class="proof-drawer__legacy-msg">
                  {{ legacyError }}
                </p>
              </div>
            </div>

            <!-- Error (non-legacy) -->
            <ApiErrorBlock
              v-else-if="error"
              :code="error.code"
              :message="error.message"
              :request-id="error.requestId"
              :on-retry="retryLoad"
            />

            <!-- Proof Content -->
            <template v-else-if="proof">
              <!-- Leaf info -->
              <div class="proof-drawer__section">
                <div class="proof-drawer__section-title">
                  Event
                </div>
                <div class="proof-drawer__row">
                  <span class="proof-drawer__tag">evidence_id</span>
                  <HashText
                    :value="proof.evidence_id"
                    :head="12"
                    :tail="8"
                  />
                </div>
                <div class="proof-drawer__row">
                  <span class="proof-drawer__tag">leaf_hash</span>
                  <HashText
                    :value="proof.leaf_hash"
                    :head="10"
                    :tail="8"
                  />
                </div>
                <div class="proof-drawer__row">
                  <span class="proof-drawer__tag">leaf_index</span>
                  <span class="proof-drawer__val">{{ proof.leaf_index }}</span>
                </div>
                <div class="proof-drawer__row">
                  <span class="proof-drawer__tag">merkle_root</span>
                  <HashText
                    :value="proof.merkle_root"
                    :head="10"
                    :tail="8"
                  />
                </div>
              </div>

              <!-- Proof Path -->
              <div class="proof-drawer__section">
                <div class="proof-drawer__section-title">
                  Proof Path ({{ proof.proof.length }} nodes)
                </div>
                <div class="proof-drawer__proof-path">
                  <div
                    v-for="(node, idx) in proof.proof"
                    :key="idx"
                    class="proof-drawer__proof-node"
                  >
                    <span class="proof-drawer__proof-idx">{{ idx }}</span>
                    <span
                      class="proof-drawer__proof-dir"
                      :class="{ 'is-left': !node.is_left, 'is-right': node.is_left }"
                    >
                      {{ node.is_left ? 'L' : 'R' }}
                    </span>
                    <HashText
                      :value="node.sibling_hash"
                      :head="10"
                      :tail="8"
                    />
                  </div>
                </div>
              </div>

              <!-- Verify Proof -->
              <div class="proof-drawer__verify">
                <button
                  class="proof-drawer__verify-btn"
                  :disabled="verifying"
                  @click="onVerifyProof"
                >
                  <span
                    v-if="verifying"
                    class="proof-drawer__spinner"
                  />
                  {{ verifying ? 'Verifying...' : 'Verify Proof' }}
                </button>

                <!-- Verify Result -->
                <div
                  v-if="verifyResult !== null"
                  class="proof-drawer__verify-result"
                >
                  <span
                    class="proof-drawer__verify-badge"
                    :class="verifyResult ? 'is-ok' : 'is-fail'"
                  >
                    {{ verifyResult ? 'VERIFIED' : 'FAILED' }}
                  </span>
                </div>
              </div>
            </template>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
import { ref, watch } from 'vue'
import HashText from '@/components/common/HashText.vue'
import ApiErrorBlock from '@/components/common/ApiErrorBlock.vue'
import * as evidenceApi from '@/api/evidence'
import type { MerkleProofResponse } from '@/types/api/evidence'
import { toApiFailure } from '@/api/http'

const props = defineProps<{
  visible: boolean
  batchId: string
  evidenceId: string
}>()

defineEmits<{
  close: []
}>()

const loading = ref(false)
const proof = ref<MerkleProofResponse | null>(null)
const error = ref<{ code: string; message: string; requestId?: string } | null>(null)
const legacyError = ref<string | null>(null)
const verifying = ref(false)
const verifyResult = ref<boolean | null>(null)

async function loadProof() {
  loading.value = true
  error.value = null
  legacyError.value = null
  proof.value = null
  verifyResult.value = null
  try {
    const result = await evidenceApi.getMerkleProof(props.batchId, props.evidenceId)
    proof.value = result
  } catch (err) {
    const failure = toApiFailure(err)
    // Legacy batch: backend returns 404 with MERKLE_PROOF_NOT_FOUND or message about legacy
    if (failure.code === 'MERKLE_PROOF_NOT_FOUND' || failure.code === 'BATCH_NOT_FOUND') {
      const msg = failure.message || ''
      if (msg.toLowerCase().includes('legacy')) {
        legacyError.value = msg
      } else {
        legacyError.value = `Legacy batch has no Merkle proof (batch may not support Merkle verification)`
      }
    } else {
      error.value = failure
    }
  } finally {
    loading.value = false
  }
}

async function retryLoad() {
  await loadProof()
}

async function onVerifyProof() {
  verifying.value = true
  verifyResult.value = null
  try {
    const result = await evidenceApi.verifyEventProof(props.batchId, props.evidenceId)
    verifyResult.value = result.verified
  } catch (err) {
    error.value = toApiFailure(err)
  } finally {
    verifying.value = false
  }
}

watch(() => props.visible, (visible) => {
  if (visible) loadProof()
})
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.proof-drawer-overlay {
  position: fixed;
  inset: 0;
  z-index: $z-modal;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  justify-content: flex-end;
}

.proof-drawer {
  width: 480px;
  max-width: 100%;
  height: 100%;
  background: $bg-surface;
  border-left: 1px solid $border-color;
  box-shadow: $shadow-lg;
  display: flex;
  flex-direction: column;
  overflow: hidden;

  &__header {
    @include flex(row, space-between, center);
    padding: $spacing-md $spacing-lg;
    border-bottom: 1px solid $border-color;
    flex-shrink: 0;
  }

  &__title {
    font-size: $font-size-md;
    font-weight: 700;
    color: $text-primary;
  }

  &__close {
    background: none;
    border: none;
    color: $text-tertiary;
    font-size: $font-size-xl;
    cursor: pointer;
    padding: $spacing-xs;
    line-height: 1;
    &:hover { color: $text-primary; }
  }

  &__content {
    flex: 1;
    overflow-y: auto;
    padding: $spacing-md $spacing-lg;
    @include custom-scrollbar;
  }

  &__loading {
    @include flex(row, center, center);
    gap: $spacing-sm;
    padding: $spacing-3xl 0;
    color: $text-tertiary;
    font-size: $font-size-sm;
  }

  &__spinner {
    display: inline-block;
    width: 16px;
    height: 16px;
    border: 2px solid transparent;
    border-top-color: $color-primary;
    border-radius: 50%;
    animation: spin 0.7s linear infinite;
  }

  // Legacy warning
  &__legacy {
    @include flex(row, flex-start, flex-start);
    gap: $spacing-sm;
    padding: $spacing-md;
    background: rgba($color-warning, 0.06);
    border: 1px solid rgba($color-warning, 0.2);
    border-radius: $radius-sm;
  }
  &__legacy-icon {
    flex-shrink: 0;
    color: $color-warning;
    font-size: $font-size-lg;
  }
  &__legacy-label {
    display: block;
    font-size: $font-size-xs;
    font-weight: 700;
    color: $color-warning;
    font-family: $font-family-mono;
    margin-bottom: $spacing-xs;
  }
  &__legacy-msg {
    font-size: $font-size-xs;
    color: $text-secondary;
    line-height: 1.5;
    margin: 0;
    word-break: break-word;
  }

  // Sections
  &__section {
    margin-bottom: $spacing-md;
  }
  &__section-title {
    font-size: $font-size-xs;
    font-weight: 700;
    color: $text-tertiary;
    text-transform: uppercase;
    letter-spacing: 0.5px;
    margin-bottom: $spacing-sm;
  }

  &__row {
    @include flex(row, flex-start, center);
    gap: $spacing-xs;
    margin-bottom: 4px;
  }
  &__tag {
    flex-shrink: 0;
    font-size: 10px;
    color: $text-muted;
    font-family: $font-family-mono;
    width: 88px;
  }
  &__val {
    font-size: $font-size-xs;
    color: $text-secondary;
    font-family: $font-family-mono;
  }

  // Proof Path
  &__proof-path {
    @include flex(column, flex-start, stretch);
    gap: 4px;
  }
  &__proof-node {
    @include flex(row, flex-start, center);
    gap: $spacing-sm;
    padding: $spacing-xs $spacing-sm;
    background: rgba(255, 255, 255, 0.02);
    border: 1px solid $border-subtle;
    border-radius: $radius-xs;
  }
  &__proof-idx {
    flex-shrink: 0;
    width: 20px;
    font-size: 10px;
    color: $text-muted;
    font-family: $font-family-mono;
    text-align: center;
  }
  &__proof-dir {
    flex-shrink: 0;
    width: 18px;
    height: 18px;
    display: flex;
    align-items: center;
    justify-content: center;
    font-size: 10px;
    font-weight: 700;
    font-family: $font-family-mono;
    border-radius: $radius-xs;
    &.is-left {
      background: rgba($color-primary, 0.12);
      color: $color-primary;
    }
    &.is-right {
      background: rgba($color-warning, 0.12);
      color: $color-warning;
    }
  }

  // Verify
  &__verify {
    @include flex(row, flex-start, center);
    gap: $spacing-md;
    margin-top: $spacing-md;
    padding-top: $spacing-md;
    border-top: 1px solid $border-color;
  }
  &__verify-btn {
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
  &__verify-result {
    @include flex(row, center, center);
  }
  &__verify-badge {
    font-size: $font-size-xs;
    font-weight: 700;
    font-family: $font-family-mono;
    padding: 2px $spacing-sm;
    border-radius: $radius-sm;
    border: 1px solid;
    &.is-ok {
      color: $color-success;
      background: rgba($color-success, 0.08);
      border-color: rgba($color-success, 0.3);
    }
    &.is-fail {
      color: $color-danger;
      background: rgba($color-danger, 0.08);
      border-color: rgba($color-danger, 0.3);
    }
  }
}

.drawer-slide-enter-active { transition: opacity 0.2s; }
.drawer-slide-leave-active { transition: opacity 0.15s; }
.drawer-slide-enter-from, .drawer-slide-leave-to { opacity: 0; }

@keyframes spin { to { transform: rotate(360deg); } }
</style>
