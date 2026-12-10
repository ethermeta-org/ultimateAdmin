<template>
  <div class="uc-page">
    <IxContentHeader
      header-title="角色管理"
      header-subtitle="配置角色层级、菜单权限、Casbin API、资源权限与用户绑定"
    >
      <IxButton variant="primary" icon="add-circle" @click="addAuthority(0)">
        新增角色
      </IxButton>
    </IxContentHeader>

    <WarningBar title="注：点击左侧栏头像下拉菜单可切换当前登录角色" />

    <div class="uc-table-box">
      <IxDataTable
        :columns="columns"
        :rows="tableData"
        row-key="authorityId"
        tree-children-key="children"
        :default-expand-all="true"
        empty-text="暂无角色"
      >
        <template #cell-actions="{ row }">
          <div class="flex flex-wrap items-center gap-1">
            <IxButton variant="subtle-tertiary" icon="cogwheel" @click="openDrawer(row)">
              设置权限
            </IxButton>
            <IxButton variant="subtle-tertiary" icon="user" @click="openAssignDrawer(row)">
              分配给用户
            </IxButton>
            <IxButton variant="subtle-tertiary" icon="add-circle" @click="addAuthority(row.authorityId)">
              新增子角色
            </IxButton>
            <IxButton variant="subtle-tertiary" icon="copy" @click="copyAuthorityFunc(row)">
              拷贝
            </IxButton>
            <IxButton variant="subtle-tertiary" icon="pen" @click="editAuthority(row)">
              编辑
            </IxButton>
            <IxButton variant="danger-tertiary" icon="trashcan" @click="deleteAuth(row)">
              删除
            </IxButton>
          </div>
        </template>
      </IxDataTable>
    </div>

    <!-- 新增 / 编辑 / 拷贝角色抽屉 -->
    <IxSideDrawer
      v-model="authorityFormVisible"
      :title="authorityTitleForm"
      width="500px"
      @close="initForm"
    >
      <form novalidate class="flex flex-col gap-4" @submit.prevent="submitAuthorityForm">
        <div class="uc-field">
          <label class="uc-field-label uc-required">父级角色</label>
          <select
            class="uc-select w-full"
            aria-label="父级角色"
            :disabled="dialogType === 'add'"
            :value="form.parentId"
            @change="form.parentId = Number($event.target.value)"
          >
            <option
              v-for="opt in flatParentOptions"
              :key="opt.authorityId"
              :value="opt.authorityId"
              :disabled="opt.disabled"
            >
              {{ `${'　'.repeat(opt.depth)}${opt.authorityName}` }}
            </option>
          </select>
        </div>

        <IxInput
          v-model="form.authorityId"
          label="角色 ID"
          placeholder="请输入正整数角色 ID"
          :disabled="dialogType === 'edit'"
          :max-length="15"
          :class="{ 'ix-invalid': Boolean(formErrors.authorityId) }"
          :invalid-text="formErrors.authorityId"
          @valueChange="formErrors.authorityId = ''"
        />

        <IxInput
          v-model="form.authorityName"
          label="角色名称"
          placeholder="请输入角色名称"
          :class="{ 'ix-invalid': Boolean(formErrors.authorityName) }"
          :invalid-text="formErrors.authorityName"
          @valueChange="formErrors.authorityName = ''"
        />
      </form>
      <template #footer>
        <IxButton variant="secondary" @click="closeAuthorityForm">取消</IxButton>
        <IxButton variant="primary" @click="submitAuthorityForm">确定</IxButton>
      </template>
    </IxSideDrawer>

    <!-- 角色权限配置抽屉 -->
    <IxSideDrawer
      v-if="drawer"
      v-model="drawer"
      :title="`角色配置 - ${activeRow.authorityName || ''}`"
    >
      <IxTabs :activeTabKey="activeTab" @tabChange="onTabChange">
        <IxTabItem tabKey="menus" label="角色菜单" :selected="activeTab === 'menus'" />
        <IxTabItem tabKey="apis" label="角色 API" :selected="activeTab === 'apis'" />
        <IxTabItem tabKey="datas" label="资源权限" :selected="activeTab === 'datas'" />
      </IxTabs>

      <div v-show="activeTab === 'menus'" class="pt-3">
        <Menus ref="menus" :row="activeRow" @changeRow="changeRow" />
      </div>
      <div v-show="activeTab === 'apis'" class="pt-3">
        <Apis ref="apis" :row="activeRow" @changeRow="changeRow" />
      </div>
      <div v-show="activeTab === 'datas'" class="pt-3">
        <Datas ref="datas" :authority="tableData" :row="activeRow" @changeRow="changeRow" />
      </div>
    </IxSideDrawer>

    <!-- 分配给用户抽屉 -->
    <IxSideDrawer
      v-model="assignDrawerVisible"
      :title="`分配用户 - ${assignRow.authorityName || ''}`"
    >
      <div class="flex flex-col gap-3">
        <WarningBar title="注：保存时将全量覆盖该角色的用户关联关系；若用户仅剩此一个角色，移除后其主角色保持不变" />

        <form novalidate class="uc-search-box" @submit.prevent="searchUserData">
          <IxInput v-model="userSearchInfo.username" class="w-40" label="用户名" placeholder="请输入用户名" />
          <IxInput v-model="userSearchInfo.nickName" class="w-40" label="昵称" placeholder="请输入昵称" />
          <div class="flex items-center gap-2">
            <IxButton type="submit" variant="primary" icon="search">查询</IxButton>
            <IxButton variant="secondary" icon="refresh" @click="resetUserSearch">重置</IxButton>
          </div>
        </form>

        <IxDataTable
          :columns="userAssignColumns"
          :rows="userTableData"
          row-key="ID"
          :loading="assignLoading"
          selectable
          :selected-keys="currentPageSelectedUserIds"
          :sort-prop="userSortProp"
          :sort-order="userSortOrder"
          :show-pagination="true"
          :page="userSearchInfo.page"
          :page-size="userSearchInfo.pageSize"
          :page-sizes="[10, 20, 50]"
          :total="userTotal"
          empty-text="暂无用户"
          @update:selected-keys="syncPageUserSelection"
          @sort-change="sortChange"
          @page-change="handleUserPageChange"
        />
      </div>

      <template #footer>
        <IxButton variant="secondary" @click="assignDrawerVisible = false">取消</IxButton>
        <IxButton variant="primary" :loading="assignSubmitting" @click="confirmAssign">确定</IxButton>
      </template>
    </IxSideDrawer>
  </div>
