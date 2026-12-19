<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ $t('contract.title') }}</h1>
        <p class="page-subtitle">{{ $t('contract.subtitle') }}</p>
      </div>
      <div class="page-actions">
        <button class="btn btn-primary" v-perm="'contract:edit'" @click="openCreate">+ {{ $t('contract.create') }}</button>
      </div>
    </div>

    <!-- Summary Cards -->
    <div class="contract-summary">
      <div class="stat-card">
        <div class="stat-label">{{ $t('contract.totalAmount') }}</div>
        <div class="stat-value">¥{{ formatAmount(totalAmount) }}</div>
      </div>
      <div class="stat-card accent">
        <div class="stat-label">{{ $t('contract.signedAmount') }}</div>
        <div class="stat-value">¥{{ formatAmount(signedAmount) }}</div>
      </div>
      <div class="stat-card info">
        <div class="stat-label">{{ $t('contract.pendingAmount') }}</div>
        <div class="stat-value">¥{{ formatAmount(pendingAmount) }}</div>
      </div>
      <div class="stat-card danger">
        <div class="stat-label">{{ $t('contract.overdueAmount') }}</div>
        <div class="stat-value">¥{{ formatAmount(0) }}</div>
      </div>
    </div>

    <!-- Filters -->
    <div class="customer-filters">
      <div class="search-box">
        <span class="search-icon">⌕</span>
        <input class="form-input" v-model="search" :placeholder="$t('contract.searchPlaceholder')" />
      </div>
      <div class="filter-chip" :class="{ active: statusFilter === 'all' }" @click="statusFilter = 'all'">{{ $t('contract.all') }}</div>
      <div class="filter-chip" :class="{ active: statusFilter === 'draft' }" @click="statusFilter = 'draft'">{{ $t('contract.status_draft') }}</div>
      <div class="filter-chip" :class="{ active: statusFilter === 'pending' }" @click="statusFilter = 'pending'">{{ $t('contract.status_pending') }}</div>
      <div class="filter-chip" :class="{ active: statusFilter === 'approved' }" @click="statusFilter = 'approved'">{{ $t('contract.status_approved') }}</div>
      <div class="filter-chip" :class="{ active: statusFilter === 'sealing' }" @click="statusFilter = 'sealing'">{{ $t('contract.status_sealing') }}</div>
      <div class="filter-chip" :class="{ active: statusFilter === 'signed' }" @click="statusFilter = 'signed'">{{ $t('contract.status_signed') }}</div>
      <div class="filter-chip" :class="{ active: statusFilter === 'completed' }" @click="statusFilter = 'completed'">{{ $t('contract.status_completed') }}</div>
      <div class="filter-chip" :class="{ active: statusFilter === 'expired' }" @click="statusFilter = 'expired'">{{ $t('contract.status_expired') }}</div>
    </div>

    <div v-if="loading" style="text-align:center;padding:40px;color:var(--text-tertiary)">{{ $t('common.loading') }}</div>

    <template v-else>
    <!-- Table -->
    <div class="table-wrap">
      <table class="table">
        <thead>
          <tr>
            <th>{{ $t('contract.code') }}</th>
            <th>{{ $t('contract.name') }}</th>
            <th>{{ $t('contract.customer') }}</th>
            <th>{{ $t('contract.amount') }}</th>
            <th>{{ $t('contract.status') }}</th>
            <th>{{ $t('contract.signDate') }}</th>
            <th>{{ $t('contract.owner') }}</th>
            <th></th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="c in filteredContracts" :key="c.id">
            <td><span style="font-family:var(--font-mono);font-size:12px">{{ c.code }}</span></td>
            <td><router-link :to="`/contracts/${c.id}`" class="table-link">{{ c.name }}</router-link></td>
            <td>{{ getCustomerName(c.customerId) }}</td>
            <td style="font-weight:600">¥{{ c.amount.toLocaleString() }}</td>
            <td><span class="badge" :class="statusBadge(c.status)">{{ $t(`contract.status_${c.status}`) }}</span></td>
            <td>{{ c.signDate || '-' }}</td>
            <td>{{ c.owner }}</td>
            <td>
              <button class="btn-ghost btn-sm" @click="openEdit(c)">✎</button>
              <button class="btn-ghost btn-sm" @click="handleDelete(c)">✕</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>
    </template>

    <!-- Create/Edit Modal -->
    <Teleport to="body">
      <div v-if="showModal" class="modal-overlay" @click.self="showModal = false">
        <div class="modal">
          <div class="modal-header">
            <h3>{{ editingId ? $t('contract.edit') : $t('contract.create') }}</h3>
            <button class="btn-ghost btn-icon" @click="showModal = false">✕</button>
          </div>
          <div class="modal-body">
            <!-- 合同文档上传与智能识别（仅新建时显示） -->
            <div v-if="!editingId" class="form-group parse-box">
              <label class="form-label">{{ $t('contract.uploadDocumentHint') }}</label>
              <div class="parse-row">
                <input type="file" accept=".pdf,.docx,.txt" @change="onFilePick" class="parse-file" />
                <button class="btn btn-outline" :disabled="!pickedFile || parsing" @click="handleParse">
                  {{ parsing ? $t('contract.recognizing') : $t('contract.recognize') }}
                </button>
              </div>
              <div v-if="parseHint" class="parse-hint" :class="{ ok: parseOk }">{{ parseHint }}</div>
            </div>
            <div class="form-group">
              <label class="form-label">{{ $t('contract.name') }} *</label>
              <input class="form-input" v-model="form.name" :placeholder="$t('contract.name')" />
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">{{ $t('contract.customer') }}</label>
                <select class="form-input" v-model="form.customerId">
                  <option value="">{{ $t('contract.selectCustomer') }}</option>
                  <option v-for="c in dataStore.customers" :key="c.id" :value="c.id">{{ c.name }}</option>
                </select>
              </div>
              <div class="form-group">
                <label class="form-label">{{ $t('contract.amountYuan') }}</label>
                <input class="form-input" type="number" v-model.number="form.amount" :placeholder="$t('contract.amount')" />
              </div>
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">{{ $t('contract.startDate') }}</label>
                <input class="form-input" type="date" v-model="form.startDate" />
              </div>
              <div class="form-group">
                <label class="form-label">{{ $t('contract.endDate') }}</label>
                <input class="form-input" type="date" v-model="form.endDate" />
              </div>
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">{{ $t('contract.signDate') }}</label>
                <input class="form-input" type="date" v-model="form.signDate" />
              </div>
              <div class="form-group">
                <label class="form-label">{{ $t('contract.signatory') }}</label>
                <input class="form-input" v-model="form.owner" :placeholder="$t('contract.signatoryPlaceholder')" />
              </div>
            </div>
            <div class="form-group">
              <label class="form-label">{{ $t('contract.serviceContent') }}</label>
              <textarea class="form-input" v-model="form.terms" rows="3" :placeholder="$t('contract.serviceContentPlaceholder')"></textarea>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showModal = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="handleSubmit" :disabled="!form.name || submitting">
              {{ submitting ? '...' : $t('common.save') }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, reactive } from 'vue'
