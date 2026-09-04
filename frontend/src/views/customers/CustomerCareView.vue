<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ $t('customerCare.title') }}</h1>
        <p class="page-subtitle">{{ $t('customerCare.subtitle') }}</p>
      </div>
      <div class="page-actions">
        <button class="btn btn-primary" @click="openCreate">+ {{ $t('customerCare.create') }}</button>
      </div>
    </div>

    <!-- Upcoming Alert -->
    <div v-if="upcoming.length" class="alert-banner">
      <span class="alert-icon">🔔</span>
      <span>{{ $t('customerCare.upcomingAlert', { count: upcoming.length }) }}</span>
      <button class="btn-ghost btn-sm" @click="tab = 'upcoming'">{{ $t('common.viewAll') }} →</button>
    </div>

    <!-- Tabs -->
    <div class="tab-bar">
      <div class="tab-item" :class="{ active: tab === 'all' }" @click="tab = 'all'">{{ $t('customerCare.all') }}</div>
      <div class="tab-item" :class="{ active: tab === 'upcoming' }" @click="tab = 'upcoming'">{{ $t('customerCare.upcoming') }}</div>
      <div class="tab-item" :class="{ active: tab === 'pending' }" @click="tab = 'pending'">{{ $t('customerCare.pending') }}</div>
      <div class="tab-item" :class="{ active: tab === 'completed' }" @click="tab = 'completed'">{{ $t('customerCare.completed') }}</div>
    </div>

    <!-- Filters -->
    <div class="filters-bar">
      <select v-model="filterType" class="form-input" style="width:180px">
        <option value="">{{ $t('customerCare.allTypes') }}</option>
        <option value="festival">{{ $t('customerCare.typeFestival') }}</option>
        <option value="birthday">{{ $t('customerCare.typeBirthday') }}</option>
        <option value="visit">{{ $t('customerCare.typeVisit') }}</option>
        <option value="event">{{ $t('customerCare.typeEvent') }}</option>
        <option value="anniversary">{{ $t('customerCare.typeAnniversary') }}</option>
        <option value="custom">{{ $t('customerCare.typeCustom') }}</option>
      </select>
    </div>

    <div v-if="loading" style="text-align:center;padding:40px;color:var(--text-tertiary)">{{ $t('common.loading') }}</div>

    <div v-else class="table-wrap">
      <table class="table">
        <thead>
          <tr>
            <th>{{ $t('customerCare.careType') }}</th>
            <th>{{ $t('customerCare.careTitle') }}</th>
            <th>{{ $t('customerCare.customer') }}</th>
            <th>{{ $t('customerCare.contact') }}</th>
            <th>{{ $t('customerCare.plannedDate') }}</th>
            <th>{{ $t('customerCare.owner') }}</th>
            <th>{{ $t('customerCare.priority') }}</th>
            <th>{{ $t('customerCare.status') }}</th>
            <th>{{ $t('common.actions') }}</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="c in filteredList" :key="c.id">
            <td><span class="badge" :class="typeBadge(c.careType)">{{ typeLabel(c.careType) }}</span></td>
            <td class="table-link" @click="openEdit(c)">{{ c.title }}</td>
            <td>{{ c.customerName }}</td>
            <td>{{ c.contactName || '-' }}</td>
            <td>{{ c.plannedDate }}</td>
            <td>{{ c.owner || '-' }}</td>
            <td><span class="badge" :class="priorityBadge(c.priority)">{{ priorityLabel(c.priority) }}</span></td>
            <td><span class="badge" :class="statusBadge(c.status)">{{ statusLabel(c.status) }}</span></td>
            <td>
              <button v-if="c.status === 'pending'" class="btn btn-sm btn-primary" @click="openComplete(c)">{{ $t('customerCare.markComplete') }}</button>
              <button class="btn btn-sm btn-outline" @click="openEdit(c)">{{ $t('common.edit') }}</button>
              <button class="btn btn-sm btn-ghost" @click="remove(c)">{{ $t('common.delete') }}</button>
            </td>
          </tr>
          <tr v-if="!filteredList.length">
            <td colspan="9" style="text-align:center;color:var(--text-tertiary)">{{ $t('customerCare.noData') }}</td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- Create/Edit Modal -->
    <div v-if="modal.show" class="modal-overlay" @click.self="modal.show = false">
      <div class="modal" style="width:560px">
        <div class="modal-header">
          <h3>{{ modal.isEdit ? $t('common.edit') : $t('customerCare.create') }}</h3>
          <button class="modal-close" @click="modal.show = false">×</button>
        </div>
        <div class="modal-body">
          <div class="form-group">
            <label>{{ $t('customerCare.careType') }} *</label>
            <select v-model="form.careType" class="form-input">
              <option value="festival">{{ $t('customerCare.typeFestival') }}</option>
              <option value="birthday">{{ $t('customerCare.typeBirthday') }}</option>
              <option value="visit">{{ $t('customerCare.typeVisit') }}</option>
              <option value="event">{{ $t('customerCare.typeEvent') }}</option>
              <option value="anniversary">{{ $t('customerCare.typeAnniversary') }}</option>
              <option value="custom">{{ $t('customerCare.typeCustom') }}</option>
            </select>
          </div>
          <div class="form-group">
            <label>{{ $t('customerCare.careTitle') }} *</label>
            <input v-model="form.title" class="form-input" :placeholder="$t('customerCare.titlePlaceholder')" />
          </div>
          <div class="form-group">
            <label>{{ $t('customerCare.customer') }} *</label>
            <select v-model="form.customerId" class="form-input">
              <option v-for="c in customers" :key="c.id" :value="c.id">{{ c.name }}</option>
            </select>
          </div>
          <div style="display:grid;grid-template-columns:1fr 1fr;gap:12px">
            <div class="form-group">
              <label>{{ $t('customerCare.plannedDate') }} *</label>
              <input v-model="form.plannedDate" type="date" class="form-input" />
            </div>
            <div class="form-group">
              <label>{{ $t('customerCare.priority') }}</label>
              <select v-model="form.priority" class="form-input">
                <option value="low">{{ $t('customerCare.priorityLow') }}</option>
                <option value="normal">{{ $t('customerCare.priorityNormal') }}</option>
                <option value="high">{{ $t('customerCare.priorityHigh') }}</option>
              </select>
            </div>
          </div>
          <div class="form-group">
            <label>{{ $t('customerCare.contact') }}</label>
            <input v-model="form.contactName" class="form-input" />
          </div>
          <div class="form-group">
            <label>{{ $t('customerCare.description') }}</label>
            <textarea v-model="form.description" class="form-input" rows="3"></textarea>
          </div>
          <div class="form-group">
            <label>{{ $t('customerCare.owner') }}</label>
            <input v-model="form.owner" class="form-input" />
          </div>
          <div class="form-group">
            <label>{{ $t('customerCare.recurringType') }}</label>
            <select v-model="form.recurringType" class="form-input">
              <option value="">{{ $t('customerCare.recurringNone') }}</option>
              <option value="yearly">{{ $t('customerCare.recurringYearly') }}</option>
              <option value="monthly">{{ $t('customerCare.recurringMonthly') }}</option>
              <option value="weekly">{{ $t('customerCare.recurringWeekly') }}</option>
            </select>
          </div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-outline" @click="modal.show = false">{{ $t('common.cancel') }}</button>
          <button class="btn btn-primary" @click="save">{{ $t('common.save') }}</button>
        </div>
      </div>
    </div>

    <!-- Complete Modal -->
    <div v-if="completeModal.show" class="modal-overlay" @click.self="completeModal.show = false">
      <div class="modal">
        <div class="modal-header">
          <h3>{{ $t('customerCare.markComplete') }}</h3>
          <button class="modal-close" @click="completeModal.show = false">×</button>
        </div>
        <div class="modal-body">
          <div class="form-group">
            <label>{{ $t('customerCare.result') }}</label>
            <textarea v-model="completeModal.result" class="form-input" rows="3" :placeholder="$t('customerCare.resultPlaceholder')"></textarea>
          </div>
          <div class="form-group">
            <label>{{ $t('customerCare.feedback') }}</label>
            <textarea v-model="completeModal.feedback" class="form-input" rows="3" :placeholder="$t('customerCare.feedbackPlaceholder')"></textarea>
          </div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-outline" @click="completeModal.show = false">{{ $t('common.cancel') }}</button>
          <button class="btn btn-primary" @click="submitComplete">{{ $t('common.confirm') }}</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, watch } from 'vue'
