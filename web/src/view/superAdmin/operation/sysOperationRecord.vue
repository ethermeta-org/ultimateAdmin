<template>
  <div class="uc-page">
    <IxContentHeader
      header-title="操作历史"
      header-subtitle="查看所有管理接口操作审计记录与请求/响应载荷"
    />

    <form novalidate class="uc-search-box" @submit.prevent="onSubmit">
      <IxInput v-model="searchInfo.method" class="w-40" label="请求方法" placeholder="GET / POST" />
      <IxInput v-model="searchInfo.path" class="w-56" label="请求路径" placeholder="搜索路径" />
      <IxInput v-model="searchInfo.status" class="w-36" label="状态码" placeholder="如 200" />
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
        empty-text="暂无操作日志"
        @page-change="handlePageChange"
      >
        <template #cell-operator="{ row }">
          <span>
            {{ row.user?.userName || '-' }}<template v-if="row.user?.nickName">({{ row.user.nickName }})</template>
          </span>
        </template>
        <template #cell-createdAt="{ row }">
          {{ formatDate(row.CreatedAt) }}
        </template>
        <template #cell-status="{ row }">
          <IxPill :variant="Number(row.status) >= 400 ? 'danger' : 'success'">
            {{ row.status }}
          </IxPill>
        </template>
        <template #cell-body="{ row }">
          <IxButton
            v-if="row.body"
            variant="subtle-tertiary"
            icon="eye"
            @click="openPayload('请求载荷 (Body)', row.body)"
          >
            查看
          </IxButton>
          <span v-else class="text-xs text-[var(--si-sys-color-text-secondary)]">无</span>
        </template>
        <template #cell-resp="{ row }">
          <IxButton
            v-if="row.resp"
            variant="subtle-tertiary"
            icon="eye"
            @click="openPayload('响应载荷 (Response)', row.resp)"
          >
            查看
          </IxButton>
          <span v-else class="text-xs text-[var(--si-sys-color-text-secondary)]">无</span>
        </template>
        <template #cell-actions="{ row }">
          <IxButton variant="danger-tertiary" icon="trashcan" @click="deleteSysOperationRecordFunc(row)">
            删除
          </IxButton>
        </template>
      </IxDataTable>
    </div>

    <Teleport to="body">
      <div
        v-if="payloadDialog.visible"
        class="uc-modal-backdrop"
        style="z-index: 1055"
        @click.self="payloadDialog.visible = false"
      >
        <div class="uc-modal-panel max-w-2xl" role="dialog" aria-modal="true" :aria-label="payloadDialog.title">
          <div class="uc-modal-header">
            <h3 class="m-0 text-base font-semibold">{{ payloadDialog.title }}</h3>
            <IxIconButton icon="close" variant="subtle-tertiary" size="24" aria-label="关闭" @click="payloadDialog.visible = false" />
          </div>
          <div class="uc-modal-body">
            <pre class="uc-code-block m-0">{{ payloadDialog.content }}</pre>
          </div>
          <div class="uc-modal-footer">
            <IxButton variant="primary" @click="payloadDialog.visible = false">关闭</IxButton>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup>
  import { onBeforeUnmount, reactive, ref, watch } from 'vue'
  import {
    IxButton,
    IxContentHeader,
    IxIconButton,
    IxInput,
    IxPill
  } from '@siemens/ix-vue'
  import {
    deleteSysOperationRecord,
    deleteSysOperationRecordByIds,
    getSysOperationRecordList
  } from '@/api/sysOperationRecord'
  import IxDataTable from '@/components/ix/IxDataTable.vue'
  import { formatDate } from '@/utils/format'
  import {
    confirmAction,
    pushEscapeHandler,
    toastSuccess,
    toastWarning
  } from '@/utils/ixFeedback'

  defineOptions({
    name: 'SysOperationRecord'
  })

  const columns = [
    { key: 'operator', label: '操作人', minWidth: '140px' },
    { key: 'createdAt', label: '日期', width: '170px' },
    { key: 'status', label: '状态码', width: '90px' },
    { key: 'ip', label: '请求 IP', width: '130px' },
    { key: 'method', label: '请求方法', width: '96px' },
    { key: 'path', label: '请求路径', minWidth: '200px' },
    { key: 'body', label: '请求', width: '90px' },
    { key: 'resp', label: '响应', width: '90px' },
    { key: 'actions', label: '操作', width: '90px' }
  ]

  const page = ref(1)
  const total = ref(0)
  const pageSize = ref(10)
  const tableData = ref([])
  const selectedKeys = ref([])
  const searchInfo = ref({
    method: '',
    path: '',
    status: ''
  })

  const payloadDialog = reactive({
    visible: false,
    title: '',
    content: ''
  })
  let disposePayloadEscape = null

  watch(
    () => payloadDialog.visible,
    (open) => {
      disposePayloadEscape?.()
      disposePayloadEscape = open
        ? pushEscapeHandler(() => (payloadDialog.visible = false))
        : null
    }
  )

  onBeforeUnmount(() => {
    disposePayloadEscape?.()
    disposePayloadEscape = null
  })

  const getTableData = async () => {
    const query = { ...searchInfo.value }
    const trimmedStatus = String(query.status ?? '').trim()
    if (!trimmedStatus) {
      delete query.status
    } else if (!/^-?\d+$/.test(trimmedStatus)) {
      toastWarning('请求状态码需为整数')
      return
    } else {
      query.status = trimmedStatus
    }
    const table = await getSysOperationRecordList({
      page: page.value,
      pageSize: pageSize.value,
      ...query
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

  const onReset = () => {
    searchInfo.value = { method: '', path: '', status: '' }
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

  const onDelete = async () => {
    if (!selectedKeys.value.length) return
    const ok = await confirmAction({
      title: '批量删除日志',
      message: `确定要删除选中的 ${selectedKeys.value.length} 条操作日志吗？`
    })
    if (!ok) return
    const res = await deleteSysOperationRecordByIds({ ids: selectedKeys.value })
    if (res.code === 0) {
      toastSuccess('删除成功')
      if (tableData.value.length === selectedKeys.value.length && page.value > 1) {
        page.value--
      }
      await getTableData()
    }
  }

  const deleteSysOperationRecordFunc = async (row) => {
    const ok = await confirmAction({
      title: '删除日志',
      message: '确定要删除该条操作日志吗？'
    })
    if (!ok) return
    const res = await deleteSysOperationRecord({ ID: row.ID })
    if (res.code === 0) {
      toastSuccess('删除成功')
      if (tableData.value.length === 1 && page.value > 1) {
        page.value--
      }
      await getTableData()
    }
  }

  const formatPayload = (raw) => {
    try {
      const parsed = typeof raw === 'string' ? JSON.parse(raw) : raw
      return JSON.stringify(parsed, null, 2)
    } catch {
      return String(raw || '')
    }
  }

  const openPayload = (title, raw) => {
    payloadDialog.title = title
    payloadDialog.content = formatPayload(raw)
    payloadDialog.visible = true
  }
</script>
