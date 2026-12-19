<template>
  <div class="page-view">
    <PageHeader :title="`${$t('pl.cockpit.title')} · ${project.name || ''}`" :subtitle="$t('pl.cockpit.subtitle')">
      <router-link :to="`/projects/${projectId}`" class="btn btn-outline btn-sm">{{ $t('pl.cockpit.backToProject') }}</router-link>
    </PageHeader>

    <LoadingSpinner v-if="loading" :text="$t('common.loading')" />

    <template v-else>
      <!-- 阶段门时间线 -->
      <div class="card">
        <div class="card-header"><h3>{{ $t('pl.cockpit.gates') }}</h3></div>
        <div class="card-body">
          <div class="gate-track">
            <div
              v-for="code in gateCodes"
              :key="code"
              class="gate-node"
              :class="gateClass(code)"
            >
              <div class="gate-dot">{{ code }}</div>
              <div class="gate-name">{{ $t(`pl.gates.${code}`) }}</div>
              <div class="gate-status">{{ $t(`pl.gateStatus.${gateStatus(code)}`) }}</div>
              <button
                v-if="canAdvance(code)"
                class="btn btn-primary btn-sm"
                v-perm="'project:edit'"
                @click="openAdvance(code)"
              >{{ $t('pl.cockpit.advance') }}</button>
            </div>
          </div>
        </div>
      </div>

      <!-- 5 分钟周更新（四问表，缺口 #3）：本周完成自动汇总只读，PM 只补三项回答 -->
      <div class="card weekly-card">
        <div class="card-header">
          <h3>{{ $t('pl.weeklyUpdate.title') }}</h3>
          <span class="badge" :class="wuStatusBadge">{{ $t(wuStatusKey) }}</span>
          <span class="wu-period">{{ wu.report.reportPeriod }}</span>
        </div>
        <div class="card-body">
          <p class="hint">{{ $t('pl.weeklyUpdate.hint') }}</p>
          <div class="wu-auto">
            <div class="wu-stat"><b>{{ wu.report.tasksCompleted || 0 }}</b><span>{{ $t('pl.weeklyUpdate.tasksCompleted') }}</span></div>
            <div class="wu-stat"><b>{{ wu.report.tasksInProgress || 0 }}</b><span>{{ $t('pl.weeklyUpdate.tasksInProgress') }}</span></div>
            <div class="wu-stat"><b>{{ wu.report.tasksDelayed || 0 }}</b><span>{{ $t('pl.weeklyUpdate.tasksDelayed') }}</span></div>
            <div class="wu-stat"><b>{{ (wu.report.milestonesReached || []).length }}</b><span>{{ $t('pl.weeklyUpdate.milestonesReached') }}</span></div>
            <div class="wu-stat"><b>{{ (wu.report.risksNew || []).length }}</b><span>{{ $t('pl.weeklyUpdate.risksNew') }}</span></div>
            <div class="wu-stat"><b>{{ (wu.report.issuesUnresolved || []).length }}</b><span>{{ $t('pl.weeklyUpdate.issuesUnresolved') }}</span></div>
          </div>
          <p v-if="wuNames" class="wu-names">{{ wuNames }}</p>
          <p v-if="wu.report.lastWeekPlan" class="wu-names">{{ $t('pl.weeklyUpdate.lastWeekPlan') }}{{ wu.report.lastWeekPlan }}</p>
          <div class="wu-fields">
            <label class="form-field full">
              <span>{{ $t('pl.weeklyUpdate.planForNextWeek') }}</span>
              <textarea v-model="wuForm.planForNextWeek" rows="2"></textarea>
            </label>
            <label class="form-field full">
              <span>{{ $t('pl.weeklyUpdate.riskOverview') }}</span>
              <textarea v-model="wuForm.riskOverview" rows="2"></textarea>
            </label>
            <label class="form-field full">
              <span>{{ $t('pl.weeklyUpdate.coordinationNeeded') }}</span>
              <textarea v-model="wuForm.coordinationNeeded" rows="2"></textarea>
            </label>
          </div>
          <div class="wu-actions" v-perm="'project:edit'">
            <button class="btn btn-outline btn-sm" :disabled="savingWu" @click="saveWu(false)">{{ $t('pl.weeklyUpdate.save') }}</button>
            <button class="btn btn-primary btn-sm" :disabled="savingWu" @click="saveWu(true)">{{ $t('pl.weeklyUpdate.submit') }}</button>
          </div>
        </div>
      </div>

      <div class="cockpit-grid">
        <!-- 开票条件核对 -->
        <div class="card">
          <div class="card-header"><h3>{{ $t('pl.cockpit.billing') }}</h3></div>
          <div class="card-body">
            <p class="hint">{{ $t('pl.cockpit.billingHint') }}</p>
            <div v-if="billing.nodes && billing.nodes.length" class="table-wrap">
              <table class="table">
                <thead>
                  <tr>
                    <th>#</th>
                    <th>{{ $t('pl.cockpit.plannedAmount') }}</th>
                    <th>{{ $t('pl.cockpit.invoicedAmount') }}</th>
                    <th>{{ $t('pl.cockpit.paidAmount') }}</th>
                    <th>{{ $t('common.status') }}</th>
                  </tr>
                </thead>
                <tbody>
                  <tr v-for="n in billing.nodes" :key="n.paymentPlanId">
                    <td>{{ n.installmentNo }}</td>
                    <td>{{ fmtMoney(n.plannedAmount) }}</td>
                    <td>{{ fmtMoney(n.invoicedAmount) }}</td>
                    <td>{{ fmtMoney(n.paidAmount) }}</td>
                    <td>
                      <span v-if="n.billingReady" class="badge badge-success">{{ $t('pl.cockpit.billingReady') }}</span>
                      <span v-else-if="n.fullyInvoiced" class="badge badge-default">{{ $t('pl.cockpit.fullyInvoiced') }}</span>
                      <span v-else-if="n.acceptancePassed" class="badge badge-info">{{ $t('pl.cockpit.acceptancePassed') }}</span>
                      <span v-else class="badge badge-warning">{{ $t('pl.cockpit.noAcceptance') }}</span>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
            <EmptyState v-else :description="$t('pl.cockpit.noAcceptance')" />
          </div>
        </div>

        <!-- 整改行动项 -->
        <div class="card">
          <div class="card-header"><h3>{{ $t('pl.cockpit.conditions') }}</h3></div>
          <div class="card-body">
            <div v-if="conditions.length" class="table-wrap">
              <table class="table">
                <thead><tr><th>{{ $t('pl.cockpit.conditionDesc') }}</th><th>{{ $t('pl.cockpit.conditionDue') }}</th><th>{{ $t('common.status') }}</th><th></th></tr></thead>
                <tbody>
                  <tr v-for="gc in conditions" :key="gc.id">
                    <td>{{ gc.description }}</td>
                    <td>{{ gc.dueDate || '-' }}</td>
                    <td><span class="badge" :class="condBadge(gc.status)">{{ $t(`pl.conditionStatus.${gc.status}`) }}</span></td>
                    <td>
                      <button
                        v-if="gc.status !== 'done' && gc.status !== 'waived'"
                        class="btn-ghost btn-sm"
                        v-perm="'project:edit'"
                        @click="markConditionDone(gc)"
                      >{{ $t('pl.myWork.markDone') }}</button>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
            <EmptyState v-else :description="$t('pl.myWork.emptyConditions')" />
          </div>
        </div>
      </div>

      <div class="cockpit-grid">
        <!-- 健康度趋势 -->
        <div class="card">
          <div class="card-header"><h3>{{ $t('pl.cockpit.health') }}</h3></div>
          <div class="card-body">
            <div v-if="health.length" class="health-list">
              <div v-for="hs in health.slice(0, 12)" :key="hs.id" class="health-row">
                <span class="badge" :class="healthBadge(hs.status)">{{ $t(`pl.health.${hs.status}`) }}</span>
                <span class="health-score" v-if="hs.score">{{ hs.score }}</span>
                <span class="health-time">{{ (hs.createdAt || '').slice(0, 10) }}</span>
                <span class="health-src">{{ hs.source }}</span>
              </div>
            </div>
            <EmptyState v-else :description="$t('pl.cockpit.noHealth')" />
          </div>
        </div>

        <!-- 基线版本 -->
        <div class="card">
          <div class="card-header"><h3>{{ $t('pl.cockpit.baselines') }}</h3></div>
          <div class="card-body">
            <div v-if="baselines.length" class="table-wrap">
              <table class="table">
                <thead><tr><th>v</th><th>{{ $t('pl.cockpit.baselines') }}</th><th>{{ $t('common.date') }}</th></tr></thead>
                <tbody>
                  <tr v-for="b in baselines" :key="b.id">
                    <td>v{{ b.version }}</td>
                    <td style="max-width:260px;font-size:13px;color:var(--text-secondary)">{{ b.scopeSummary || '-' }}</td>
                    <td>{{ (b.approvedAt || b.createdAt || '').slice(0, 10) }}</td>
                  </tr>
                </tbody>
              </table>
            </div>
            <EmptyState v-else :description="$t('pl.cockpit.noBaselines')" />
          </div>
        </div>
      </div>
    </template>

    <!-- 推进阶段门弹窗 -->
    <AppModal v-model="showAdvance" :title="`${$t('pl.cockpit.advance')} · ${$t(`pl.gates.${advanceGate}`)}`" size="large">
      <div class="form-grid">
        <label class="form-field">
          <span>{{ $t('pl.cockpit.decision') }}</span>
          <select v-model="advanceForm.decision">
            <option value="passed">{{ $t('pl.cockpit.passed') }}</option>
            <option value="conditional_pass">{{ $t('pl.cockpit.conditionalPass') }}</option>
            <option value="failed">{{ $t('pl.cockpit.failed') }}</option>
          </select>
        </label>
        <label class="form-field" v-if="advanceForm.decision !== 'failed'">
          <span>{{ $t('pl.cockpit.nextReview') }}</span>
          <input type="date" v-model="advanceForm.nextReviewAt" />
        </label>
        <label class="form-field full">
          <span>{{ $t('pl.cockpit.comment') }}</span>
          <textarea v-model="advanceForm.comment" rows="2"></textarea>
        </label>
      </div>

      <!-- 必备产物（passed 时校验） -->
      <div v-if="advanceForm.decision === 'passed'" class="artifact-block">
        <h4>{{ $t('pl.cockpit.artifacts') }}</h4>
        <div class="form-grid">
          <label class="form-field full" v-for="key in requiredArtifacts" :key="key">
            <span>{{ $t(`pl.artifactLabels.${key}`) }}</span>
            <input type="text" v-model="advanceForm.artifacts[key]" :placeholder="$t('pl.cockpit.artifactMissing')" />
          </label>
        </div>
      </div>

      <!-- 整改行动项（conditional_pass 时必填） -->
      <div v-if="advanceForm.decision === 'conditional_pass'" class="artifact-block">
        <h4>{{ $t('pl.cockpit.conditions') }}</h4>
        <div v-for="(cond, idx) in advanceForm.conditions" :key="idx" class="cond-row">
          <input type="text" v-model="cond.description" :placeholder="$t('pl.cockpit.conditionDesc')" />
          <input type="text" v-model="cond.ownerId" :placeholder="$t('pl.cockpit.conditionOwner')" />
          <input type="date" v-model="cond.dueDate" />
          <button class="btn-ghost btn-sm" @click="advanceForm.conditions.splice(idx, 1)">✕</button>
        </div>
        <button class="btn btn-outline btn-sm" @click="advanceForm.conditions.push({ description: '', ownerId: '', dueDate: '' })">+ {{ $t('pl.cockpit.addCondition') }}</button>
      </div>

      <template #footer>
        <button class="btn btn-outline" @click="showAdvance = false">{{ $t('common.cancel') }}</button>
        <button class="btn btn-primary" :disabled="submitting" @click="submitAdvance">{{ $t('pl.cockpit.submit') }}</button>
      </template>
    </AppModal>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { api } from '@/stores/app'
