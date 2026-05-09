import { createApp } from 'vue'
import './style.css'
import App from './App.vue'
import { createRouter, createWebHashHistory } from 'vue-router'

import Dashboard from './views/Dashboard.vue'
import CacheFiles from './views/CacheFiles.vue'
import Config from './views/Config.vue'

const routes = [
  { path: '/', component: Dashboard },
  { path: '/files', component: CacheFiles },
  { path: '/config', component: Config },
]

const router = createRouter({
  history: createWebHashHistory(),
  routes,
})

const app = createApp(App)
app.use(router)
app.mount('#app')
