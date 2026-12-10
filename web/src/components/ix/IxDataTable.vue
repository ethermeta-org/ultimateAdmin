<template>
  <div class="uc-ix-table-wrap">
    <div v-if="loading" class="uc-ix-table-loading" role="status" aria-live="polite">
      <IxSpinner size="sm" />
      <span class="text-xs text-[var(--si-sys-color-text-secondary)]">正在加载...</span>
    </div>

    <div class="overflow-x-auto">
      <table class="ix-table ix-table-striped uc-ix-table">
        <thead>
          <tr>
            <th v-if="selectable" class="w-10 uc-align-center">
              <IxCheckbox
                :checked="allRowsSelected"
                :indeterminate="someRowsSelected"
                aria-label="全选"
                @checkedChange="toggleSelectAll"
              />
            </th>
            <th
              v-for="col in columns"
              :key="col.key"
              :style="headerStyle(col)"
              :class="alignClass(col.align)"
              :aria-sort="col.sortable ? ariaSortValue(col.key) : undefined"
            >
              <button
                v-if="col.sortable"
                type="button"
                class="uc-sort-btn"
                @click="handleSort(col.key)"
              >
                <span>{{ col.label }}</span>
                <IxIcon
                  :name="sortIconName(col.key)"
                  size="16"
                  :class="sortProp === col.key && sortOrder ? 'text-[var(--si-sys-color-text-accent)]' : 'opacity-50'"
                />
              </button>
              <span v-else>{{ col.label }}</span>
            </th>
          </tr>
        </thead>
        <tbody>
          <tr v-if="!loading && displayRows.length === 0">
            <td :colspan="columns.length + (selectable ? 1 : 0)" class="py-8 uc-align-center">
              <slot name="empty">
                <IxEmptyState
                  :header="emptyText"
                  icon="table"
                />
              </slot>
            </td>
          </tr>
          <tr v-for="(entry, idx) in displayRows" v-else :key="entry.key ?? idx">
            <td v-if="selectable" class="uc-align-center">
              <IxCheckbox
                :checked="selectedSet.has(entry.key)"
                :aria-label="`选择第 ${idx + 1} 行`"
                @checkedChange="(e) => toggleRowSelection(entry, Boolean(e.detail))"
              />
            </td>
            <td
              v-for="(col, colIdx) in columns"
              :key="col.key"
              :class="alignClass(col.align)"
            >
              <div
                class="inline-flex items-center gap-1 max-w-full"
                :style="treeChildrenKey && colIdx === 0 ? { paddingLeft: `${entry.depth * 18}px` } : null"
              >
                <button
                  v-if="treeChildrenKey && colIdx === 0 && entry.hasChildren"
                  type="button"
                  class="uc-tree-expand-btn"
                  :aria-label="entry.expanded ? '收起' : '展开'"
                  @click.stop="toggleExpand(entry.key)"
                >
                  <IxIcon
                    :name="entry.expanded ? 'chevron-down-small' : 'chevron-right-small'"
                    size="16"
                  />
                </button>
                <span
                  v-else-if="treeChildrenKey && colIdx === 0 && hasAnyTreeChildren"
                  class="inline-block w-5 shrink-0"
                />
                <slot
                  :name="`cell-${col.key}`"
                  :row="entry.row"
                  :value="entry.row?.[col.key]"
                  :index="idx"
                  :depth="entry.depth"
                >
                  <span>{{ formatCellValue(entry.row?.[col.key]) }}</span>
                </slot>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <div
      v-if="showPagination"
      class="flex flex-wrap items-center justify-between gap-3 pt-3 mt-1 border-t border-[var(--si-sys-color-border-4)]"
    >
      <div class="flex items-center gap-2 text-xs text-[var(--si-sys-color-text-secondary)]">
        <span>共 {{ total }} 条</span>
        <select
          class="uc-select text-xs py-1 px-2 min-h-0"
          aria-label="每页条数"
          :value="pageSize"
          @change="onNativePageSizeChange"
        >
          <option v-for="size in pageSizes" :key="size" :value="size">
            {{ size }} 条/页
          </option>
        </select>
      </div>
      <IxPagination
        :selected-page="clampedSelectedPage"
        :count="totalPages"
        i18n-page="第"
        i18n-of="/"
        i18n-items="条"
        i18n-pagination="分页导航"
        @pageSelected="onIxPageSelected"
      />
    </div>
  </div>