import PageHeader from '@/components/common/PageHeader.vue'
import AppModal from '@/components/common/AppModal.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'

const route = useRoute()
const { t } = useI18n()
const projectId = route.params.id

const gateCodes = ['G0', 'G1', 'G2', 'G3', 'G4']
// 与后端 requiredGateArtifacts 对齐
const GATE_ARTIFACTS = {
  G0: ['contractId', 'scopeSummary', 'projectManager', 'customerContact', 'acceptanceCriteria'],
  G1: ['milestones', 'keyTasks', 'members', 'topRisks', 'deliverables', 'paymentNodes'],
  G2: ['deliverables', 'qualityEvidence', 'deploymentRecord', 'openIssues'],
  G3: ['acceptanceRecord', 'acceptanceAttachments', 'customerConclusion', 'leftoverItems'],
  G4: ['leftoverDisposition', 'retroConclusion', 'knowledgeDeposit', 'handover', 'billingStatus'],
}

const loading = ref(true)
const submitting = ref(false)
const project = ref({})
const gates = ref([])
const conditions = ref([])
const baselines = ref([])
const health = ref([])
const billing = ref({ nodes: [] })

const showAdvance = ref(false)
const advanceGate = ref('G0')
const advanceForm = ref({ decision: 'passed', comment: '', nextReviewAt: '', artifacts: {}, conditions: [] })

