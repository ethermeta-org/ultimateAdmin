<template>
  <div
    id="userLayout"
    class="min-h-screen w-full flex flex-col justify-between bg-[var(--si-sys-color-background-0)] text-[var(--si-sys-color-text-primary)] px-4 py-6"
  >
    <div class="flex justify-end">
      <IxIconButton
        :icon="appStore.isDark ? 'sun' : 'moon'"
        variant="subtle-tertiary"
        :aria-label="appStore.isDark ? '切换到浅色模式' : '切换到深色模式'"
        @click="appStore.toggleTheme(!appStore.isDark)"
      />
    </div>

    <div class="w-full max-w-md mx-auto my-auto">
      <IxCard class="w-full">
        <IxCardContent>
          <div class="w-full p-6 flex flex-col gap-6">
            <div class="flex flex-col items-center text-center gap-2 w-full">
              <Logo :size="3.5" />
              <h1 class="m-0 text-xl font-bold tracking-tight">
                {{ $GIN_VUE_ADMIN.appName }}
              </h1>
              <p class="m-0 text-xs text-[var(--si-sys-color-text-secondary)]">
                Industrial Motion &amp; PLC Controller Operations Portal
              </p>
            </div>

            <form novalidate class="flex flex-col gap-4 w-full" @submit.prevent="submitForm">
              <IxInput
                v-model="loginFormData.username"
                name="username"
                label="用户名"
                placeholder="请输入用户名"
                :class="{ 'ix-invalid': Boolean(errors.username) }"
                :invalid-text="errors.username"
                @valueChange="errors.username = ''"
              >
                <IxIcon slot="start" name="user" size="16" />
              </IxInput>

              <IxInput
                v-model="loginFormData.password"
                name="password"
                type="password"
                label="密码"
                placeholder="请输入密码"
                :class="{ 'ix-invalid': Boolean(errors.password) }"
                :invalid-text="errors.password"
                @valueChange="errors.password = ''"
              >
                <IxIcon slot="start" name="lock" size="16" />
              </IxInput>

              <div v-if="loginFormData.openCaptcha" class="flex items-end gap-3 w-full">
                <IxInput
                  v-model="loginFormData.captcha"
                  name="captcha"
                  class="flex-1 min-w-0"
                  label="验证码"
                  placeholder="请输入验证码"
                  :class="{ 'ix-invalid': Boolean(errors.captcha) }"
                  :invalid-text="errors.captcha"
                  @valueChange="errors.captcha = ''"
                />
                <button
                  type="button"
                  class="h-9 w-28 shrink-0 rounded overflow-hidden border border-[var(--si-sys-color-border-3)] bg-[var(--si-sys-color-background-2)] p-0 cursor-pointer"
                  title="点击刷新验证码"
                  @click="loginVerify"
                >
                  <img
                    v-if="picPath"
                    class="w-full h-full object-cover"
                    :src="picPath"
                    alt="验证码"
                  />
                </button>
              </div>

              <IxButton
                type="submit"
                variant="primary"
                class="w-full mt-2"
                :loading="submitting"
              >
                登 录
              </IxButton>
            </form>
          </div>
        </IxCardContent>
      </IxCard>
    </div>

    <div class="pt-4">
      <BottomInfo />
    </div>
  </div>
</template>

<script setup>
  import { reactive, ref } from 'vue'
  import {
    IxButton,
    IxCard,
    IxCardContent,
    IxIcon,
    IxIconButton,
    IxInput
  } from '@siemens/ix-vue'
  import { captcha } from '@/api/user'
  import BottomInfo from '@/components/bottomInfo/bottomInfo.vue'
  import Logo from '@/components/logo/index.vue'
  import { useAppStore } from '@/pinia'
  import { useUserStore } from '@/pinia/modules/user'
  import { toastError } from '@/utils/ixFeedback'

  defineOptions({
    name: 'Login'
  })

  const appStore = useAppStore()
  const userStore = useUserStore()

  const captchaRequiredLength = ref(6)
  const picPath = ref('')
  const submitting = ref(false)

  const loginFormData = reactive({
    username: 'admin',
    password: '',
    captcha: '',
    captchaId: '',
    openCaptcha: false
  })

  const errors = reactive({
    username: '',
    password: '',
    captcha: ''
  })

  const loginVerify = async () => {
    try {
      const ele = await captcha()
      captchaRequiredLength.value = Number(ele.data?.captchaLength) || 0
      picPath.value = ele.data?.picPath || ''
      loginFormData.captchaId = ele.data?.captchaId || ''
      loginFormData.openCaptcha = Boolean(ele.data?.openCaptcha)
    } catch {
      picPath.value = ''
    }
  }
  loginVerify()

  const validateForm = () => {
    errors.username = ''
    errors.password = ''
    errors.captcha = ''

    const username = String(loginFormData.username || '').trim()
    if (!username || username.length < 4) {
      errors.username = '请输入至少 4 位用户名'
    }

    const password = String(loginFormData.password || '')
    if (!password || password.length < 6) {
      errors.password = '请输入至少 6 位密码'
    }

    if (loginFormData.openCaptcha) {
      const sanitized = String(loginFormData.captcha || '').replace(/\s+/g, '')
      loginFormData.captcha = sanitized
      if (!sanitized) {
        errors.captcha = '请输入验证码'
      } else if (!/^\d+$/.test(sanitized)) {
        errors.captcha = '验证码须为数字'
      } else if (sanitized.length < captchaRequiredLength.value) {
        errors.captcha = `请输入至少 ${captchaRequiredLength.value} 位数字验证码`
      }
    }

    return !errors.username && !errors.password && !errors.captcha
  }

  const submitForm = async () => {
    if (submitting.value) return
    if (!validateForm()) {
      toastError('请正确填写登录信息')
      return
    }
    submitting.value = true
    try {
      const flag = await userStore.LoginIn({
        ...loginFormData,
        username: String(loginFormData.username || '').trim()
      })
      if (!flag) {
        await loginVerify()
      }
    } finally {
      submitting.value = false
    }
  }
</script>
