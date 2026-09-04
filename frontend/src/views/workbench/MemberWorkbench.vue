<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">成员工作台</h1>
        <p class="page-subtitle">{{ $t('workbench.subtitle', { name: appStore.userName }) }}</p>
      </div>
    </div>

    <div v-if="loading" style="text-align:center;padding:60px;color:var(--text-tertiary)">
      <div style="font-size:24px;margin-bottom:8px">...</div>
      <div>加载中...</div>
    </div>

    <template v-else>
      <div class="workbench-grid">
        <div class="stat-card">
          <div class="stat-label">我的任务</div>
          <div class="stat-value">{{ myTasks.length }}</div>
        </div>
        <div class="stat-card accent">
          <div class="stat-label">今日待办</div>
          <div class="stat-value">{{ todayTodos.length }}</div>
        </div>
        <div class="stat-card info">
          <div class="stat-label">本周工时</div>
          <div class="stat-value">{{ weeklyHours }}h</div>
        </div>
        <div class="stat-card">
          <div class="stat-label">培训进度</div>
          <div class="stat-value">{{ trainingProgress }}%</div>
        </div>
      </div>

      <div class="workbench-main">
        <div>
          <div class="workbench-section">
            <div class="workbench-section-title">我的任务列表</div>
            <div class="card-flat">
              <div class="card-body">
                <table class="table">
                  <thead><tr><th>任务名称</th><th>所属项目</th><th>截止日期</th><th>状态</th></tr></thead>
                  <tbody>
                    <tr v-for="t in myTasks" :key="t.id">
                      <td>{{ t.name }}</td>
                      <td>{{ t.projectName }}</td>
                      <td>{{ t.dueDate }}</td>
                      <td><span class="badge" :class="t.status === 'overdue' ? 'badge-danger' : 'badge-info'">{{ t.statusName }}</span></td>
                    </tr>
                    <tr v-if="!myTasks.length"><td colspan="4" style="text-align:center;color:var(--text-tertiary)">暂无任务</td></tr>
                  </tbody>
                </table>
              </div>
            </div>
          </div>

          <div class="workbench-section">
            <div class="workbench-section-title">近期培训</div>
            <div class="card-flat">
              <div class="card-body">
                <div v-for="tr in trainings" :key="tr.id" style="padding:8px 0;border-bottom:1px solid var(--border-color)">
                  <div style="font-weight:500">{{ tr.name }}</div>
                  <div style="font-size:var(--text-sm);color:var(--text-tertiary)">
                    进度: {{ tr.progress }}% · 截止 {{ tr.dueDate }}
                  </div>
                  <div class="progress-bar" style="margin-top:4px"><div class="progress-fill" :style="{ width: tr.progress + '%' }"></div></div>
                </div>
                <div v-if="!trainings.length" style="padding:16px;text-align:center;color:var(--text-tertiary)">暂无培训任务</div>
              </div>
            </div>
          </div>
        </div>

        <div>
          <div class="workbench-section">
            <div class="workbench-section-title">今日待办</div>
            <div class="card-flat">
              <div class="card-body">
                <div v-for="todo in todayTodos" :key="todo.id" style="padding:8px 0;border-bottom:1px solid var(--border-color);display:flex;justify-content:space-between;align-items:center">
                  <span style="font-weight:500">{{ todo.title }}</span>
                  <span class="badge badge-info">{{ todo.time }}</span>
                </div>
                <div v-if="!todayTodos.length" style="padding:16px;text-align:center;color:var(--text-tertiary)">今日暂无待办</div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useAppStore, api } from '@/stores/app'
import { useDataStore } from '@/stores/data'

const appStore = useAppStore()
const dataStore = useDataStore()
const loading = ref(true)
const myTasks = ref([])
const todos = ref([])
const trainings = ref([])

const todayTodos = computed(() => {
  const today = new Date().toISOString().slice(0, 10)
  return todos.value.filter(t => t.date === today).slice(0, 10)
})
const weeklyHours = computed(() => myTasks.value.reduce((s, t) => s + (t.hours || 0), 0))
const trainingProgress = computed(() => {
  if (!trainings.value.length) return 0
  return Math.round(trainings.value.reduce((s, t) => s + t.progress, 0) / trainings.value.length)
})

onMounted(async () => {
  try {
    const [taskRes, todoRes] = await Promise.all([api.get('/action-tasks'), api.get('/todos')])
    myTasks.value = taskRes.data || []
    todos.value = todoRes.data || []
    trainings.value = (todoRes.data || []).filter(t => t.type === 'training') || []
  } catch { /* 使用空数据 */ } finally {
    loading.value = false
  }
})

function formatAmount(n) { return n >= 10000 ? (n / 10000).toFixed(1) + '万' : n?.toLocaleString() || '0' }
</script>
