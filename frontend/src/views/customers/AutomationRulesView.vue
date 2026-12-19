<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ $t('automation.title') }}</h1>
        <p class="page-subtitle">{{ $t('automation.subtitle') }}</p>
      </div>
      <div class="page-actions">
        <button class="btn btn-outline" @click="runNow" :disabled="running">{{ running ? $t('automation.running') : $t('automation.runNow') }}</button>
        <button class="btn btn-primary" v-perm="'customer:edit'" @click="openEdit(null)">+ {{ $t('automation.newRule') }}</button>
      </div>
    </div>

    <div class="customer-filters" style="margin-bottom:16px;">
      <div class="filter-chip" :class="{ active: tab === 'rules' }" @click="tab = 'rules'">{{ $t('automation.tabRules') }}</div>
      <div class="filter-chip" :class="{ active: tab === 'logs' }" @click="tab = 'logs'; loadLogs()">{{ $t('automation.tabLogs') }}</div>
    </div>

    <div v-if="tab === 'rules'" class="table-wrap">
      <table class="table">
        <thead><tr><th>{{ $t('automation.colRuleName') }}</th><th>{{ $t('automation.colTriggerType') }}</th><th>{{ $t('automation.colDescription') }}</th><th>{{ $t('automation.colFireCount') }}</th><th>{{ $t('automation.colLastRun') }}</th><th>{{ $t('common.status') }}</th><th></th></tr></thead>
        <tbody>
          <tr v-if="rules.length === 0"><td colspan="7" style="text-align:center;padding:32px;color:var(--text-tertiary)">{{ $t('automation.noRules') }}</td></tr>
          <tr v-for="r in rules" :key="r.id">
            <td>{{ r.name }}</td>
            <td><span class="badge badge-info">{{ triggerLabel(r.triggerType) }}</span></td>
            <td style="max-width:320px;font-size:13px;color:var(--text-secondary)">{{ r.description }}</td>
            <td>{{ r.fireCount }}</td>
            <td style="font-size:12px;">{{ r.lastRunAt || '—' }}<div v-if="r.lastResult" style="color:var(--text-tertiary)">{{ r.lastResult }}</div></td>
            <td><span class="badge" :class="r.isActive ? 'badge-success' : 'badge-default'">{{ r.isActive ? $t('common.enable') : $t('common.disable') }}</span></td>
            <td style="white-space:nowrap;">
              <button class="btn-ghost btn-sm" v-perm="'customer:edit'" @click="openEdit(r)">{{ $t('common.edit') }}</button>
              <button class="btn-ghost btn-sm" v-perm="'customer:edit'" @click="toggle(r)">{{ r.isActive ? $t('common.disable') : $t('common.enable') }}</button>
              <button class="btn-ghost btn-sm" v-perm="'customer:edit'" @click="remove(r)">✕</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <div v-if="tab === 'logs'" class="table-wrap">
      <table class="table">
        <thead><tr><th>{{ $t('automation.colTime') }}</th><th>{{ $t('automation.colRule') }}</th><th>{{ $t('automation.colTarget') }}</th><th>{{ $t('automation.colAction') }}</th><th>{{ $t('automation.colResult') }}</th><th>{{ $t('customer.owner') }}</th></tr></thead>
        <tbody>
          <tr v-if="logs.length === 0"><td colspan="6" style="text-align:center;padding:32px;color:var(--text-tertiary)">{{ $t('automation.noLogs') }}</td></tr>
          <tr v-for="l in logs" :key="l.id">
            <td style="font-size:12px;white-space:nowrap;">{{ (l.createdAt || '').replace('T', ' ').slice(0, 16) }}</td>
            <td>{{ l.ruleName }}</td>
            <td>{{ l.targetName }}<div style="font-size:11px;color:var(--text-tertiary)">{{ targetTypeLabel(l.targetType) }}</div></td>
            <td><span class="badge badge-info">{{ actionLabel(l.action) }}</span></td>
            <td style="font-size:13px;">{{ l.result }}</td>
            <td>{{ l.ownerName || '—' }}</td>
          </tr>
        </tbody>
      </table>
    </div>

    <Teleport to="body">
      <div v-if="showEdit" class="modal-overlay" @click.self="showEdit = false">
        <div class="modal" style="width:560px;">
          <div class="modal-header">
            <h3>{{ form.id ? $t('automation.editRule') : $t('automation.newRule') }}</h3>
            <button class="btn-ghost btn-icon" @click="showEdit = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('automation.colRuleName') }} *</label><input class="form-input" v-model="form.name" /></div>
              <div class="form-group">
                <label class="form-label">{{ $t('automation.colTriggerType') }}</label>
                <select class="form-input" v-model="form.triggerType">
                  <option value="opportunity_key_amount">{{ $t('automation.triggerTypes.opportunity_key_amount') }}</option>
                  <option value="opportunity_bant_low">{{ $t('automation.triggerTypes.opportunity_bant_low') }}</option>
                  <option value="no_follow_remind">{{ $t('automation.triggerTypes.no_follow_remind') }}</option>
                  <option value="care_remind">{{ $t('automation.triggerTypes.care_remind') }}</option>
                  <option value="owner_change_approval">{{ $t('automation.triggerTypes.owner_change_approval') }}</option>
                  <option value="resign_transfer">{{ $t('automation.triggerTypes.resign_transfer') }}</option>
                </select>
              </div>
            </div>
            <div class="form-group"><label class="form-label">{{ $t('automation.description') }}</label><input class="form-input" v-model="form.description" /></div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('automation.priority') }}</label><input class="form-input" type="number" v-model.number="form.priority" /></div>
              <div class="form-group">
                <label class="form-label">{{ $t('common.status') }}</label>
                <select class="form-input" v-model="form.isActive"><option :value="true">{{ $t('common.enable') }}</option><option :value="false">{{ $t('common.disable') }}</option></select>
              </div>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showEdit = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="save" :disabled="!form.name">{{ form.id ? $t('common.save') : $t('automation.create') }}</button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { api } from '@/stores/app'
