<template>
  <div class="mx-2 flex items-center gap-2 lg:mx-4 lg:gap-4">
    <el-tooltip class="" effect="dark" content="搜索" placement="bottom">
      <span
        class="w-8 h-8 p-2 rounded-full flex items-center justify-center shadow border border-gray-200 dark:border-gray-600 cursor-pointer border-solid"
        @click="handleCommand"
      >
        <el-icon><Search /></el-icon>
      </span>
    </el-tooltip>

    <el-tooltip class="" effect="dark" content="系统设置" placement="bottom">
      <span
        class="w-8 h-8 p-2 rounded-full flex items-center justify-center shadow border border-gray-200 dark:border-gray-600 cursor-pointer border-solid"
        @click="toggleSetting"
      >
        <el-icon><Setting /></el-icon>
      </span>
    </el-tooltip>

    <el-tooltip class="" effect="dark" content="刷新" placement="bottom">
      <span
        class="w-8 h-8 p-2 rounded-full flex items-center justify-center shadow border border-gray-200 dark:border-gray-600 cursor-pointer border-solid"
        @click="toggleRefresh"
      >
        <el-icon :class="showRefreshAnmite ? 'animate-spin' : ''">
          <Refresh />
        </el-icon>
      </span>
    </el-tooltip>

    <el-tooltip class="" effect="dark" content="切换主题" placement="bottom">
      <span
        class="w-8 h-8 p-2 rounded-full flex items-center justify-center shadow border border-gray-200 dark:border-gray-600 cursor-pointer border-solid"
      >
        <el-icon v-if="appStore.isDark" @click="appStore.toggleTheme(false)">
          <Sunny />
        </el-icon>
        <el-icon v-else @click="appStore.toggleTheme(true)">
          <Moon />
        </el-icon>
      </span>
    </el-tooltip>

    <gva-setting v-model:drawer="showSettingDrawer" />
    <command-menu ref="command" />
  </div>
</template>

<script setup>
  import { useAppStore } from '@/pinia'
  import GvaSetting from '@/view/layout/setting/index.vue'
  import { ref, onMounted, onBeforeUnmount } from 'vue'
  import { emitter } from '@/utils/bus.js'
  import CommandMenu from '@/components/commandMenu/index.vue'

  const appStore = useAppStore()
  const showSettingDrawer = ref(false)
  const showRefreshAnmite = ref(false)
  const command = ref()

  let refreshTimer = null
  const toggleRefresh = () => {
    showRefreshAnmite.value = true
    emitter.emit('reload')
    if (refreshTimer) {
      clearTimeout(refreshTimer)
    }
    refreshTimer = setTimeout(() => {
      showRefreshAnmite.value = false
      refreshTimer = null
    }, 1000)
  }

  const toggleSetting = () => {
    showSettingDrawer.value = true
  }

  const handleCommand = () => {
    command.value?.open()
  }

  const handleKeyDown = (e) => {
    if (e.ctrlKey && e.key === 'k') {
      e.preventDefault()
      handleCommand()
    }
  }

  onMounted(() => {
    window.addEventListener('keydown', handleKeyDown)
  })
  onBeforeUnmount(() => {
    window.removeEventListener('keydown', handleKeyDown)
    if (refreshTimer) {
      clearTimeout(refreshTimer)
      refreshTimer = null
    }
  })
</script>
