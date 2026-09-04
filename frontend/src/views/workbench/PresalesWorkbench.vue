<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ $t('workbench.presales.title') }}</h1>
        <p class="page-subtitle">{{ $t('workbench.subtitle', { name: appStore.userName }) }}</p>
      </div>
      <div class="page-actions">
        <button class="btn btn-primary" @click="$router.push('/opportunities')">查看商机</button>
      </div>
    </div>

    <div v-if="loading" style="text-align:center;padding:60px;color:var(--text-tertiary)">
      <div style="font-size:24px;margin-bottom:8px">...</div>
      <div>加载中...</div>
    </div>

    <template v-else>
      <!-- Stats Row -->
      <div class="workbench-grid">
        <div class="stat-card">
          <div class="stat-label">{{ $t('workbench.presales.myTasks') }}</div>
          <div class="stat-value">{{ myTasks.length }}</div>
          <div class="stat-change down">{{ pendingTasks.length }} 待处理</div>
        </div>
        <div class="stat-card accent">
          <div class="stat-label">{{ $t('workbench.presales.pendingSupport') }}</div>
          <div class="stat-value">{{ pendingSupport.length }}</div>
          <div class="stat-change down">需要售前支持</div>
        </div>
        <div class="stat-card info">
          <div class="stat-label">方案通过率</div>
          <div class="stat-value">{{ solutionPassRate }}%</div>
          <div class="stat-change up">本月</div>
        </div>
        <div class="stat-card danger">
          <div class="stat-label">平均响应时间</div>
          <div class="stat-value">{{ avgResponseTime }}h</div>
          <div class="stat-change" :class="avgResponseTime <= 24 ? 'up' : 'down'">目标 ≤24h</div>
        </div>
      </div>

      <!-- Main Content -->
      <div class="workbench-main">
        <div>
          <!-- Pending Support Opportunities -->
          <div class="workbench-section">
            <div class="workbench-section-title">
              {{ $t('workbench.presales.pendingSupport') }}
              <button class="btn-ghost btn-sm" @click="$router.push('/opportunities')">查看全部 →</button>
            </div>
            <div class="card-flat">
              <div class="card-body">
                <table class="table">
                  <thead>
                    <tr>
                      <th>商机名称</th>
                      <th>客户</th>
                      <th>金额</th>
                      <th>阶段</th>
                      <th>售前状态</th>
                      <th>操作</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr v-for="opp in pendingSupport" :key="opp.id">
                      <td class="table-link" @click="$router.push(`/opportunities/${opp.id}`)">{{ opp.name }}</td>
                      <td>{{ opp.customerName }}</td>
                      <td>¥{{ formatAmount(opp.amount) }}</td>
                      <td><span class="badge badge-info">{{ opp.stageName }}</span></td>
                      <td><span class="badge badge-warning">{{ opp.presalesStatus || '待分配' }}</span></td>
                      <td>
                        <button class="btn btn-sm btn-outline" @click="$router.push(`/opportunities/${opp.id}`)">查看</button>
                      </td>
                    </tr>
                  </tbody>
                </table>
                <div v-if="!pendingSupport.length" style="padding:40px;text-align:center;color:var(--text-tertiary)">
                  暂无待支持商机
                </div>
              </div>
            </div>
          </div>

          <!-- Recent Solutions -->
          <div class="workbench-section">
            <div class="workbench-section-title">
              {{ $t('workbench.presales.recentSolutions') }}
              <button class="btn-ghost btn-sm" @click="$router.push('/knowledge')">方案库 →</button>
            </div>
            <div class="card-flat">
              <div class="card-body">
                <div class="solution-list">
                  <div v-for="sol in recentSolutions" :key="sol.id" class="solution-item" @click="$router.push(`/knowledge/${sol.id}`)">
                    <div class="solution-icon">📄</div>
                    <div class="solution-body">
                      <div class="solution-title">{{ sol.title }}</div>
                      <div class="solution-meta">{{ sol.customerName }} · {{ sol.createdAt }}</div>
                    </div>
                    <div class="solution-status" :class="sol.status">{{ sol.statusText }}</div>
                  </div>
                  <div v-if="!recentSolutions.length" style="padding:40px;text-align:center;color:var(--text-tertiary)">
                    暂无方案记录
                  </div>
                </div>
              </div>
            </div>
          </div>
        </div>

        <!-- Right Sidebar -->
        <div>
          <!-- My Tasks -->
          <div class="card">
            <div class="card-header">
              <h3>{{ $t('workbench.presales.myTasks') }}</h3>
              <span class="badge badge-primary badge-dot">{{ pendingTasks.length }}</span>
            </div>
            <div class="card-body">
              <div class="todo-list">
                <div v-for="task in myTasks" :key="task.id" class="todo-item" :class="{ done: task.done }" @click="toggleTask(task)">
                  <div class="todo-check"></div>
                  <span class="todo-text">{{ task.text }}</span>
                  <span class="todo-due" :class="{ overdue: task.overdue }">{{ task.due }}</span>
                </div>
                <div v-if="!myTasks.length" style="padding:16px;text-align:center;color:var(--text-tertiary)">暂无任务</div>
              </div>
            </div>
          </div>

          <!-- Solution Search -->
          <div class="card" style="margin-top: var(--sp-4)">
            <div class="card-header">
              <h3>{{ $t('workbench.presales.solutionSearch') }}</h3>
            </div>
            <div class="card-body">
              <div class="search-box">
                <input v-model="searchQuery" type="text" placeholder="搜索方案素材..." class="search-input" @keyup.enter="doSearch" />
                <button class="btn btn-primary btn-sm" @click="doSearch">搜索</button>
              </div>
              <div v-if="searchResults.length" class="search-results">
                <div v-for="r in searchResults" :key="r.id" class="search-result-item" @click="$router.push(`/knowledge/${r.id}`)">
                  {{ r.title }}
                </div>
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
import { useAppStore } from '@/stores/app'
import { useDataStore } from '@/stores/data'
import { useToast } from '@/composables/useToast'

