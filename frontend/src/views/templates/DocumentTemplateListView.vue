<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ $t('documentTemplate.title') }}</h1>
        <p class="page-subtitle">{{ $t('documentTemplate.subtitle') }}</p>
      </div>
      <div class="page-actions">
        <input class="form-input search-input" v-model="search" :placeholder="$t('common.search')" style="width:200px" />
        <button class="btn btn-primary" @click="openCreate">{{ $t('common.create') }}</button>
      </div>
    </div>

    <div class="filter-row">
      <select class="form-input" v-model="filterCategory" style="width:150px">
        <option value="">{{ $t('documentTemplate.ui.allTypes') }}</option>
        <option value="proposal">{{ $t('documentTemplate.ui.proposal') }}</option>
        <option value="plan">{{ $t('documentTemplate.ui.plan') }}</option>
        <option value="report">{{ $t('documentTemplate.ui.report') }}</option>
        <option value="checklist">{{ $t('documentTemplate.ui.checklist') }}</option>
        <option value="presentation">{{ $t('documentTemplate.ui.presentation') }}</option>
        <option value="other">{{ $t('common.other') }}</option>
      </select>
    </div>

    <div v-if="loading" class="loading">{{ $t('common.loading') }}</div>

    <div v-else class="template-grid">
      <div v-for="template in filteredTemplates" :key="template.id" class="template-card">
        <div class="template-icon">{{ iconFor(template.category) }}</div>
        <div class="template-body">
          <div class="template-name">{{ template.name }}</div>
          <div class="template-meta">{{ categoryLabel(template.category) }} | v{{ template.version || 1 }}</div>
          <div class="template-desc">{{ (template.description || '').slice(0, 80) }}</div>
        </div>
        <div class="template-actions">
          <button class="btn-ghost btn-sm" @click="openEdit(template)">{{ $t('common.edit') }}</button>
          <button class="btn-ghost btn-sm" @click="handleDelete(template.id)">{{ $t('common.delete') }}</button>
        </div>
      </div>
      <div v-if="!filteredTemplates.length" class="empty-state">{{ $t('documentTemplate.noData') }}</div>
    </div>

    <!-- Modal -->
    <div v-if="showModal" class="modal-overlay" @click.self="showModal = false">
      <div class="modal">
        <div class="modal-header"><h2>{{ editing ? $t('documentTemplate.edit') : $t('documentTemplate.create') }}</h2><button class="btn-ghost" @click="showModal = false">✕</button></div>
        <div class="modal-body">
          <div class="form-group"><label>{{ $t('documentTemplate.name') }} *</label><input class="form-input" v-model="form.name" /></div>
          <div class="form-grid2">
            <div class="form-group"><label>{{ $t('documentTemplate.ui.category') }}</label>
              <select class="form-input" v-model="form.category">
                <option value="proposal">{{ $t('documentTemplate.ui.proposal') }}</option><option value="plan">{{ $t('documentTemplate.ui.plan') }}</option><option value="report">{{ $t('documentTemplate.ui.report') }}</option>
                <option value="checklist">{{ $t('documentTemplate.ui.checklist') }}</option><option value="presentation">{{ $t('documentTemplate.ui.presentation') }}</option><option value="other">{{ $t('common.other') }}</option>
              </select>
            </div>
            <div class="form-group"><label>{{ $t('common.version') }}</label><input class="form-input" type="number" v-model="form.version" /></div>
          </div>
          <div class="form-group"><label>{{ $t('documentTemplate.description') }}</label><textarea class="form-input" v-model="form.description" rows="3"></textarea></div>
          <div class="form-group"><label>{{ $t('documentTemplate.ui.content') }}</label><textarea class="form-input" v-model="form.content" rows="5" :placeholder="$t('documentTemplate.ui.contentPlaceholder')"></textarea></div>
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
import { useDataStore } from '@/stores/data'
import { useI18n } from 'vue-i18n'

const { t } = useI18n()
const store = useDataStore()
const templates = ref([])
const loading = ref(false)
const search = ref('')
const filterCategory = ref('')
const showModal = ref(false)
const editing = ref(false)
const form = ref({})

const filteredTemplates = computed(() => {
  let list = templates.value
  if (filterCategory.value) list = list.filter(template => template.category === filterCategory.value)
  if (search.value) list = list.filter(template => template.name.includes(search.value) || (template.description||'').includes(search.value))
  return list
})

function categoryLabel(category) {
  return { proposal: t('documentTemplate.ui.proposal'), plan: t('documentTemplate.ui.plan'), report: t('documentTemplate.ui.report'), checklist: t('documentTemplate.ui.checklist'), presentation: t('documentTemplate.ui.presentation'), other: t('common.other') }[category] || category || '-'
}

function iconFor(c) {
  return { proposal: '📋', plan: '📊', report: '📈', checklist: '✅', presentation: '🖥️' }[c] || '📄'
}

function openCreate() { editing.value = false; form.value = { category: 'report', version: 1 }; showModal.value = true }
function openEdit(template) { editing.value = true; form.value = { ...template }; showModal.value = true }

async function handleSave() {
  if (!form.value.name) return
  if (editing.value) await store.updateDocumentTemplate(form.value.id, form.value)
  else await store.createDocumentTemplate(form.value)
  showModal.value = false
  await load()
}

async function handleDelete(id) {
  if (!confirm(t('common.confirmDelete'))) return
  await store.deleteDocumentTemplate(id)
  await load()
}

async function load() { templates.value = await store.fetchDocumentTemplates() }

onMounted(async () => { loading.value = true; await load(); loading.value = false })
</script>

<style scoped>
.template-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(320px, 1fr)); gap: 16px; }
.template-card { display: flex; gap: 12px; padding: 16px; background: var(--bg-card); border: 1px solid var(--border-color); border-radius: 12px; transition: box-shadow 0.2s; }
.template-card:hover { box-shadow: 0 2px 12px rgba(0,0,0,0.06); }
.template-icon { font-size: 28px; width: 48px; height: 48px; display: flex; align-items: center; justify-content: center; background: var(--bg-secondary); border-radius: 10px; flex-shrink: 0; }
.template-body { flex: 1; min-width: 0; }
.template-name { font-weight: 600; font-size: 14px; margin-bottom: 4px; }
.template-meta { font-size: 11px; color: var(--text-tertiary); margin-bottom: 4px; }
.template-desc { font-size: 12px; color: var(--text-secondary); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.template-actions { display: flex; flex-direction: column; gap: 4px; flex-shrink: 0; }
.form-grid2 { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; }
.search-input { margin-right: 8px; }
.filter-row { margin-bottom: 16px; }
.loading { text-align: center; padding: 60px; color: var(--text-tertiary); }
.empty-state { text-align: center; color: var(--text-tertiary); padding: 40px; grid-column: 1/-1; }
</style>
