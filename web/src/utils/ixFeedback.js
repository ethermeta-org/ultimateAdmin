import { reactive } from 'vue'
import { showMessage, showToast } from '@siemens/ix-vue'

let loadingRefCount = 0

export const globalLoading = reactive({
  visible: false,
  text: '加载中，请稍候...'
})

export function showGlobalLoading(text = '加载中，请稍候...') {
  loadingRefCount += 1
  globalLoading.text = text || '加载中，请稍候...'
  globalLoading.visible = true
}

export function hideGlobalLoading() {
  loadingRefCount = Math.max(0, loadingRefCount - 1)
  if (loadingRefCount === 0) {
    globalLoading.visible = false
  }
}

function notify(type, message, autoCloseDelay) {
  const text = message == null ? '' : String(message).trim()
  if (!text) return Promise.resolve(null)
  return showToast({
    message: text,
    type,
    autoClose: true,
    autoCloseDelay
  }).catch(() => null)
}

export function toastSuccess(message, autoCloseDelay = 3000) {
  return notify('success', message, autoCloseDelay)
}

export function toastError(message, autoCloseDelay = 4500) {
  return notify('error', message, autoCloseDelay)
}

export function toastWarning(message, autoCloseDelay = 4000) {
  return notify('warning', message, autoCloseDelay)
}

export function toastInfo(message, autoCloseDelay = 3000) {
  return notify('information', message, autoCloseDelay)
}

export async function confirmAction({
  title = '确认操作',
  message = '',
  confirmText = '确定',
  cancelText = '取消',
  variant = 'warning'
} = {}) {
  try {
    const handler =
      typeof showMessage[variant] === 'function'
        ? showMessage[variant]
        : showMessage.warning
    const emitter = await handler(
      title,
      message,
      confirmText,
      cancelText || undefined,
      true,
      false
    )
    return await new Promise((resolve) => {
      emitter.once((result) => {
        resolve(result?.actionId === 'okay')
      })
    })
  } catch {
    return false
  }
}

const escapeStack = []
let escapeListenerAttached = false

function onGlobalEscapeKey(event) {
  if (event.key !== 'Escape' || escapeStack.length === 0) return
  const top = escapeStack[escapeStack.length - 1]
  if (typeof top?.handler === 'function') {
    event.preventDefault()
    top.handler()
  }
}

export function pushEscapeHandler(handler) {
  const entry = { handler }
  escapeStack.push(entry)
  if (!escapeListenerAttached && typeof window !== 'undefined') {
    window.addEventListener('keydown', onGlobalEscapeKey)
    escapeListenerAttached = true
  }
  return () => {
    const idx = escapeStack.indexOf(entry)
    if (idx !== -1) {
      escapeStack.splice(idx, 1)
    }
    if (
      escapeStack.length === 0 &&
      escapeListenerAttached &&
      typeof window !== 'undefined'
    ) {
      window.removeEventListener('keydown', onGlobalEscapeKey)
      escapeListenerAttached = false
    }
  }
}
