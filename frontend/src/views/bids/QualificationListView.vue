<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ t('qualification.title') }}</h1>
        <p class="page-subtitle">{{ t('qualification.subtitle') }}</p>
      </div>
      <div class="page-actions">
        <button class="btn btn-primary" v-perm="'bidding:edit'" @click="openCreate">+ {{ t('qualification.create') }}</button>
      </div>
    </div>

    <div class="contract-summary">
      <div class="stat-card"><div class="stat-label">{{ t('qualification.total') }}</div><div class="stat-value">{{ list.length }}</div></div>
      <div class="stat-card accent"><div class="stat-label">{{ t('qualification.expiringWithin', { days: 90 }) }}</div><div class="stat-value">{{ expiringCount }}</div></div>
      <div class="stat-card" style="border-color:var(--danger-color,#dc2626)"><div class="stat-label">{{ t('qualification.status.expired') }}</div><div class="stat-value">{{ expiredCount }}</div></div>
    </div>

    <div class="customer-filters">
      <div class="search-box">
        <span class="search-icon">⌕</span>
        <input class="form-input" v-model="search" :placeholder="t('qualification.searchPlaceholder')" />
      </div>
      <div v-for="f in ['all', 'valid', 'expiring', 'expired']" :key="f" class="filter-chip" :class="{ active: filter === f }" @click="filter = f">
        {{ f === 'all' ? t('common.all') : statusLabel(f) }}
      </div>
    </div>

    <div v-if="loading" style="text-align:center;padding:40px;color:var(--text-tertiary)">{{ t('common.loading') }}</div>

    <div v-else class="table-wrap">
      <table class="table">
        <thead>
          <tr><th>{{ t('qualification.name') }}</th><th>{{ t('qualification.category') }}</th><th>{{ t('qualification.certNo') }}</th><th>{{ t('qualification.issuer') }}</th><th>{{ t('qualification.expireDate') }}</th><th>{{ t('qualification.owner') }}</th><th>{{ t('common.status') }}</th><th></th></tr>
        </thead>
        <tbody>
          <tr v-if="!filtered.length"><td colspan="8" style="text-align:center;padding:32px;color:var(--text-tertiary)">{{ t('qualification.empty') }}</td></tr>
          <tr v-for="q in filtered" :key="q.id">
            <td>
              {{ q.name }}
              <div v-if="q.remark" style="font-size:12px;color:var(--text-tertiary)">{{ q.remark }}</div>
            </td>
            <td>{{ categoryLabel(q.category) }}</td>
            <td style="font-family:var(--font-mono);font-size:12px">{{ q.certNo || '—' }}</td>
            <td>{{ q.issuer || '—' }}</td>
            <td>
              {{ q.expireDate ? q.expireDate.slice(0, 10) : t('qualification.permanent') }}
              <span v-if="daysLeft(q) !== null" class="days-hint" :class="{ warn: daysLeft(q) <= 30, danger: daysLeft(q) < 0 }">{{ daysLeft(q) < 0 ? t('qualification.expiredDays', { days: -daysLeft(q) }) : t('qualification.remainingDays', { days: daysLeft(q) }) }}</span>
            </td>
            <td>{{ q.ownerName || '—' }}</td>
            <td><span class="badge" :class="statusBadge(q.status)">{{ statusLabel(q.status) }}</span></td>
            <td style="white-space:nowrap">
              <button class="btn-ghost btn-sm" v-perm="'bidding:edit'" @click="openEdit(q)">✎</button>
              <button class="btn-ghost btn-sm" v-perm="'bidding:edit'" @click="remove(q)">✕</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <Teleport to="body">
      <div v-if="showModal" class="modal-overlay" @click.self="showModal = false">
        <div class="modal" style="width:600px">
          <div class="modal-header"><h3>{{ editing ? t('qualification.edit') : t('qualification.create') }}</h3><button class="btn-ghost btn-icon" @click="showModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-group"><label class="form-label">{{ t('qualification.name') }} *</label><input class="form-input" v-model="form.name" :placeholder="t('qualification.namePlaceholder')" /></div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">{{ t('qualification.category') }}</label>
                <select class="form-input" v-model="form.category">
                  <option value="license">{{ t('qualification.categories.license') }}</option>
                  <option value="qualification">{{ t('qualification.categories.qualification') }}</option>
                  <option value="certification">{{ t('qualification.categories.certification') }}</option>
                  <option value="iso">{{ t('qualification.categories.iso') }}</option>
                  <option value="other">{{ t('common.other') }}</option>
                </select>
              </div>
              <div class="form-group"><label class="form-label">{{ t('qualification.certNo') }}</label><input class="form-input" v-model="form.certNo" /></div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ t('qualification.issuer') }}</label><input class="form-input" v-model="form.issuer" /></div>
              <div class="form-group"><label class="form-label">{{ t('qualification.owner') }}</label><input class="form-input" v-model="form.ownerName" /></div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ t('qualification.issueDate') }}</label><input class="form-input" type="date" v-model="form.issueDate" /></div>
              <div class="form-group"><label class="form-label">{{ t('qualification.expireDateHint') }}</label><input class="form-input" type="date" v-model="form.expireDate" /></div>
            </div>
            <div class="form-group"><label class="form-label">{{ t('qualification.fileUrl') }}</label><input class="form-input" v-model="form.fileUrl" :placeholder="t('qualification.fileUrlPlaceholder')" /></div>
            <div class="form-group"><label class="form-label">{{ t('qualification.remark') }}</label><input class="form-input" v-model="form.remark" /></div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showModal = false">{{ t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="save" :disabled="!form.name || saving">{{ saving ? t('common.saving') : t('common.save') }}</button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { api } from '@/stores/app'
