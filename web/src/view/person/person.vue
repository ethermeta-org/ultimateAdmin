<template>
  <div class="p-4">
    <el-row :gutter="16">
      <el-col :xs="24" :md="12">
        <el-card shadow="never" header="基本信息">
          <el-descriptions :column="1" border>
            <el-descriptions-item label="用户名">
              {{ userStore.userInfo.userName }}
            </el-descriptions-item>
            <el-descriptions-item label="昵称">
              <div v-if="!editNick" class="flex items-center justify-between">
                <span>{{ userStore.userInfo.nickName }}</span>
                <el-button link type="primary" @click="startEditNick">修改</el-button>
              </div>
              <div v-else class="flex items-center gap-2">
                <el-input v-model="nickInput" size="small" />
                <el-button size="small" type="primary" @click="saveNick">保存</el-button>
                <el-button size="small" @click="editNick = false">取消</el-button>
              </div>
            </el-descriptions-item>
            <el-descriptions-item label="当前角色">
              {{ userStore.userInfo.authority?.authorityName || '-' }}
            </el-descriptions-item>
            <el-descriptions-item label="手机号">
              {{ userStore.userInfo.phone || '未设置' }}
            </el-descriptions-item>
            <el-descriptions-item label="邮箱">
              {{ userStore.userInfo.email || '未设置' }}
            </el-descriptions-item>
          </el-descriptions>
        </el-card>
      </el-col>

      <el-col :xs="24" :md="12">
        <el-card shadow="never" header="修改密码">
          <el-form
            ref="pwdFormRef"
            :model="pwdForm"
            :rules="pwdRules"
            label-width="96px"
          >
            <el-form-item label="原密码" prop="password">
              <el-input v-model="pwdForm.password" type="password" show-password />
            </el-form-item>
            <el-form-item label="新密码" prop="newPassword">
              <el-input v-model="pwdForm.newPassword" type="password" show-password />
            </el-form-item>
            <el-form-item label="确认密码" prop="confirmPassword">
              <el-input v-model="pwdForm.confirmPassword" type="password" show-password />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" @click="submitPassword">确认修改</el-button>
            </el-form-item>
          </el-form>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup>
  import { reactive, ref } from 'vue'
  import { ElMessage } from 'element-plus'
  import { setSelfInfo, changePassword } from '@/api/user'
  import { useUserStore } from '@/pinia/modules/user'

  defineOptions({
    name: 'Person'
  })

  const userStore = useUserStore()
  const editNick = ref(false)
  const nickInput = ref('')
  const pwdFormRef = ref(null)
  const pwdForm = reactive({
    password: '',
    newPassword: '',
    confirmPassword: ''
  })

  const pwdRules = {
    password: [
      { required: true, message: '请输入原密码', trigger: 'blur' },
      { min: 6, message: '至少 6 位字符', trigger: 'blur' }
    ],
    newPassword: [
      { required: true, message: '请输入新密码', trigger: 'blur' },
      { min: 6, message: '至少 6 位字符', trigger: 'blur' }
    ],
    confirmPassword: [
      { required: true, message: '请确认新密码', trigger: 'blur' },
      {
        validator: (_, value, cb) => {
          if (value !== pwdForm.newPassword) {
            cb(new Error('两次输入的密码不一致'))
          } else {
            cb()
          }
        },
        trigger: 'blur'
      }
    ]
  }

  const startEditNick = () => {
    nickInput.value = userStore.userInfo.nickName || ''
    editNick.value = true
  }

  const saveNick = async () => {
    const res = await setSelfInfo({ nickName: nickInput.value.trim() })
    if (res.code === 0) {
      userStore.ResetUserInfo({ nickName: nickInput.value.trim() })
      ElMessage.success('保存成功')
      editNick.value = false
    }
  }

  const submitPassword = () => {
    pwdFormRef.value.validate(async (valid) => {
      if (!valid) return
      const res = await changePassword({
        password: pwdForm.password,
        newPassword: pwdForm.newPassword
      })
      if (res.code === 0) {
        ElMessage.success('密码已修改，请重新登录')
        pwdForm.password = ''
        pwdForm.newPassword = ''
        pwdForm.confirmPassword = ''
        await userStore.LoginOut()
      }
    })
  }
</script>
