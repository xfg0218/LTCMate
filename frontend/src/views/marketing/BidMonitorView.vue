<template>
  <div class="page-view">
    <AcquisitionOverview
      icon="⌖"
      :title="$t('bidMonitor.title')"
      :desc="$t('bidMonitor.subtitle')"
      :stats="bidMonitorStats"
    >
      <template #actions>
        <button class="btn btn-primary" v-perm="'lead:edit'" @click="openCreate">{{ $t('bidMonitor.add') }}</button>
      </template>
    </AcquisitionOverview>

    <div v-if="loading" style="text-align:center;padding:40px;color:var(--text-tertiary)">{{ $t('common.loading') }}</div>

    <template v-else>
      <div class="aq-toolbar">
        <div class="aq-seg">
          <div class="aq-seg-item" :class="{ active: tab === 'results' }" @click="tab = 'results'">{{ $t('bidMonitor.tabResults') }}</div>
          <div class="aq-seg-item" :class="{ active: tab === 'sources' }" @click="tab = 'sources'">{{ $t('bidMonitor.tabSources') }}</div>
        </div>
        <template v-if="tab === 'results'">
          <div class="aq-toolbar-spacer" />
          <div class="aq-chip" :class="{ active: statusFilter === '' }" @click="statusFilter = ''">{{ $t('common.all') }}</div>
          <div class="aq-chip" :class="{ active: statusFilter === 'new' }" @click="statusFilter = 'new'">{{ $t('bidMonitor.statusNew') }}</div>
          <div class="aq-chip" :class="{ active: statusFilter === 'qualified' }" @click="statusFilter = 'qualified'">{{ $t('bidMonitor.statusQualified') }}</div>
          <div class="aq-chip" :class="{ active: statusFilter === 'converted' }" @click="statusFilter = 'converted'">{{ $t('bidMonitor.statusConverted') }}</div>
          <div class="aq-chip" :class="{ active: statusFilter === 'ignored' }" @click="statusFilter = 'ignored'">{{ $t('bidMonitor.statusIgnored') }}</div>
        </template>
      </div>

      <!-- 监控结果 -->
      <template v-if="tab === 'results'">
        <div class="aq-count">{{ $t('bidMonitor.totalResults', { n: results.length }) }}</div>
        <EmptyState v-if="results.length === 0" icon="⌖" :title="$t('bidMonitor.emptyResultsTitle')"
          :description="$t('bidMonitor.emptyResultsDesc')" />
        <div v-else class="aq-grid">
          <div v-for="m in results" :key="m.id" class="aq-card" :data-tone="cardTone(m.status)">
            <div class="aq-card-head">
              <div class="aq-card-title">{{ m.projectName }}</div>
              <div class="aq-card-badges">
                <span class="badge" :class="resultBadge(m.status)">{{ resultLabel(m.status) }}</span>
              </div>
            </div>
            <div v-if="m.remark" class="aq-card-sub">{{ m.remark }}</div>
            <div class="aq-card-meta">
              <div class="aq-meta"><div class="aq-meta-label">{{ $t('bidMonitor.buyer') }}</div><div class="aq-meta-value">{{ m.buyer || '—' }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">{{ $t('bidMonitor.budgetWan') }}</div><div class="aq-meta-value">{{ m.budget || '—' }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">{{ $t('bidMonitor.region') }}</div><div class="aq-meta-value">{{ m.region || '—' }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">{{ $t('bidMonitor.deadline') }}</div><div class="aq-meta-value">{{ m.deadline || '—' }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">{{ $t('bidMonitor.source') }}</div><div class="aq-meta-value">{{ sourceName(m.sourceId) }}</div></div>
            </div>
            <div class="aq-card-foot">
              <div class="aq-card-info">{{ m.publishDate || '' }}</div>
              <div class="aq-card-actions">
                <template v-if="m.status === 'new'">
                  <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="setStatus(m, 'qualified')">{{ $t('bidMonitor.qualify') }}</button>
                  <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="setStatus(m, 'ignored')">{{ $t('bidMonitor.ignore') }}</button>
                </template>
                <template v-if="m.status !== 'converted' && m.status !== 'ignored'">
                  <button class="btn-ghost btn-sm btn-action" v-perm="'lead:edit'" @click="convert(m, 'lead')">{{ $t('bidMonitor.toLead') }}</button>
                  <button class="btn-ghost btn-sm btn-action" v-perm="'lead:edit'" @click="convert(m, 'opportunity')">{{ $t('bidMonitor.toOpportunity') }}</button>
                  <button class="btn-ghost btn-sm btn-action" v-perm="'bidding:edit'" @click="convert(m, 'bid_project')">{{ $t('bidMonitor.toBid') }}</button>
                </template>
                <span v-if="m.status === 'converted'" class="badge badge-success">{{ $t('bidMonitor.convertedTo', { type: convertedTypeName(m.convertedType) }) }}</span>
                <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="deleteResult(m)">✕</button>
              </div>
            </div>
          </div>
        </div>
      </template>

      <!-- 监控源 -->
      <template v-else>
        <div class="aq-count">{{ $t('bidMonitor.totalSources', { n: sources.length }) }}</div>
        <EmptyState v-if="sources.length === 0" icon="◉" :title="$t('bidMonitor.emptySourcesTitle')"
          :description="$t('bidMonitor.emptySourcesDesc')" />
        <div v-else class="aq-grid">
          <div v-for="s in sources" :key="s.id" class="aq-card" :data-tone="s.status === 'active' ? 'primary' : 'neutral'">
            <div class="aq-card-head">
              <div class="aq-card-title">{{ s.name }}</div>
              <div class="aq-card-badges">
                <span class="badge" :class="s.status === 'active' ? 'badge-success' : 'badge-default'">{{ s.status === 'active' ? $t('bidMonitor.statusActive') : $t('bidMonitor.statusPaused') }}</span>
              </div>
            </div>
            <div v-if="s.remark" class="aq-card-sub">{{ s.remark }}</div>
            <div class="aq-card-meta">
              <div class="aq-meta">
                <div class="aq-meta-label">{{ $t('bidMonitor.url') }}</div>
                <div class="aq-meta-value"><a v-if="s.url" :href="s.url" target="_blank">{{ s.url }}</a><span v-else>—</span></div>
              </div>
              <div class="aq-meta"><div class="aq-meta-label">{{ $t('bidMonitor.region') }}</div><div class="aq-meta-value">{{ s.region || '—' }}</div></div>
            </div>
            <div v-if="s.keywords" class="aq-card-tags">
              <span v-for="k in s.keywords.split(/[,，]/).filter(x => x.trim())" :key="k" class="aq-tag">{{ k.trim() }}</span>
            </div>
            <div class="aq-card-foot">
              <div class="aq-card-info"></div>
              <div class="aq-card-actions">
                <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="openCreateSource(s)">{{ $t('common.edit') }}</button>
                <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="deleteSource(s)">✕</button>
              </div>
            </div>
          </div>
        </div>
      </template>
    </template>

    <!-- 监控源弹窗 -->
    <Teleport to="body">
      <div v-if="showSourceModal" class="modal-overlay" @click.self="showSourceModal = false">
        <div class="modal" style="width:520px;">
          <div class="modal-header"><h3>{{ editingSource ? $t('bidMonitor.editSourceTitle') : $t('bidMonitor.addSourceTitle') }}</h3><button class="btn-ghost btn-icon" @click="showSourceModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-group"><label class="form-label">{{ $t('bidMonitor.sourceName') }}</label><input class="form-input" v-model="sourceForm.name" :placeholder="$t('bidMonitor.sourceNamePlaceholder')" /></div>
            <div class="form-group"><label class="form-label">{{ $t('bidMonitor.url') }}</label><input class="form-input" v-model="sourceForm.url" /></div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('bidMonitor.region') }}</label><input class="form-input" v-model="sourceForm.region" /></div>
              <div class="form-group">
                <label class="form-label">{{ $t('common.status') }}</label>
                <select class="form-input" v-model="sourceForm.status"><option value="active">{{ $t('bidMonitor.statusActive') }}</option><option value="paused">{{ $t('bidMonitor.statusPaused') }}</option></select>
              </div>
            </div>
            <div class="form-group"><label class="form-label">{{ $t('bidMonitor.keywords') }}</label><input class="form-input" v-model="sourceForm.keywords" :placeholder="$t('bidMonitor.keywordsPlaceholder')" /></div>
            <div class="form-group"><label class="form-label">{{ $t('bidMonitor.remark') }}</label><input class="form-input" v-model="sourceForm.remark" /></div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showSourceModal = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="saveSource" :disabled="!sourceForm.name || saving">{{ saving ? '...' : $t('common.save') }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 监控结果弹窗 -->
    <Teleport to="body">
      <div v-if="showResultModal" class="modal-overlay" @click.self="showResultModal = false">
        <div class="modal" style="width:560px;">
          <div class="modal-header"><h3>{{ $t('bidMonitor.resultTitle') }}</h3><button class="btn-ghost btn-icon" @click="showResultModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-group"><label class="form-label">{{ $t('bidMonitor.projectName') }}</label><input class="form-input" v-model="resultForm.projectName" /></div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">{{ $t('bidMonitor.source') }}</label>
                <select class="form-input" v-model="resultForm.sourceId"><option value="">{{ $t('bidMonitor.unspecified') }}</option><option v-for="s in sources" :key="s.id" :value="s.id">{{ s.name }}</option></select>
              </div>
              <div class="form-group"><label class="form-label">{{ $t('bidMonitor.buyer') }}</label><input class="form-input" v-model="resultForm.buyer" /></div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('bidMonitor.budgetWanFull') }}</label><input class="form-input" type="number" v-model.number="resultForm.budget" /></div>
              <div class="form-group"><label class="form-label">{{ $t('bidMonitor.region') }}</label><input class="form-input" v-model="resultForm.region" /></div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('bidMonitor.publishDate') }}</label><input class="form-input" type="date" v-model="resultForm.publishDate" /></div>
              <div class="form-group"><label class="form-label">{{ $t('bidMonitor.deadline') }}</label><input class="form-input" type="date" v-model="resultForm.deadline" /></div>
            </div>
            <div class="form-group"><label class="form-label">{{ $t('bidMonitor.remark') }}</label><input class="form-input" v-model="resultForm.remark" /></div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showResultModal = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="saveResult" :disabled="!resultForm.projectName || saving">{{ saving ? '...' : $t('common.save') }}</button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup>
