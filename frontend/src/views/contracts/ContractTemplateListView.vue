<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ $t('contract.templateMgmtTitle') }}</h1>
        <p class="page-subtitle">{{ $t('contract.templateMgmtSubtitle') }}</p>
      </div>
      <div class="page-actions">
        <button class="btn btn-primary btn-sm" @click="openCreate" v-perm="'contract:edit'">+ {{ $t('contract.addTemplate') }}</button>
      </div>
    </div>

    <div class="stat-cards">
      <div class="stat-card"><span class="stat-num">{{ list.length }}</span><span class="stat-label">{{ $t('contract.totalTemplates') }}</span></div>
      <div class="stat-card"><span class="stat-num">{{ list.filter(x => x.status === 'active').length }}</span><span class="stat-label">{{ $t('contract.activeTemplates') }}</span></div>
      <div class="stat-card"><span class="stat-num">{{ list.filter(x => x.status === 'archived').length }}</span><span class="stat-label">{{ $t('contract.archivedTemplates') }}</span></div>
    </div>

    <div class="filter-bar">
      <input class="form-input" style="width:240px" :placeholder="$t('common.search')" v-model="search" />
      <div class="filter-chips">
        <span v-for="f in filters" :key="f.key" class="chip" :class="{ active: filter === f.key }" @click="filter = f.key">{{ f.label }}</span>
      </div>
    </div>

    <div v-if="loading" style="text-align:center;padding:40px;color:var(--text-tertiary)">{{ $t('common.loading') }}</div>

    <table v-else class="table">
      <thead><tr>
        <th>{{ $t('contract.templateName') }}</th>
        <th>{{ $t('contract.templateCategory') }}</th>
        <th>{{ $t('contract.applicableScenarios') }}</th>
        <th>{{ $t('common.version') }}</th>
        <th>{{ $t('common.status') }}</th>
        <th></th>
      </tr></thead>
      <tbody>
        <tr v-for="t in filtered" :key="t.id">
          <td style="font-weight:600">{{ t.name }}</td>
          <td>{{ t.category || '-' }}</td>
          <td style="max-width:200px;overflow:hidden;text-overflow:ellipsis">{{ t.applicableScenarios || '-' }}</td>
          <td>v{{ t.version || 1 }}</td>
          <td><span class="badge" :class="t.status === 'active' ? 'badge-success' : 'badge-default'">{{ $t(`contract.tplStatus_${t.status}`) || t.status }}</span></td>
          <td>
            <button class="btn-ghost btn-sm" @click="openEdit(t)" v-perm="'contract:edit'">{{ $t('common.edit') }}</button>
            <button class="btn-ghost btn-sm" @click="remove(t)" v-perm="'contract:edit'">{{ $t('common.delete') }}</button>
          </td>
        </tr>
        <tr v-if="!filtered.length"><td colspan="6" style="text-align:center;color:var(--text-tertiary)">{{ $t('contract.noTemplates') }}</td></tr>
      </tbody>
    </table>

    <Teleport to="body">
      <div v-if="showModal" class="modal-overlay" @click.self="showModal = false">
        <div class="modal">
          <div class="modal-header">
            <h2>{{ editing ? $t('common.edit') : $t('contract.addTemplate') }}</h2>
            <button class="btn-ghost" @click="showModal = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="form-group"><label>{{ $t('contract.templateName') }} *</label><input class="form-input" v-model="form.name" /></div>
            <div class="form-row">
              <div class="form-group"><label>{{ $t('contract.templateCategory') }}</label><input class="form-input" v-model="form.category" /></div>
              <div class="form-group"><label>{{ $t('common.status') }}</label>
                <select class="form-input" v-model="form.status">
                  <option value="active">{{ $t('contract.tplStatus_active') }}</option>
                  <option value="archived">{{ $t('contract.tplStatus_archived') }}</option>
                </select>
              </div>
            </div>
            <div class="form-group"><label>{{ $t('contract.applicableScenarios') }}</label><input class="form-input" v-model="form.applicableScenarios" /></div>
            <div class="form-group"><label>{{ $t('contract.templateContent') }}</label><textarea class="form-input" rows="6" v-model="form.templateContent"></textarea></div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-ghost" @click="showModal = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="save" :disabled="saving">{{ $t('common.save') }}</button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { api } from '@/stores/app'
import { useToast } from '@/composables/useToast'
import { useI18n } from 'vue-i18n'

const { t } = useI18n()
const toast = useToast()
const loading = ref(false)
const saving = ref(false)
const list = ref([])
const search = ref('')
const filter = ref('all')
const showModal = ref(false)
const editing = ref(null)
const form = ref({})

const filters = computed(() => [
  { key: 'all', label: t('contract.all') },
  { key: 'active', label: t('contract.tplStatus_active') },
  { key: 'archived', label: t('contract.tplStatus_archived') },
])

const filtered = computed(() => {
  let items = list.value
  if (filter.value !== 'all') items = items.filter(x => x.status === filter.value)
  if (search.value) {
    const q = search.value.toLowerCase()
    items = items.filter(x => (x.name || '').toLowerCase().includes(q) || (x.category || '').toLowerCase().includes(q))
  }
  return items
})

async function load() {
  loading.value = true
  const res = await api.get('/contract-templates')
  list.value = res.data?.data || res.data || []
  loading.value = false
}

function openCreate() {
  editing.value = null
  form.value = { name: '', category: '', applicableScenarios: '', templateContent: '', status: 'active' }
  showModal.value = true
}

function openEdit(t) {
  editing.value = t
  form.value = { ...t }
  showModal.value = true
}

async function save() {
  if (!form.value.name) return
  saving.value = true
  try {
    if (editing.value) {
      await api.put(`/contract-templates/${editing.value.id}`, form.value)
    } else {
      await api.post('/contract-templates', form.value)
    }
    showModal.value = false
    toast.success(t('contract.saved'))
    await load()
  } catch (e) {
    toast.error(e.response?.data?.message || t('contract.saveFailed'))
  }
  saving.value = false
}

async function remove(template) {
  if (!confirm(t('contract.deleteTemplateConfirm', { name: template.name }))) return
  await api.delete(`/contract-templates/${template.id}`)
  toast.success(t('message.deleteSuccess'))
  await load()
}

onMounted(load)
</script>

<style scoped>
.stat-cards { display: flex; gap: 16px; margin-bottom: 16px; }
.stat-card { padding: 16px 24px; background: var(--bg-secondary); border-radius: 8px; display: flex; flex-direction: column; gap: 4px; }
.stat-num { font-size: 24px; font-weight: 700; }
.stat-label { font-size: 12px; color: var(--text-tertiary); }
.filter-bar { display: flex; gap: 12px; align-items: center; margin-bottom: 16px; }
.filter-chips { display: flex; gap: 6px; }
.chip { padding: 4px 12px; border-radius: 16px; font-size: 13px; cursor: pointer; background: var(--bg-secondary); color: var(--text-secondary); }
.chip.active { background: var(--primary-color); color: #fff; }
.form-row { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; }
</style>
