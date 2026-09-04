<template>
  <aside class="sidebar" :class="{ collapsed: appStore.sidebarCollapsed }">
    <div class="sidebar-brand">
      <div class="brand-icon brand-mark">M</div>
      <span v-show="!appStore.sidebarCollapsed" class="brand-text">
        <span class="name">LTCMate</span>
        <span class="tag">线索到现金全链路</span>
      </span>
    </div>

    <nav class="sidebar-nav">
      <template v-for="menu in appStore.visibleMenus" :key="menu.id">
        <!-- 有子菜单的父级分组 -->
        <div v-if="visibleChildren(menu).length" class="nav-group">
          <button
            type="button"
            class="nav-item nav-parent"
            :class="{ active: isGroupActive(menu) }"
            @click="toggleExpand(menu.id)"
          >
            <span v-show="!appStore.sidebarCollapsed" class="nav-label">{{ menu.name }}</span>
            <span
              v-show="!appStore.sidebarCollapsed"
              class="nav-arrow"
              :class="{ open: isExpanded(menu.id) }"
            >
              <svg viewBox="0 0 16 16" width="12" height="12">
                <path d="M6 4l4 4-4 4" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"/>
              </svg>
            </span>
          </button>
          <div class="nav-children" :class="{ open: isExpanded(menu.id) }">
            <div class="nav-children-inner">
              <router-link
                v-for="child in visibleChildren(menu)"
                :key="child.id"
                :to="child.path"
                class="nav-item nav-child"
                :class="{ active: isActive(child.path) }"
              >
                <span class="nav-label">{{ child.name }}</span>
              </router-link>
            </div>
          </div>
        </div>

        <!-- 无子菜单的叶子菜单 -->
        <router-link
          v-else
          :to="menu.path"
          class="nav-item"
          :class="{ active: isActive(menu.path) }"
        >
          <span v-if="stageIcon(menu)" class="nav-icon">{{ stageIcon(menu) }}</span>
          <span v-show="!appStore.sidebarCollapsed" class="nav-label">{{ menu.name }}</span>
        </router-link>
      </template>
    </nav>

    <div class="sidebar-footer">
      <div class="user-chip" ref="userChipRef" @click="toggleUserMenu" :class="{ active: showUserMenu }">
        <div class="user-avatar">{{ userInitial }}</div>
        <div v-show="!appStore.sidebarCollapsed" class="user-meta">
          <span class="uname">{{ appStore.userName }}</span>
          <span class="urole">{{ appStore.userRole }}</span>
        </div>
        <span v-show="!appStore.sidebarCollapsed" class="user-arrow" :class="{ open: showUserMenu }">▾</span>
      </div>

      <Transition name="dropdown">
        <div v-show="showUserMenu && !appStore.sidebarCollapsed" class="user-dropdown">
          <div class="dropdown-item" @click="goProfile">
            <span class="dropdown-icon">👤</span>
            <span class="dropdown-label">{{ $t('profile.title') }}</span>
          </div>
          <div class="dropdown-item" @click="handleToggleLocale">
            <span class="dropdown-icon">🌐</span>
            <span class="dropdown-label">{{ appStore.locale === 'zh-CN' ? 'English' : '中文' }}</span>
            <span class="dropdown-hint">{{ appStore.locale === 'zh-CN' ? '中 → EN' : 'EN → 中' }}</span>
          </div>
          <div class="dropdown-divider"></div>
          <div class="dropdown-item dropdown-danger" @click="handleLogout">
            <span class="dropdown-icon">↪</span>
            <span class="dropdown-label">{{ $t('common.logout') }}</span>
          </div>
        </div>
      </Transition>
    </div>
  </aside>
</template>

<script setup>
import { ref, computed, watch, onMounted, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useAppStore } from '@/stores/app'

const appStore = useAppStore()
const route = useRoute()
const router = useRouter()
const expandedMenus = ref(new Set())
const showUserMenu = ref(false)
const userChipRef = ref(null)

const userInitial = computed(() => {
  const name = appStore.userName
  return name ? name.charAt(0).toUpperCase() : '?'
})

function visibleChildren(menu) {
  return (menu.children || []).filter(c => c.visible !== false)
}

function isActive(path) {
  return !!path && route.path.startsWith(path)
}

