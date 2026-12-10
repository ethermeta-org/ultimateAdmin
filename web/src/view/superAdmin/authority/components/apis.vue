<template>
  <div class="flex flex-col gap-3">
    <div class="flex flex-wrap items-center gap-2">
      <IxInput
        v-model="filterTextName"
        class="flex-1 min-w-[140px]"
        placeholder="筛选名字"
      />
      <IxInput
        v-model="filterTextPath"
        class="flex-1 min-w-[140px]"
        placeholder="筛选路径"
      />
      <IxButton variant="primary" @click="authApiEnter">保存 API</IxButton>
    </div>

    <IxCheckTree
      :nodes="apiTreeData"
      :model-value="checkedApiIds"
      id-key="onlyId"
      label-key="description"
      :filter-fn="apiFilterFn"
      :check-strictly="false"
      empty-text="暂无可分配 API"
      @update:modelValue="onCheckedChange"
    >
      <template #node-extra="{ node }">
        <span
          v-if="node.path"
          class="text-xs font-mono text-[var(--si-sys-color-text-secondary)] truncate max-w-[240px]"
          :title="`${node.method || ''} ${node.path}`"
        >
          {{ node.method }} {{ node.path }}
        </span>
      </template>
    </IxCheckTree>
  </div>
</template>

<script setup>
  import { computed, ref } from 'vue'
  import { IxButton, IxInput } from '@siemens/ix-vue'
  import { getAllApis } from '@/api/api'
  import { getPolicyPathByAuthorityId, UpdateCasbin } from '@/api/casbin'
  import IxCheckTree from '@/components/ix/IxCheckTree.vue'
  import { toastSuccess } from '@/utils/ixFeedback'
  import { collectCheckedLeafNodes } from '@/utils/treeSelection'

  defineOptions({
    name: 'Apis'
  })

  const props = defineProps({
    row: {
      default: () => ({}),
      type: Object
    }
  })

  const filterTextName = ref('')
  const filterTextPath = ref('')
  const apiTreeData = ref([])
  const checkedApiIds = ref([])
  const activeUserId = ref('')
  const needConfirm = ref(false)

  const buildApiTree = (apis) => {
    const groups = {}
    apis?.forEach((item) => {
      const enriched = {
        ...item,
        onlyId: `p:${item.path}m:${item.method}`
      }
      if (!groups[item.apiGroup]) {
        groups[item.apiGroup] = []
      }
      groups[item.apiGroup].push(enriched)
    })
    return Object.keys(groups).map((key) => ({
      onlyId: `group:${key}`,
      description: `${key}组`,
      children: groups[key]
    }))
  }

  const init = async () => {
    const [allRes, policyRes] = await Promise.all([
      getAllApis(),
      getPolicyPathByAuthorityId({ authorityId: props.row.authorityId })
    ])
    apiTreeData.value = buildApiTree(allRes.data?.apis || [])
    activeUserId.value = props.row.authorityId
    checkedApiIds.value = (policyRes.data?.paths || []).map(
      (item) => `p:${item.path}m:${item.method}`
    )
  }

  init()

  const apiFilterFn = computed(() => {
    const nameQ = filterTextName.value.trim().toLowerCase()
    const pathQ = filterTextPath.value.trim().toLowerCase()
    if (!nameQ && !pathQ) return null
    return (node) => {
      const nameOk =
        !nameQ || String(node.description || '').toLowerCase().includes(nameQ)
      const pathOk =
        !pathQ || String(node.path || '').toLowerCase().includes(pathQ)
      return nameOk && pathOk
    }
  })

  const onCheckedChange = (nextIds) => {
    checkedApiIds.value = nextIds
    needConfirm.value = true
  }

  const authApiEnter = async () => {
    const leaves = collectCheckedLeafNodes(
      apiTreeData.value,
      new Set(checkedApiIds.value),
      { idKey: 'onlyId' }
    )
    const casbinInfos = leaves
      .filter((item) => item.path && item.method)
      .map((item) => ({
        path: item.path,
        method: item.method
      }))
    try {
      const res = await UpdateCasbin({
        authorityId: activeUserId.value,
        casbinInfos
      })
      if (res.code === 0) {
        toastSuccess('api设置成功')
        needConfirm.value = false
        return true
      }
      return false
    } catch {
      return false
    }
  }

  const enterAndNext = () => authApiEnter()

  defineExpose({
    needConfirm,
    enterAndNext
  })
</script>
