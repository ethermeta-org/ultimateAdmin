<template>
  <div class="uc-page">
    <IxContentHeader
      header-title="API 管理"
      header-subtitle="管理系统 API 路由注册、增量同步与 Casbin 角色权限分配"
    >
      <div class="flex flex-wrap items-center gap-2">
        <IxButton variant="secondary" icon="refresh" @click="onFresh">刷新缓存</IxButton>
        <IxButton variant="secondary" icon="hierarchy" @click="onSync">同步 API</IxButton>
        <IxButton variant="primary" icon="add-circle" @click="openDialog('addApi')">新增</IxButton>
      </div>
    </IxContentHeader>

    <form novalidate class="uc-search-box" @submit.prevent="onSubmit">
      <IxInput v-model="searchInfo.path" class="w-48" label="路径" placeholder="路径" />
      <IxInput v-model="searchInfo.description" class="w-48" label="描述" placeholder="描述" />
      <div class="uc-field">
        <label class="uc-field-label">API 分组</label>
        <select v-model="searchInfo.apiGroup" class="uc-select min-w-[140px]">
          <option value="">全部分组</option>
          <option v-for="item in apiGroupOptions" :key="item.value" :value="item.value">
            {{ item.label }}
          </option>
        </select>
      </div>
      <div class="uc-field">
        <label class="uc-field-label">请求方法</label>
        <select v-model="searchInfo.method" class="uc-select min-w-[140px]">
          <option value="">全部方法</option>
          <option v-for="item in methodOptions" :key="item.value" :value="item.value">
            {{ item.label }} ({{ item.value }})
          </option>
        </select>
      </div>
      <div class="flex items-center gap-2">
        <IxButton type="submit" variant="primary" icon="search">查询</IxButton>
        <IxButton variant="secondary" icon="refresh" @click="onReset">重置</IxButton>
      </div>
    </form>

    <div class="uc-table-box">
      <div class="uc-btn-list">
        <IxButton
          variant="danger-secondary"
          icon="trashcan"
          :disabled="!selectedKeys.length"
          @click="onDelete"
        >
          批量删除 ({{ selectedKeys.length }})
        </IxButton>
      </div>

      <IxDataTable
        :columns="columns"
        :rows="tableData"
        row-key="ID"
        selectable
        v-model:selected-keys="selectedKeys"
        :sort-prop="sortProp"
        :sort-order="sortOrder"
        :show-pagination="true"
        :page="page"
        :page-size="pageSize"
        :total="total"
        empty-text="暂无 API 记录"
        @sort-change="sortChange"
        @page-change="handlePageChange"
      >
        <template #cell-method="{ row }">
          <IxPill :variant="methodVariant(row.method)">
            {{ row.method }} / {{ methodFilter(row.method) }}
          </IxPill>
        </template>
        <template #cell-actions="{ row }">
          <div class="flex flex-wrap items-center gap-1">
            <IxButton variant="subtle-tertiary" icon="pen" @click="editApiFunc(row)">
              编辑
            </IxButton>
            <IxButton variant="subtle-tertiary" icon="user" @click="openAssignRoleDrawer(row)">
              分配角色
            </IxButton>
            <IxButton variant="danger-tertiary" icon="trashcan" @click="deleteApiFunc(row)">
              删除
            </IxButton>
          </div>
        </template>
      </IxDataTable>
    </div>

    <!-- 同步路由抽屉 -->
    <IxSideDrawer
      v-model="syncApiFlag"
      title="同步 API 路由"
      width="920px"
    >
      <div class="flex flex-col gap-5">
        <WarningBar title="同步 API，不输入路由分组将不会被自动同步，如果 API 不需要参与鉴权，可以按忽略按钮进行忽略。" />

        <div>
          <div class="text-sm font-semibold mb-2">
            新增路由
            <span class="text-xs font-normal text-[var(--si-sys-color-text-secondary)] ml-2">
              存在于当前路由中，但尚未录入 api 表
            </span>
          </div>
          <IxDataTable
            :columns="syncNewColumns"
            :rows="syncApiData.newApis || []"
            :loading="syncing"
            :row-key="(row) => `${row.method}:${row.path}`"
            empty-text="无待同步新增路由"
          >
            <template #cell-apiGroup="{ row }">
              <div class="flex items-center gap-1.5">
                <IxInput v-model="row.apiGroup" placeholder="分组名称" />
                <select
                  class="uc-select max-w-[110px]"
                  :value="row.apiGroup || ''"
                  @change="row.apiGroup = $event.target.value"
                >
                  <option value="">选择</option>
                  <option v-for="item in apiGroupOptions" :key="item.value" :value="item.value">
                    {{ item.label }}
                  </option>
                </select>
              </div>
            </template>
            <template #cell-description="{ row }">
              <IxInput v-model="row.description" placeholder="API 简介" />
            </template>
            <template #cell-method="{ row }">
              {{ row.method }} / {{ methodFilter(row.method) }}
            </template>
            <template #cell-actions="{ row }">
              <div class="flex items-center gap-1">
                <IxButton variant="subtle-tertiary" icon="plus" @click="addApiFunc(row)">
                  单条新增
                </IxButton>
                <IxButton variant="subtle-tertiary" @click="ignoreApiFunc(row, true)">
                  忽略
                </IxButton>
              </div>
            </template>
          </IxDataTable>
        </div>

        <div>
          <div class="text-sm font-semibold mb-2">
            已删除路由
            <span class="text-xs font-normal text-[var(--si-sys-color-text-secondary)] ml-2">
              确定同步后将从 api 表中移除
            </span>
          </div>
          <IxDataTable
            :columns="syncStaticColumns"
            :rows="syncApiData.deleteApis || []"
            :row-key="(row) => `${row.method}:${row.path}`"
            empty-text="无待删除路由"
          >
            <template #cell-method="{ row }">
              {{ row.method }} / {{ methodFilter(row.method) }}
            </template>
          </IxDataTable>
        </div>

        <div>
          <div class="text-sm font-semibold mb-2">忽略路由</div>
          <IxDataTable
            :columns="syncIgnoreColumns"
            :rows="syncApiData.ignoreApis || []"
            :row-key="(row) => `${row.method}:${row.path}`"
            empty-text="无忽略路由"
          >
            <template #cell-method="{ row }">
              {{ row.method }} / {{ methodFilter(row.method) }}
            </template>
            <template #cell-actions="{ row }">
              <IxButton variant="subtle-tertiary" @click="ignoreApiFunc(row, false)">
                取消忽略
              </IxButton>
            </template>
          </IxDataTable>
        </div>
      </div>

      <template #footer>
        <IxButton variant="secondary" @click="closeSyncDialog">取消</IxButton>
        <IxButton variant="primary" :loading="syncing" @click="enterSyncDialog">确定同步</IxButton>
      </template>
    </IxSideDrawer>

    <!-- 新增 / 编辑 API 抽屉 -->
    <IxSideDrawer
      v-model="dialogFormVisible"
      :title="dialogTitle"
      width="540px"
      @close="initForm"
    >
      <div class="flex flex-col gap-4">
        <WarningBar title="新增 API，需要在角色管理内配置权限才可使用" />

        <form novalidate class="flex flex-col gap-4" @submit.prevent="enterDialog">
          <IxInput
            v-model="form.path"
            label="路径"
            placeholder="例如 /api/user/getUserList"
            :class="{ 'ix-invalid': Boolean(formErrors.path) }"
            :invalid-text="formErrors.path"
            @valueChange="formErrors.path = ''"
          />

          <div class="uc-field">
            <label class="uc-field-label uc-required">请求方法</label>
            <select
              v-model="form.method"
              class="uc-select w-full"
              @change="formErrors.method = ''"
            >
              <option value="">请选择请求方法</option>
              <option v-for="item in methodOptions" :key="item.value" :value="item.value">
                {{ item.label }} ({{ item.value }})
              </option>
            </select>
            <div v-if="formErrors.method" class="text-xs text-[var(--si-sys-color-text-danger)]">
              {{ formErrors.method }}
            </div>
          </div>

          <div class="uc-field">
            <label class="uc-field-label uc-required">API 分组</label>
            <div class="flex items-center gap-2">
              <IxInput
                v-model="form.apiGroup"
                class="flex-1 min-w-0"
                placeholder="输入新分组或从右侧选择"
                :class="{ 'ix-invalid': Boolean(formErrors.apiGroup) }"
                :invalid-text="formErrors.apiGroup"
                @valueChange="formErrors.apiGroup = ''"
              />
              <select
                class="uc-select w-36"
                :value="form.apiGroup"
                @change="form.apiGroup = $event.target.value; formErrors.apiGroup = ''"
              >
                <option value="">已有分组...</option>
                <option v-for="item in apiGroupOptions" :key="item.value" :value="item.value">
                  {{ item.label }}
                </option>
              </select>
            </div>
          </div>

          <IxInput
            v-model="form.description"
            label="API 简介"
            placeholder="请输入 API 功能简介"
            :class="{ 'ix-invalid': Boolean(formErrors.description) }"
            :invalid-text="formErrors.description"
            @valueChange="formErrors.description = ''"
          />
        </form>
      </div>
      <template #footer>
        <IxButton variant="secondary" @click="closeDialog">取消</IxButton>
        <IxButton variant="primary" @click="enterDialog">确定</IxButton>
      </template>
    </IxSideDrawer>

    <!-- 分配给角色抽屉 -->
    <IxSideDrawer
      v-model="assignRoleDrawerVisible"
      :title="`分配角色 - ${assignApiRow.description || assignApiRow.path || ''}`"
      width="500px"
    >
      <div class="flex flex-col gap-3">
        <WarningBar title="注：保存时将全量覆盖该 API 的角色关联关系，并自动刷新 Casbin 缓存" />
        <div
          v-if="assignRoleLoading"
          class="flex items-center gap-2 py-4 justify-center text-xs text-[var(--si-sys-color-text-secondary)]"
          role="status"
          aria-live="polite"
        >
          <IxSpinner size="sm" />
          <span>正在加载角色权限...</span>
        </div>
        <IxCheckTree
          v-else
          v-model="selectedRoleIds"
          :nodes="authorityTreeData"
          id-key="authorityId"
          label-key="authorityName"
          :check-strictly="true"
          empty-text="暂无角色"
        />
      </div>
      <template #footer>
        <IxButton variant="secondary" @click="assignRoleDrawerVisible = false">取消</IxButton>
        <IxButton
          variant="primary"
          :disabled="assignRoleLoading || assignRoleSubmitting"
          :loading="assignRoleSubmitting"
          @click="confirmAssignRole"
        >
          确定
        </IxButton>
      </template>
    </IxSideDrawer>
  </div>
