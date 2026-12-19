<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ $t('dashboard.title') }}</h1>
        <p class="page-subtitle">{{ $t('dashboard.subtitle') }}</p>
      </div>
      <div class="page-actions">
        <router-link to="/insights/plus" class="btn btn-primary">{{ $t('insightPlus.title') }} →</router-link>
        <button class="btn btn-outline" @click="refreshData">↻ {{ $t('common.export') }}</button>
      </div>
    </div>

    <div v-if="loading" style="text-align:center;padding:60px;color:var(--text-tertiary)">
      <div style="font-size:24px;margin-bottom:8px">...</div>
      <div>{{ $t('insight.loading') }}</div>
    </div>

    <template v-else>
      <!-- KPI Row -->
      <div class="workbench-grid">
        <div class="stat-card">
          <div class="stat-label">{{ $t('dashboard.totalRevenue') }}</div>
          <div class="stat-value">¥{{ formatInsight(insights.totalRevenue) }}</div>
          <div class="stat-change up">{{ $t('insight.wonDeals', { count: insights.wonCount || 0 }) }}</div>
        </div>
        <div class="stat-card accent">
          <div class="stat-label">{{ $t('dashboard.avgDealSize') }}</div>
          <div class="stat-value">¥{{ formatInsight(insights.avgDealSize) }}</div>
          <div class="stat-change up">{{ $t('insight.activeOpps', { count: insights.activeOpps || 0 }) }}</div>
        </div>
        <div class="stat-card info">
          <div class="stat-label">{{ $t('dashboard.winRate') }}</div>
          <div class="stat-value">{{ insights.winRate }}%</div>
          <div class="stat-change">{{ $t('insight.wonLost', { won: insights.wonCount || 0, lost: insights.lostCount || 0 }) }}</div>
        </div>
        <div class="stat-card danger">
          <div class="stat-label">{{ $t('dashboard.avgCycle') }}</div>
          <div class="stat-value">{{ $t('insight.cycleDays', { count: insights.avgCycle }) }}</div>
          <div class="stat-change down">{{ $t('insight.pipelineAmount', { amount: formatInsight(insights.totalPipeline) }) }}</div>
        </div>
      </div>

      <!-- Charts Row -->
      <div class="insights-grid">
        <!-- Sales Funnel -->
        <div class="card">
          <div class="card-header"><h3>{{ $t('dashboard.salesFunnel') }}</h3></div>
          <div class="card-body">
            <div class="funnel-chart">
              <div v-for="stage in funnelData" :key="stage.label" class="funnel-bar">
                <span class="funnel-label">{{ stage.label }}</span>
                <div class="funnel-track">
                  <div class="funnel-fill" :style="{ width: stage.pct + '%', background: stage.color }">
                    {{ stage.count }}
                  </div>
                </div>
                <span class="funnel-count">¥{{ stage.amount }}</span>
              </div>
            </div>
          </div>
        </div>

        <!-- Revenue Trend (CSS bar chart from contract data) -->
        <div class="card">
          <div class="card-header"><h3>{{ $t('dashboard.revenueTrend') }}</h3></div>
          <div class="card-body">
            <div class="bar-chart">
              <div v-for="bar in revenueTrendData" :key="bar.label" class="bar-item">
                <div class="bar-value">¥{{ bar.display }}</div>
                <div class="bar-track">
                  <div class="bar-fill" :style="{ height: bar.pct + '%' }"></div>
                </div>
                <div class="bar-label">{{ bar.label }}</div>
              </div>
            </div>
          </div>
        </div>

        <!-- Opportunity by Region -->
        <div class="card">
          <div class="card-header"><h3>{{ $t('dashboard.byRegion') }}</h3></div>
          <div class="card-body">
            <div style="display:flex;flex-direction:column;gap:var(--sp-3)">
              <div v-for="r in regionData" :key="r.name" style="display:flex;align-items:center;gap:var(--sp-3)">
                <span style="width:60px;font:var(--text-sm);text-align:right;color:var(--text-secondary)">{{ r.name }}</span>
                <div class="progress-bar" style="flex:1">
                  <div class="progress-fill" :style="{ width: r.pct + '%' }"></div>
                </div>
                <span style="font:var(--text-sm);font-weight:600;width:60px">{{ r.count }}</span>
              </div>
              <div v-if="!regionData.length" style="padding:16px;text-align:center;color:var(--text-tertiary)">{{ $t('insight.noData') }}</div>
            </div>
          </div>
        </div>

        <!-- Top Deals -->
        <div class="card">
          <div class="card-header"><h3>{{ $t('dashboard.topDeals') }}</h3></div>
          <div class="card-body" style="padding:0">
            <table class="table">
              <thead>
                <tr>
                  <th>{{ $t('dashboard.dealName') }}</th>
                  <th>{{ $t('dashboard.amount') }}</th>
                  <th>{{ $t('dashboard.stage') }}</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="opp in topDeals" :key="opp.id">
                  <td>
                    <router-link :to="`/opportunities/${opp.id}`" class="table-link" style="font-weight:500">{{ opp.name }}</router-link>
                  </td>
                  <td style="font-weight:600;color:var(--primary)">¥{{ opp.amount.toLocaleString() }}</td>
                  <td><span class="badge badge-info">{{ stageLabel(opp.stage) }}</span></td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>

        <!-- Customer Health Distribution -->
        <div class="card">
          <div class="card-header"><h3>{{ $t('insight.healthDistribution') }}</h3></div>
          <div class="card-body">
            <div class="health-grid">
              <div v-for="h in healthData" :key="h.label" class="health-item">
                <div class="health-ring" :style="{ '--pct': h.pct + '%' }">
                  <span class="health-count">{{ h.count }}</span>
                </div>
                <div class="health-label" :style="{ color: h.color }">{{ h.label }}</div>
              </div>
              <div v-if="!healthData.length" style="padding:16px;text-align:center;color:var(--text-tertiary)">{{ $t('insight.noData') }}</div>
            </div>
          </div>
        </div>

        <!-- Sales Rep Leaderboard -->
        <div class="card">
          <div class="card-header"><h3>{{ $t('insight.repLeaderboard') }}</h3></div>
          <div class="card-body" style="padding:0">
            <table class="table">
              <thead>
                <tr>
                  <th style="width:40px">#</th>
                  <th>{{ $t('insight.salesRep') }}</th>
                  <th>{{ $t('insight.oppCount') }}</th>
                  <th>{{ $t('insight.wonCount') }}</th>
                  <th>{{ $t('insight.totalAmount') }}</th>
                  <th>{{ $t('insight.winRate') }}</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="(rep, idx) in repLeaderboard" :key="rep.name">
                  <td>
                    <span class="rank-badge" :class="`rank-${idx + 1 <= 3 ? idx + 1 : 'other'}`">{{ idx + 1 }}</span>
                  </td>
                  <td style="font-weight:600">{{ rep.name }}</td>
                  <td>{{ rep.totalOpps }}</td>
                  <td style="color:var(--success);font-weight:600">{{ rep.wonOpps }}</td>
                  <td style="font-weight:600;color:var(--primary)">¥{{ formatInsight(rep.totalAmount) }}</td>
                  <td>
                    <div class="win-rate-bar">
                      <div class="win-rate-fill" :style="{ width: rep.winRate + '%' }"></div>
                      <span class="win-rate-text">{{ rep.winRate }}%</span>
                    </div>
                  </td>
                </tr>
                <tr v-if="!repLeaderboard.length">
                  <td colspan="6" style="text-align:center;padding:16px;color:var(--text-tertiary)">{{ $t('insight.noData') }}</td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>

        <!-- Contract Status Overview -->
        <div class="card">
          <div class="card-header"><h3>{{ $t('insight.contractOverview') }}</h3></div>
          <div class="card-body">
            <div class="contract-status-grid">
              <div v-for="s in contractStatusData" :key="s.label" class="contract-status-item">
                <div class="contract-status-icon" :style="{ background: s.bg, color: s.color }">{{ s.icon }}</div>
                <div>
                  <div class="contract-status-count">{{ s.count }}</div>
                  <div class="contract-status-label">{{ s.label }}</div>
                </div>
                <div class="contract-status-amount">¥{{ formatInsight(s.amount) }}</div>
              </div>
              <div v-if="!contractStatusData.length" style="padding:16px;text-align:center;color:var(--text-tertiary);grid-column:1/-1">{{ $t('insight.noContracts') }}</div>
            </div>
          </div>
        </div>

        <!-- Stage Conversion Rates -->
        <div class="card">
          <div class="card-header"><h3>{{ $t('insight.stageConversion') }}</h3></div>
          <div class="card-body">
            <div class="conversion-flow">
              <div v-for="(stage, idx) in conversionData" :key="stage.key" class="conversion-step">
                <div class="conversion-stage">
                  <div class="conversion-dot" :style="{ background: stage.color }"></div>
                  <span class="conversion-name">{{ stage.label }}</span>
                </div>
                <div class="conversion-info">
                  <span class="conversion-count">{{ stage.count }}</span>
                  <span class="conversion-pct">{{ stage.conversionRate }}%</span>
                </div>
                <div v-if="idx < conversionData.length - 1" class="conversion-arrow">
                  <span class="arrow-pct">{{ conversionData[idx + 1].count > 0 ? Math.round(conversionData[idx + 1].count / stage.count * 100) : 0 }}%</span>
                  <span class="arrow-icon">→</span>
                </div>
              </div>
            </div>
            <div v-if="!conversionData.length" style="padding:16px;text-align:center;color:var(--text-tertiary)">{{ $t('insight.noData') }}</div>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useToast } from '@/composables/useToast'
