<template>
  <div class="page-view">
    <AcquisitionOverview
      icon="✎"
      :title="$t('contentMarketing.title')"
      :desc="$t('contentMarketing.subtitle')"
      :stats="contentStats"
    >
      <template #actions>
        <button class="btn btn-primary" v-perm="'lead:edit'" @click="openCreateAsset">{{ $t('contentMarketing.newAsset') }}</button>
      </template>
    </AcquisitionOverview>


    <div class="aq-toolbar">
      <div class="aq-chip" :class="{ active: typeFilter === '' }" @click="typeFilter = ''">{{ $t('common.all') }}</div>
      <div class="aq-chip" :class="{ active: typeFilter === 'whitepaper' }" @click="typeFilter = 'whitepaper'">{{ $t('contentMarketing.typeWhitepaper') }}</div>
      <div class="aq-chip" :class="{ active: typeFilter === 'case' }" @click="typeFilter = 'case'">{{ $t('contentMarketing.typeCase') }}</div>
      <div class="aq-chip" :class="{ active: typeFilter === 'video' }" @click="typeFilter = 'video'">{{ $t('contentMarketing.typeVideo') }}</div>
      <div class="aq-chip" :class="{ active: typeFilter === 'report' }" @click="typeFilter = 'report'">{{ $t('contentMarketing.typeReport') }}</div>
      <div class="aq-chip" :class="{ active: typeFilter === 'article' }" @click="typeFilter = 'article'">{{ $t('contentMarketing.typeArticle') }}</div>
    </div>

    <div v-if="loading" style="text-align:center;padding:40px;color:var(--text-tertiary)">{{ $t('common.loading') }}</div>

    <div v-else>
      <div class="aq-count">{{ $t('contentMarketing.totalAssets', { n: assets.length }) }}</div>
      <EmptyState v-if="assets.length === 0" icon="✎" :title="$t('contentMarketing.emptyTitle')"
        :description="$t('contentMarketing.emptyDesc')" />
      <div v-else class="aq-grid">
        <div v-for="a in assets" :key="a.id" class="aq-card" :data-tone="cardTone(a.status)">
          <div class="aq-card-head">
            <div class="aq-card-title">{{ a.title }}</div>
            <div class="aq-card-badges">
              <span class="badge badge-neutral">{{ typeLabel(a.type) }}</span>
              <span class="badge" :class="a.gated ? 'badge-warning' : 'badge-neutral'">{{ a.gated ? $t('contentMarketing.gated') : $t('contentMarketing.free') }}</span>
            </div>
          </div>
          <div v-if="a.summary" class="aq-card-sub">{{ a.summary }}</div>
          <div class="aq-card-meta">
            <div class="aq-meta"><div class="aq-meta-label">{{ $t('contentMarketing.downloads') }}</div><div class="aq-meta-value">{{ a.downloadCount }}</div></div>
            <div class="aq-meta"><div class="aq-meta-label">{{ $t('contentMarketing.leads') }}</div><div class="aq-meta-value" :class="a.leadCount > 0 ? 'positive' : ''">{{ a.leadCount }}</div></div>
            <div class="aq-meta"><div class="aq-meta-label">{{ $t('common.status') }}</div><div class="aq-meta-value">{{ a.status === 'published' ? $t('contentMarketing.published') : $t('contentMarketing.draft') }}</div></div>
            <div class="aq-meta"><div class="aq-meta-label">{{ $t('contentMarketing.creator') }}</div><div class="aq-meta-value">{{ a.createdBy || '—' }}</div></div>
          </div>
          <div class="aq-card-foot">
            <div class="aq-card-info"></div>
            <div class="aq-card-actions">
              <button class="btn-ghost btn-sm btn-action" v-perm="'lead:edit'" @click="openDownload(a)">{{ $t('contentMarketing.simulateDownload') }}</button>
              <button class="btn-ghost btn-sm" @click="viewDownloads(a)">{{ $t('contentMarketing.downloadRecords') }}</button>
              <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="openCreateAsset(a)">{{ $t('common.edit') }}</button>
              <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="deleteAsset(a)">✕</button>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- 内容弹窗 -->
    <Teleport to="body">
      <div v-if="showAssetModal" class="modal-overlay" @click.self="showAssetModal = false">
        <div class="modal" style="width:560px;">
          <div class="modal-header"><h3>{{ editingAsset ? $t('contentMarketing.editAssetTitle') : $t('contentMarketing.newAssetTitle') }}</h3><button class="btn-ghost btn-icon" @click="showAssetModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-group"><label class="form-label">{{ $t('contentMarketing.titleLabel') }}</label><input class="form-input" v-model="assetForm.title" /></div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">{{ $t('contentMarketing.type') }}</label>
                <select class="form-input" v-model="assetForm.type">
                  <option value="whitepaper">{{ $t('contentMarketing.typeWhitepaper') }}</option><option value="case">{{ $t('contentMarketing.typeCase') }}</option>
                  <option value="video">{{ $t('contentMarketing.typeVideo') }}</option><option value="report">{{ $t('contentMarketing.typeReport') }}</option><option value="article">{{ $t('contentMarketing.typeArticle') }}</option>
                </select>
              </div>
              <div class="form-group">
                <label class="form-label">{{ $t('contentMarketing.gatedLabel') }}</label>
                <select class="form-input" v-model="assetForm.gated"><option :value="true">{{ $t('contentMarketing.gatedOption') }}</option><option :value="false">{{ $t('contentMarketing.free') }}</option></select>
              </div>
            </div>
            <div class="form-group"><label class="form-label">{{ $t('contentMarketing.summary') }}</label><textarea class="form-input" rows="2" v-model="assetForm.summary"></textarea></div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('contentMarketing.fileUrl') }}</label><input class="form-input" v-model="assetForm.fileUrl" placeholder="https://..." /></div>
              <div class="form-group"><label class="form-label">{{ $t('contentMarketing.tags') }}</label><input class="form-input" v-model="assetForm.tags" :placeholder="$t('contentMarketing.tagsPlaceholder')" /></div>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showAssetModal = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="saveAsset" :disabled="!assetForm.title || saving">{{ saving ? '...' : $t('common.save') }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 留资弹窗 -->
    <Teleport to="body">
      <div v-if="showDownloadModal" class="modal-overlay" @click.self="showDownloadModal = false">
        <div class="modal" style="width:480px;">
          <div class="modal-header"><h3>{{ $t('contentMarketing.downloadTitle') }} — {{ currentAsset?.title }}</h3><button class="btn-ghost btn-icon" @click="showDownloadModal = false">✕</button></div>
          <div class="modal-body">
            <p style="margin-bottom:12px;color:var(--text-secondary);font-size:13px;">{{ $t('contentMarketing.downloadDesc') }}</p>
            <div class="form-group"><label class="form-label">{{ $t('contentMarketing.companyName') }}</label><input class="form-input" v-model="downloadForm.companyName" /></div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('contentMarketing.contactName') }}</label><input class="form-input" v-model="downloadForm.contactName" /></div>
              <div class="form-group"><label class="form-label">{{ $t('contentMarketing.phone') }}</label><input class="form-input" v-model="downloadForm.phone" /></div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('contentMarketing.email') }}</label><input class="form-input" v-model="downloadForm.email" /></div>
              <div class="form-group">
                <label class="form-label">{{ $t('contentMarketing.sourceChannel') }}</label>
                <select class="form-input" v-model="downloadForm.sourceChannel"><option value="官网">{{ $t('contentMarketing.channelWebsite') }}</option><option value="公众号">{{ $t('contentMarketing.channelWechat') }}</option><option value="活动">{{ $t('contentMarketing.channelEvent') }}</option></select>
              </div>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showDownloadModal = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="saveDownload" :disabled="!downloadForm.companyName || saving">{{ saving ? '...' : $t('contentMarketing.submitDownload') }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 留资记录弹窗 -->
    <Teleport to="body">
      <div v-if="showDownloads" class="modal-overlay" @click.self="showDownloads = false">
        <div class="modal" style="width:760px;">
          <div class="modal-header"><h3>{{ currentAsset?.title }} — {{ $t('contentMarketing.downloadRecords') }}</h3><button class="btn-ghost btn-icon" @click="showDownloads = false">✕</button></div>
          <div class="modal-body" style="max-height:60vh;overflow:auto;">
            <table class="table">
              <thead><tr><th>{{ $t('contentMarketing.recCompany') }}</th><th>{{ $t('contentMarketing.recContact') }}</th><th>{{ $t('contentMarketing.recPhoneEmail') }}</th><th>{{ $t('contentMarketing.recChannel') }}</th><th>{{ $t('contentMarketing.recLead') }}</th><th>{{ $t('contentMarketing.recTime') }}</th></tr></thead>
              <tbody>
                <tr v-if="downloads.length === 0"><td colspan="6" style="text-align:center;padding:24px;color:var(--text-tertiary)">{{ $t('contentMarketing.noRecords') }}</td></tr>
                <tr v-for="d in downloads" :key="d.id">
                  <td>{{ d.companyName }}</td>
                  <td>{{ d.contactName || '—' }}</td>
                  <td>{{ d.phone || '—' }}<div v-if="d.email" style="font-size:12px;color:var(--text-tertiary)">{{ d.email }}</div></td>
                  <td>{{ sourceChannelLabel(d.sourceChannel) || '—' }}</td>
                  <td>
                    <router-link v-if="d.convertedLeadId" class="table-link" :to="`/leads/${d.convertedLeadId}`">{{ $t('contentMarketing.convertedToLead') }}</router-link>
                    <span v-else style="color:var(--text-tertiary)">—</span>
                  </td>
                  <td>{{ d.createdAt }}</td>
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
import { ref, computed, onMounted, reactive, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { api } from '@/stores/app'
import { useToast } from '@/composables/useToast'

const { t } = useI18n()
const toast = useToast()
const loading = ref(true)
const saving = ref(false)
const stats = ref({})

// 内容营销总览 KPI
const contentStats = computed(() => [
  { label: t('contentMarketing.statAssets'), value: stats.value.assetCount || 0, tone: 'primary' },
  { label: t('contentMarketing.statDownloads'), value: stats.value.downloadCount || 0 },
  { label: t('contentMarketing.statConverted'), value: stats.value.converted || 0, hint: t('contentMarketing.convertRateHint', { n: stats.value.convertRate || 0 }), hintTone: Number(stats.value.convertRate) >= 10 ? 'up' : '' },
  { label: t('contentMarketing.statTypes'), value: (stats.value.typeDist ? Object.keys(stats.value.typeDist).length : 0) || '—', hint: t('contentMarketing.typesHint'), tone: 'accent' },
])
const assets = ref([])
const typeFilter = ref('')
const downloads = ref([])
const currentAsset = ref(null)
const showDownloads = ref(false)

const showAssetModal = ref(false)
const editingAsset = ref(null)
const assetForm = reactive({ title: '', type: 'whitepaper', gated: true, summary: '', fileUrl: '', tags: '' })
const showDownloadModal = ref(false)
const downloadForm = reactive({ companyName: '', contactName: '', phone: '', email: '', sourceChannel: '官网' })

const typeLabel = (v) => ({ whitepaper: t('contentMarketing.typeWhitepaper'), case: t('contentMarketing.typeCase'), video: t('contentMarketing.typeVideo'), report: t('contentMarketing.typeReport'), article: t('contentMarketing.typeArticle') }[v] || v)
const cardTone = (s) => ({ published: 'success', draft: 'neutral' }[s] || '')

function sourceChannelLabel(value) {
  const labels = {
    官网: t('contentMarketing.channelWebsite'),
    公众号: t('contentMarketing.channelWechat'),
    活动: t('contentMarketing.channelEvent'),
  }
  return Object.hasOwn(labels, value) ? labels[value] : value
}

async function load() {
  loading.value = true
  try {
    const [a, st] = await Promise.all([
      api.get('/content-assets', { params: typeFilter.value ? { type: typeFilter.value } : {} }),
      api.get('/content-stats'),
    ])
    assets.value = a.data?.data || []
    stats.value = st.data?.data || {}
  } catch (e) { toast.error(t('common.loadFailed')) } finally { loading.value = false }
}
onMounted(load)
watch(typeFilter, load)

function openCreateAsset(a) {
  editingAsset.value = a || null
  Object.assign(assetForm, a
    ? { title: a.title, type: a.type, gated: a.gated, summary: a.summary, fileUrl: a.fileUrl, tags: a.tags }
    : { title: '', type: 'whitepaper', gated: true, summary: '', fileUrl: '', tags: '' })
  showAssetModal.value = true
}
async function saveAsset() {
  saving.value = true
  try {
    if (editingAsset.value) await api.put(`/content-assets/${editingAsset.value.id}`, { ...assetForm })
    else await api.post('/content-assets', { ...assetForm })
    toast.success(t('contentMarketing.assetSaved'))
    showAssetModal.value = false
    await load()
  } catch (e) { toast.error(e.response?.data?.message || t('common.saveFailed')) } finally { saving.value = false }
}
async function deleteAsset(a) {
  if (!confirm(t('contentMarketing.confirmDeleteAsset', { title: a.title }))) return
  try { await api.delete(`/content-assets/${a.id}`); toast.success(t('common.deleted')); await load() }
  catch (e) { toast.error(t('common.deleteFailed')) }
}

function openDownload(a) {
  currentAsset.value = a
  Object.assign(downloadForm, { companyName: '', contactName: '', phone: '', email: '', sourceChannel: '官网' })
  showDownloadModal.value = true
}
async function saveDownload() {
  saving.value = true
  try {
    const res = await api.post(`/content-assets/${currentAsset.value.id}/download`, { ...downloadForm })
    const r = res.data?.data || {}
    toast.success(r.converted ? t('contentMarketing.downloadConverted') : (r.message || t('contentMarketing.downloadSuccess')))
    showDownloadModal.value = false
    await load()
  } catch (e) { toast.error(e.response?.data?.message || t('contentMarketing.submitFailed')) } finally { saving.value = false }
}

async function viewDownloads(a) {
  currentAsset.value = a
  showDownloads.value = true
  try {
    const res = await api.get(`/content-assets/${a.id}/downloads`)
    downloads.value = res.data?.data || []
  } catch (e) { toast.error(t('contentMarketing.loadRecordsFailed')) }
}
</script>
