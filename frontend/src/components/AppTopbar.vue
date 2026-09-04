<template>
  <header class="topbar">
    <div class="topbar-left">
      <button class="btn-ghost btn-icon" @click="appStore.toggleSidebar()" data-tooltip="Toggle">
        ☰
      </button>
    </div>

    <div class="topbar-right">
      <div class="notif-bell-wrap" ref="bellWrap">
        <button class="btn-ghost btn-icon notif-bell" @click="togglePanel" :aria-label="$t('topbar.notifications')">
          🔔
          <span v-if="unreadCount > 0" class="notif-badge">{{ unreadCount > 99 ? '99+' : unreadCount }}</span>
        </button>
        <div v-if="panelOpen" class="notif-panel">
          <div class="notif-panel-head">
            <span>{{ $t('topbar.notifications') }}</span>
            <button class="btn-ghost btn-sm" @click="markAllRead">{{ $t('topbar.markAllRead') }}</button>
          </div>
          <div class="notif-panel-body">
            <div v-if="latest.length === 0" class="notif-empty">{{ $t('notifications.noNotifications') }}</div>
            <div
              v-for="n in latest"
              :key="n.id"
              class="notif-item"
              :class="{ unread: !n.isRead }"
              @click="openNotification(n)"
            >
              <div class="notif-item-top">
                <span class="notif-prio" :class="'prio-' + (n.priority || 'P2')">{{ n.priority || 'P2' }}</span>
                <span class="notif-title">{{ n.title }}</span>
              </div>
              <div class="notif-content">{{ n.content }}</div>
              <div class="notif-time">{{ formatTime(n.createdAt) }}</div>
            </div>
          </div>
          <div class="notif-panel-foot">
            <router-link to="/notifications" @click="panelOpen = false">
              {{ $t('topbar.viewAll') }} →
            </router-link>
          </div>
        </div>
      </div>
    </div>
  </header>
</template>

<script setup>
import { ref, onMounted, onBeforeUnmount } from 'vue'
import { useRouter } from 'vue-router'
import { useAppStore } from '@/stores/app'
import { useDataStore } from '@/stores/data'
import { useI18n } from 'vue-i18n'

const appStore = useAppStore()
const dataStore = useDataStore()
const router = useRouter()
const { t, locale } = useI18n()

const unreadCount = ref(0)
const latest = ref([])
const panelOpen = ref(false)
const bellWrap = ref(null)
let timer = null

async function refresh() {
  try {
    const c = await dataStore.fetchUnreadCount()
    unreadCount.value = c?.count ?? 0
    if (panelOpen.value) {
      await loadLatest()
    }
  } catch { /* 静默：顶栏轮询不打扰用户 */ }
}

async function loadLatest() {
  const items = await dataStore.fetchNotifications({})
  latest.value = (Array.isArray(items) ? items : []).slice(0, 8)
}

function togglePanel() {
  panelOpen.value = !panelOpen.value
  if (panelOpen.value) loadLatest()
}

async function markAllRead() {
  await dataStore.markAllNotificationsRead()
  unreadCount.value = 0
  latest.value = latest.value.map(n => ({ ...n, isRead: true }))
}

function openNotification(n) {
  if (!n.isRead) dataStore.markNotificationRead(n.id)
  panelOpen.value = false
  if (n.actionUrl) router.push(n.actionUrl)
  else router.push('/notifications')
}

function formatTime(ts) {
  if (!ts) return ''
  const d = new Date(ts)
  if (isNaN(d.getTime())) return ts
  return d.toLocaleString(locale.value.startsWith('en') ? 'en-US' : 'zh-CN', { month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit' })
}

function onClickOutside(e) {
  if (bellWrap.value && !bellWrap.value.contains(e.target)) panelOpen.value = false
}

onMounted(() => {
  refresh()
  timer = setInterval(refresh, 60000)
  document.addEventListener('click', onClickOutside)
})
onBeforeUnmount(() => {
  if (timer) clearInterval(timer)
  document.removeEventListener('click', onClickOutside)
})
</script>

<style scoped>
.topbar { display: flex; align-items: center; justify-content: space-between; }
.topbar-right { display: flex; align-items: center; gap: 8px; padding-right: 16px; }
.notif-bell-wrap { position: relative; }
.notif-bell { position: relative; font-size: 16px; }
.notif-badge {
  position: absolute; top: -2px; right: -4px;
  min-width: 16px; height: 16px; padding: 0 4px;
  border-radius: 8px; background: var(--danger, #e5484d); color: #fff;
  font-size: 10px; line-height: 16px; text-align: center; font-weight: 600;
}
.notif-panel {
  position: absolute; right: 0; top: calc(100% + 8px); z-index: 100;
  width: 340px; max-width: calc(100vw - 32px);
  background: var(--bg-elevated, #fff); border: 1px solid var(--border-color, #e5e5e5);
  border-radius: 10px; box-shadow: 0 8px 28px rgba(0,0,0,.12);
  overflow: hidden;
}
.notif-panel-head {
  display: flex; justify-content: space-between; align-items: center;
  padding: 10px 14px; border-bottom: 1px solid var(--border-color, #eee);
  font-weight: 600; font-size: 13px;
}
.notif-panel-body { max-height: 360px; overflow-y: auto; }
.notif-empty { padding: 32px 0; text-align: center; color: var(--text-tertiary, #999); font-size: 13px; }
.notif-item { padding: 10px 14px; cursor: pointer; border-bottom: 1px solid var(--border-color-light, #f2f2f2); }
.notif-item:hover { background: var(--bg-hover, #f7f7f8); }
.notif-item.unread { background: var(--primary-bg, #f0f6ff); }
.notif-item.unread:hover { background: var(--primary-bg-hover, #e6f0fd); }
.notif-item-top { display: flex; align-items: center; gap: 6px; }
.notif-prio {
  font-size: 10px; font-weight: 700; padding: 1px 5px; border-radius: 4px; flex-shrink: 0;
  background: var(--tag-bg, #eee); color: var(--text-secondary, #666);
}
.prio-P0 { background: #fde8e8; color: #c0392b; }
.prio-P1 { background: #fff3e0; color: #d35400; }
.notif-title { font-size: 13px; font-weight: 600; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.notif-content { font-size: 12px; color: var(--text-secondary, #666); margin-top: 3px; display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; }
.notif-time { font-size: 11px; color: var(--text-tertiary, #999); margin-top: 4px; }
.notif-panel-foot { padding: 8px 14px; border-top: 1px solid var(--border-color, #eee); text-align: center; font-size: 13px; }
</style>
