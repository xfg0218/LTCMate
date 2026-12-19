<template>
  <div class="m-page">
    <header class="m-head">
      <div>
        <div class="m-hello">{{ $t('mobile.hello') }},</div>
        <div class="m-user">{{ appStore.userName }}</div>
      </div>
      <span class="m-logo">LTC</span>
    </header>

    <div class="m-body">
      <router-link to="/m/approvals" class="m-entry">
        <span class="m-entry-icon">✅</span>
        <span class="m-entry-text">
          <span class="m-entry-title">{{ $t('mobile.approvals') }}</span>
          <span class="m-entry-desc">{{ $t('mobile.approvalsDesc') }}</span>
        </span>
        <span v-if="pendingCount > 0" class="m-badge">{{ pendingCount }}</span>
        <span class="m-arrow">›</span>
      </router-link>

      <router-link to="/m/opportunities" class="m-entry">
        <span class="m-entry-icon">📈</span>
        <span class="m-entry-text">
          <span class="m-entry-title">{{ $t('mobile.opportunities') }}</span>
          <span class="m-entry-desc">{{ $t('mobile.viewOnly') }}</span>
        </span>
        <span class="m-arrow">›</span>
      </router-link>

      <router-link to="/m/customers" class="m-entry">
        <span class="m-entry-icon">🏢</span>
        <span class="m-entry-text">
          <span class="m-entry-title">{{ $t('mobile.customers') }}</span>
          <span class="m-entry-desc">{{ $t('mobile.viewOnly') }}</span>
        </span>
        <span class="m-arrow">›</span>
      </router-link>

      <router-link to="/m/tickets" class="m-entry">
        <span class="m-entry-icon">📋</span>
        <span class="m-entry-text">
          <span class="m-entry-title">{{ $t('mobile.tickets', '我的工单') }}</span>
          <span class="m-entry-desc">{{ $t('mobile.ticketsDesc', '待处理工单') }}</span>
        </span>
        <span class="m-arrow">›</span>
      </router-link>

      <router-link to="/m/tasks" class="m-entry">
        <span class="m-entry-icon">📝</span>
        <span class="m-entry-text">
          <span class="m-entry-title">{{ $t('mobile.tasks', '我的任务') }}</span>
          <span class="m-entry-desc">{{ $t('mobile.tasksDesc', '任务管理') }}</span>
        </span>
        <span class="m-arrow">›</span>
      </router-link>

      <router-link to="/m/notifications" class="m-entry">
        <span class="m-entry-icon">🔔</span>
        <span class="m-entry-text">
          <span class="m-entry-title">{{ $t('mobile.notifications', '通知') }}</span>
          <span class="m-entry-desc">{{ $t('mobile.notificationsDesc', '系统通知') }}</span>
        </span>
        <span v-if="unreadNotifCount > 0" class="m-badge">{{ unreadNotifCount }}</span>
        <span class="m-arrow">›</span>
      </router-link>
    </div>

    <div class="m-foot">{{ $t('mobile.liteHint') }}</div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useAppStore } from '@/stores/app'
import { useCommonStore } from '@/stores/common'
import { api } from '@/stores/app'

const appStore = useAppStore()
const commonStore = useCommonStore()

const pendingCount = computed(() => commonStore.pendingApprovals.length)
const unreadNotifCount = ref(0)

onMounted(async () => {
  try { await commonStore.fetchApprovals('pending') } catch { /* 首页徽标非关键路径 */ }
  try {
    const res = await api.get('/notifications')
    const list = res.data?.data || res.data || []
    unreadNotifCount.value = list.filter(n => !n.read).length
  } catch { /* 通知徽标非关键路径 */ }
})
</script>

<style scoped>
/* P2：硬编码色值改走 CSS 变量体系（带旧值兜底） */
.m-page { min-height: 100vh; background: var(--bg, #f5f6f8); }
.m-head {
  display: flex; justify-content: space-between; align-items: center;
  padding: 28px 20px 20px;
  background: linear-gradient(135deg, var(--primary, #1a73e8), var(--primary-strong, #4a9af5));
  color: var(--text-inverse, #fff);
}
.m-hello { font-size: 13px; opacity: .85; }
.m-user { font-size: 22px; font-weight: 700; margin-top: 2px; }
.m-logo { font-weight: 800; letter-spacing: 1px; opacity: .9; }
.m-body { padding: 16px; display: flex; flex-direction: column; gap: 12px; }
.m-entry {
  display: flex; align-items: center; gap: 12px;
  background: var(--surface, #fff); border-radius: 12px; padding: 16px;
  text-decoration: none; color: inherit;
  box-shadow: 0 1px 4px rgba(0,0,0,.06);
}
.m-entry-icon { font-size: 24px; }
.m-entry-text { flex: 1; display: flex; flex-direction: column; }
.m-entry-title { font-size: 16px; font-weight: 600; }
.m-entry-desc { font-size: 12px; color: var(--text-2, #888); margin-top: 2px; }
.m-badge {
  min-width: 20px; height: 20px; padding: 0 6px; border-radius: 10px;
  background: var(--danger, #e5484d); color: var(--text-inverse, #fff); font-size: 12px; line-height: 20px; text-align: center; font-weight: 600;
}
.m-arrow { color: var(--text-3, #bbb); font-size: 20px; }
.m-foot { text-align: center; color: var(--text-3, #aaa); font-size: 12px; padding: 24px 0 40px; }
</style>