// ── 5 分钟周更新 ──
const wu = ref({ isDraft: true, report: {} })
const wuForm = ref({ planForNextWeek: '', riskOverview: '', coordinationNeeded: '' })
const savingWu = ref(false)
const wuStatusKey = computed(() => {
  if (wu.value.report?.status === 'submitted') return 'pl.weeklyUpdate.submitted'
  return wu.value.isDraft ? 'pl.weeklyUpdate.draftAuto' : 'pl.weeklyUpdate.draftSaved'
})
const wuStatusBadge = computed(() => (wu.value.report?.status === 'submitted' ? 'badge-success' : 'badge-default'))
const wuNames = computed(() => {
  const r = wu.value.report || {}
  return [...(r.milestonesReached || []), ...(r.risksNew || []), ...(r.issuesUnresolved || [])].join(' · ')
})

function applyWu(data) {
  if (!data) return
  wu.value = { isDraft: !!data.isDraft, report: data.report || {} }
  const r = data.report || {}
  wuForm.value = {
    planForNextWeek: r.planForNextWeek || '',
    riskOverview: r.riskOverview || '',
    coordinationNeeded: r.coordinationNeeded || '',
  }
}

async function saveWu(submit) {
  savingWu.value = true
  try {
    const res = await api.put(`/projects/${projectId}/weekly-update`, { ...wuForm.value, submit })
    applyWu(res.data?.data)
  } catch (e) {
    alert(e.response?.data?.message || e.message || 'error')
  } finally {
    savingWu.value = false
  }
}

