<template>
  <svg v-if="localIcon" aria-hidden="true" width="1em" height="1em" v-bind="bindAttrs">
    <use :xlink:href="'#' + localIcon" rel="external nofollow" />
  </svg>
</template>

<script setup>
import { computed, useAttrs } from 'vue'

/**
 * 本地图标组件（支持离线工业内网环境）：
 * <SvgIcon localIcon="lock" class="text-red-500 text-3xl" />
 */
defineProps({
  localIcon: {
    type: String,
    required: false,
    default: ''
  }
})
const attrs = useAttrs()

const bindAttrs = computed(() => ({
  class: attrs.class || '',
  style: attrs.style || ''
}))
</script>