</template>

<script setup>
  import { reactive, ref } from 'vue'
  import {
    IxButton,
    IxContentHeader,
    IxInput,
    IxPill,
    IxSpinner
  } from '@siemens/ix-vue'
  import {
    createApi,
    deleteApi,
    deleteApisByIds,
    enterSyncApi,
    freshCasbin,
    getApiById,
    getApiGroups,
    getApiList,
    getApiRoles,
    ignoreApi,
    setApiRoles,
    syncApi,
    updateApi
  } from '@/api/api'
  import { getAuthorityList } from '@/api/authority'
  import WarningBar from '@/components/warningBar/warningBar.vue'
  import IxCheckTree from '@/components/ix/IxCheckTree.vue'
  import IxDataTable from '@/components/ix/IxDataTable.vue'
  import IxSideDrawer from '@/components/ix/IxSideDrawer.vue'
  import {
    confirmAction,
    toastError,
    toastSuccess
  } from '@/utils/ixFeedback'
  import { toSQLLine } from '@/utils/stringFun'

  defineOptions({
    name: 'Api'
  })

  const columns = [
    { key: 'ID', label: 'ID', width: '76px', sortable: true },
    { key: 'path', label: 'API 路径', minWidth: '170px', sortable: true },
    { key: 'apiGroup', label: 'API 分组', minWidth: '130px', sortable: true },
    { key: 'description', label: 'API 简介', minWidth: '160px', sortable: true },
    { key: 'method', label: '请求方法', minWidth: '140px', sortable: true },
    { key: 'actions', label: '操作', width: '240px' }
  ]

  const syncNewColumns = [
    { key: 'path', label: 'API 路径', minWidth: '160px' },
    { key: 'apiGroup', label: 'API 分组', minWidth: '210px' },
    { key: 'description', label: 'API 简介', minWidth: '160px' },
    { key: 'method', label: '请求', width: '110px' },
    { key: 'actions', label: '操作', width: '150px' }
  ]

  const syncStaticColumns = [
    { key: 'path', label: 'API 路径', minWidth: '160px' },
    { key: 'apiGroup', label: 'API 分组', minWidth: '130px' },
    { key: 'description', label: 'API 简介', minWidth: '160px' },
    { key: 'method', label: '请求', width: '110px' }
  ]

  const syncIgnoreColumns = [
    ...syncStaticColumns,
    { key: 'actions', label: '操作', width: '110px' }
  ]

  const methodOptions = [
    { value: 'POST', label: '创建', variant: 'success' },
    { value: 'GET', label: '查看', variant: 'information' },
    { value: 'PUT', label: '更新', variant: 'warning' },
    { value: 'DELETE', label: '删除', variant: 'danger' }
  ]

  const methodFilter = (value) =>
    methodOptions.find((item) => item.value === value)?.label || ''

  const methodVariant = (value) =>
    methodOptions.find((item) => item.value === value)?.variant || 'neutral'

  const page = ref(1)
  const total = ref(0)
  const pageSize = ref(10)
  const tableData = ref([])
  const selectedKeys = ref([])
  const sortProp = ref('')
  const sortOrder = ref('')
  const searchInfo = ref({
    path: '',
    description: '',
    apiGroup: '',
    method: ''
  })
  const apiGroupOptions = ref([])
  const apiGroupMap = ref({})

  const getGroup = async () => {
    const res = await getApiGroups()
    if (res.code === 0) {
      apiGroupOptions.value = (res.data.groups || []).map((item) => ({
        label: item,
        value: item
      }))
      apiGroupMap.value = res.data.apiGroupMap || {}
    }
  }

  const getTableData = async () => {
    const table = await getApiList({
      page: page.value,
      pageSize: pageSize.value,
      ...searchInfo.value
    })
    if (table.code === 0) {
      tableData.value = table.data.list || []
      total.value = table.data.total || 0
      page.value = table.data.page || 1
      pageSize.value = table.data.pageSize || 10
      selectedKeys.value = []
    }
  }

  getTableData()
  getGroup()

  const onReset = () => {
    sortProp.value = ''
    sortOrder.value = ''
    searchInfo.value = {
      path: '',
      description: '',
      apiGroup: '',
      method: ''
    }
    page.value = 1
    getTableData()
  }

  const onSubmit = () => {
    page.value = 1
    getTableData()
  }

  const handlePageChange = ({ page: nextPage, pageSize: nextSize }) => {
    page.value = nextPage
    pageSize.value = nextSize
    getTableData()
  }

  const sortChange = ({ prop, order }) => {
    sortProp.value = prop
    sortOrder.value = order
    if (prop) {
      const col = prop === 'ID' ? 'id' : prop
      searchInfo.value.orderKey = toSQLLine(col)
      searchInfo.value.desc = order === 'desc'
    } else {
      delete searchInfo.value.orderKey
      delete searchInfo.value.desc
    }
    getTableData()
  }

  const onDelete = async () => {
    if (!selectedKeys.value.length) return
    const ok = await confirmAction({
      title: '批量删除 API',
      message: `确定要删除选中的 ${selectedKeys.value.length} 条 API 记录吗？`
    })
    if (!ok) return
    const res = await deleteApisByIds({ ids: selectedKeys.value })
    if (res.code === 0) {
      toastSuccess(res.msg || '删除成功')
      if (tableData.value.length === selectedKeys.value.length && page.value > 1) {
        page.value--
      }
      await getTableData()
    }
  }

  const onFresh = async () => {
    const ok = await confirmAction({
      title: '刷新缓存',
      message: '确定要刷新 Casbin 权限缓存吗？',
      variant: 'information'
    })
    if (!ok) return
    const res = await freshCasbin()
    if (res.code === 0) {
      toastSuccess(res.msg || '刷新成功')
    }
  }

  // 同步 API
  const syncApiData = ref({
    newApis: [],
    deleteApis: [],
    ignoreApis: []
  })
  const syncApiFlag = ref(false)
  const syncing = ref(false)

  const onSync = async () => {
    const res = await syncApi()
    if (res.code === 0) {
      ;(res.data.newApis || []).forEach((item) => {
        item.apiGroup = apiGroupMap.value[item.path.split('/')[1]] || ''
      })
      syncApiData.value = res.data
      syncApiFlag.value = true
    }
  }

  const closeSyncDialog = () => {
    syncApiFlag.value = false
  }

  const ignoreApiFunc = async (row, flag) => {
    const res = await ignoreApi({ path: row.path, method: row.method, flag })
    if (res.code === 0) {
      toastSuccess(res.msg || '操作成功')
      if (flag) {
        syncApiData.value.newApis = syncApiData.value.newApis.filter(
          (item) => !(item.path === row.path && item.method === row.method)
        )
        syncApiData.value.ignoreApis.push(row)
        return
      }
      syncApiData.value.ignoreApis = syncApiData.value.ignoreApis.filter(
        (item) => !(item.path === row.path && item.method === row.method)
      )
      syncApiData.value.newApis.push(row)
    }
  }

  const addApiFunc = async (row) => {
    if (!row.apiGroup) {
      toastError('请先选择或填写 API 分组')
      return
    }
    if (!row.description) {
      toastError('请先填写 API 描述')
      return
    }
    const res = await createApi(row)
    if (res.code === 0) {
      toastSuccess('添加成功，请到角色管理页面分配权限')
      syncApiData.value.newApis = syncApiData.value.newApis.filter(
        (item) => !(item.path === row.path && item.method === row.method)
      )
      await getTableData()
      await getGroup()
    }
  }

  const enterSyncDialog = async () => {
    if (
      syncApiData.value.newApis.some(
        (item) => !item.apiGroup || !item.description
      )
    ) {
      toastError('存在 API 未分组或未填写描述')
      return
    }
    syncing.value = true
    try {
      const res = await enterSyncApi(syncApiData.value)
      if (res.code === 0) {
        toastSuccess(res.msg || '同步成功')
        syncApiFlag.value = false
        await getTableData()
        await getGroup()
      }
    } finally {
      syncing.value = false
    }
  }

  // 新增 / 编辑 API
  const form = ref({
    path: '',
    apiGroup: '',
    method: '',
    description: ''
  })
  const formErrors = reactive({
    path: '',
    apiGroup: '',
    method: '',
    description: ''
  })
  const dialogType = ref('')
  const dialogTitle = ref('新增 API')
  const dialogFormVisible = ref(false)

  const initForm = () => {
    Object.keys(formErrors).forEach((k) => {
      formErrors[k] = ''
    })
    form.value = {
      path: '',
      apiGroup: '',
      method: '',
      description: ''
    }
  }

  const openDialog = (key) => {
    dialogTitle.value = key === 'addApi' ? '新增 API' : '编辑 API'
    dialogType.value = key
    if (key === 'addApi') {
      initForm()
    }
    dialogFormVisible.value = true
  }

  const closeDialog = () => {
    dialogFormVisible.value = false
    initForm()
  }

  const editApiFunc = async (row) => {
    const res = await getApiById({ id: row.ID })
    if (res.code === 0 && res.data?.api) {
      Object.keys(formErrors).forEach((k) => {
        formErrors[k] = ''
      })
      form.value = { ...res.data.api }
      openDialog('edit')
    }
  }

  const validateForm = () => {
    formErrors.path = form.value.path?.trim() ? '' : '请输入 API 路径'
    formErrors.method = form.value.method ? '' : '请选择请求方式'
    formErrors.apiGroup = form.value.apiGroup?.trim() ? '' : '请输入分组名称'
    formErrors.description = form.value.description?.trim() ? '' : '请输入 API 简介'
    return !Object.values(formErrors).some(Boolean)
  }

  const enterDialog = async () => {
    if (!validateForm()) return
    if (dialogType.value === 'addApi') {
      const res = await createApi(form.value)
      if (res.code === 0) {
        toastSuccess('添加成功')
        await getTableData()
        await getGroup()
        closeDialog()
      }
    } else if (dialogType.value === 'edit') {
      const res = await updateApi(form.value)
      if (res.code === 0) {
        toastSuccess('编辑成功')
        await getTableData()
        closeDialog()
      }
    } else {
      toastError('未知操作')
    }
  }

  const deleteApiFunc = async (row) => {
    const ok = await confirmAction({
      title: '删除 API',
      message: '此操作将永久删除所有角色下该 API, 是否继续?'
    })
    if (!ok) return
    const res = await deleteApi(row)
    if (res.code === 0) {
      toastSuccess('删除成功!')
      if (tableData.value.length === 1 && page.value > 1) {
        page.value--
      }
      await getTableData()
      await getGroup()
    }
  }

  // 分配给角色 (preserving try/finally around loading state)
  const assignRoleDrawerVisible = ref(false)
  const assignApiRow = ref({})
  const authorityTreeData = ref([])
  const selectedRoleIds = ref([])
  const assignRoleLoading = ref(false)
  const assignRoleSubmitting = ref(false)

  const openAssignRoleDrawer = async (row) => {
    assignApiRow.value = row
    selectedRoleIds.value = []
    assignRoleDrawerVisible.value = true
    assignRoleLoading.value = true
    try {
      const [authRes, rolesRes] = await Promise.all([
        getAuthorityList(),
        getApiRoles(row.path, row.method)
      ])
      if (authRes.code === 0) {
        authorityTreeData.value = authRes.data || []
      }
      if (rolesRes.code === 0 && Array.isArray(rolesRes.data)) {
        selectedRoleIds.value = [...rolesRes.data]
      }
    } finally {
      assignRoleLoading.value = false
    }
  }

  const confirmAssignRole = async () => {
    assignRoleSubmitting.value = true
    try {
      const res = await setApiRoles({
        path: assignApiRow.value.path,
        method: assignApiRow.value.method,
        authorityIds: selectedRoleIds.value
      })
      if (res.code === 0) {
        toastSuccess('分配成功!')
        assignRoleDrawerVisible.value = false
      }
    } catch {
      toastError('分配失败，请重试')
    } finally {
      assignRoleSubmitting.value = false
    }
  }
</script>
