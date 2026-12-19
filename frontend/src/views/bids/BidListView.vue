<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ $t('bid.title') }}</h1>
        <p class="page-subtitle">{{ $t('bid.subtitle') }}</p>
      </div>
      <div class="page-actions">
        <button class="btn btn-primary" v-perm="'bidding:edit'" @click="openCreate">+ {{ $t('bid.addBid') }}</button>
      </div>
    </div>

    <div class="contract-summary">
      <div class="stat-card"><div class="stat-label">{{ $t('bid.total') }}</div><div class="stat-value">{{ stats.total }}</div></div>
      <div class="stat-card accent"><div class="stat-label">{{ $t('bid.inProgress') }}</div><div class="stat-value">{{ stats.inProgress }}</div></div>
      <div class="stat-card info"><div class="stat-label">{{ $t('bid.won') }}</div><div class="stat-value">{{ stats.won }}</div></div>
      <div class="stat-card success"><div class="stat-label">{{ $t('bid.winRate') }}</div><div class="stat-value">{{ stats.winRate }}%</div></div>
    </div>

    <div class="customer-filters">
      <div class="search-box">
        <span class="search-icon">⌕</span>
        <input class="form-input" v-model="search" :placeholder="$t('bid.searchPlaceholder')" />
      </div>
      <div v-for="f in statusFilters" :key="f" class="filter-chip" :class="{ active: statusFilter === f }" @click="statusFilter = f">
        {{ f === 'all' ? $t('common.all') : (f === 'active' ? $t('bid.inProgress') : $t(`bid.${f}`)) }}
      </div>
    </div>

    <div v-if="loading" style="text-align:center;padding:40px;color:var(--text-tertiary)">{{ $t('common.loading') }}</div>

    <template v-else>
      <div class="table-wrap">
        <table class="table">
          <thead>
            <tr>
              <th>{{ $t('bid.bidNumber') }}</th><th>{{ $t('common.name') }}</th><th>{{ $t('bid.tenderType') }}</th><th>{{ $t('bid.budgetAmount') }}</th>
              <th>{{ $t('bid.bidDeadline') }}</th><th>{{ $t('common.status') }}</th><th>{{ $t('bid.decision') }}</th><th></th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="b in filteredBids" :key="b.id">
              <td><span style="font-family:var(--font-mono);font-size:12px">{{ b.bidNumber }}</span></td>
              <td><router-link :to="`/bids/${b.id}`" class="table-link">{{ b.title }}</router-link></td>
              <td>{{ b.tenderType ? $t(`bid.${b.tenderType}`) : '-' }}</td>
              <td style="font-weight:600">¥{{ (b.budgetAmount || 0).toLocaleString() }}</td>
              <td>{{ (b.bidDeadline || '-').slice(0, 10) }}</td>
              <td><span class="badge" :class="bidStatusBadge(b.status)">{{ $t(`bid.${b.status}`) || b.status }}</span></td>
              <td>
                <span v-if="b.decision" class="badge" :class="decisionBadge(b.decision)">{{ $t(`bid.decision_${b.decision}`) || b.decision }}</span>
                <span v-else>-</span>
              </td>
              <td>
                <button class="btn-ghost btn-sm" @click="openEdit(b)">✎</button>
                <button class="btn-ghost btn-sm" @click="handleDelete(b)">✕</button>
              </td>
            </tr>
            <tr v-if="!filteredBids.length"><td colspan="8" style="text-align:center;color:var(--text-tertiary);padding:24px">{{ $t('bid.noDocuments') }}</td></tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- Create/Edit Modal -->
    <div v-if="showModal" class="modal-overlay" @click.self="showModal = false">
      <div class="modal" style="max-width:680px">
        <div class="modal-header">
          <h2>{{ editing ? $t('bid.editBid') : $t('bid.addBid') }}</h2>
          <button class="btn-ghost" @click="showModal = false">✕</button>
        </div>
        <div class="modal-body">
          <div class="form-grid">
            <div class="form-group full"><label>{{ $t('common.name') }} *</label><input class="form-input" v-model="form.title" :placeholder="$t('bid.searchPlaceholder')" /></div>
            <div class="form-group"><label>{{ $t('bid.tenderType') }}</label>
              <select class="form-input" v-model="form.tenderType">
                <option value="">{{ $t('common.select') }}</option>
                <option value="public_invite">{{ $t('bid.public_invite') }}</option>
                <option value="private_invite">{{ $t('bid.private_invite') }}</option>
                <option value="competitive">{{ $t('bid.competitive') }}</option>
                <option value="inquiry">{{ $t('bid.inquiry') }}</option>
              </select>
            </div>
            <div class="form-group"><label>{{ $t('bid.tenderAgency') }}</label><input class="form-input" v-model="form.tenderAgency" /></div>
            <div class="form-group"><label>{{ $t('bid.budgetAmount') }}</label><input class="form-input" type="number" v-model.number="form.budgetAmount" /></div>
            <div class="form-group"><label>{{ $t('bid.depositAmount') }}</label><input class="form-input" type="number" v-model.number="form.depositAmount" /></div>
            <div class="form-group"><label>{{ $t('bid.bidDeadline') }}</label><input class="form-input" type="date" v-model="form.bidDeadline" /></div>
            <div class="form-group"><label>{{ $t('bid.openBidTime') }}</label><input class="form-input" type="date" v-model="form.openBidTime" /></div>
            <div class="form-group"><label>{{ $t('bid.bidLocation') }}</label><input class="form-input" v-model="form.bidLocation" /></div>
            <div class="form-group"><label>{{ $t('bid.bidAmount') }}</label><input class="form-input" type="number" v-model.number="form.bidAmount" /></div>
            <div class="form-group full"><label>{{ $t('bid.decisionReason') }}</label><textarea class="form-input" v-model="form.decisionReason" rows="2"></textarea></div>
            <div class="form-group full"><label>{{ $t('bid.remark') }}</label><textarea class="form-input" v-model="form.remark" rows="2"></textarea></div>
          </div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-ghost" @click="showModal = false">{{ $t('common.cancel') }}</button>
          <button class="btn btn-primary" @click="handleSave">{{ $t('common.save') }}</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useDataStore } from '@/stores/data'
