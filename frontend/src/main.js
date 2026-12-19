import { createApp, ref, watch } from 'vue'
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

// v-perm 按钮级权限指令：保留节点，并响应绑定及权限变化。
// 用法：<button v-perm="'customer:export'">导出</button>
// 后端 PermMiddleware 仍是最终防线，此指令仅控制可见性。
const permissionStates = new WeakMap()
app.directive('perm', {
  beforeMount(el, binding) {
    const appStore = useAppStore()
    const permission = ref(binding.value)
    const originalDisplay = el.style.display
    const originalHidden = el.hidden
    const applyVisibility = () => {
      const p = permission.value
      const isAdmin = !!appStore.user?.isAdmin
      const hasIt = isAdmin || appStore.perms.includes(p)
      const denied = !!p && !hasIt
      el.hidden = originalHidden || denied
      el.style.display = denied ? 'none' : originalDisplay
    }
    // 首次挂载立即执行。
    applyVisibility()
    // 监听 permission ref 变化（updated 钩子更新 ref 后触发）。
    const stopPerm = watch(permission, () => {
      applyVisibility()
    }, { flush: 'post' })
    // 监听 appStore.perms 变化（权限列表变更时自动刷新可见性）。
    const stopPerms = watch(
      () => appStore.perms.join(',') + '|' + !!appStore.user?.isAdmin,
      () => {
        applyVisibility()
      },
      { flush: 'post' }
    )
    // 保存状态以便 updated / beforeUnmount 钩子使用。
    permissionStates.set(el, { permission, stopPerm, stopPerms })
  },
  updated(el, binding) {
    const state = permissionStates.get(el)
    if (state) {
      state.permission.value = binding.value
    }
  },
  beforeUnmount(el) {
    const state = permissionStates.get(el)
    if (state) {
      state.stopPerm?.()
      state.stopPerms?.()
    }
    permissionStates.delete(el)
  }
})

app.mount('#app')
