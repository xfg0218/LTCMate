<template>
  <div class="page-view">
    <AcquisitionOverview
      icon="⛺"
      :title="$t('campaign.title')"
      :desc="$t('campaign.subtitle')"
      :stats="campaignStats"
    >
      <template #actions>
        <button class="btn btn-outline" @click="openLedger">{{ $t('campaign.channelLedgerBtn') }}</button>
        <button class="btn btn-primary" v-perm="'lead:edit'" @click="openEdit(null)">{{ $t('campaign.newCampaign') }}</button>
      </template>
      <template #extra>
        <div class="cp-types">
          <span class="cp-types-label">{{ $t('campaign.typeDist') }}</span>
          <span v-for="td in typeDist" :key="td.type" class="cp-type-chip">
            {{ td.label }}<b>{{ td.count }}</b>
          </span>
        </div>
      </template>
    </AcquisitionOverview>

    <div v-if="loading" style="text-align:center;padding:40px;color:var(--text-tertiary)">{{ $t('common.loading') }}</div>

    <div v-else class="table-wrap">
      <table class="table">
        <thead>
          <tr>
            <th>{{ $t('campaign.colName') }}</th>
            <th>{{ $t('campaign.colType') }}</th>
            <th>{{ $t('campaign.colDates') }}</th>
            <th>{{ $t('campaign.colBudgetCost') }}</th>
            <th>{{ $t('campaign.colStatus') }}</th>
            <th>{{ $t('campaign.colRegCheckin') }}</th>
            <th>{{ $t('campaign.colImportedLeads') }}</th>
            <th></th>
          </tr>
        </thead>
        <tbody>
          <tr v-if="campaigns.length === 0">
            <td colspan="8" style="text-align:center;padding:32px;color:var(--text-tertiary)">{{ $t('campaign.empty') }}</td>
          </tr>
          <tr v-for="cp in campaigns" :key="cp.id">
            <td>
              <a class="table-link" @click="openDetail(cp)">{{ cp.name }}</a>
            </td>
            <td><span class="badge badge-default">{{ typeLabel(cp.type) }}</span></td>
            <td style="font-size:13px;">{{ cp.startDate || '—' }} ~ {{ cp.endDate || '—' }}</td>
            <td style="font-size:13px;">¥{{ fmt(cp.budget) }} / ¥{{ fmt(cp.cost) }}</td>
            <td><span class="badge" :class="statusBadge(cp.status)">{{ statusLabel(cp.status) }}</span></td>
            <td>{{ regStats(cp.id).total }} / {{ regStats(cp.id).attended }}</td>
            <td>{{ regStats(cp.id).imported }}</td>
            <td style="white-space:nowrap;">
              <button class="btn-ghost btn-sm btn-action" @click="openDetail(cp)">{{ $t('campaign.detail') }}</button>
              <button class="btn-ghost btn-sm btn-action" @click="openROI(cp)">{{ $t('campaign.roi') }}</button>
              <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="openEdit(cp)">{{ $t('common.edit') }}</button>
              <button class="btn-ghost btn-sm btn-action" v-perm="'lead:edit'" @click="handleImport(cp)">{{ $t('campaign.importLeads') }}</button>
              <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="handleDelete(cp)">✕</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- 活动详情（报名/签到/导入） -->
    <Teleport to="body">
      <div v-if="detail" class="modal-overlay" @click.self="detail = null">
        <div class="modal" style="width:760px;">
          <div class="modal-header">
            <h3>{{ detail.name }} — {{ $t('campaign.regCheckinTitle') }}</h3>
            <button class="btn-ghost btn-icon" @click="detail = null">✕</button>
          </div>
          <div class="modal-body">
            <div style="display:flex;gap:8px;margin-bottom:12px;flex-wrap:wrap;">
              <span class="badge badge-info">{{ typeLabel(detail.type) }}</span>
              <span class="badge" :class="statusBadge(detail.status)">{{ statusLabel(detail.status) }}</span>
              <span style="font-size:13px;color:var(--text-secondary);align-self:center;">
                {{ $t('campaign.budgetCostLine', { budget: fmt(detail.budget), cost: fmt(detail.cost) }) }}
              </span>
            </div>
            <div class="form-row" v-perm="'lead:edit'">
              <div class="form-group"><input class="form-input" v-model="regForm.company" :placeholder="$t('campaign.phCompany')" /></div>
              <div class="form-group"><input class="form-input" v-model="regForm.contactName" :placeholder="$t('campaign.phContact')" /></div>
              <div class="form-group"><input class="form-input" v-model="regForm.phone" :placeholder="$t('campaign.phPhone')" /></div>
              <button class="btn btn-outline" @click="handleAddReg" :disabled="!regForm.contactName || !regForm.phone">{{ $t('campaign.addReg') }}</button>
            </div>
            <div class="table-wrap">
              <table class="table">
                <thead>
                  <tr><th>{{ $t('campaign.regCompany') }}</th><th>{{ $t('campaign.regContact') }}</th><th>{{ $t('campaign.regPhone') }}</th><th>{{ $t('campaign.regCheckin') }}</th><th>{{ $t('campaign.regLead') }}</th><th></th></tr>
                </thead>
                <tbody>
                  <tr v-if="regs.length === 0">
                    <td colspan="6" style="text-align:center;padding:20px;color:var(--text-tertiary)">{{ $t('campaign.noRegs') }}</td>
                  </tr>
                  <tr v-for="r in regs" :key="r.id">
                    <td>{{ r.company || '—' }}</td>
                    <td>{{ r.contactName }}</td>
                    <td>{{ r.phone }}</td>
                    <td>
                      <span v-if="r.attended" class="badge badge-success">✓ {{ r.checkedInAt }}</span>
                      <button v-else class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="handleCheckin(r)">{{ $t('campaign.regCheckin') }}</button>
                    </td>
                    <td>
                      <router-link v-if="r.importedLeadId" :to="`/leads/${r.importedLeadId}`" class="table-link">{{ $t('campaign.imported') }}</router-link>
                      <span v-else style="color:var(--text-tertiary)">—</span>
                    </td>
                    <td><button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="handleDeleteReg(r)">✕</button></td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="detail = null">{{ $t('campaign.close') }}</button>
            <button class="btn btn-primary" v-perm="'lead:edit'" @click="handleImport(detail)">{{ $t('campaign.importAll') }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 活动 ROI -->
    <Teleport to="body">
      <div v-if="showROI" class="modal-overlay" @click.self="showROI = false">
        <div class="modal" style="width:560px;">
          <div class="modal-header">
            <h3>{{ roiCampaign?.name }} — {{ $t('campaign.roiTitle') }}</h3>
            <button class="btn-ghost btn-icon" @click="showROI = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="roi-grid">
              <div class="roi-item"><div class="roi-label">{{ $t('campaign.colRegCheckin') }}</div><div class="roi-value">{{ roi.registrations || 0 }} / {{ roi.checkins || 0 }}</div></div>
              <div class="roi-item"><div class="roi-label">{{ $t('campaign.roiImported') }}</div><div class="roi-value">{{ roi.importedLeads || 0 }}（{{ roi.targetLeads || 0 }}）</div></div>
              <div class="roi-item"><div class="roi-label">{{ $t('campaign.roiConverted') }}</div><div class="roi-value">{{ roi.convertedLeads || 0 }}</div></div>
              <div class="roi-item"><div class="roi-label">{{ $t('campaign.roiWon') }}</div><div class="roi-value">¥{{ fmt(roi.wonAmount) }}</div></div>
              <div class="roi-item"><div class="roi-label">{{ $t('campaign.roiBudgetCost') }}</div><div class="roi-value">¥{{ fmt(roi.budget) }} / ¥{{ fmt(roi.cost) }}</div></div>
              <div class="roi-item"><div class="roi-label">{{ $t('campaign.roiCac') }}</div><div class="roi-value">¥{{ Number(roi.cac || 0).toFixed(0) }}</div></div>
              <div class="roi-item roi-highlight"><div class="roi-label">{{ $t('campaign.roi') }}</div>
                <div class="roi-value" :style="{ color: Number(roi.roiPct || 0) >= 0 ? '#10b981' : '#ef4444' }">{{ roi.roiPct || '0.0' }}%</div>
              </div>
            </div>
            <p style="font-size:12px;color:var(--text-tertiary);margin-top:10px;">{{ $t('campaign.roiFormula') }}</p>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showROI = false">{{ $t('campaign.close') }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 新建/编辑活动 -->
    <Teleport to="body">
      <div v-if="showEdit" class="modal-overlay" @click.self="showEdit = false">
        <div class="modal" style="width:560px;">
          <div class="modal-header">
            <h3>{{ form.id ? $t('campaign.editTitle') : $t('campaign.newTitle') }}</h3>
            <button class="btn-ghost btn-icon" @click="showEdit = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">{{ $t('campaign.nameLabel') }}</label>
                <input class="form-input" v-model="form.name" :placeholder="$t('campaign.namePlaceholder')" />
              </div>
              <div class="form-group">
                <label class="form-label">{{ $t('campaign.type') }}</label>
                <select class="form-input" v-model="form.type">
                  <option value="webinar">{{ $t('campaign.typeWebinar') }}</option>
                  <option value="exhibition">{{ $t('campaign.typeExhibition') }}</option>
                  <option value="salon">{{ $t('campaign.typeSalon') }}</option>
                  <option value="content">{{ $t('campaign.typeContent') }}</option>
                  <option value="ad">{{ $t('campaign.typeAd') }}</option>
                  <option value="outbound">{{ $t('campaign.typeOutbound') }}</option>
                  <option value="seo_sem">{{ $t('campaign.typeSeoSem') }}</option>
                  <option value="social">{{ $t('campaign.typeSocial') }}</option>
                  <option value="edm">{{ $t('campaign.typeEdm') }}</option>
                </select>
              </div>
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">{{ $t('campaign.startDate') }}</label>
                <input class="form-input" type="date" v-model="form.startDate" />
              </div>
              <div class="form-group">
                <label class="form-label">{{ $t('campaign.endDate') }}</label>
                <input class="form-input" type="date" v-model="form.endDate" />
              </div>
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">{{ $t('campaign.budget') }}</label>
                <input class="form-input" type="number" v-model.number="form.budget" />
              </div>
              <div class="form-group">
                <label class="form-label">{{ $t('campaign.cost') }}</label>
                <input class="form-input" type="number" v-model.number="form.cost" />
              </div>
            </div>
            <div class="form-group">
              <label class="form-label">{{ $t('campaign.status') }}</label>
              <select class="form-input" v-model="form.status">
                <option value="planning">{{ $t('campaign.statusPlanning') }}</option>
                <option value="ongoing">{{ $t('campaign.statusOngoing') }}</option>
                <option value="finished">{{ $t('campaign.statusFinished') }}</option>
                <option value="cancelled">{{ $t('campaign.statusCancelled') }}</option>
              </select>
            </div>
            <div class="form-group">
              <label class="form-label">{{ $t('campaign.description') }}</label>
              <textarea class="form-input" rows="2" v-model="form.description"></textarea>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showEdit = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="handleSave" :disabled="!form.name || saving">{{ saving ? '...' : $t('common.save') }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 渠道台账 (#21) -->
    <Teleport to="body">
      <div v-if="showLedger" class="modal-overlay" @click.self="showLedger = false">
        <div class="modal" style="width:860px;max-height:88vh;display:flex;flex-direction:column;">
          <div class="modal-header">
            <h3>{{ $t('campaign.ledgerTitle') }}</h3>
            <button class="btn-ghost btn-icon" @click="showLedger = false">✕</button>
          </div>
          <div class="modal-body" style="overflow-y:auto;">
            <div v-if="ledgerLoading" style="text-align:center;padding:24px;color:var(--text-tertiary)">{{ $t('common.loading') }}</div>
            <table v-else class="table" style="font-size:13px;">
              <thead>
                <tr>
                  <th>{{ $t('campaign.ledgerChannel') }}</th><th>{{ $t('campaign.ledgerItem') }}</th><th>{{ $t('campaign.ledgerCampaigns') }}</th><th>{{ $t('campaign.ledgerBudget') }}</th><th>{{ $t('campaign.ledgerCost') }}</th>
                  <th>{{ $t('campaign.ledgerLeads') }}</th><th>{{ $t('campaign.ledgerConverted') }}</th><th>{{ $t('campaign.ledgerRate') }}</th><th>CAC</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="row in ledgerRows" :key="row.key">
                  <td>{{ row.name }}</td>
                  <td style="color:var(--text-tertiary)">{{ row.item }}</td>
                  <td>{{ row.campaignCount }}</td>
                  <td>¥{{ fmt(row.budget) }}</td>
                  <td>¥{{ fmt(row.cost) }}</td>
                  <td>{{ row.leadCount }}</td>
                  <td>{{ row.converted }}</td>
                  <td>{{ row.conversionRate }}%</td>
                  <td>{{ row.converted > 0 ? '¥' + fmt(row.cac) : '—' }}</td>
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
import { ref, reactive, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { api } from '@/stores/app'
import { useToast } from '@/composables/useToast'
import AcquisitionOverview from '@/components/common/AcquisitionOverview.vue'

const { t } = useI18n()
const toast = useToast()
const loading = ref(true)
const campaigns = ref([])
const regsMap = ref({})
const detail = ref(null)
const regs = ref([])
const showEdit = ref(false)
const saving = ref(false)
const form = reactive({})
const regForm = reactive({ company: '', contactName: '', phone: '' })
const showROI = ref(false)
const roi = ref({})
const roiCampaign = ref(null)
const showLedger = ref(false)
const ledgerLoading = ref(false)
const ledgerRows = ref([])

async function openLedger() {
  showLedger.value = true
  ledgerLoading.value = true
  try {
    const res = await api.get('/campaigns/channel-ledger')
    ledgerRows.value = res.data?.data?.channels || []
  } catch (e) {
    toast.error(t('campaign.loadLedgerFailed'))
  } finally {
    ledgerLoading.value = false
  }
}

const typeLabel = (v) => ({ webinar: t('campaign.typeWebinar'), exhibition: t('campaign.typeExhibition'), salon: t('campaign.typeSalon'), content: t('campaign.typeContent'), ad: t('campaign.typeAdShort'), outbound: t('campaign.typeOutbound'), seo_sem: t('campaign.typeSeoSemShort'), social: t('campaign.typeSocial'), edm: t('campaign.typeEdmShort'), partner: t('campaign.typePartner'), referral: t('campaign.typeReferral'), directory: t('campaign.typeDirectory') }[v] || v)
const statusLabel = (s) => ({ planning: t('campaign.statusPlanning'), ongoing: t('campaign.statusOngoing'), finished: t('campaign.statusFinished'), cancelled: t('campaign.statusCancelled') }[s] || s)
const statusBadge = (s) => ({ planning: 'badge-default', ongoing: 'badge-info', finished: 'badge-success', cancelled: 'badge-danger' }[s] || 'badge-default')
const fmt = (v) => Number(v || 0).toLocaleString()

const regStats = (id) => {
  const list = regsMap.value[id] || []
  return {
    total: list.length,
    attended: list.filter((r) => r.attended).length,
    imported: list.filter((r) => r.importedLeadId).length
  }
}

// 汇总所有活动的报名/签到/导入
const globalReg = computed(() => {
  let total = 0, attended = 0, imported = 0
  for (const id of Object.keys(regsMap.value)) {
    const s = regStats(id); total += s.total; attended += s.attended; imported += s.imported
  }
  return { total, attended, imported }
})

const campaignStats = computed(() => {
  const cs = campaigns.value
  const budget = cs.reduce((s, c) => s + (Number(c.budget) || 0), 0)
  const cost = cs.reduce((s, c) => s + (Number(c.cost) || 0), 0)
  const rate = globalReg.value.total ? Math.round(globalReg.value.imported / globalReg.value.total * 100) : 0
  return [
    { label: t('campaign.statTotal'), value: cs.length, hint: t('campaign.statTotalHint', { ongoing: cs.filter(c => c.status === 'ongoing').length, planning: cs.filter(c => c.status === 'planning').length }), tone: 'primary' },
    { label: t('campaign.statBudget'), value: `¥${fmt(budget)}`, hint: t('campaign.statBudgetHint', { cost: fmt(cost), pct: budget ? Math.round(cost / budget * 100) : 0 }), tone: cost > budget ? 'danger' : '' },
    { label: t('campaign.statRegCheckin'), value: `${globalReg.value.total} → ${globalReg.value.attended}`, hint: t('campaign.statAttendanceHint', { n: globalReg.value.total ? Math.round(globalReg.value.attended / globalReg.value.total * 100) : 0 }) },
    { label: t('campaign.importLeads'), value: globalReg.value.imported, hint: t('campaign.statConvertHint', { n: rate }), hintTone: rate >= 30 ? 'up' : '', tone: 'accent' },
  ]
})

const typeDist = computed(() => {
  const m = {}
  for (const c of campaigns.value) m[c.type] = (m[c.type] || 0) + 1
  return Object.entries(m).filter(([, n]) => n > 0)
    .sort((a, b) => b[1] - a[1])
    .map(([type, count]) => ({ type, count, label: typeLabel(type) }))
})

async function load() {
  loading.value = true
  try {
    const res = await api.get('/campaigns')
    campaigns.value = res.data?.data || []
    const entries = await Promise.all(campaigns.value.map(async (cp) => {
      const r = await api.get(`/campaigns/${cp.id}/registrations`)
      return [cp.id, r.data?.data || []]
    }))
    regsMap.value = Object.fromEntries(entries)
  } finally {
    loading.value = false
  }
}

async function openDetail(cp) {
  detail.value = cp
  const r = await api.get(`/campaigns/${cp.id}/registrations`)
  regs.value = r.data?.data || []
}

function openEdit(cp) {
  Object.keys(form).forEach((k) => delete form[k])
  Object.assign(form, cp
    ? { ...cp }
    : { name: '', type: 'webinar', startDate: '', endDate: '', budget: 0, cost: 0, status: 'planning', description: '' })
  showEdit.value = true
}

async function handleSave() {
  saving.value = true
  try {
    if (form.id) {
      await api.put(`/campaigns/${form.id}`, form)
    } else {
      await api.post('/campaigns', form)
    }
    toast.success(t('common.saveSuccess'))
    showEdit.value = false
    await load()
  } catch (e) {
    toast.error(e.response?.data?.message || t('common.saveFailed'))
  } finally {
    saving.value = false
  }
}

async function handleDelete(cp) {
  if (!confirm(t('campaign.confirmDelete', { name: cp.name }))) return
  await api.delete(`/campaigns/${cp.id}`)
  toast.success(t('common.deleted'))
  await load()
}

async function handleAddReg() {
  try {
    await api.post(`/campaigns/${detail.value.id}/registrations`, { ...regForm })
    regForm.company = ''
    regForm.contactName = ''
    regForm.phone = ''
    await openDetail(detail.value)
    await load()
  } catch (e) {
    toast.error(e.response?.data?.message || t('campaign.regFailed'))
  }
}

async function handleCheckin(r) {
  await api.post(`/campaigns/${detail.value.id}/registrations/${r.id}/checkin`)
  toast.success(t('campaign.checkedIn'))
  await openDetail(detail.value)
  await load()
}

async function handleDeleteReg(r) {
  await api.delete(`/campaigns/${detail.value.id}/registrations/${r.id}`)
  await openDetail(detail.value)
  await load()
}

async function handleImport(cp) {
  try {
    const res = await api.post(`/campaigns/${cp.id}/import-leads`)
    const d = res.data?.data || {}
    toast.success(t('campaign.importResult', { imported: d.imported || 0, skipped: d.skipped || 0 }))
    if (detail.value) await openDetail(detail.value)
    await load()
  } catch (e) {
    toast.error(e.response?.data?.message || t('campaign.importFailed'))
  }
}

async function openROI(cp) {
  try {
    const res = await api.get(`/campaigns/${cp.id}/roi`)
    roi.value = res.data?.data || {}
    roiCampaign.value = cp
    showROI.value = true
  } catch (e) {
    toast.error(e.response?.data?.message || t('campaign.roiLoadFailed'))
  }
}

onMounted(load)
</script>

<style scoped>
.cp-types { grid-column: 1 / -1; display: flex; align-items: center; flex-wrap: wrap; gap: 8px; padding-top: 4px; }
.cp-types-label { font-size: 12px; color: var(--text-tertiary); margin-right: 2px; }
.cp-type-chip { font-size: 12px; color: var(--text-secondary); background: var(--surface-2, #f6f5f2); border: 1px solid var(--border); border-radius: 999px; padding: 3px 10px; }
.cp-type-chip b { color: var(--primary); margin-left: 4px; font-variant-numeric: tabular-nums; }
.roi-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 10px; }
.roi-item { background: var(--bg-secondary); border-radius: 8px; padding: 10px 12px; }
.roi-item.roi-highlight { background: var(--bg-primary); border: 1px solid var(--border-color); }
.roi-label { font-size: 12px; color: var(--text-tertiary); margin-bottom: 4px; }
.roi-value { font-size: 16px; font-weight: 700; }
</style>
