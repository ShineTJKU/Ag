<template>
  <div class="not-found">
    <div class="not-found__inner">
      <div class="not-found__code">
        <span class="not-found__digit">4</span>
        <span class="not-found__digit not-found__digit--ring">
          <span class="not-found__ring" />
        </span>
        <span class="not-found__digit">4</span>
      </div>
      <h1 class="not-found__title">
        页面未找到
      </h1>
      <p class="not-found__desc">
        您访问的页面不存在或已被移除，请返回数字孪生监控中心继续操作。
      </p>
      <div class="not-found__actions">
        <button
          class="not-found__btn not-found__btn--primary"
          @click="goHome"
        >
          返回首页
        </button>
        <button
          class="not-found__btn"
          @click="goBack"
        >
          返回上一页
        </button>
      </div>
      <div class="not-found__grid">
        <span /><span /><span /><span />
        <span /><span /><span /><span />
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useRouter } from 'vue-router'
import { ROUTE_CONFIG } from '@/config/app.config'

const router = useRouter()

function goHome() {
  router.push(ROUTE_CONFIG.dashboardPath)
}

function goBack() {
  router.go(-1)
}
</script>

<style lang="scss" scoped>
@use '@/styles/variables' as *;
@use '@/styles/mixins' as *;

.not-found {
  @include flex-center;
  width: 100%;
  height: 100%;
  background: radial-gradient(ellipse at center, rgba(74, 158, 255, 0.08), $bg-darkest 70%);
  overflow: hidden;

  &__inner {
    position: relative;
    @include flex(column, center, center);
    gap: $spacing-md;
    padding: $spacing-2xl $spacing-xl;
    text-align: center;
    animation: fadeInUp 0.6s ease both;
  }

  &__code {
    @include flex(row, center, center);
    gap: $spacing-sm;
    font-family: $font-family-mono;
    font-size: 120px;
    font-weight: 700;
    line-height: 1;
    color: $color-primary;
    @include text-glow($color-primary, 0.5);
  }

  &__digit {
    display: inline-block;

    &--ring {
      position: relative;
      width: 120px;
      height: 120px;
    }
  }

  &__ring {
    position: absolute;
    inset: 10px;
    border: 4px solid $color-primary;
    border-radius: 50%;
    box-shadow: 0 0 30px rgba($color-primary, 0.5), inset 0 0 30px rgba($color-primary, 0.3);
    animation: spinRing 4s linear infinite;

    &::before {
      content: '';
      position: absolute;
      top: -4px;
      left: 50%;
      width: 12px;
      height: 12px;
      border-radius: 50%;
      background: $color-primary;
      transform: translateX(-50%);
      box-shadow: 0 0 12px rgba(74, 158, 255, 0.6);
    }
  }

  &__title {
    font-size: $font-size-2xl;
    font-weight: 600;
    color: $text-primary;
    @include text-glow($color-primary, 0.3);
  }

  &__desc {
    max-width: 480px;
    font-size: $font-size-sm;
    line-height: 1.8;
    color: $text-tertiary;
  }

  &__actions {
    @include flex(row, center, center);
    gap: $spacing-md;
    margin-top: $spacing-md;
  }

  &__btn {
    padding: $spacing-sm $spacing-lg;
    font-size: $font-size-sm;
    color: $text-secondary;
    background: rgba(255, 255, 255, 0.04);
    border: 1px solid $border-color;
    border-radius: $radius-md;
    cursor: pointer;
    transition: all $transition-base;

    &:hover {
      color: $text-primary;
      border-color: $border-color-active;
      background: rgba($color-primary, 0.08);
    }

    &--primary {
      color: $bg-darkest;
      background: linear-gradient(135deg, $color-primary, $color-primary-hover);
      border-color: transparent;
      @include box-glow($color-primary, 0.4);

      &:hover {
        color: $bg-darkest;
        background: linear-gradient(135deg, $color-primary-hover, $color-primary);
        transform: translateY(-1px);
      }
    }
  }

  &__grid {
    position: absolute;
    inset: 0;
    display: grid;
    grid-template-columns: repeat(4, 1fr);
    grid-template-rows: repeat(2, 1fr);
    gap: $spacing-md;
    opacity: 0.18;
    pointer-events: none;
    z-index: -1;

    span {
      border: 1px solid $color-primary;
      border-radius: $radius-sm;
      background: rgba($color-primary, 0.04);
      animation: gridPulse 3s ease-in-out infinite;

      @for $i from 1 through 8 {
        &:nth-child(#{$i}) {
          animation-delay: #{$i * 0.2}s;
        }
      }
    }
  }
}

@keyframes spinRing {
  to {
    transform: rotate(360deg);
  }
}

@keyframes gridPulse {
  0%, 100% {
    opacity: 0.4;
  }
  50% {
    opacity: 0.9;
  }
}
</style>
