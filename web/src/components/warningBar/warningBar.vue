<template>
  <IxMessageBar type="warning" :persistent="true" class="block mb-3">
    <div class="flex items-center justify-between gap-2 w-full">
      <span>{{ title }}</span>
      <IxButton v-if="safeHref" variant="tertiary" @click="open">
        查看详情
      </IxButton>
    </div>
  </IxMessageBar>
</template>

<script setup>
  import { computed } from 'vue'
  import { IxButton, IxMessageBar } from '@siemens/ix-vue'

  const prop = defineProps({
    title: {
      type: String,
      default: ''
    },
    href: {
      type: String,
      default: ''
    }
  })

  const safeHref = computed(() => {
    const raw = String(prop.href || '').trim()
    if (raw.startsWith('https://') || raw.startsWith('http://') || raw.startsWith('/')) {
      return raw
    }
    return ''
  })

  const open = () => {
    if (safeHref.value) {
      window.open(safeHref.value, '_blank', 'noopener,noreferrer')
    }
  }
</script>
