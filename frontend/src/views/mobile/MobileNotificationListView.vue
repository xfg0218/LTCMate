<template>
  <div class="m-page">
    <header class="m-head">
      <router-link to="/m" class="m-back">‹</router-link>
      <span class="m-title">通知</span>
      <button class="m-read-all" @click="markAllRead">全部已读</button>
    </header>

    <div class="m-body">
      <div v-if="loading" class="m-loading">加载中...</div>
      <div v-else-if="notifications.length === 0" class="m-empty">暂无通知</div>

      <div v-for="n in notifications" :key="n.id"
        :class="['m-notif', { unread: !n.read }]"
        @click="handleClick(n)">
        <div class="m-notif-header">
          <span class="m-notif-dot" v-if="!n.read"></span>
          <span class="m-notif-title">{{ n.title }}</span>
        </div>
        <div class="m-notif-time">{{ formatDate(n.createdAt) }}</div>
      </div>
    </div>

    <div class="m-foot">
      <router-link to="/m" class="m-back-btn">返回首页</router-link>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { api } from '@/stores/app'

const notifications = ref([])
const loading = ref(true)

function formatDate(d) {
  if (!d) return ''
  return new Date(d).toLocaleDateString('zh-CN')
}

async function handleClick(n) {
  if (!n.read) {
    try {
      await api.patch(`/notifications/${n.id}`, { read: true })
      n.read = true
    } catch { /* 标记失败不阻塞跳转 */ }
  }
  if (n.actionUrl) {
    // 仅允许站内相对路径跳转,防止服务端可控 URL 构成开放重定向
    if (n.actionUrl.startsWith('/')) {
      window.location.href = n.actionUrl
    } else {
      console.warn('[notification] 已拦截非站内跳转链接:', n.actionUrl)
    }
  }
}

async function markAllRead() {
  try {
    await api.post('/notifications/read-all')
    notifications.value.forEach(n => { n.read = true })
  } catch { /* 全部已读失败静默处理 */ }
}

onMounted(async () => {
  try {
    const res = await api.get('/notifications')
    notifications.value = res.data?.data || res.data || []
  } catch { notifications.value = [] }
  finally { loading.value = false }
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
