import '@siemens/ix/css/default.css'
import 'uno.css'
import './style/main.scss'

import { createApp } from 'vue'
import { ixPlugin } from '@siemens/ix-vue'
import router from '@/router/index'
import '@/permission'
import run from '@/core/gin-vue-admin.js'
import auth from '@/directive/auth'
import clickOutSide from '@/directive/clickOutSide'
import { store } from '@/pinia'
import App from './App.vue'

const app = createApp(App)

app.config.productionTip = false

app
  .use(ixPlugin)
  .use(run)
  .use(store)
  .use(auth)
  .use(clickOutSide)
  .use(router)
  .mount('#app')

export default app
