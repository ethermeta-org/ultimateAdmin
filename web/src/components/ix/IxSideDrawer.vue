<template>
  <Teleport to="body">
    <div
      v-if="modelValue"
      class="uc-drawer-backdrop"
      @click.self="closeOnBackdrop && handleClose()"
    >
      <aside
        class="uc-drawer-panel"
        :style="{ width: resolvedWidth }"
        role="dialog"
        aria-modal="true"
        :aria-label="title"
      >
        <header class="uc-drawer-header">
          <div class="min-w-0">
            <h3 class="m-0 text-base font-semibold truncate text-[var(--si-sys-color-text-primary)]">
              {{ title }}
            </h3>
            <p v-if="subtitle" class="m-0 mt-0.5 text-xs text-[var(--si-sys-color-text-secondary)]">
              {{ subtitle }}
            </p>
          </div>
          <div class="flex items-center gap-2 shrink-0">
            <slot name="header-actions" />
            <IxIconButton
              icon="close"
              variant="subtle-tertiary"
              size="24"
              aria-label="关闭抽屉"
              @click="handleClose"
            />
          </div>
        </header>

        <div class="uc-drawer-body">
          <slot />
        </div>

        <footer v-if="$slots.footer" class="uc-drawer-footer">
          <slot name="footer" />
        </footer>
      </aside>
    </div>
  </Teleport>
</template>

<script setup>
  import { computed, onBeforeUnmount, watch } from 'vue'
  import { IxIconButton } from '@siemens/ix-vue'
  import { useAppStore } from '@/pinia'
  import { pushEscapeHandler } from '@/utils/ixFeedback'

  const props = defineProps({
    modelValue: {
      type: Boolean,
      default: false
    },
    title: {
      type: String,
      default: ''
    },
    subtitle: {
      type: String,
      default: ''
    },
    width: {
      type: String,
      default: ''
    },
    closeOnBackdrop: {
      type: Boolean,
      default: true
    },
    closeOnEscape: {
      type: Boolean,
      default: true
    }
  })

  const emit = defineEmits(['update:modelValue', 'close'])

  const appStore = useAppStore()
  let disposeEscape = null

  const resolvedWidth = computed(() => {
    if (appStore.device === 'mobile') return '100%'
    return props.width || appStore.drawerSize || '640px'
  })

  const handleClose = () => {
    emit('update:modelValue', false)
    emit('close')
  }

  const cleanupEscape = () => {
    if (disposeEscape) {
      disposeEscape()
      disposeEscape = null
    }
  }

  watch(
    () => props.modelValue,
    (open) => {
      cleanupEscape()
      if (open && props.closeOnEscape) {
        disposeEscape = pushEscapeHandler(handleClose)
      }
    },
    { immediate: true }
  )

  onBeforeUnmount(() => {
    cleanupEscape()
  })
</script>

<style scoped>
  .uc-drawer-backdrop {
    position: fixed;
    inset: 0;
    z-index: 1040;
    background-color: var(--si-sys-color-effects-backdrop);
    display: flex;
    justify-content: flex-end;
  }

  .uc-drawer-panel {
    max-width: 100vw;
    height: 100%;
    background-color: var(--si-sys-color-background-1);
    border-left: 1px solid var(--si-sys-color-border-3);
    box-shadow: var(--si-sys-color-effects-shadow-40);
    display: flex;
    flex-direction: column;
  }

  .uc-drawer-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 1rem;
    padding: 0.875rem 1.25rem;
    border-bottom: 1px solid var(--si-sys-color-border-4);
    flex-shrink: 0;
  }

  .uc-drawer-body {
    flex: 1 1 auto;
    overflow: auto;
    padding: 1.25rem;
  }

  .uc-drawer-footer {
    display: flex;
    align-items: center;
    justify-content: flex-end;
    gap: 0.5rem;
    padding: 0.75rem 1.25rem;
    border-top: 1px solid var(--si-sys-color-border-4);
    background-color: var(--si-sys-color-background-2);
    flex-shrink: 0;
  }
</style>
