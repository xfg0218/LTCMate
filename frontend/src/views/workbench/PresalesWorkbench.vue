<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ $t('workbench.presales.title') }}</h1>
        <p class="page-subtitle">{{ $t('workbench.subtitle', { name: appStore.userName }) }}</p>
      </div>
      <div class="page-actions">
        <button class="btn btn-primary" @click="$router.push('/opportunities')">{{ $t('workbench.presales.viewOpportunities') }}</button>
      </div>
    </div>

    <div v-if="loading" style="text-align:center;padding:60px;color:var(--text-tertiary)">
      <div style="font-size:24px;margin-bottom:8px">...</div>
      <div>{{ $t('common.loading') }}</div>
    </div>

    <template v-else>
      <!-- Stats Row -->
      <div class="workbench-grid">
        <div class="stat-card">
          <div class="stat-label">{{ $t('workbench.presales.myTasks') }}</div>
          <div class="stat-value">{{ myTasks.length }}</div>
          <div class="stat-change down">{{ $t('workbench.presales.pendingCount', { n: pendingTasks.length }) }}</div>
        </div>
        <div class="stat-card accent">
          <div class="stat-label">{{ $t('workbench.presales.pendingSupport') }}</div>
          <div class="stat-value">{{ pendingSupport.length }}</div>
          <div class="stat-change down">{{ $t('workbench.presales.needSupport') }}</div>
        </div>
        <div class="stat-card info">
          <div class="stat-label">{{ $t('workbench.presales.passRate') }}</div>
          <div class="stat-value">{{ solutionPassRate }}%</div>
          <div class="stat-change up">{{ $t('workbench.presales.thisMonth') }}</div>
        </div>
        <div class="stat-card danger">
          <div class="stat-label">{{ $t('workbench.presales.avgResponse') }}</div>
          <div class="stat-value">{{ avgResponseTime }}h</div>
          <div class="stat-change" :class="avgResponseTime <= 24 ? 'up' : 'down'">{{ $t('workbench.presales.target24h') }}</div>
        </div>
      </div>

      <!-- Main Content -->
      <div class="workbench-main">
        <div>
          <!-- Pending Support Opportunities -->
          <div class="workbench-section">
            <div class="workbench-section-title">
              {{ $t('workbench.presales.pendingSupport') }}
              <button class="btn-ghost btn-sm" @click="$router.push('/opportunities')">{{ $t('common.viewAll') }} →</button>
            </div>
            <div class="card-flat">
              <div class="card-body">
                <table class="table">
                  <thead>
                    <tr>
                      <th>{{ $t('workbench.presales.colOppName') }}</th>
                      <th>{{ $t('workbench.presales.colCustomer') }}</th>
                      <th>{{ $t('workbench.presales.colAmount') }}</th>
                      <th>{{ $t('workbench.presales.colStage') }}</th>
                      <th>{{ $t('workbench.presales.colPresalesStatus') }}</th>
                      <th>{{ $t('common.actions') }}</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr v-for="opp in pendingSupport" :key="opp.id">
                      <td class="table-link" @click="$router.push(`/opportunities/${opp.id}`)">{{ opp.name }}</td>
                      <td>{{ opp.customerName }}</td>
                      <td>¥{{ formatAmount(opp.amount) }}</td>
                      <td><span class="badge badge-info">{{ opp.stageName }}</span></td>
                      <td><span class="badge badge-warning">{{ opp.presalesStatus || $t('workbench.presales.statusUnassigned') }}</span></td>
                      <td>
                        <button class="btn btn-sm btn-outline" @click="$router.push(`/opportunities/${opp.id}`)">{{ $t('common.view') }}</button>
                      </td>
                    </tr>
                  </tbody>
                </table>
                <div v-if="!pendingSupport.length" style="padding:40px;text-align:center;color:var(--text-tertiary)">
                  {{ $t('workbench.presales.noPendingSupport') }}
                </div>
              </div>
            </div>
          </div>

          <!-- Recent Solutions -->
          <div class="workbench-section">
            <div class="workbench-section-title">
              {{ $t('workbench.presales.recentSolutions') }}
              <button class="btn-ghost btn-sm" @click="$router.push('/knowledge')">{{ $t('workbench.presales.solutionLibrary') }} →</button>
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
                    {{ $t('workbench.presales.noSolutions') }}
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
                <div v-if="!myTasks.length" style="padding:16px;text-align:center;color:var(--text-tertiary)">{{ $t('workbench.presales.noTasks') }}</div>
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
                <input v-model="searchQuery" type="text" :placeholder="$t('workbench.presales.searchPlaceholder')" class="search-input" @keyup.enter="doSearch" />
                <button class="btn btn-primary btn-sm" @click="doSearch">{{ $t('workbench.presales.searchBtn') }}</button>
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
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { useDataStore } from '@/stores/data'
import { useToast } from '@/composables/useToast'

const { t, locale } = useI18n()
const appStore = useAppStore()
const dataStore = useDataStore()
const toast = useToast()
const loading = ref(true)
const searchQuery = ref('')
const searchResults = ref([])

const myTasks = computed(() => dataStore.todos.filter(todo => todo.type === 'presales' || !todo.type).slice(0, 8))
const pendingTasks = computed(() => myTasks.value.filter(todo => !todo.done))
const pendingSupport = computed(() => {
  return dataStore.opportunities
    .filter(o => ['qualification', 'proposal'].includes(o.stage))
    .slice(0, 5)
    .map(o => ({
      ...o,
      stageName: { qualification: t('opportunity.stage_qualification'), proposal: t('opportunity.stage_proposal') }[o.stage] || o.stage,
      presalesStatus: o.presalesStatus || t('workbench.presales.statusUnassigned')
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
      customerName: a.customerName || t('workbench.presales.unknownCustomer'),
      createdAt: a.time,
      status: 'approved',
      statusText: t('approval.approved')
    }))
})

onMounted(async () => {
  try {
    await dataStore.ensure(['activities', 'opportunities', 'todos'])
  } catch (e) {
    toast.error(t('common.loadFailed'))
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
    { id: 1, title: t('workbench.presales.searchResultMock', { q: searchQuery.value, n: 1 }) },
    { id: 2, title: t('workbench.presales.searchResultMock', { q: searchQuery.value, n: 2 }) },
  ]
}

function formatAmount(val) {
  if (val >= 10000) {
    return String(locale.value).startsWith('zh')
      ? (val / 10000).toFixed(1) + t('workbench.exec.unitWan')
      : (val / 1000).toFixed(0) + 'K'
  }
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