</template>

<script setup>
  import { computed, ref, watch } from 'vue'
  import {
    IxCheckbox,
    IxEmptyState,
    IxIcon,
    IxPagination,
    IxSpinner
  } from '@siemens/ix-vue'
  import {
    collectParentIds,
    flattenExpandableRows,
    resolveNodeKey
  } from '@/utils/treeSelection'

  const props = defineProps({
    columns: {
      type: Array,
      required: true
    },
    rows: {
      type: Array,
      default: () => []
    },
    rowKey: {
      type: [String, Function],
      default: 'ID'
    },
    treeChildrenKey: {
      type: String,
      default: ''
    },
    defaultExpandAll: {
      type: Boolean,
      default: false
    },
    loading: {
      type: Boolean,
      default: false
    },
    emptyText: {
      type: String,
      default: '暂无数据'
    },
    selectable: {
      type: Boolean,
      default: false
    },
    selectedKeys: {
      type: Array,
      default: undefined
    },
    sortProp: {
      type: String,
      default: ''
    },
    sortOrder: {
      type: String,
      default: ''
    },
    total: {
      type: Number,
      default: 0
    },
    page: {
      type: Number,
      default: 1
    },
    pageSize: {
      type: Number,
      default: 10
    },
    pageSizes: {
      type: Array,
      default: () => [10, 30, 50, 100]
    },
    showPagination: {
      type: Boolean,
      default: false
    }
  })

  const emit = defineEmits([
    'update:selectedKeys',
    'selection-change',
    'sort-change',
    'update:page',
    'update:pageSize',
    'page-change'
  ])

  const expandedKeys = ref(new Set())
  const initializedTreeKeys = ref(new Set())
  const internalSelectedKeys = ref([])

  const activeSelectedKeys = computed(
    () => props.selectedKeys ?? internalSelectedKeys.value
  )

  watch(
    () => props.rows,
    (nextRows) => {
      if (props.selectedKeys === undefined) {
        const valid = new Set(
          (Array.isArray(nextRows) ? nextRows : []).map((row, idx) =>
            resolveNodeKey(row, props.rowKey, idx)
          )
        )
        internalSelectedKeys.value = internalSelectedKeys.value.filter((k) =>
          valid.has(k)
        )
      }
      if (!props.treeChildrenKey || !props.defaultExpandAll) return
      const parentIds = collectParentIds(nextRows, props.rowKey, props.treeChildrenKey)
      const nextExpanded = new Set(expandedKeys.value)
      for (const id of parentIds) {
        if (!initializedTreeKeys.value.has(id)) {
          nextExpanded.add(id)
          initializedTreeKeys.value.add(id)
        }
      }
      expandedKeys.value = nextExpanded
    },
    { immediate: true, deep: true }
  )

  const displayRows = computed(() => {
    const list = Array.isArray(props.rows) ? props.rows : []
    if (props.treeChildrenKey) {
      return flattenExpandableRows(list, expandedKeys.value, {
        idKey: props.rowKey,
        childrenKey: props.treeChildrenKey
      })
    }
    return list.map((row, index) => ({
      row,
      key: resolveNodeKey(row, props.rowKey, index),
      depth: 0,
      hasChildren: false,
      expanded: false
    }))
  })

  const hasAnyTreeChildren = computed(() =>
    displayRows.value.some((entry) => entry.hasChildren)
  )

  const selectedSet = computed(() => new Set(activeSelectedKeys.value))

  const allSelectableKeys = computed(() =>
    displayRows.value.map((entry) => entry.key)
  )

  const allRowsSelected = computed(
    () =>
      allSelectableKeys.value.length > 0 &&
      allSelectableKeys.value.every((key) => selectedSet.value.has(key))
  )

  const someRowsSelected = computed(
    () =>
      !allRowsSelected.value &&
      allSelectableKeys.value.some((key) => selectedSet.value.has(key))
  )

  const updateSelection = (nextKeys, nextRows) => {
    if (props.selectedKeys === undefined) {
      internalSelectedKeys.value = nextKeys
    }
    emit('update:selectedKeys', nextKeys)
    emit('selection-change', nextRows)
  }

  const toggleSelectAll = (event) => {
    const checked = Boolean(event?.detail)
    const nextRows = checked ? displayRows.value.map((e) => e.row) : []
    const nextKeys = checked ? [...allSelectableKeys.value] : []
    updateSelection(nextKeys, nextRows)
  }

  const toggleRowSelection = (entry, checked) => {
    const key = entry.key
    const next = new Set(activeSelectedKeys.value)
    if (checked) next.add(key)
    else next.delete(key)
    const nextKeys = Array.from(next)
    const nextRows = displayRows.value
      .filter((item) => next.has(item.key))
      .map((item) => item.row)
    updateSelection(nextKeys, nextRows)
  }

  const toggleExpand = (key) => {
    const next = new Set(expandedKeys.value)
    if (next.has(key)) next.delete(key)
    else next.add(key)
    expandedKeys.value = next
  }

  const handleSort = (prop) => {
    let nextOrder = 'asc'
    if (props.sortProp === prop) {
      if (props.sortOrder === 'asc') nextOrder = 'desc'
      else if (props.sortOrder === 'desc') nextOrder = ''
    }
    emit('sort-change', { prop: nextOrder ? prop : '', order: nextOrder })
  }

  const sortIconName = (prop) => {
    if (props.sortProp !== prop || !props.sortOrder) return 'sort'
    return props.sortOrder === 'asc' ? 'sort-ascending' : 'sort-descending'
  }

  const ariaSortValue = (prop) => {
    if (props.sortProp !== prop || !props.sortOrder) return 'none'
    return props.sortOrder === 'asc' ? 'ascending' : 'descending'
  }

  const totalPages = computed(() =>
    Math.max(1, Math.ceil((props.total || 0) / Math.max(1, props.pageSize || 10)))
  )

  const clampedSelectedPage = computed(() =>
    Math.min(totalPages.value - 1, Math.max(0, (props.page || 1) - 1))
  )

  const onIxPageSelected = (event) => {
    const nextPage = Number(event?.detail ?? 0) + 1
    emit('update:page', nextPage)
    emit('page-change', { page: nextPage, pageSize: props.pageSize })
  }

  const onNativePageSizeChange = (event) => {
    const nextSize = Number(event.target.value) || 10
    emit('update:pageSize', nextSize)
    emit('update:page', 1)
    emit('page-change', { page: 1, pageSize: nextSize })
  }

  const headerStyle = (col) => {
    const style = {}
    if (col.width) style.width = col.width
    if (col.minWidth) style.minWidth = col.minWidth
    return style
  }

  const alignClass = (align) => {
    if (align === 'center') return 'uc-align-center'
    if (align === 'right') return 'uc-align-right'
    return 'uc-align-left'
  }

  const formatCellValue = (val) => {
    if (val === null || val === undefined || val === '') return '-'
    return val
  }
</script>

<style scoped>
  .uc-ix-table-wrap {
    position: relative;
    width: 100%;
  }

  .uc-ix-table {
    margin-bottom: 0;
  }

  .uc-ix-table th.uc-align-center,
  .uc-ix-table td.uc-align-center {
    text-align: center;
  }

  .uc-ix-table th.uc-align-right,
  .uc-ix-table td.uc-align-right {
    text-align: right;
  }

  .uc-ix-table th.uc-align-left,
  .uc-ix-table td.uc-align-left {
    text-align: left;
  }

  .uc-sort-btn {
    display: inline-flex;
    align-items: center;
    gap: 0.25rem;
    padding: 0;
    background: transparent;
    color: inherit;
    font: inherit;
    cursor: pointer;
  }

  .uc-ix-table-loading {
    position: absolute;
    inset: 0;
    z-index: 10;
    background-color: var(--si-sys-color-effects-backdrop);
    display: flex;
    align-items: center;
    justify-content: center;
    gap: 0.5rem;
  }

  .uc-tree-expand-btn {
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

  .uc-tree-expand-btn:hover {
    color: var(--si-sys-color-text-primary);
    background-color: var(--si-sys-color-background-hover);
  }
</style>
