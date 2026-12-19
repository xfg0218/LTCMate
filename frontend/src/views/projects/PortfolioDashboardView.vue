<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ $t('portfolio.boardTitle') }}</h1>
        <p class="page-subtitle">{{ $t('portfolio.subtitle') }}</p>
      </div>
      <div class="page-actions">
        <button class="btn btn-outline" @click="loadData">{{ $t('portfolio.refreshData') }}</button>
      </div>
    </div>

    <div v-if="loading" style="text-align:center;padding:60px;color:var(--text-tertiary)">
      <div style="font-size:24px;margin-bottom:8px">...</div>
      <div>{{ $t('common.loading') }}</div>
    </div>

    <template v-else>
      <!-- KPI 行 -->
      <div class="kpi-grid">
        <div class="stat-card">
          <div class="stat-label">{{ $t('portfolio.activeProjects') }}</div>
          <div class="stat-value">{{ activeCount }}</div>
          <div class="stat-change up">{{ $t('portfolio.totalProjects', { n: projects.length }) }}</div>
        </div>
        <div class="stat-card accent">
          <div class="stat-label">{{ $t('portfolio.totalBudget') }}</div>
          <div class="stat-value">¥{{ formatNum(totalBudget) }}</div>
          <div class="stat-change">{{ $t('portfolio.actualCost') }} ¥{{ formatNum(totalActualCost) }}</div>
        </div>
        <div class="stat-card info">
          <div class="stat-label">{{ $t('portfolio.avgProgress') }}</div>
          <div class="stat-value">{{ avgProgress }}%</div>
          <div class="progress-bar-wrap">
            <div class="progress-bar"><div class="progress-fill" :style="{ width: avgProgress + '%' }"></div></div>
          </div>
        </div>
        <div class="stat-card danger">
          <div class="stat-label">{{ $t('portfolio.riskProjects') }}</div>
          <div class="stat-value" :style="{ color: riskCount > 0 ? 'var(--danger)' : 'var(--success)' }">{{ riskCount }}</div>
          <div class="stat-change" :class="riskCount > 0 ? 'down' : 'up'">{{ $t('portfolio.needsAttention') }}</div>
        </div>
      </div>

      <!-- 项目健康度矩阵 -->
      <div class="card-flat" style="margin-top:20px">
        <h3 class="card-title">{{ $t('portfolio.healthMatrix') }}</h3>
        <div class="table-wrap" style="border:none">
          <table class="table">
            <thead>
              <tr>
                <th>{{ $t('project.projectName') }}</th>
                <th>{{ $t('project.progress') }}</th>
                <th>{{ $t('project.health') }}</th>
                <th>{{ $t('portfolio.riskLevel') }}</th>
                <th>{{ $t('common.status') }}</th>
                <th>{{ $t('portfolio.budgetUsage') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="p in projects" :key="p.id">
                <td>
                  <router-link :to="`/projects/${p.id}`" class="table-link">{{ p.name }}</router-link>
                </td>
                <td>
                  <div class="progress-cell">
                    <div class="progress-bar"><div class="progress-fill" :style="{ width: (p.progressPct || 0) + '%' }"></div></div>
                    <span class="pct-text">{{ p.progressPct || 0 }}%</span>
                  </div>
                </td>
                <td>
                  <span class="health-score" :class="healthClassOf(p.healthStatus)">{{ p.healthStatus ? $t('pl.health.' + p.healthStatus) : '-' }}</span>
                </td>
                <td>
                  <span class="badge" :class="riskBadgeClass(p.healthStatus)">{{ riskLabel(p.healthStatus) }}</span>
                </td>
                <td>
                  <span class="badge" :class="statusBadgeClass(p.status)">{{ statusLabel(p.status) }}</span>
                </td>
                <td>
                  <span class="budget-text">{{ budgetUsage(p) }}</span>
                </td>
              </tr>
              <tr v-if="projects.length === 0">
                <td colspan="6" style="text-align:center;padding:40px;color:var(--text-tertiary)">{{ $t('portfolio.noProjects') }}</td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <!-- 风险项目列表 -->
      <div class="card-flat" style="margin-top:20px">
        <h3 class="card-title">{{ $t('portfolio.riskList') }}</h3>
        <div v-if="riskProjects.length === 0" class="empty-hint">{{ $t('portfolio.noRiskProjects') }}</div>
        <div v-else class="risk-grid">
          <div v-for="p in riskProjects" :key="p.id" class="risk-card" @click="$router.push(`/projects/${p.id}`)">
            <div class="risk-card-header">
              <span class="risk-card-name">{{ p.name }}</span>
              <span class="health-score small" :class="healthClassOf(p.healthStatus)">{{ p.healthStatus ? $t('pl.health.' + p.healthStatus) : '-' }}</span>
            </div>
            <div class="risk-card-body">
              <div class="risk-field">
                <span class="risk-field-label">{{ $t('portfolio.owner') }}</span>
                <span class="risk-field-value">{{ p.projectManager || '-' }}</span>
              </div>
              <div class="risk-field">
                <span class="risk-field-label">{{ $t('portfolio.riskLevel') }}</span>
                <span class="badge" :class="riskBadgeClass(p.healthStatus)">{{ riskLabel(p.healthStatus) }}</span>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- 里程碑到期分布 -->
      <div class="card-flat" style="margin-top:20px">
        <h3 class="card-title">{{ $t('portfolio.milestoneDistribution') }}</h3>
        <div v-if="milestoneMonths.length === 0" class="empty-hint">{{ $t('portfolio.noMilestones') }}</div>
        <div v-else class="bar-chart">
          <div v-for="m in milestoneMonths" :key="m.label" class="bar-item">
            <div class="bar-label">{{ m.label }}</div>
            <div class="bar-track">
              <div class="bar-fill" :style="{ height: barHeight(m.count) + '%' }">
                <span class="bar-count">{{ m.count }}</span>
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
import { api } from '@/stores/app'
import { healthClassOf, isRiskProject, milestoneDateOf } from '@/utils/portfolio'

const { t, locale } = useI18n()
const loading = ref(true)
const projects = ref([])
const milestones = ref([])

// ── KPI 计算 ──
// 活跃项目：后端状态机中的执行态（planning/in_progress/accepting/closing）
const activeCount = computed(() =>
  projects.value.filter(p => ['planning', 'in_progress', 'accepting', 'closing'].includes(p.status)).length
)
const totalBudget = computed(() =>
  projects.value.reduce((s, p) => s + (p.budgetAmount || p.budget || 0), 0)
)
const totalActualCost = computed(() =>
  projects.value.reduce((s, p) => s + (p.actualCost || 0), 0)
)
const avgProgress = computed(() => {
  if (!projects.value.length) return 0
  const sum = projects.value.reduce((s, p) => s + (p.progressPct || p.progress || 0), 0)
  return Math.round(sum / projects.value.length)
})
const riskCount = computed(() => riskProjects.value.length)

// 风险项目：健康度黄/红（#11：Project 无数值 healthScore/riskLevel 字段）
const riskProjects = computed(() => projects.value.filter(isRiskProject))

// ── 里程碑按月分组 ──
const milestoneMonths = computed(() => {
  const now = new Date()
  const months = []
  for (let i = 0; i < 6; i++) {
    const d = new Date(now.getFullYear(), now.getMonth() + i, 1)
    const key = `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}`
    const label = t('portfolio.monthLabel', { m: d.getMonth() + 1 })
    months.push({ key, label, count: 0 })
  }
  for (const ms of milestones.value) {
    const date = milestoneDateOf(ms)
    if (!date) continue
    const d = new Date(date)
    const key = `${d.getFullYear()}-${String(d.getMonth() + 1).padStart(2, '0')}`
    const m = months.find(m => m.key === key)
    if (m) m.count++
  }
  return months
})

const maxMilestoneCount = computed(() =>
  Math.max(...milestoneMonths.value.map(m => m.count), 1)
)

function barHeight(count) {
  return Math.max((count / maxMilestoneCount.value) * 100, count > 0 ? 8 : 0)
}

// ── 辅助函数 ──
function formatNum(n) {
  if (n >= 10000) return t('portfolio.wanAmount', { value: (n / (locale.value === 'zh-CN' ? 10000 : 1000)).toFixed(1) })
  return n.toLocaleString()
}

// 风险等级由健康状态推导：red→高、yellow→中、green→低
function riskLabel(healthStatus) {
  const keys = { green: 'riskLow', yellow: 'riskMedium', red: 'riskHigh' }
  return keys[healthStatus] ? t('portfolio.' + keys[healthStatus]) : '-'
}

function riskBadgeClass(healthStatus) {
  return { green: 'badge-success', yellow: 'badge-warning', red: 'badge-danger' }[healthStatus] || 'badge-neutral'
}

// 状态文案与后端项目状态机对齐（draft/pending_initiation/initiated/planning/
// in_progress/accepting/closing/closed/on_hold/canceled）
function statusLabel(s) {
  const keys = {
    draft: 'status_draft', pending_initiation: 'status_pending_initiation', initiated: 'status_initiated',
    planning: 'status_planning', in_progress: 'status_in_progress', accepting: 'status_accepting',
    closing: 'status_closing', closed: 'status_closed', on_hold: 'status_on_hold', canceled: 'status_canceled'
  }
  return keys[s] ? t('project.' + keys[s]) : s
}

function statusBadgeClass(s) {
  return {
    draft: 'badge-neutral', pending_initiation: 'badge-warning', initiated: 'badge-primary',
    planning: 'badge-info', in_progress: 'badge-info', accepting: 'badge-info',
    closing: 'badge-warning', closed: 'badge-success', on_hold: 'badge-warning', canceled: 'badge-danger'
  }[s] || 'badge-neutral'
}

function budgetUsage(p) {
  const budget = p.budgetAmount || p.budget || 0
  const actual = p.actualCost || 0
  if (!budget) return '-'
  const pct = Math.round((actual / budget) * 100)
  return `${pct}%`
}

// ── 数据加载 ──
async function loadData() {
  loading.value = true
  try {
    const res = await api.get('/projects')
    const data = res.data?.data || res.data || (Array.isArray(res) ? res : [])
    projects.value = Array.isArray(data) ? data : []

    // P2 性能修复：里程碑改为一次批量请求（原逐项目 N+1 并发，
    // 87 个项目在共享高延迟库下产生数十秒加载）
    try {
      const msRes = await api.get('/project-milestones')
      const msData = msRes.data?.data || msRes.data || []
      milestones.value = Array.isArray(msData) ? msData : []
    } catch (e) {
      console.warn('Failed to batch load milestones:', e)
      milestones.value = []
    }
  } catch (e) {
    console.error('Failed to load portfolio data:', e)
  } finally {
    loading.value = false
  }
}

onMounted(loadData)
</script>

<style scoped>
/* KPI 网格 */
.kpi-grid {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 16px;
}

.progress-bar-wrap {
  margin-top: 8px;
}

/* 进度条 */
.progress-cell {
  display: flex;
  align-items: center;
  gap: 8px;
}
.progress-bar {
  width: 100px;
  height: 6px;
  background: var(--bg-secondary, #f3f4f6);
  border-radius: 3px;
  overflow: hidden;
  flex-shrink: 0;
}
.progress-fill {
  height: 100%;
  background: var(--primary, #0e7c66);
  border-radius: 3px;
  transition: width 0.3s;
}
.pct-text {
  font-size: 12px;
  color: var(--text-secondary, #6b7280);
  white-space: nowrap;
}

/* 健康度分数 */
.health-score {
  display: inline-block;
  min-width: 36px;
  padding: 2px 8px;
  border-radius: 12px;
  font-size: 13px;
  font-weight: 600;
  text-align: center;
}
.health-score.small {
  font-size: 12px;
  min-width: 30px;
  padding: 1px 6px;
}
.health-green {
  background: color-mix(in srgb, #22c55e 15%, transparent);
  color: #16a34a;
}
.health-yellow {
  background: color-mix(in srgb, #f59e0b 15%, transparent);
  color: #d97706;
}
.health-red {
  background: color-mix(in srgb, #ef4444 15%, transparent);
  color: #dc2626;
}

/* 预算文字 */
.budget-text {
  font-size: 13px;
  color: var(--text-secondary, #6b7280);
}

/* 卡片容器 */
.card-flat {
  background: var(--surface, #fff);
  border: 1px solid var(--border-light, var(--border-color, #e5e7eb));
  border-radius: var(--radius, 8px);
  padding: 20px;
}
.card-title {
  font-size: 15px;
  font-weight: 600;
  margin: 0 0 16px;
  color: var(--text-primary, #1f2937);
}

/* 表格 */
.table-wrap {
  background: var(--surface, #fff);
  border: 1px solid var(--border-light, var(--border-color, #e5e7eb));
  border-radius: var(--radius, 8px);
  overflow: hidden;
}
.table {
  width: 100%;
  border-collapse: collapse;
}
.table th {
  text-align: left;
  padding: 10px 16px;
  font-size: 12px;
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.05em;
  color: var(--text-tertiary, #9ca3af);
  border-bottom: 1px solid var(--border-light, var(--border-color, #e5e7eb));
  background: var(--bg-secondary, #f9fafb);
}
.table td {
  padding: 10px 16px;
  font-size: 13px;
  color: var(--text-secondary, #6b7280);
  border-bottom: 1px solid var(--border-light, var(--border-color, #e5e7eb));
}
.table tr:last-child td { border-bottom: none; }
.table tbody tr:hover { background: var(--bg-hover, var(--bg-secondary, #f9fafb)); }

.table-link {
  color: var(--primary, #0e7c66);
  font-weight: 500;
  text-decoration: none;
}
.table-link:hover { text-decoration: underline; }

/* 徽章 */
.badge {
  display: inline-block;
  padding: 2px 10px;
  border-radius: 100px;
  font-size: 12px;
  font-weight: 600;
}
.badge-success { background: color-mix(in srgb, #22c55e 15%, transparent); color: #16a34a; }
.badge-danger { background: color-mix(in srgb, #ef4444 15%, transparent); color: #dc2626; }
.badge-warning { background: color-mix(in srgb, #f59e0b 15%, transparent); color: #d97706; }
.badge-info { background: color-mix(in srgb, var(--primary, #0e7c66) 15%, transparent); color: var(--primary, #0e7c66); }
.badge-primary { background: color-mix(in srgb, var(--primary, #0e7c66) 15%, transparent); color: var(--primary, #0e7c66); }
.badge-neutral { background: var(--bg-secondary, #f3f4f6); color: var(--text-tertiary, #9ca3af); }

/* 风险卡片网格 */
.risk-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: 12px;
}
.risk-card {
  background: var(--surface, #fff);
  border: 1px solid var(--border-light, var(--border-color, #e5e7eb));
  border-left: 3px solid var(--danger, #ef4444);
  border-radius: var(--radius, 8px);
  padding: 14px;
  cursor: pointer;
  transition: box-shadow 0.2s, border-color 0.2s;
}
.risk-card:hover {
  box-shadow: 0 2px 8px rgba(0, 0, 0, 0.08);
}
.risk-card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 10px;
}
.risk-card-name {
  font-size: 14px;
  font-weight: 600;
  color: var(--text-primary, #1f2937);
}
.risk-card-body {
  display: flex;
  flex-direction: column;
  gap: 6px;
}
.risk-field {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.risk-field-label {
  font-size: 12px;
  color: var(--text-tertiary, #9ca3af);
}
.risk-field-value {
  font-size: 13px;
  color: var(--text-secondary, #6b7280);
  max-width: 180px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}

/* 里程碑柱状图 */
.bar-chart {
  display: flex;
  align-items: flex-end;
  gap: 16px;
  height: 180px;
  padding: 0 8px;
}
.bar-item {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
  height: 100%;
}
.bar-label {
  font-size: 12px;
  color: var(--text-tertiary, #9ca3af);
  margin-top: auto;
  padding-top: 6px;
}
.bar-track {
  width: 100%;
  max-width: 48px;
  flex: 1;
  display: flex;
  align-items: flex-end;
  justify-content: center;
}
.bar-fill {
  width: 100%;
  background: var(--primary, #0e7c66);
  border-radius: 4px 4px 0 0;
  min-height: 4px;
  display: flex;
  align-items: flex-start;
  justify-content: center;
  transition: height 0.5s ease;
  position: relative;
}
.bar-count {
  font-size: 11px;
  font-weight: 600;
  color: var(--text-primary, #1f2937);
  position: absolute;
  top: -18px;
}

.empty-hint {
  text-align: center;
  padding: 24px;
  color: var(--text-tertiary, #9ca3af);
  font-size: 13px;
}

@media (max-width: 768px) {
  .kpi-grid { grid-template-columns: repeat(2, 1fr); }
  .risk-grid { grid-template-columns: 1fr; }
}
</style>
