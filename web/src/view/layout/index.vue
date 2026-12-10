<template>
  <IxApplication
    theme="community"
    :color-schema="appStore.colorSchema"
  >
    <IxApplicationHeader
      :name="$GIN_VUE_ADMIN.appName"
      name-suffix="Controller Console"
    >
      <template #logo>
        <div class="flex items-center cursor-pointer" @click="goHome">
          <Logo :size="1.5" />
        </div>
      </template>

      <div class="flex items-center gap-2">
        <IxPill variant="accent" outline>
          {{ userStore.userInfo.authority?.authorityName || 'Admin' }}
        </IxPill>
        <IxIconButton
          icon="search"
          variant="subtle-tertiary"
          aria-label="快捷导航 (Ctrl+K)"
          @click="openCommandMenu"
        />
        <IxIconButton
          icon="refresh"
          variant="subtle-tertiary"
          aria-label="刷新当前视图"
          @click="reload"
        />
        <IxIconButton
          :icon="appStore.isDark ? 'sun' : 'moon'"
          variant="subtle-tertiary"
          :aria-label="appStore.isDark ? '切换到浅色模式' : '切换到深色模式'"
          @click="appStore.toggleTheme(!appStore.isDark)"
        />
      </div>
    </IxApplicationHeader>

    <IxMenu
      :start-expanded="true"
      :enable-toggle-theme="true"
      i18n-expand="展开导航"
      i18n-collapse="收起导航"
      i18n-settings="设置"
      i18n-legal="关于与版权"
      i18n-toggle-theme="切换主题"
    >
      <IxMenuAvatar
        :top="displayUserName"
        :bottom="userStore.userInfo.authority?.authorityName || ''"
        :initials="userInitials"
        i18n-logout="退出登录"
        @logoutClick="userStore.LoginOut()"
      >
        <IxMenuAvatarItem
          icon="user"
          label="个人设置"
          @itemClick="goPerson"
        />
        <IxMenuAvatarItem
          v-for="item in switchableRoles"
          :key="item.authorityId"
          icon="roles"
          :label="`切换角色：${item.authorityName}`"
          @itemClick="changeUserAuth(item.authorityId)"
        />
      </IxMenuAvatar>

      <template v-for="item in visibleMenus" :key="item.name || item.path">
        <IxMenuCategory
          v-if="item.children && item.children.length > 0"
          :icon="resolveIxIcon(item.meta?.icon)"
          :label="item.meta?.title || item.name"
        >
          <IxMenuItem
            v-for="child in item.children"
            :key="child.name || child.path"
            :icon="resolveIxIcon(child.meta?.icon)"
            :label="child.meta?.title || child.name"
            :active="isMenuActive(child)"
            @click="navigateMenu(child)"
          />
        </IxMenuCategory>

        <IxMenuItem
          v-else
          :icon="resolveIxIcon(item.meta?.icon)"
          :label="item.meta?.title || item.name"
          :active="isMenuActive(item)"
          @click="navigateMenu(item)"
        />
      </template>

      <IxMenuSettings
        label="系统设置"
        :suppress-legacy-tabs="true"
        aria-label-close-button="关闭设置"
      >
        <IxTabSet>
          <IxTabs activeTabKey="appearance">
            <IxTabItem tabKey="appearance" label="外观与主题" :selected="true" />
          </IxTabs>
          <IxTabPanel tabKey="appearance">
            <div class="flex flex-col gap-4 max-w-md pt-2">
              <div class="text-sm text-[var(--si-sys-color-text-secondary)]">
                选择工业控制面板的外观主题模式（默认使用 Siemens iX Community Dark）。
              </div>
              <div class="flex flex-wrap gap-2">
                <IxButton
                  :variant="appStore.colorSchema === 'dark' ? 'primary' : 'secondary'"
                  icon="moon"
                  @click="appStore.setColorSchema('dark')"
                >
                  深色 (Dark)
                </IxButton>
                <IxButton
                  :variant="appStore.colorSchema === 'light' ? 'primary' : 'secondary'"
                  icon="sun"
                  @click="appStore.setColorSchema('light')"
                >
                  浅色 (Light)
                </IxButton>
                <IxButton
                  :variant="appStore.colorSchema === 'system' ? 'primary' : 'secondary'"
                  icon="light-dark"
                  @click="appStore.setColorSchema('system')"
                >
                  跟随系统
                </IxButton>
              </div>
            </div>
          </IxTabPanel>
        </IxTabSet>
      </IxMenuSettings>

      <IxMenuAbout
        label="关于与版权"
        :suppress-legacy-tabs="true"
        aria-label-close-button="关闭关于"
      >
        <IxTabSet>
          <IxTabs activeTabKey="about">
            <IxTabItem tabKey="about" label="关于系统" :selected="true" />
          </IxTabs>
          <IxTabPanel tabKey="about">
            <div class="flex flex-col gap-4 pt-2 max-w-xl">
              <div class="uc-surface">
                <div class="font-semibold text-base mb-1">
                  {{ $GIN_VUE_ADMIN.appName }}
                </div>
                <div class="text-xs text-[var(--si-sys-color-text-secondary)]">
                  基于 Siemens Industrial Experience (iX) v6 的工业运动控制器管理面板
                </div>
              </div>
              <BottomInfo />
            </div>
          </IxTabPanel>
        </IxTabSet>
      </IxMenuAbout>
    </IxMenu>

    <IxContent>
      <router-view v-if="reloadFlag" v-slot="{ Component, route: viewRoute }">
        <transition mode="out-in" name="fade">
          <keep-alive :include="routerStore.keepAliveRouters">
            <component :is="Component" :key="viewRoute.fullPath" />
          </keep-alive>
        </transition>
      </router-view>
      <CommandMenu ref="commandRef" />
    </IxContent>
  </IxApplication>