import { api } from '@/stores/app'
import { useToast } from '@/composables/useToast'
import { useI18n } from 'vue-i18n'

const toast = useToast()
const { t } = useI18n()

const loading = ref(false)
const tab = ref('all')
const filterType = ref('')
const list = ref([])
const upcoming = ref([])
const customers = ref([])
const modal = ref({ show: false, isEdit: false, editId: null })
const completeModal = ref({ show: false, id: null, result: '', feedback: '' })
const form = ref({
  careType: 'festival',
  title: '',
  customerId: '',
  plannedDate: '',
  priority: 'normal',
  contactName: '',
  description: '',
  owner: '',
  recurringType: ''
})

const filteredList = computed(() => {
  let arr = list.value
  if (tab.value === 'upcoming') arr = upcoming.value
  else if (tab.value === 'pending') arr = arr.filter(x => x.status === 'pending')
  else if (tab.value === 'completed') arr = arr.filter(x => x.status === 'completed')
  if (filterType.value) arr = arr.filter(x => x.careType === filterType.value)
  return arr
})

async function load() {
  loading.value = true
  try {
    const [allRes, upcomingRes, custRes] = await Promise.all([
      api.get('/customer-cares'),
      api.get('/customer-cares/upcoming?days=30'),
      api.get('/customers')
    ])
    list.value = allRes.data?.data || allRes.data || []
    upcoming.value = upcomingRes.data?.data || upcomingRes.data || []
    customers.value = custRes.data?.data || custRes.data || []
  } catch (e) {
    console.error(e)
    toast.error(t('common.loadFailed'))
  } finally {
    loading.value = false
  }
}

