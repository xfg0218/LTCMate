<template>
  <div class="page-view">
    <AcquisitionOverview
      icon="▦"
      :title="$t('directory.title')"
      :desc="$t('directory.desc')"
      :stats="dirStats"
    >
      <template #actions>
        <button class="btn btn-primary" v-perm="'lead:edit'" @click="openCreateDir">+ {{ $t('directory.newDir') }}</button>
      </template>
    </AcquisitionOverview>

    <div v-if="loading" style="text-align:center;padding:40px;color:var(--text-tertiary)">{{ $t('common.loading') }}</div>

    <template v-else>
      <div class="aq-toolbar">
        <div class="aq-chip" :class="{ active: catFilter === '' }" @click="catFilter = ''">{{ $t('common.all') }}</div>
        <div class="aq-chip" :class="{ active: catFilter === 'association' }" @click="catFilter = 'association'">{{ $t('directory.cat_association') }}</div>
        <div class="aq-chip" :class="{ active: catFilter === 'government' }" @click="catFilter = 'government'">{{ $t('directory.cat_government') }}</div>
        <div class="aq-chip" :class="{ active: catFilter === 'report' }" @click="catFilter = 'report'">{{ $t('directory.cat_report') }}</div>
        <div class="aq-chip" :class="{ active: catFilter === 'other' }" @click="catFilter = 'other'">{{ $t('common.other') }}</div>
      </div>

      <div class="aq-count">{{ $t('directory.count', { n: filteredDirs.length }) }}</div>
      <EmptyState v-if="filteredDirs.length === 0" icon="▦" :title="$t('directory.emptyTitle')"
        :description="$t('directory.emptyDesc')" />
      <div v-else class="aq-grid">
        <div v-for="d in filteredDirs" :key="d.id" class="aq-card" :data-tone="catTone(d.category)">
          <div class="aq-card-head">
            <div class="aq-card-title"><a @click.prevent="openEntries(d)">{{ d.name }}</a></div>
            <div class="aq-card-badges">
              <span class="badge badge-neutral">{{ catLabel(d.category) }}</span>
              <span v-if="d.convertedCount > 0" class="badge badge-success">{{ $t('directory.converted', { n: d.convertedCount }) }}</span>
            </div>
          </div>
          <div v-if="d.description" class="aq-card-sub">{{ d.description }}</div>
          <div class="aq-card-meta">
            <div class="aq-meta"><div class="aq-meta-label">{{ $t('directory.metaSource') }}</div><div class="aq-meta-value">{{ d.source || '—' }}</div></div>
            <div class="aq-meta"><div class="aq-meta-label">{{ $t('directory.metaEntryCount') }}</div><div class="aq-meta-value">{{ d.entryCount }}</div></div>
            <div class="aq-meta"><div class="aq-meta-label">{{ $t('directory.metaConvertedLeads') }}</div><div class="aq-meta-value" :class="{ positive: d.convertedCount > 0 }">{{ d.convertedCount || 0 }}</div></div>
            <div class="aq-meta"><div class="aq-meta-label">{{ $t('directory.metaCreatedBy') }}</div><div class="aq-meta-value">{{ d.createdBy || '—' }}</div></div>
            <div class="aq-meta"><div class="aq-meta-label">{{ $t('directory.metaCreatedAt') }}</div><div class="aq-meta-value">{{ d.createdAt }}</div></div>
          </div>
          <div class="aq-card-foot">
            <div class="aq-card-info"></div>
            <div class="aq-card-actions">
              <button class="btn-ghost btn-sm btn-action" @click="openEntries(d)">{{ $t('directory.entriesBtn') }}</button>
              <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="openEditDir(d)">{{ $t('common.edit') }}</button>
              <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="handleDeleteDir(d)">✕</button>
            </div>
          </div>
        </div>
      </div>
    </template>

    <!-- 名录新建/编辑 -->
    <Teleport to="body">
      <div v-if="showDirModal" class="modal-overlay" @click.self="showDirModal = false">
        <div class="modal" style="width:520px;">
          <div class="modal-header">
            <h3>{{ editingDir ? $t('directory.editDir') : $t('directory.newDir') }}</h3>
            <button class="btn-ghost btn-icon" @click="showDirModal = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="form-group">
              <label class="form-label">{{ $t('directory.dirName') }} *</label>
              <input class="form-input" v-model="dirForm.name" :placeholder="$t('directory.dirNamePlaceholder')" />
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">{{ $t('directory.category') }}</label>
                <select class="form-input" v-model="dirForm.category">
                  <option value="association">{{ $t('directory.cat_association') }}</option>
                  <option value="government">{{ $t('directory.cat_government') }}</option>
                  <option value="report">{{ $t('directory.cat_report') }}</option>
                  <option value="other">{{ $t('common.other') }}</option>
                </select>
              </div>
              <div class="form-group">
                <label class="form-label">{{ $t('directory.metaSource') }}</label>
                <input class="form-input" v-model="dirForm.source" :placeholder="$t('directory.sourcePlaceholder')" />
              </div>
            </div>
            <div class="form-group">
              <label class="form-label">{{ $t('directory.description') }}</label>
              <textarea class="form-input" v-model="dirForm.description" rows="2" :placeholder="$t('directory.descPlaceholder')"></textarea>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showDirModal = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="handleSaveDir" :disabled="!dirForm.name || saving">{{ saving ? '...' : $t('common.save') }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 条目管理 -->
    <Teleport to="body">
      <div v-if="showEntries" class="modal-overlay" @click.self="showEntries = false">
        <div class="modal" style="width:920px;max-width:94vw;">
          <div class="modal-header">
            <h3>{{ currentDir?.name }} — {{ $t('directory.entriesManage') }}</h3>
            <div style="display:flex;gap:8px;align-items:center;">
              <button class="btn btn-outline btn-sm" v-perm="'lead:edit'" @click="showImport = true">📄 {{ $t('directory.batchImport') }}</button>
              <button class="btn btn-primary btn-sm" v-perm="'lead:edit'" @click="openCreateEntry">+ {{ $t('directory.addEntry') }}</button>
              <button class="btn-ghost btn-icon" @click="showEntries = false">✕</button>
            </div>
          </div>
          <div class="modal-body" style="max-height:64vh;overflow:auto;">
            <div v-if="entriesLoading" style="text-align:center;padding:24px;color:var(--text-tertiary)">{{ $t('common.loading') }}</div>
            <table v-else class="table">
              <thead>
                <tr>
                  <th>{{ $t('directory.colCompanyName') }}</th>
                  <th>{{ $t('directory.colContactName') }}</th>
                  <th>{{ $t('directory.colPhone') }}</th>
                  <th>{{ $t('directory.colRegionIndustry') }}</th>
                  <th>{{ $t('directory.colRemark') }}</th>
                  <th></th>
                </tr>
              </thead>
              <tbody>
                <tr v-if="entries.length === 0">
                  <td colspan="6" style="text-align:center;padding:24px;color:var(--text-tertiary)">{{ $t('directory.noEntries') }}</td>
                </tr>
                <tr v-for="e in entries" :key="e.id">
                  <td>{{ e.companyName }}</td>
                  <td>{{ e.contactName || '—' }}</td>
                  <td>{{ e.phone || '—' }}<div v-if="e.email" style="font-size:12px;color:var(--text-tertiary)">{{ e.email }}</div></td>
                  <td>{{ [e.region, e.industry].filter(Boolean).join(' / ') || '—' }}</td>
                  <td style="max-width:160px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;" :title="e.remark">{{ e.remark || '—' }}</td>
                  <td style="white-space:nowrap;">
                    <span v-if="e.convertedLeadId" class="badge badge-success">{{ $t('directory.metaConvertedLeads') }}</span>
                    <button v-else class="btn-ghost btn-sm btn-action" v-perm="'lead:edit'" @click="handleToLead(e)">{{ $t('directory.toLead') }}</button>
                    <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="handleDeleteEntry(e)">✕</button>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 新增条目 -->
    <Teleport to="body">
      <div v-if="showEntryModal" class="modal-overlay" @click.self="showEntryModal = false">
        <div class="modal" style="width:560px;">
          <div class="modal-header">
            <h3>{{ $t('directory.addEntry') }}</h3>
            <button class="btn-ghost btn-icon" @click="showEntryModal = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="form-group">
              <label class="form-label">{{ $t('directory.colCompanyName') }} *</label>
              <input class="form-input" v-model="entryForm.companyName" />
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">{{ $t('directory.colContactName') }}</label>
                <input class="form-input" v-model="entryForm.contactName" />
              </div>
              <div class="form-group">
                <label class="form-label">{{ $t('directory.colPhone') }}</label>
                <input class="form-input" v-model="entryForm.phone" />
              </div>
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">{{ $t('directory.colEmail') }}</label>
                <input class="form-input" v-model="entryForm.email" />
              </div>
              <div class="form-group">
                <label class="form-label">{{ $t('directory.colRegion') }}</label>
                <input class="form-input" v-model="entryForm.region" />
              </div>
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">{{ $t('directory.colIndustry') }}</label>
                <input class="form-input" v-model="entryForm.industry" />
              </div>
              <div class="form-group">
                <label class="form-label">{{ $t('directory.colRemark') }}</label>
                <input class="form-input" v-model="entryForm.remark" />
              </div>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showEntryModal = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="handleSaveEntry" :disabled="!entryForm.companyName || saving">{{ saving ? '...' : $t('common.save') }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 批量导入 -->
    <Teleport to="body">
      <div v-if="showImport" class="modal-overlay" @click.self="showImport = false">
        <div class="modal" style="width:640px;">
          <div class="modal-header">
            <h3>{{ $t('directory.importTitle') }}</h3>
            <button class="btn-ghost btn-icon" @click="showImport = false">✕</button>
          </div>
          <div class="modal-body">
            <p style="margin-bottom:8px;color:var(--text-secondary);font-size:13px;">
              {{ $t('directory.importHint') }}
            </p>
            <input type="file" accept=".csv,text/csv" @change="onFilePick" style="margin-bottom:8px;" />
            <textarea class="form-input" v-model="importText" rows="8" :placeholder="$t('directory.importPlaceholder')"></textarea>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showImport = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="handleImport" :disabled="!importText.trim() || saving">{{ saving ? '...' : $t('common.import') }}</button>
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
const loading = ref(true)
const saving = ref(false)
const dirs = ref([])
const catFilter = ref('')
const showDirModal = ref(false)
const editingDir = ref(null)

// 名录总览 KPI
const dirStats = computed(() => {
  const ds = dirs.value
  const entries = ds.reduce((s, d) => s + (Number(d.entryCount) || 0), 0)
  const byCat = c => ds.filter(d => d.category === c).length
  return [
    { label: t('directory.statTotal'), value: ds.length, tone: 'primary' },
    { label: t('directory.statEntries'), value: entries, hint: t('directory.statEntriesHint', { n: ds.length ? Math.round(entries / ds.length) : 0 }) },
    { label: t('directory.statAssocGov'), value: `${byCat('association')}/${byCat('government')}`, hint: t('directory.statAssocGovHint', { r: byCat('report'), o: byCat('other') }) },
    { label: t('directory.statConvert'), value: t('directory.statConvertValue'), hint: t('directory.statConvertHint'), tone: 'accent' },
  ]
})
const dirForm = reactive({ name: '', category: 'association', source: '', description: '' })

const showEntries = ref(false)
const currentDir = ref(null)
const entries = ref([])
const entriesLoading = ref(false)
const showEntryModal = ref(false)
const entryForm = reactive({ companyName: '', contactName: '', phone: '', email: '', region: '', industry: '', remark: '' })
const showImport = ref(false)
const importText = ref('')

const catLabel = c => ({ association: t('directory.cat_association'), government: t('directory.cat_government'), report: t('directory.cat_report'), other: t('common.other') }[c] || c)
const catTone = (c) => ({ association: 'primary', government: 'info', report: 'warning', other: 'neutral' }[c] || 'neutral')

const filteredDirs = computed(() => catFilter.value ? dirs.value.filter(d => d.category === catFilter.value) : dirs.value)

async function load() {
  loading.value = true
  try {
    const res = await api.get('/resource-directories')
    dirs.value = res.data?.data || []
  } catch (e) {
    toast.error(t('directory.loadDirsFailed'))
  } finally {
    loading.value = false
  }
}

onMounted(load)

function openCreateDir() {
  editingDir.value = null
  Object.assign(dirForm, { name: '', category: 'association', source: '', description: '' })
  showDirModal.value = true
}

function openEditDir(d) {
  editingDir.value = d
  Object.assign(dirForm, { name: d.name, category: d.category, source: d.source, description: d.description })
  showDirModal.value = true
}

async function handleSaveDir() {
  saving.value = true
  try {
    if (editingDir.value) {
      await api.put(`/resource-directories/${editingDir.value.id}`, { ...dirForm })
      toast.success(t('directory.dirUpdated'))
    } else {
      await api.post('/resource-directories', { ...dirForm })
      toast.success(t('directory.dirCreated'))
    }
    showDirModal.value = false
    await load()
  } catch (e) {
    toast.error(e.response?.data?.message || t('common.saveFailed'))
  } finally {
    saving.value = false
  }
}

async function handleDeleteDir(d) {
  if (!confirm(t('directory.deleteDirConfirm', { name: d.name, count: d.entryCount }))) return
  try {
    await api.delete(`/resource-directories/${d.id}`)
    toast.success(t('directory.dirDeleted'))
    await load()
  } catch (e) {
    toast.error(e.response?.data?.message || t('common.deleteFailed'))
  }
}

async function openEntries(d) {
  currentDir.value = d
  showEntries.value = true
  entriesLoading.value = true
  try {
    const res = await api.get(`/resource-directories/${d.id}/entries`)
    entries.value = res.data?.data || []
  } catch (e) {
    toast.error(t('directory.loadEntriesFailed'))
  } finally {
    entriesLoading.value = false
  }
}

function openCreateEntry() {
  Object.assign(entryForm, { companyName: '', contactName: '', phone: '', email: '', region: '', industry: '', remark: '' })
  showEntryModal.value = true
}

async function handleSaveEntry() {
  saving.value = true
  try {
    await api.post(`/resource-directories/${currentDir.value.id}/entries`, { ...entryForm })
    toast.success(t('directory.entryAdded'))
    showEntryModal.value = false
    await openEntries(currentDir.value)
    await load()
  } catch (e) {
    toast.error(e.response?.data?.message || t('common.saveFailed'))
  } finally {
    saving.value = false
  }
}

function onFilePick(ev) {
  const file = ev.target.files?.[0]
  if (!file) return
  const reader = new FileReader()
  reader.onload = () => { importText.value = String(reader.result || '') }
  reader.readAsText(file, 'utf-8')
}

function parseCsvRows(text) {
  return text.split(/\r?\n/).map(line => line.trim()).filter(Boolean).map(line => {
    const cols = []
    let cur = '', inQ = false
    for (let i = 0; i < line.length; i++) {
      const ch = line[i]
      if (ch === '"') {
        if (inQ && line[i + 1] === '"') { cur += '"'; i++ } else inQ = !inQ
      } else if (ch === ',' && !inQ) {
        cols.push(cur.trim()); cur = ''
      } else cur += ch
    }
    cols.push(cur.trim())
    return cols
  })
}

async function handleImport() {
  let rows = parseCsvRows(importText.value)
  if (rows.length === 0) return
  const head = rows[0].join(',')
  if (/单位|公司|名称|联系人/.test(head) && rows.length > 1) rows = rows.slice(1)
  saving.value = true
  try {
    const res = await api.post(`/resource-directories/${currentDir.value.id}/entries/import`, { rows })
    const r = res.data?.data || {}
    toast.success(t('directory.importResult', { ok: r.imported || 0 }) + (r.failed ? t('directory.importFailedPart', { fail: r.failed }) : ''))
    showImport.value = false
    importText.value = ''
    await openEntries(currentDir.value)
    await load()
  } catch (e) {
    toast.error(e.response?.data?.message || t('directory.importFailed'))
  } finally {
    saving.value = false
  }
}

async function handleToLead(e) {
  try {
    await api.post(`/directory-entries/${e.id}/to-lead`)
    toast.success(t('directory.toLeadSuccess', { name: e.companyName }))
    await openEntries(currentDir.value)
    await load()
  } catch (err) {
    toast.error(err.response?.data?.message || t('directory.toLeadFailed'))
  }
}

async function handleDeleteEntry(e) {
  if (!confirm(t('directory.deleteEntryConfirm', { name: e.companyName }))) return
  try {
    await api.delete(`/directory-entries/${e.id}`)
    toast.success(t('directory.entryDeleted'))
    await openEntries(currentDir.value)
    await load()
  } catch (err) {
    toast.error(err.response?.data?.message || t('common.deleteFailed'))
  }
}
</script>
