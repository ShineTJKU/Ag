<template>
  <span
    class="domain-tag"
    :class="[`domain-tag--${domain}`, `domain-tag--${size}`]"
  >
    <span class="domain-tag__dot" />
    <span class="domain-tag__label">{{ labelMap[domain] }}</span>
  </span>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const props = withDefaults(
  defineProps<{
    domain: 'ota' | 'digital_key' | 'v2x' | 'governance' | 'evidence' | 'gateway'
    size?: 'sm' | 'md'
  }>(),
  { size: 'sm' },
)

const labelMap: Record<string, string> = {
  ota: 'OTA',
  digital_key: 'DK',
  v2x: 'V2X',
  governance: 'GOV',
  evidence: 'EVID',
  gateway: 'GW',
}

const label = computed(() => labelMap[props.domain] ?? props.domain.toUpperCase())
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.domain-tag {
  display: inline-flex;
  align-items: center;
  gap: 4px;
  border-radius: $radius-xs;
  font-weight: 600;
  letter-spacing: 0.04em;
  text-transform: uppercase;
  white-space: nowrap;
  line-height: 1;

  // Size variants
  &--sm {
    padding: 2px 6px;
    font-size: $font-size-xs;
  }
  &--md {
    padding: 3px 8px;
    font-size: $font-size-sm;
  }

  &__dot {
    width: 6px;
    height: 6px;
    border-radius: 50%;
    background: currentColor;
    flex-shrink: 0;
  }

  // Domain colors
  &--ota { color: $domain-ota; background: rgba($domain-ota, 0.10); }
  &--digital_key { color: $domain-digital-key; background: rgba($domain-digital-key, 0.10); }
  &--v2x { color: $domain-v2x; background: rgba($domain-v2x, 0.10); }
  &--governance { color: $domain-governance; background: rgba($domain-governance, 0.10); }
  &--evidence { color: $domain-evidence; background: rgba($domain-evidence, 0.10); }
  &--gateway { color: $domain-gateway; background: rgba($domain-gateway, 0.10); }
}
</style>