import { api } from '@/stores/app'
import { useI18n } from 'vue-i18n'

const { t } = useI18n()
const toast = useToast()
const insights = ref({})
const loading = ref(true)

const stageLabels = computed(() => ({
  discovery: t('insight.stageDiscovery'), qualification: t('insight.stageQualification'), proposal: t('insight.stageProposal'),
  negotiation: t('insight.stageNegotiation'), closed_won: t('insight.stageWon'), closed_lost: t('insight.stageLost')
}))
function stageLabel(s) { return stageLabels.value[s] || s }

const stageColors = {
  discovery: '#8b5cf6', qualification: '#3b82f6', proposal: '#06b6d4',
  negotiation: '#f59e0b', closed_won: '#10b981', closed_lost: '#ef4444'
}

const healthConfig = computed(() => [
  { key: 'excellent', label: t('insight.healthExcellent'), color: '#10b981' },
  { key: 'good', label: t('insight.healthGood'), color: '#3b82f6' },
  { key: 'normal', label: t('insight.healthNormal'), color: '#f59e0b' },
  { key: 'at_risk', label: t('insight.healthAtRisk'), color: '#ef4444' },
  { key: 'unknown', label: t('insight.healthUnknown'), color: '#6b7280' },
])

const contractStatusConfig = computed(() => [
  { key: 'draft', label: t('insight.contractDraft'), icon: '✎', color: '#6b7280', bg: 'rgba(107,114,128,.12)' },
  { key: 'review', label: t('insight.contractReview'), icon: '👁', color: '#f59e0b', bg: 'rgba(245,158,11,.12)' },
  { key: 'signed', label: t('insight.contractSigned'), icon: '✓', color: '#3b82f6', bg: 'rgba(59,130,246,.12)' },
  { key: 'executing', label: t('insight.contractExecuting'), icon: '▶', color: '#8b5cf6', bg: 'rgba(139,92,246,.12)' },
  { key: 'completed', label: t('insight.contractCompleted'), icon: '★', color: '#10b981', bg: 'rgba(16,185,129,.12)' },
  { key: 'terminated', label: t('insight.contractTerminated'), icon: '✕', color: '#ef4444', bg: 'rgba(239,68,68,.12)' },
])

