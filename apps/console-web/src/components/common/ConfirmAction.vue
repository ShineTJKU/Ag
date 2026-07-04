<template>
  <Teleport to="body">
    <Transition name="confirm-fade">
      <div
        v-if="visible"
        class="confirm-overlay"
        @click.self="cancel"
      >
        <div
          class="confirm-dialog"
          :class="{ 'confirm-dialog--danger': danger }"
        >
          <div class="confirm-dialog__header">
            <span class="confirm-dialog__title">{{ title }}</span>
          </div>
          <div class="confirm-dialog__body">
            <p class="confirm-dialog__desc">
              {{ description }}
            </p>
            <slot name="body" />
          </div>
          <div class="confirm-dialog__footer">
            <button
              class="confirm-dialog__btn confirm-dialog__btn--cancel"
              @click="cancel"
            >
              Cancel
            </button>
            <button
              class="confirm-dialog__btn confirm-dialog__btn--confirm"
              :class="{ 'is-loading': loading }"
              :disabled="loading"
              @click="onConfirm"
            >
              <span
                v-if="loading"
                class="confirm-dialog__spinner"
              />
              {{ confirmText }}
            </button>
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>

<script setup lang="ts">
withDefaults(defineProps<{
    visible: boolean
    title?: string
    description?: string
    confirmText?: string
    danger?: boolean
    loading?: boolean
  }>(), {
    title: 'Confirm Action',
    description: 'Are you sure?',
    confirmText: 'Confirm',
    danger: false,
    loading: false,
  })

const emit = defineEmits<{
  confirm: []
  cancel: []
}>()

function onConfirm() {
  emit('confirm')
}
function cancel() {
  emit('cancel')
}
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.confirm-overlay {
  position: fixed;
  inset: 0;
  z-index: $z-modal;
  background: rgba(0, 0, 0, 0.6);
  display: flex;
  align-items: center;
  justify-content: center;
  backdrop-filter: blur(4px);
}

.confirm-dialog {
  width: 400px;
  max-width: 90vw;
  background: $bg-surface;
  border: 1px solid $border-color;
  border-radius: $radius-lg;
  box-shadow: $shadow-lg;
  overflow: hidden;

  &--danger {
    .confirm-dialog__btn--confirm {
      background: rgba($color-danger, 0.15);
      border-color: rgba($color-danger, 0.4);
      color: $color-danger;
      &:hover:not(:disabled) {
        background: rgba($color-danger, 0.25);
      }
    }
  }

  &__header {
    padding: $spacing-md $spacing-lg;
    border-bottom: 1px solid $border-color;
  }

  &__title {
    font-size: $font-size-md;
    font-weight: 700;
    color: $text-primary;
  }

  &__body {
    padding: $spacing-md $spacing-lg;
  }

  &__desc {
    font-size: $font-size-sm;
    color: $text-secondary;
    line-height: 1.5;
    margin: 0;
  }

  &__footer {
    @include flex(row, flex-end, center);
    gap: $spacing-sm;
    padding: $spacing-sm $spacing-lg $spacing-md;
    border-top: 1px solid $border-color;
  }

  &__btn {
    padding: $spacing-xs $spacing-md;
    border-radius: $radius-sm;
    font-size: $font-size-xs;
    font-weight: 600;
    cursor: pointer;
    transition: $transition-fast;
    border: 1px solid;
    position: relative;

    &--cancel {
      background: transparent;
      border-color: $border-color;
      color: $text-secondary;
      &:hover { background: $bg-hover; color: $text-primary; }
    }

    &--confirm {
      background: rgba($color-primary, 0.12);
      border-color: rgba($color-primary, 0.35);
      color: $color-primary;
      &:hover:not(:disabled) { background: rgba($color-primary, 0.2); }
      &:disabled { opacity: 0.5; cursor: not-allowed; }
    }
  }

  &__spinner {
    display: inline-block;
    width: 12px;
    height: 12px;
    border: 1.5px solid transparent;
    border-top-color: currentColor;
    border-radius: 50%;
    animation: spin 0.6s linear infinite;
    margin-right: $spacing-xs;
    vertical-align: middle;
  }
}

.confirm-fade-enter-active { transition: opacity 0.2s; }
.confirm-fade-leave-active { transition: opacity 0.15s; }
.confirm-fade-enter-from, .confirm-fade-leave-to { opacity: 0; }

@keyframes spin { to { transform: rotate(360deg); } }
</style>