const requiredArtifacts = computed(() => GATE_ARTIFACTS[advanceGate.value] || [])

const gateMap = computed(() => Object.fromEntries(gates.value.map(g => [g.gateCode, g])))
const gateStatus = code => gateMap.value[code]?.status || 'pending'
// 仅当前待决策门可推进：第一个非 passed 的门
const currentGateIndex = computed(() => {
  for (let i = 0; i < gateCodes.length; i++) {
    if (gateStatus(gateCodes[i]) !== 'passed') return i
  }
  return gateCodes.length
})
const canAdvance = code => gateStatus(code) === 'pending' && gateCodes.indexOf(code) === currentGateIndex.value
const gateClass = code => {
  const s = gateStatus(code)
  return { 'gate-passed': s === 'passed', 'gate-conditional': s === 'conditional_pass', 'gate-failed': s === 'failed', 'gate-current': canAdvance(code) }
}

const fmtMoney = v => `¥${Number(v || 0).toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`
const condBadge = s => ({ open: 'badge-warning', in_progress: 'badge-info', done: 'badge-success', overdue: 'badge-danger', waived: 'badge-default' })[s] || 'badge-default'
const healthBadge = s => ({ green: 'badge-success', yellow: 'badge-warning', red: 'badge-danger' })[s] || 'badge-default'

function openAdvance(code) {
  advanceGate.value = code
  advanceForm.value = { decision: 'passed', comment: '', nextReviewAt: '', artifacts: {}, conditions: [] }
  for (const k of GATE_ARTIFACTS[code] || []) advanceForm.value.artifacts[k] = ''
  showAdvance.value = true
}

async function submitAdvance() {
  submitting.value = true
  try {
    const payload = {
      decision: advanceForm.value.decision,
      comment: advanceForm.value.comment,
      nextReviewAt: advanceForm.value.nextReviewAt,
      artifacts: advanceForm.value.artifacts,
      conditions: advanceForm.value.decision === 'conditional_pass' ? advanceForm.value.conditions : [],
    }
    await api.post(`/projects/${projectId}/stage-gates/${advanceGate.value}/advance`, payload)
    showAdvance.value = false
    await loadData()
  } catch (e) {
    alert(e.response?.data?.message || e.message || t('common.confirm'))
  } finally {
    submitting.value = false
  }
}

