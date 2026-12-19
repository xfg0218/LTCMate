<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h2 class="page-title">{{ tr('workReport.dashboardTitle') }}</h2>
        <p class="page-desc">{{ tr('workReport.subtitle') }}</p>
      </div>
      <button class="btn btn-primary" @click="openCreate">{{ tr('workReport.writeAction') }}</button>
    </div>

    <div class="customer-filters">
      <div class="filter-chip" :class="{ active: typeFilter === '' }" @click="typeFilter = ''">{{ tr('common.all') }}</div>
      <div class="filter-chip" :class="{ active: typeFilter === 'daily' }" @click="typeFilter = 'daily'">{{ tr('workReport.types.daily') }}</div>
      <div class="filter-chip" :class="{ active: typeFilter === 'weekly' }" @click="typeFilter = 'weekly'">{{ tr('workReport.types.weekly') }}</div>
      <span style="width:1px;height:18px;background:var(--border);margin:0 6px"></span>
      <div class="filter-chip" :class="{ active: roleFilter === '' }" @click="roleFilter = ''">{{ tr('workReport.allRoles') }}</div>
      <div class="filter-chip" :class="{ active: roleFilter === 'sales' }" @click="roleFilter = 'sales'">{{ tr('workReport.roles.sales') }}</div>
      <div class="filter-chip" :class="{ active: roleFilter === 'presales' }" @click="roleFilter = 'presales'">{{ tr('workReport.roles.presales') }}</div>
      <div class="filter-chip" :class="{ active: roleFilter === 'delivery' }" @click="roleFilter = 'delivery'">{{ tr('workReport.roles.delivery') }}</div>
      <div class="filter-chip" :class="{ active: roleFilter === 'support' }" @click="roleFilter = 'support'">{{ tr('workReport.roles.support') }}</div>
      <span style="width:1px;height:18px;background:var(--border);margin:0 6px"></span>
      <div class="filter-chip" :class="{ active: mineOnly }" @click="mineOnly = !mineOnly">{{ tr('workReport.mineOnly') }}</div>
    </div>

    <div v-if="summary" class="report-summary">
      <span class="report-summary-title">{{ summary.reportType === 'daily' ? tr('workReport.dailySubmission') : tr('workReport.weeklySubmission', { date: summary.reportDate }) }}</span>
      <span v-for="r in summary.byRole" :key="r.roleType" class="report-summary-item">
        {{ tr('workReport.rolePrefix', { role: roleLabel(r.roleType) }) }}
        <b :style="{ color: r.submitted > 0 ? '#0a7d55' : 'var(--danger)' }">{{ r.submitted }}</b>
        <span v-if="r.authors && r.authors.length" style="color:var(--text-tertiary)">{{ tr('workReport.authors', { names: r.authors.join(tr('workReport.listSeparator')) }) }}</span>
      </span>
    </div>

    <div v-if="loading" style="text-align:center;padding:40px;color:var(--text-tertiary)">{{ tr('common.loading') }}</div>
    <div class="table-wrap" v-else>
      <table class="table">
        <thead>
          <tr>
            <th>{{ tr('common.date') }}</th><th>{{ tr('workReport.type') }}</th><th>{{ tr('workReport.role') }}</th><th>{{ tr('workReport.author') }}</th>
            <th>{{ tr('workReport.linkedEntities') }}</th><th>{{ tr('workReport.workContent') }}</th><th>{{ tr('workReport.hours') }}</th><th>{{ tr('common.status') }}</th><th></th>
          </tr>
        </thead>
        <tbody>
          <tr v-if="reports.length === 0">
            <td colspan="9" style="text-align:center;padding:32px;color:var(--text-tertiary)">{{ tr('workReport.noReports') }}</td>
          </tr>
          <tr v-for="w in reports" :key="w.id">
            <td style="white-space:nowrap">{{ w.reportDate }}</td>
            <td><span class="badge" :class="w.reportType === 'daily' ? 'badge-info' : 'badge-warning'">{{ typeLabel(w.reportType) }}</span></td>
            <td>{{ roleLabel(w.roleType) }}</td>
            <td>{{ w.authorName || '—' }}</td>
            <td style="max-width:280px">
              <span v-if="w.projectName" class="mini-tag">{{ tr('workReport.projectTag', { name: w.projectName }) }}</span>
              <span v-if="w.opportunityName" class="mini-tag">{{ tr('workReport.opportunityTag', { name: w.opportunityName }) }}</span>
              <span v-if="w.customerName" class="mini-tag">{{ tr('workReport.customerTag', { name: w.customerName }) }}</span>
              <span v-if="w.ticketNumber" class="mini-tag">{{ tr('workReport.ticketTag', { number: w.ticketNumber }) }}</span>
              <span v-if="!w.projectName && !w.opportunityName && !w.customerName && !w.ticketNumber">—</span>
            </td>
            <td style="max-width:320px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap" :title="w.done">{{ w.done }}</td>
            <td>{{ w.hours || '—' }}</td>
            <td><span class="badge" :class="w.status === 'submitted' ? 'badge-success' : 'badge-default'">{{ w.status === 'submitted' ? tr('workReport.submitted') : tr('workReport.draft') }}</span></td>
            <td style="white-space:nowrap">
              <button class="btn-ghost btn-sm" @click="openEdit(w)">{{ tr('common.edit') }}</button>
              <button v-if="w.status !== 'submitted'" class="btn-ghost btn-sm btn-action" @click="submit(w)">{{ tr('workReport.submit') }}</button>
              <button class="btn-ghost btn-sm" :aria-label="tr('common.delete')" @click="remove(w)">✕</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- 写报告弹窗 -->
    <Teleport to="body">
      <div v-if="showModal" class="modal-overlay" @click.self="showModal = false">
        <div class="modal" style="width:680px;max-width:94vw">
          <div class="modal-header">
            <h3>{{ editing ? tr('workReport.editReport') : tr('workReport.writeReport') }}</h3>
            <button class="btn-ghost btn-sm" :aria-label="tr('workReport.close')" @click="showModal = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">{{ tr('workReport.type') }} *</label>
                <select class="form-input" v-model="form.reportType">
                  <option value="daily">{{ tr('workReport.types.daily') }}</option>
                  <option value="weekly">{{ tr('workReport.types.weekly') }}</option>
                </select>
              </div>
              <div class="form-group">
                <label class="form-label">{{ tr('workReport.role') }} *</label>
                <select class="form-input" v-model="form.roleType">
                  <option value="sales">{{ tr('workReport.roles.sales') }}</option>
                  <option value="presales">{{ tr('workReport.roles.presales') }}</option>
                  <option value="delivery">{{ tr('workReport.roles.delivery') }}</option>
                  <option value="support">{{ tr('workReport.roles.support') }}</option>
                </select>
              </div>
              <div class="form-group">
                <label class="form-label">{{ form.reportType === 'daily' ? tr('workReport.requiredDate') : tr('workReport.requiredWeek') }}</label>
                <input v-if="form.reportType === 'daily'" type="date" class="form-input" v-model="form.reportDate" />
                <input v-else class="form-input" v-model="form.reportDate" :placeholder="tr('workReport.weekPlaceholder')" />
              </div>
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">{{ tr('workReport.linkProject') }}</label>
                <select class="form-input" v-model="form.projectId">
                  <option value="">{{ tr('workReport.noLink') }}</option>
                  <option v-for="p in projects" :key="p.id" :value="p.id">{{ p.name }}</option>
                </select>
              </div>
              <div class="form-group">
                <label class="form-label">{{ tr('workReport.linkOpportunity') }}</label>
                <select class="form-input" v-model="form.opportunityId">
                  <option value="">{{ tr('workReport.noLink') }}</option>
                  <option v-for="o in opportunities" :key="o.id" :value="o.id">{{ o.name }}</option>
                </select>
              </div>
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">{{ tr('workReport.linkCustomer') }}</label>
                <select class="form-input" v-model="form.customerId">
                  <option value="">{{ tr('workReport.noLink') }}</option>
                  <option v-for="c in customers" :key="c.id" :value="c.id">{{ c.name }}</option>
                </select>
              </div>
              <div class="form-group">
                <label class="form-label">{{ tr('workReport.linkTicket') }}</label>
                <select class="form-input" v-model="form.ticketId">
                  <option value="">{{ tr('workReport.noLink') }}</option>
                  <option v-for="t in tickets" :key="t.id" :value="t.id">{{ t.ticketNumber }} · {{ t.title }}</option>
                </select>
              </div>
            </div>
            <div class="form-group">
              <label class="form-label">{{ form.reportType === 'daily' ? tr('workReport.doneToday') : tr('workReport.doneThisWeek') }}</label>
              <textarea class="form-input" rows="4" v-model="form.done" :placeholder="tr('workReport.donePlaceholder')"></textarea>
            </div>
            <div class="form-group">
              <label class="form-label">{{ form.reportType === 'daily' ? tr('workReport.planTomorrow') : tr('workReport.planNextWeek') }}</label>
              <textarea class="form-input" rows="3" v-model="form.plan"></textarea>
            </div>
            <div class="form-row">
              <div class="form-group" style="flex:2">
                <label class="form-label">{{ tr('workReport.issuesAndSupport') }}</label>
                <textarea class="form-input" rows="2" v-model="form.issues"></textarea>
              </div>
              <div class="form-group" style="flex:1">
                <label class="form-label">{{ tr('workReport.hoursSpent') }}</label>
                <input type="number" min="0" step="0.5" class="form-input" v-model.number="form.hours" />
              </div>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showModal = false">{{ tr('common.cancel') }}</button>
            <button class="btn btn-primary" :disabled="!form.done || !form.reportDate || saving" @click="save">{{ saving ? tr('common.saving') : tr('common.save') }}</button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { api } from '@/stores/app'
