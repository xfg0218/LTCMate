import { defineStore, getActivePinia } from 'pinia'
import i18n, { getSavedLocale, saveLocale } from '@/i18n'
import { api, beginSession, assertSessionEpoch, clearSession, setSessionHandlers } from '@/api/client'
import { useToast } from '@/composables/useToast'

const USER_KEY = 'ltc.user'
const TOKEN_KEY = 'ltc.token'
const REFRESH_KEY = 'ltc.refresh'
const MENUS_KEY = 'ltc.menus'
const PERMS_KEY = 'ltc.perms'
const CONFIG_KEY = 'ltc.config'

const defaultConfig = {
  platformName: 'LTCMate',
  platformSubtitle: '线索到现金全链路管理',
  announcement: '',
  pageSize: 20
}

function loadConfig() {
  try {
    return { ...defaultConfig, ...JSON.parse(localStorage.getItem(CONFIG_KEY) || '{}') }
  } catch {
    return { ...defaultConfig }
  }
}

// 保留历史 import { api } from '@/stores/app' 的兼容入口。
export { api }

export const useAppStore = defineStore('app', {
  state: () => ({
    user: JSON.parse(localStorage.getItem(USER_KEY) || 'null'),
    token: localStorage.getItem(TOKEN_KEY) || '',
    refreshToken: localStorage.getItem(REFRESH_KEY) || '',
    menus: JSON.parse(localStorage.getItem(MENUS_KEY) || '[]'),
    perms: JSON.parse(localStorage.getItem(PERMS_KEY) || '[]'),
    locale: getSavedLocale(),
    sidebarCollapsed: false,
    config: loadConfig()
  }),
  getters: {
    isAuthenticated: (state) => !!state.token && !!state.user,
    userName: (state) => state.user?.name || 'Guest',
    userRole: (state) => state.user?.roleName || '',
    isAdmin: (state) => state.user?.isAdmin || false,
    visibleMenus: (state) => {
      const filterTree = (nodes) =>
        nodes
          .filter(m => m.visible !== false)
          .map(m => ({ ...m, children: filterTree(m.children || []) }))
      return filterTree(state.menus)
    },
    hasPerm: (state) => (key) => {
      if (state.user?.isAdmin) return true
      return state.perms.includes(key)
    }
  },
  actions: {
    // Build menu tree; accepts either a nested tree or a flat list from backend
    buildMenuTree(menus) {
      // Flatten nested tree so grandchild nodes are not lost
      const flat = []
      const walk = (nodes) => {
        nodes.forEach(n => {
          flat.push(n)
          if (Array.isArray(n.children) && n.children.length) walk(n.children)
        })
      }
      walk(menus || [])

      const menuMap = new Map()
      const roots = []
      
      // Initialize all menus with empty children
      flat.forEach(menu => {
        menuMap.set(menu.id, { ...menu, children: [] })
      })
      
      // Build parent-child relationships
      flat.forEach(menu => {
        const node = menuMap.get(menu.id)
        if (!menu.parentId || menu.parentId === '') {
          roots.push(node)
        } else {
          const parent = menuMap.get(menu.parentId)
          if (parent) {
            parent.children.push(node)
          } else {
            // Parent not found, treat as root
            roots.push(node)
          }
        }
      })
      
      return roots
    },
    async login({ username, password, totpCode }) {
      const epoch = beginSession()
      const { data: resp } = await api.post('/auth/login', { username, password, totpCode })
      assertSessionEpoch(epoch)
      const result = resp.data
      this.token = result.token
      this.refreshToken = result.refreshToken || ''
      this.user = result.user
      // Build menu tree on frontend if backend didn't return hierarchy
      const flatMenus = result.menus || []
      this.menus = this.buildMenuTree(flatMenus)
      this.perms = result.perms || []
      localStorage.setItem(TOKEN_KEY, result.token)
      localStorage.setItem(REFRESH_KEY, this.refreshToken)
      localStorage.setItem(USER_KEY, JSON.stringify(result.user))
      localStorage.setItem(MENUS_KEY, JSON.stringify(this.menus))
      localStorage.setItem(PERMS_KEY, JSON.stringify(this.perms))
      return result
    },
    async logout() {
      // 请求同步捕获旧 token；本地退出不等待网络，也不在晚回包后再次清理。
      const request = this.token ? api.post('/auth/logout') : Promise.resolve()
      clearSession()
      this.$patch({ user: null, token: '', refreshToken: '', menus: [], perms: [] })
      try {
        await request
      } catch {
        // 后端撤销失败或旧会话响应被丢弃，都不影响本地退出。
      }
    },
    // 强制改密完成后清除标记（设计文档 §3.3 must_change_password）
    markPasswordChanged() {
      if (!this.user) return
      this.user = { ...this.user, mustChangePassword: false }
      localStorage.setItem(USER_KEY, JSON.stringify(this.user))
    },
    async refreshMenus() {
      const { data: resp } = await api.get('/auth/menus')
      // 仅当后端返回结构化对象时才覆盖本地权限（避免空数组响应清除已种子化的权限）
      if (resp.data && typeof resp.data === 'object' && !Array.isArray(resp.data)) {
        const flatMenus = resp.data.menus || []
        this.menus = this.buildMenuTree(flatMenus)
        this.perms = resp.data.perms || []
        localStorage.setItem(MENUS_KEY, JSON.stringify(this.menus))
        localStorage.setItem(PERMS_KEY, JSON.stringify(this.perms))
      }
    },
    setLocale(locale) {
      this.locale = locale
      i18n.global.locale.value = locale
      saveLocale(locale)
    },
    toggleSidebar() {
      this.sidebarCollapsed = !this.sidebarCollapsed
    },
    saveConfig(updates) {
      this.config = { ...this.config, ...updates }
      localStorage.setItem(CONFIG_KEY, JSON.stringify(this.config))
    },
    resetConfig() {
      this.config = { ...defaultConfig }
      localStorage.setItem(CONFIG_KEY, JSON.stringify(this.config))
    }
  }
})

setSessionHandlers({
  onTokens({ token, refreshToken }) {
    const pinia = getActivePinia()
    if (pinia) useAppStore(pinia).$patch({ token, refreshToken })
  },
  onClear() {
    const pinia = getActivePinia()
    if (pinia) useAppStore(pinia).$patch({ user: null, token: '', refreshToken: '', menus: [], perms: [] })
  },
  onForbidden(message) {
    useToast().error(message)
  }
})
