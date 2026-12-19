<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ t('lifecycle.title') }}</h1>
        <p class="page-subtitle">{{ t('lifecycle.subtitle') }}</p>
      </div>
      <div class="page-actions">
        <button class="btn btn-primary" v-perm="'customer:edit'" @click="openPlan()">+ {{ t('lifecycle.createPlan') }}</button>
      </div>
    </div>

    <div class="contract-summary">
      <div class="stat-card"><div class="stat-label">{{ t('lifecycle.totalCustomers') }}</div><div class="stat-value">{{ totalCustomers }}</div></div>
      <div class="stat-card info"><div class="stat-label">{{ t('lifecycle.growthAndMature') }}</div><div class="stat-value">{{ stageCount('growth') + stageCount('mature') }}</div></div>
      <div class="stat-card warning"><div class="stat-label">{{ t('lifecycle.stages.decline') }}</div><div class="stat-value">{{ stageCount('decline') }}</div></div>
      <div class="stat-card danger"><div class="stat-label">{{ t('lifecycle.lostAndHighRisk') }}</div><div class="stat-value">{{ stageCount('lost') }} / {{ riskCount('red') }}</div></div>
      <div class="stat-card accent"><div class="stat-label">{{ t('lifecycle.winbackProgress') }}</div><div class="stat-value">{{ stats.winbackOpen || 0 }} / {{ stats.winbackWon || 0 }}</div></div>
    </div>

    <div class="lifecycle-grid">
      <!-- 阶段分布 -->
      <div class="card">
        <div class="card-header"><h3>{{ t('lifecycle.stageDistribution') }}</h3></div>
        <div class="card-body" style="display:flex;flex-direction:column;gap:10px;">
          <div v-for="s in stageOrder" :key="s.key" style="display:flex;align-items:center;gap:10px;">
            <span style="width:64px;font-size:13px;text-align:right;color:var(--text-secondary)">{{ s.label }}</span>
            <div class="progress-bar" style="flex:1">
              <div class="progress-fill" :style="{ width: stagePct(s.key) + '%', background: s.color }"></div>
            </div>
            <span style="width:56px;font-size:13px;font-weight:600;">{{ t('lifecycle.customerCount', { count: stageCount(s.key) }) }}</span>
          </div>
        </div>
      </div>

      <!-- 流失风险 -->
      <div class="card">
        <div class="card-header"><h3>{{ t('lifecycle.riskDistribution') }}</h3></div>
        <div class="card-body" style="display:flex;flex-direction:column;gap:10px;">
          <div v-for="rk in riskOrder" :key="rk.key" style="display:flex;align-items:center;gap:10px;">
            <span style="width:64px;font-size:13px;text-align:right;color:var(--text-secondary)">{{ rk.label }}</span>
            <div class="progress-bar" style="flex:1">
              <div class="progress-fill" :style="{ width: riskPct(rk.key) + '%', background: rk.color }"></div>
            </div>
            <span style="width:56px;font-size:13px;font-weight:600;">{{ t('lifecycle.customerCount', { count: riskCount(rk.key) }) }}</span>
          </div>
          <p style="font-size:12px;color:var(--text-tertiary);margin-top:4px;">{{ t('lifecycle.highRiskAdvice') }}</p>
        </div>
      </div>
    </div>

    <!-- NPS 趋势 -->
    <div class="card" style="margin-top:16px;">
      <div class="card-header"><h3>{{ t('lifecycle.npsTrend') }}</h3></div>
      <div class="card-body">
        <div v-if="!npsTrend.length" style="color:var(--text-tertiary);font-size:13px;padding:12px 0;">{{ t('lifecycle.npsEmpty') }}</div>
        <div v-else class="bar-chart">
          <div v-for="bar in npsTrend" :key="bar.period" class="bar-item">
            <div class="bar-value">{{ t('lifecycle.npsBarValue', { average: bar.avgNps.toFixed(1), count: bar.cnt }) }}</div>
            <div class="bar-track">
              <div class="bar-fill" :style="{ height: npsPct(bar.avgNps) + '%' }"></div>
            </div>
            <div class="bar-label">{{ bar.period }}</div>
          </div>
        </div>
      </div>
    </div>

    <!-- 赢回计划 -->
    <div class="card" style="margin-top:16px;">
      <div class="card-header"><h3>{{ t('lifecycle.winbackPlans') }}</h3></div>
      <div class="card-body">
        <div class="table-wrap">
          <table class="table">
            <thead>
              <tr><th>{{ t('lifecycle.customer') }}</th><th>{{ t('lifecycle.planName') }}</th><th>{{ t('lifecycle.strategy') }}</th><th>{{ t('lifecycle.startDate') }}</th><th>{{ t('lifecycle.status') }}</th><th></th></tr>
            </thead>
            <tbody>
              <tr v-for="p in plans" :key="p.id">
                <td>{{ customerName(p.customerId) }}</td>
                <td>{{ p.planName }}</td>
                <td style="max-width:280px;font-size:13px;color:var(--text-secondary);">{{ p.strategy || '-' }}</td>
                <td style="font-size:12px;">{{ p.startDate || '-' }}</td>
                <td><span class="badge" :class="planBadge(p.status)">{{ planLabel(p.status) }}</span>
                  <div v-if="p.wonDate" style="font-size:11px;color:var(--text-tertiary);">{{ t('lifecycle.wonOn', { date: p.wonDate }) }}</div>
                </td>
                <td style="white-space:nowrap">
                  <button v-if="p.status === 'open'" class="btn-ghost btn-sm" v-perm="'customer:edit'" @click="advance(p, 'in_progress')">{{ t('lifecycle.start') }}</button>
                  <button v-if="p.status === 'in_progress'" class="btn-ghost btn-sm" v-perm="'customer:edit'" @click="advance(p, 'won')">{{ t('lifecycle.markWon') }}</button>
                  <button v-if="p.status === 'in_progress'" class="btn-ghost btn-sm" v-perm="'customer:edit'" @click="advance(p, 'lost')">{{ t('lifecycle.markLost') }}</button>
                  <button class="btn-ghost btn-sm" v-perm="'customer:edit'" @click="removePlan(p.id)">✕</button>
                </td>
              </tr>
              <tr v-if="!plans.length"><td colspan="6" style="text-align:center;color:var(--text-tertiary)">{{ t('lifecycle.plansEmpty') }}</td></tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>

    <!-- 新建赢回计划弹窗 -->
    <div v-if="showPlan" class="modal-overlay" @click.self="showPlan = false">
      <div class="modal">
        <div class="modal-header"><h2>{{ t('lifecycle.createPlan') }}</h2><button class="btn-ghost" @click="showPlan = false">✕</button></div>
        <div class="modal-body">
          <div class="form-group"><label>{{ t('lifecycle.customer') }} *</label>
            <select class="form-input" v-model="planForm.customerId">
              <option value="" disabled>{{ t('lifecycle.selectCustomer') }}</option>
              <option v-for="c in customers" :key="c.id" :value="c.id">{{ c.name }}</option>
            </select>
          </div>
          <div class="form-group"><label>{{ t('lifecycle.planName') }} *</label><input class="form-input" v-model="planForm.planName" :placeholder="t('lifecycle.planNamePlaceholder')" /></div>
          <div class="form-group"><label>{{ t('lifecycle.strategy') }}</label><textarea class="form-input" rows="3" v-model="planForm.strategy" :placeholder="t('lifecycle.strategyPlaceholder')"></textarea></div>
          <div class="form-group"><label>{{ t('lifecycle.startDate') }}</label><input class="form-input" type="date" v-model="planForm.startDate" /></div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-ghost" @click="showPlan = false">{{ t('lifecycle.cancel') }}</button>
          <button class="btn btn-primary" @click="savePlan" :disabled="!planForm.customerId || !planForm.planName">{{ t('lifecycle.create') }}</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { api } from '@/stores/app'

