<template>
  <div class="flex flex-col gap-4">
    <WarningBar title="此功能仅用于配置角色和角色间的数据权限关联" />

    <div class="flex flex-wrap items-center justify-between gap-2">
      <div class="flex flex-wrap items-center gap-2">
        <IxButton variant="secondary" @click="all">全选</IxButton>
        <IxButton variant="secondary" @click="self">本角色</IxButton>
        <IxButton variant="secondary" @click="selfAndChildren">本角色及子角色</IxButton>
      </div>
      <IxButton variant="primary" @click="authDataEnter">保存资源权限</IxButton>
    </div>

    <div class="uc-surface flex flex-wrap gap-4">
      <IxCheckbox
        v-for="item in authoritys"
        :key="item.authorityId"
        :checked="selectedIdSet.has(item.authorityId)"
        :label="item.authorityName"
        @checkedChange="(e) => toggleAuthority(item, Boolean(e.detail))"
      />
    </div>
  </div>
</template>

<script setup>
  import { computed, ref } from 'vue'
  import { IxButton, IxCheckbox } from '@siemens/ix-vue'
  import { setDataAuthority } from '@/api/authority'
  import WarningBar from '@/components/warningBar/warningBar.vue'
  import { toastSuccess } from '@/utils/ixFeedback'

  defineOptions({
    name: 'Datas'
  })

  const props = defineProps({
    row: {
      default: () => ({}),
      type: Object
    },
    authority: {
      default: () => [],
      type: Array
    }
  })

  const emit = defineEmits(['changeRow'])

  const authoritys = ref([])
  const dataAuthorityId = ref([])
  const needConfirm = ref(false)

  const flattenAuthorities = (list) => {
    list?.forEach((item) => {
      authoritys.value.push({
        authorityId: item.authorityId,
        authorityName: item.authorityName
      })
      if (item.children?.length) {
        flattenAuthorities(item.children)
      }
    })
  }

  const init = () => {
    flattenAuthorities(props.authority)
    const existingIds = new Set(
      (props.row.dataAuthorityId || []).map((i) => i.authorityId)
    )
    dataAuthorityId.value = authoritys.value.filter((a) =>
      existingIds.has(a.authorityId)
    )
  }

  init()

  const selectedIdSet = computed(
    () => new Set(dataAuthorityId.value.map((item) => item.authorityId))
  )

  const syncSelection = (nextList) => {
    dataAuthorityId.value = nextList
    needConfirm.value = true
  }

  const toggleAuthority = (item, checked) => {
    const next = dataAuthorityId.value.filter(
      (entry) => entry.authorityId !== item.authorityId
    )
    if (checked) {
      next.push(item)
    }
    syncSelection(next)
  }

  const all = () => {
    syncSelection([...authoritys.value])
  }

  const self = () => {
    syncSelection(
      authoritys.value.filter((item) => item.authorityId === props.row.authorityId)
    )
  }

  const collectChildrenIds = (node, out) => {
    out.push(node.authorityId)
    node.children?.forEach((child) => collectChildrenIds(child, out))
  }

  const selfAndChildren = () => {
    const ids = []
    collectChildrenIds(props.row, ids)
    syncSelection(
      authoritys.value.filter((item) => ids.includes(item.authorityId))
    )
  }

  const authDataEnter = async () => {
    try {
      const nextList = [...dataAuthorityId.value]
      const res = await setDataAuthority({
        ...props.row,
        dataAuthorityId: nextList
      })
      if (res.code === 0) {
        emit('changeRow', 'dataAuthorityId', nextList)
        toastSuccess('资源设置成功')
        needConfirm.value = false
        return true
      }
      return false
    } catch {
      return false
    }
  }

  const enterAndNext = () => authDataEnter()

  defineExpose({
    enterAndNext,
    needConfirm
  })
</script>