import AcquisitionOverview from '@/components/common/AcquisitionOverview.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import { ref, computed, onMounted, reactive, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { api } from '@/stores/app'
import { useToast } from '@/composables/useToast'

const { t } = useI18n()
const toast = useToast()
const tab = ref('results')
const loading = ref(true)
const saving = ref(false)
const sources = ref([])
const results = ref([])

// 招标监控总览 KPI
const bidMonitorStats = computed(() => {
  const rs = results.value
  const pending = rs.filter(m => m.status === 'new').length
  const converted = rs.filter(m => m.status === 'converted').length
  const activeSrc = sources.value.filter(s => s.status === 'active').length
  return [
    { label: t('bidMonitor.tabSources'), value: sources.value.length, hint: t('bidMonitor.activeCountHint', { n: activeSrc }), tone: 'primary' },
    { label: t('bidMonitor.statCaptured'), value: rs.length },
    { label: t('bidMonitor.statPending'), value: pending, hint: t('bidMonitor.pendingHint'), tone: pending > 0 ? 'accent' : '' },
    { label: t('bidMonitor.statusConverted'), value: converted, hint: converted ? t('bidMonitor.convertedHint') : t('bidMonitor.noConversion'), tone: converted > 0 ? '' : '' },
  ]
})
const statusFilter = ref('')

