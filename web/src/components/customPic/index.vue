<template>
  <span class="inline-flex items-center mr-2">
    <IxAvatar
      :image="resolvedImage"
      :initials="initials"
      :tooltip-text="displayName"
    />
  </span>
</template>

<script setup>
  import { computed } from 'vue'
  import { IxAvatar } from '@siemens/ix-vue'
  import { getBaseUrl } from '@/utils/format'

  defineOptions({
    name: 'CustomPic'
  })

  const props = defineProps({
    picType: {
      type: String,
      default: ''
    },
    picSrc: {
      type: String,
      default: ''
    },
    name: {
      type: String,
      default: ''
    }
  })

  const displayName = computed(() => String(props.name || '用户').trim() || '用户')

  const initials = computed(() => displayName.value.slice(0, 2).toUpperCase())

  const resolvedImage = computed(() => {
    const src = String(props.picSrc || '').trim()
    if (!src) return undefined
    if (
      src.startsWith('http://') ||
      src.startsWith('https://') ||
      src.startsWith('/') ||
      src.startsWith('data:image/')
    ) {
      return src
    }
    const base = getBaseUrl()
    return base ? `${base}/${src}` : `/${src}`
  })
</script>