const { t } = useI18n()
const stats = ref({})
const npsTrend = ref([])
const plans = ref([])
const customers = ref([])
const customerMap = ref({})
const showPlan = ref(false)
const planForm = ref({})

const stageOrder = computed(() => [
  { key: 'new', label: t('lifecycle.stages.new'), color: '#3b82f6' },
  { key: 'growth', label: t('lifecycle.stages.growth'), color: '#10b981' },
  { key: 'mature', label: t('lifecycle.stages.mature'), color: '#6366f1' },
  { key: 'decline', label: t('lifecycle.stages.decline'), color: '#f59e0b' },
  { key: 'lost', label: t('lifecycle.stages.lost'), color: '#ef4444' },
  { key: 'none', label: t('lifecycle.stages.none'), color: '#9ca3af' },
])
const riskOrder = computed(() => [
  { key: 'none', label: t('lifecycle.risks.none'), color: '#10b981' },
  { key: 'yellow', label: t('lifecycle.risks.yellow'), color: '#f59e0b' },
  { key: 'red', label: t('lifecycle.risks.red'), color: '#ef4444' },
])

const byStage = computed(() => stats.value.byStage || [])
const byRisk = computed(() => stats.value.byChurnRisk || [])
const totalCustomers = computed(() => byStage.value.reduce((s, x) => s + Number(x.v || 0), 0))
const stageCount = k => Number(byStage.value.find(x => x.k === k)?.v || 0)
const riskCount = k => Number(byRisk.value.find(x => x.k === k)?.v || 0)
const stagePct = k => totalCustomers.value ? (stageCount(k) / totalCustomers.value * 100).toFixed(1) : 0
const riskPct = k => totalCustomers.value ? (riskCount(k) / totalCustomers.value * 100).toFixed(1) : 0
const npsPct = v => Math.max(4, Math.min(100, ((Number(v) + 100) / 200) * 100))

