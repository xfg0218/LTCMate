import { createApp } from 'vue'
import { createPinia } from 'pinia'
import App from './App.vue'
import router from './router'
import i18n from './i18n'
import { useAppStore } from '@/stores/app'

// Global stylesheets (separated CSS directory for maintainability)
import './assets/styles/variables.css'
import './assets/styles/base.css'
import './assets/styles/layout.css'
import './assets/styles/components.css'
import './assets/styles/pages.css'
import './assets/styles/acquisition.css'

const app = createApp(App)

app.use(createPinia())
app.use(router)
app.use(i18n)

// v-perm 按钮级权限指令（设计文档 §4.2）：无权限时移除元素。
// 用法：<button v-perm="'customer:export'">导出</button>
// 后端 PermMiddleware 仍是最终防线，此指令仅控制可见性。
app.directive('perm', {
  mounted(el, binding) {
    const appStore = useAppStore()
    if (binding.value && !appStore.hasPerm(binding.value)) {
      el.parentNode?.removeChild(el)
    }
  }
})

app.mount('#app')
