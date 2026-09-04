<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ $t('importWizard.title') }}</h1>
        <p class="page-subtitle">{{ $t('importWizard.subtitle') }}</p>
      </div>
      <div class="page-actions">
        <button class="btn btn-outline" @click="showSeedModal = true">{{ $t('importWizard.seedDemo') }}</button>
      </div>
    </div>

    <!-- Steps Indicator -->
    <div class="steps-bar">
      <div class="step" :class="{ active: step >= 1, done: step > 1 }">
        <div class="step-num">1</div>
        <div class="step-name">{{ $t('importWizard.step1') }}</div>
      </div>
      <div class="step" :class="{ active: step >= 2, done: step > 2 }">
        <div class="step-num">2</div>
        <div class="step-name">{{ $t('importWizard.step2') }}</div>
      </div>
      <div class="step" :class="{ active: step >= 3, done: step > 3 }">
        <div class="step-num">3</div>
        <div class="step-name">{{ $t('importWizard.step3') }}</div>
      </div>
      <div class="step" :class="{ active: step >= 4 }">
        <div class="step-num">4</div>
        <div class="step-name">{{ $t('importWizard.step4') }}</div>
      </div>
    </div>

    <!-- Step 1: Select Type & Download Template -->
    <div v-if="step === 1" class="card">
      <div class="card-header"><h3>{{ $t('importWizard.selectType') }}</h3></div>
      <div class="card-body">
        <div class="type-grid">
          <div v-for="t in importTypes" :key="t.key" class="type-card" :class="{ active: importType === t.key }" @click="importType = t.key">
            <div class="type-icon">{{ t.icon }}</div>
            <div class="type-name">{{ t.name }}</div>
            <div class="type-desc">{{ t.desc }}</div>
          </div>
        </div>
        <div style="margin-top:24px;display:flex;gap:12px;justify-content:flex-end">
          <button class="btn btn-outline" @click="downloadTemplate">
            📥 {{ $t('importWizard.downloadTemplate') }}
          </button>
          <button class="btn btn-primary" @click="step = 2" :disabled="!importType">
            {{ $t('common.next') }} →
          </button>
        </div>
      </div>
    </div>

    <!-- Step 2: Upload File -->
    <div v-if="step === 2" class="card">
      <div class="card-header"><h3>{{ $t('importWizard.uploadFile') }}</h3></div>
      <div class="card-body">
        <div class="upload-zone" @dragover.prevent @drop.prevent="handleDrop" @click="fileInput?.click()">
          <input ref="fileInput" type="file" accept=".csv" style="display:none" @change="handleFileSelect" />
          <div v-if="!fileName" class="upload-placeholder">
            <div style="font-size:48px;margin-bottom:12px">📄</div>
            <div>{{ $t('importWizard.dragOrClick') }}</div>
            <div style="font-size:12px;color:var(--text-tertiary);margin-top:8px">{{ $t('importWizard.csvOnly') }}</div>
          </div>
          <div v-else class="upload-success">
            <div style="font-size:48px;margin-bottom:12px">✅</div>
            <div>{{ fileName }}</div>
            <div style="font-size:12px;color:var(--text-tertiary);margin-top:8px">{{ parsedRows.length }} {{ $t('importWizard.rowsDetected') }}</div>
          </div>
        </div>
        <div style="margin-top:24px;display:flex;gap:12px;justify-content:space-between">
          <button class="btn btn-outline" @click="step = 1">← {{ $t('common.prev') }}</button>
          <button class="btn btn-primary" @click="previewData" :disabled="!parsedRows.length || previewing">
            {{ previewing ? $t('importWizard.parsing') : $t('common.next') + ' →' }}
          </button>
        </div>
      </div>
    </div>

    <!-- Step 3: Preview & Validate -->
    <div v-if="step === 3" class="card">
      <div class="card-header">
        <h3>{{ $t('importWizard.previewValidate') }}</h3>
        <div class="preview-stats">
          <span class="badge badge-info">{{ previewResult.total || 0 }} {{ $t('importWizard.total') }}</span>
          <span class="badge badge-success">{{ previewResult.validCount || 0 }} {{ $t('importWizard.valid') }}</span>
          <span class="badge badge-danger">{{ previewResult.errorCount || 0 }} {{ $t('importWizard.errors') }}</span>
        </div>
      </div>
      <div class="card-body">
        <div class="table-wrap" style="max-height:400px;overflow-y:auto">
          <table class="table">
            <thead>
              <tr>
                <th style="width:60px">#</th>
                <th v-for="(h, i) in csvHeaders" :key="i">{{ h }}</th>
                <th style="width:120px">{{ $t('common.status') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="r in previewResult.results" :key="r.row" :class="{ 'row-error': !r.valid }">
                <td>{{ r.row }}</td>
                <td v-for="(cell, i) in r.data" :key="i">{{ cell }}</td>
                <td>
                  <span v-if="r.valid" class="badge badge-success">✓</span>
                  <span v-else class="badge badge-danger" :title="r.errors.join('; ')">✗ {{ r.errors[0] }}</span>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <div style="margin-top:24px;display:flex;gap:12px;justify-content:space-between">
          <button class="btn btn-outline" @click="step = 2">← {{ $t('common.prev') }}</button>
          <button class="btn btn-primary" @click="commitImport" :disabled="!previewResult.validCount || committing">
            {{ committing ? $t('importWizard.importing') : $t('importWizard.confirmImport') }}
          </button>
        </div>
      </div>
    </div>

    <!-- Step 4: Result -->
    <div v-if="step === 4" class="card">
      <div class="card-header"><h3>{{ $t('importWizard.importResult') }}</h3></div>
      <div class="card-body">
        <div class="result-summary">
          <div class="result-icon">🎉</div>
          <div class="result-text">
            <div class="result-number">{{ importResult.imported || 0 }}</div>
            <div class="result-label">{{ $t('importWizard.importedSuccess') }}</div>
          </div>
          <div v-if="importResult.failed" class="result-text">
            <div class="result-number" style="color:var(--danger-color)">{{ importResult.failed }}</div>
            <div class="result-label">{{ $t('importWizard.importedFailed') }}</div>
          </div>
        </div>
        <div v-if="importResult.errors?.length" class="error-list">
          <h4>{{ $t('importWizard.errorDetails') }}</h4>
          <div v-for="(err, i) in importResult.errors" :key="i" class="error-item">{{ err }}</div>
        </div>
        <div style="margin-top:24px;display:flex;gap:12px;justify-content:center">
          <button class="btn btn-outline" @click="reset">{{ $t('importWizard.importMore') }}</button>
          <button class="btn btn-primary" @click="$router.push(getTargetRoute())">{{ $t('importWizard.viewData') }}</button>
        </div>
      </div>
    </div>

    <!-- Seed Demo Modal -->
    <div v-if="showSeedModal" class="modal-overlay" @click.self="showSeedModal = false">
      <div class="modal">
        <div class="modal-header">
          <h3>{{ $t('importWizard.seedDemo') }}</h3>
          <button class="modal-close" @click="showSeedModal = false">×</button>
        </div>
        <div class="modal-body">
          <p style="color:var(--text-secondary);margin-bottom:16px">{{ $t('importWizard.seedDemoDesc') }}</p>
          <div class="seed-options">
            <label class="seed-option">
              <input type="checkbox" v-model="seedTypes" value="customers" />
              <span>{{ $t('importWizard.seedCustomers') }} (5)</span>
            </label>
            <label class="seed-option">
              <input type="checkbox" v-model="seedTypes" value="leads" />
              <span>{{ $t('importWizard.seedLeads') }} (5)</span>
            </label>
            <label class="seed-option">
              <input type="checkbox" v-model="seedTypes" value="opportunities" />
              <span>{{ $t('importWizard.seedOpportunities') }} (3)</span>
            </label>
          </div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-outline" @click="showSeedModal = false">{{ $t('common.cancel') }}</button>
          <button class="btn btn-primary" @click="seedDemo" :disabled="!seedTypes.length || seeding">
            {{ seeding ? $t('importWizard.seeding') : $t('common.confirm') }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { api } from '@/stores/app'
import { useToast } from '@/composables/useToast'
import { useI18n } from 'vue-i18n'

const toast = useToast()
const { t } = useI18n()

const step = ref(1)
const importType = ref('')
const fileName = ref('')
const parsedRows = ref([])
const csvHeaders = ref([])
const previewResult = ref({})
const importResult = ref({})
const previewing = ref(false)
const committing = ref(false)
const fileInput = ref(null)
const showSeedModal = ref(false)
const seedTypes = ref(['customers', 'leads'])
const seeding = ref(false)

const importTypes = [
  { key: 'customers', icon: '🏢', name: t('importWizard.typeCustomers'), desc: t('importWizard.typeCustomersDesc') },
  { key: 'leads', icon: '📋', name: t('importWizard.typeLeads'), desc: t('importWizard.typeLeadsDesc') },
  { key: 'products', icon: '📦', name: t('importWizard.typeProducts'), desc: t('importWizard.typeProductsDesc') },
  { key: 'contacts', icon: '👥', name: t('importWizard.typeContacts'), desc: t('importWizard.typeContactsDesc') },
]

function downloadTemplate() {
  if (!importType.value) return
  window.open(`/api/import/templates/${importType.value}`, '_blank')
}

function handleDrop(e) {
  const file = e.dataTransfer.files[0]
  if (file) parseFile(file)
}

function handleFileSelect(e) {
  const file = e.target.files[0]
  if (file) parseFile(file)
}

function parseFile(file) {
  if (!file.name.endsWith('.csv')) {
    toast.error(t('importWizard.csvOnly'))
    return
  }
  fileName.value = file.name
  const reader = new FileReader()
  reader.onload = (e) => {
    const text = e.target.result
    const lines = text.split('\n').map(l => l.trim()).filter(l => l)
    if (!lines.length) {
      toast.error(t('importWizard.emptyFile'))
      return
    }
    csvHeaders.value = parseCSVLine(lines[0])
    parsedRows.value = lines.slice(1).map(parseCSVLine)
  }
  reader.readAsText(file, 'UTF-8')
}

function parseCSVLine(line) {
  const result = []
  let current = ''
  let inQuotes = false
  for (let i = 0; i < line.length; i++) {
    const ch = line[i]
    if (ch === '"') {
      inQuotes = !inQuotes
    } else if (ch === ',' && !inQuotes) {
      result.push(current.trim())
      current = ''
    } else {
      current += ch
    }
  }
  result.push(current.trim())
  return result
}

async function previewData() {
  previewing.value = true
  try {
    const res = await api.post('/import/preview', {
      type: importType.value,
      rows: parsedRows.value
    })
    previewResult.value = res.data?.data || res.data
    step.value = 3
  } catch (e) {
    toast.error(t('importWizard.previewFailed'))
  } finally {
    previewing.value = false
  }
}

async function commitImport() {
  committing.value = true
  try {
    const validRows = previewResult.value.results.filter(r => r.valid).map(r => r.data)
    const res = await api.post('/import/commit', {
      type: importType.value,
      rows: validRows
    })
    importResult.value = res.data?.data || res.data
    step.value = 4
    toast.success(t('importWizard.importSuccess'))
  } catch (e) {
    toast.error(t('importWizard.importFailed'))
  } finally {
    committing.value = false
  }
}

async function seedDemo() {
  seeding.value = true
  try {
    const res = await api.post('/seed/demo', { dataTypes: seedTypes.value })
    const data = res.data?.data || res.data
    const total = Object.values(data).reduce((s, n) => s + n, 0)
    toast.success(t('importWizard.seedSuccess', { count: total }))
    showSeedModal.value = false
  } catch (e) {
    toast.error(t('importWizard.seedFailed'))
  } finally {
    seeding.value = false
  }
}

function reset() {
  step.value = 1
  importType.value = ''
  fileName.value = ''
  parsedRows.value = []
  csvHeaders.value = []
  previewResult.value = {}
  importResult.value = {}
}

function getTargetRoute() {
  return { customers: '/customers', leads: '/leads', products: '/products', contacts: '/customers' }[importType.value] || '/'
}
</script>

<style scoped>
.steps-bar {
  display: flex;
  gap: 8px;
  margin-bottom: 24px;
}
.step {
  flex: 1;
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 12px;
  background: var(--bg-secondary);
  border-radius: 8px;
  opacity: 0.5;
  transition: all 0.2s;
}
.step.active {
  opacity: 1;
  background: var(--primary-bg);
}
.step.done {
  opacity: 1;
}
.step-num {
  width: 28px;
  height: 28px;
  border-radius: 50%;
  background: var(--bg-tertiary);
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: 600;
  font-size: 13px;
}
.step.active .step-num {
  background: var(--primary-color);
  color: white;
}
.step.done .step-num {
  background: var(--success-color);
  color: white;
}
.step-name {
  font-size: 13px;
  font-weight: 500;
}

.type-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
  gap: 16px;
}
.type-card {
  padding: 20px;
  background: var(--bg-secondary);
  border: 2px solid var(--border-color);
  border-radius: 12px;
  cursor: pointer;
  text-align: center;
  transition: all 0.2s;
}
.type-card:hover {
  border-color: var(--primary-color);
}
.type-card.active {
  border-color: var(--primary-color);
  background: var(--primary-bg);
}
.type-icon {
  font-size: 36px;
  margin-bottom: 8px;
}
.type-name {
  font-weight: 600;
  margin-bottom: 4px;
}
.type-desc {
  font-size: 12px;
  color: var(--text-tertiary);
}

.upload-zone {
  border: 2px dashed var(--border-color);
  border-radius: 12px;
  padding: 48px;
  text-align: center;
  cursor: pointer;
  transition: all 0.2s;
}
.upload-zone:hover {
  border-color: var(--primary-color);
  background: var(--primary-bg);
}

.preview-stats {
  display: flex;
  gap: 8px;
}

.row-error {
  background: var(--danger-bg);
}

.result-summary {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 32px;
  padding: 32px;
}
.result-icon {
  font-size: 64px;
}
.result-text {
  text-align: center;
}
.result-number {
  font-size: 48px;
  font-weight: 700;
  color: var(--success-color);
}
.result-label {
  color: var(--text-tertiary);
  margin-top: 4px;
}

.error-list {
  margin-top: 24px;
  padding: 16px;
  background: var(--danger-bg);
  border-radius: 8px;
}
.error-list h4 {
  margin: 0 0 12px;
  color: var(--danger-color);
}
.error-item {
  font-size: 13px;
  color: var(--danger-color);
  padding: 4px 0;
}

.seed-options {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.seed-option {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 12px;
  background: var(--bg-secondary);
  border-radius: 8px;
  cursor: pointer;
}
.seed-option:hover {
  background: var(--bg-tertiary);
}

.modal-overlay { position: fixed; inset: 0; background: rgba(0,0,0,0.5); display: flex; align-items: center; justify-content: center; z-index: 1000; }
.modal { background: var(--bg-primary); border-radius: 12px; width: 480px; max-width: 90vw; }
.modal-header { display: flex; justify-content: space-between; align-items: center; padding: 16px 20px; border-bottom: 1px solid var(--border-color); }
.modal-header h3 { margin: 0; }
.modal-close { background: none; border: none; font-size: 24px; cursor: pointer; color: var(--text-tertiary); }
.modal-body { padding: 20px; }
.modal-footer { display: flex; justify-content: flex-end; gap: 8px; padding: 16px 20px; border-top: 1px solid var(--border-color); }
</style>
