<template>
  <div class="uc-page">
    <IxContentHeader
      header-title="用户管理"
      header-subtitle="管理系统账号、角色分配、启用状态与重置密码"
    >
      <IxButton variant="primary" icon="add-circle" @click="addUser">
        新增用户
      </IxButton>
    </IxContentHeader>

    <WarningBar title="注：点击左侧栏头像下拉菜单可切换当前登录角色" />

    <form novalidate class="uc-search-box" @submit.prevent="onSubmit">
      <IxInput
        v-model="searchInfo.username"
        class="w-44"
        label="用户名"
        placeholder="搜索用户名"
      />
      <IxInput
        v-model="searchInfo.nickname"
        class="w-44"
        label="昵称"
        placeholder="搜索昵称"
      />
      <IxInput
        v-model="searchInfo.phone"
        class="w-44"
        label="手机号"
        placeholder="搜索手机号"
      />
      <IxInput
        v-model="searchInfo.email"
        class="w-48"
        label="邮箱"
        placeholder="搜索邮箱"
      />
      <div class="flex items-center gap-2">
        <IxButton type="submit" variant="primary" icon="search">查询</IxButton>
        <IxButton variant="secondary" icon="refresh" @click="onReset">重置</IxButton>
      </div>
    </form>

    <div class="uc-table-box">
      <IxDataTable
        :columns="columns"
        :rows="tableData"
        row-key="ID"
        :sort-prop="sortProp"
        :sort-order="sortOrder"
        :show-pagination="true"
        :page="page"
        :page-size="pageSize"
        :total="total"
        empty-text="暂无用户数据"
        @sort-change="sortChange"
        @page-change="handlePageChange"
      >
        <template #cell-avatar="{ row }">
          <CustomPic :pic-src="row.headerImg" :name="row.nickName || row.userName" />
        </template>
        <template #cell-authorities="{ row }">
          <div class="flex flex-wrap items-center gap-1.5">
            <IxPill
              v-for="auth in row.authorities || []"
              :key="auth.authorityId"
              variant="accent"
              outline
            >
              {{ auth.authorityName }}
            </IxPill>
            <IxButton
              variant="subtle-tertiary"
              icon="roles"
              @click="openRoleDrawer(row)"
            >
              分配
            </IxButton>
          </div>
        </template>
        <template #cell-enable="{ row }">
          <IxToggle
            :checked="row.enable === 1"
            hide-text
            aria-label="启用状态"
            @checkedChange="(e) => switchEnable(row, e)"
          />
        </template>
        <template #cell-actions="{ row }">
          <div class="flex flex-wrap items-center gap-1">
            <IxButton variant="subtle-tertiary" icon="pen" @click="openEdit(row)">
              编辑
            </IxButton>
            <IxButton variant="subtle-tertiary" icon="key" @click="resetPasswordFunc(row)">
              重置密码
            </IxButton>
            <IxButton variant="danger-tertiary" icon="trashcan" @click="deleteUserFunc(row)">
              删除
            </IxButton>
          </div>
        </template>
      </IxDataTable>
    </div>

    <!-- 重置密码弹窗 -->
    <Teleport to="body">
      <div
        v-if="resetPwdDialog"
        class="uc-modal-backdrop"
        style="z-index: 1055"
        @click.self="closeResetPwdDialog"
      >
        <div class="uc-modal-panel max-w-md" role="dialog" aria-modal="true" aria-label="重置密码">
          <div class="uc-modal-header">
            <h3 class="m-0 text-base font-semibold">重置密码</h3>
            <IxIconButton icon="close" variant="subtle-tertiary" size="24" aria-label="关闭" @click="closeResetPwdDialog" />
          </div>
          <div class="uc-modal-body flex flex-col gap-4">
            <IxInput :value="resetPwdInfo.userName" label="用户账号" disabled />
            <IxInput :value="resetPwdInfo.nickName" label="用户昵称" disabled />
            <div class="flex items-end gap-2">
              <IxInput
                v-model="resetPwdInfo.password"
                class="flex-1 min-w-0"
                type="password"
                label="新密码"
                placeholder="请输入或生成新密码"
              />
              <IxButton variant="secondary" @click="generateRandomPassword">
                生成随机密码
              </IxButton>
            </div>
          </div>
          <div class="uc-modal-footer">
            <IxButton variant="secondary" @click="closeResetPwdDialog">取消</IxButton>
            <IxButton variant="primary" @click="confirmResetPassword">确定</IxButton>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 分配角色抽屉 -->
    <IxSideDrawer
      v-model="roleDrawerVisible"
      :title="`分配用户角色 - ${roleTargetRow.userName || ''}`"
      width="480px"
    >
      <IxCheckTree
        v-model="selectedRoleIds"
        :nodes="authOptions"
        id-key="authorityId"
        label-key="authorityName"
        :check-strictly="true"
        empty-text="暂无可用角色"
      />
      <template #footer>
        <IxButton variant="secondary" @click="roleDrawerVisible = false">取消</IxButton>
        <IxButton variant="primary" :loading="roleSubmitting" @click="confirmUserRoles">确定</IxButton>
      </template>
    </IxSideDrawer>

    <!-- 新增/编辑用户抽屉 -->
    <IxSideDrawer
      v-model="addUserDialog"
      :title="dialogFlag === 'add' ? '新增用户' : '编辑用户'"
      @close="resetUserFormState"
    >
      <form novalidate class="flex flex-col gap-4" @submit.prevent="enterAddUserDialog">
        <IxInput
          v-if="dialogFlag === 'add'"
          v-model="userInfo.userName"
          label="用户名"
          placeholder="最低 5 位字符"
          :class="{ 'ix-invalid': Boolean(formErrors.userName) }"
          :invalid-text="formErrors.userName"
          @valueChange="formErrors.userName = ''"
        />
        <IxInput
          v-if="dialogFlag === 'add'"
          v-model="userInfo.password"
          type="password"
          label="密码"
          placeholder="最低 6 位字符"
          :class="{ 'ix-invalid': Boolean(formErrors.password) }"
          :invalid-text="formErrors.password"
          @valueChange="formErrors.password = ''"
        />
        <IxInput
          v-model="userInfo.nickName"
          label="昵称"
          placeholder="请输入用户昵称"
          :class="{ 'ix-invalid': Boolean(formErrors.nickName) }"
          :invalid-text="formErrors.nickName"
          @valueChange="formErrors.nickName = ''"
        />
        <IxInput
          v-model="userInfo.phone"
          label="手机号"
          placeholder="可选"
          :class="{ 'ix-invalid': Boolean(formErrors.phone) }"
          :invalid-text="formErrors.phone"
          @valueChange="formErrors.phone = ''"
        />
        <IxInput
          v-model="userInfo.email"
          label="邮箱"
          placeholder="可选"
          :class="{ 'ix-invalid': Boolean(formErrors.email) }"
          :invalid-text="formErrors.email"
          @valueChange="formErrors.email = ''"
        />
        <div class="uc-field">
          <label class="uc-field-label uc-required">用户角色</label>
          <IxCheckTree
            v-model="userInfo.authorityIds"
            :nodes="authOptions"
            id-key="authorityId"
            label-key="authorityName"
            :check-strictly="true"
            empty-text="暂无角色"
          />
          <div v-if="formErrors.authorityIds" class="text-xs text-[var(--si-sys-color-text-danger)]">
            {{ formErrors.authorityIds }}
          </div>
        </div>
        <div class="flex items-center gap-3">
          <span class="uc-field-label">启用状态</span>
          <IxToggle
            :checked="userInfo.enable === 1"
            text-on="启用"
            text-off="禁用"
            @checkedChange="(e) => (userInfo.enable = e.detail ? 1 : 2)"
          />
        </div>
      </form>
      <template #footer>
        <IxButton variant="secondary" @click="closeAddUserDialog">取消</IxButton>
        <IxButton variant="primary" :loading="submittingUser" @click="enterAddUserDialog">确定</IxButton>
      </template>
    </IxSideDrawer>
  </div>
