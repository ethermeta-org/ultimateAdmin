<template>
  <div ref="treeRootRef" class="uc-check-tree">
    <div v-if="flatRows.length === 0" class="py-6 text-center text-xs text-[var(--si-sys-color-text-secondary)]">
      {{ emptyText }}
    </div>
    <div
      v-for="entry in flatRows"
      v-else
      :key="entry.key"
      class="uc-check-tree-row"
      :style="{ paddingLeft: `${entry.depth * 18 + 6}px` }"
    >
      <button
        v-if="entry.hasChildren"
        type="button"
        class="uc-tree-toggle"
        :aria-label="entry.expanded ? '收起' : '展开'"
        @click.stop="toggleExpand(entry.key)"
      >
        <IxIcon
          :name="entry.expanded ? 'chevron-down-small' : 'chevron-right-small'"
          size="16"
        />
      </button>
      <span v-else class="inline-block w-5 shrink-0" />

      <IxCheckbox
        :checked="getState(entry.key, entry.row) === 'checked'"
        :indeterminate="getState(entry.key, entry.row) === 'indeterminate'"
        :disabled="disabled"
        :aria-label="String(entry.row?.[labelKey] || '')"
        @checkedChange="(e) => onToggleCheck(entry.key, entry.row, Boolean(e.detail))"
      />

      <div class="flex-1 min-w-0 flex items-center justify-between gap-2">
        <span
          class="truncate text-sm cursor-pointer"
          @click="entry.hasChildren ? toggleExpand(entry.key) : null"
        >
          {{ entry.row?.[labelKey] }}
        </span>
        <slot name="node-extra" :node="resolveOriginalNode(entry.key, entry.row)" />
      </div>
    </div>
  </div>
</template>

<script setup>
  import { computed, nextTick, ref, watch } from 'vue'
  import { IxCheckbox, IxIcon } from '@siemens/ix-vue'
  import {
    buildParentMap,
    collectParentIds,
    filterTree,
    flattenExpandableRows,
    getNodeCheckState,
    toggleTreeNode
  } from '@/utils/treeSelection'

  const props = defineProps({
    nodes: {
      type: Array,
      default: () => []
    },
    modelValue: {
      type: Array,
      default: () => []
    },
    idKey: {
      type: String,
      default: 'ID'
    },
    labelKey: {
      type: String,
      default: 'label'
    },
    childrenKey: {
      type: String,
      default: 'children'
    },
    filterText: {
      type: String,
      default: ''
    },
    filterFn: {
      type: Function,
      default: null
    },
    checkStrictly: {
      type: Boolean,
      default: false
    },
    defaultExpandAll: {
      type: Boolean,
      default: true
    },
    disabled: {
      type: Boolean,
      default: false
    },
    emptyText: {
      type: String,
      default: '暂无可选节点'
    }
  })

  const emit = defineEmits(['update:modelValue', 'change'])

  const treeRootRef = ref(null)
  const expandedKeys = ref(new Set())
  const collapsedKeys = ref(new Set())

  const isFiltering = computed(
    () => Boolean(props.filterText.trim()) || typeof props.filterFn === 'function'
  )

  const filteredNodes = computed(() => {
    if (typeof props.filterFn === 'function') {
      return filterTree(props.nodes, props.filterFn, props.childrenKey)
    }
    const query = props.filterText.trim().toLowerCase()
    if (!query) return props.nodes
    return filterTree(
      props.nodes,
      (node) => String(node?.[props.labelKey] || '').toLowerCase().includes(query),
      props.childrenKey
    )
  })

  watch(
    () => [props.nodes, props.filterText, props.filterFn],
    () => {
      const parentIds = collectParentIds(filteredNodes.value, props.idKey, props.childrenKey)
      if (isFiltering.value) {
        expandedKeys.value = new Set(parentIds)
        return
      }
      if (props.defaultExpandAll) {
        expandedKeys.value = new Set(
          parentIds.filter((id) => !collapsedKeys.value.has(id))
        )
      }
    },
    { immediate: true, deep: true }
  )

  const parentMap = computed(() =>
    buildParentMap(props.nodes, props.idKey, props.childrenKey)
  )

  const flatRows = computed(() =>
    flattenExpandableRows(filteredNodes.value, expandedKeys.value, {
      idKey: props.idKey,
      childrenKey: props.childrenKey
    })
  )

  const checkedSet = computed(() => new Set(props.modelValue))

  const resolveOriginalNode = (key, fallbackRow) =>
    parentMap.value.get(key)?.node || fallbackRow

  const getState = (key, fallbackRow) =>
    getNodeCheckState(resolveOriginalNode(key, fallbackRow), checkedSet.value, {
      idKey: props.idKey,
      childrenKey: props.childrenKey,
      checkStrictly: props.checkStrictly
    })

  const syncDomCheckboxes = async () => {
    await nextTick()
    const checkboxes = treeRootRef.value?.querySelectorAll('ix-checkbox')
    if (!checkboxes || checkboxes.length !== flatRows.value.length) return
    flatRows.value.forEach((entry, idx) => {
      const el = checkboxes[idx]
      if (!el) return
      const state = getState(entry.key, entry.row)
      const wantChecked = state === 'checked'
      const wantIndeterminate = state === 'indeterminate'
      if (el.checked !== wantChecked) el.checked = wantChecked
      if (el.indeterminate !== wantIndeterminate) el.indeterminate = wantIndeterminate
    })
  }

  watch(
    () => [props.modelValue, flatRows.value],
    () => {
      syncDomCheckboxes()
    },
    { deep: true }
  )

  const onToggleCheck = (key, fallbackRow, checked) => {
    const originalNode = resolveOriginalNode(key, fallbackRow)
    const nextIds = toggleTreeNode(props.modelValue, originalNode, checked, {
      idKey: props.idKey,
      childrenKey: props.childrenKey,
      checkStrictly: props.checkStrictly,
      parentMap: parentMap.value
    })
    emit('update:modelValue', nextIds)
    emit('change', nextIds)
    syncDomCheckboxes()
  }

  const toggleExpand = (key) => {
    const next = new Set(expandedKeys.value)
    if (next.has(key)) {
      next.delete(key)
      collapsedKeys.value.add(key)
    } else {
      next.add(key)
      collapsedKeys.value.delete(key)
    }
    expandedKeys.value = next
  }
</script>

<style scoped>
  .uc-check-tree {
    border: 1px solid var(--si-sys-color-border-4);
    border-radius: 4px;
    background-color: var(--si-sys-color-background-1);
    max-height: 60vh;
    overflow: auto;
    padding: 0.25rem 0;
  }

  .uc-check-tree-row {
    display: flex;
    align-items: center;
    gap: 0.375rem;
    min-height: 2rem;
    padding-right: 0.5rem;
  }

  .uc-check-tree-row:hover {
    background-color: var(--si-sys-color-background-hover);
  }

  .uc-tree-toggle {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 1.25rem;
    height: 1.25rem;
    padding: 0;
    border-radius: 2px;
    background: transparent;
    color: var(--si-sys-color-text-secondary);
    cursor: pointer;
    flex-shrink: 0;
  }
</style>
