<template>
  <div class="portrait-page">
    <!-- Loading -->
    <div v-if="loading" class="loading-wrap">
      <div class="spinner"></div>
      <span>{{ $t('common.loading') }}</span>
    </div>

    <!-- Portrait Content -->
    <div v-else-if="portrait" class="portrait-content">
      <!-- Header -->
      <div class="portrait-header">
        <button class="btn-back" @click="$router.push('/customers')">
          ← {{ $t('common.back') }}
        </button>
        <div class="header-main">
          <h1 class="cust-name">{{ portrait.customer.name }}</h1>
          <div class="header-badges">
            <span v-if="portrait.customer.tier" :class="['badge', 'badge-tier', portrait.customer.tier]">
              {{ tierLabel(portrait.customer.tier) }}
            </span>
            <span :class="['badge', 'badge-lifecycle', portrait.lifecycleStage]">
              {{ lifecycleLabel(portrait.lifecycleStage) }}
            </span>
            <span class="badge badge-source">{{ portrait.customer.source || $t('customer.source') }}</span>
          </div>
        </div>
        <button class="btn-recalc" @click="recalcHealth" :disabled="recalcing">
          {{ recalcing ? $t('customer.recalculating') : $t('customer.recalcHealth') }}
        </button>
      </div>

      <!-- Top Cards Row -->
      <div class="cards-row">
        <!-- Health Score Gauge -->
        <div class="card health-card">
          <h3 class="card-title">{{ $t('customer.healthScore') }}</h3>
          <div class="gauge-wrap">
            <svg viewBox="0 0 120 120" class="gauge">
              <circle cx="60" cy="60" r="52" fill="none" stroke="var(--border-color)" stroke-width="10"/>
              <circle cx="60" cy="60" r="52" fill="none"
                :stroke="healthColor" stroke-width="10" stroke-linecap="round"
                :stroke-dasharray="portrait.healthScore * 3.27 + ' 327'"
                transform="rotate(-90 60 60)" class="gauge-arc"/>
              <text x="60" y="55" text-anchor="middle" class="gauge-value" :fill="healthColor">
                {{ portrait.healthScore }}
              </text>
              <text x="60" y="72" text-anchor="middle" class="gauge-label">/100</text>
            </svg>
            <div :class="['health-tag', healthLevel]">{{ healthLevelLabel }}</div>
          </div>
        </div>

        <!-- CLV 客户价值卡 -->
        <div class="card clv-card">
          <div class="clv-head">
            <h3 class="card-title">{{ $t('customer.ui.clv') }}</h3>
            <span v-if="clvInfo" :class="['clv-level', 'clv-level-' + (clvInfo.level || 'low')]">{{ clvLevelLabel(clvInfo.level) }}</span>
          </div>
          <template v-if="clvInfo">
            <div class="clv-amount">{{ fmtMoney(clvInfo.clv) }}</div>
            <div class="clv-rows">
              <div class="clv-row"><span>{{ $t('customer.ui.historicContracts') }}</span><span>{{ fmtMoney(clvInfo.histContract) }}</span></div>
              <div class="clv-row"><span>{{ $t('customer.ui.weightedPipeline') }}</span><span>{{ fmtMoney(clvInfo.pipeline) }}</span></div>
              <div class="clv-row"><span>{{ $t('customer.ui.serviceCost') }}</span><span>{{ fmtMoney(clvInfo.serviceCost) }}</span></div>
            </div>
            <div class="clv-sub">{{ $t('customer.ui.clvSummary', { contracts: clvInfo.contractCnt || 0, opportunities: clvInfo.openOppCnt || 0 }) }}</div>
          </template>
          <div v-else class="no-data">{{ $t('common.noData') }}</div>
        </div>

        <!-- Completeness Card -->
        <div class="card stat-card">
          <h3 class="card-title">{{ $t('customer.completeness') }}</h3>
          <div class="stat-big">{{ portrait.completeness }}%</div>
          <div class="progress-bar small">
            <div class="progress-fill"
              :class="portrait.completeness >= 80 ? 'green' : portrait.completeness >= 50 ? 'yellow' : 'red'"
              :style="{ width: portrait.completeness + '%' }"></div>
          </div>
        </div>

        <!-- Active Opportunities -->
        <div class="card stat-card">
          <h3 class="card-title">{{ $t('customer.activeOpps') }}</h3>
          <div class="stat-big">{{ portrait.activeOpps }}</div>
          <div class="stat-sub">{{ $t('customer.wonOpps') }}: {{ portrait.wonOpps }}</div>
        </div>

        <!-- Contacts Card -->
        <div class="card stat-card">
          <h3 class="card-title">{{ $t('customer.contacts') }}</h3>
          <div class="stat-big">{{ portrait.contactCount }}</div>
          <div class="stat-sub">{{ $t('customer.keyContacts') }}: {{ portrait.keyContactCount }}</div>
        </div>

        <!-- Follow-ups Card -->
        <div class="card stat-card">
          <h3 class="card-title">{{ $t('customer.followUps') }}</h3>
          <div class="stat-big">{{ portrait.followUpCount }}</div>
          <div class="stat-sub" v-if="portrait.lastFollowUp">
            {{ $t('customer.lastFollowUp') }}: {{ portrait.lastFollowUp }}
          </div>
        </div>
      </div>

      <!-- Bottom Split -->
      <div class="detail-split">
        <!-- Left: Health Breakdown + Lifecycle -->
        <div class="card">
          <h3 class="card-title">{{ $t('customer.healthBreakdown') }}</h3>
          <div class="breakdown-list">
            <div class="breakdown-item" v-for="(score, key) in portrait.healthBreakdown" :key="key">
              <span class="breakdown-label">{{ breakdownLabel(key) }}</span>
              <div class="progress-bar small">
                <div class="progress-fill" :class="scoreBarClass(key)" :style="{ width: scoreBarPct(key) + '%' }"></div>
              </div>
              <span class="breakdown-score">{{ score }}</span>
            </div>
          </div>
        </div>

        <div class="card">
          <h3 class="card-title">{{ $t('customer.lifecycleStage') }}</h3>
          <div class="lifecycle-timeline">
            <div v-for="s in lifecycleStages" :key="s.key"
              :class="['lifecycle-step', { active: s.key === portrait.lifecycleStage, done: lifecycleIdx(s.key) < lifecycleIdx(portrait.lifecycleStage) }]">
              <div class="step-dot"></div>
              <div class="step-line" v-if="s.key !== lifecycleStages[lifecycleStages.length - 1].key"></div>
              <div class="step-label">{{ s.label }}</div>
            </div>
          </div>
        </div>

        <!-- Right: Tags + Basic Info -->
        <div class="card">
          <h3 class="card-title">{{ $t('customer.tags') }}</h3>
          <div class="tags-cloud">
            <span v-for="tag in portrait.tags" :key="tag" class="tag-badge">{{ tag }}</span>
            <span v-if="!portrait.tags.length" class="no-data">{{ $t('common.noData') }}</span>
          </div>
        </div>

        <div class="card">
          <h3 class="card-title">{{ $t('customer.basicInfo') }}</h3>
          <div class="info-grid">
            <div class="info-item">
              <span class="info-key">{{ $t('customer.industry') }}</span>
              <span class="info-val">{{ portrait.customer.industry || '-' }}</span>
            </div>
            <div class="info-item">
              <span class="info-key">{{ $t('customer.industrySub') }}</span>
              <span class="info-val">{{ portrait.customer.industrySub || '-' }}</span>
            </div>
            <div class="info-item">
              <span class="info-key">{{ $t('customer.region') }}</span>
              <span class="info-val">{{ portrait.customer.region || '-' }}</span>
            </div>
            <div class="info-item">
              <span class="info-key">{{ $t('customer.type') }}</span>
              <span class="info-val">{{ typeLabel(portrait.customer.type) }}</span>
            </div>
            <div class="info-item">
              <span class="info-key">{{ $t('customer.owner') }}</span>
              <span class="info-val">{{ portrait.customer.owner || '-' }}</span>
            </div>
            <div class="info-item">
              <span class="info-key">{{ $t('customer.created') }}</span>
              <span class="info-val">{{ portrait.customer.createdAt || '-' }}</span>
            </div>
          </div>
        </div>
      </div>
      <!-- 满意度调研（增量5 CS-01 #451 / A11-08） -->
      <div class="card">
        <div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:12px">
          <h3 class="card-title" style="margin:0">{{ $t('customer.ui.surveys') }}</h3>
          <button class="btn-back" @click="openSurveyModal">+ {{ $t('customer.ui.recordSurvey') }}</button>
        </div>
        <div v-if="!surveys.length" class="no-data">{{ $t('customer.ui.noSurveys') }}</div>
        <div class="table-wrap" v-else>
          <table class="table">
            <thead><tr><th>{{ $t('customer.type') }}</th><th>{{ $t('customer.ui.period') }}</th><th>NPS</th><th>CSAT</th><th>{{ $t('customer.ui.responseRate') }}</th><th>{{ $t('customer.ui.time') }}</th></tr></thead>
            <tbody>
              <tr v-for="s in surveys" :key="s.id">
                <td>{{ surveyTypeLabel(s.surveyType) }}</td>
                <td>{{ s.surveyPeriod || '-' }}</td>
                <td><span v-if="s.npsScore != null" :style="{ color: s.npsScore >= 30 ? '#10b981' : s.npsScore >= 0 ? '#f59e0b' : '#ef4444', fontWeight: 600 }">{{ s.npsScore }}</span><span v-else>-</span></td>
                <td>{{ s.csatScore ? Number(s.csatScore).toFixed(1) : '-' }}</td>
                <td>{{ s.responseRate ? s.responseRate + '%' : '-' }}</td>
                <td style="font-size:12px">{{ (s.conductedAt || s.createdAt || '').slice(0, 10) }}</td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <!-- 调研录入弹窗 -->
      <div v-if="showSurveyModal" class="modal-overlay" @click.self="showSurveyModal = false">
        <div class="modal" style="width:480px">
          <div class="modal-header"><h3>{{ $t('customer.ui.recordSatisfaction') }}</h3><button class="btn-back" @click="showSurveyModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('customer.type') }}</label>
                <select class="form-input" v-model="surveyForm.surveyType">
                  <option value="nps">{{ $t('customer.ui.nps') }}</option><option value="csat">{{ $t('customer.ui.csat') }}</option>
                  <option value="ces">{{ $t('customer.ui.ces') }}</option><option value="qbr">{{ $t('customer.ui.qbr') }}</option>
                </select>
              </div>
              <div class="form-group"><label class="form-label">{{ $t('customer.ui.period') }}</label><input class="form-input" v-model="surveyForm.surveyPeriod" :placeholder="$t('customer.ui.periodPlaceholder')" /></div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('customer.ui.npsRange') }}</label><input class="form-input" type="number" v-model.number="surveyForm.npsScore" /></div>
              <div class="form-group"><label class="form-label">CSAT（1-5）</label><input class="form-input" type="number" step="0.1" v-model.number="surveyForm.csatScore" /></div>
            </div>
            <div class="form-group"><label class="form-label">{{ $t('customer.ui.surveySummary') }}</label><textarea class="form-input" rows="2" v-model="surveyForm.summary"></textarea></div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showSurveyModal = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="saveSurvey">{{ $t('common.save') }}</button>
          </div>
        </div>
      </div>
    </div>

    <!-- Error -->
    <div v-else class="error-wrap">
      <p>{{ $t('common.loadError') }}</p>
      <button class="btn-back" @click="$router.push('/customers')">{{ $t('common.back') }}</button>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useDataStore } from '@/stores/data'