const customerName = id => customerMap.value[id] || (id ? id.slice(0, 8) : '-')
const planLabel = s => ({ open: t('lifecycle.planStatuses.open'), in_progress: t('lifecycle.planStatuses.in_progress'), won: t('lifecycle.planStatuses.won'), lost: t('lifecycle.planStatuses.lost'), cancelled: t('lifecycle.planStatuses.cancelled') })[s] || s
const planBadge = s => ({ open: 'badge-warning', in_progress: 'badge-info', won: 'badge-success', lost: 'badge-danger', cancelled: 'badge-default' })[s] || 'badge-default'

function openPlan() {
  planForm.value = { customerId: '', planName: '', strategy: '', startDate: new Date().toISOString().slice(0, 10) }
  showPlan.value = true
}
async function savePlan() {
  try {
    await api.post('/winback-plans', planForm.value)
    showPlan.value = false
    await loadData()
  } catch (e) { alert(e.response?.data?.message || t('lifecycle.createFailed')) }
}
async function advance(p, status) {
  await api.put(`/winback-plans/${p.id}`, { status })
  await loadData()
}
async function removePlan(id) {
  if (!confirm(t('lifecycle.deleteConfirm'))) return
  await api.delete(`/winback-plans/${id}`)
  await loadData()
}

async function loadData() {
  try {
    const [st, nps, wp, cp] = await Promise.all([
      api.get('/lifecycle/stats'),
      api.get('/nps/trend'),
      api.get('/winback-plans'),
      api.get('/customers'),
    ])
    stats.value = st.data?.data || {}
    npsTrend.value = nps.data?.data || []
    plans.value = wp.data?.data || []
    customers.value = cp.data?.data || []
    customerMap.value = Object.fromEntries(customers.value.map(c => [c.id, c.name]))
  } catch (e) { alert(e.response?.data?.message || t('lifecycle.loadFailed')) }
}
onMounted(loadData)
</script>

<style scoped>
.lifecycle-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 16px; margin-top: 12px; }
@media (max-width: 900px) { .lifecycle-grid { grid-template-columns: 1fr; } }
.bar-chart { display: flex; align-items: flex-end; gap: 12px; height: 180px; padding: 8px 0; overflow-x: auto; }
.bar-item { flex: 1; min-width: 56px; display: flex; flex-direction: column; align-items: center; height: 100%; }
.bar-value { font-size: 10px; color: var(--text-tertiary); margin-bottom: 4px; white-space: nowrap; }
.bar-track { flex: 1; width: 100%; max-width: 40px; background: var(--bg-muted, #f3f4f6); border-radius: 4px 4px 0 0; display: flex; align-items: flex-end; overflow: hidden; }
.bar-fill { width: 100%; background: var(--primary); border-radius: 4px 4px 0 0; min-height: 4px; transition: height 0.3s; }
.bar-label { font-size: 11px; color: var(--text-secondary); margin-top: 4px; }
</style>