import { useToast } from '@/composables/useToast'

const { t } = useI18n()
const toast = useToast()
const loading = ref(true)
const saving = ref(false)
const list = ref([])
const search = ref('')
const filter = ref('all')
const showModal = ref(false)
const editing = ref(null)
const form = reactive({ name: '', category: 'qualification', certNo: '', issuer: '', ownerName: '', issueDate: '', expireDate: '', fileUrl: '', remark: '' })

const categoryLabel = (c) => ({ license: t('qualification.categories.license'), qualification: t('qualification.categories.qualification'), certification: t('qualification.categories.certification'), iso: t('qualification.categories.iso'), other: t('common.other') }[c] || t('common.other'))
const statusLabel = (s) => ({ valid: t('qualification.status.valid'), expiring: t('qualification.status.expiring'), expired: t('qualification.status.expired') }[s] || s)
const statusBadge = (s) => ({ valid: 'badge-success', expiring: 'badge-warning', expired: 'badge-danger' }[s] || 'badge-default')

function daysLeft(q) {
  if (!q.expireDate) return null
  return Math.floor((new Date(q.expireDate) - Date.now()) / 86400000)
}

const expiringCount = computed(() => list.value.filter(q => q.status === 'expiring').length)
const expiredCount = computed(() => list.value.filter(q => q.status === 'expired').length)
const filtered = computed(() => {
  let out = list.value
  if (filter.value !== 'all') out = out.filter(q => q.status === filter.value)
  if (search.value) {
    const s = search.value.toLowerCase()
    out = out.filter(q => (q.name || '').toLowerCase().includes(s) || (q.certNo || '').toLowerCase().includes(s) || (q.issuer || '').toLowerCase().includes(s))
  }
  return out
})

async function load() {
  loading.value = true
  try {
    const res = await api.get('/qualifications')
    list.value = res.data?.data || []
  } catch (e) {
    toast.error(t('qualification.loadFailed'))
  } finally {
    loading.value = false
  }
}
onMounted(load)

function openCreate() {
  editing.value = null
  Object.assign(form, { name: '', category: 'qualification', certNo: '', issuer: '', ownerName: '', issueDate: '', expireDate: '', fileUrl: '', remark: '' })
  showModal.value = true
}
function openEdit(q) {
  editing.value = q
  Object.assign(form, { name: q.name, category: q.category || 'qualification', certNo: q.certNo || '', issuer: q.issuer || '', ownerName: q.ownerName || '', issueDate: (q.issueDate || '').slice(0, 10), expireDate: (q.expireDate || '').slice(0, 10), fileUrl: q.fileUrl || '', remark: q.remark || '' })
  showModal.value = true
}
async function save() {
  saving.value = true
  try {
    if (editing.value) {
      await api.put(`/qualifications/${editing.value.id}`, { ...form })
    } else {
      await api.post('/qualifications', { ...form })
    }
    toast.success(t('qualification.saved'))
    showModal.value = false
    await load()
  } catch (e) {
    toast.error(e.response?.data?.message || t('common.saveFailed'))
  } finally {
    saving.value = false
  }
}
async function remove(q) {
  if (!confirm(t('qualification.deleteConfirm', { name: q.name }))) return
  try {
    await api.delete(`/qualifications/${q.id}`)
    toast.success(t('common.deleted'))
    await load()
  } catch (e) {
    toast.error(t('common.deleteFailed'))
  }
}
</script>

<style scoped>
.days-hint { font-size: 12px; color: var(--text-tertiary); }
.days-hint.warn { color: var(--warning-color, #d97706); }
.days-hint.danger { color: var(--danger-color, #dc2626); font-weight: 600; }
.form-row { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; }
</style>
