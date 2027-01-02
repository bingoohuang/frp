import { createApp } from 'vue'
import 'element-plus/theme-chalk/dark/css-vars.css'
import App from './App.vue'
import router from './router'

import './assets/css/var.css'
import './assets/css/dark.css'

createApp(App).use(router).mount('#app')
