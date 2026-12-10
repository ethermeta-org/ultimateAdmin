<template>
  <div class="min-h-screen w-full flex items-center justify-center p-6 bg-[var(--si-sys-color-background-0)]">
    <IxEmptyState
      icon="warning"
      header="页面未找到或当前角色无访问权限"
      description="请确认目标路由存在并在角色管理中已分配权限"
      action="返回首页"
      @actionClick="toDashboard"
    />
  </div>
</template>

<script setup>
  import { IxEmptyState } from '@siemens/ix-vue'
  import { useRouter } from 'vue-router'
  import { useUserStore } from '@/pinia/modules/user'
  import { emitter } from '@/utils/bus'

  defineOptions({
    name: 'Error'
  })

  const userStore = useUserStore()
  const router = useRouter()

  const toDashboard = () => {
    const defaultRouter = userStore.userInfo?.authority?.defaultRouter
    if (defaultRouter && router.hasRoute(defaultRouter)) {
      router.push({ name: defaultRouter })
      return
    }
    emitter.emit('show-error', {
      code: '401',
      message: '会话已失效，请重新登录',
      fn: () => {
        userStore.ClearStorage()
        router.push({ name: 'Login', replace: true })
      }
    })
  }
</script>
