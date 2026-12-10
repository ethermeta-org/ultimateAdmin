import { defineStore } from 'pinia'
import { computed, onScopeDispose, ref, watchEffect } from 'vue'
import { usePreferredDark } from '@vueuse/core'
import { themeSwitcher } from '@siemens/ix'

export const IX_COLOR_SCHEMA_KEY = 'ix-color-schema'
const VALID_SCHEMAS = new Set(['dark', 'light', 'system'])

function normalizeSchema(value) {
  return VALID_SCHEMAS.has(value) ? value : 'dark'
}

function readStoredSchema() {
  if (typeof window === 'undefined') return 'dark'
  try {
    return normalizeSchema(window.localStorage.getItem(IX_COLOR_SCHEMA_KEY))
  } catch {
    return 'dark'
  }
}

export const useAppStore = defineStore('app', () => {
  const device = ref('desktop')
  const drawerSize = ref('760px')
  const operateMinWith = ref('240')
  const colorSchema = ref(readStoredSchema())
  const preferredDark = usePreferredDark()

  const isDark = computed(() => {
    if (colorSchema.value === 'system') {
      return preferredDark.value
    }
    return colorSchema.value === 'dark'
  })

  const setColorSchema = (schema) => {
    const next = normalizeSchema(schema)
    colorSchema.value = next
    if (typeof window !== 'undefined') {
      try {
        window.localStorage.setItem(IX_COLOR_SCHEMA_KEY, next)
      } catch {
        /* ignore storage write errors */
      }
    }
  }

  const toggleTheme = (dark) => {
    setColorSchema(dark ? 'dark' : 'light')
  }

  const toggleDarkMode = (mode) => {
    if (mode === 'auto' || mode === 'system') {
      setColorSchema('system')
      return
    }
    setColorSchema(mode)
  }

  const toggleDevice = (nextDevice) => {
    if (nextDevice === 'mobile') {
      drawerSize.value = '100%'
      operateMinWith.value = '80'
    } else {
      drawerSize.value = '760px'
      operateMinWith.value = '240'
    }
    device.value = nextDevice
  }

  watchEffect(() => {
    if (typeof document === 'undefined') return
    themeSwitcher.setTheme('community', colorSchema.value)
    document.documentElement.classList.toggle('dark', isDark.value)
  })

  if (typeof window !== 'undefined') {
    const disposable = themeSwitcher.themeChanged.on(
      ({ colorSchema: changed }) => {
        if (VALID_SCHEMAS.has(changed) && changed !== colorSchema.value) {
          setColorSchema(changed)
        }
      }
    )
    onScopeDispose(() => disposable?.dispose())
  }

  return {
    colorSchema,
    isDark,
    device,
    drawerSize,
    operateMinWith,
    setColorSchema,
    toggleTheme,
    toggleDarkMode,
    toggleDevice
  }
})
