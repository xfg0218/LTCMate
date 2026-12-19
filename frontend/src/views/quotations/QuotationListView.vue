<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ t('quotation.title') }}</h1>
        <p class="page-subtitle">{{ t('quotation.subtitle') }}</p>
      </div>
      <div class="page-actions">
        <button class="btn btn-primary" @click="openCreate">+ {{ t('quotation.create') }}</button>
      </div>
    </div>

    <!-- Filters -->
    <div class="customer-filters">
      <div class="search-box">
        <span class="search-icon">⌕</span>
        <input class="form-input" v-model="search" :placeholder="t('common.search')" />
      </div>
      <div class="filter-chip" :class="{ active: statusFilter === 'all' }" @click="statusFilter = 'all'">
        {{ t('common.viewAll') }}
        <span class="chip-count">{{ dataStore.quotations.length }}</span>
      </div>
      <div
        v-for="st in statusOptions"
        :key="st.key"
        class="filter-chip"
        :class="{ active: statusFilter === st.key }"
        @click="statusFilter = st.key"
      >
        {{ statusLabels[st.key] }}
        <span class="chip-count">{{ quotationsByStatus(st.key).length }}</span>
      </div>
    </div>

    <!-- Opp Filter Toggle -->
    <div style="margin-bottom:16px;display:flex;align-items:center;gap:12px;">
      <label style="display:flex;align-items:center;gap:6px;font-size:13px;color:var(--text-secondary);cursor:pointer;">
        <input type="checkbox" v-model="filterByOpp" />
        {{ t('quotation.filterByOpportunity') }}
      </label>
      <select v-if="filterByOpp" class="form-input" v-model="selectedOppId" style="width:300px;">
        <option value="">{{ t('quotation.allOpportunities') }}</option>
        <option v-for="opp in dataStore.opportunities" :key="opp.id" :value="opp.id">
          {{ opp.customerName || getCustomerName(opp.customerId) }} — {{ opp.name }}
        </option>
      </select>
    </div>

    <!-- Loading State -->
    <LoadingSpinner v-if="loading" :text="t('common.loading')" />

    <!-- Empty State -->
    <EmptyState
      v-else-if="filteredQuotations.length === 0"
      :title="t('quotation.noData') || '暂无报价数据'"
      :description="statusFilter !== 'all' ? t('quotation.noMatchingQuotations') : ''"
      icon="◇"
    />

    <!-- Table -->
    <template v-else>
      <div class="table-wrap">
        <table class="table">
          <thead>
            <tr>
              <th>{{ t('quotation.number') }}</th>
              <th>{{ t('quotation.name') }}</th>
              <th>{{ t('quotation.linkedOpportunity') }}</th>
              <th>{{ t('quotation.version') }}</th>
              <th style="text-align:right;">{{ t('quotation.amount') }}</th>
              <th style="text-align:right;">{{ t('quotation.discount') }}</th>
              <th style="text-align:right;">{{ t('quotation.finalAmount') }}</th>
              <th>{{ t('quotation.status') }}</th>
              <th>{{ t('quotation.validUntil') }}</th>
              <th></th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="q in filteredQuotations" :key="q.id" @click="goDetail(q.id)" style="cursor:pointer;">
              <td>
                <span style="font-family:var(--font-mono);font-size:12px;">{{ q.quotNumber || `QTN-${q.id}` }}</span>
              </td>
              <td>
                <span class="table-link">{{ q.title || t('quotation.untitled') }}</span>
              </td>
              <td>
                <div style="font-size:13px;">{{ getOppDisplay(q.opportunityId) }}</div>
              </td>
              <td>v{{ q.version || 1 }}</td>
              <td style="text-align:right;font-weight:600;">¥{{ formatAmount(q.totalAmount) }}</td>
              <td style="text-align:right;">{{ q.discountRate != null ? q.discountRate + '%' : '—' }}</td>
              <td style="text-align:right;font-weight:700;color:var(--primary);">¥{{ formatAmount(q.finalAmount) }}</td>
              <td>
                <StatusBadge
                  :status="q.status"
                  :labels="statusLabels"
                  :type="statusBadgeType(q.status)"
                />
              </td>
              <td style="font-size:12px;">{{ q.validUntil || '—' }}</td>
              <td style="white-space:nowrap;" @click.stop>
                <button class="btn-ghost btn-sm btn-action" @click="goDetail(q.id)">{{ t('common.view') }}</button>
                <button class="btn-ghost btn-sm" @click="openEdit(q)">✎</button>
                <button class="btn-ghost btn-sm" @click="handleDelete(q)">✕</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <div class="pagination">
        <span>{{ t('common.showing', { count: filteredQuotations.length }) }}</span>
      </div>
    </template>

    <!-- 竞品报价对标看板（#179） -->
    <div class="card" style="margin-top:24px;">
      <div class="card-header">
        <h3>{{ t('quotation.competitorBenchmark') }}</h3>
        <button class="btn btn-outline btn-sm" @click="loadCompetitorInsights">{{ t('common.refresh') }}</button>
      </div>
      <div class="card-body">
        <div class="comp-summary" v-if="compInsights">
          <div class="comp-stat"><span>{{ t('quotation.totalEncounters') }}</span><b>{{ compInsights.totalEncounters || 0 }}</b></div>
          <div class="comp-stat"><span>{{ t('quotation.decidedEncounters') }}</span><b>{{ (compInsights.totalWon || 0) + (compInsights.totalLost || 0) }}</b></div>
          <div class="comp-stat"><span>{{ t('quotation.overallWinRate') }}</span><b style="color:var(--success)">{{ (compInsights.overallWinRate || 0).toFixed(0) }}%</b></div>
        </div>
        <table class="table" v-if="compInsights && compInsights.items && compInsights.items.length">
          <thead>
            <tr>
              <th>{{ t('quotation.competitor') }}</th>
              <th style="text-align:right;">{{ t('quotation.encounters') }}</th>
              <th style="text-align:right;">{{ t('quotation.ourWins') }}</th>
              <th style="text-align:right;">{{ t('quotation.competitorWins') }}</th>
              <th style="text-align:right;">{{ t('quotation.competitorAvgPrice') }}</th>
              <th style="text-align:right;">{{ t('quotation.ourAvgPrice') }}</th>
              <th style="text-align:right;">{{ t('quotation.priceGap') }}</th>
              <th style="text-align:right;">{{ t('quotation.encounterWinRate') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="r in compInsights.items" :key="r.name">
              <td>{{ r.name }}</td>
              <td style="text-align:right;">{{ r.encounters }}</td>
              <td style="text-align:right;color:var(--success)">{{ r.losses }}</td>
              <td style="text-align:right;color:var(--danger)">{{ r.wins }}</td>
              <td style="text-align:right;">{{ r.avgEstimatedPrice ? `¥${Number(r.avgEstimatedPrice).toLocaleString()}` : '-' }}</td>
              <td style="text-align:right;">{{ r.avgOurPrice ? `¥${Number(r.avgOurPrice).toLocaleString()}` : '-' }}</td>
              <td style="text-align:right;" :style="{ color: r.priceGapPct > 0 ? 'var(--danger)' : 'var(--success)' }">
                {{ r.priceGapPct ? `${r.priceGapPct > 0 ? '+' : ''}${r.priceGapPct.toFixed(1)}%` : '-' }}
              </td>
              <td style="text-align:right;">{{ r.winRatePct ? `${r.winRatePct.toFixed(0)}%` : '-' }}</td>
            </tr>
          </tbody>
        </table>
        <p v-else style="color:var(--text-tertiary);font-size:13px;">{{ t('quotation.noCompetitorInsights') }}</p>
      </div>
    </div>

    <!-- Create/Edit Modal -->
    <Teleport to="body">
      <div v-if="showModal" class="modal-overlay" @click.self="showModal = false">
        <div class="modal">
          <div class="modal-header">
            <h3>{{ editingId ? t('quotation.edit') : t('quotation.create') }}</h3>
            <button class="btn-ghost btn-icon" @click="showModal = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="form-group">
              <label class="form-label">{{ t('quotation.name') }} *</label>
              <input class="form-input" v-model="form.title" :placeholder="t('quotation.namePlaceholder')" />
            </div>
            <div class="form-group">
              <label class="form-label">{{ t('quotation.linkedOpportunity') }} *</label>
              <select class="form-input" v-model="form.opportunityId">
                <option value="">{{ t('quotation.selectOpportunity') }}</option>
                <option v-for="opp in dataStore.opportunities" :key="opp.id" :value="opp.id">
                  {{ opp.customerName || getCustomerName(opp.customerId) }} — {{ opp.name }}
                </option>
              </select>
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">{{ t('quotation.discount') }} (%)</label>
                <input class="form-input" type="number" v-model.number="form.discountRate" min="0" max="100" step="0.1" :placeholder="t('quotation.discount')" />
              </div>
              <div class="form-group">
                <label class="form-label">{{ t('quotation.validUntil') }}</label>
                <input class="form-input" type="date" v-model="form.validUntil" />
              </div>
            </div>
            <div class="form-group">
              <label class="form-label">{{ t('quotation.paymentTerms') }}</label>
              <input class="form-input" v-model="form.paymentTerms" :placeholder="t('quotation.paymentTermsDetailedPlaceholder')" />
            </div>
            <div class="form-group">
              <label class="form-label">{{ t('quotation.remark') }}</label>
              <textarea class="form-input" v-model="form.notes" rows="3" :placeholder="t('quotation.remarkPlaceholder')"></textarea>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showModal = false">{{ t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="handleSubmit" :disabled="!form.title || submitting">
              {{ submitting ? t('common.saving') : t('common.save') }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useDataStore } from '@/stores/data'
import { useToast } from '@/composables/useToast'
import StatusBadge from '@/components/common/StatusBadge.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'

const { t } = useI18n()
const router = useRouter()
const dataStore = useDataStore()
const toast = useToast()

// ── State ──
const search = ref('')
const statusFilter = ref('all')
const showModal = ref(false)
const editingId = ref(null)
const submitting = ref(false)
const loading = ref(true)
const filterByOpp = ref(false)
const selectedOppId = ref('')

// #179 竞品报价对标
const compInsights = ref(null)
async function loadCompetitorInsights() {
  try {
    compInsights.value = await dataStore.fetchCompetitorQuoteInsights()
  } catch (e) { /* 看板失败不影响列表 */ }
}

const form = reactive({
  title: '',
  opportunityId: '',
  discountRate: 100,
  validUntil: '',
  paymentTerms: '',
  notes: ''
})

// ── Status Options ──
const statusOptions = [
  { key: 'draft' },
  { key: 'pending_approval' },
  { key: 'approved' },
  { key: 'sent' },
  { key: 'feedback' },
  { key: 'negotiating' },
  { key: 'confirmed' },
  { key: 'contract' },
  { key: 'expired' }
]

const statusLabels = computed(() => ({
  draft: t('quotation.status_draft'),
  pending_approval: t('quotation.status_pending'),
  approved: t('quotation.status_approved'),
  sent: t('quotation.status_sent'),
  feedback: t('quotation.status_feedback'),
  negotiating: t('quotation.status_negotiating'),
  confirmed: t('quotation.status_confirmed'),
  contract: t('quotation.status_contract'),
  expired: t('quotation.status_expired')
}))

// ── Lifecycle ──
onMounted(async () => {
  try {
    await Promise.all([
      dataStore.fetchQuotations(),
      dataStore.fetchOpportunities(),
      dataStore.fetchCustomers()
    ])
    loadCompetitorInsights()
  } catch (e) {
    toast.error(t('quotation.loadFailed'))
  } finally {
    loading.value = false
  }
})

// ── Computed ──
function quotationsByStatus(status) {
  return dataStore.quotations.filter(q => q.status === status)
}

const filteredQuotations = computed(() => {
  let list = dataStore.quotations

  if (statusFilter.value !== 'all') {
    list = list.filter(q => q.status === statusFilter.value)
  }

  if (search.value.trim()) {
    const q = search.value.toLowerCase()
    list = list.filter(item =>
      item.title?.toLowerCase().includes(q) ||
      item.quotNumber?.toLowerCase().includes(q) ||
      item.customerName?.toLowerCase().includes(q)
    )
  }

  if (filterByOpp.value && selectedOppId.value) {
    list = list.filter(q => q.opportunityId === selectedOppId.value || String(q.opportunityId) === String(selectedOppId.value))
  }

  return list
})

// ── Helpers ──
function getCustomerName(customerId) {
  const c = dataStore.getCustomerById(customerId)
  return c ? c.name : '—'
}

function getOppDisplay(oppId) {
  if (!oppId) return '—'
  const opp = dataStore.opportunities.find(o => o.id === oppId || String(o.id) === String(oppId))
  if (!opp) return t('quotation.opportunityFallback', { id: oppId })
  const customerName = opp.customerName || getCustomerName(opp.customerId)
  return `${customerName}／${opp.name}`
}

function formatAmount(val) {
  if (val == null) return '0'
  return Number(val).toLocaleString()
}

function statusBadgeType(status) {
  const map = {
    draft: 'neutral',
    pending_approval: 'warning',
    approved: 'info',
    sent: 'info',
    feedback: 'warning',
    negotiating: 'warning',
    confirmed: 'success',
    contract: 'success',
    expired: 'danger'
  }
  return map[status] || 'neutral'
}

// ── Actions ──
function goDetail(id) {
  router.push(`/quotations/${id}`)
}

function resetForm() {
  form.title = ''
  form.opportunityId = ''
  form.discountRate = 100
  form.validUntil = ''
  form.paymentTerms = ''
  form.notes = ''
}

function openCreate() {
  editingId.value = null
  resetForm()
  showModal.value = true
}

function openEdit(q) {
  editingId.value = q.id
  form.title = q.title || ''
  form.opportunityId = q.opportunityId || ''
  form.discountRate = q.discountRate ?? 100
  form.validUntil = q.validUntil || ''
  form.paymentTerms = q.paymentTerms || ''
  form.notes = q.notes || ''
  showModal.value = true
}

async function handleSubmit() {
  if (!form.title) return
  submitting.value = true
  try {
    const payload = {
      title: form.title,
      opportunityId: form.opportunityId || undefined,
      discountRate: Number(form.discountRate) || 100,
      validUntil: form.validUntil || undefined,
      paymentTerms: form.paymentTerms,
      notes: form.notes
    }
    if (editingId.value) {
      await dataStore.updateQuotation(editingId.value, payload)
      toast.success(t('message.updateSuccess'))
    } else {
      if (!payload.opportunityId) {
        toast.error(t('quotation.opportunityRequired'))
        submitting.value = false
        return
      }
      await dataStore.createQuotation(payload)
      toast.success(t('message.createSuccess'))
    }
    showModal.value = false
  } catch (e) {
    toast.error(e.response?.data?.message || t('quotation.operationFailed'))
  } finally {
    submitting.value = false
  }
}

async function handleDelete(q) {
  if (!confirm(t('quotation.deleteConfirm', { name: q.title || q.quotNumber }))) return
  try {
    await dataStore.deleteQuotation(q.id)
    toast.success(t('message.deleteSuccess'))
  } catch (e) {
    toast.error(e.response?.data?.message || t('quotation.deleteFailed'))
  }
}
</script>

<style scoped>
.chip-count {
  font-size: 11px;
  opacity: 0.6;
}

.btn-action {
  color: var(--primary) !important;
}

.pagination {
  display: flex;
  justify-content: flex-end;
  padding: 12px 0;
  font-size: 13px;
  color: var(--text-tertiary);
}

/* Modal styles */
.modal-overlay {
  position: fixed;
  inset: 0;
  z-index: 1000;
  background: rgba(0, 0, 0, 0.45);
  backdrop-filter: blur(4px);
  display: grid;
  place-items: center;
}

.modal-card {
  background: var(--bg-card, #fff);
  border-radius: 12px;
  width: 560px;
  max-width: 92vw;
  max-height: 90vh;
  overflow-y: auto;
  box-shadow: 0 20px 60px rgba(0, 0, 0, 0.2);
}

.modal-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 20px 24px 0;
}

.modal-header h3 {
  font-size: 16px;
  font-weight: 600;
  margin: 0;
}

.modal-body {
  padding: 20px 24px;
}

.modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  padding: 0 24px 20px;
}

.form-row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
}
/* ── #179 竞品对标看板 ── */
.comp-summary {
  display: flex;
  gap: 16px;
  margin-bottom: 14px;
  flex-wrap: wrap;
}
.comp-stat {
  flex: 0 1 160px;
  border: 1px solid var(--border);
  border-radius: 10px;
  padding: 10px 14px;
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.comp-stat span {
  font-size: 12px;
  color: var(--text-tertiary);
}
.comp-stat b {
  font-size: 18px;
}
</style>