onMounted(async () => {
  await loadData()
})

async function loadData() {
  loading.value = true
  try {
    const res = await api.get('/insights')
    insights.value = res.data?.data || res.data || {}
  } catch (e) {
    toast.error(t('insight.loadFailed'))
  } finally {
    loading.value = false
  }
}

async function refreshData() {
  await loadData()
  toast.success(t('insight.refreshed'))
}

// ── Computed: transform API data for template ──
const funnelData = computed(() => {
  const funnel = insights.value.funnel || []
  const maxCount = Math.max(...funnel.map(f => f.count || 0), 1)
  return funnel.filter(f => f.key !== 'closed_lost').map(f => ({
    label: stageLabel(f.key),
    count: f.count || 0,
    amount: formatInsight(f.amount),
    pct: Math.round(((f.count || 0) / maxCount) * 100),
    color: stageColors[f.key] || 'var(--primary)',
  }))
})

const revenueTrendData = computed(() => {
  const trend = insights.value.revenueTrend || []
  if (!trend.length) return []
  const maxAmount = Math.max(...trend.map(t => t.amount || 0), 1)
  return trend.map(t => ({
    label: (t.month || '').substring(5),
    amount: t.amount,
    display: formatInsight(t.amount),
    pct: Math.round(((t.amount || 0) / maxAmount) * 100),
  }))
})