import { useI18n } from 'vue-i18n'
import { api } from '@/stores/app'

const { t, locale } = useI18n()
const route = useRoute()
const router = useRouter()
const store = useDataStore()

const loading = ref(true)
const recalcing = ref(false)
const portrait = ref(null)

const lifecycleStages = computed(() => [
  { key: 'potential', label: t('customer.lc_potential') },
  { key: 'new', label: t('customer.lc_new') },
  { key: 'growth', label: t('customer.lc_growth') },
  { key: 'mature', label: t('customer.lc_mature') },
  { key: 'decline', label: t('customer.lc_decline') },
  { key: 'lost', label: t('customer.lc_lost') },
])

function lifecycleIdx(key) {
  return lifecycleStages.value.findIndex(s => s.key === key)
}

const healthColor = computed(() => {
  const s = portrait.value?.healthScore || 0
  if (s >= 70) return '#10b981'
  if (s >= 40) return '#f59e0b'
  return '#ef4444'
})

const healthLevel = computed(() => {
  const s = portrait.value?.healthScore || 0
  if (s >= 70) return 'good'
  if (s >= 40) return 'warn'
  return 'risk'
})

const healthLevelLabel = computed(() => {
  if (healthLevel.value === 'good') return t('customer.health_good')
  if (healthLevel.value === 'warn') return t('customer.health_warn')
  return t('customer.health_risk')
})