const appStore = useAppStore()
const dataStore = useDataStore()
const toast = useToast()
const loading = ref(true)
const searchQuery = ref('')
const searchResults = ref([])

const myTasks = computed(() => dataStore.todos.filter(t => t.type === 'presales' || !t.type).slice(0, 8))
const pendingTasks = computed(() => myTasks.value.filter(t => !t.done))
const pendingSupport = computed(() => {
  return dataStore.opportunities
    .filter(o => ['qualification', 'proposal'].includes(o.stage))
    .slice(0, 5)
    .map(o => ({
      ...o,
      stageName: { qualification: '确认', proposal: '方案' }[o.stage] || o.stage,
      presalesStatus: o.presalesStatus || '待分配'
    }))
})
const solutionPassRate = computed(() => 75) // Mock data
const avgResponseTime = computed(() => 18) // Mock data
const recentSolutions = computed(() => {
  return dataStore.activities
    .filter(a => a.type === 'solution')
    .slice(0, 5)
    .map(a => ({
      id: a.id,
      title: a.text,
      customerName: a.customerName || '未知客户',
      createdAt: a.time,
      status: 'approved',
      statusText: '已通过'
    }))
})

onMounted(async () => {
  try {
    await dataStore.fetchAll()
  } catch (e) {
    toast.error('加载数据失败')
  } finally {
    loading.value = false
  }
})

function toggleTask(task) {
  dataStore.toggleTodo(task.id)
}

function doSearch() {
  if (!searchQuery.value.trim()) return
  // Mock search - in real implementation, this would call an API
  searchResults.value = [
    { id: 1, title: `与"${searchQuery.value}"相关的方案 1` },
    { id: 2, title: `与"${searchQuery.value}"相关的方案 2` },
  ]
}

function formatAmount(val) {
  if (val >= 10000) return (val / 10000).toFixed(1) + '万'
  return Math.round(val).toLocaleString()
}
</script>

<style scoped>
.solution-list {
  display: flex;
  flex-direction: column;
  gap: var(--sp-2);
}
.solution-item {
  display: flex;
  align-items: center;
  gap: var(--sp-3);
  padding: var(--sp-3);
  background: var(--bg-secondary);
  border-radius: var(--radius-md);
  cursor: pointer;
  transition: all 0.2s;
}
.solution-item:hover {
  background: var(--bg-tertiary);
}
.solution-icon {
  font-size: 24px;
}
.solution-body {
  flex: 1;
}
.solution-title {
  font-weight: 500;
  margin-bottom: 2px;
}
.solution-meta {
  font-size: var(--text-xs);
  color: var(--text-tertiary);
}
.solution-status {
  padding: 2px 8px;
  border-radius: var(--radius-sm);
  font-size: var(--text-xs);
}
.solution-status.approved {
  background: var(--success-bg);
  color: var(--success-color);
}
.search-box {
  display: flex;
  gap: var(--sp-2);
}
.search-input {
  flex: 1;
  padding: var(--sp-2) var(--sp-3);
  border: 1px solid var(--border-color);
  border-radius: var(--radius-md);
  background: var(--bg-primary);
  color: var(--text-primary);
}
.search-results {
  margin-top: var(--sp-3);
  display: flex;
  flex-direction: column;
  gap: var(--sp-2);
}
.search-result-item {
  padding: var(--sp-2);
  background: var(--bg-secondary);
  border-radius: var(--radius-sm);
  cursor: pointer;
  font-size: var(--text-sm);
}
.search-result-item:hover {
  background: var(--bg-tertiary);
}
</style>
