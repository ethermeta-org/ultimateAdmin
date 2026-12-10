<template>
  <div class="flex flex-col gap-3">
    <div class="flex flex-wrap items-center gap-2">
      <IxInput
        v-model="filterText"
        class="flex-1 min-w-[180px]"
        placeholder="筛选菜单名称"
      />
      <IxButton variant="primary" @click="relation">保存菜单</IxButton>
    </div>

    <div class="flex items-center gap-2">
      <span class="text-xs font-semibold text-[var(--si-sys-color-text-secondary)] whitespace-nowrap">
        默认首页：
      </span>
      <select
        class="uc-select flex-1 min-w-0"
        aria-label="选择默认首页"
        :value="row.defaultRouter || ''"
        @change="handleDefaultRouterChange($event)"
      >
        <option value="" disabled>请选择默认首页</option>
        <option
          v-for="item in menuOptions"
          :key="item.value"
          :value="item.value"
        >
          {{ item.label }}
        </option>
      </select>
    </div>

    <IxCheckTree
      :nodes="menuTreeData"
      :model-value="checkedMenuIds"
      id-key="ID"
      label-key="title"
      :filter-text="filterText"
      :check-strictly="false"
      empty-text="暂无可分配菜单"
      @update:modelValue="onCheckedMenuIdsChange"
    >
      <template #node-extra="{ node }">
        <div class="flex items-center gap-1.5 shrink-0">
          <IxPill v-if="row.defaultRouter === node.name" variant="accent" icon="home">
            首页
          </IxPill>
          <IxButton
            v-if="node.menuBtn && node.menuBtn.length"
            variant="subtle-tertiary"
            @click.stop="openBtnModal(node)"
          >
            分配按钮
          </IxButton>
        </div>
      </template>
    </IxCheckTree>

    <Teleport to="body">
      <div
        v-if="btnVisible"
        class="uc-modal-backdrop"
        style="z-index: 1055"
        @click.self="btnVisible = false"
      >
        <div class="uc-modal-panel max-w-lg" role="dialog" aria-modal="true" aria-label="分配按钮">
          <div class="uc-modal-header">
            <h3 class="m-0 text-base font-semibold">分配按钮权限</h3>
            <IxIconButton icon="close" variant="subtle-tertiary" size="24" aria-label="关闭" @click="btnVisible = false" />
          </div>
          <div class="uc-modal-body">
            <IxDataTable
              :columns="btnColumns"
              :rows="btnData"
              row-key="ID"
              selectable
              v-model:selected-keys="selectedBtnIds"
              empty-text="该菜单暂无按钮"
            />
          </div>
          <div class="uc-modal-footer">
            <IxButton variant="secondary" @click="btnVisible = false">取消</IxButton>
            <IxButton variant="primary" @click="enterDialog">确定</IxButton>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup>
  import { computed, onBeforeUnmount, ref, watch } from 'vue'
  import {
    IxButton,
    IxIconButton,
    IxInput,
    IxPill
  } from '@siemens/ix-vue'
  import {
    addMenuAuthority,
    getBaseMenuTree,
    getMenuAuthority
  } from '@/api/menu'
  import { updateAuthority } from '@/api/authority'
  import { getAuthorityBtnApi, setAuthorityBtnApi } from '@/api/authorityBtn'
  import IxCheckTree from '@/components/ix/IxCheckTree.vue'
  import IxDataTable from '@/components/ix/IxDataTable.vue'
  import {
    pushEscapeHandler,
    toastSuccess,
    toastWarning
  } from '@/utils/ixFeedback'
  import {
    collectCheckedAndIndeterminateNodes,
    collectCheckedLeafNodes
  } from '@/utils/treeSelection'

  defineOptions({
    name: 'Menus'
  })

  const props = defineProps({
    row: {
      default: () => ({}),
      type: Object
    }
  })

  const emit = defineEmits(['changeRow'])

  const btnColumns = [
    { key: 'name', label: '按钮名称', width: '160px' },
    { key: 'desc', label: '按钮备注' }
  ]

  const filterText = ref('')
  const menuTreeData = ref([])
  const checkedMenuIds = ref([])
  const needConfirm = ref(false)

  const normalizeMenuTree = (items) =>
    (items || []).map((item) => ({
      ...item,
      ID: Number(item.ID),
      title: item?.meta?.title || item.name || String(item.ID),
      children: normalizeMenuTree(item.children)
    }))

  const isExternalRoute = (name) =>
    typeof name === 'string' &&
    (name.startsWith('http://') || name.startsWith('https://'))

  const findMenuByName = (menus, name) => {
    for (const item of menus || []) {
      if (item?.name === name) return item
      if (item?.children?.length) {
        const found = findMenuByName(item.children, name)
        if (found) return found
      }
    }
    return null
  }

  const checkedSet = computed(() => new Set(checkedMenuIds.value))

  const checkedLeafMenus = computed(() =>
    collectCheckedLeafNodes(menuTreeData.value, checkedSet.value, { idKey: 'ID' })
  )

  const menuOptions = computed(() => {
    const options = checkedLeafMenus.value
      .filter((item) => item?.name && !isExternalRoute(item.name))
      .map((item) => ({
        label: item?.meta?.title || item.name,
        value: item.name
      }))

    if (
      props.row.defaultRouter &&
      !options.some((o) => o.value === props.row.defaultRouter)
    ) {
      const found = findMenuByName(menuTreeData.value, props.row.defaultRouter)
      if (found && !isExternalRoute(found.name)) {
        options.push({
          label: found?.meta?.title || found.name,
          value: found.name
        })
      }
    }
    return options
  })

  const init = async () => {
    const [baseRes, authRes] = await Promise.all([
      getBaseMenuTree(),
      getMenuAuthority({ authorityId: props.row.authorityId })
    ])
    menuTreeData.value = normalizeMenuTree(baseRes.data?.menus)
    const assigned = authRes.data?.menus || []
    const leafIds = []
    assigned.forEach((item) => {
      if (!assigned.some((same) => same.parentId === item.menuId)) {
        leafIds.push(Number(item.menuId))
      }
    })
    checkedMenuIds.value = leafIds
  }

  init()

  const onCheckedMenuIdsChange = (nextIds) => {
    const defaultName = props.row.defaultRouter
    if (defaultName) {
      const defaultNode = findMenuByName(menuTreeData.value, defaultName)
      if (defaultNode && !nextIds.includes(Number(defaultNode.ID))) {
        toastWarning('当前角色默认首页不可取消勾选')
        return
      }
    }
    checkedMenuIds.value = nextIds
    needConfirm.value = true
  }

  const relation = async () => {
    const checkArr = collectCheckedAndIndeterminateNodes(
      menuTreeData.value,
      checkedSet.value,
      { idKey: 'ID', checkStrictly: false }
    )
    try {
      const res = await addMenuAuthority({
        menus: checkArr,
        authorityId: props.row.authorityId
      })
      if (res.code === 0) {
        toastSuccess('菜单设置成功!')
        needConfirm.value = false
        return true
      }
      return false
    } catch {
      return false
    }
  }

  const handleDefaultRouterChange = async (event) => {
    const target = event?.target
    const val = target?.value || ''
    const rollback = () => {
      if (target) {
        target.value = props.row.defaultRouter || ''
      }
    }
    if (!checkedLeafMenus.value.some((item) => item?.name === val)) {
      toastWarning('未勾选的菜单不可设置为默认首页，请先勾选后再选择')
      rollback()
      return
    }
    try {
      const res = await updateAuthority({
        authorityId: props.row.authorityId,
        AuthorityName: props.row.authorityName,
        parentId: props.row.parentId,
        defaultRouter: val
      })
      if (res.code === 0) {
        await relation()
        emit('changeRow', 'defaultRouter', res.data.authority.defaultRouter)
      } else {
        rollback()
      }
    } catch {
      rollback()
    }
  }

  const enterAndNext = () => relation()

  defineExpose({ enterAndNext, needConfirm })

  // 按钮权限
  const btnVisible = ref(false)
  const btnData = ref([])
  const selectedBtnIds = ref([])
  let menuID = ''
  let disposeBtnEscape = null

  watch(btnVisible, (open) => {
    disposeBtnEscape?.()
    disposeBtnEscape = open ? pushEscapeHandler(() => (btnVisible.value = false)) : null
  })

  onBeforeUnmount(() => {
    disposeBtnEscape?.()
    disposeBtnEscape = null
  })

  const openBtnModal = async (data) => {
    menuID = data.ID
    btnData.value = data.menuBtn || []
    selectedBtnIds.value = []
    btnVisible.value = true
    const res = await getAuthorityBtnApi({
      menuID,
      authorityId: props.row.authorityId
    })
    if (res.code === 0 && Array.isArray(res.data?.selected)) {
      selectedBtnIds.value = [...res.data.selected]
    }
  }

  const enterDialog = async () => {
    const res = await setAuthorityBtnApi({
      menuID,
      selected: selectedBtnIds.value,
      authorityId: props.row.authorityId
    })
    if (res.code === 0) {
      toastSuccess('设置成功')
      btnVisible.value = false
    }
  }
</script>
