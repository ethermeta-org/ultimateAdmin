<template>
  <span class="headerAvatar">
    <el-avatar :size="30" :src="noAvatar" />
  </span>
</template>

<script setup>
  import noAvatarPng from '@/assets/noBody.png'
  import { ref } from 'vue'

  defineOptions({
    name: 'CustomPic'
  })

  const noAvatar = ref(noAvatarPng)
</script>

<style scoped>
  .headerAvatar {
    display: flex;
    justify-content: center;
    align-items: center;
    margin-right: 8px;
  }
</style>
