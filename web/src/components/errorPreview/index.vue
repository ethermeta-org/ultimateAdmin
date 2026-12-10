<template>
  <Teleport to="body">
    <div
      class="uc-modal-backdrop"
      style="z-index: 1065"
      @click.self="closeModal"
    >
    <div
      class="uc-modal-panel max-w-md"
      role="alertdialog"
      aria-modal="true"
      :aria-label="displayData.title"
    >
      <div class="uc-modal-header">
        <div class="flex items-center gap-2 min-w-0">
          <IxIcon
            :name="displayData.icon"
            size="20"
            :color="displayData.iconColor"
          />
          <h3 class="m-0 text-base font-semibold truncate text-[var(--si-sys-color-text-primary)]">
            {{ displayData.title }}
          </h3>
        </div>
        <IxIconButton
          icon="close"
          variant="subtle-tertiary"
          size="24"
          aria-label="关闭弹窗"
          @click="closeModal"
        />
      </div>

      <div class="uc-modal-body flex flex-col gap-4">
        <div>
          <div class="text-xs font-semibold uppercase tracking-wide text-[var(--si-sys-color-text-secondary)] mb-1">
            错误类型
          </div>
          <div class="text-sm font-medium text-[var(--si-sys-color-text-primary)]">
            {{ displayData.type }}
          </div>
        </div>

        <div>
          <div class="text-xs font-semibold uppercase tracking-wide text-[var(--si-sys-color-text-secondary)] mb-1">
            具体错误
          </div>
          <div class="rounded p-3 text-sm bg-[var(--si-sys-color-background-2)] border border-[var(--si-sys-color-border-4)] text-[var(--si-sys-color-text-primary)] break-all">
            {{ displayData.message }}
          </div>
        </div>

        <div v-if="displayData.tips" class="flex items-start gap-2 text-xs text-[var(--si-sys-color-text-secondary)]">
          <IxIcon name="bulb" size="16" color="--si-sys-color-text-accent" class="shrink-0 mt-0.5" />
          <p class="m-0 leading-relaxed">{{ displayData.tips }}</p>
        </div>
      </div>

      <div class="uc-modal-footer">
        <IxButton variant="primary" @click="handleConfirm">确定</IxButton>
      </div>
    </div>
    </div>
  </Teleport>
</template>

<script setup>
  import { computed, onBeforeUnmount, onMounted } from 'vue'
  import { IxButton, IxIcon, IxIconButton } from '@siemens/ix-vue'
  import { pushEscapeHandler } from '@/utils/ixFeedback'

  const props = defineProps({
    errorData: {
      type: Object,
      required: true
    }
  })

  const emits = defineEmits(['close', 'confirm'])

  const presetErrors = {
    500: {
      title: '检测到接口错误',
      type: '服务器发生内部错误',
      icon: 'server-rack',
      iconColor: '--si-sys-color-text-danger',
      tips: '此类错误常见于后台处理异常，请查看服务日志排查原因。'
    },
    404: {
      title: '资源未找到',
      type: 'Not Found',
      icon: 'warning',
      iconColor: '--si-sys-color-text-warning',
      tips: '请检查接口路径、请求方法或路由配置是否正确。'
    },
    401: {
      title: '身份认证失败',
      type: '身份令牌无效',
      icon: 'lock',
      iconColor: '--si-sys-color-text-warning',
      tips: '您的身份认证已过期或无效，确认后将返回登录页。'
    },
    network: {
      title: '网络错误',
      type: 'Network Error',
      icon: 'error',
      iconColor: '--si-sys-color-text-danger',
      tips: '无法连接到服务器，请确认控制器服务状态与网络连接。'
    }
  }

  const displayData = computed(() => {
    const preset = presetErrors[props.errorData?.code]
    if (preset) {
      return {
        ...preset,
        message: props.errorData?.message || '没有提供额外信息。'
      }
    }

    return {
      title: '请求异常',
      type: '检测到请求错误',
      icon: 'warning',
      iconColor: '--si-sys-color-text-warning',
      message: props.errorData?.message || '发生了一个未知错误。',
      tips: '请检查浏览器控制台或服务日志获取更多信息。'
    }
  })

  const closeModal = () => {
    emits('close')
  }

  const handleConfirm = () => {
    emits('confirm', props.errorData?.code)
  }

  let disposeEscape = null
  onMounted(() => {
    disposeEscape = pushEscapeHandler(closeModal)
  })
  onBeforeUnmount(() => {
    disposeEscape?.()
    disposeEscape = null
  })
</script>
