<template>
  <div class="flex items-center gap-2 w-full">
    <select
      v-if="pathIsSelect"
      class="uc-select flex-1 min-w-0"
      aria-label="选择页面组件路径"
      :value="selectedPath"
      @change="onSelectChange($event.target.value)"
    >
      <option value="">请选择文件路径</option>
      <option
        v-for="item in flatOptions"
        :key="item.value"
        :value="item.value"
      >
        {{ item.label }}
      </option>
    </select>

    <IxInput
      v-else
      v-model="tempPath"
      class="flex-1 min-w-0"
      placeholder="页面: view/xxx/xx.vue"
      @valueChange="emitChange"
    />

    <IxButton variant="secondary" @click="togglePathIsSelect">
      {{ pathIsSelect ? '手动输入' : '快捷选择' }}
    </IxButton>
  </div>
</template>

<script setup>
  import { computed, onMounted, ref, watch } from 'vue'
  import { IxButton, IxInput } from '@siemens/ix-vue'
  import pathInfo from '@/pathInfo.json'

  const props = defineProps({
    component: {
      type: String,
      default: ''
    }
  })

  const emits = defineEmits(['change'])

  const tempPath = ref('')
  const selectedPath = ref('')
  const pathIsSelect = ref(true)

  const flatOptions = computed(() =>
    Object.entries(pathInfo)
      .filter(([fullPath]) => !fullPath.includes('/view/layout/'))
      .map(([fullPath, name]) => {
        const clean = fullPath.replace(/^\/src\//, '')
        return {
          value: clean,
          label: `${name} (${clean})`
        }
      })
      .sort((a, b) => a.value.localeCompare(b.value))
  )

  const initCascader = (value) => {
    if (!value) {
      selectedPath.value = ''
      tempPath.value = ''
      pathIsSelect.value = true
      return
    }
    if (pathInfo[`/src/${value}`]) {
      selectedPath.value = value
      tempPath.value = ''
      pathIsSelect.value = true
      return
    }
    selectedPath.value = ''
    tempPath.value = value
    pathIsSelect.value = false
  }

  watch(
    () => props.component,
    (value) => {
      if (!pathIsSelect.value && value === tempPath.value) return
      initCascader(value)
    }
  )

  onMounted(() => {
    initCascader(props.component)
  })

  const onSelectChange = (val) => {
    selectedPath.value = val
    emitChange()
  }

  const togglePathIsSelect = () => {
    if (pathIsSelect.value) {
      tempPath.value = selectedPath.value || ''
    } else if (pathInfo[`/src/${tempPath.value}`]) {
      selectedPath.value = tempPath.value
    } else {
      selectedPath.value = ''
    }
    pathIsSelect.value = !pathIsSelect.value
    emitChange()
  }

  const emitChange = () => {
    emits('change', pathIsSelect.value ? selectedPath.value : tempPath.value)
  }
</script>