function tierLabel(tier) {
  const map = { strategic: t('customer.tier_strategic'), key: t('customer.tier_key'), normal: t('customer.tier_normal'), small: t('customer.tier_small') }
  return map[tier] || tier
}

function typeLabel(type) {
  return { enterprise: t('customer.type_enterprise'), smb: t('customer.type_smb'), partner: t('customer.type_partner'), normal: t('customer.tier_normal') }[type] || type || '-'
}

function lifecycleLabel(stage) {
  const s = lifecycleStages.value.find(s => s.key === stage)
  return s ? s.label : stage
}

function breakdownLabel(key) {
  const map = {
    completeness: t('customer.health_completeness'),
    followUp: t('customer.health_followup'),
    activity: t('customer.health_activity'),
    opportunities: t('customer.health_opps'),
  }
  return map[key] || key
}

function scoreBarClass(key) {
  const max = key === 'followUp' || key === 'activity' ? 30 : key === 'opportunities' ? 20 : 20
  const v = portrait.value?.healthBreakdown?.[key] || 0
  const pct = max > 0 ? v / max : 0
  if (pct >= 0.7) return 'green'
  if (pct >= 0.4) return 'yellow'
  return 'red'
}

function scoreBarPct(key) {
  const max = key === 'followUp' || key === 'activity' ? 30 : key === 'opportunities' ? 20 : 20
  const v = portrait.value?.healthBreakdown?.[key] || 0
  return max > 0 ? (v / max * 100) : 0
}