</template>

<script setup>
  import { computed, nextTick, onBeforeUnmount, onMounted, ref } from 'vue'
  import { useRoute, useRouter } from 'vue-router'
  import {
    IxApplication,
    IxApplicationHeader,
    IxButton,
    IxContent,
    IxIconButton,
    IxMenu,
    IxMenuAbout,
    IxMenuAvatar,
    IxMenuAvatarItem,
    IxMenuCategory,
    IxMenuItem,
    IxMenuSettings,
    IxPill,
    IxTabItem,
    IxTabPanel,
    IxTabs,
    IxTabSet
  } from '@siemens/ix-vue'
  import { setUserAuthority } from '@/api/user'
  import BottomInfo from '@/components/bottomInfo/bottomInfo.vue'
  import CommandMenu from '@/components/commandMenu/index.vue'
  import Logo from '@/components/logo/index.vue'
  import useResponsive from '@/hooks/responsive'
  import { useAppStore } from '@/pinia'
  import { useRouterStore } from '@/pinia/modules/router'
  import { useUserStore } from '@/pinia/modules/user'
  import { emitter } from '@/utils/bus'
  import { toastError } from '@/utils/ixFeedback'
  import { resolveIxIcon } from '@/utils/ixIcons'

  defineOptions({
    name: 'GvaLayout'
  })

  useResponsive(true)

  const appStore = useAppStore()
  const routerStore = useRouterStore()
  const userStore = useUserStore()
  const router = useRouter()
  const route = useRoute()

  const commandRef = ref(null)
  const reloadFlag = ref(true)
  let reloadTimer = null

  const filterMenus = (items) => {
    if (!Array.isArray(items)) return []
    const visible = []
    for (const item of items) {
      if (!item || item.hidden) continue
      const children = filterMenus(item.children)
      visible.push({
        ...item,
        children
      })
    }
    return visible
  }

  const visibleMenus = computed(() =>
    filterMenus(routerStore.asyncRouters[0]?.children || [])
  )

  const displayUserName = computed(
    () =>
      userStore.userInfo?.nickName ||
      userStore.userInfo?.userName ||
      'Admin'
  )

  const userInitials = computed(() => {
    const raw = String(displayUserName.value).trim()
    return raw ? raw.slice(0, 2).toUpperCase() : 'UC'
  })

  const switchableRoles = computed(() => {
    const currentId = userStore.userInfo?.authorityId
    return (userStore.userInfo?.authorities || []).filter(
      (item) => item.authorityId !== currentId
    )
  })

  const isMenuActive = (item) => route.name === item?.name

  const navigateMenu = (item) => {
    if (!item?.name) return
    const targetName = String(item.name)
    if (
      targetName.startsWith('http://') ||
      targetName.startsWith('https://')
    ) {
      window.open(targetName, '_blank', 'noopener,noreferrer')
      return
    }
    if (targetName === route.name) return
    const query = {}
    const params = {}
    routerStore.routeMap[targetName]?.parameters?.forEach((p) => {
      if (p.type === 'query') query[p.key] = p.value
      else params[p.key] = p.value
    })
    router.push({ name: targetName, query, params })
  }

  const goHome = () => {
    const defaultRouter = userStore.userInfo?.authority?.defaultRouter
    if (defaultRouter && router.hasRoute(defaultRouter)) {
      router.push({ name: defaultRouter })
    }
  }

  const goPerson = () => {
    router.push({ name: 'person' })
  }

  const changeUserAuth = async (authorityId) => {
    const res = await setUserAuthority({ authorityId })
    if (res.code === 0) {
      window.sessionStorage.setItem('needToHome', 'true')
      window.location.reload()
    } else {
      toastError(res.msg || '切换角色失败')
    }
  }

  const openCommandMenu = () => {
    commandRef.value?.open()
  }

  const reload = async () => {
    if (reloadTimer) {
      window.clearTimeout(reloadTimer)
    }
    reloadTimer = window.setTimeout(async () => {
      reloadTimer = null
      if (route.meta?.keepAlive) {
        reloadFlag.value = false
        await nextTick()
        reloadFlag.value = true
      } else {
        const title = route.meta?.title
        router.push({ name: 'Reload', params: { title } })
      }
    }, 150)
  }

  const onWindowKeyDown = (event) => {
    if ((event.ctrlKey || event.metaKey) && event.key.toLowerCase() === 'k') {
      event.preventDefault()
      openCommandMenu()
    }
  }

  onMounted(() => {
    emitter.on('reload', reload)
    window.addEventListener('keydown', onWindowKeyDown)
  })

  onBeforeUnmount(() => {
    emitter.off('reload', reload)
    window.removeEventListener('keydown', onWindowKeyDown)
    if (reloadTimer) {
      window.clearTimeout(reloadTimer)
      reloadTimer = null
    }
  })
</script>
