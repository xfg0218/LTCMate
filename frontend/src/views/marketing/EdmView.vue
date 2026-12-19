<template>
  <div class="page-view">
    <AcquisitionOverview
      icon="✉"
      :title="$t('edm.title')"
      :desc="$t('edm.subtitle')"
      :stats="edmStats"
    >
      <template #actions>
        <button class="btn btn-primary" v-perm="'lead:edit'" @click="openCreateCampaign">{{ $t('edm.newCampaign') }}</button>
      </template>
    </AcquisitionOverview>

    <div v-if="loading" style="text-align:center;padding:40px;color:var(--text-tertiary)">{{ $t('common.loading') }}</div>

    <template v-else>
      <div class="aq-toolbar">
        <div class="aq-seg">
          <div class="aq-seg-item" :class="{ active: tab === 'campaigns' }" @click="tab = 'campaigns'">{{ $t('edm.tabCampaigns') }}</div>
          <div class="aq-seg-item" :class="{ active: tab === 'templates' }" @click="tab = 'templates'">{{ $t('edm.tabTemplates') }}</div>
          <div class="aq-seg-item" :class="{ active: tab === 'unsubscribes' }" @click="tab = 'unsubscribes'">{{ $t('edm.tabUnsubscribes') }}</div>
        </div>
        <div class="aq-toolbar-spacer" />
        <button v-if="tab === 'templates'" class="btn btn-primary btn-sm" v-perm="'lead:edit'" @click="openCreateTemplate">{{ $t('edm.newTemplate') }}</button>
        <button v-if="tab === 'unsubscribes'" class="btn btn-outline btn-sm" v-perm="'lead:edit'" @click="showUnsubModal = true">{{ $t('edm.registerUnsubscribe') }}</button>
      </div>

      <!-- 群发活动 -->
      <template v-if="tab === 'campaigns'">
        <div class="aq-count">{{ $t('edm.totalCampaigns', { n: campaigns.length }) }}</div>
        <EmptyState v-if="campaigns.length === 0" icon="✉" :title="$t('edm.emptyCampaignsTitle')"
          :description="$t('edm.emptyCampaignsDesc')" />
        <div v-else class="aq-grid">
          <div v-for="cp in campaigns" :key="cp.id" class="aq-card" :data-tone="cardTone(cp.status)">
            <div class="aq-card-head">
              <div class="aq-card-title">{{ cp.name }}</div>
              <div class="aq-card-badges">
                <span class="badge" :class="cp.status === 'sent' ? 'badge-success' : 'badge-default'">{{ cp.status === 'sent' ? $t('edm.statusSent') : $t('edm.statusDraft') }}</span>
              </div>
            </div>
            <div v-if="cp.subject" class="aq-card-sub">{{ cp.subject }}</div>
            <div class="aq-card-meta">
              <div class="aq-meta"><div class="aq-meta-label">{{ $t('edm.target') }}</div><div class="aq-meta-value">{{ cp.targetScope === 'customers' ? $t('edm.targetCustomers') : $t('edm.targetAll') }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">{{ $t('edm.delivered') }}</div><div class="aq-meta-value">{{ cp.deliveredCount }}/{{ cp.totalCount }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">{{ $t('edm.unsubscribe') }}</div><div class="aq-meta-value" :class="cp.unsubscribeCount > 0 ? 'negative' : ''">{{ cp.unsubscribeCount }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">{{ $t('edm.sentAt') }}</div><div class="aq-meta-value">{{ cp.sentAt || '—' }}</div></div>
            </div>
            <div class="aq-card-bar">
              <div class="aq-bar"><div class="aq-bar-fill" :style="{ width: openRate(cp) + '%' }"></div></div>
              <span class="aq-bar-num">{{ $t('edm.openCountRate', { count: cp.openCount, rate: openRate(cp) }) }}</span>
            </div>
            <div class="aq-card-foot">
              <div class="aq-card-info"></div>
              <div class="aq-card-actions">
                <button v-if="cp.status === 'draft'" class="btn-ghost btn-sm btn-action" v-perm="'lead:edit'" @click="sendCampaign(cp)">{{ $t('edm.send') }}</button>
                <button v-else class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="simulateOpens(cp)">{{ $t('edm.simulateOpens') }}</button>
                <button class="btn-ghost btn-sm" @click="viewDeliveries(cp)">{{ $t('edm.details') }}</button>
                <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="deleteCampaign(cp)">✕</button>
              </div>
            </div>
          </div>
        </div>
      </template>

      <!-- 模板 -->
      <template v-else-if="tab === 'templates'">
        <div class="aq-count">{{ $t('edm.totalTemplates', { n: templates.length }) }}</div>
        <EmptyState v-if="templates.length === 0" icon="▤" :title="$t('edm.emptyTemplatesTitle')"
          :description="$t('edm.emptyTemplatesDesc')" />
        <div v-else class="aq-grid">
          <div v-for="tp in templates" :key="tp.id" class="aq-card" data-tone="neutral">
            <div class="aq-card-head">
              <div class="aq-card-title">{{ tp.name }}</div>
              <div class="aq-card-badges">
                <span class="badge badge-neutral">{{ templateCategoryLabel(tp.category) || $t('edm.uncategorized') }}</span>
              </div>
            </div>
            <div v-if="tp.content" class="aq-card-sub">{{ tp.content }}</div>
            <div class="aq-card-meta">
              <div class="aq-meta"><div class="aq-meta-label">{{ $t('edm.subject') }}</div><div class="aq-meta-value">{{ tp.subject || '—' }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">{{ $t('edm.creator') }}</div><div class="aq-meta-value">{{ tp.createdBy || '—' }}</div></div>
            </div>
            <div class="aq-card-foot">
              <div class="aq-card-info"></div>
              <div class="aq-card-actions">
                <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="openCreateTemplate(tp)">{{ $t('common.edit') }}</button>
                <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="deleteTemplate(tp)">✕</button>
              </div>
            </div>
          </div>
        </div>
      </template>

      <!-- 退订台账 -->
      <template v-else>
        <div class="aq-count">{{ $t('edm.totalUnsubscribes', { n: unsubscribes.length }) }}</div>
        <EmptyState v-if="unsubscribes.length === 0" icon="✉" :title="$t('edm.emptyUnsubTitle')"
          :description="$t('edm.emptyUnsubDesc')" />
        <div v-else class="aq-grid">
          <div v-for="u in unsubscribes" :key="u.id" class="aq-card" data-tone="danger">
            <div class="aq-card-head">
              <div class="aq-card-title">{{ u.email }}</div>
              <div class="aq-card-badges">
                <span class="badge badge-neutral">{{ u.channel }}</span>
              </div>
            </div>
            <div class="aq-card-meta">
              <div class="aq-meta"><div class="aq-meta-label">{{ $t('edm.name') }}</div><div class="aq-meta-value">{{ u.name || '—' }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">{{ $t('edm.time') }}</div><div class="aq-meta-value">{{ u.createdAt }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">{{ $t('edm.reason') }}</div><div class="aq-meta-value">{{ u.reason || '—' }}</div></div>
            </div>
            <div class="aq-card-foot">
              <div class="aq-card-info"></div>
              <div class="aq-card-actions">
                <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="deleteUnsubscribe(u)">{{ $t('edm.restoreSubscription') }}</button>
              </div>
            </div>
          </div>
        </div>
      </template>
    </template>

    <!-- 群发弹窗 -->
    <Teleport to="body">
      <div v-if="showCampaignModal" class="modal-overlay" @click.self="showCampaignModal = false">
        <div class="modal" style="width:600px;">
          <div class="modal-header"><h3>{{ $t('edm.newCampaignTitle') }}</h3><button class="btn-ghost btn-icon" @click="showCampaignModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-group"><label class="form-label">{{ $t('edm.campaignName') }}</label><input class="form-input" v-model="campaignForm.name" /></div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">{{ $t('edm.refTemplate') }}</label>
                <select class="form-input" v-model="campaignForm.templateId" @change="applyTemplate">
                  <option value="">{{ $t('edm.noTemplate') }}</option>
                  <option v-for="tp in templates" :key="tp.id" :value="tp.id">{{ tp.name }}</option>
                </select>
              </div>
              <div class="form-group">
                <label class="form-label">{{ $t('edm.sendTarget') }}</label>
                <select class="form-input" v-model="campaignForm.targetScope"><option value="all">{{ $t('edm.targetAllEmail') }}</option><option value="customers">{{ $t('edm.targetCustomers') }}</option></select>
              </div>
            </div>
            <div class="form-group"><label class="form-label">{{ $t('edm.emailSubject') }}</label><input class="form-input" v-model="campaignForm.subject" /></div>
            <div class="form-group"><label class="form-label">{{ $t('edm.emailContent') }}</label><textarea class="form-input" rows="6" v-model="campaignForm.content"></textarea></div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showCampaignModal = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="saveCampaign" :disabled="!campaignForm.name || saving">{{ saving ? '...' : $t('edm.saveDraft') }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 模板弹窗 -->
    <Teleport to="body">
      <div v-if="showTemplateModal" class="modal-overlay" @click.self="showTemplateModal = false">
        <div class="modal" style="width:600px;">
          <div class="modal-header"><h3>{{ editingTemplate ? $t('edm.editTemplateTitle') : $t('edm.newTemplateTitle') }}</h3><button class="btn-ghost btn-icon" @click="showTemplateModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('edm.templateName') }}</label><input class="form-input" v-model="templateForm.name" /></div>
              <div class="form-group">
                <label class="form-label">{{ $t('edm.category') }}</label>
                <select class="form-input" v-model="templateForm.category"><option value="培育">{{ $t('edm.catNurture') }}</option><option value="活动邀约">{{ $t('edm.catEvent') }}</option><option value="资讯">{{ $t('edm.catNews') }}</option><option value="促销">{{ $t('edm.catPromo') }}</option></select>
              </div>
            </div>
            <div class="form-group"><label class="form-label">{{ $t('edm.emailSubject') }}</label><input class="form-input" v-model="templateForm.subject" /></div>
            <div class="form-group"><label class="form-label">{{ $t('edm.emailContent') }}</label><textarea class="form-input" rows="6" v-model="templateForm.content"></textarea></div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showTemplateModal = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="saveTemplate" :disabled="!templateForm.name || saving">{{ saving ? '...' : $t('common.save') }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 退订登记弹窗 -->
    <Teleport to="body">
      <div v-if="showUnsubModal" class="modal-overlay" @click.self="showUnsubModal = false">
        <div class="modal" style="width:440px;">
          <div class="modal-header"><h3>{{ $t('edm.registerUnsubTitle') }}</h3><button class="btn-ghost btn-icon" @click="showUnsubModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-group"><label class="form-label">{{ $t('edm.email') }}</label><input class="form-input" v-model="unsubForm.email" /></div>
            <div class="form-group"><label class="form-label">{{ $t('edm.name') }}</label><input class="form-input" v-model="unsubForm.name" /></div>
            <div class="form-group"><label class="form-label">{{ $t('edm.reason') }}</label><input class="form-input" v-model="unsubForm.reason" /></div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showUnsubModal = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="saveUnsubscribe" :disabled="!unsubForm.email || saving">{{ saving ? '...' : $t('common.save') }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 送达明细弹窗 -->
    <Teleport to="body">
      <div v-if="showDeliveries" class="modal-overlay" @click.self="showDeliveries = false">
        <div class="modal" style="width:680px;">
          <div class="modal-header"><h3>{{ deliveryCampaign?.name }} — {{ $t('edm.deliveryDetails') }}</h3><button class="btn-ghost btn-icon" @click="showDeliveries = false">✕</button></div>
          <div class="modal-body" style="max-height:60vh;overflow:auto;">
            <table class="table">
              <thead><tr><th>{{ $t('edm.recipient') }}</th><th>{{ $t('common.status') }}</th><th>{{ $t('edm.sentAt') }}</th><th>{{ $t('edm.error') }}</th></tr></thead>
              <tbody>
                <tr v-if="deliveries.length === 0"><td colspan="4" style="text-align:center;padding:24px;color:var(--text-tertiary)">{{ $t('edm.noDeliveries') }}</td></tr>
                <tr v-for="d in deliveries" :key="d.id">
                  <td>{{ d.toAddr }}</td>
                  <td><span class="badge" :class="d.status === 'delivered' || d.status === 'sent' ? 'badge-success' : 'badge-danger'">{{ deliveryStatusLabel(d.status) }}</span></td>
                  <td>{{ d.sentAt || d.createdAt }}</td>
                  <td>{{ d.error || '—' }}</td>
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
import AcquisitionOverview from '@/components/common/AcquisitionOverview.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import { ref, computed, onMounted, reactive } from 'vue'
import { useI18n } from 'vue-i18n'
import { api } from '@/stores/app'
import { useToast } from '@/composables/useToast'

const { t } = useI18n()
const toast = useToast()
const tab = ref('campaigns')
const loading = ref(true)
const saving = ref(false)
const campaigns = ref([])

// EDM 总览 KPI:从群发活动数据计算
const edmStats = computed(() => {
  const cps = campaigns.value
  const delivered = cps.reduce((s, c) => s + (Number(c.deliveredCount) || 0), 0)
  const opened = cps.reduce((s, c) => s + (Number(c.openCount) || 0), 0)
  const total = cps.reduce((s, c) => s + (Number(c.totalCount) || 0), 0)
  const unsub = cps.reduce((s, c) => s + (Number(c.unsubscribeCount) || 0), 0)
  const openRate = delivered ? Math.round(opened / delivered * 100) : 0
  return [
    { label: t('edm.tabCampaigns'), value: cps.length, hint: t('edm.draftCountHint', { n: cps.filter(c => c.status === 'draft').length }), tone: 'primary' },
    { label: t('edm.statDelivered'), value: delivered, hint: t('edm.targetCountHint', { n: total }) },
    { label: t('edm.statOpenRate'), value: openRate, unit: '%', hint: openRate >= 15 ? t('edm.openRateAboveAvg') : t('edm.openRateBelowAvg'), hintTone: openRate >= 15 ? 'up' : 'down', tone: 'accent' },
    { label: t('edm.statUnsub'), value: unsub, hint: unsub > 0 ? t('edm.unsubHintBad') : t('edm.unsubHintGood'), tone: unsub > 0 ? 'danger' : '' },
  ]
})
const templates = ref([])
const unsubscribes = ref([])
const deliveries = ref([])
const deliveryCampaign = ref(null)
const showDeliveries = ref(false)

const openRate = (cp) => (cp.deliveredCount > 0 ? Math.round(cp.openCount / cp.deliveredCount * 100) : 0)
const cardTone = (s) => ({ sent: 'success', draft: 'neutral' }[s] || '')
const deliveryStatusLabel = (status) => ({
  pending: t('edm.statusPending'),
  sent: t('edm.statusSent'),
  delivered: t('edm.statusDelivered'),
  opened: t('edm.statusOpened'),
  failed: t('edm.statusFailed'),
}[status] || status)

function templateCategoryLabel(value) {
  const labels = {
    培育: t('edm.catNurture'),
    活动邀约: t('edm.catEvent'),
    资讯: t('edm.catNews'),
    促销: t('edm.catPromo'),
  }
  return Object.hasOwn(labels, value) ? labels[value] : value
}

const showCampaignModal = ref(false)
const campaignForm = reactive({ name: '', templateId: '', targetScope: 'all', subject: '', content: '' })
const showTemplateModal = ref(false)
const editingTemplate = ref(null)
const templateForm = reactive({ name: '', category: '培育', subject: '', content: '' })
const showUnsubModal = ref(false)
const unsubForm = reactive({ email: '', name: '', reason: '' })

async function load() {
  loading.value = true
  try {
    const [cp, tp, un] = await Promise.all([
      api.get('/edm-campaigns'), api.get('/email-templates'), api.get('/unsubscribes'),
    ])
    campaigns.value = cp.data?.data || []
    templates.value = tp.data?.data || []
    unsubscribes.value = un.data?.data || []
  } catch (e) { toast.error(t('common.loadFailed')) } finally { loading.value = false }
}
onMounted(load)

function openCreateCampaign() {
  Object.assign(campaignForm, { name: '', templateId: '', targetScope: 'all', subject: '', content: '' })
  showCampaignModal.value = true
}
function applyTemplate() {
  const tpl = templates.value.find(x => x.id === campaignForm.templateId)
  if (tpl) { campaignForm.subject = tpl.subject; campaignForm.content = tpl.content }
}
async function saveCampaign() {
  saving.value = true
  try {
    await api.post('/edm-campaigns', { ...campaignForm })
    toast.success(t('edm.draftSaved'))
    showCampaignModal.value = false
    await load()
  } catch (e) { toast.error(e.response?.data?.message || t('common.saveFailed')) } finally { saving.value = false }
}
async function sendCampaign(cp) {
  if (!confirm(t('edm.confirmSend', { name: cp.name }))) return
  try {
    const res = await api.post(`/edm-campaigns/${cp.id}/send`)
    const r = res.data?.data || {}
    toast.success(t('edm.sendResult', { total: r.total, delivered: r.delivered }) + (r.failed ? t('edm.sendFailedPart', { n: r.failed }) : ''))
    await load()
  } catch (e) { toast.error(e.response?.data?.message || t('edm.sendFailed')) }
}
async function simulateOpens(cp) {
  try {
    const res = await api.post(`/edm-campaigns/${cp.id}/simulate-opens`, { count: 3 })
    const r = res.data?.data || {}
    toast.success(t('edm.simulatedOpens', { n: r.opened, total: r.totalOpens }))
    await load()
  } catch (e) { toast.error(e.response?.data?.message || t('edm.operationFailed')) }
}
async function viewDeliveries(cp) {
  deliveryCampaign.value = cp
  showDeliveries.value = true
  try {
    const res = await api.get(`/edm-campaigns/${cp.id}/deliveries`)
    deliveries.value = res.data?.data || []
  } catch (e) { toast.error(t('edm.loadDetailsFailed')) }
}
async function deleteCampaign(cp) {
  if (!confirm(t('edm.confirmDeleteCampaign', { name: cp.name }))) return
  try { await api.delete(`/edm-campaigns/${cp.id}`); toast.success(t('common.deleted')); await load() }
  catch (e) { toast.error(t('common.deleteFailed')) }
}

function openCreateTemplate(tpl) {
  editingTemplate.value = tpl || null
  Object.assign(templateForm, tpl ? { name: tpl.name, category: tpl.category || '培育', subject: tpl.subject, content: tpl.content } : { name: '', category: '培育', subject: '', content: '' })
  showTemplateModal.value = true
}
async function saveTemplate() {
  saving.value = true
  try {
    if (editingTemplate.value) await api.put(`/email-templates/${editingTemplate.value.id}`, { ...templateForm })
    else await api.post('/email-templates', { ...templateForm })
    toast.success(t('edm.templateSaved'))
    showTemplateModal.value = false
    await load()
  } catch (e) { toast.error(e.response?.data?.message || t('common.saveFailed')) } finally { saving.value = false }
}
async function deleteTemplate(tpl) {
  if (!confirm(t('edm.confirmDeleteTemplate', { name: tpl.name }))) return
  try { await api.delete(`/email-templates/${tpl.id}`); toast.success(t('common.deleted')); await load() }
  catch (e) { toast.error(t('common.deleteFailed')) }
}

async function saveUnsubscribe() {
  saving.value = true
  try {
    await api.post('/unsubscribes', { ...unsubForm })
    toast.success(t('edm.unsubRegistered'))
    showUnsubModal.value = false
    Object.assign(unsubForm, { email: '', name: '', reason: '' })
    await load()
  } catch (e) { toast.error(e.response?.data?.message || t('common.saveFailed')) } finally { saving.value = false }
}
async function deleteUnsubscribe(u) {
  try { await api.delete(`/unsubscribes/${u.id}`); toast.success(t('edm.subscriptionRestored')); await load() }
  catch (e) { toast.error(t('edm.operationFailed')) }
}
</script>
