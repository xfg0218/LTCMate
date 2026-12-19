<template>
  <div class="page-view">
    <AcquisitionOverview
      icon="◎"
      :title="$t('lead.title')"
      :desc="$t('lead.overviewDesc')"
      :stats="leadStats"
    >
      <template #actions>
        <button class="btn btn-outline" @click="openDedupeScan">{{ $t('lead.batchDedupe') }}</button>
        <button class="btn btn-outline" @click="openReferralBoard">{{ $t('lead.referralBoard') }}</button>
        <button class="btn btn-outline" @click="poolTab = !poolTab">
          {{ poolTab ? $t('lead.backToList') : $t('lead.pool') }}
        </button>
        <button class="btn btn-primary" v-perm="'lead:edit'" @click="openCreate">+ {{ $t('lead.create') }}</button>
      </template>
    </AcquisitionOverview>

    <!-- 筛选工具栏 -->
    <div class="aq-toolbar" v-if="!poolTab">
      <div class="search-box">
        <span class="search-icon">⌕</span>
        <input class="form-input" v-model="search" :placeholder="$t('lead.searchPlaceholder')" />
      </div>
      <div class="aq-chip" :class="{ active: statusFilter === 'all' }" @click="statusFilter = 'all'">{{ $t('lead.all') }}</div>
      <div class="aq-chip" :class="{ active: statusFilter === 'new' }" @click="statusFilter = 'new'">
        {{ $t('lead.new') }} <span class="aq-chip-count">{{ leadsByStatus('new').length }}</span>
      </div>
      <div class="aq-chip" :class="{ active: statusFilter === 'assigned' }" @click="statusFilter = 'assigned'">
        {{ $t('lead.assigned') }} <span class="aq-chip-count">{{ leadsByStatus('assigned').length }}</span>
      </div>
      <div class="aq-chip" :class="{ active: statusFilter === 'following' }" @click="statusFilter = 'following'">
        {{ $t('lead.following') }} <span class="aq-chip-count">{{ leadsByStatus('following').length }}</span>
      </div>
      <div class="aq-chip" :class="{ active: statusFilter === 'converted' }" @click="statusFilter = 'converted'">
        {{ $t('lead.converted') }} <span class="aq-chip-count">{{ leadsByStatus('converted').length }}</span>
      </div>
      <div class="aq-chip" :class="{ active: statusFilter === 'closed' }" @click="statusFilter = 'closed'">
        {{ $t('lead.closed') }} <span class="aq-chip-count">{{ leadsByStatus('closed').length }}</span>
      </div>
    </div>

    <div v-if="poolTab" class="aq-callout">
      <span>📦 {{ $t('lead.poolCallout') }}</span>
      <span class="aq-callout-sub">{{ $t('lead.poolCalloutSub') }}</span>
    </div>

    <div v-if="loading" style="text-align:center;padding:40px;color:var(--text-tertiary)">{{ $t('lead.loadingText') }}</div>

    <template v-else>
      <div class="aq-count">{{ $t('lead.showingCount', { count: filteredLeads.length }) }}</div>
      <EmptyState v-if="filteredLeads.length === 0" icon="◎"
        :title="poolTab ? $t('lead.poolNoLeads') : $t('lead.noLeads')"
        :description="$t('lead.emptyDescription')" />
      <div v-else class="aq-grid">
        <div v-for="l in filteredLeads" :key="l.id" class="aq-card" :data-tone="cardTone(l.status)">
          <div class="aq-card-head">
            <div class="aq-card-title"><router-link :to="`/leads/${l.id}`">{{ l.companyName }}</router-link></div>
            <div class="aq-card-badges">
              <span class="badge" :class="statusBadge(l.status)">{{ statusLabel(l.status) }}</span>
              <span v-if="l.grade" class="grade-badge" :class="'grade-' + l.grade">{{ gradeLabel(l.grade) }}</span>
              <span v-if="l.mqlStatus === 'mql'" class="badge badge-info" style="font-size:11px;" :title="$t('lead.mqlTitle')">MQL</span>
              <span v-if="l.sqlStatus === 'sql'" class="badge badge-success" style="font-size:11px;" :title="$t('lead.sqlTitle')">SQL</span>
            </div>
          </div>
          <div v-if="(l.tags && l.tags.length) || (l.cleaningStatus && l.cleaningStatus !== 'clean') || l.validated || (!l.validated && l.status !== 'new' && l.ownerId) || l.responseMinutes > 0" class="aq-card-tags">
            <span v-for="tag in (l.tags || []).slice(0, 3)" :key="tag" class="aq-tag">{{ tag }}</span>
            <span v-if="l.cleaningStatus && l.cleaningStatus !== 'clean'" class="cleaning-badge" :class="'cleaning-' + l.cleaningStatus">
              {{ cleaningLabel(l.cleaningStatus) }}
            </span>
            <span v-if="l.validated" class="verify-badge" :title="$t('lead.validated')">✓ {{ verifyMethodLabel(l.verifyMethod) }}</span>
            <span v-if="!l.validated && l.status !== 'new' && l.ownerId" class="verify-badge unverified" :title="$t('lead.notValidated')">⚠ {{ $t('lead.notValidated') }}</span>
            <span v-if="l.responseMinutes > 0" class="sla-text" :class="{ 'sla-over': l.responseMinutes > 5 }">
              {{ $t('lead.responseMinutesText', { minutes: l.responseMinutes }) }}
            </span>
          </div>
          <div class="aq-card-meta">
            <div class="aq-meta">
              <div class="aq-meta-label">{{ $t('lead.contactName') }}</div>
              <div class="aq-meta-value">{{ l.contactName }}<div style="font-size:12px;color:var(--text-3);">{{ l.phone }}</div></div>
            </div>
            <div class="aq-meta">
              <div class="aq-meta-label">{{ $t('lead.sourceLabel') }}</div>
              <div class="aq-meta-value"><span class="source-badge">{{ sourceLabel(l.sourcePrimary, l.sourceSecondary) }}</span></div>
            </div>
            <div class="aq-meta"><div class="aq-meta-label">{{ $t('lead.owner') }}</div><div class="aq-meta-value">{{ l.owner || '—' }}</div></div>
            <div class="aq-meta"><div class="aq-meta-label">{{ $t('lead.createdAt') }}</div><div class="aq-meta-value">{{ l.createdAt }}</div></div>
          </div>
          <div class="aq-card-bar">
            <div class="aq-bar">
              <div class="aq-bar-fill" :style="{ width: l.score + '%', background: scoreColor(l.score) }"></div>
            </div>
            <span class="aq-bar-num">{{ l.score }}</span>
          </div>
          <div class="aq-card-foot">
            <div class="aq-card-info">{{ l.owner || '—' }} · {{ l.createdAt }}</div>
            <div class="aq-card-actions">
              <button v-if="poolTab" class="btn-ghost btn-sm btn-action" @click="handleClaim(l)">{{ $t('lead.claimAction') }}</button>
              <button v-else-if="l.status === 'new'" class="btn-ghost btn-sm btn-action" @click="openAssign(l)">{{ $t('lead.assignAction') }}</button>
              <button v-if="l.status !== 'converted' && l.status !== 'closed' && l.ownerId && !poolTab" class="btn-ghost btn-sm" @click="handleReclaim(l)">{{ $t('lead.reclaimAction') }}</button>
              <button v-if="l.status !== 'converted' && l.status !== 'closed' && !poolTab" class="btn-ghost btn-sm btn-action" @click="openConvert(l)">{{ $t('lead.convertAction') }}</button>
              <button v-if="!l.validated && !poolTab" class="btn-ghost btn-sm" @click="handleVerify(l)" :title="$t('lead.verifyAction')">☑</button>
              <button v-if="!l.autoCompleted && !poolTab" class="btn-ghost btn-sm" @click="handleAutoComplete(l)" :title="$t('lead.autoCompleteAction')">⚡</button>
              <button v-if="!poolTab" class="btn-ghost btn-sm" @click="handleDelete(l)">✕</button>
            </div>
          </div>
        </div>
      </div>
    </template>

    <!-- Create/Edit Modal -->
    <Teleport to="body">
      <div v-if="showModal" class="modal-overlay" @click.self="showModal = false">
        <div class="modal" style="width:580px;">
          <div class="modal-header">
            <h3>{{ editingId ? $t('lead.editTitle') : $t('lead.createTitle') }}</h3>
            <button class="btn-ghost btn-icon" @click="showModal = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">{{ $t('lead.companyName') }} *</label>
                <input class="form-input" v-model="form.companyName" :placeholder="$t('lead.companyNamePlaceholder')" @blur="checkDup" />
                <span v-if="dupWarning" style="color:#f59e0b;font-size:12px;">{{ $t('lead.dupExactHit') }}</span>
                <span v-else-if="fuzzySuspects.length" style="color:#3b82f6;font-size:12px;">
                  {{ $t('lead.fuzzySuspectsLabel') }}{{ fuzzySuspects.map(s => s.companyName + '(' + Math.round(s.similarity * 100) + '%)').join('、') }}
                </span>
              </div>
              <div class="form-group">
                <label class="form-label">{{ $t('lead.contactName') }} *</label>
                <input class="form-input" v-model="form.contactName" :placeholder="$t('lead.contactNamePlaceholder')" />
              </div>
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">{{ $t('lead.phone') }} *</label>
                <input class="form-input" v-model="form.phone" :placeholder="$t('lead.phonePlaceholder')" @blur="checkDup" />
              </div>
              <div class="form-group">
                <label class="form-label">{{ $t('lead.email') }}</label>
                <input class="form-input" v-model="form.email" :placeholder="$t('lead.emailPlaceholder')" />
              </div>
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">{{ $t('lead.sourcePrimary') }}</label>
                <select class="form-input" v-model="form.sourcePrimary" @change="form.sourceSecondary = ''">
                  <option value="">{{ $t('lead.selectSource') }}</option>
                  <option v-for="cat in dataStore.leadSources" :key="cat.key" :value="cat.key">{{ cat.label }}</option>
                </select>
              </div>
              <div class="form-group">
                <label class="form-label">{{ $t('lead.sourceSecondary') }}</label>
                <select class="form-input" v-model="form.sourceSecondary">
                  <option value="">{{ $t('lead.selectPlaceholder') }}</option>
                  <option v-for="opt in secondaryOptions" :key="opt.key" :value="opt.key">{{ opt.label }}</option>
                </select>
              </div>
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">{{ $t('lead.industry') }}</label>
                <input class="form-input" v-model="form.industry" :placeholder="$t('lead.industry')" />
              </div>
              <div class="form-group">
                <label class="form-label">{{ $t('lead.scale') }}</label>
                <select class="form-input" v-model="form.scale">
                  <option value="">{{ $t('lead.selectPlaceholder') }}</option>
                  <option value="large">{{ $t('lead.scale_large') }}</option>
                  <option value="medium">{{ $t('lead.scale_medium') }}</option>
                  <option value="small">{{ $t('lead.scale_small') }}</option>
                </select>
              </div>
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">{{ $t('lead.region') }}</label>
                <input class="form-input" v-model="form.region" :placeholder="$t('lead.regionPlaceholder')" />
              </div>
              <div class="form-group">
                <label class="form-label">{{ $t('lead.sourceActivity') }}</label>
                <input class="form-input" v-model="form.sourceActivity" :placeholder="$t('lead.activityPlaceholder')" />
              </div>
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">{{ $t('lead.referrerType') }}</label>
                <select class="form-input" v-model="form.referrerType">
                  <option value="">{{ $t('lead.referrerNone') }}</option>
                  <option value="customer">{{ $t('lead.referrerCustomer') }}</option>
                  <option value="partner">{{ $t('lead.referrerPartner') }}</option>
                  <option value="user">{{ $t('lead.referrerUser') }}</option>
                </select>
              </div>
              <div class="form-group">
                <label class="form-label">{{ $t('lead.referrerName') }}</label>
                <input class="form-input" v-model="form.referrerName" :placeholder="$t('lead.referrerNamePlaceholder')" :disabled="!form.referrerType" />
              </div>
            </div>
            <div class="form-group">
              <label class="form-label">{{ $t('lead.demand') }}</label>
              <textarea class="form-input" v-model="form.demand" rows="2" :placeholder="$t('lead.demandPlaceholder')"></textarea>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showModal = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="handleSubmit" :disabled="!form.companyName || !form.contactName || !form.phone || submitting">
              {{ submitting ? '...' : $t('common.save') }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- Assign Modal -->
    <Teleport to="body">
      <div v-if="showAssign" class="modal-overlay" @click.self="showAssign = false">
        <div class="modal" style="width:400px;">
          <div class="modal-header">
            <h3>{{ $t('lead.assign') }}</h3>
            <button class="btn-ghost btn-icon" @click="showAssign = false">✕</button>
          </div>
          <div class="modal-body">
            <p style="margin-bottom:16px;color:var(--text-secondary);">{{ $t('lead.assignDesc', { name: assignTarget?.companyName }) }}</p>
            <div class="form-group">
              <label class="form-label">{{ $t('lead.owner') }}</label>
              <select class="form-input" v-model="assignForm.ownerId">
                <option value="">{{ $t('lead.selectOwner') }}</option>
                <option v-for="u in salesUsers" :key="u.id" :value="u.id">{{ u.name }} ({{ u.username }})</option>
              </select>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showAssign = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="handleAssign" :disabled="!assignForm.ownerId">{{ $t('lead.confirmAssign') }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- Convert Modal -->
    <Teleport to="body">
      <div v-if="showConvert" class="modal-overlay" @click.self="showConvert = false">
        <div class="modal" style="width:480px;">
          <div class="modal-header">
            <h3>{{ $t('lead.convert') }}</h3>
            <button class="btn-ghost btn-icon" @click="showConvert = false">✕</button>
          </div>
          <div class="modal-body">
            <p style="margin-bottom:16px;color:var(--text-secondary);">{{ $t('lead.convertDesc', { name: convertTarget?.companyName }) }}</p>
            <div class="form-group">
              <label class="form-label">{{ $t('lead.customerName') }} *</label>
              <input class="form-input" v-model="convertForm.name" :placeholder="$t('lead.customerName')" />
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">{{ $t('lead.type') }}</label>
                <select class="form-input" v-model="convertForm.type">
                  <option value="enterprise">{{ $t('lead.typeEnterprise') }}</option>
                  <option value="partner">{{ $t('lead.typePartner') }}</option>
                  <option value="normal">{{ $t('lead.typeNormal') }}</option>
                </select>
              </div>
              <div class="form-group">
                <label class="form-label">{{ $t('lead.level') }}</label>
                <select class="form-input" v-model="convertForm.level">
                  <option value="A">A</option>
                  <option value="B">B</option>
                  <option value="C">C</option>
                </select>
              </div>
            </div>
            <div class="form-group">
              <label class="form-label">{{ $t('lead.industry') }}</label>
              <input class="form-input" v-model="convertForm.industry" :placeholder="$t('lead.autoFillPlaceholder')" />
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showConvert = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="handleConvert" :disabled="!convertForm.name">{{ $t('lead.confirmConvert') }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- Dedupe Scan Modal (#31) -->
    <Teleport to="body">
      <div v-if="showDedupe" class="modal-overlay" @click.self="showDedupe = false">
        <div class="modal" style="width:720px;max-height:86vh;display:flex;flex-direction:column;">
          <div class="modal-header">
            <h3>{{ $t('lead.dedupeScanTitle') }}</h3>
            <button class="btn-ghost btn-icon" @click="showDedupe = false">✕</button>
          </div>
          <div class="modal-body" style="overflow-y:auto;">
            <div v-if="dedupeLoading" style="text-align:center;padding:24px;color:var(--text-tertiary)">{{ $t('lead.scanning') }}</div>
            <div v-else-if="!dedupeGroups.length" style="text-align:center;padding:24px;color:var(--text-tertiary)">{{ $t('lead.noDuplicates') }}</div>
            <div v-for="(g, gi) in dedupeGroups" :key="gi" class="dedupe-group">
              <div class="dedupe-group-title">{{ $t('lead.groupLabel', { index: gi + 1 }) }} · {{ g.reason }}</div>
              <table class="table" style="font-size:13px;">
                <thead>
                  <tr><th>{{ $t('lead.companyName') }}</th><th>{{ $t('lead.contactName') }}</th><th>{{ $t('lead.phone') }}</th><th>{{ $t('lead.status') }}</th><th>{{ $t('lead.owner') }}</th><th></th></tr>
                </thead>
                <tbody>
                  <tr v-for="(it, ii) in g.items" :key="it.id">
                    <td>{{ it.companyName }}<span v-if="ii === 0" class="mini-tag" style="margin-left:6px;">{{ $t('lead.keepLabel') }}</span></td>
                    <td>{{ it.contactName }}</td>
                    <td>{{ it.phone }}</td>
                    <td>{{ statusLabel(it.status) }}</td>
                    <td>{{ it.owner || '—' }}</td>
                    <td>
                      <button v-if="ii > 0 && it.status !== 'converted'" class="btn-ghost btn-sm btn-action" @click="handleMerge(it, g.items[0])">{{ $t('lead.mergeToFirst') }}</button>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- Referral Board Modal (#8) -->
    <Teleport to="body">
      <div v-if="showReferral" class="modal-overlay" @click.self="showReferral = false">
        <div class="modal" style="width:760px;max-height:86vh;display:flex;flex-direction:column;">
          <div class="modal-header">
            <h3>{{ $t('lead.referralBoard') }}</h3>
            <button class="btn-ghost btn-icon" @click="showReferral = false">✕</button>
          </div>
          <div class="modal-body" style="overflow-y:auto;">
            <div v-if="referralStats" class="referral-cards">
              <div class="referral-card"><div class="referral-num">{{ referralStats.totalReferralLeads }}</div><div class="referral-label">{{ $t('lead.referralLeads') }}</div></div>
              <div class="referral-card"><div class="referral-num">{{ referralStats.converted }}</div><div class="referral-label">{{ $t('lead.convertedCount') }}</div></div>
              <div class="referral-card"><div class="referral-num">{{ referralStats.conversionRate }}%</div><div class="referral-label">{{ $t('lead.conversionRateLabel') }}</div></div>
              <div class="referral-card"><div class="referral-num">¥{{ referralStats.pendingAmount.toFixed(0) }}</div><div class="referral-label">{{ $t('lead.pendingReward') }}</div></div>
              <div class="referral-card"><div class="referral-num">¥{{ referralStats.paidAmount.toFixed(0) }}</div><div class="referral-label">{{ $t('lead.paidReward') }}</div></div>
            </div>
            <h4 style="margin:16px 0 8px;font-size:14px;">{{ $t('lead.rewardRecords') }}</h4>
            <table class="table" style="font-size:13px;">
              <thead>
                <tr><th>{{ $t('lead.referrer') }}</th><th>{{ $t('lead.leadName') }}</th><th>{{ $t('lead.ruleName') }}</th><th>{{ $t('lead.amount') }}</th><th>{{ $t('lead.status') }}</th><th></th></tr>
              </thead>
              <tbody>
                <tr v-if="!referralRewards.length"><td colspan="6" style="text-align:center;padding:20px;color:var(--text-tertiary)">{{ $t('lead.noRewards') }}</td></tr>
                <tr v-for="rr in referralRewards" :key="rr.id">
                  <td>{{ rr.referrerName || rr.referrerId }}<span class="mini-tag" style="margin-left:6px;">{{ referrerTypeLabel(rr.referrerType) }}</span></td>
                  <td>{{ rr.leadName }}</td>
                  <td>{{ rr.ruleName }}</td>
                  <td>¥{{ Number(rr.amount).toFixed(0) }}</td>
                  <td><span class="badge" :class="rewardBadge(rr.status)">{{ rewardLabel(rr.status) }}</span></td>
                  <td style="white-space:nowrap;">
                    <button v-if="rr.status === 'pending'" class="btn-ghost btn-sm btn-action" @click="handleReward(rr, 'approved')">{{ $t('lead.approveReward') }}</button>
                    <button v-if="rr.status === 'approved'" class="btn-ghost btn-sm btn-action" @click="handleReward(rr, 'paid')">{{ $t('lead.payReward') }}</button>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, reactive } from 'vue'
import { useI18n } from 'vue-i18n'
import { useDataStore } from '@/stores/data'
import { api } from '@/stores/app'
import { useToast } from '@/composables/useToast'
import AcquisitionOverview from '@/components/common/AcquisitionOverview.vue'
import EmptyState from '@/components/common/EmptyState.vue'

const { t } = useI18n()
const dataStore = useDataStore()
const toast = useToast()

// 线索总览 KPI:全部从已加载线索数据计算
const leadStats = computed(() => {
  const all = dataStore.leads
  const converted = all.filter(l => l.status === 'converted').length
  const following = all.filter(l => l.status === 'following' || l.status === 'assigned').length
  const thisMonth = new Date().toISOString().slice(0, 7)
  const monthNew = all.filter(l => (l.createdAt || '').slice(0, 7) === thisMonth).length
  const rate = all.length ? Math.round(converted / all.length * 100) : 0
  return [
    { label: t('lead.totalLeads'), value: all.length, tone: 'primary' },
    { label: t('lead.followingCount'), value: following, hint: t('lead.assignedCount', { count: all.filter(l => l.status === 'assigned').length }) },
    { label: t('lead.convertedCustomers'), value: converted, hint: t('lead.conversionRateHint', { rate }), hintTone: rate >= 20 ? 'up' : '' },
    { label: t('lead.monthNew'), value: monthNew, hint: t('lead.unverifiedCount', { count: all.filter(l => !l.validated && l.status !== 'new').length }), tone: 'accent' },
  ]
})
const search = ref('')
const statusFilter = ref('all')
const poolTab = ref(false)
const showModal = ref(false)
const showAssign = ref(false)
const showConvert = ref(false)
const editingId = ref(null)
const submitting = ref(false)
const loading = ref(true)
const dupWarning = ref(false)
const assignTarget = ref(null)
const convertTarget = ref(null)
const salesUsers = ref([])

const form = reactive({
  companyName: '', contactName: '', phone: '', email: '',
  sourcePrimary: '', sourceSecondary: '', sourceActivity: '',
  industry: '', scale: '', region: '', demand: '',
  referrerType: '', referrerName: ''
})
const assignForm = reactive({ ownerId: '', ownerName: '' })
const convertForm = reactive({ name: '', type: 'enterprise', level: 'A', industry: '' })

// #31 批量查重
const showDedupe = ref(false)
const dedupeLoading = ref(false)
const dedupeGroups = ref([])
const fuzzySuspects = ref([])
// #8 转介绍看板
const showReferral = ref(false)
const referralStats = ref(null)
const referralRewards = ref([])

onMounted(async () => {
  if (!dataStore.loaded) {
    try { await dataStore.ensure(['leads', 'leadSources']) } catch (e) { toast.error(t('lead.toastLoadFailed')) }
  }
  try {
    const res = await api.get('/users/lookup')
    salesUsers.value = res.data?.data || []
  } catch (e) { /* non-critical */ }
  loading.value = false
})

const leadsByStatus = (status) => dataStore.leads.filter(l => l.status === status)

const filteredLeads = computed(() => {
  let list = poolTab.value ? dataStore.leads.filter(l => l.status === 'new' && !l.ownerId) : dataStore.leads
  if (statusFilter.value !== 'all') list = list.filter(l => l.status === statusFilter.value)
  if (search.value.trim()) {
    const q = search.value.toLowerCase()
    list = list.filter(l =>
      l.companyName.toLowerCase().includes(q) ||
      l.contactName.toLowerCase().includes(q) ||
      l.phone.includes(q)
    )
  }
  return list
})

const secondaryOptions = computed(() => {
  const cat = dataStore.leadSources.find(s => s.key === form.sourcePrimary)
  return cat ? cat.children : []
})

function sourceLabel(primary, secondary) {
  const cat = dataStore.leadSources.find(s => s.key === primary)
  if (!cat) return primary || '—'
  const opt = cat.children.find(c => c.key === secondary)
  return opt ? `${cat.label} / ${opt.label}` : cat.label
}

function cleaningLabel(status) {
  const m = { needs_cleaning: t('lead.cleaningNeedsClean'), invalid_phone: t('lead.cleaningInvalidPhone'), wrong_industry: t('lead.cleaningWrongIndustry'), no_demand: t('lead.noDemandShort'), duplicate: t('lead.duplicateShort') }
  return m[status] || status
}
function verifyMethodLabel(method) {
  const m = { phone: t('lead.verifyMethodPhone'), sms: t('lead.verifyMethodSms'), email: t('lead.verifyMethodEmail') }
  return m[method] || method
}

async function handleVerify(l) {
  try {
    await dataStore.verifyLead(l.id, 'phone')
    toast.success(t('lead.verifySuccess'))
  } catch (e) { toast.error(t('lead.toastVerifyFailed')) }
}

async function handleAutoComplete(l) {
  try {
    const res = await dataStore.autoCompleteLead(l.id)
    toast.success(t('lead.toastAutoCompleteSuccess', { fields: res.completedFields?.join('、') }))
  } catch (e) { toast.error(t('lead.toastAutoCompleteFailed')) }
}

function statusLabel(status) {
  const map = { new: t('lead.new'), assigned: t('lead.assigned'), following: t('lead.following'), converted: t('lead.converted'), closed: t('lead.closed') }
  return map[status] || status
}

function statusBadge(status) {
  const map = { new: 'badge-info', assigned: 'badge-neutral', following: 'badge-warning', converted: 'badge-success', closed: 'badge-danger' }
  return map[status] || ''
}

function cardTone(status) {
  const map = { new: 'info', assigned: 'neutral', following: 'warning', converted: 'success', closed: 'neutral' }
  return map[status] || ''
}

function gradeLabel(grade) {
  const map = { hot: t('lead.grade_hot'), warm: t('lead.grade_warm'), cold: t('lead.grade_cold') }
  return map[grade] || grade
}

function scoreColor(score) {
  if (score >= 80) return '#10b981'
  if (score >= 50) return '#f59e0b'
  return '#ef4444'
}

function resetForm() {
  form.companyName = ''; form.contactName = ''; form.phone = ''; form.email = ''
  form.sourcePrimary = ''; form.sourceSecondary = ''; form.sourceActivity = ''
  form.industry = ''; form.scale = ''; form.region = ''; form.demand = ''
  form.referrerType = ''; form.referrerName = ''
  dupWarning.value = false
  fuzzySuspects.value = []
}

function openCreate() {
  editingId.value = null
  resetForm()
  showModal.value = true
}

async function checkDup() {
  if (!form.phone && !form.companyName) return
  try {
    const res = await api.get('/leads/check/fuzzy-duplicate', {
      params: { companyName: form.companyName, phone: form.phone }
    })
    const data = res.data?.data || {}
    dupWarning.value = !!data.exactHit
    fuzzySuspects.value = data.exactHit ? [] : (data.suspected || [])
  } catch (e) { /* ignore */ }
}

// ── #31 批量查重 ──
async function openDedupeScan() {
  showDedupe.value = true
  dedupeLoading.value = true
  dedupeGroups.value = []
  try {
    const res = await api.get('/leads/dedupe-scan')
    dedupeGroups.value = res.data?.data?.groups || []
  } catch (e) {
    toast.error(t('lead.toastDedupeFailed'))
  } finally {
    dedupeLoading.value = false
  }
}

async function handleMerge(source, target) {
  if (!confirm(t('lead.mergeConfirm', { source: source.companyName, target: target.companyName }))) return
  try {
    await api.post(`/leads/${target.id}/merge`, { sourceId: source.id })
    toast.success(t('lead.mergeSuccess'))
    await openDedupeScan()
    try { await dataStore.fetchLeads?.() } catch (e) { /* non-critical */ }
  } catch (e) {
    toast.error(e.response?.data?.message || t('lead.mergeFailed'))
  }
}

// ── #8 转介绍看板 ──
async function openReferralBoard() {
  showReferral.value = true
  referralStats.value = null
  referralRewards.value = []
  try {
    const [stats, rewards] = await Promise.all([
      api.get('/referral-stats'),
      api.get('/referral-rewards'),
    ])
    referralStats.value = stats.data?.data || null
    referralRewards.value = rewards.data?.data || []
  } catch (e) {
    toast.error(t('lead.toastReferralFailed'))
  }
}

async function handleReward(rr, status) {
  try {
    await api.put(`/referral-rewards/${rr.id}`, { status })
    toast.success(status === 'approved' ? t('lead.rewardApproved') : t('lead.rewardPaid'))
    await openReferralBoard()
  } catch (e) {
    toast.error(t('lead.toastOperationFailed'))
  }
}

function referrerTypeLabel(type) {
  const m = { customer: t('lead.referrerCustomer'), partner: t('lead.referrerPartnerShort'), user: t('lead.referrerUserShort') }
  return m[type] || type || t('lead.referrerUnknown')
}
function rewardLabel(s) {
  const m = { pending: t('lead.rewardPending'), approved: t('lead.rewardApprovedLabel'), paid: t('lead.rewardPaidLabel') }
  return m[s] || s
}
function rewardBadge(s) {
  const m = { pending: 'badge-warning', approved: 'badge-info', paid: 'badge-success' }
  return m[s] || ''
}

async function handleSubmit() {
  if (!form.companyName || !form.contactName || !form.phone) return
  submitting.value = true
  try {
    await dataStore.createLead({ ...form })
    toast.success(t('lead.toastCreateSuccess'))
    showModal.value = false
  } catch (e) {
    toast.error(e.response?.data?.message || t('lead.toastOperationFailed'))
  } finally {
    submitting.value = false
  }
}

async function handleDelete(l) {
  if (!confirm(t('lead.deleteConfirm', { name: l.companyName }))) return
  try {
    await dataStore.deleteLead(l.id)
    toast.success(t('lead.toastDeleteSuccess'))
  } catch (e) {
    toast.error(t('lead.toastDeleteFailed'))
  }
}

function openAssign(l) {
  assignTarget.value = l
  assignForm.ownerId = ''
  assignForm.ownerName = ''
  showAssign.value = true
}

async function handleAssign() {
  const user = salesUsers.value.find(u => u.id === assignForm.ownerId)
  if (!user) return
  try {
    await dataStore.assignLead(assignTarget.value.id, user.id, user.name)
    toast.success(t('lead.assignSuccess'))
    showAssign.value = false
  } catch (e) {
    toast.error(t('lead.toastAssignFailed'))
  }
}

async function handleClaim(l) {
  try {
    await dataStore.claimLead(l.id)
    toast.success(t('lead.claimSuccess'))
  } catch (e) {
    toast.error(t('lead.toastClaimFailed', { msg: e.response?.data?.message || t('lead.claimFallback') }))
  }
}

async function handleReclaim(l) {
  if (!confirm(t('lead.confirmReclaim'))) return
  try {
    await dataStore.reclaimLead(l.id)
    toast.success(t('lead.toastReclaimSuccess'))
  } catch (e) {
    toast.error(t('lead.toastReclaimFailed'))
  }
}

function openConvert(l) {
  convertTarget.value = l
  convertForm.name = l.companyName
  convertForm.industry = l.industry || ''
  convertForm.type = 'enterprise'
  convertForm.level = 'A'
  showConvert.value = true
}

async function handleConvert() {
  if (!convertForm.name) return
  try {
    await dataStore.convertLead(convertTarget.value.id, { ...convertForm })
    toast.success(t('lead.convertSuccess'))
    showConvert.value = false
  } catch (e) {
    toast.error(t('lead.toastConvertFailed', { msg: e.response?.data?.message || t('lead.convertFallback') }))
  }
}
</script>

<style scoped>
.mini-tag {
  font-size: 11px; padding: 1px 6px; border-radius: 4px;
  background: var(--bg-secondary); color: var(--text-secondary);
}
.source-badge {
  font-size: 12px; padding: 2px 8px; border-radius: 4px;
  background: #f3f0ff; color: #7c3aed;
}
.grade-badge {
  font-size: 11px; padding: 1px 6px; border-radius: 4px;
}
.grade-hot { background: #fef2f2; color: #dc2626; }
.grade-warm { background: #fffbeb; color: #d97706; }
.grade-cold { background: #f3f4f6; color: #6b7280; }

.cleaning-badge {
  display: inline-block;
  padding: 2px 6px;
  border-radius: 10px;
  font-size: 11px;
  font-weight: 500;
}
.cleaning-badge.cleaning-needs_cleaning { background: #fef3c7; color: #92400e; }
.cleaning-badge.cleaning-invalid_phone { background: #fee2e2; color: #991b1b; }
.cleaning-badge.cleaning-wrong_industry { background: #fef3c7; color: #92400e; }
.cleaning-badge.cleaning-no_demand { background: #e5e7eb; color: #374151; }
.cleaning-badge.cleaning-duplicate { background: #fee2e2; color: #991b1b; }

.verify-badge {
  font-size: 11px;
  color: #059669;
  margin-top: 2px;
}
.verify-badge.unverified { color: #d97706; }

.sla-text {
  font-size: 11px;
  color: #059669;
  margin-top: 2px;
}
.sla-text.sla-over { color: #dc2626; font-weight: 500; }
.btn-action {
  color: #3b82f6 !important;
}

/* Reuse modal styles */
.modal-overlay {
  position: fixed; inset: 0; z-index: 1000;
  background: rgba(0,0,0,.45); backdrop-filter: blur(4px);
  display: grid; place-items: center;
}
.modal-card {
  background: var(--bg-card, #fff); border-radius: 12px;
  max-width: 92vw; max-height: 90vh; overflow-y: auto;
  box-shadow: 0 20px 60px rgba(0,0,0,.2);
}
.modal-header {
  display: flex; justify-content: space-between; align-items: center;
  padding: 20px 24px 0;
}
.modal-header h3 { font-size: 16px; font-weight: 600; margin: 0; }
.modal-body { padding: 20px 24px; }
.modal-footer {
  display: flex; justify-content: flex-end; gap: 8px;
  padding: 0 24px 20px;
}
.form-row { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; }

.dedupe-group {
  border: 1px solid var(--border, #e5e7eb); border-radius: 8px;
  padding: 12px; margin-bottom: 12px;
}
.dedupe-group-title {
  font-size: 13px; font-weight: 600; margin-bottom: 8px;
  color: var(--text-secondary);
}
.referral-cards {
  display: grid; grid-template-columns: repeat(5, 1fr); gap: 12px;
}
.referral-card {
  background: var(--bg-secondary, #f9fafb); border-radius: 8px;
  padding: 14px; text-align: center;
}
.referral-num { font-size: 20px; font-weight: 700; color: var(--text-primary); }
.referral-label { font-size: 12px; color: var(--text-tertiary); margin-top: 4px; }
</style>
