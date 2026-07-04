<template>
  <div class="api-error-block">
    <div class="api-error-block__icon">
      &#x2717;
    </div>
    <div class="api-error-block__body">
      <div class="api-error-block__msg">
        {{ message || 'Unknown error' }}
      </div>
      <div
        v-if="code"
        class="api-error-block__detail"
      >
        <span class="api-error-block__tag">code</span>
        <span class="api-error-block__val">{{ code }}</span>
      </div>
      <div
        v-if="requestId"
        class="api-error-block__detail"
      >
        <span class="api-error-block__tag">request_id</span>
        <span class="api-error-block__val">{{ requestId }}</span>
      </div>
      <div
        v-if="httpStatus"
        class="api-error-block__detail"
      >
        <span class="api-error-block__tag">status</span>
        <span class="api-error-block__val">{{ httpStatus }}</span>
      </div>
    </div>
    <button
      v-if="onRetry"
      class="api-error-block__retry"
      :disabled="retrying"
      @click="onRetry"
    >
      {{ retrying ? 'Retrying...' : 'Retry' }}
    </button>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'

withDefaults(
  defineProps<{
    code?: string
    message?: string
    requestId?: string
    httpStatus?: number
    onRetry?: () => Promise<void> | void
  }>(),
  {
    code: '',
    message: '',
    requestId: '',
  },
)

const retrying = ref(false)
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.api-error-block {
  display: flex;
  align-items: flex-start;
  gap: $spacing-sm;
  padding: $spacing-sm $spacing-md;
  background: rgba($color-danger, 0.06);
  border: 1px solid rgba($color-danger, 0.2);
  border-radius: $radius-sm;

  &__icon {
    flex-shrink: 0;
    color: $color-danger;
    font-size: $font-size-sm;
    line-height: 1.4;
    margin-top: 1px;
  }

  &__body {
    flex: 1;
    min-width: 0;
  }

  &__msg {
    font-size: $font-size-xs;
    color: $color-danger;
    line-height: 1.4;
    word-break: break-word;
  }

  &__detail {
    display: flex;
    align-items: baseline;
    gap: $spacing-xs;
    margin-top: 2px;
  }

  &__tag {
    font-size: 10px;
    color: $text-muted;
    font-family: $font-family-mono;
    flex-shrink: 0;
  }

  &__val {
    font-size: 10px;
    color: $text-tertiary;
    font-family: $font-family-mono;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  &__retry {
    flex-shrink: 0;
    padding: 2px $spacing-sm;
    font-size: 10px;
    font-weight: 600;
    color: $color-danger;
    background: rgba($color-danger, 0.1);
    border: 1px solid rgba($color-danger, 0.3);
    border-radius: $radius-xs;
    cursor: pointer;
    transition: $transition-fast;

    &:hover:not(:disabled) {
      background: rgba($color-danger, 0.2);
    }
    &:disabled {
      opacity: 0.5;
      cursor: not-allowed;
    }
  }
}
</style>
