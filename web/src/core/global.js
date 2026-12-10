import { defineCustomElement as defineIxIcon } from '@siemens/ix-icons/components/ix-icon.js'
import config from './config'
import { registerIxIcons } from '@/utils/ixIcons'

export const register = (app) => {
  defineIxIcon()
  registerIxIcons()
  app.config.globalProperties.$GIN_VUE_ADMIN = config
}
