<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ $t('salesTarget.title') }}</h1>
        <p class="page-subtitle">{{ $t('salesTarget.subtitle') }}</p>
      </div>
      <div class="page-actions">
        <button class="btn btn-outline" @click="openPerfCreate">{{ $t('salesTarget.recordPerf') }}</button>
        <button class="btn btn-primary" @click="openTargetCreate">+ {{ $t('salesTarget.createTarget') }}</button>
      </div>
    </div>

    <!-- Tabs -->
    <div class="tab-bar">
      <div class="tab-item" :class="{ active: tab === 'targets' }" @click="tab = 'targets'">{{ $t('salesTarget.targets') }}</div>
      <div class="tab-item" :class="{ active: tab === 'performances' }" @click="tab = 'performances'">{{ $t('salesTarget.performances') }}</div>
      <div class="tab-item" :class="{ active: tab === 'ranking' }" @click="tab = 'ranking'">{{ $t('salesTarget.ranking') }}</div>
      <div class="tab-item" :class="{ active: tab === 'forecast' }" @click="tab = 'forecast'; loadForecasts()">{{ $t('salesTarget.forecastVsTarget') }}</div>
    </div>

    <div v-if="loading" style="text-align:center;padding:40px;color:var(--text-tertiary)">{{ $t('common.loading') }}</div>

    <!-- Targets Tab -->
    <template v-if="tab === 'targets' && !loading">
      <div class="table-wrap">
        <table class="table">
          <thead>
            <tr>
              <th>{{ $t('salesTarget.user') }}</th>
              <th>{{ $t('salesTarget.period') }}</th>
              <th>{{ $t('salesTarget.revenueTarget') }}</th>
              <th>{{ $t('salesTarget.orderTarget') }}</th>
              <th>{{ $t('salesTarget.newCustomerTarget') }}</th>
              <th>{{ $t('salesTarget.renewalTarget') }}</th>
              <th>{{ $t('salesTarget.status') }}</th>
              <th>{{ $t('common.actions') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="t in targets" :key="t.id">
              <td>{{ getUserName(t.userId) }}</td>
              <td><span class="badge badge-info">{{ t.period }}</span></td>
              <td>¥{{ formatAmount(t.revenueTarget) }}</td>
              <td>¥{{ formatAmount(t.orderTarget) }}</td>
              <td>{{ t.newCustomerTarget }}</td>
              <td>¥{{ formatAmount(t.renewalTarget) }}</td>
              <td><span class="badge" :class="targetStatusBadge(t.status)">{{ targetStatusLabel(t.status) }}</span></td>
              <td>
                <button class="btn btn-sm btn-outline" @click="openTargetEdit(t)">{{ $t('common.edit') }}</button>
                <button class="btn btn-sm btn-ghost" @click="deleteTarget(t)">{{ $t('common.delete') }}</button>
              </td>
            </tr>
            <tr v-if="!targets.length"><td colspan="8" style="text-align:center;color:var(--text-tertiary)">{{ $t('salesTarget.noTargets') }}</td></tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- Performances Tab -->
    <template v-if="tab === 'performances' && !loading">
      <div class="table-wrap">
        <table class="table">
          <thead>
            <tr>
              <th>{{ $t('salesTarget.user') }}</th>
              <th>{{ $t('salesTarget.period') }}</th>
              <th>{{ $t('salesTarget.revenueActual') }}</th>
              <th>{{ $t('salesTarget.orderActual') }}</th>
              <th>{{ $t('salesTarget.wonDealsCount') }}</th>
              <th>{{ $t('salesTarget.winRate') }}</th>
              <th>{{ $t('salesTarget.attainment') }}</th>
              <th>{{ $t('common.actions') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="p in performances" :key="p.id">
              <td>{{ getUserName(p.userId) }}</td>
              <td><span class="badge badge-info">{{ p.period }}</span></td>
              <td>¥{{ formatAmount(p.revenueActual) }}</td>
              <td>¥{{ formatAmount(p.orderActual) }}</td>
              <td>{{ p.wonDealsCount }}</td>
              <td>{{ (p.winRate || 0).toFixed(1) }}%</td>
              <td>
                <div class="progress-bar" style="width:80px;display:inline-block;vertical-align:middle">
                  <div class="progress-fill" :class="getAttainmentClass(p)" :style="{ width: getAttainment(p) + '%' }"></div>
                </div>
                <span style="margin-left:8px">{{ getAttainment(p) }}%</span>
              </td>
              <td>
                <button class="btn btn-sm btn-outline" @click="openPerfEdit(p)">{{ $t('common.edit') }}</button>
                <button class="btn btn-sm btn-ghost" @click="deletePerf(p)">{{ $t('common.delete') }}</button>
              </td>
            </tr>
            <tr v-if="!performances.length"><td colspan="8" style="text-align:center;color:var(--text-tertiary)">{{ $t('salesTarget.noPerformances') }}</td></tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- Ranking Tab -->
    <template v-if="tab === 'ranking' && !loading">
      <div class="filters-bar">
        <select v-model="rankingPeriodType" class="form-input" style="width:140px">
          <option value="quarter">{{ $t('salesTarget.quarterly') }}</option>
          <option value="year">{{ $t('salesTarget.yearly') }}</option>
          <option value="half_year">{{ $t('salesTarget.halfYear') }}</option>
        </select>
        <input v-model="rankingPeriod" class="form-input" style="width:140px" placeholder="2026-Q3" />
        <button class="btn btn-primary" @click="loadRanking">{{ $t('common.query') }}</button>
      </div>
      <div class="ranking-list">
        <div v-for="(r, idx) in ranking" :key="r.id" class="ranking-item" :class="{ top3: idx < 3 }">
          <div class="ranking-rank">
            <span class="rank-badge" :class="{ gold: idx === 0, silver: idx === 1, bronze: idx === 2 }">{{ idx + 1 }}</span>
          </div>
          <div class="ranking-info">
            <div class="ranking-name">{{ getUserName(r.userId) }}</div>
            <div class="ranking-meta">{{ r.period }}</div>
          </div>
          <div class="ranking-stats">
            <div class="stat-item">
              <div class="stat-value">¥{{ formatAmount(r.revenueActual) }}</div>
              <div class="stat-label">{{ $t('salesTarget.revenue') }}</div>
            </div>
            <div class="stat-item">
              <div class="stat-value">{{ r.wonDealsCount }}</div>
              <div class="stat-label">{{ $t('salesTarget.wonDeals') }}</div>
            </div>
            <div class="stat-item">
              <div class="stat-value">{{ (r.winRate || 0).toFixed(1) }}%</div>
              <div class="stat-label">{{ $t('salesTarget.winRate') }}</div>
            </div>
          </div>
        </div>
        <div v-if="!ranking.length" style="padding:40px;text-align:center;color:var(--text-tertiary)">{{ $t('salesTarget.noRanking') }}</div>
      </div>
    </template>

    <!-- 预测 vs 目标（阶段4：商机预测与销售目标打通） -->
    <template v-if="tab === 'forecast' && !loading">
      <div class="filters-bar">
        <select v-model="forecastPeriodType" class="form-input" style="width:140px">
          <option value="quarter">{{ $t('salesTarget.quarterlyTarget') }}</option>
          <option value="half_year">{{ $t('salesTarget.halfYearTarget') }}</option>
          <option value="year">{{ $t('salesTarget.yearlyTarget') }}</option>
        </select>
        <button class="btn btn-primary" @click="loadForecasts">{{ $t('salesTarget.query') }}</button>
      </div>
      <div class="table-wrap">
        <table class="table">
          <thead>
            <tr>
              <th>{{ $t('salesTarget.owner') }}</th>
              <th>{{ $t('salesTarget.period') }}</th>
              <th>{{ $t('salesTarget.revenueTarget') }}</th>
              <th>{{ $t('salesTarget.activeOpps') }}</th>
              <th>{{ $t('salesTarget.pipelineAmount') }}</th>
              <th>{{ $t('salesTarget.weightedForecast') }}</th>
              <th>{{ $t('salesTarget.forecastAttainment') }}</th>
              <th>{{ $t('salesTarget.closedWon') }}</th>
              <th>{{ $t('salesTarget.wonAttainment') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="f in forecasts" :key="f.targetId">
              <td>{{ f.userName || $t('salesTarget.team') }}</td>
              <td><span class="badge badge-info">{{ f.period }}</span></td>
              <td>¥{{ formatAmount(f.revenueTarget) }}</td>
              <td>{{ $t('salesTarget.oppCount', { count: f.oppCount }) }}</td>
              <td>¥{{ formatAmount(f.pipelineAmount) }}</td>
              <td>¥{{ formatAmount(f.weightedAmount) }}</td>
              <td>
                <span v-if="f.weightedAchievePct !== undefined" class="badge" :class="f.weightedAchievePct >= 100 ? 'badge-success' : f.weightedAchievePct >= 60 ? 'badge-warning' : 'badge-danger'">{{ f.weightedAchievePct }}%</span>
                <span v-else style="color:var(--text-tertiary)">—</span>
              </td>
              <td>{{ $t('salesTarget.wonAmountCount', { amount: formatAmount(f.wonAmount), count: f.wonCount }) }}</td>
              <td>
                <span v-if="f.wonAchievePct !== undefined" class="badge" :class="f.wonAchievePct >= 100 ? 'badge-success' : f.wonAchievePct >= 60 ? 'badge-warning' : 'badge-danger'">{{ f.wonAchievePct }}%</span>
                <span v-else style="color:var(--text-tertiary)">—</span>
              </td>
            </tr>
            <tr v-if="!forecasts.length"><td colspan="9" style="text-align:center;color:var(--text-tertiary)">{{ $t('salesTarget.noForecastTargets') }}</td></tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- Target Modal -->
    <div v-if="targetModal.show" class="modal-overlay" @click.self="targetModal.show = false">
      <div class="modal" style="width:520px">
        <div class="modal-header">
          <h3>{{ targetModal.isEdit ? $t('common.edit') : $t('salesTarget.createTarget') }}</h3>
          <button class="modal-close" @click="targetModal.show = false">×</button>
        </div>
        <div class="modal-body">
          <div class="form-group">
            <label>{{ $t('salesTarget.user') }} *</label>
            <select v-model="targetForm.userId" class="form-input">
              <option v-for="u in users" :key="u.id" :value="u.id">{{ u.name }}</option>
            </select>
          </div>
          <div style="display:grid;grid-template-columns:1fr 1fr;gap:12px">
            <div class="form-group">
              <label>{{ $t('salesTarget.periodType') }}</label>
              <select v-model="targetForm.periodType" class="form-input">
                <option value="quarter">{{ $t('salesTarget.quarterly') }}</option>
                <option value="year">{{ $t('salesTarget.yearly') }}</option>
                <option value="half_year">{{ $t('salesTarget.halfYear') }}</option>
              </select>
            </div>
            <div class="form-group">
              <label>{{ $t('salesTarget.period') }} *</label>
              <input v-model="targetForm.period" class="form-input" placeholder="2026-Q3" />
            </div>
          </div>
          <div style="display:grid;grid-template-columns:1fr 1fr;gap:12px">
            <div class="form-group">
              <label>{{ $t('salesTarget.revenueTarget') }}</label>
              <input v-model.number="targetForm.revenueTarget" type="number" class="form-input" />
            </div>
            <div class="form-group">
              <label>{{ $t('salesTarget.orderTarget') }}</label>
              <input v-model.number="targetForm.orderTarget" type="number" class="form-input" />
            </div>
          </div>
          <div style="display:grid;grid-template-columns:1fr 1fr;gap:12px">
            <div class="form-group">
              <label>{{ $t('salesTarget.newCustomerTarget') }}</label>
              <input v-model.number="targetForm.newCustomerTarget" type="number" class="form-input" />
            </div>
            <div class="form-group">
              <label>{{ $t('salesTarget.renewalTarget') }}</label>
              <input v-model.number="targetForm.renewalTarget" type="number" class="form-input" />
            </div>
          </div>
          <div class="form-group">
            <label>{{ $t('salesTarget.status') }}</label>
            <select v-model="targetForm.status" class="form-input">
              <option value="active">{{ $t('salesTarget.statusActive') }}</option>
              <option value="adjusted">{{ $t('salesTarget.statusAdjusted') }}</option>
              <option value="closed">{{ $t('salesTarget.statusClosed') }}</option>
            </select>
          </div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-outline" @click="targetModal.show = false">{{ $t('common.cancel') }}</button>
          <button class="btn btn-primary" @click="saveTarget">{{ $t('common.save') }}</button>
        </div>
      </div>
    </div>

    <!-- Performance Modal -->
    <div v-if="perfModal.show" class="modal-overlay" @click.self="perfModal.show = false">
      <div class="modal" style="width:520px">
        <div class="modal-header">
          <h3>{{ perfModal.isEdit ? $t('common.edit') : $t('salesTarget.recordPerf') }}</h3>
          <button class="modal-close" @click="perfModal.show = false">×</button>
        </div>
        <div class="modal-body">
          <div class="form-group">
            <label>{{ $t('salesTarget.user') }} *</label>
            <select v-model="perfForm.userId" class="form-input">
              <option v-for="u in users" :key="u.id" :value="u.id">{{ u.name }}</option>
            </select>
          </div>
          <div style="display:grid;grid-template-columns:1fr 1fr;gap:12px">
            <div class="form-group">
              <label>{{ $t('salesTarget.periodType') }}</label>
              <select v-model="perfForm.periodType" class="form-input">
                <option value="quarter">{{ $t('salesTarget.quarterly') }}</option>
                <option value="year">{{ $t('salesTarget.yearly') }}</option>
                <option value="half_year">{{ $t('salesTarget.halfYear') }}</option>
              </select>
            </div>
            <div class="form-group">
              <label>{{ $t('salesTarget.period') }} *</label>
              <input v-model="perfForm.period" class="form-input" placeholder="2026-Q3" />
            </div>
          </div>
          <div style="display:grid;grid-template-columns:1fr 1fr;gap:12px">
            <div class="form-group">
              <label>{{ $t('salesTarget.revenueActual') }}</label>
              <input v-model.number="perfForm.revenueActual" type="number" class="form-input" />
            </div>
            <div class="form-group">
              <label>{{ $t('salesTarget.orderActual') }}</label>
              <input v-model.number="perfForm.orderActual" type="number" class="form-input" />
            </div>
          </div>
          <div style="display:grid;grid-template-columns:1fr 1fr 1fr;gap:12px">
            <div class="form-group">
              <label>{{ $t('salesTarget.wonDealsCount') }}</label>
              <input v-model.number="perfForm.wonDealsCount" type="number" class="form-input" />
            </div>
            <div class="form-group">
              <label>{{ $t('salesTarget.winRate') }} (%)</label>
              <input v-model.number="perfForm.winRate" type="number" class="form-input" />
            </div>
            <div class="form-group">
              <label>{{ $t('salesTarget.newCustomers') }}</label>
              <input v-model.number="perfForm.newCustomers" type="number" class="form-input" />
            </div>
          </div>
          <div class="form-group">
            <label>{{ $t('salesTarget.notes') }}</label>
            <textarea v-model="perfForm.notes" class="form-input" rows="2"></textarea>
          </div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-outline" @click="perfModal.show = false">{{ $t('common.cancel') }}</button>
          <button class="btn btn-primary" @click="savePerf">{{ $t('common.save') }}</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { api } from '@/stores/app'
import { useToast } from '@/composables/useToast'
import { useI18n } from 'vue-i18n'

const toast = useToast()
const { t } = useI18n()

const loading = ref(false)
const tab = ref('targets')
const targets = ref([])
const performances = ref([])
const ranking = ref([])
const users = ref([])
const rankingPeriodType = ref('quarter')
const rankingPeriod = ref(new Date().toISOString().slice(0, 4) + '-Q' + Math.ceil((new Date().getMonth() + 1) / 3))
const forecastPeriodType = ref('quarter')
const forecasts = ref([])

const targetModal = ref({ show: false, isEdit: false, editId: null })
const perfModal = ref({ show: false, isEdit: false, editId: null })

const targetForm = ref({ userId: '', periodType: 'quarter', period: '', revenueTarget: 0, orderTarget: 0, newCustomerTarget: 0, renewalTarget: 0, status: 'active' })
const perfForm = ref({ userId: '', periodType: 'quarter', period: '', revenueActual: 0, orderActual: 0, wonDealsCount: 0, winRate: 0, newCustomers: 0, notes: '' })

function getUserName(id) {
  return users.value.find(u => u.id === id)?.name || id
}

function formatAmount(val) {
  if (!val) return '0'
  if (val >= 10000) return (val / 10000).toFixed(1) + t('salesTarget.tenThousandUnit')
  return Math.round(val).toLocaleString()
}

function targetStatusBadge(s) {
  return { active: 'badge-success', adjusted: 'badge-warning', closed: 'badge-default' }[s] || 'badge-default'
}
function targetStatusLabel(s) {
  return { active: t('salesTarget.statusActive'), adjusted: t('salesTarget.statusAdjusted'), closed: t('salesTarget.statusClosed') }[s] || s
}

function getAttainment(p) {
  const target = targets.value.find(t => t.userId === p.userId && t.period === p.period)
  if (!target || !target.revenueTarget) return 0
  return Math.min(100, Math.round((p.revenueActual || 0) / target.revenueTarget * 100))
}
function getAttainmentClass(p) {
  const a = getAttainment(p)
  if (a >= 80) return 'success'
  if (a >= 60) return 'warning'
  return 'danger'
}

async function load() {
  loading.value = true
  try {
    const [tRes, pRes, uRes] = await Promise.all([
      api.get('/sales-targets'),
      api.get('/sales-performances'),
      api.get('/users')
    ])
    targets.value = tRes.data?.data || tRes.data || []
    performances.value = pRes.data?.data || pRes.data || []
    users.value = uRes.data?.data || uRes.data || []
  } catch (e) {
    console.error(e)
    toast.error(t('common.loadFailed'))
  } finally {
    loading.value = false
  }
}

async function loadRanking() {
  try {
    const res = await api.get(`/sales-ranking?periodType=${rankingPeriodType.value}&period=${rankingPeriod.value}`)
    ranking.value = res.data?.data || res.data || []
  } catch (e) {
    console.error(e)
  }
}

async function loadForecasts() {
  try {
    const res = await api.get(`/forecasts-vs-targets?periodType=${forecastPeriodType.value}`)
    forecasts.value = res.data?.data || res.data || []
  } catch (e) {
    console.error(e)
    toast.error(t('salesTarget.forecastLoadFailed'))
  }
}

function openTargetCreate() {
  targetForm.value = { userId: '', periodType: 'quarter', period: rankingPeriod.value, revenueTarget: 0, orderTarget: 0, newCustomerTarget: 0, renewalTarget: 0, status: 'active' }
  targetModal.value = { show: true, isEdit: false, editId: null }
}
function openTargetEdit(t2) {
  targetForm.value = { ...t2 }
  targetModal.value = { show: true, isEdit: true, editId: t2.id }
}
async function saveTarget() {
  if (!targetForm.value.userId || !targetForm.value.period) {
    toast.error(t('salesTarget.fillRequired'))
    return
  }
  try {
    if (targetModal.value.isEdit) {
      await api.put(`/sales-targets/${targetModal.value.editId}`, targetForm.value)
    } else {
      await api.post('/sales-targets', targetForm.value)
    }
    targetModal.value.show = false
    toast.success(t('common.saveSuccess'))
    await load()
  } catch (e) {
    toast.error(t('common.saveFailed'))
  }
}
async function deleteTarget(t2) {
  if (!confirm(t('common.confirmDelete'))) return
  try {
    await api.delete(`/sales-targets/${t2.id}`)
    toast.success(t('common.deleteSuccess'))
    await load()
  } catch (e) {
    toast.error(t('common.deleteFailed'))
  }
}

function openPerfCreate() {
  perfForm.value = { userId: '', periodType: 'quarter', period: rankingPeriod.value, revenueActual: 0, orderActual: 0, wonDealsCount: 0, winRate: 0, newCustomers: 0, notes: '' }
  perfModal.value = { show: true, isEdit: false, editId: null }
}
function openPerfEdit(p) {
  perfForm.value = { ...p }
  perfModal.value = { show: true, isEdit: true, editId: p.id }
}
async function savePerf() {
  if (!perfForm.value.userId || !perfForm.value.period) {
    toast.error(t('salesTarget.fillRequired'))
    return
  }
  try {
    if (perfModal.value.isEdit) {
      await api.put(`/sales-performances/${perfModal.value.editId}`, perfForm.value)
    } else {
      await api.post('/sales-performances', perfForm.value)
    }
    perfModal.value.show = false
    toast.success(t('common.saveSuccess'))
    await load()
  } catch (e) {
    toast.error(t('common.saveFailed'))
  }
}
async function deletePerf(p) {
  if (!confirm(t('common.confirmDelete'))) return
  try {
    await api.delete(`/sales-performances/${p.id}`)
    toast.success(t('common.deleteSuccess'))
    await load()
  } catch (e) {
    toast.error(t('common.deleteFailed'))
  }
}

onMounted(async () => {
  await load()
  await loadRanking()
})
</script>

<style scoped>
.tab-bar { display: flex; gap: 4px; margin-bottom: 16px; border-bottom: 1px solid var(--border-color); }
.tab-item { padding: 8px 16px; cursor: pointer; font-size: 14px; color: var(--text-secondary); border-bottom: 2px solid transparent; transition: all .2s; }
.tab-item.active { color: var(--primary-color); border-bottom-color: var(--primary-color); font-weight: 600; }

.filters-bar { display: flex; gap: 12px; margin-bottom: 16px; }

.ranking-list { display: flex; flex-direction: column; gap: 12px; }
.ranking-item {
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 16px;
  background: var(--bg-secondary);
  border-radius: 12px;
  border-left: 3px solid var(--border-color);
}
.ranking-item.top3 {
  background: linear-gradient(135deg, var(--primary-bg), var(--bg-secondary));
  border-left-color: var(--primary-color);
}
.rank-badge {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 36px;
  height: 36px;
  border-radius: 50%;
  background: var(--bg-tertiary);
  font-weight: 700;
  font-size: 16px;
}
.rank-badge.gold { background: linear-gradient(135deg, #fbbf24, #f59e0b); color: white; }
.rank-badge.silver { background: linear-gradient(135deg, #d1d5db, #9ca3af); color: white; }
.rank-badge.bronze { background: linear-gradient(135deg, #d97706, #b45309); color: white; }
.ranking-info { flex: 1; }
.ranking-name { font-weight: 600; font-size: 15px; }
.ranking-meta { font-size: 12px; color: var(--text-tertiary); margin-top: 2px; }
.ranking-stats { display: flex; gap: 24px; }
.stat-item { text-align: center; }
.stat-value { font-weight: 700; font-size: 16px; color: var(--primary-color); }
.stat-label { font-size: 11px; color: var(--text-tertiary); margin-top: 2px; }

.progress-fill.success { background: var(--success-color); }
.progress-fill.warning { background: var(--warning-color); }
.progress-fill.danger { background: var(--danger-color); }

.form-group { margin-bottom: 16px; }
.form-group label { display: block; margin-bottom: 6px; font-size: 13px; color: var(--text-secondary); }
.form-input { width: 100%; padding: 8px 12px; border: 1px solid var(--border-color); border-radius: 6px; background: var(--bg-primary); color: var(--text-primary); }

.modal-overlay { position: fixed; inset: 0; background: rgba(0,0,0,0.5); display: flex; align-items: center; justify-content: center; z-index: 1000; }
.modal { background: var(--bg-primary); border-radius: 12px; width: 480px; max-width: 90vw; max-height: 90vh; overflow-y: auto; }
.modal-header { display: flex; justify-content: space-between; align-items: center; padding: 16px 20px; border-bottom: 1px solid var(--border-color); }
.modal-header h3 { margin: 0; }
.modal-close { background: none; border: none; font-size: 24px; cursor: pointer; color: var(--text-tertiary); }
.modal-body { padding: 20px; }
.modal-footer { display: flex; justify-content: flex-end; gap: 8px; padding: 16px 20px; border-top: 1px solid var(--border-color); }
</style>