function isGroupActive(menu) {
  return visibleChildren(menu).some(c => isActive(c.path))
}

function isExpanded(menuId) {
  return expandedMenus.value.has(menuId)
}

function toggleExpand(menuId) {
  const next = new Set(expandedMenus.value)
  if (next.has(menuId)) {
    next.delete(menuId)
  } else {
    next.add(menuId)
  }
  expandedMenus.value = next
}

// 路由变化时自动展开所在分组
watch(
  () => route.path,
  () => {
    const next = new Set(expandedMenus.value)
    appStore.visibleMenus.forEach(menu => {
      if (visibleChildren(menu).some(c => isActive(c.path))) {
        next.add(menu.id)
      }
    })
    expandedMenus.value = next
  },
  { immediate: true }
)

// 菜单图标:优先使用数据库 icon 字段
function stageIcon(menu) {
  return menu.icon || ''
}

function toggleUserMenu() {
  if (appStore.sidebarCollapsed) return
  showUserMenu.value = !showUserMenu.value
}

function goProfile() {
  showUserMenu.value = false
  router.push('/profile')
}

function handleLogout() {
  showUserMenu.value = false
  appStore.logout()
  router.push('/login')
}

function handleToggleLocale() {
  showUserMenu.value = false
  const next = appStore.locale === 'zh-CN' ? 'en-US' : 'zh-CN'
  appStore.setLocale(next)
}

function handleClickOutside(e) {
  if (userChipRef.value && !userChipRef.value.contains(e.target)) {
    showUserMenu.value = false
  }
}

onMounted(() => {
  document.addEventListener('click', handleClickOutside)
})

onUnmounted(() => {
  document.removeEventListener('click', handleClickOutside)
})
</script>

<style scoped>
.brand-icon {
  display: grid;
  place-items: center;
}

/* ---- 父级菜单 ---- */
.nav-parent {
  font-weight: 600;
}
.nav-arrow {
  margin-left: auto;
  display: grid;
  place-items: center;
  color: currentColor;
  opacity: 0.55;
  transition: transform var(--dur, 0.24s) var(--ease, ease);
}
.nav-arrow.open {
  transform: rotate(90deg);
  opacity: 0.9;
}

/* ---- 子菜单折叠动画(grid rows 方案,高度自适应) ---- */
.nav-children {
  display: grid;
  grid-template-rows: 0fr;
  transition: grid-template-rows 0.28s cubic-bezier(0.22, 1, 0.36, 1);
}
.nav-children.open {
  grid-template-rows: 1fr;
}
.nav-children-inner {
  overflow: hidden;
  display: flex;
  flex-direction: column;
  min-height: 0;
}

/* ---- 用户信息区 ---- */
.user-arrow {
  margin-left: auto;
  font-size: 10px;
  color: var(--text-sidebar);
  opacity: 0.5;
  transition: transform 0.2s;
}
.user-arrow.open {
  transform: rotate(180deg);
}

.user-dropdown {
  background: var(--surface);
  border: 1px solid var(--border-light);
  border-radius: var(--radius-md);
  margin-top: 4px;
  box-shadow: 0 4px 20px rgba(0, 0, 0, 0.15);
  overflow: hidden;
}

.dropdown-item {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 14px;
  cursor: pointer;
  transition: background 0.15s;
  font-size: 13px;
}
.dropdown-item:hover {
  background: var(--bg-muted);
}
.dropdown-icon {
  font-size: 14px;
  width: 20px;
  text-align: center;
  flex-shrink: 0;
}
.dropdown-label {
  flex: 1;
  color: var(--ink);
}
.dropdown-hint {
  font-size: 11px;
  color: var(--text-tertiary);
}
.dropdown-divider {
  height: 1px;
  background: var(--border-light);
  margin: 2px 8px;
}
.dropdown-danger .dropdown-label {
  color: var(--danger);
}
.dropdown-danger:hover {
  background: color-mix(in srgb, var(--danger) 8%, transparent);
}

.dropdown-enter-active,
.dropdown-leave-active {
  transition: opacity 0.15s, transform 0.15s;
}
.dropdown-enter-from,
.dropdown-leave-to {
  opacity: 0;
  transform: translateY(-4px);
}
</style>
