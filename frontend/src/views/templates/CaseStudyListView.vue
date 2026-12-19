<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ $t('caseStudy.title') }}</h1>
        <p class="page-subtitle">{{ $t('caseStudy.subtitle') }}</p>
      </div>
      <div class="page-actions">
        <input class="form-input search-input" v-model="search" :placeholder="$t('common.search')" style="width:200px" />
        <button class="btn btn-ai" @click="handleAIGenerateCase">🤖 {{ $t('ai.aiGenerateCase') }}</button>
        <button class="btn btn-primary" @click="openCreate">{{ $t('common.create') }}</button>
      </div>
    </div>

    <div class="filter-row">
      <select class="form-input" v-model="filterIndustry" style="width:150px">
        <option value="">{{ $t('caseStudy.ui.allIndustries') }}</option>
        <option value="finance">{{ $t('caseStudy.ui.finance') }}</option><option value="government">{{ $t('caseStudy.ui.government') }}</option>
        <option value="healthcare">{{ $t('caseStudy.ui.healthcare') }}</option><option value="education">{{ $t('caseStudy.ui.education') }}</option>
        <option value="manufacturing">{{ $t('caseStudy.ui.manufacturing') }}</option><option value="retail">{{ $t('caseStudy.ui.retail') }}</option>
        <option value="other">{{ $t('common.other') }}</option>
      </select>
      <select class="form-input" v-model="filterType" style="width:150px;margin-left:8px">
        <option value="">{{ $t('caseStudy.ui.allTypes') }}</option>
        <option value="success">{{ $t('caseStudy.success') }}</option><option value="failure">{{ $t('caseStudy.failure') }}</option>
        <option value="innovation">{{ $t('caseStudy.innovation') }}</option>
      </select>
    </div>

    <div v-if="loading" class="loading">{{ $t('common.loading') }}</div>

    <div v-else class="case-grid">
      <div v-for="c in filteredCases" :key="c.id" class="case-card" @click="selected = selected?.id === c.id ? null : c">
        <div class="case-header">
          <span class="case-title">{{ c.title }}</span>
          <div class="case-badges">
            <span class="badge" :class="typeBadge(c.caseType)">{{ typeLabel(c.caseType) }}</span>
            <span class="badge badge-default">{{ industryLabel(c.industry) }}</span>
          </div>
        </div>
        <div class="case-meta">{{ c.customerName || '-' }} | {{ c.projectName || '-' }} | {{ c.year || '-' }}</div>
        <div class="case-summary">{{ (c.summary || '').slice(0, 120) }}</div>

        <!-- Expand -->
        <div v-if="selected?.id === c.id" class="case-detail">
          <div class="case-section"><strong>{{ $t('caseStudy.ui.background') }}: </strong>{{ c.background || '-' }}</div>
          <div class="case-section"><strong>{{ $t('caseStudy.ui.challenge') }}: </strong>{{ c.challenge || '-' }}</div>
          <div class="case-section"><strong>{{ $t('caseStudy.ui.proposal') }}: </strong>{{ c.solution || '-' }}</div>
          <div class="case-section"><strong>{{ $t('caseStudy.ui.result') }}: </strong>{{ c.result || '-' }}</div>
          <div class="case-section"><strong>{{ $t('caseStudy.keyLearnings') }}: </strong>{{ c.keyTakeaways || '-' }}</div>
          <div class="case-actions">
            <button class="btn-ghost btn-sm" @click.stop="openEdit(c)">{{ $t('common.edit') }}</button>
            <button class="btn-ghost btn-sm" @click.stop="handleDelete(c.id)">{{ $t('common.delete') }}</button>
          </div>
        </div>
      </div>
      <div v-if="!filteredCases.length" class="empty-state">{{ $t('caseStudy.noData') }}</div>
    </div>

    <!-- Modal -->
    <div v-if="showModal" class="modal-overlay" @click.self="showModal = false">
      <div class="modal" style="max-width:640px">
        <div class="modal-header"><h2>{{ editing ? $t('caseStudy.edit') : $t('caseStudy.create') }}</h2><button class="btn-ghost" @click="showModal = false">✕</button></div>
        <div class="modal-body">
          <div class="form-group"><label>{{ $t('caseStudy.name') }} *</label><input class="form-input" v-model="form.title" /></div>
          <div class="form-grid2">
            <div class="form-group"><label>{{ $t('caseStudy.industry') }}</label>
              <select class="form-input" v-model="form.industry">
                <option value="finance">{{ $t('caseStudy.ui.finance') }}</option><option value="government">{{ $t('caseStudy.ui.government') }}</option><option value="healthcare">{{ $t('caseStudy.ui.healthcare') }}</option>
                <option value="education">{{ $t('caseStudy.ui.education') }}</option><option value="manufacturing">{{ $t('caseStudy.ui.manufacturing') }}</option><option value="retail">{{ $t('caseStudy.ui.retail') }}</option><option value="other">{{ $t('common.other') }}</option>
              </select>
            </div>
            <div class="form-group"><label>{{ $t('caseStudy.ui.type') }}</label>
              <select class="form-input" v-model="form.caseType">
                <option value="success">{{ $t('caseStudy.success') }}</option><option value="failure">{{ $t('caseStudy.failure') }}</option><option value="innovation">{{ $t('caseStudy.innovation') }}</option>
              </select>
            </div>
            <div class="form-group"><label>{{ $t('caseStudy.ui.customerName') }}</label><input class="form-input" v-model="form.customerName" /></div>
            <div class="form-group"><label>{{ $t('caseStudy.ui.projectName') }}</label><input class="form-input" v-model="form.projectName" /></div>
            <div class="form-group"><label>{{ $t('caseStudy.ui.year') }}</label><input class="form-input" type="number" v-model="form.year" /></div>
          </div>
          <div class="form-group"><label>{{ $t('caseStudy.ui.summary') }}</label><textarea class="form-input" v-model="form.summary" rows="2"></textarea></div>
          <div class="form-group"><label>{{ $t('caseStudy.ui.background') }}</label><textarea class="form-input" v-model="form.background" rows="2"></textarea></div>
          <div class="form-group"><label>{{ $t('caseStudy.ui.challenge') }}</label><textarea class="form-input" v-model="form.challenge" rows="2"></textarea></div>
          <div class="form-group"><label>{{ $t('caseStudy.solution') }}</label><textarea class="form-input" v-model="form.solution" rows="3"></textarea></div>
          <div class="form-group"><label>{{ $t('caseStudy.ui.result') }}</label><textarea class="form-input" v-model="form.result" rows="2"></textarea></div>
          <div class="form-group"><label>{{ $t('caseStudy.keyLearnings') }}</label><textarea class="form-input" v-model="form.keyTakeaways" rows="2"></textarea></div>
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
const cases = ref([])
const loading = ref(false)
const search = ref('')
const filterIndustry = ref('')
const filterType = ref('')
const selected = ref(null)
const showModal = ref(false)
const editing = ref(false)
const form = ref({})