const regionData = computed(() => {
  const regions = insights.value.regions || []
  const maxCount = Math.max(...regions.map(r => r.count || 0), 1)
  return regions.map(r => ({
    name: r.name,
    count: r.count,
    pct: Math.round(((r.count || 0) / maxCount) * 100),
  }))
})

const topDeals = computed(() => insights.value.topDeals || [])

const healthData = computed(() => {
  const dist = insights.value.healthDist || []
  const total = dist.reduce((s, d) => s + (d.count || 0), 0) || 1
  return dist.map(d => {
    const cfg = healthConfig.value.find(h => h.key === d.key) || { label: d.key, color: '#6b7280' }
    return { label: cfg.label, color: cfg.color, count: d.count, pct: Math.round(((d.count || 0) / total) * 100) }
  })
})

const repLeaderboard = computed(() => insights.value.repLeaderboard || [])

const contractStatusData = computed(() => {
  const statuses = insights.value.contractStatuses || []
  return statuses.map(s => {
    const cfg = contractStatusConfig.value.find(c => c.key === s.key) || { label: s.key, icon: '?', color: '#6b7280', bg: 'rgba(107,114,128,.12)' }
    return { ...cfg, count: s.count, amount: s.amount }
  })
})

const conversionData = computed(() => {
  const convs = insights.value.conversions || []
  const total = convs.reduce((s, c) => s + (c.count || 0), 0) || 1
  return convs.map(c => ({
    key: c.key,
    label: stageLabel(c.key),
    color: stageColors[c.key] || '#6b7280',
    count: c.count || 0,
    conversionRate: Math.round(((c.count || 0) / total) * 100),
  }))
})

function formatInsight(val) {
  if (!val) return '0'
  if (val >= 10000) return (val / 10000).toFixed(0) + t('insight.tenThousandUnit')
  return val.toLocaleString()
}
</script>

