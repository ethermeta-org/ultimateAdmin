<template>
  <Teleport to="body">
    <div
      v-if="dialogVisible"
      class="uc-modal-backdrop"
      style="z-index: 1060"
      @click.self="close"
    >
      <div
        class="uc-modal-panel max-w-lg"
        role="dialog"
        aria-modal="true"
        aria-label="快捷导航命令面板"
      >
        <div class="p-3 border-b border-[var(--si-sys-color-border-4)] flex items-center gap-2">
          <IxInput
            ref="searchInputRef"
            v-model="searchInput"
            class="flex-1"
            placeholder="输入菜单名称或操作指令..."
            @keydown.enter.prevent="activateFirst"
          />
          <IxIconButton
            icon="close"
            variant="subtle-tertiary"
            size="24"
            aria-label="关闭命令面板"
            @click="close"
          />
        </div>

        <div class="uc-modal-body max-h-[52vh] flex flex-col gap-3">
          <div v-for="(option, index) in filteredGroups" :key="index">
            <div
              v-if="option.children.length"
              class="text-xs font-semibold uppercase tracking-wide text-[var(--si-sys-color-text-secondary)] mb-1 px-1"
            >
              {{ option.label }}
            </div>
            <button
              v-for="(item, key) in option.children"
              :key="`${index}-${key}`"
              type="button"
              class="uc-command-item"
              @click="runItem(item)"
            >
              <IxIcon :name="item.icon" size="16" />
              <span class="truncate">{{ item.label }}</span>
            </button>
          </div>
          <div
            v-if="totalMatches === 0"
            class="py-6 text-center text-xs text-[var(--si-sys-color-text-secondary)]"
          >
            没有匹配的导航项或操作
          </div>
        </div>

        <div class="uc-modal-footer justify-between">
          <span class="text-xs text-[var(--si-sys-color-text-secondary)]">
            Enter 跳转第一项 · Esc 关闭
          </span>
          <IxButton variant="secondary" @click="close">关闭</IxButton>
        </div>
      </div>
    </div>
  </Teleport>
</template>

<script setup>
  import { computed, nextTick, onBeforeUnmount, ref, watch } from 'vue'
  import { useRoute, useRouter } from 'vue-router'
  import { IxButton, IxIcon, IxIconButton, IxInput } from '@siemens/ix-vue'
  import { useRouterStore } from '@/pinia/modules/router'
  import { useAppStore, useUserStore } from '@/pinia'
  import { pushEscapeHandler } from '@/utils/ixFeedback'
  import { resolveIxIcon } from '@/utils/ixIcons'

  defineOptions({
    name: 'CommandMenu'
  })

  const appStore = useAppStore()
  const userStore = useUserStore()
  const router = useRouter()
  const route = useRoute()
  const routerStore = useRouterStore()

  const dialogVisible = ref(false)
  const searchInput = ref('')
  const searchInputRef = ref(null)
  let disposeEscape = null

  const flattenMenus = (menus) => {
    const items = []
    menus?.forEach((menu) => {
      if (menu.hidden) return
      if (menu.children && menu.children.length > 0) {
        items.push(...flattenMenus(menu.children))
      } else if (menu.meta?.title) {
        items.push({
          label: menu.meta.title,
          icon: resolveIxIcon(menu.meta?.icon),
          func: () => changeRouter(menu)
        })
      }
    })
    return items
  }

  const filteredGroups = computed(() => {
    const keyword = searchInput.value.trim().toLowerCase()
    const match = (label) =>
      !keyword || String(label || '').toLowerCase().includes(keyword)

    const routeItems = flattenMenus(
      routerStore.asyncRouters[0]?.children || []
    ).filter((item) => match(item.label))

    const actions = [
      {
        label: '切换深色主题 (Dark)',
        icon: 'moon',
        func: () => appStore.setColorSchema('dark')
      },
      {
        label: '切换浅色主题 (Light)',
        icon: 'sun',
        func: () => appStore.setColorSchema('light')
      },
      {
        label: '跟随系统主题 (System)',
        icon: 'light-dark',
        func: () => appStore.setColorSchema('system')
      },
      {
        label: '退出登录',
        icon: 'log-out',
        func: () => userStore.LoginOut()
      }
    ].filter((item) => match(item.label))

    return [
      { label: '跳转页面', children: routeItems },
      { label: '快捷操作', children: actions }
    ]
  })

  const totalMatches = computed(() =>
    filteredGroups.value.reduce((sum, g) => sum + g.children.length, 0)
  )

  const open = () => {
    searchInput.value = ''
    dialogVisible.value = true
    nextTick(() => {
      searchInputRef.value?.$el?.focusInput?.()
    })
  }

  const close = () => {
    dialogVisible.value = false
  }

  const runItem = (item) => {
    close()
    item.func()
  }

  const activateFirst = () => {
    for (const group of filteredGroups.value) {
      if (group.children.length > 0) {
        runItem(group.children[0])
        return
      }
    }
  }

  const changeRouter = (target) => {
    const targetName = target.name
    const query = {}
    const params = {}
    routerStore.routeMap[targetName]?.parameters?.forEach((item) => {
      if (item.type === 'query') query[item.key] = item.value
      else params[item.key] = item.value
    })
    if (targetName === route.name) return
    if (
      typeof targetName === 'string' &&
      (targetName.startsWith('http://') || targetName.startsWith('https://'))
    ) {
      window.open(targetName, '_blank', 'noopener,noreferrer')
    } else {
      router.push({ name: targetName, query, params })
    }
  }

  const cleanupEscape = () => {
    if (disposeEscape) {
      disposeEscape()
      disposeEscape = null
    }
  }

  watch(
    dialogVisible,
    (openState) => {
      cleanupEscape()
      if (openState) {
        disposeEscape = pushEscapeHandler(close)
      }
    },
    { immediate: true }
  )

  onBeforeUnmount(() => {
    cleanupEscape()
  })

  defineExpose({ open, close })
</script>

<style scoped>
  .uc-command-item {
    width: 100%;
    display: flex;
    align-items: center;
    gap: 0.5rem;
    padding: 0.5rem 0.625rem;
    border-radius: 3px;
    background: transparent;
    color: var(--si-sys-color-text-primary);
    font-size: 0.875rem;
    text-align: left;
    cursor: pointer;
  }

  .uc-command-item:hover {
    background-color: var(--si-sys-color-background-hover);
  }
</style>
