<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ t('notification.title') }}</h1>
        <p class="page-subtitle">{{ t('notification.subtitle') }}</p>
      </div>
      <div class="page-actions">
        <button class="btn btn-outline" @click="markAllRead" :disabled="unreadCount === 0">{{ t('notification.markAllReadCount', { count: unreadCount }) }}</button>
      </div>
    </div>

    <div class="tab-bar">
      <div class="tab-item" :class="{ active: tab === 'all' }" @click="tab = 'all'; load()">{{ t('notification.all') }}</div>
      <div class="tab-item" :class="{ active: tab === 'unread' }" @click="tab = 'unread'; load()">{{ t('notification.unread') }}</div>
      <div class="tab-item" :class="{ active: tab === 'approval' }" @click="tab = 'approval'; load()">{{ t('notification.categories.approval') }}</div>
      <div class="tab-item" :class="{ active: tab === 'ticket' }" @click="tab = 'ticket'; load()">{{ t('notification.categories.ticket') }}</div>
      <div class="tab-item" :class="{ active: tab === 'reminder' }" @click="tab = 'reminder'; load()">{{ t('notification.categories.reminder') }}</div>
    </div>

    <div v-if="loading" style="text-align:center;padding:40px;color:var(--text-tertiary)">{{ t('notification.loading') }}</div>

    <template v-else>
      <div v-if="!notifications.length" class="empty-state">
        <div style="font-size:40px;opacity:.4">🔔</div>
        <p>{{ t('notification.noNotifications') }}</p>
      </div>

      <div v-else class="notif-list">
        <div
          v-for="n in notifications"
          :key="n.id"
          class="notif-row"
          :class="{ unread: !n.isRead }"
          @click="openNotif(n)"
        >
          <div class="notif-row-left">
            <span class="notif-dot" v-if="!n.isRead"></span>
            <span class="notif-prio-tag" :class="'prio-' + (n.priority || 'P2')">{{ n.priority || 'P2' }}</span>
          </div>
          <div class="notif-row-center">
            <div class="notif-row-title">{{ n.title }}</div>
            <div class="notif-row-content">{{ n.content }}</div>
            <div class="notif-row-meta">
              <span class="notif-cat-tag" v-if="n.category">{{ categoryLabel(n.category) }}</span>
              <span class="notif-time">{{ formatTime(n.createdAt) }}</span>
            </div>
          </div>
          <div class="notif-row-right">
            <button v-if="!n.isRead" class="btn-ghost btn-sm" @click.stop="markRead(n)" :title="t('notification.markRead')">✓</button>
            <button class="btn-ghost btn-sm" @click.stop="deleteNotif(n)" :title="t('notification.delete')">✕</button>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup>
import { ref, onMounted, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { useCommonStore } from '@/stores/common'
import { useToast } from '@/composables/useToast'

const { t, locale } = useI18n()
const commonStore = useCommonStore()
const router = useRouter()
const toast = useToast()

const tab = ref('all')
const notifications = computed(() => commonStore.notifications.filter(n => tab.value !== 'unread' || !n.isRead))
const loading = computed(() => commonStore.loading.notifications)
const unreadCount = computed(() => commonStore.unreadCount)

async function load() {
  try {
    const params = {}
    if (tab.value === 'unread') params.unread = true
    if (['approval', 'ticket', 'reminder'].includes(tab.value)) params.category = tab.value
    await commonStore.fetchNotifications(params)
  } catch {
    toast.error(t('common.loadFailed'))
  }
}

async function markRead(n) {
  try {
    await commonStore.markNotificationRead(n.id)
  } catch {
    toast.error(t('common.operationFailed'))
  }
}

async function markAllRead() {
  try {
    await commonStore.markAllNotificationsRead()
  } catch {
    toast.error(t('common.operationFailed'))
  }
}

async function deleteNotif(n) {
  try {
    await commonStore.deleteNotification(n.id)
  } catch {
    toast.error(t('common.operationFailed'))
  }
}

async function openNotif(n) {
  if (!n.isRead) await markRead(n)
  // Only rooted, same-origin paths; reject protocol-relative and backslash URLs.
  if (typeof n.actionUrl === 'string' && /^\/(?![\/\\])/.test(n.actionUrl) && !/[\\\s]/.test(n.actionUrl)) {
    router.push(n.actionUrl)
  }
}

function categoryLabel(cat) {
  const map = {
    approval: t('notification.categories.approval'),
    ticket: t('notification.categories.ticket'),
    reminder: t('notification.categories.reminder'),
    customer: t('notification.categories.customer'),
    opportunity: t('notification.categories.opportunity'),
    contract: t('notification.categories.contract'),
    project: t('notification.categories.project'),
    system: t('notification.categories.system'),
  }
  return map[cat] || cat
}

function formatTime(ts) {
  if (!ts) return ''
  const d = new Date(ts)
  if (isNaN(d.getTime())) return ts
  return d.toLocaleString(locale.value, { month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit' })
}

onMounted(async () => {
  await Promise.all([load(), commonStore.fetchUnreadCount().catch(() => toast.error(t('common.loadFailed')))])
})
</script>

<style scoped>
.notif-list { display: flex; flex-direction: column; gap: 1px; }
.notif-row {
  display: flex; align-items: flex-start; gap: 12px;
  padding: 14px 16px; border-bottom: 1px solid var(--border-color, #eee);
  cursor: pointer; transition: background .15s;
}
.notif-row:hover { background: var(--bg-hover, #f7f7f8); }
.notif-row.unread { background: var(--primary-bg, #f0f6ff); }
.notif-row.unread:hover { background: var(--primary-bg-hover, #e6f0fd); }
.notif-row-left { display: flex; align-items: center; gap: 6px; flex-shrink: 0; padding-top: 2px; }
.notif-dot { width: 8px; height: 8px; border-radius: 50%; background: var(--primary, #3b82f6); }
.notif-prio-tag {
  font-size: 10px; font-weight: 700; padding: 1px 5px; border-radius: 4px;
  background: var(--tag-bg, #eee); color: var(--text-secondary, #666);
}
.prio-P0 { background: #fde8e8; color: #c0392b; }
.prio-P1 { background: #fff3e0; color: #d35400; }
.notif-row-center { flex: 1; min-width: 0; }
.notif-row-title { font-size: 14px; font-weight: 600; margin-bottom: 4px; }
.notif-row-content { font-size: 13px; color: var(--text-secondary, #666); display: -webkit-box; -webkit-line-clamp: 2; -webkit-box-orient: vertical; overflow: hidden; }
.notif-row-meta { display: flex; align-items: center; gap: 8px; margin-top: 6px; }
.notif-cat-tag { font-size: 11px; padding: 1px 6px; border-radius: 3px; background: var(--tag-bg, #f0f0f0); color: var(--text-secondary, #666); }
.notif-time { font-size: 11px; color: var(--text-tertiary, #999); }
.notif-row-right { display: flex; gap: 4px; flex-shrink: 0; }
.empty-state { text-align: center; padding: 60px 0; color: var(--text-tertiary, #999); }
</style>