</template>

<script setup>
  import { nextTick, onBeforeUnmount, reactive, ref, watch } from 'vue'
  import {
    IxButton,
    IxContentHeader,
    IxIconButton,
    IxInput,
    IxPill,
    IxToggle
  } from '@siemens/ix-vue'
  import {
    deleteUser,
    getUserList,
    register,
    resetPassword,
    setUserAuthorities,
    setUserInfo
  } from '@/api/user'
  import { getAuthorityList } from '@/api/authority'
  import CustomPic from '@/components/customPic/index.vue'
  import WarningBar from '@/components/warningBar/warningBar.vue'
  import IxCheckTree from '@/components/ix/IxCheckTree.vue'
  import IxDataTable from '@/components/ix/IxDataTable.vue'
  import IxSideDrawer from '@/components/ix/IxSideDrawer.vue'
  import {
    confirmAction,
    pushEscapeHandler,
    toastSuccess,
    toastWarning
  } from '@/utils/ixFeedback'
  import { toSQLLine } from '@/utils/stringFun'

  defineOptions({
    name: 'User'
  })

  const columns = [
    { key: 'avatar', label: '头像', width: '76px' },
    { key: 'ID', label: 'ID', width: '72px', sortable: true },
    { key: 'userName', label: '用户名', minWidth: '120px' },
    { key: 'nickName', label: '昵称', minWidth: '120px' },
    { key: 'phone', label: '手机号', minWidth: '130px' },
    { key: 'email', label: '邮箱', minWidth: '160px' },
    { key: 'authorities', label: '用户角色', minWidth: '200px' },
    { key: 'enable', label: '启用', width: '84px' },
    { key: 'actions', label: '操作', width: '240px' }
  ]

  const searchInfo = ref({
    username: '',
    nickname: '',
    phone: '',
    email: ''
  })

  const page = ref(1)
  const total = ref(0)
  const pageSize = ref(10)
  const tableData = ref([])
  const sortProp = ref('ID')
  const sortOrder = ref('desc')
  const orderKey = ref('id')
  const desc = ref(true)
  const authOptions = ref([])

  const setAuthorityOptions = (authorityData, optionsData) => {
    authorityData?.forEach((item) => {
      const option = {
        authorityId: item.authorityId,
        authorityName: item.authorityName
      }
      if (item.children?.length) {
        option.children = []
        setAuthorityOptions(item.children, option.children)
      }
      optionsData.push(option)
    })
  }

  const getTableData = async () => {
    const table = await getUserList({
      page: page.value,
      pageSize: pageSize.value,
      orderKey: orderKey.value,
      desc: desc.value,
      ...searchInfo.value
    })
    if (table.code === 0) {
      tableData.value = (table.data.list || []).map((user) => ({
        ...user,
        authorityIds: (user.authorities || []).map((a) => a.authorityId)
      }))
      total.value = table.data.total || 0
      page.value = table.data.page || 1
      pageSize.value = table.data.pageSize || 10
    }
  }

  const initPage = async () => {
    getTableData()
    const res = await getAuthorityList()
    if (res.code === 0) {
      const opts = []
      setAuthorityOptions(res.data, opts)
      authOptions.value = opts
    }
  }
  initPage()

  const onSubmit = () => {
    page.value = 1
    getTableData()
  }

  const onReset = () => {
    searchInfo.value = {
      username: '',
      nickname: '',
      phone: '',
      email: ''
    }
    sortProp.value = 'ID'
    sortOrder.value = 'desc'
    orderKey.value = 'id'
    desc.value = true
    page.value = 1
    getTableData()
  }

  const sortChange = ({ prop, order }) => {
    sortProp.value = prop
    sortOrder.value = order
    if (prop) {
      orderKey.value = prop === 'ID' ? 'id' : toSQLLine(prop)
      desc.value = order === 'desc'
    } else {
      orderKey.value = 'id'
      desc.value = true
    }
    getTableData()
  }

  const handlePageChange = ({ page: nextPage, pageSize: nextSize }) => {
    page.value = nextPage
    pageSize.value = nextSize
    getTableData()
  }

  // 重置密码弹窗 + Web Crypto 随机密码 + HTTP 剪贴板降级
  const resetPwdDialog = ref(false)
  const resetPwdInfo = ref({
    ID: '',
    userName: '',
    nickName: '',
    password: ''
  })
  let disposePwdEscape = null

  const closeResetPwdDialog = () => {
    resetPwdInfo.value.password = ''
    resetPwdDialog.value = false
  }

  watch(resetPwdDialog, (open) => {
    disposePwdEscape?.()
    disposePwdEscape = open ? pushEscapeHandler(closeResetPwdDialog) : null
  })

  onBeforeUnmount(() => {
    disposePwdEscape?.()
    disposePwdEscape = null
  })

  const RANDOM_PASSWORD_LENGTH = 12
  const PASSWORD_CHARS =
    'ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789!@#$%^&*'

  const copyToClipboard = async (text) => {
    if (window.isSecureContext && navigator.clipboard?.writeText) {
      try {
        await navigator.clipboard.writeText(text)
        return true
      } catch {
        // Fallback for HTTP LAN access
      }
    }
    const ta = document.createElement('textarea')
    ta.value = text
    ta.setAttribute('readonly', '')
    ta.style.position = 'fixed'
    ta.style.opacity = '0'
    document.body.appendChild(ta)
    ta.select()
    let copied = false
    try {
      copied = document.execCommand('copy')
    } catch {
      copied = false
    } finally {
      document.body.removeChild(ta)
    }
    return copied
  }

  const generateRandomPassword = async () => {
    const n = PASSWORD_CHARS.length
    const maxValid = 256 - (256 % n)
    const buf = new Uint8Array(RANDOM_PASSWORD_LENGTH * 2)
    let password = ''
    while (password.length < RANDOM_PASSWORD_LENGTH) {
      window.crypto.getRandomValues(buf)
      for (
        let i = 0;
        i < buf.length && password.length < RANDOM_PASSWORD_LENGTH;
        i++
      ) {
        if (buf[i] < maxValid) {
          password += PASSWORD_CHARS.charAt(buf[i] % n)
        }
      }
    }
    resetPwdInfo.value.password = password
    const ok = await copyToClipboard(password)
    if (ok) {
      toastSuccess('密码已复制到剪贴板')
    } else {
      toastWarning('已生成随机密码，请手动复制')
    }
  }

  const resetPasswordFunc = (row) => {
    resetPwdInfo.value = {
      ID: row.ID,
      userName: row.userName,
      nickName: row.nickName,
      password: ''
    }
    resetPwdDialog.value = true
  }

  const confirmResetPassword = async () => {
    const pwd = String(resetPwdInfo.value.password || '')
    if (pwd.length < 6) {
      toastWarning('密码长度最低 6 位字符')
      return
    }
    const res = await resetPassword({
      ID: resetPwdInfo.value.ID,
      password: pwd
    })
    if (res.code === 0) {
      toastSuccess(res.msg || '密码重置成功')
      closeResetPwdDialog()
    }
  }

  // 分配角色抽屉
  const roleDrawerVisible = ref(false)
  const roleTargetRow = ref({})
  const selectedRoleIds = ref([])
  const roleSubmitting = ref(false)

  const openRoleDrawer = (row) => {
    roleTargetRow.value = row
    selectedRoleIds.value = [...(row.authorityIds || [])]
    roleDrawerVisible.value = true
  }

  const confirmUserRoles = async () => {
    if (!selectedRoleIds.value.length) {
      toastWarning('请至少选择一个角色')
      return
    }
    roleSubmitting.value = true
    try {
      const res = await setUserAuthorities({
        ID: roleTargetRow.value.ID,
        authorityIds: selectedRoleIds.value
      })
      if (res.code === 0) {
        toastSuccess('角色设置成功')
        roleDrawerVisible.value = false
        await getTableData()
      }
    } finally {
      roleSubmitting.value = false
    }
  }

  // 新增 / 编辑用户
  const emptyUser = () => ({
    userName: '',
    password: '',
    nickName: '',
    phone: '',
    email: '',
    headerImg: '',
    authorityId: '',
    authorityIds: [],
    enable: 1
  })

  const userInfo = ref(emptyUser())
  const formErrors = reactive({
    userName: '',
    password: '',
    nickName: '',
    phone: '',
    email: '',
    authorityIds: ''
  })
  const addUserDialog = ref(false)
  const dialogFlag = ref('add')
  const submittingUser = ref(false)

  const clearErrors = () => {
    Object.keys(formErrors).forEach((k) => {
      formErrors[k] = ''
    })
  }

  const resetUserFormState = () => {
    clearErrors()
    userInfo.value = emptyUser()
  }

  const closeAddUserDialog = () => {
    addUserDialog.value = false
    resetUserFormState()
  }

  const addUser = () => {
    dialogFlag.value = 'add'
    resetUserFormState()
    addUserDialog.value = true
  }

  const openEdit = (row) => {
    dialogFlag.value = 'edit'
    clearErrors()
    userInfo.value = {
      ...JSON.parse(JSON.stringify(row)),
      authorityIds: [...(row.authorityIds || [])]
    }
    addUserDialog.value = true
  }

  const validateUserForm = () => {
    clearErrors()
    const u = userInfo.value
    if (dialogFlag.value === 'add') {
      if (!u.userName || String(u.userName).trim().length < 5) {
        formErrors.userName = '用户名最低 5 位字符'
      }
      if (!u.password || String(u.password).length < 6) {
        formErrors.password = '密码最低 6 位字符'
      }
    }
    if (!u.nickName || !String(u.nickName).trim()) {
      formErrors.nickName = '请输入用户昵称'
    }
    if (u.phone && !/^1([38][0-9]|4[014-9]|[59][0-35-9]|6[2567]|7[0-8])\d{8}$/.test(u.phone)) {
      formErrors.phone = '请输入合法手机号'
    }
    if (u.email && !/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(u.email)) {
      formErrors.email = '请输入正确的邮箱'
    }
    if (!u.authorityIds?.length) {
      formErrors.authorityIds = '请至少选择一个用户角色'
    }
    return !Object.values(formErrors).some(Boolean)
  }

  const enterAddUserDialog = async () => {
    if (submittingUser.value || !validateUserForm()) return
    submittingUser.value = true
    try {
      const req = {
        ...userInfo.value,
        userName: String(userInfo.value.userName || '').trim(),
        nickName: String(userInfo.value.nickName || '').trim(),
        authorityId: userInfo.value.authorityIds[0]
      }
      if (dialogFlag.value === 'add') {
        const res = await register(req)
        if (res.code === 0) {
          toastSuccess('创建成功')
          await getTableData()
          closeAddUserDialog()
        }
      } else {
        const res = await setUserInfo(req)
        if (res.code === 0) {
          toastSuccess('编辑成功')
          await getTableData()
          closeAddUserDialog()
        }
      }
    } finally {
      submittingUser.value = false
    }
  }

  const deleteUserFunc = async (row) => {
    const ok = await confirmAction({
      title: '删除用户',
      message: `确定要删除用户 "${row.userName}" 吗？`
    })
    if (!ok) return
    const res = await deleteUser({ id: row.ID })
    if (res.code === 0) {
      toastSuccess('删除成功')
      if (tableData.value.length === 1 && page.value > 1) {
        page.value--
      }
      await getTableData()
    }
  }

  const switchEnable = async (row, event) => {
    const toggleEl = event?.target
    const targetEnable = Boolean(event?.detail) ? 1 : 2
    try {
      const res = await setUserInfo({
        ID: row.ID,
        nickName: row.nickName,
        headerImg: row.headerImg,
        phone: row.phone,
        email: row.email,
        enable: targetEnable
      })
      if (res.code === 0) {
        toastSuccess(`${targetEnable === 2 ? '禁用' : '启用'}成功`)
      }
      await getTableData()
    } finally {
      await nextTick()
      if (toggleEl) {
        const latest = tableData.value.find((u) => u.ID === row.ID) ?? row
        toggleEl.checked = latest.enable === 1
      }
    }
  }
</script>
