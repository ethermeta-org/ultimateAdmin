<template>
  <div class="uc-page">
    <IxContentHeader
      header-title="个人设置"
      header-subtitle="查看当前账户信息并更新登录凭据"
    />

    <div class="grid grid-cols-1 lg:grid-cols-2 gap-4">
      <IxCard class="w-full h-full">
        <IxCardContent>
          <div class="p-4 w-full flex flex-col gap-3">
            <div class="font-semibold text-base">基本信息</div>
            <IxKeyValueList :striped="true" class="w-full">
              <IxKeyValue label="用户名" label-position="left" :value="userStore.userInfo.userName || '-'" />
              <IxKeyValue label="昵称" label-position="left">
                <template #custom-value>
                  <div v-if="!editNick" class="flex items-center justify-between gap-2 w-full">
                    <span>{{ userStore.userInfo.nickName || '-' }}</span>
                    <IxButton variant="subtle-tertiary" icon="pen" @click="startEditNick">
                      修改
                    </IxButton>
                  </div>
                  <div v-else class="flex items-center gap-2 w-full">
                    <IxInput v-model="nickInput" class="flex-1 min-w-0" placeholder="请输入昵称" />
                    <IxButton variant="primary" :loading="savingNick" @click="saveNick">
                      保存
                    </IxButton>
                    <IxButton variant="secondary" @click="editNick = false">
                      取消
                    </IxButton>
                  </div>
                </template>
              </IxKeyValue>
              <IxKeyValue
                label="当前角色"
                label-position="left"
                :value="userStore.userInfo.authority?.authorityName || '-'"
              />
              <IxKeyValue
                label="手机号"
                label-position="left"
                :value="userStore.userInfo.phone || '未设置'"
              />
              <IxKeyValue
                label="邮箱"
                label-position="left"
                :value="userStore.userInfo.email || '未设置'"
              />
            </IxKeyValueList>
          </div>
        </IxCardContent>
      </IxCard>

      <IxCard class="w-full h-full">
        <IxCardContent>
          <div class="p-4 w-full flex flex-col gap-3">
            <div class="font-semibold text-base">修改密码</div>
            <form novalidate class="flex flex-col gap-4 w-full max-w-md" @submit.prevent="submitPassword">
              <IxInput
                v-model="pwdForm.password"
                type="password"
                label="原密码"
                placeholder="请输入原密码"
                :class="{ 'ix-invalid': Boolean(pwdErrors.password) }"
                :invalid-text="pwdErrors.password"
                @valueChange="pwdErrors.password = ''"
              />
              <IxInput
                v-model="pwdForm.newPassword"
                type="password"
                label="新密码"
                placeholder="至少 6 位字符"
                :class="{ 'ix-invalid': Boolean(pwdErrors.newPassword) }"
                :invalid-text="pwdErrors.newPassword"
                @valueChange="pwdErrors.newPassword = ''"
              />
              <IxInput
                v-model="pwdForm.confirmPassword"
                type="password"
                label="确认新密码"
                placeholder="再次输入新密码"
                :class="{ 'ix-invalid': Boolean(pwdErrors.confirmPassword) }"
                :invalid-text="pwdErrors.confirmPassword"
                @valueChange="pwdErrors.confirmPassword = ''"
              />
              <div>
                <IxButton type="submit" variant="primary" :loading="savingPwd">
                  确认修改
                </IxButton>
              </div>
            </form>
          </div>
        </IxCardContent>
      </IxCard>
    </div>
  </div>
</template>

<script setup>
  import { reactive, ref } from 'vue'
  import {
    IxButton,
    IxCard,
    IxCardContent,
    IxContentHeader,
    IxInput,
    IxKeyValue,
    IxKeyValueList
  } from '@siemens/ix-vue'
  import { changePassword, setSelfInfo } from '@/api/user'
  import { useUserStore } from '@/pinia/modules/user'
  import { toastError, toastSuccess } from '@/utils/ixFeedback'

  defineOptions({
    name: 'Person'
  })

  const userStore = useUserStore()
  const editNick = ref(false)
  const savingNick = ref(false)
  const savingPwd = ref(false)
  const nickInput = ref('')

  const pwdForm = reactive({
    password: '',
    newPassword: '',
    confirmPassword: ''
  })

  const pwdErrors = reactive({
    password: '',
    newPassword: '',
    confirmPassword: ''
  })

  const startEditNick = () => {
    nickInput.value = userStore.userInfo.nickName || ''
    editNick.value = true
  }

  const saveNick = async () => {
    const trimmed = nickInput.value.trim()
    if (!trimmed) {
      toastError('昵称不能为空')
      return
    }
    savingNick.value = true
    try {
      const res = await setSelfInfo({ nickName: trimmed })
      if (res.code === 0) {
        userStore.ResetUserInfo({ nickName: trimmed })
        toastSuccess('保存成功')
        editNick.value = false
      }
    } finally {
      savingNick.value = false
    }
  }

  const validatePassword = () => {
    pwdErrors.password = ''
    pwdErrors.newPassword = ''
    pwdErrors.confirmPassword = ''

    if (!pwdForm.password) {
      pwdErrors.password = '请输入原密码'
    } else if (pwdForm.password.length < 6) {
      pwdErrors.password = '原密码至少 6 位字符'
    }

    if (!pwdForm.newPassword) {
      pwdErrors.newPassword = '请输入新密码'
    } else if (pwdForm.newPassword.length < 6) {
      pwdErrors.newPassword = '新密码至少 6 位字符'
    }

    if (!pwdForm.confirmPassword) {
      pwdErrors.confirmPassword = '请确认新密码'
    } else if (pwdForm.confirmPassword !== pwdForm.newPassword) {
      pwdErrors.confirmPassword = '两次输入的密码不一致'
    }

    return !pwdErrors.password && !pwdErrors.newPassword && !pwdErrors.confirmPassword
  }

  const submitPassword = async () => {
    if (savingPwd.value || !validatePassword()) return
    savingPwd.value = true
    try {
      const res = await changePassword({
        password: pwdForm.password,
        newPassword: pwdForm.newPassword
      })
      if (res.code === 0) {
        toastSuccess('密码已修改，请重新登录')
        pwdForm.password = ''
        pwdForm.newPassword = ''
        pwdForm.confirmPassword = ''
        await userStore.LoginOut()
      }
    } finally {
      savingPwd.value = false
    }
  }
</script>
