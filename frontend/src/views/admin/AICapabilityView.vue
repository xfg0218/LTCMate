<template>
  <!-- AI 能力矩阵总览页面 -->
  <div class="ai-capability-view">
    <div class="page-header">
      <h2>{{ $t('ai.capabilityTitle') }}</h2>
    </div>

    <!-- AI 能力矩阵卡片网格 -->
    <div class="capability-grid">
      <div v-for="cap in capabilities" :key="cap.nameKey" class="capability-card" :class="cap.status">
        <div class="cap-icon">{{ cap.icon }}</div>
        <div class="cap-info">
          <h3>{{ $t(cap.nameKey) }}</h3>
          <p>{{ $t(cap.descKey) }}</p>
          <span class="cap-status" :class="cap.status">{{ cap.status === 'active' ? $t('ai.statusActive') : $t('ai.statusInactive') }}</span>
        </div>
        <div class="cap-stats" v-if="cap.stats">
          <span>{{ $t('ai.capabilityView.calls', { count: cap.stats.calls }) }}</span>
          <span>{{ $t('ai.capabilityView.successRate', { rate: cap.stats.successRate }) }}</span>
        </div>
      </div>
    </div>

    <!-- AI 任务历史 -->
    <div class="section">
      <h3>{{ $t('ai.taskHistory') }}</h3>
      <div class="filter-bar">
        <select v-model="taskFilter.type" @change="fetchTasks">
          <option value="">{{ $t('ai.taskType') }}</option>
          <option v-for="type in taskTypes" :key="type" :value="type">{{ $t('ai.capabilityView.taskTypes.' + type) }}</option>
        </select>
        <select v-model="taskFilter.status" @change="fetchTasks">
          <option value="">{{ $t('ai.taskStatus') }}</option>
          <option value="completed">{{ $t('ai.completed') }}</option>
          <option value="failed">{{ $t('ai.failed') }}</option>
          <option value="processing">{{ $t('ai.processing') }}</option>
        </select>
      </div>
      <table class="data-table">
        <thead>
          <tr>
            <th>{{ $t('ai.taskType') }}</th>
            <th>{{ $t('ai.taskTitle') }}</th>
            <th>{{ $t('ai.provider') }}</th>
            <th>{{ $t('ai.tokens') }}</th>
            <th>{{ $t('ai.duration') }}</th>
            <th>{{ $t('ai.status') }}</th>
            <th>{{ $t('ai.createdAt') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="task in aiTasks" :key="task.id">
            <td><span class="badge">{{ taskTypes.includes(task.taskType) ? $t('ai.capabilityView.taskTypes.' + task.taskType) : task.taskType }}</span></td>
            <td>{{ task.title }}</td>
            <td>{{ task.provider }} / {{ task.model }}</td>
            <td>{{ task.tokensUsed }}</td>
            <td>{{ $t('ai.capabilityView.durationMs', { duration: task.durationMs }) }}</td>
            <td><span class="status-badge" :class="task.status">{{ taskStatusKeys[task.status] ? $t(taskStatusKeys[task.status]) : task.status }}</span></td>
            <td>{{ task.createdAt }}</td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- AI 使用统计 -->
    <div class="section">
      <h3>{{ $t('ai.usageStats') }}</h3>
      <div class="stats-cards">
        <div class="stat-card">
          <div class="stat-value">{{ totalCalls }}</div>
          <div class="stat-label">{{ $t('ai.totalTasks') }}</div>
        </div>
        <div class="stat-card">
          <div class="stat-value">{{ successRate }}%</div>
          <div class="stat-label">{{ $t('ai.successRate') }}</div>
        </div>
        <div class="stat-card">
          <div class="stat-value">{{ totalTokens }}</div>
          <div class="stat-label">{{ $t('ai.tokensUsed') }}</div>
        </div>
        <div class="stat-card">
          <div class="stat-value">{{ $t('ai.capabilityView.durationMs', { duration: avgDuration }) }}</div>
          <div class="stat-label">{{ $t('ai.avgDuration') }}</div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useDataStore } from '@/stores/data'

// 数据存储
const store = useDataStore()
const aiTasks = ref([])
const taskFilter = ref({ type: '', status: '' })

// AI 能力矩阵配置
const capabilities = ref([
  { nameKey: 'ai.knowledgeQA', descKey: 'ai.knowledgeQADesc', icon: '💡', status: 'active', stats: { calls: 0, successRate: 0 } },
  { nameKey: 'ai.classifyTicket', descKey: 'ai.classifyTicketDesc', icon: '🎫', status: 'active', stats: { calls: 0, successRate: 0 } },
  { nameKey: 'ai.autoSchedule', descKey: 'ai.autoScheduleDesc', icon: '📅', status: 'active', stats: { calls: 0, successRate: 0 } },
  { nameKey: 'ai.collectionScript', descKey: 'ai.collectionScriptDesc', icon: '📞', status: 'active', stats: { calls: 0, successRate: 0 } },
  { nameKey: 'ai.predictBadDebt', descKey: 'ai.predictBadDebtDesc', icon: '💰', status: 'active', stats: { calls: 0, successRate: 0 } },
  { nameKey: 'ai.predictChurn', descKey: 'ai.predictChurnDesc', icon: '📉', status: 'active', stats: { calls: 0, successRate: 0 } },
  { nameKey: 'ai.predictCLV', descKey: 'ai.predictCLVDesc', icon: '📈', status: 'active', stats: { calls: 0, successRate: 0 } },
])

// 任务类型列表
const taskTypes = ['bid_gen', 'report_gen', 'contract_review', 'risk_predict', 'scheduling', 'ticket_classify', 'knowledge_qa', 'lead_scoring', 'nurture_content', 'collection_script', 'bad_debt_predict', 'churn_predict', 'clv_predict', 'case_gen', 'order_check', 'impact_analysis', 'tax_validate']
const taskStatusKeys = { pending: 'ai.pending', processing: 'ai.processing', completed: 'ai.completed', failed: 'ai.failed' }

// 统计计算属性
const totalCalls = computed(() => aiTasks.value.length)
const successRate = computed(() => {
  if (!aiTasks.value.length) return 0
  const completed = aiTasks.value.filter(t => t.status === 'completed').length
  return Math.round(completed / aiTasks.value.length * 100)
})
const totalTokens = computed(() => aiTasks.value.reduce((sum, t) => sum + (t.tokensUsed || 0), 0))
const avgDuration = computed(() => {
  if (!aiTasks.value.length) return 0
  return Math.round(aiTasks.value.reduce((sum, t) => sum + (t.durationMs || 0), 0) / aiTasks.value.length)
})

// 获取 AI 任务列表
async function fetchTasks() {
  try {
    const params = new URLSearchParams()
    if (taskFilter.value.type) params.set('taskType', taskFilter.value.type)
    if (taskFilter.value.status) params.set('status', taskFilter.value.status)
    const data = await store.fetchAITasks(Object.fromEntries(params))
    aiTasks.value = data || []
  } catch (e) { console.error(e) }
}

onMounted(fetchTasks)
</script>

<style scoped>
.ai-capability-view { padding: 20px; }
.page-header { margin-bottom: 20px; }
/* 能力矩阵网格布局 */
.capability-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(280px, 1fr)); gap: 16px; margin-bottom: 24px; }
.capability-card { background: var(--card-bg, #fff); border: 1px solid var(--border-color, #e5e7eb); border-radius: 8px; padding: 16px; display: flex; gap: 12px; align-items: flex-start; }
.cap-icon { font-size: 24px; }
.cap-info h3 { margin: 0 0 4px; font-size: 14px; }
.cap-info p { margin: 0 0 8px; font-size: 12px; color: var(--text-secondary, #6b7280); }
.cap-status { font-size: 11px; padding: 2px 8px; border-radius: 10px; }
.cap-status.active { background: #d1fae5; color: #065f46; }
.cap-status.inactive { background: #fee2e2; color: #991b1b; }
/* 区段样式 */
.section { margin-bottom: 24px; }
.section h3 { margin-bottom: 12px; }
.filter-bar { display: flex; gap: 8px; margin-bottom: 12px; }
.filter-bar select { padding: 6px 12px; border: 1px solid var(--border-color, #e5e7eb); border-radius: 6px; }
/* 数据表格 */
.data-table { width: 100%; border-collapse: collapse; }
.data-table th, .data-table td { padding: 8px 12px; text-align: left; border-bottom: 1px solid var(--border-color, #e5e7eb); font-size: 13px; }
.data-table th { background: var(--bg-secondary, #f9fafb); font-weight: 600; }
.badge { background: var(--bg-secondary, #f3f4f6); padding: 2px 8px; border-radius: 4px; font-size: 11px; }
.status-badge { padding: 2px 8px; border-radius: 10px; font-size: 11px; }
.status-badge.completed { background: #d1fae5; color: #065f46; }
.status-badge.failed { background: #fee2e2; color: #991b1b; }
.status-badge.processing { background: #fef3c7; color: #92400e; }
/* 统计卡片 */
.stats-cards { display: grid; grid-template-columns: repeat(4, 1fr); gap: 16px; }
.stat-card { background: var(--card-bg, #fff); border: 1px solid var(--border-color, #e5e7eb); border-radius: 8px; padding: 16px; text-align: center; }
.stat-value { font-size: 24px; font-weight: 700; color: var(--primary, #4f46e5); }
.stat-label { font-size: 12px; color: var(--text-secondary, #6b7280); margin-top: 4px; }
</style>