import { useToast } from '@/composables/useToast'
import { useI18n } from 'vue-i18n'

const { t } = useI18n()
const store = useDataStore()
const toast = useToast()
const loading = ref(false)
const search = ref('')
const statusFilter = ref('all')
const showModal = ref(false)
const editing = ref(false)
const form = ref({})
const stats = ref({ total: 0, inProgress: 0, won: 0, winRate: 0 })

const statusFilters = ['all', 'active', 'draft', 'decision', 'preparing', 'submitted', 'won', 'lost', 'archived']
const ACTIVE_STATUSES = ['decision', 'preparing', 'reviewing', 'submitted', 'opened']

const bidProjects = computed(() => store.bidProjects)

const filteredBids = computed(() => {
  let list = bidProjects.value
  if (search.value) {
    const s = search.value.toLowerCase()
    list = list.filter(b => b.title?.toLowerCase().includes(s) || b.bidNumber?.toLowerCase().includes(s))
  }
  if (statusFilter.value === 'active') list = list.filter(b => ACTIVE_STATUSES.includes(b.status))
  else if (statusFilter.value !== 'all') list = list.filter(b => b.status === statusFilter.value)
  return list
})

function bidStatusBadge(s) {
  return { draft: 'badge-default', decision: 'badge-warning', preparing: 'badge-info', reviewing: 'badge-info', submitted: 'badge-warning', opened: 'badge-info', won: 'badge-success', lost: 'badge-danger', canceled: 'badge-default', archived: 'badge-default' }[s] || 'badge-default'
}
function decisionBadge(d) {
  return { bid: 'badge-success', skip: 'badge-danger', joint: 'badge-info' }[d] || 'badge-default'
}

async function loadStats() {
  try {
    const s = await store.fetchBidStats()
    const active = Object.entries(s.byStatus || {}).filter(([k]) => ACTIVE_STATUSES.includes(k)).reduce((sum, [, v]) => sum + v, 0)
    stats.value = { total: s.total, inProgress: active, won: s.won, winRate: Math.round(s.winRate || 0) }
  } catch (e) { /* 统计接口失败时降级为本地计数 */
    stats.value = {
      total: bidProjects.value.length,
      inProgress: bidProjects.value.filter(b => ACTIVE_STATUSES.includes(b.status)).length,
      won: bidProjects.value.filter(b => b.status === 'won').length,
      winRate: 0,
    }
  }
}

function openCreate() {
  editing.value = false
  form.value = { tenderType: 'public_invite', status: 'draft' }
  showModal.value = true
}
function openEdit(b) {
  editing.value = true
  form.value = { ...b }
  showModal.value = true
}
async function handleSave() {
  if (!form.value.title) return
  try {
    if (editing.value) {
      const { id, createdAt, updatedAt, ...updates } = form.value
      await store.updateBidProject(id, updates)
      toast.success(t('message.updateSuccess'))
    } else {
      await store.createBidProject(form.value)
      toast.success(t('message.createSuccess'))
    }
    showModal.value = false
    await loadStats()
  } catch (e) {
    toast.error(e.response?.data?.message || t('bid.operationFailed'))
  }
}
async function handleDelete(b) {
  if (!confirm(t('bid.deleteBidConfirm', { name: b.title }))) return
  await store.deleteBidProject(b.id)
  await loadStats()
}

onMounted(async () => {
  loading.value = true
  await store.fetchBidProjects()
  await loadStats()
  loading.value = false
})
</script>

<style scoped>
.form-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; }
.form-group.full { grid-column: 1 / -1; }
</style>