<style scoped>
.bar-chart {
  display: flex; align-items: flex-end; gap: 12px; height: 180px; padding: 8px 0;
}
.bar-item {
  flex: 1; display: flex; flex-direction: column; align-items: center; height: 100%;
}
.bar-value {
  font-size: 10px; color: var(--text-tertiary); margin-bottom: 4px; white-space: nowrap;
}
.bar-track {
  flex: 1; width: 100%; max-width: 40px; background: var(--bg-muted, #f3f4f6);
  border-radius: 4px 4px 0 0; display: flex; align-items: flex-end; overflow: hidden;
}
.bar-fill {
  width: 100%; background: var(--primary); border-radius: 4px 4px 0 0;
  min-height: 4px; transition: height 0.3s;
}
.bar-label {
  font-size: 11px; color: var(--text-secondary); margin-top: 4px;
}

/* Customer Health Distribution */
.health-grid {
  display: flex; flex-wrap: wrap; gap: 20px; justify-content: center; padding: 8px;
}
.health-item {
  display: flex; flex-direction: column; align-items: center; gap: 8px;
}
.health-ring {
  width: 64px; height: 64px; border-radius: 50%;
  background: conic-gradient(var(--success, #10b981) var(--pct), var(--bg-muted, #f3f4f6) var(--pct));
  display: flex; align-items: center; justify-content: center;
  position: relative;
}
.health-ring::after {
  content: ''; position: absolute; inset: 6px; border-radius: 50%;
  background: var(--surface, #fff);
}
.health-count {
  position: relative; z-index: 1; font-size: 16px; font-weight: 700;
  color: var(--ink, #1f2937);
}
.health-label {
  font-size: 12px; font-weight: 600;
}

/* Sales Rep Leaderboard */
.rank-badge {
  display: inline-flex; align-items: center; justify-content: center;
  width: 24px; height: 24px; border-radius: 50%; font-size: 12px; font-weight: 700;
}
.rank-1 { background: rgba(245,158,11,.2); color: #f59e0b; }
.rank-2 { background: rgba(107,114,128,.2); color: #6b7280; }
.rank-3 { background: rgba(217,119,6,.15); color: #d97706; }
.rank-other { background: var(--bg-muted); color: var(--text-tertiary); }
.win-rate-bar {
  position: relative; width: 80px; height: 20px; background: var(--bg-muted);
  border-radius: 10px; overflow: hidden;
}
.win-rate-fill {
  position: absolute; inset: 0; background: linear-gradient(90deg, #3b82f6, #10b981);
  border-radius: 10px; transition: width 0.3s;
}
.win-rate-text {
  position: relative; z-index: 1; font-size: 11px; font-weight: 600;
  color: var(--ink, #1f2937); display: flex; align-items: center; justify-content: center;
  height: 100%;
}

/* Contract Status Overview */
.contract-status-grid {
  display: grid; grid-template-columns: repeat(auto-fill, minmax(200px, 1fr)); gap: 12px;
}
.contract-status-item {
  display: flex; align-items: center; gap: 12px; padding: 12px;
  border: 1px solid var(--border-light); border-radius: 8px;
}
.contract-status-icon {
  width: 36px; height: 36px; border-radius: 8px; display: flex;
  align-items: center; justify-content: center; font-size: 16px; flex-shrink: 0;
}
.contract-status-count {
  font-size: 18px; font-weight: 700; color: var(--ink, #1f2937);
}
.contract-status-label {
  font-size: 12px; color: var(--text-tertiary);
}
.contract-status-amount {
  margin-left: auto; font-size: 13px; font-weight: 600; color: var(--primary);
}

/* Stage Conversion Flow */
.conversion-flow {
  display: flex; flex-direction: column; gap: 8px;
}
.conversion-step {
  display: flex; align-items: center; gap: 12px; padding: 8px 12px;
  border-radius: 6px; transition: background 0.15s;
}
.conversion-step:hover {
  background: var(--bg-muted);
}
.conversion-stage {
  display: flex; align-items: center; gap: 8px; width: 100px;
}
.conversion-dot {
  width: 10px; height: 10px; border-radius: 50%; flex-shrink: 0;
}
.conversion-name {
  font-size: 13px; font-weight: 600; color: var(--ink, #1f2937);
}
.conversion-info {
  flex: 1; display: flex; justify-content: space-between; align-items: center;
}
.conversion-count {
  font-size: 14px; font-weight: 700; color: var(--text-secondary);
}
.conversion-pct {
  font-size: 12px; color: var(--text-tertiary);
}
.conversion-arrow {
  display: flex; align-items: center; gap: 4px; width: 60px;
  justify-content: flex-end; color: var(--text-tertiary);
}
.arrow-pct {
  font-size: 11px; font-weight: 600; color: var(--primary);
}
.arrow-icon {
  font-size: 14px;
}
</style>