import { useAppStore } from '@/stores/app'
import { useToast } from '@/composables/useToast'

const { t: tr } = useI18n()
const toast = useToast()
const appStore = useAppStore()

const reports = ref([])
const loading = ref(true)
const typeFilter = ref('')
const roleFilter = ref('')
const mineOnly = ref(false)
const summary = ref(null)

const projects = ref([])
const opportunities = ref([])
const customers = ref([])
const tickets = ref([])

const showModal = ref(false)
const editing = ref(null)
const saving = ref(false)
const form = reactive({
  reportType: 'daily', roleType: 'sales', reportDate: '',
  projectId: '', opportunityId: '', customerId: '', ticketId: '',
  done: '', plan: '', issues: '', hours: null
})

const roleLabel = (r) => ({ sales: tr('workReport.roles.sales'), presales: tr('workReport.roles.presales'), delivery: tr('workReport.roles.delivery'), support: tr('workReport.roles.support') }[r] || r)
const typeLabel = (t) => ({ daily: tr('workReport.types.daily'), weekly: tr('workReport.types.weekly') }[t] || t)

const today = () => new Date().toISOString().slice(0, 10)

async function load() {
  loading.value = true
  try {
    const params = {}
    if (typeFilter.value) params.reportType = typeFilter.value
    if (roleFilter.value) params.roleType = roleFilter.value
    if (mineOnly.value && appStore.user) params.authorId = appStore.user.id
    const res = await api.get('/work-reports', { params })
    reports.value = res.data || []
  } catch (e) {
    toast.error(tr('workReport.loadFailed'))
  } finally {
    loading.value = false
  }
}

