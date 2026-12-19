<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ $t('project.list') }}</h1>
        <p class="page-subtitle">{{ $t('project.listSubtitle') }}</p>
      </div>
      <div class="page-actions">
        <router-link to="/project-templates" class="btn" v-perm="'project:view'">{{ $t('project.template.manage') }}</router-link>
        <button class="btn btn-primary" v-perm="'project:edit'" @click="openCreate">+ {{ $t('project.create') }}</button>
      </div>
    </div>

    <div class="contract-summary">
      <div class="stat-card"><div class="stat-label">{{ $t('project.totalCount') }}</div><div class="stat-value">{{ projects.length }}</div></div>
      <div class="stat-card accent"><div class="stat-label">{{ $t('project.status_in_progress') }}</div><div class="stat-value">{{ statusCount('in_progress') }}</div></div>
      <div class="stat-card info"><div class="stat-label">{{ $t('project.status_closed') }}</div><div class="stat-value">{{ statusCount('closed') }}</div></div>
      <div class="stat-card danger"><div class="stat-label">{{ $t('project.status_delayed') }}</div><div class="stat-value">{{ delayedCount }}</div></div>
    </div>

    <div class="customer-filters">
      <div class="search-box">
        <span class="search-icon">⌕</span>
        <input class="form-input" v-model="search" :placeholder="$t('project.searchProjects')" />
      </div>
      <div class="filter-chip" :class="{ active: statusFilter === 'all' }" @click="statusFilter = 'all'">{{ $t('common.all') }}</div>
      <div class="filter-chip" :class="{ active: statusFilter === 'initiated' }" @click="statusFilter = 'initiated'">{{ $t('project.status_initiated') }}</div>
      <div class="filter-chip" :class="{ active: statusFilter === 'in_progress' }" @click="statusFilter = 'in_progress'">{{ $t('project.status_in_progress') }}</div>
      <div class="filter-chip" :class="{ active: statusFilter === 'closed' }" @click="statusFilter = 'closed'">{{ $t('project.status_closed') }}</div>
      <div class="filter-chip" :class="{ active: statusFilter === 'on_hold' }" @click="statusFilter = 'on_hold'">{{ $t('project.status_on_hold') }}</div>
    </div>

    <div v-if="loading" style="text-align:center;padding:40px;color:var(--text-tertiary)">{{ $t('common.loading') }}</div>

    <template v-else>
      <div class="table-wrap">
        <table class="table">
          <thead>
            <tr>
              <th>{{ $t('project.projectCode') }}</th><th>{{ $t('project.projectName') }}</th><th>{{ $t('project.customer') }}</th><th>{{ $t('project.projectManager') }}</th>
              <th>{{ $t('project.progress') }}</th><th>{{ $t('project.budget') }}</th><th>{{ $t('project.status') }}</th><th>{{ $t('project.health') }}</th><th></th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="p in filteredProjects" :key="p.id">
              <td><span style="font-family:var(--font-mono);font-size:12px">{{ p.projectNumber }}</span></td>
              <td><router-link :to="`/projects/${p.id}`" class="table-link">{{ p.name }}</router-link></td>
              <td>{{ customerName(p.customerId) }}</td>
              <td>{{ p.projectManager || '-' }}</td>
              <td>
                <div class="progress-bar"><div class="progress-fill" :style="{ width: (p.progressPct || 0) + '%' }"></div></div>
                <span style="font-size:11px">{{ p.progressPct || 0 }}%</span>
              </td>
              <td>¥{{ (p.budgetAmount || 0).toLocaleString() }}</td>
              <td><span class="badge" :class="projStatusBadge(p.status)">{{ projStatusLabel(p.status) }}</span></td>
              <td><span class="health-dot" :class="'health-' + (p.healthStatus || 'green')"></span></td>
              <td>
                <button v-if="p.status === 'draft' || p.status === 'initiation_rejected'" class="btn btn-sm" v-perm="'project:edit'" @click="handleSubmitInitiation(p)">{{ $t('project.submitInitiation') }}</button>
                <button class="btn-ghost btn-sm" @click="openEdit(p)">✎</button>
                <button class="btn-ghost btn-sm" @click="handleDelete(p)">✕</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </template>

    <div v-if="showModal" class="modal-overlay" @click.self="showModal = false">
      <div class="modal" style="max-width:640px">
        <div class="modal-header"><h2>{{ editing ? $t('project.edit') : $t('project.create') }}</h2><button class="btn-ghost" @click="showModal = false">✕</button></div>
        <div class="modal-body">
          <div class="form-grid">
            <div class="form-group"><label>{{ $t('project.projectName') }} *</label><input class="form-input" v-model="form.name" /></div>
            <div class="form-group"><label>{{ $t('project.customer') }} *</label>
              <select class="form-input" v-model="form.customerId" @change="form.contractId = ''">
                <option value="" disabled>{{ $t('common.pleaseSelect') }}</option>
                <option v-for="c in store.customers" :key="c.id" :value="c.id">{{ c.name }}</option>
              </select>
            </div>
            <div class="form-group"><label>{{ $t('project.projectType') }}</label>
              <select class="form-input" v-model="form.projectType">
                <option value="">{{ $t('common.select') }}</option>
                <option value="software">{{ $t('project.type_software') }}</option>
                <option value="implementation">{{ $t('project.type_implementation') }}</option>
                <option value="consulting">{{ $t('project.type_consulting') }}</option>
                <option value="integration">{{ $t('project.type_integration') }}</option>
                <option value="outsourcing">{{ $t('project.type_outsourcing') }}</option>
              </select>
            </div>
            <div class="form-group"><label>{{ $t('project.priority') }}</label>
              <select class="form-input" v-model="form.priority">
                <option value="high">{{ $t('project.priority_high') }}</option><option value="medium">{{ $t('project.priority_medium') }}</option><option value="low">{{ $t('project.priority_low') }}</option>
              </select>
            </div>
            <div class="form-group"><label>{{ $t('project.budgetAmount') }}</label><input class="form-input" type="number" v-model.number="form.budgetAmount" /></div>
            <div class="form-group"><label>{{ $t('project.startDate') }}</label><input class="form-input" type="date" v-model="form.startDate" /></div>
            <div class="form-group"><label>{{ $t('project.plannedEndDate') }}</label><input class="form-input" type="date" v-model="form.plannedEndDate" /></div>
            <div class="form-group"><label>{{ $t('project.contractId') }}</label>
              <select class="form-input" v-model="form.contractId" :disabled="!form.customerId">
                <option value="">{{ $t('common.pleaseSelect') }}</option>
                <option v-for="ct in customerContracts" :key="ct.id" :value="ct.id">{{ ct.name }}</option>
              </select>
            </div>
            <div class="form-group full"><label>{{ $t('project.description') }}</label><textarea class="form-input" v-model="form.description" rows="2"></textarea></div>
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
import { useI18n } from 'vue-i18n'
import { useDataStore } from '@/stores/data'
import { useToast } from '@/composables/useToast'
import { contractsOfCustomer } from '@/utils/ownership'