function openCreate() {
  form.value = {
    careType: 'festival',
    title: '',
    customerId: '',
    plannedDate: new Date().toISOString().slice(0, 10),
    priority: 'normal',
    contactName: '',
    description: '',
    owner: '',
    recurringType: ''
  }
  modal.value = { show: true, isEdit: false, editId: null }
}

function openEdit(c) {
  form.value = {
    careType: c.careType,
    title: c.title,
    customerId: c.customerId,
    plannedDate: c.plannedDate,
    priority: c.priority,
    contactName: c.contactName || '',
    description: c.description || '',
    owner: c.owner || '',
    recurringType: c.recurringType || ''
  }
  modal.value = { show: true, isEdit: true, editId: c.id }
}

async function save() {
  if (!form.value.title || !form.value.customerId || !form.value.plannedDate) {
    toast.error(t('customerCare.fillRequired'))
    return
  }
  try {
    if (modal.value.isEdit) {
      await api.put(`/customer-cares/${modal.value.editId}`, form.value)
    } else {
      await api.post('/customer-cares', form.value)
    }
    modal.value.show = false
    toast.success(t('common.saveSuccess'))
    await load()
  } catch (e) {
    toast.error(t('common.saveFailed'))
  }
}

function openComplete(c) {
  completeModal.value = { show: true, id: c.id, result: '', feedback: '' }
}

async function submitComplete() {
  try {
    await api.post(`/customer-cares/${completeModal.value.id}/complete`, {
      result: completeModal.value.result,
      feedback: completeModal.value.feedback
    })
    completeModal.value.show = false
    toast.success(t('common.saveSuccess'))
    await load()
  } catch (e) {
    toast.error(t('common.saveFailed'))
  }
}

async function remove(c) {
  if (!confirm(t('customerCare.confirmDelete', { title: c.title }))) return
  try {
    await api.delete(`/customer-cares/${c.id}`)
    toast.success(t('common.deleteSuccess'))
    await load()
  } catch (e) {
    toast.error(t('common.deleteFailed'))
  }
}

function typeBadge(t) {
  return { festival: 'badge-info', birthday: 'badge-warning', visit: 'badge-primary', event: 'badge-success', anniversary: 'badge-info', custom: 'badge-default' }[t] || 'badge-default'
}
function typeLabel(t) {
  return { festival: t('customerCare.typeFestival'), birthday: t('customerCare.typeBirthday'), visit: t('customerCare.typeVisit'), event: t('customerCare.typeEvent'), anniversary: t('customerCare.typeAnniversary'), custom: t('customerCare.typeCustom') }[t] || t
}
function priorityBadge(p) {
  return { low: 'badge-default', normal: 'badge-info', high: 'badge-danger' }[p] || 'badge-default'
}
function priorityLabel(p) {
  return { low: t('customerCare.priorityLow'), normal: t('customerCare.priorityNormal'), high: t('customerCare.priorityHigh') }[p] || p
}
function statusBadge(s) {
  return { pending: 'badge-warning', in_progress: 'badge-info', completed: 'badge-success', cancelled: 'badge-danger' }[s] || 'badge-default'
}
function statusLabel(s) {
  return { pending: t('customerCare.pending'), in_progress: t('customerCare.inProgress'), completed: t('customerCare.completed'), cancelled: t('customerCare.cancelled') }[s] || s
}

onMounted(load)
watch(tab, load)
</script>

<style scoped>
.alert-banner {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 16px;
  background: var(--warning-bg);
  border: 1px solid var(--warning-color);
  border-radius: 8px;
  margin-bottom: 16px;
  color: var(--warning-color);
}
.alert-icon {
  font-size: 20px;
}

.tab-bar { display: flex; gap: 4px; margin-bottom: 16px; border-bottom: 1px solid var(--border-color); }
.tab-item { padding: 8px 16px; cursor: pointer; font-size: 14px; color: var(--text-secondary); border-bottom: 2px solid transparent; transition: all .2s; }
.tab-item.active { color: var(--primary-color); border-bottom-color: var(--primary-color); font-weight: 600; }
.tab-item:hover { color: var(--primary-color); }

.filters-bar { display: flex; gap: 12px; margin-bottom: 16px; }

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