async function loadSummary() {
  try {
    const res = await api.get('/work-reports/summary', { params: { reportType: 'daily', reportDate: today() } })
    summary.value = res.data
  } catch (e) { /* 摘要非关键 */ }
}

async function loadRefs() {
  const safe = (p) => p.then(r => r.data || []).catch(() => [])
  const [ps, os, cs, ts] = await Promise.all([
    safe(api.get('/projects')),
    safe(api.get('/opportunities')),
    safe(api.get('/customers')),
    safe(api.get('/all/support-tickets'))
  ])
  projects.value = ps
  opportunities.value = os
  customers.value = cs
  tickets.value = ts
}

function resetForm() {
  Object.assign(form, {
    reportType: 'daily', roleType: 'sales', reportDate: today(),
    projectId: '', opportunityId: '', customerId: '', ticketId: '',
    done: '', plan: '', issues: '', hours: null
  })
}

function openCreate() {
  editing.value = null
  resetForm()
  showModal.value = true
}

function openEdit(w) {
  editing.value = w
  Object.assign(form, {
    reportType: w.reportType, roleType: w.roleType, reportDate: w.reportDate,
    projectId: w.projectId || '', opportunityId: w.opportunityId || '',
    customerId: w.customerId || '', ticketId: w.ticketId || '',
    done: w.done, plan: w.plan || '', issues: w.issues || '', hours: w.hours || null
  })
  showModal.value = true
}

async function save() {
  saving.value = true
  const payload = {
    reportType: form.reportType, roleType: form.roleType, reportDate: form.reportDate,
    projectId: form.projectId, opportunityId: form.opportunityId,
    customerId: form.customerId, ticketId: form.ticketId,
    done: form.done, plan: form.plan, issues: form.issues, hours: form.hours
  }
  try {
    if (editing.value) {
      await api.put(`/work-reports/${editing.value.id}`, payload)
      toast.success(tr('workReport.updated'))
    } else {
      await api.post('/work-reports', payload)
      toast.success(tr('workReport.saved'))
    }
    showModal.value = false
    load(); loadSummary()
  } catch (e) {
    toast.error(e?.response?.data?.message || tr('common.saveFailed'))
  } finally {
    saving.value = false
  }
}

async function submit(w) {
  try {
    await api.post(`/work-reports/${w.id}/submit`)
    toast.success(tr('workReport.submitted'))
    load(); loadSummary()
  } catch (e) {
    toast.error(tr('workReport.submitFailed'))
  }
}

async function remove(w) {
  if (!confirm(tr('workReport.confirmDelete'))) return
  try {
    await api.delete(`/work-reports/${w.id}`)
    toast.success(tr('common.deleted'))
    load(); loadSummary()
  } catch (e) {
    toast.error(tr('common.deleteFailed'))
  }
}

watch([typeFilter, roleFilter, mineOnly], load)
onMounted(() => {
  load()
  loadSummary()
  loadRefs()
})
</script>

<style scoped>
.page-header {
  display: flex; align-items: flex-start; justify-content: space-between;
  margin-bottom: var(--sp-4);
}
.page-title { font-family: var(--font-display); font-size: 20px; font-weight: 700; color: var(--ink); }
.page-desc { font-size: 13px; color: var(--text-tertiary); margin-top: 4px; }
.report-summary {
  display: flex; flex-wrap: wrap; gap: 8px 18px; align-items: center;
  padding: 10px 14px; margin-bottom: var(--sp-3);
  background: var(--surface-2); border: 1px solid var(--border);
  border-radius: var(--r-md); font-size: 13px; color: var(--text);
}
.report-summary-title { font-weight: 600; color: var(--ink); }
.mini-tag {
  display: inline-block; font-size: 11px; padding: 1px 7px; margin: 1px 4px 1px 0;
  border-radius: var(--r-sm); background: var(--neutral-soft); color: var(--text-2);
}
</style>