const showSourceModal = ref(false)
const editingSource = ref(null)
const sourceForm = reactive({ name: '', url: '', region: '', keywords: '', status: 'active', remark: '' })
const showResultModal = ref(false)
const resultForm = reactive({ projectName: '', sourceId: '', buyer: '', budget: 0, region: '', publishDate: '', deadline: '', remark: '' })

const resultLabel = (s) => ({ new: t('bidMonitor.statusNew'), qualified: t('bidMonitor.statusQualified'), converted: t('bidMonitor.statusConverted'), ignored: t('bidMonitor.statusIgnored') }[s] || s)
const resultBadge = (s) => ({ new: 'badge-info', qualified: 'badge-warning', converted: 'badge-success', ignored: 'badge-default' }[s] || 'badge-default')
const cardTone = (s) => ({ new: 'info', qualified: 'warning', converted: 'success', ignored: 'neutral' }[s] || '')
const sourceName = (id) => sources.value.find(s => s.id === id)?.name || '—'
const convertedTypeName = (type) => ({ opportunity: t('bidMonitor.typeOpportunity'), bid_project: t('bidMonitor.typeBidProject') }[type] || t('bidMonitor.typeLead'))

async function load() {
  loading.value = true
  try {
    const [s, r] = await Promise.all([
      api.get('/bid-sources'),
      api.get('/bid-monitor-results', { params: statusFilter.value ? { status: statusFilter.value } : {} }),
    ])
    sources.value = s.data?.data || []
    results.value = r.data?.data || []
  } catch (e) { toast.error(t('common.loadFailed')) } finally { loading.value = false }
}
onMounted(load)
watch(statusFilter, load)

