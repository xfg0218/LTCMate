<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ $t('workbench.member.title') }}</h1>
        <p class="page-subtitle">{{ $t('workbench.subtitle', { name: appStore.userName }) }}</p>
      </div>
    </div>

    <div v-if="loading" style="text-align:center;padding:60px;color:var(--text-tertiary)">
      <div style="font-size:24px;margin-bottom:8px">...</div>
      <div>{{ $t('common.loading') }}</div>
    </div>

    <template v-else>
      <div class="workbench-grid">
        <div class="stat-card">
          <div class="stat-label">{{ $t('workbench.member.myTasks') }}</div>
          <div class="stat-value">{{ myTasks.length }}</div>
        </div>
        <div class="stat-card accent">
          <div class="stat-label">{{ $t('workbench.member.todayTodos') }}</div>
          <div class="stat-value">{{ todayTodos.length }}</div>
        </div>
        <div class="stat-card info">
          <div class="stat-label">{{ $t('workbench.member.weeklyHours') }}</div>
          <div class="stat-value">{{ weeklyHours }}h</div>
        </div>
        <div class="stat-card">
          <div class="stat-label">{{ $t('workbench.member.trainingProgress') }}</div>
          <div class="stat-value">{{ trainingProgress }}%</div>
        </div>
      </div>

      <div class="workbench-main">
        <div>
          <div class="workbench-section">
            <div class="workbench-section-title">{{ $t('workbench.member.myTaskList') }}</div>
            <div class="card-flat">
              <div class="card-body">
                <table class="table">
                  <thead><tr><th>{{ $t('workbench.member.colTaskName') }}</th><th>{{ $t('workbench.member.colProject') }}</th><th>{{ $t('workbench.member.colDueDate') }}</th><th>{{ $t('common.status') }}</th></tr></thead>
                  <tbody>
                    <tr v-for="tk in myTasks" :key="tk.id">
                      <td>{{ tk.name }}</td>
                      <td>{{ tk.projectName }}</td>
                      <td>{{ tk.dueDate }}</td>
                      <td><span class="badge" :class="tk.status === 'overdue' ? 'badge-danger' : 'badge-info'">{{ tk.statusName }}</span></td>
                    </tr>
                    <tr v-if="!myTasks.length"><td colspan="4" style="text-align:center;color:var(--text-tertiary)">{{ $t('workbench.member.noTasks') }}</td></tr>
                  </tbody>
                </table>
              </div>
            </div>
          </div>

          <div class="workbench-section">
            <div class="workbench-section-title">{{ $t('workbench.member.recentTraining') }}</div>
            <div class="card-flat">
              <div class="card-body">
                <div v-for="tr in trainings" :key="tr.id" style="padding:8px 0;border-bottom:1px solid var(--border-color)">
                  <div style="font-weight:500">{{ tr.name }}</div>
                  <div style="font-size:var(--text-sm);color:var(--text-tertiary)">
                    {{ $t('workbench.member.progressLabel') }}: {{ tr.progress }}% · {{ $t('workbench.member.duePrefix') }} {{ tr.dueDate }}
                  </div>
                  <div class="progress-bar" style="margin-top:4px"><div class="progress-fill" :style="{ width: tr.progress + '%' }"></div></div>
                </div>
                <div v-if="!trainings.length" style="padding:16px;text-align:center;color:var(--text-tertiary)">{{ $t('workbench.member.noTraining') }}</div>
              </div>
            </div>
          </div>
        </div>

        <div>
          <div class="workbench-section">
            <div class="workbench-section-title">{{ $t('workbench.member.todayTodos') }}</div>
            <div class="card-flat">
              <div class="card-body">
                <div v-for="todo in todayTodos" :key="todo.id" style="padding:8px 0;border-bottom:1px solid var(--border-color);display:flex;justify-content:space-between;align-items:center">
                  <span style="font-weight:500">{{ todo.title }}</span>
                  <span class="badge badge-info">{{ todo.time }}</span>
                </div>
                <div v-if="!todayTodos.length" style="padding:16px;text-align:center;color:var(--text-tertiary)">{{ $t('workbench.member.noTodayTodos') }}</div>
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
import { useI18n } from 'vue-i18n'
import { useAppStore, api } from '@/stores/app'
import { useDataStore } from '@/stores/data'

const { t, locale } = useI18n()
const appStore = useAppStore()
const dataStore = useDataStore()
const loading = ref(true)
const myTasks = ref([])
const todos = ref([])
const trainings = ref([])

const todayTodos = computed(() => {
  const today = new Date().toISOString().slice(0, 10)
  return todos.value.filter(x => x.date === today).slice(0, 10)
})
const weeklyHours = computed(() => myTasks.value.reduce((s, x) => s + (x.hours || 0), 0))
const trainingProgress = computed(() => {
  if (!trainings.value.length) return 0
  return Math.round(trainings.value.reduce((s, x) => s + x.progress, 0) / trainings.value.length)
})

onMounted(async () => {
  try {
    const [taskRes, todoRes] = await Promise.all([api.get('/action-tasks'), api.get('/todos')])
    myTasks.value = taskRes.data || []
    todos.value = todoRes.data || []
    trainings.value = (todoRes.data || []).filter(x => x.type === 'training') || []
  } catch { /* 使用空数据 */ } finally {
    loading.value = false
  }
})

function formatAmount(n) {
  const v = Number(n || 0)
  if (v >= 10000) {
    return String(locale.value).startsWith('zh')
      ? (v / 10000).toFixed(1) + t('workbench.exec.unitWan')
      : (v / 1000).toFixed(0) + 'K'
  }
  return v?.toLocaleString() || '0'
}
</script>
