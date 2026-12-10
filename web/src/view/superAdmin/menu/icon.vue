<template>
  <div class="flex flex-col gap-2 w-full">
    <div class="flex flex-wrap items-center gap-2">
      <div class="inline-flex items-center gap-2 px-2.5 py-1.5 rounded border border-[var(--si-sys-color-border-3)] bg-[var(--si-sys-color-background-1)] min-w-[160px]">
        <IxIcon :name="resolveIxIcon(value)" size="16" />
        <span class="text-xs font-mono text-[var(--si-sys-color-text-primary)]">
          {{ value || '未选择图标' }}
        </span>
      </div>
      <IxButton variant="secondary" @click="pickerOpen = !pickerOpen">
        {{ pickerOpen ? '收起图标库' : '选择图标' }}
      </IxButton>
      <IxButton
        v-if="value"
        variant="subtle-tertiary"
        @click="value = ''"
      >
        清空
      </IxButton>
    </div>

    <div
      v-if="pickerOpen"
      class="p-3 rounded border border-[var(--si-sys-color-border-3)] bg-[var(--si-sys-color-background-2)] flex flex-col gap-2"
    >
      <IxInput
        v-model="search"
        placeholder="搜索图标名称或用途..."
      />
      <div class="grid grid-cols-2 sm:grid-cols-3 md:grid-cols-4 gap-1.5 max-h-56 overflow-auto">
        <button
          v-for="item in filteredIcons"
          :key="item.name"
          type="button"
          class="uc-icon-tile"
          :class="{ 'uc-icon-tile--active': resolveIxIcon(value, '') === item.name || value === item.name }"
          @click="selectIcon(item.name)"
        >
          <IxIcon :name="item.name" size="16" />
          <span class="truncate text-xs">{{ item.label }}</span>
        </button>
      </div>
    </div>
  </div>
</template>

<script setup>
  import { computed, ref } from 'vue'
  import { IxButton, IxIcon, IxInput } from '@siemens/ix-vue'
  import { IX_ICON_CATALOG, resolveIxIcon } from '@/utils/ixIcons'

  defineOptions({
    name: 'Icon'
  })

  const value = defineModel({ type: String, default: '' })
  const pickerOpen = ref(false)
  const search = ref('')

  const filteredIcons = computed(() => {
    const q = search.value.trim().toLowerCase()
    if (!q) return IX_ICON_CATALOG
    return IX_ICON_CATALOG.filter(
      (item) =>
        item.name.toLowerCase().includes(q) ||
        item.label.toLowerCase().includes(q)
    )
  })

  const selectIcon = (name) => {
    value.value = name
    pickerOpen.value = false
  }
</script>

<style scoped>
  .uc-icon-tile {
    display: flex;
    align-items: center;
    gap: 0.375rem;
    padding: 0.375rem 0.5rem;
    border-radius: 3px;
    border: 1px solid var(--si-sys-color-border-4);
    background-color: var(--si-sys-color-background-1);
    color: var(--si-sys-color-text-primary);
    cursor: pointer;
    text-align: left;
  }

  .uc-icon-tile:hover {
    background-color: var(--si-sys-color-background-hover);
  }

  .uc-icon-tile--active {
    border-color: var(--si-sys-color-border-accent);
    background-color: var(--si-sys-color-background-selected);
  }
</style>