const store = useDataStore()
const { t } = useI18n()
const toast = useToast()
const loading = ref(false)
const search = ref('')
const statusFilter = ref('all')
const showModal = ref(false)
const editing = ref(false)
const form = ref({})

const projects = computed(() => store.projects)
const customerContracts = computed(() => contractsOfCustomer(store.contracts, form.value.customerId))
const filteredProjects = computed(() => {
  let list = projects.value
  if (search.value) {
    const s = search.value.toLowerCase()
    list = list.filter(p => p.name?.toLowerCase().includes(s) || p.projectNumber?.toLowerCase().includes(s))
  }
  if (statusFilter.value !== 'all') list = list.filter(p => p.status === statusFilter.value)
  return list
})
const statusCount = (s) => projects.value.filter(p => p.status === s).length
const delayedCount = computed(() => projects.value.filter(p => p.status === 'in_progress' && p.plannedEndDate && new Date(p.plannedEndDate) < new Date()).length)

function customerName(id) { const c = store.customers.find(c => c.id === id); return c ? c.name : id?.slice(0, 8) || '-' }
function projStatusLabel(s) {
  const keys = { draft: 'status_draft', pending_initiation: 'status_pending_initiation', initiation_rejected: 'status_initiation_rejected', initiated: 'status_initiated', planning: 'status_planning', in_progress: 'status_in_progress', accepting: 'status_accepting', closing: 'status_closing', closed: 'status_closed', on_hold: 'status_on_hold', canceled: 'status_canceled', completed: 'status_completed', suspended: 'status_suspended', cancelled: 'status_cancelled' }
  return keys[s] ? t('project.' + keys[s]) : s
}
function projStatusBadge(s) { return { draft: 'badge-default', pending_initiation: 'badge-warning', initiation_rejected: 'badge-danger', initiated: 'badge-default', planning: 'badge-info', in_progress: 'badge-info', accepting: 'badge-warning', closing: 'badge-warning', closed: 'badge-success', on_hold: 'badge-warning', canceled: 'badge-danger', completed: 'badge-success', suspended: 'badge-warning', cancelled: 'badge-danger' }[s] || 'badge-default' }

function openCreate() { editing.value = false; form.value = { priority: 'medium' }; showModal.value = true }
function openEdit(p) { editing.value = true; form.value = { ...p }; showModal.value = true }
async function handleSave() {
  if (!form.value.name?.trim()) { toast.error(t('validation.required')); return }
  if (!form.value.customerId) { toast.error(t('project.customerRequired')); return }
  try {
    if (editing.value) await store.updateProject(form.value.id, form.value)
    else await store.createProject(form.value)
    toast.success(t('common.saveSuccess'))
    showModal.value = false
  } catch (e) {
    toast.error(e.response?.data?.message || e.message || t('common.saveFailed'))
  }
}
// #1 立项审批：draft/initiation_rejected → pending_initiation，审批在审批中心完成
async function handleSubmitInitiation(p) {
  try {
    await store.submitProjectInitiationApproval(p.id)
    toast.success(t('project.submitInitiationSuccess'))
  } catch (e) {
    toast.error(e.response?.data?.message || e.message || t('common.saveFailed'))
  }
}
async function handleDelete(p) {
  if (!confirm(t('project.deleteConfirmName', { name: p.name }))) return
  await store.deleteProject(p.id)
}

onMounted(async () => {
  loading.value = true
  await Promise.all([
    store.fetchProjects(),
    store.fetchCustomers ? store.fetchCustomers() : Promise.resolve(),
    store.fetchContracts ? store.fetchContracts() : Promise.resolve(),
  ])
  loading.value = false
})
</script>

<style scoped>
.form-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; }
.form-group.full { grid-column: 1 / -1; }
.progress-bar { width: 80px; height: 6px; background: var(--bg-secondary); border-radius: 3px; overflow: hidden; display: inline-block; vertical-align: middle; margin-right: 4px; }
.progress-fill { height: 100%; background: var(--primary-color); transition: width 0.3s; }
.health-dot { display: inline-block; width: 10px; height: 10px; border-radius: 50%; }
.health-green { background: #22c55e; }
.health-yellow { background: #f59e0b; }
.health-red { background: #ef4444; }
</style>
