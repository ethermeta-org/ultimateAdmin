<template>
  <div class="uc-page">
    <IxContentHeader
      header-title="登录日志"
      header-subtitle="查看历史登录结果、来源 IP 与客户端信息"
    />

    <form novalidate class="uc-search-box" @submit.prevent="onSubmit">
      <IxInput v-model="searchInfo.username" class="w-48" label="用户名" placeholder="搜索用户名" />
      <div class="uc-field">
        <label class="uc-field-label">状态</label>
        <select v-model="statusFilter" class="uc-select min-w-[120px]">
          <option value="">全部状态</option>
          <option value="true">成功</option>
          <option value="false">失败</option>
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
        :show-pagination="true"
        :page="page"
        :page-size="pageSize"
        :total="total"
        empty-text="暂无登录日志"
        @page-change="handlePageChange"
      >
        <template #cell-status="{ row }">
          <IxPill :variant="row.status ? 'success' : 'danger'">
            {{ row.status ? '成功' : '失败' }}
          </IxPill>
        </template>
        <template #cell-detail="{ row }">
          {{ row.status ? '登录成功' : row.errorMessage || '登录失败' }}
        </template>
        <template #cell-createdAt="{ row }">
          {{ formatDate(row.CreatedAt) }}
        </template>
        <template #cell-actions="{ row }">
          <IxButton variant="danger-tertiary" icon="trashcan" @click="deleteRow(row)">
            删除
          </IxButton>
        </template>
      </IxDataTable>
    </div>
  </div>
</template>

<script setup>
  import { ref } from 'vue'
  import {
    IxButton,
    IxContentHeader,
    IxInput,
    IxPill
  } from '@siemens/ix-vue'
  import {
    deleteLoginLog,
    deleteLoginLogByIds,
    getLoginLogList
  } from '@/api/sysLoginLog'
  import IxDataTable from '@/components/ix/IxDataTable.vue'
  import { formatDate } from '@/utils/format'
  import { confirmAction, toastSuccess } from '@/utils/ixFeedback'

  defineOptions({
    name: 'LoginLog'
  })

  const columns = [
    { key: 'ID', label: 'ID', width: '80px' },
    { key: 'username', label: '用户名', width: '130px' },
    { key: 'ip', label: '登录 IP', width: '130px' },
    { key: 'status', label: '状态', width: '90px' },
    { key: 'detail', label: '详情', minWidth: '160px' },
    { key: 'agent', label: '浏览器/设备', minWidth: '180px' },
    { key: 'createdAt', label: '登录时间', width: '170px' },
    { key: 'actions', label: '操作', width: '90px' }
  ]

  const page = ref(1)
  const total = ref(0)
  const pageSize = ref(10)
  const tableData = ref([])
  const selectedKeys = ref([])
  const searchInfo = ref({
    username: ''
  })
  const statusFilter = ref('')

  const getTableData = async () => {
    const query = {
      page: page.value,
      pageSize: pageSize.value,
      username: searchInfo.value.username || undefined
    }
    if (statusFilter.value === 'true') query.status = true
    else if (statusFilter.value === 'false') query.status = false

    const table = await getLoginLogList(query)
    if (table.code === 0) {
      tableData.value = table.data.list || []
      total.value = table.data.total || 0
      page.value = table.data.page || 1
      pageSize.value = table.data.pageSize || 10
      selectedKeys.value = []
    }
  }
  getTableData()

  const deleteRow = async (row) => {
    const ok = await confirmAction({
      title: '删除登录日志',
      message: '确定要删除该条登录日志吗？'
    })
    if (!ok) return
    const res = await deleteLoginLog({ ID: row.ID })
    if (res.code === 0) {
      toastSuccess('删除成功')
      if (tableData.value.length === 1 && page.value > 1) {
        page.value--
      }
      await getTableData()
    }
  }

  const onDelete = async () => {
    if (!selectedKeys.value.length) return
    const ok = await confirmAction({
      title: '批量删除登录日志',
      message: `确定要删除选中的 ${selectedKeys.value.length} 条登录日志吗？`
    })
    if (!ok) return
    const res = await deleteLoginLogByIds({ ids: selectedKeys.value })
    if (res.code === 0) {
      toastSuccess('删除成功')
      if (tableData.value.length === selectedKeys.value.length && page.value > 1) {
        page.value--
      }
      await getTableData()
    }
  }

  const onSubmit = () => {
    page.value = 1
    getTableData()
  }

  const onReset = () => {
    searchInfo.value.username = ''
    statusFilter.value = ''
    page.value = 1
    getTableData()
  }

  const handlePageChange = ({ page: nextPage, pageSize: nextSize }) => {
    page.value = nextPage
    pageSize.value = nextSize
    getTableData()
  }
</script>