import { useDataStore } from '@/stores/data'
import { useToast } from '@/composables/useToast'
import { api } from '@/stores/app'
import { useI18n } from 'vue-i18n'

const { t } = useI18n()
const dataStore = useDataStore()
const toast = useToast()
const search = ref('')
const statusFilter = ref('all')
const showModal = ref(false)
const editingId = ref(null)
const submitting = ref(false)
const loading = ref(true)
const form = reactive({ name: '', customerId: '', amount: 0, startDate: '', endDate: '', signDate: '', owner: '', terms: '' })

// ── 合同文档上传与智能识别 ──
const pickedFile = ref(null)
const parsing = ref(false)
const parseState = ref(null)
const parseHint = computed(() => {
  const state = parseState.value
  if (!state) return ''
  if (state.status === 'parsing') return t('contract.parsingDocument')
  if (state.status === 'error') return state.error || t('contract.parseFailed')
  const customerHint = state.customerName
    ? t(state.matched ? 'contract.customerMatched' : 'contract.customerUnmatched', { name: state.customerName })
    : ''
  return t('contract.parseCompleted', {
    method: t(state.method === 'ai' ? 'contract.aiExtraction' : 'contract.ruleExtraction'),
    customerHint,
  })
})
const parseOk = ref(false)

function onFilePick(e) {
  pickedFile.value = e.target.files?.[0] || null
  parseState.value = null
}

async function handleParse() {
  if (!pickedFile.value) return
  parsing.value = true
  parseOk.value = false
  parseState.value = { status: 'parsing' }
  try {
    const fd = new FormData()
    fd.append('file', pickedFile.value)
    const res = await api.post('/contracts/parse-upload', fd)
    const data = res.data?.data || {}
    const f = data.fields || {}
    // 回填表单
    if (f.name) form.name = f.name
    if (f.amount > 0) form.amount = f.amount
    if (f.startDate) form.startDate = f.startDate
    if (f.endDate) form.endDate = f.endDate
    if (f.signDate) form.signDate = f.signDate
    if (f.signatory) form.owner = f.signatory
    if (f.serviceContent) form.terms = f.serviceContent
    // 客户匹配（名称互相包含即命中）
    let matchedCustomer = null
    if (f.customerName) {
      matchedCustomer = dataStore.customers.find(c => c.name.includes(f.customerName) || f.customerName.includes(c.name))
      if (matchedCustomer) form.customerId = matchedCustomer.id
    }
    parseOk.value = true
    parseState.value = { status: 'done', method: data.method, matched: !!matchedCustomer, customerName: matchedCustomer?.name || f.customerName || '' }
  } catch (e) {
    parseState.value = { status: 'error', error: e.response?.data?.message }
  } finally {
    parsing.value = false
  }
}