import { useToast } from '@/composables/useToast'

const { t } = useI18n()
const toast = useToast()
const tab = ref('rules')
const rules = ref([])
const logs = ref([])
const running = ref(false)
const showEdit = ref(false)
const form = reactive({ id: '', name: '', triggerType: 'no_follow_remind', description: '', priority: 100, isActive: true })

const triggerLabel = (x) => ({
  opportunity_key_amount: t('automation.triggerLabels.opportunity_key_amount'),
  opportunity_bant_low: t('automation.triggerLabels.opportunity_bant_low'),
  no_follow_remind: t('automation.triggerLabels.no_follow_remind'),
  care_remind: t('automation.triggerLabels.care_remind'),
  owner_change_approval: t('automation.triggerLabels.owner_change_approval'),
  resign_transfer: t('automation.triggerLabels.resign_transfer'),
}[x] || x)
const actionLabel = (a) => ({
  mark_key: t('automation.actionLabels.mark_key'),
  downgrade: t('automation.actionLabels.downgrade'),
  remind: t('automation.actionLabels.remind'),
  escalate: t('automation.actionLabels.escalate'),
  care_remind: t('automation.actionLabels.care_remind'),
  approval: t('automation.actionLabels.approval'),
  transfer: t('automation.actionLabels.transfer'),
}[a] || a)
const targetTypeLabel = (x) => ({ customer: t('automation.targetTypes.customer'), opportunity: t('automation.targetTypes.opportunity') }[x] || x)

async function load() {
  try {
    const res = await api.get('/automation-rules')
    rules.value = res.data?.data || []
  } catch (e) { toast.error(t('automation.loadRulesFailed')) }
}
async function loadLogs() {
  try {
    const res = await api.get('/automation-rule-logs', { params: { limit: 200 } })
    logs.value = res.data?.data || []
  } catch (e) { toast.error(t('automation.loadLogsFailed')) }
}
function openEdit(r) {
  Object.assign(form, r
    ? { id: r.id, name: r.name, triggerType: r.triggerType, description: r.description, priority: r.priority, isActive: r.isActive }
    : { id: '', name: '', triggerType: 'no_follow_remind', description: '', priority: 100, isActive: true })
  showEdit.value = true
}
async function save() {
  try {
    const body = { name: form.name, triggerType: form.triggerType, description: form.description, priority: form.priority, isActive: form.isActive }
    if (form.id) await api.put(`/automation-rules/${form.id}`, body)
    else await api.post('/automation-rules', body)
    toast.success(t('automation.ruleSaved'))
    showEdit.value = false
    await load()
  } catch (e) { toast.error(e.response?.data?.message || t('common.saveFailed')) }
}
async function toggle(r) {
  try { await api.put(`/automation-rules/${r.id}`, { isActive: !r.isActive }); await load() }
  catch (e) { toast.error(t('automation.opFailed')) }
}
async function remove(r) {
  if (!confirm(t('automation.deleteRuleConfirm', { name: r.name }))) return
  try { await api.delete(`/automation-rules/${r.id}`); toast.success(t('common.deleted')); await load() }
  catch (e) { toast.error(t('common.deleteFailed')) }
}
async function runNow() {
  running.value = true
  try {
    const res = await api.post('/automation-rules/run')
    toast.success(t('automation.runDone', { n: res.data?.data?.fired || 0 }))
    await load()
  } catch (e) { toast.error(t('automation.runFailed')) } finally { running.value = false }
}
onMounted(load)
</script>
