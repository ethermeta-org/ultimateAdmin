import { login, getUserInfo } from '@/api/user'
import { jsonInBlacklist } from '@/api/jwt'
import router from '@/router/index'
import {
  hideGlobalLoading,
  showGlobalLoading,
  toastError
} from '@/utils/ixFeedback'
import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import { useRouterStore } from './router'
import { useCookies } from '@vueuse/integrations/useCookies'
import { useStorage } from '@vueuse/core'

export const useUserStore = defineStore('user', () => {
  const userInfo = ref({
    uuid: '',
    nickName: '',
    headerImg: '',
    authority: {}
  })
  const token = useStorage('token', '')
  const xToken = useCookies()
  const currentToken = computed(() => token.value || xToken.get('x-token') || '')

  const setUserInfo = (val) => {
    userInfo.value = val
  }

  const setToken = (val) => {
    token.value = val
    if (val) {
      xToken.set('x-token', val, { path: '/', sameSite: 'lax' })
    } else {
      xToken.remove('x-token', { path: '/' })
    }
  }

  const ResetUserInfo = (value = {}) => {
    userInfo.value = {
      ...userInfo.value,
      ...value
    }
  }

  const GetUserInfo = async () => {
    const res = await getUserInfo()
    if (res.code === 0) {
      setUserInfo(res.data.userInfo)
    }
    return res
  }

  const LoginIn = async (loginInfo) => {
    showGlobalLoading('登录中，请稍候...')
    try {
      const res = await login(loginInfo)

      if (res.code !== 0) {
        return false
      }
      setUserInfo(res.data.user)
      setToken(res.data.token)

      const routerStore = useRouterStore()
      await routerStore.SetAsyncRouter()
      const asyncRouters = routerStore.asyncRouters

      asyncRouters.forEach((asyncRouter) => {
        router.addRoute(asyncRouter)
      })

      if (router.currentRoute.value.query.redirect) {
        await router.replace(router.currentRoute.value.query.redirect)
        return true
      }

      if (!router.hasRoute(userInfo.value.authority.defaultRouter)) {
        toastError('不存在可以登陆的首页，请联系管理员进行配置')
      } else {
        await router.replace({ name: userInfo.value.authority.defaultRouter })
      }

      const isWindows = /windows/i.test(navigator.userAgent)
      window.localStorage.setItem('osType', isWindows ? 'WIN' : 'MAC')

      return true
    } catch (error) {
      console.error('LoginIn error:', error)
      return false
    } finally {
      hideGlobalLoading()
    }
  }

  const LoginOut = async () => {
    const res = await jsonInBlacklist()

    if (res.code !== 0) {
      return
    }

    await ClearStorage()

    router.push({ name: 'Login', replace: true })
    window.location.reload()
  }

  const ClearStorage = async () => {
    token.value = ''
    xToken.remove('x-token', { path: '/' })
    sessionStorage.clear()
    localStorage.removeItem('originSetting')
    localStorage.removeItem('token')
  }

  return {
    userInfo,
    token: currentToken,
    ResetUserInfo,
    GetUserInfo,
    LoginIn,
    LoginOut,
    setToken,
    ClearStorage
  }
})