async function fetchPortrait() {
  loading.value = true
  try {
    portrait.value = await store.getCustomerPortrait(route.params.id)
  } catch {
    portrait.value = null
  } finally {
    loading.value = false
  }
}

async function recalcHealth() {
  recalcing.value = true
  try {
    portrait.value = await store.recalcCustomerHealth(route.params.id)
  } finally {
    recalcing.value = false
  }
}

// ── 客户价值 CLV（#80）──
const clvInfo = ref(null)
function fmtMoney(v) {
  return '¥' + Math.round(Number(v) || 0).toLocaleString(locale.value)
}
function clvLevelLabel(level) {
  const map = { high: t('customer.ui.highValue'), mid: t('customer.ui.midValue'), low: t('customer.ui.lowValue') }
  return map[level] || t('customer.ui.lowValue')
}
async function fetchClv() {
  try {
    clvInfo.value = await store.getCustomerValue(route.params.id)
  } catch {
    clvInfo.value = null
  }
}

// ── 满意度调研（增量5 CS-01 #451）──
const surveys = ref([])
const showSurveyModal = ref(false)
const surveyForm = ref({})

function surveyTypeLabel(v) { return { nps: 'NPS', csat: 'CSAT', ces: 'CES', qbr: 'QBR' }[v] || v }
async function fetchSurveys() {
  try {
    const res = await api.get(`/customers/${route.params.id}/surveys`)
    surveys.value = res.data?.data || []
  } catch { surveys.value = [] }
}
function openSurveyModal() {
  const now = new Date()
  surveyForm.value = { surveyType: 'nps', surveyPeriod: `${now.getFullYear()}-Q${Math.floor(now.getMonth() / 3) + 1}` }
  showSurveyModal.value = true
}
async function saveSurvey() {
  try {
    await api.post(`/customers/${route.params.id}/surveys`, surveyForm.value)
    showSurveyModal.value = false
    await fetchSurveys()
  } catch (e) { alert(e.response?.data?.message || t('common.saveFailed')) }
}

