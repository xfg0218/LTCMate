<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">通知中心</h1>
        <p class="page-subtitle">管理系统通知、审批提醒、工单消息</p>
      </div>
      <div class="page-actions">
        <button class="btn btn-outline" @click="markAllRead" :disabled="unreadCount === 0">全部已读 ({{ unreadCount }})</button>
      </div>
    </div>

    <div class="tab-bar">
      <div class="tab-item" :class="{ active: tab === 'all' }" @click="tab = 'all'; load()">全部</div>
      <div class="tab-item" :class="{ active: tab === 'unread' }" @click="tab = 'unread'; load()">未读</div>
      <div class="tab-item" :class="{ active: tab === 'approval' }" @click="tab = 'approval'; load()">审批</div>
      <div class="tab-item" :class="{ active: tab === 'ticket' }" @click="tab = 'ticket'; load()">工单</div>
      <div class="tab-item" :class="{ active: tab === 'reminder' }" @click="tab = 'reminder'; load()">提醒</div>
    </div>

    <div v-if="loading" style="text-align:center;padding:40px;color:var(--text-tertiary)">加载中...</div>

    <template v-else>
      <div v-if="!notifications.length" class="empty-state">
        <div style="font-size:40px;opacity:.4">🔔</div>
        <p>暂无通知</p>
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
            <button v-if="!n.isRead" class="btn-ghost btn-sm" @click.stop="markRead(n)" title="标记已读">✓</button>
            <button class="btn-ghost btn-sm" @click.stop="deleteNotif(n)" title="删除">✕</button>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup>
import { ref, onMounted, computed } from 'vue'
import { useRouter } from 'vue-router'
import { useDataStore } from '@/stores/data'

const dataStore = useDataStore()
const router = useRouter()

const tab = ref('all')
const notifications = ref([])
const loading = ref(false)

const unreadCount = computed(() => notifications.value.filter(n => !n.isRead).length)

async function load() {
  loading.value = true
  try {
    const params = {}
    if (tab.value === 'unread') params.isRead = 'false'
    if (['approval', 'ticket', 'reminder'].includes(tab.value)) params.category = tab.value
    const items = await dataStore.fetchNotifications(params)
    notifications.value = Array.isArray(items) ? items : []
  } finally {
    loading.value = false
  }
}

async function markRead(n) {
  await dataStore.markNotificationRead(n.id)
  n.isRead = true
}

async function markAllRead() {
  await dataStore.markAllNotificationsRead()
  notifications.value = notifications.value.map(n => ({ ...n, isRead: true }))
}

async function deleteNotif(n) {
  await dataStore.deleteNotification(n.id)
  notifications.value = notifications.value.filter(x => x.id !== n.id)
}

function openNotif(n) {
  if (!n.isRead) dataStore.markNotificationRead(n.id)
  if (n.actionUrl) router.push(n.actionUrl)
}

function categoryLabel(cat) {
  const map = { approval: '审批', ticket: '工单', reminder: '提醒', customer: '客户', opportunity: '商机', contract: '合同', project: '项目', system: '系统' }
  return map[cat] || cat
}

function formatTime(ts) {
  if (!ts) return ''
  const d = new Date(ts)
  if (isNaN(d.getTime())) return ts
  return d.toLocaleString('zh-CN', { month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit' })
}

onMounted(load)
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
