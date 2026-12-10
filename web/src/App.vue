<template>
  <IxApplicationContext>
    <div id="uc-app-root" class="h-full w-full">
      <router-view />
      <Application />
      <div
        v-if="globalLoading.visible"
        class="uc-global-loading"
        role="status"
        aria-live="polite"
      >
        <IxSpinner size="md" />
        <span class="uc-global-loading-text">{{ globalLoading.text }}</span>
      </div>
    </div>
  </IxApplicationContext>
</template>

<script setup>
  import { IxApplicationContext, IxSpinner } from '@siemens/ix-vue'
  import Application from '@/components/application/index.vue'
  import { useAppStore } from '@/pinia'
  import { globalLoading } from '@/utils/ixFeedback'

  useAppStore()

  defineOptions({
    name: 'App'
  })
</script>

<style scoped>
  .uc-global-loading {
    position: fixed;
    inset: 0;
    z-index: 1070;
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    gap: 0.75rem;
    background-color: var(--si-sys-color-effects-backdrop);
  }

  .uc-global-loading-text {
    font-size: 0.875rem;
    color: var(--si-sys-color-text-primary);
  }
</style>
