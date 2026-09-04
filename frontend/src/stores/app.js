import { defineStore } from 'pinia'
import { getSavedLocale, saveLocale } from '@/i18n'
import axios from 'axios'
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

const api = axios.create({ baseURL: '/api' })

api.interceptors.request.use(config => {
  const token = localStorage.getItem(TOKEN_KEY)
  if (token) {
    config.headers.Authorization = `Bearer ${token}`
  }
  return config
})

function clearSession() {
  localStorage.removeItem(TOKEN_KEY)
  localStorage.removeItem(REFRESH_KEY)
  localStorage.removeItem(USER_KEY)
  localStorage.removeItem(MENUS_KEY)
  localStorage.removeItem(PERMS_KEY)
}

// Access Token 过期(401)时用 Refresh Token 静默续期并重放原请求（设计文档 §3.3）
let refreshPromise = null

api.interceptors.response.use(
  res => res,
  async err => {
    const original = err.config || {}
    const url = original.url || ''
    if (err.response?.status === 401) {
      const isAuthCall = url.includes('/auth/login') || url.includes('/auth/refresh')
      const refreshToken = localStorage.getItem(REFRESH_KEY)
      if (!isAuthCall && !original._retried && refreshToken) {
        original._retried = true
        try {
          refreshPromise = refreshPromise || axios.post('/api/auth/refresh', { refreshToken })
          const { data } = await refreshPromise
          refreshPromise = null
          const payload = data.data || {}
          if (payload.token) {
            localStorage.setItem(TOKEN_KEY, payload.token)
            localStorage.setItem(REFRESH_KEY, payload.refreshToken || '')
            original.headers = { ...(original.headers || {}), Authorization: `Bearer ${payload.token}` }
            return api.request(original)
          }
        } catch (e) {
          refreshPromise = null
        }
      }
      clearSession()
      window.location.href = '/login'
    }
    // P2：403 权限错误明确提示（原静默吞掉，用户无感知）
    if (err.response?.status === 403 && !url.includes('/auth/login')) {
      const msg = err.response?.data?.message || '无权限访问'
      useToast().error(msg)
    }
    return Promise.reject(err)
  }
)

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
      const { data: resp } = await api.post('/auth/login', { username, password, totpCode })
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
    logout() {
      this.user = null
      this.token = ''
      this.refreshToken = ''
      this.menus = []
      this.perms = []
      clearSession()
    },
    // 强制改密完成后清除标记（设计文档 §3.3 must_change_password）
    markPasswordChanged() {
      if (!this.user) return
      this.user = { ...this.user, mustChangePassword: false }
      localStorage.setItem(USER_KEY, JSON.stringify(this.user))
    },
    async refreshMenus() {
      const { data: resp } = await api.get('/auth/menus')
      // Build menu tree on frontend if backend didn't return hierarchy
      const flatMenus = resp.data.menus || []
      this.menus = this.buildMenuTree(flatMenus)
      this.perms = resp.data.perms || []
      localStorage.setItem(MENUS_KEY, JSON.stringify(this.menus))
      localStorage.setItem(PERMS_KEY, JSON.stringify(this.perms))
    },
    setLocale(locale) {
      this.locale = locale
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