onMounted(async () => {
  if (!dataStore.loaded) {
    try { await dataStore.ensure(['contracts', 'customers']) } catch (e) { toast.error(t('contract.loadFailed')) }
  }
  loading.value = false
})

const filteredContracts = computed(() => {
  let list = dataStore.contracts
  if (statusFilter.value !== 'all') list = list.filter(c => c.status === statusFilter.value)
  if (search.value.trim()) {
    const q = search.value.toLowerCase()
    list = list.filter(c => c.name.toLowerCase().includes(q) || c.code.toLowerCase().includes(q))
  }
  return list
})

const totalAmount = computed(() => dataStore.contracts.reduce((s, c) => s + c.amount, 0))
const signedAmount = computed(() => dataStore.contracts.filter(c => c.status === 'signed' || c.status === 'completed').reduce((s, c) => s + c.amount, 0))
const pendingAmount = computed(() => dataStore.contracts.filter(c => c.status === 'pending').reduce((s, c) => s + c.amount, 0))

function getCustomerName(customerId) {
  const c = dataStore.getCustomerById(customerId)
  return c ? c.name : '-'
}

function statusBadge(status) {
  const map = { draft: 'badge-neutral', pending: 'badge-warning', approved: 'badge-info', sealing: 'badge-warning', signed: 'badge-success', completed: 'badge-info', terminated: 'badge-danger', expired: 'badge-neutral' }
  return map[status] || 'badge-neutral'
}

function formatAmount(val) {
  if (val >= 10000) return t('contract.tenThousandAmount', { amount: (val / 10000).toFixed(1) })
  return val.toLocaleString()
}

function resetForm() {
  form.name = ''; form.customerId = ''; form.amount = 0; form.startDate = ''; form.endDate = ''
  form.signDate = ''; form.owner = ''; form.terms = ''
  pickedFile.value = null; parseState.value = null; parseOk.value = false
}

function openCreate() {
  editingId.value = null
  resetForm()
  showModal.value = true
}

function openEdit(c) {
  editingId.value = c.id
  form.name = c.name; form.customerId = c.customerId
  form.amount = c.amount; form.startDate = c.startDate || ''; form.endDate = c.endDate || ''
  form.signDate = c.signDate || ''; form.owner = c.owner || ''; form.terms = c.terms || ''
  pickedFile.value = null; parseState.value = null
  showModal.value = true
}

async function handleSubmit() {
  if (!form.name) return
  submitting.value = true
  try {
    const payload = {
      ...form,
      customerName: dataStore.getCustomerById(form.customerId)?.name || '',
      amount: Number(form.amount)
    }
    if (editingId.value) {
      await dataStore.updateContract(editingId.value, payload)
      toast.success(t('message.updateSuccess'))
    } else {
      const created = await dataStore.createContract(payload)
      toast.success(t('message.createSuccess'))
      // 已选合同文档：保存成功后转存为合同附件（失败不影响建单）
      if (created?.id && pickedFile.value) {
        try {
          const fd = new FormData()
          fd.append('file', pickedFile.value)
          fd.append('resourceType', 'contract')
          fd.append('resourceId', created.id)
          fd.append('category', 'contract_file')
          await api.post('/attachments/upload', fd)
        } catch (e) {
          toast.warning(t('contract.attachmentUploadFailed'))
        }
      }
    }
    showModal.value = false
  } catch (e) {
    toast.error(e.response?.data?.message || t('contract.operationFailed'))
  } finally {
    submitting.value = false
  }
}

async function handleDelete(c) {
  if (!confirm(t('contract.deleteContractConfirm', { name: c.name }))) return
  try {
    await dataStore.deleteContract(c.id)
    toast.success(t('message.deleteSuccess'))
  } catch (e) {
    toast.error(t('contract.deleteFailed'))
  }
}
</script>

<style scoped>
.modal-overlay {
  position: fixed; inset: 0; z-index: 1000;
  background: rgba(0,0,0,.45); backdrop-filter: blur(4px);
  display: grid; place-items: center;
}
.modal-card {
  background: var(--bg-card, #fff); border-radius: 12px;
  width: 520px; max-width: 92vw; max-height: 90vh; overflow-y: auto;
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

/* 合同文档上传与智能识别 */
.parse-box {
  border: 1px dashed var(--border, #d5d1c5);
  border-radius: 10px;
  padding: 12px;
  background: var(--surface-hover, rgba(0,0,0,.02));
}
.parse-row {
  display: flex; align-items: center; gap: 10px; margin-top: 6px;
}
.parse-file { flex: 1; font-size: 13px; color: var(--text-2, #5c6270); }
.parse-hint { margin-top: 8px; font-size: 12px; color: var(--danger, #d05045); line-height: 1.5; }
.parse-hint.ok { color: var(--primary, #0e7c66); }
</style>
