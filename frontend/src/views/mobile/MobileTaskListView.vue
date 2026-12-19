<template>
  <div class="m-page">
    <header class="m-head">
      <router-link to="/m" class="m-back">‹</router-link>
      <span class="m-title">{{ t('mobile.myTasks') }}</span>
      <span class="m-head-spacer"></span>
    </header>

    <div class="m-body">
      <div v-if="loading" class="m-loading">{{ t('mobile.loading') }}</div>
      <div v-else-if="tasks.length === 0" class="m-empty">{{ t('mobile.noTasks') }}</div>

      <div v-for="task in tasks" :key="task.id" class="m-card">
        <div class="m-card-header">
          <span class="m-card-title">{{ task.title || task.subject }}</span>
          <span :class="['m-status', task.status]">{{ statusLabel(task.status) }}</span>
        </div>
        <div class="m-card-meta">
          <span v-if="task.deadline || task.dueDate" class="m-card-time">
            {{ t('mobile.deadline', { date: formatDate(task.deadline || task.dueDate) }) }}
          </span>
        </div>
        <div class="m-card-actions">
          <button v-for="action in getActions(task.status)" :key="action.value"
            class="m-action-btn" @click="changeStatus(task, action.value)">
            {{ action.label }}
          </button>
        </div>
      </div>
    </div>

    <div class="m-foot">
      <router-link to="/m" class="m-back-btn">{{ t('mobile.backHome') }}</router-link>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { api } from '@/stores/app'

const { t, locale } = useI18n()
const tasks = ref([])
const loading = ref(true)

function statusLabel(s) {
  const map = {
    todo: t('mobile.taskStatuses.todo'),
    pending: t('mobile.taskStatuses.todo'),
    in_progress: t('mobile.taskStatuses.inProgress'),
    processing: t('mobile.taskStatuses.inProgress'),
    done: t('mobile.taskStatuses.done'),
    completed: t('mobile.taskStatuses.done'),
  }
  return map[s] || s
}

// 根据当前状态返回可切换的下一步操作
function getActions(status) {
  const s = (status || '').toLowerCase()
  if (s === 'done' || s === 'completed') return []
  if (s === 'in_progress' || s === 'processing') {
    return [{ label: t('mobile.markDone'), value: 'done' }]
  }
  // 默认待办状态
  return [{ label: t('mobile.startProcessing'), value: 'in_progress' }]
}

function formatDate(d) {
  if (!d) return ''
  return new Date(d).toLocaleDateString(locale.value)
}

async function changeStatus(task, newStatus) {
  try {
    await api.put(`/action-tasks/${task.id}`, { status: newStatus })
    task.status = newStatus
  } catch {
    // 状态更新失败时不做处理
  }
}

onMounted(async () => {
  try {
    // 优先尝试 /tasks 接口，回退到 /approvals
    let res
    try {
      res = await api.get('/action-tasks')
    } catch {
      res = await api.get('/approvals')
    }
    tasks.value = res.data?.data || res.data || []
  } catch { tasks.value = [] }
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
.m-head-spacer { width: 28px; }
.m-body { padding: 16px; display: flex; flex-direction: column; gap: 10px; }
.m-loading, .m-empty { text-align: center; color: #999; padding: 40px 0; font-size: 14px; }
.m-card {
  background: #fff; border-radius: 12px; padding: 14px 16px;
  box-shadow: 0 1px 4px rgba(0,0,0,.06);
}
.m-card-header { display: flex; justify-content: space-between; align-items: center; }
.m-card-title { font-size: 15px; font-weight: 600; flex: 1; margin-right: 8px; }
.m-status { font-size: 11px; padding: 2px 8px; border-radius: 4px; white-space: nowrap; }
.m-status.todo, .m-status.pending { background: #fff3e0; color: #e65100; }
.m-status.in_progress, .m-status.processing { background: #e3f2fd; color: #1565c0; }
.m-status.done, .m-status.completed { background: #e8f5e9; color: #2e7d32; }
.m-card-meta { margin-top: 6px; font-size: 12px; color: #888; }
.m-card-actions { margin-top: 10px; display: flex; gap: 8px; }
.m-action-btn {
  padding: 8px 16px; border-radius: 8px; border: none;
  background: #1a73e8; color: #fff; font-size: 13px; cursor: pointer;
}
.m-action-btn:active { opacity: .8; }
.m-foot { text-align: center; padding: 20px 0 40px; }
.m-back-btn {
  display: inline-block; padding: 10px 32px; border-radius: 8px;
  background: #fff; color: #1a73e8; text-decoration: none; font-size: 14px;
  box-shadow: 0 1px 4px rgba(0,0,0,.08);
}
</style>
