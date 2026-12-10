<template>
  <div>
    <router-view v-slot="{ Component }">
      <transition mode="out-in" name="fade">
        <keep-alive :include="routerStore.keepAliveRouters">
          <component :is="Component" />
        </keep-alive>
      </transition>
    </router-view>
  </div>
</template>

<script setup>
  import { useRouterStore } from '@/pinia/modules/router'
  const routerStore = useRouterStore()

  defineOptions({
    name: 'SuperAdmin'
  })
</script>