async function markConditionDone(gc) {
  try {
    await api.put(`/gate-conditions/${gc.id}`, { status: 'done' })
    await loadData()
  } catch (e) { alert(e.response?.data?.message || 'error') }
}

async function loadData() {
  try {
    const [pj, gt, gc, bl, hs, bc, wk] = await Promise.all([
      api.get(`/projects/${projectId}`),
      api.get(`/projects/${projectId}/stage-gates`),
      api.get(`/projects/${projectId}/gate-conditions`),
      api.get(`/projects/${projectId}/baselines`),
      api.get(`/projects/${projectId}/health-snapshots`),
      api.get(`/projects/${projectId}/billing-conditions`),
      api.get(`/projects/${projectId}/weekly-update`),
    ])
    project.value = pj.data?.data || {}
    gates.value = gt.data?.data || []
    conditions.value = gc.data?.data || []
    baselines.value = bl.data?.data || []
    health.value = hs.data?.data || []
    billing.value = bc.data?.data || { nodes: [] }
    applyWu(wk.data?.data)
  } catch (e) {
    alert(e.response?.data?.message || 'load error')
  } finally {
    loading.value = false
  }
}

onMounted(loadData)
</script>

<style scoped>
.cockpit-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 16px; margin-top: 16px; }
@media (max-width: 960px) { .cockpit-grid { grid-template-columns: 1fr; } }
.gate-track { display: flex; gap: 8px; flex-wrap: wrap; }
.gate-node { flex: 1; min-width: 150px; border: 1px solid var(--border, #e5e7eb); border-radius: 10px; padding: 14px; text-align: center; background: var(--card-bg, #fff); }
.gate-dot { width: 40px; height: 40px; line-height: 40px; border-radius: 50%; margin: 0 auto 8px; font-weight: 700; background: #e5e7eb; color: #6b7280; }
.gate-name { font-size: 13px; font-weight: 600; }
.gate-status { font-size: 12px; color: var(--text-tertiary, #9ca3af); margin: 4px 0 8px; }
.gate-passed { border-color: #10b981; }
.gate-passed .gate-dot { background: #10b981; color: #fff; }
.gate-conditional { border-color: #f59e0b; }
.gate-conditional .gate-dot { background: #f59e0b; color: #fff; }
.gate-failed { border-color: #ef4444; }
.gate-failed .gate-dot { background: #ef4444; color: #fff; }
.gate-current { box-shadow: 0 0 0 2px rgba(59, 130, 246, 0.4); }
.hint { font-size: 12px; color: var(--text-tertiary, #9ca3af); margin-bottom: 10px; }
.health-list { display: flex; flex-direction: column; gap: 8px; }
.health-row { display: flex; align-items: center; gap: 10px; font-size: 13px; }
.health-score { font-weight: 600; }
.health-time, .health-src { color: var(--text-tertiary, #9ca3af); font-size: 12px; }
.form-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; }
.form-field { display: flex; flex-direction: column; gap: 4px; font-size: 13px; }
.form-field.full { grid-column: 1 / -1; }
.form-field input, .form-field select, .form-field textarea { padding: 8px; border: 1px solid var(--border, #e5e7eb); border-radius: 6px; font: inherit; }
.artifact-block { margin-top: 16px; }
.artifact-block h4 { font-size: 14px; margin-bottom: 10px; }
.cond-row { display: grid; grid-template-columns: 2fr 1fr 1fr auto; gap: 8px; margin-bottom: 8px; }
.cond-row input { padding: 8px; border: 1px solid var(--border, #e5e7eb); border-radius: 6px; font: inherit; }
.weekly-card { margin-top: 16px; }
.weekly-card .card-header { display: flex; align-items: center; gap: 8px; }
.wu-period { font-size: 12px; color: var(--text-tertiary, #9ca3af); margin-left: auto; }
.wu-auto { display: flex; gap: 18px; flex-wrap: wrap; margin: 10px 0; }
.wu-stat { display: flex; align-items: baseline; gap: 6px; font-size: 13px; color: var(--text-secondary, #6b7280); }
.wu-stat b { font-size: 18px; color: var(--text-primary, #111827); }
.wu-names { font-size: 12px; color: var(--text-secondary, #6b7280); margin-bottom: 10px; }
.wu-fields { display: grid; gap: 10px; margin-bottom: 12px; }
.wu-actions { display: flex; gap: 8px; }
</style>