function openCreate() {
  if (tab.value === 'sources') openCreateSource(null)
  else openCreateResult()
}

function openCreateSource(s) {
  editingSource.value = s || null
  Object.assign(sourceForm, s
    ? { name: s.name, url: s.url, region: s.region, keywords: s.keywords, status: s.status, remark: s.remark }
    : { name: '', url: '', region: '', keywords: '', status: 'active', remark: '' })
  showSourceModal.value = true
}
async function saveSource() {
  saving.value = true
  try {
    if (editingSource.value) await api.put(`/bid-sources/${editingSource.value.id}`, { ...sourceForm })
    else await api.post('/bid-sources', { ...sourceForm })
    toast.success(t('bidMonitor.sourceSaved'))
    showSourceModal.value = false
    await load()
  } catch (e) { toast.error(e.response?.data?.message || t('common.saveFailed')) } finally { saving.value = false }
}
async function deleteSource(s) {
  if (!confirm(t('bidMonitor.confirmDeleteSource', { name: s.name }))) return
  try { await api.delete(`/bid-sources/${s.id}`); toast.success(t('common.deleted')); await load() }
  catch (e) { toast.error(t('common.deleteFailed')) }
}

function openCreateResult() {
  Object.assign(resultForm, { projectName: '', sourceId: '', buyer: '', budget: 0, region: '', publishDate: '', deadline: '', remark: '' })
  showResultModal.value = true
}
async function saveResult() {
  saving.value = true
  try {
    await api.post('/bid-monitor-results', { ...resultForm })
    toast.success(t('bidMonitor.resultSaved'))
    showResultModal.value = false
    await load()
  } catch (e) { toast.error(e.response?.data?.message || t('common.saveFailed')) } finally { saving.value = false }
}
async function setStatus(m, status) {
  try { await api.put(`/bid-monitor-results/${m.id}`, { status }); toast.success(t('bidMonitor.statusUpdated')); await load() }
  catch (e) { toast.error(t('bidMonitor.operationFailed')) }
}
async function convert(m, type) {
  const label = convertedTypeName(type)
  if (!confirm(t('bidMonitor.confirmConvert', { name: m.projectName, type: label }))) return
  try {
    await api.post(`/bid-monitor-results/${m.id}/convert`, { type })
    toast.success(t('bidMonitor.convertedMsg', { type: label }))
    await load()
  } catch (e) { toast.error(e.response?.data?.message || t('bidMonitor.convertFailed')) }
}
async function deleteResult(m) {
  if (!confirm(t('bidMonitor.confirmDeleteResult', { name: m.projectName }))) return
  try { await api.delete(`/bid-monitor-results/${m.id}`); toast.success(t('common.deleted')); await load() }
  catch (e) { toast.error(t('common.deleteFailed')) }
}
</script>