</template>

<script setup>
  import { computed, reactive, ref } from 'vue'
  import {
    IxButton,
    IxContentHeader,
    IxInput,
    IxTabItem,
    IxTabs
  } from '@siemens/ix-vue'
  import {
    copyAuthority,
    createAuthority,
    deleteAuthority,
    getAuthorityList,
    getUsersByAuthorityId,
    setRoleUsers,
    updateAuthority
  } from '@/api/authority'
  import { getUserList } from '@/api/user'
  import Menus from '@/view/superAdmin/authority/components/menus.vue'
  import Apis from '@/view/superAdmin/authority/components/apis.vue'
  import Datas from '@/view/superAdmin/authority/components/datas.vue'
  import WarningBar from '@/components/warningBar/warningBar.vue'
  import IxDataTable from '@/components/ix/IxDataTable.vue'
  import IxSideDrawer from '@/components/ix/IxSideDrawer.vue'
  import {
    confirmAction,
    toastError,
    toastInfo,
    toastSuccess
  } from '@/utils/ixFeedback'
  import { toSQLLine } from '@/utils/stringFun'

  defineOptions({
    name: 'Authority'
  })

  const columns = [
    { key: 'authorityId', label: '角色 ID', width: '160px' },
    { key: 'authorityName', label: '角色名称', minWidth: '180px' },
    { key: 'actions', label: '操作', minWidth: '460px' }
  ]

  const userAssignColumns = [
    { key: 'ID', label: 'ID', width: '80px', sortable: true },
    { key: 'userName', label: '用户名', minWidth: '120px' },
    { key: 'nickName', label: '昵称', minWidth: '120px' }
  ]

  const tableData = ref([])
  const drawer = ref(false)
  const activeTab = ref('menus')
  const dialogType = ref('add')
  const activeRow = ref({})

  const authorityTitleForm = ref('新增角色')
  const authorityFormVisible = ref(false)
  const copyForm = ref({})
  const form = ref({
    authorityId: '',
    authorityName: '',
    parentId: 0
  })
  const formErrors = reactive({
    authorityId: '',
    authorityName: ''
  })

  const getTableData = async () => {
    const table = await getAuthorityList()
    if (table.code === 0) {
      tableData.value = table.data || []
    }
  }
  getTableData()

  const changeRow = (key, value) => {
    activeRow.value[key] = value
  }

  const menus = ref(null)
  const apis = ref(null)
  const datas = ref(null)

  const onTabChange = async (event) => {
    const nextTab = event?.detail
    if (!nextTab || nextTab === activeTab.value) return
    const refMap = { menus, apis, datas }
    const currentPane = refMap[activeTab.value]?.value
    if (currentPane?.needConfirm) {
      event.preventDefault?.()
      const ok = await currentPane.enterAndNext()
      if (!ok) return
    }
    activeTab.value = nextTab
  }

  const flatParentOptions = computed(() => {
    const list = [
      {
        authorityId: 0,
        authorityName: '根角色 (严格模式下为当前用户角色)',
        disabled: false,
        depth: 0
      }
    ]
    const currentId = Number(form.value.authorityId)
    const walk = (nodes, depth, parentDisabled) => {
      nodes?.forEach((item) => {
        const disabled = parentDisabled || item.authorityId === currentId
        list.push({
          authorityId: item.authorityId,
          authorityName: item.authorityName,
          disabled,
          depth
        })
        if (item.children?.length) {
          walk(item.children, depth + 1, disabled)
        }
      })
    }
    walk(tableData.value, 1, false)
    return list
  })

  const initForm = () => {
    formErrors.authorityId = ''
    formErrors.authorityName = ''
    form.value = {
      authorityId: '',
      authorityName: '',
      parentId: 0
    }
  }

  const closeAuthorityForm = () => {
    authorityFormVisible.value = false
    initForm()
  }

  const addAuthority = (parentId) => {
    initForm()
    authorityTitleForm.value = '新增角色'
    dialogType.value = 'add'
    form.value.parentId = Number(parentId) || 0
    authorityFormVisible.value = true
  }

  const editAuthority = (row) => {
    initForm()
    authorityTitleForm.value = '编辑角色'
    dialogType.value = 'edit'
    form.value = {
      authorityId: String(row.authorityId),
      authorityName: row.authorityName,
      parentId: Number(row.parentId) || 0
    }
    authorityFormVisible.value = true
  }

  const copyAuthorityFunc = (row) => {
    initForm()
    authorityTitleForm.value = '拷贝角色'
    dialogType.value = 'copy'
    form.value = {
      authorityId: String(row.authorityId),
      authorityName: row.authorityName,
      parentId: Number(row.parentId) || 0
    }
    copyForm.value = row
    authorityFormVisible.value = true
  }

  const openDrawer = (row) => {
    activeRow.value = row
    activeTab.value = 'menus'
    drawer.value = true
  }

  const deleteAuth = async (row) => {
    const ok = await confirmAction({
      title: '删除角色',
      message: '此操作将永久删除该角色, 是否继续?'
    })
    if (!ok) {
      toastInfo('已取消删除')
      return
    }
    const res = await deleteAuthority({ authorityId: row.authorityId })
    if (res.code === 0) {
      toastSuccess('删除成功!')
      await getTableData()
    }
  }

  const validateAuthorityForm = () => {
    formErrors.authorityId = ''
    formErrors.authorityName = ''
    if (!/^[0-9]*[1-9][0-9]*$/.test(String(form.value.authorityId || '').trim())) {
      formErrors.authorityId = '请输入正整数角色 ID'
    }
    if (!String(form.value.authorityName || '').trim()) {
      formErrors.authorityName = '请输入角色名称'
    }
    return !formErrors.authorityId && !formErrors.authorityName
  }

  const submitAuthorityForm = async () => {
    if (!validateAuthorityForm()) return
    const payload = {
      authorityId: Number(form.value.authorityId),
      authorityName: String(form.value.authorityName).trim(),
      parentId: Number(form.value.parentId) || 0
    }
    if (dialogType.value === 'add') {
      const res = await createAuthority(payload)
      if (res.code === 0) {
        toastSuccess('添加成功!')
        await getTableData()
        closeAuthorityForm()
      }
    } else if (dialogType.value === 'edit') {
      const res = await updateAuthority(payload)
      if (res.code === 0) {
        toastSuccess('编辑成功!')
        await getTableData()
        closeAuthorityForm()
      }
    } else {
      const res = await copyAuthority({
        authority: {
          authorityId: payload.authorityId,
          authorityName: payload.authorityName,
          parentId: payload.parentId,
          dataAuthorityId: copyForm.value.dataAuthorityId
        },
        oldAuthorityId: copyForm.value.authorityId
      })
      if (res.code === 0) {
        toastSuccess('复制成功！')
        await getTableData()
        closeAuthorityForm()
      }
    }
  }

  // 分配给用户
  const assignDrawerVisible = ref(false)
  const assignRow = ref({})
  const userTableData = ref([])
  const userTotal = ref(0)
  const userSortProp = ref('ID')
  const userSortOrder = ref('desc')
  const userSearchInfo = ref({
    page: 1,
    pageSize: 10,
    username: '',
    nickName: '',
    orderKey: 'id',
    desc: true
  })
  const assignLoading = ref(false)
  const assignSubmitting = ref(false)
  const selectedUserIds = ref(new Set())

  const currentPageSelectedUserIds = computed(() =>
    userTableData.value
      .filter((u) => selectedUserIds.value.has(u.ID))
      .map((u) => u.ID)
  )

  const syncPageUserSelection = (pageKeys) => {
    const next = new Set(selectedUserIds.value)
    userTableData.value.forEach((u) => next.delete(u.ID))
    pageKeys.forEach((id) => next.add(id))
    selectedUserIds.value = next
  }

  const getUserData = async () => {
    assignLoading.value = true
    try {
      const res = await getUserList(userSearchInfo.value)
      if (res.code === 0) {
        userTableData.value = res.data.list || []
        userTotal.value = res.data.total || 0
      }
    } finally {
      assignLoading.value = false
    }
  }

  let openAssignSeq = 0

  const openAssignDrawer = async (row) => {
    const seq = ++openAssignSeq
    assignRow.value = row
    userSortProp.value = 'ID'
    userSortOrder.value = 'desc'
    userSearchInfo.value = {
      page: 1,
      pageSize: 10,
      username: '',
      nickName: '',
      orderKey: 'id',
      desc: true
    }
    selectedUserIds.value = new Set()
    userTableData.value = []
    assignDrawerVisible.value = true
    assignLoading.value = true
    try {
      const [authUsersRes, userListRes] = await Promise.all([
        getUsersByAuthorityId(row.authorityId),
        getUserList(userSearchInfo.value)
      ])
      if (seq !== openAssignSeq) return
      if (authUsersRes.code === 0 && Array.isArray(authUsersRes.data)) {
        selectedUserIds.value = new Set(authUsersRes.data)
      }
      if (userListRes.code === 0) {
        userTableData.value = userListRes.data.list || []
        userTotal.value = userListRes.data.total || 0
      }
    } finally {
      if (seq === openAssignSeq) {
        assignLoading.value = false
      }
    }
  }

  const sortChange = ({ prop, order }) => {
    userSortProp.value = prop
    userSortOrder.value = order
    if (prop) {
      userSearchInfo.value.orderKey = prop === 'ID' ? 'id' : toSQLLine(prop)
      userSearchInfo.value.desc = order === 'desc'
    } else {
      userSearchInfo.value.orderKey = 'id'
      userSearchInfo.value.desc = true
    }
    getUserData()
  }

  const searchUserData = () => {
    userSearchInfo.value.page = 1
    getUserData()
  }

  const resetUserSearch = () => {
    userSortProp.value = 'ID'
    userSortOrder.value = 'desc'
    userSearchInfo.value = {
      page: 1,
      pageSize: 10,
      username: '',
      nickName: '',
      orderKey: 'id',
      desc: true
    }
    getUserData()
  }

  const handleUserPageChange = ({ page: nextPage, pageSize: nextSize }) => {
    userSearchInfo.value.page = nextPage
    userSearchInfo.value.pageSize = nextSize
    getUserData()
  }

  const confirmAssign = async () => {
    assignSubmitting.value = true
    try {
      const res = await setRoleUsers({
        authorityId: assignRow.value.authorityId,
        userIds: [...selectedUserIds.value]
      })
      if (res.code === 0) {
        toastSuccess('分配成功!')
        assignDrawerVisible.value = false
      }
    } catch {
      toastError('分配失败，请重试')
    } finally {
      assignSubmitting.value = false
    }
  }
</script>