onMounted(() => {
  fetchPortrait()
  fetchClv()
  fetchSurveys()
})
</script>

<style scoped>
.portrait-page {
  max-width: 1280px;
  margin: 0 auto;
}

.loading-wrap, .error-wrap {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  min-height: 300px;
  gap: 12px;
  color: var(--text-secondary);
}

.spinner {
  width: 32px; height: 32px;
  border: 3px solid var(--border-color);
  border-top-color: var(--primary);
  border-radius: 50%;
  animation: spin .8s linear infinite;
}
@keyframes spin { to { transform: rotate(360deg); } }

.portrait-content { display: flex; flex-direction: column; gap: 20px; }

/* Header */
.portrait-header {
  display: flex;
  align-items: center;
  gap: 16px;
  flex-wrap: wrap;
}
.header-main { flex: 1; }
.cust-name { font-size: 22px; font-weight: 700; margin: 0 0 6px; }
.header-badges { display: flex; gap: 8px; flex-wrap: wrap; }
.badge {
  font-size: 12px; padding: 3px 10px; border-radius: 12px;
  font-weight: 500;
}
.badge-tier.strategic { background: #fef3c7; color: #92400e; }
.badge-tier.key { background: #dbeafe; color: #1e40af; }
.badge-tier.normal { background: #e5e7eb; color: #374151; }
.badge-tier.small { background: #f3f4f6; color: #6b7280; }
.badge-lifecycle { background: #e0e7ff; color: #3730a3; }
.badge-lifecycle.mature { background: #d1fae5; color: #065f46; }
.badge-lifecycle.decline, .badge-lifecycle.lost { background: #fee2e2; color: #991b1b; }
.badge-source { background: #f3f4f6; color: #6b7280; }

.btn-back, .btn-recalc {
  padding: 6px 14px; border-radius: 8px; border: 1px solid var(--border-color);
  background: var(--bg-primary); color: var(--text-primary); cursor: pointer;
  font-size: 13px; white-space: nowrap;
}
.btn-recalc { background: var(--primary); color: #fff; border-color: var(--primary); }
.btn-recalc:disabled { opacity: .5; cursor: not-allowed; }

/* Cards */
.cards-row { display: grid; grid-template-columns: repeat(auto-fit, minmax(160px, 1fr)); gap: 16px; }
.card {
  background: var(--bg-card, var(--bg-primary));
  border: 1px solid var(--border-color);
  border-radius: 12px;
  padding: 16px;
}
.card-title { font-size: 13px; font-weight: 600; color: var(--text-secondary); margin: 0 0 12px; }

/* Health Gauge */
.health-card { display: flex; flex-direction: column; align-items: center; }
.gauge-wrap { display: flex; flex-direction: column; align-items: center; gap: 8px; }
.gauge { width: 100px; height: 100px; }
.gauge-arc { transition: stroke-dasharray .6s ease; }
.gauge-value { font-size: 24px; font-weight: 700; }
.gauge-label { font-size: 11px; fill: var(--text-secondary); }
.health-tag { font-size: 12px; padding: 2px 10px; border-radius: 8px; font-weight: 500; }
.health-tag.good { background: #d1fae5; color: #065f46; }
.health-tag.warn { background: #fef3c7; color: #92400e; }
.health-tag.risk { background: #fee2e2; color: #991b1b; }

/* Stat Cards */
.stat-card { text-align: center; }
.stat-big { font-size: 28px; font-weight: 700; margin-bottom: 4px; }
.stat-sub { font-size: 12px; color: var(--text-secondary); }

/* CLV 客户价值卡 */
.clv-card { grid-column: span 2; display: flex; flex-direction: column; gap: 6px; }
.clv-head { display: flex; justify-content: space-between; align-items: center; }
.clv-head .card-title { margin: 0; }
.clv-level { font-size: 11px; padding: 2px 9px; border-radius: 10px; font-weight: 500; }
.clv-level-high { background: #d1fae5; color: #065f46; }
.clv-level-mid { background: #dbeafe; color: #1e40af; }
.clv-level-low { background: #e5e7eb; color: #374151; }
.clv-amount { font-size: 24px; font-weight: 700; }
.clv-rows { display: flex; flex-direction: column; gap: 3px; }
.clv-row {
  display: flex; justify-content: space-between;
  font-size: 12px; color: var(--text-secondary);
}
.clv-row span:last-child { font-weight: 500; color: var(--text-primary); }
.clv-sub { font-size: 12px; color: var(--text-secondary); margin-top: 2px; }

/* Progress */
.progress-bar {
  height: 6px; background: var(--border-color); border-radius: 3px; overflow: hidden;
  margin-top: 6px;
}
.progress-bar.small { height: 5px; }
.progress-fill { height: 100%; border-radius: 3px; transition: width .5s ease; }
.progress-fill.green { background: #10b981; }
.progress-fill.yellow { background: #f59e0b; }
.progress-fill.red { background: #ef4444; }

/* Bottom Split */
.detail-split {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(320px, 1fr));
  gap: 16px;
}

/* Breakdown */
.breakdown-list { display: flex; flex-direction: column; gap: 10px; }
.breakdown-item { display: flex; align-items: center; gap: 10px; }
.breakdown-label { font-size: 13px; min-width: 80px; color: var(--text-secondary); }
.breakdown-score { font-size: 13px; font-weight: 600; min-width: 24px; text-align: right; }
.breakdown-item .progress-bar { flex: 1; margin-top: 0; }

/* Lifecycle Timeline */
.lifecycle-timeline { display: flex; align-items: flex-start; padding: 12px 0; flex-wrap: wrap; gap: 4px; }
.lifecycle-step { display: flex; flex-direction: column; align-items: center; position: relative; flex: 1; min-width: 50px; }
.step-dot {
  width: 12px; height: 12px; border-radius: 50%; background: var(--border-color);
  z-index: 1;
}
.lifecycle-step.active .step-dot { background: var(--primary); box-shadow: 0 0 0 3px rgba(59, 130, 246, .2); }
.lifecycle-step.done .step-dot { background: #10b981; }
.step-line {
  position: absolute; top: 5px; left: calc(50% + 8px); right: calc(-50% + 8px);
  height: 2px; background: var(--border-color);
}
.lifecycle-step.done .step-line { background: #10b981; }
.lifecycle-step:last-child .step-line { display: none; }
.step-label { font-size: 11px; margin-top: 6px; color: var(--text-secondary); text-align: center; white-space: nowrap; }
.lifecycle-step.active .step-label { color: var(--primary); font-weight: 600; }

/* Tags */
.tags-cloud { display: flex; flex-wrap: wrap; gap: 6px; }
.tag-badge {
  font-size: 12px; padding: 4px 10px; border-radius: 8px;
  background: var(--primary-bg, #eff6ff); color: var(--primary);
}

/* Info Grid */
.info-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 10px; }
.info-item { display: flex; flex-direction: column; gap: 2px; }
.info-key { font-size: 12px; color: var(--text-secondary); }
.info-val { font-size: 14px; font-weight: 500; }

.no-data { font-size: 13px; color: var(--text-secondary); }

@media (max-width: 640px) {
  .cards-row { grid-template-columns: repeat(2, 1fr); }
  .detail-split { grid-template-columns: 1fr; }
}
</style>