const filteredCases = computed(() => {
  let list = cases.value
  if (filterIndustry.value) list = list.filter(c => c.industry === filterIndustry.value)
  if (filterType.value) list = list.filter(c => c.caseType === filterType.value)
  if (search.value) list = list.filter(c => c.title.includes(search.value) || (c.customerName||'').includes(search.value))
  return list
})

function typeLabel(type) { return { success: t('caseStudy.success'), failure: t('caseStudy.failure'), innovation: t('caseStudy.innovation') }[type] || type }
function typeBadge(type) { return { success: 'badge-success', failure: 'badge-danger', innovation: 'badge-info' }[type] || 'badge-default' }
function industryLabel(industry) {
  return { finance: t('caseStudy.ui.finance'), government: t('caseStudy.ui.government'), healthcare: t('caseStudy.ui.healthcare'), education: t('caseStudy.ui.education'), manufacturing: t('caseStudy.ui.manufacturing'), retail: t('caseStudy.ui.retail'), other: t('common.other') }[industry] || industry || '-'
}

function openCreate() { editing.value = false; form.value = { caseType: 'success', year: new Date().getFullYear() }; showModal.value = true }
function openEdit(c) { editing.value = true; form.value = { ...c }; showModal.value = true }

async function handleSave() {
  if (!form.value.title) return
  if (editing.value) await store.updateCaseStudy(form.value.id, form.value)
  else await store.createCaseStudy(form.value)
  showModal.value = false
  await load()
}

async function handleDelete(id) {
  if (!confirm(t('common.confirmDelete'))) return
  await store.deleteCaseStudy(id)
  await load()
}

async function load() { cases.value = await store.fetchCaseStudies() }

onMounted(async () => { loading.value = true; await load(); loading.value = false })

// ── Sprint12 AI 案例生成 ──
async function handleAIGenerateCase() {
  try {
    const result = await store.aiGenerateCase(null)
    if (result) { await load(); alert(t('caseStudy.ui.aiGenerated')) }
  } catch (e) { alert(t('caseStudy.ui.aiGenerateFailed')) }
}
</script>

<style scoped>
.case-grid { display: flex; flex-direction: column; gap: 12px; }
.case-card { padding: 16px; background: var(--bg-card); border: 1px solid var(--border-color); border-radius: 12px; cursor: pointer; transition: box-shadow 0.2s; }
.case-card:hover { box-shadow: 0 2px 12px rgba(0,0,0,0.06); }
.case-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 6px; }
.case-title { font-weight: 600; font-size: 15px; }
.case-badges { display: flex; gap: 6px; }
.case-meta { font-size: 12px; color: var(--text-tertiary); margin-bottom: 6px; }
.case-summary { font-size: 13px; color: var(--text-secondary); }
.case-detail { margin-top: 12px; padding-top: 12px; border-top: 1px solid var(--border-color); }
.case-section { font-size: 13px; margin-bottom: 6px; line-height: 1.6; }
.case-actions { display: flex; gap: 4px; margin-top: 12px; }
.form-grid2 { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; }
.search-input { margin-right: 8px; }
.filter-row { display: flex; margin-bottom: 16px; }
.loading { text-align: center; padding: 60px; color: var(--text-tertiary); }
.empty-state { text-align: center; color: var(--text-tertiary); padding: 40px; }
</style>
