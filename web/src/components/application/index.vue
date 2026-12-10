<template>
  <error-preview
    v-if="showError"
    :error-data="errorInfo"
    @close="handleClose"
    @confirm="handleConfirm"
  />
</template>

<script setup>
  import { ref, onUnmounted } from 'vue'
  import { emitter } from '@/utils/bus'
  import ErrorPreview from '@/components/errorPreview/index.vue'

  const showError = ref(false)
  const errorInfo = ref(null)
  let cb = null

  const showErrorDialog = (data) => {
    // Allow a 401 auth-expiry dialog to supersede a non-401 error modal so authRedirectPending cannot deadlock.
    if (showError.value) {
      if (data?.code === '401' && errorInfo.value?.code !== '401') {
        errorInfo.value = data
        cb = data?.fn || null
      }
      return
    }

    errorInfo.value = data
    showError.value = true
    cb = data?.fn || null
  }

  const handleClose = () => {
    const code = errorInfo.value?.code
    const pendingCb = cb
    showError.value = false
    errorInfo.value = null
    cb = null
    if (code === '401' && pendingCb) {
      pendingCb('401')
    }
  }

  const handleConfirm = (code) => {
    const pendingCb = cb
    cb = null
    showError.value = false
    errorInfo.value = null
    pendingCb && pendingCb(code)
  }

  emitter.on('show-error', showErrorDialog)

  onUnmounted(() => {
    emitter.off('show-error', showErrorDialog)
  })
</script>
