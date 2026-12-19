<template>
  <div class="m-page">
    <header class="m-head">
      <router-link to="/m" class="m-back">‹</router-link>
      <span class="m-title">{{ t('mobile.notifications') }}</span>
      <button class="m-read-all" @click="markAllRead">{{ t('notification.markAllRead') }}</button>
    </header>

    <div class="m-body">
      <div v-if="loading" class="m-loading">{{ t('mobile.loading') }}</div>
      <div v-else-if="notifications.length === 0" class="m-empty">{{ t('notification.noNotifications') }}</div>

      <div v-for="n in notifications" :key="n.id"
        :class="['m-notif', { unread: !n.isRead }]"
        @click="handleClick(n)">
        <div class="m-notif-header">
          <span class="m-notif-dot" v-if="!n.isRead"></span>
          <span class="m-notif-title">{{ n.title }}</span>
        </div>
        <div class="m-notif-time">{{ formatDate(n.createdAt) }}</div>
      </div>
    </div>

    <div class="m-foot">
      <router-link to="/m" class="m-back-btn">{{ t('mobile.backHome') }}</router-link>
    </div>
  </div>
</template>

<script setup>
import { computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useRouter } from 'vue-router'
import { useCommonStore } from '@/stores/common'
import { useToast } from '@/composables/useToast'

const { t, locale } = useI18n()
const commonStore = useCommonStore()
const router = useRouter()
const toast = useToast()
const notifications = computed(() => commonStore.notifications)
const loading = computed(() => commonStore.loading.notifications)

function formatDate(d) {
  if (!d) return ''
  return new Date(d).toLocaleDateString(locale.value)
}

async function handleClick(n) {
  if (!n.isRead) {
    try {
      await commonStore.markNotificationRead(n.id)
    } catch {
      toast.error(t('common.operationFailed'))
    }
  }
  if (typeof n.actionUrl === 'string' && /^\/(?![\/\\])/.test(n.actionUrl) && !/[\\\s]/.test(n.actionUrl)) {
    await router.push(n.actionUrl)
  }
}

async function markAllRead() {
  try {
    await commonStore.markAllNotificationsRead()
  } catch {
    toast.error(t('common.operationFailed'))
  }
}

onMounted(async () => {
  try {
    await Promise.all([commonStore.fetchNotifications(), commonStore.fetchUnreadCount()])
  } catch {
    toast.error(t('common.loadFailed'))
  }
})
</script>

<style scoped>
.m-page { min-height: 100vh; background: #f5f6f8; }
.m-head {
  display: flex; align-items: center; justify-content: space-between;
  padding: 16px 20px; background: linear-gradient(135deg, #1a73e8, #4a9af5); color: #fff;
}
.m-back { font-size: 28px; color: #fff; text-decoration: none; line-height: 1; }
.m-title { font-size: 17px; font-weight: 600; }
.m-read-all {
  background: rgba(255,255,255,.2); border: none; color: #fff;
  padding: 6px 12px; border-radius: 6px; font-size: 12px; cursor: pointer;
}
.m-body { padding: 16px; display: flex; flex-direction: column; gap: 1px; }
.m-loading, .m-empty { text-align: center; color: #999; padding: 40px 0; font-size: 14px; }
.m-notif {
  display: flex; justify-content: space-between; align-items: center;
  background: #fff; padding: 14px 16px; border-radius: 8px;
  margin-bottom: 6px;
}
.m-notif.unread { background: #f0f7ff; }
.m-notif-header { display: flex; align-items: center; gap: 8px; flex: 1; }
.m-notif-dot { width: 8px; height: 8px; border-radius: 50%; background: #e5484d; flex-shrink: 0; }
.m-notif-title { font-size: 14px; color: #333; }
.m-notif-time { font-size: 12px; color: #aaa; white-space: nowrap; margin-left: 12px; }
.m-foot { text-align: center; padding: 20px 0 40px; }
.m-back-btn {
  display: inline-block; padding: 10px 32px; border-radius: 8px;
  background: #fff; color: #1a73e8; text-decoration: none; font-size: 14px;
  box-shadow: 0 1px 4px rgba(0,0,0,.08);
}
</style>
