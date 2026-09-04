<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ $t('sla.title') }}</h1>
        <p class="page-subtitle">{{ $t('sla.subtitle') }}</p>
      </div>
      <div class="page-actions">
        <button class="btn btn-primary" v-perm="'sla:manage'" @click="openModal()">+ {{ $t('sla.addRule') }}</button>
      </div>
    </div>

    <div v-if="loading" style="text-align:center;padding:60px;color:var(--text-tertiary)">
      <div style="font-size:24px;margin-bottom:8px">...</div>
      <div>{{ $t('common.loading') }}</div>
    </div>

    <template v-else>
      <!-- Violation Statistics -->
      <div class="workbench-grid">
        <div class="stat-card">
          <div class="stat-label">{{ $t('sla.totalTickets') }}</div>
          <div class="stat-value">{{ stats.totalTickets || 0 }}</div>
        </div>
        <div class="stat-card danger">
          <div class="stat-label">{{ $t('sla.breachedTickets') }}</div>
          <div class="stat-value">{{ stats.breached || 0 }}</div>
        </div>
        <div class="stat-card accent">
          <div class="stat-label">{{ $t('sla.breachRate') }}</div>
          <div class="stat-value">{{ breachRate }}%</div>
        </div>
        <div class="stat-card info">
          <div class="stat-label">{{ $t('sla.avgResponseTime') }}</div>
          <div class="stat-value">{{ stats.avgResponseMin || '-' }}min</div>
        </div>
      </div>

      <!-- Search & Filter -->
      <div class="customer-filters" style="margin-bottom:12px">
        <div class="search-box">
          <span class="search-icon">&#x2315;</span>
          <input class="form-input" v-model="searchQuery" :placeholder="$t('sla.searchPlaceholder')" />
        </div>
        <div class="filter-chip" :class="{ active: filterPriority === '' }" @click="filterPriority = ''">{{ $t('common.all') }}</div>
        <div class="filter-chip" :class="{ active: filterPriority === 'P0' }" @click="filterPriority = 'P0'">P0</div>
        <div class="filter-chip" :class="{ active: filterPriority === 'P1' }" @click="filterPriority = 'P1'">P1</div>
        <div class="filter-chip" :class="{ active: filterPriority === 'P2' }" @click="filterPriority = 'P2'">P2</div>
        <div class="filter-chip" :class="{ active: filterPriority === 'P3' }" @click="filterPriority = 'P3'">P3</div>
        <span style="width:1px;height:20px;background:var(--border);margin:0 4px"></span>
        <div class="filter-chip" :class="{ active: filterStatus === '' }" @click="filterStatus = ''">{{ $t('sla.allStatus') }}</div>
        <div class="filter-chip" :class="{ active: filterStatus === 'active' }" @click="filterStatus = 'active'">{{ $t('sla.statusActive') }}</div>
        <div class="filter-chip" :class="{ active: filterStatus === 'inactive' }" @click="filterStatus = 'inactive'">{{ $t('sla.statusInactive') }}</div>
      </div>

      <!-- SLA Rules Summary -->
      <div class="sla-summary-row">
        <span class="badge badge-success">{{ configs.filter(c => c.status === 'active').length }}</span> {{ $t('sla.activeRules') }}
        <span style="margin-left:16px">P0 {{ $t('sla.response') }}: <strong>{{ p0Response }}min</strong></span>
        <span style="margin-left:16px">P0 {{ $t('sla.resolution') }}: <strong>{{ p0Resolution }}min</strong></span>
        <span style="margin-left:16px">{{ $t('sla.compliance') }}: <strong>{{ stats.slaCompliancePct || '-' }}%</strong></span>
      </div>

      <div class="table-wrap">
        <table class="table">
          <thead>
            <tr>
              <th>{{ $t('sla.ruleName') }}</th>
              <th>{{ $t('sla.priority') }}</th>
              <th>{{ $t('sla.responseTime') }}</th>
              <th>{{ $t('sla.resolutionTime') }}</th>
              <th>{{ $t('sla.supportHours') }}</th>
              <th>{{ $t('sla.availability') }}</th>
              <th>{{ $t('sla.boundCustomer') }}</th>
              <th>{{ $t('common.status') }}</th>
              <th>{{ $t('common.actions') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="c in filteredConfigs" :key="c.id">
              <td style="font-weight:500;color:var(--ink)">{{ c.name }}</td>
              <td><span class="badge" :class="priorityClass(c.priority)">{{ c.priority || $t('sla.general') }}</span></td>
              <td>{{ c.responseTimeMin || '-' }} min</td>
              <td>{{ c.resolutionTimeMin || '-' }} min</td>
              <td>{{ c.supportHours || '5x8' }}</td>
              <td>{{ c.availabilityPct ? c.availabilityPct + '%' : '-' }}</td>
              <td>{{ c.customerId ? $t('sla.bound') : $t('sla.global') }}</td>
              <td>
                <span class="badge" :class="c.status === 'active' ? 'badge-success' : 'badge-neutral'">
                  {{ c.status === 'active' ? $t('sla.statusActive') : $t('sla.statusInactive') }}
                </span>
              </td>
              <td>
                <button class="btn btn-ghost btn-sm" v-perm="'sla:manage'" @click="openModal(c)" :title="$t('common.edit')">&#x270E;</button>
                <button class="btn btn-ghost btn-sm" v-perm="'sla:manage'" @click="handleDelete(c.id)" :title="$t('common.delete')" style="color:var(--danger,#ef4444)">&#x2715;</button>
              </td>
            </tr>
            <tr v-if="filteredConfigs.length === 0">
              <td colspan="9" style="text-align:center;padding:40px;color:var(--text-tertiary)">
                {{ configs.length === 0 ? $t('sla.emptyHint') : $t('sla.noMatch') }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- Create/Edit Modal -->
    <Teleport to="body">
      <div v-if="showModal" class="modal-overlay" @click.self="showModal = false">
        <div class="modal">
          <div class="modal-header">
            <h2>{{ editingId ? $t('sla.editRule') : $t('sla.addRule') }}</h2>
            <button class="btn-ghost btn-icon" @click="showModal = false">&#x2715;</button>
          </div>
          <div class="modal-body">
            <div class="form-group">
              <label class="form-label form-required">{{ $t('sla.ruleName') }}</label>
              <input class="form-input" v-model="form.name" :placeholder="$t('sla.namePlaceholder')" />
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">{{ $t('sla.priority') }}</label>
                <select class="form-select" v-model="form.priority">
                  <option value="">{{ $t('sla.general') }}</option>
                  <option value="P0">P0 - {{ $t('sla.urgent') }}</option>
                  <option value="P1">P1 - {{ $t('sla.high') }}</option>
                  <option value="P2">P2 - {{ $t('sla.medium') }}</option>
                  <option value="P3">P3 - {{ $t('sla.low') }}</option>
                </select>
              </div>
              <div class="form-group">
                <label class="form-label">{{ $t('sla.supportHours') }}</label>
                <select class="form-select" v-model="form.supportHours">
                  <option value="5x8">5x8 ({{ $t('sla.workdays') }})</option>
                  <option value="7x24">7x24 ({{ $t('sla.always') }})</option>
                </select>
              </div>
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">{{ $t('sla.responseTimeMin') }}</label>
                <input class="form-input" type="number" v-model.number="form.responseTimeMin" placeholder="30" />
              </div>
              <div class="form-group">
                <label class="form-label">{{ $t('sla.resolutionTimeMin') }}</label>
                <input class="form-input" type="number" v-model.number="form.resolutionTimeMin" placeholder="240" />
              </div>
            </div>
            <div class="form-group">
              <label class="form-label">{{ $t('sla.availabilityTarget') }}</label>
              <input class="form-input" type="number" step="0.1" v-model.number="form.availabilityPct" placeholder="99.9" />
            </div>
            <div class="form-group">
              <label class="form-label">{{ $t('sla.status') }}</label>
              <select class="form-select" v-model="form.status">
                <option value="active">{{ $t('sla.statusActive') }}</option>
                <option value="inactive">{{ $t('sla.statusInactive') }}</option>
              </select>
            </div>
            <div class="form-group">
              <label class="form-label">{{ $t('sla.description') }}</label>
              <input class="form-input" v-model="form.description" :placeholder="$t('sla.descPlaceholder')" />
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showModal = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" :disabled="saving" @click="handleSave">
              {{ saving ? $t('common.saving') : $t('common.save') }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { api } from '@/stores/app'
import { useDataStore } from '@/stores/data'
import { useToast } from '@/composables/useToast'

const { t } = useI18n()
const dataStore = useDataStore()
const toast = useToast()
const loading = ref(true)
const saving = ref(false)
const showModal = ref(false)
const editingId = ref(null)
const configs = ref([])
const stats = ref({})

const searchQuery = ref('')
const filterPriority = ref('')
const filterStatus = ref('')

const form = ref({
  name: '', priority: '', responseTimeMin: 30, resolutionTimeMin: 240,
  supportHours: '5x8', availabilityPct: 99.9, status: 'active', description: ''
})

const filteredConfigs = computed(() => {
  let list = configs.value
  if (searchQuery.value) {
    const q = searchQuery.value.toLowerCase()
    list = list.filter(c => (c.name || '').toLowerCase().includes(q) || (c.description || '').toLowerCase().includes(q))
  }
  if (filterPriority.value) {
    list = list.filter(c => (c.priority || '') === filterPriority.value)
  }
  if (filterStatus.value) {
    list = list.filter(c => c.status === filterStatus.value)
  }
  return list
})

const breachRate = computed(() => {
  const total = stats.value.totalTickets || 0
  if (!total) return '0.0'
  return ((stats.value.breached || 0) / total * 100).toFixed(1)
})

const p0Response = computed(() => {
  const p0 = configs.value.find(c => c.priority === 'P0' && c.status === 'active')
  return p0?.responseTimeMin || '-'
})
const p0Resolution = computed(() => {
  const p0 = configs.value.find(c => c.priority === 'P0' && c.status === 'active')
  return p0?.resolutionTimeMin || '-'
})

function priorityClass(p) {
  return { P0: 'badge-danger', P1: 'badge-warning', P2: 'badge-primary', P3: 'badge-neutral' }[p] || 'badge-neutral'
}

function openModal(config) {
  if (config) {
    editingId.value = config.id
    form.value = {
      name: config.name, priority: config.priority || '', responseTimeMin: config.responseTimeMin,
      resolutionTimeMin: config.resolutionTimeMin, supportHours: config.supportHours || '5x8',
      availabilityPct: config.availabilityPct, status: config.status || 'active', description: config.description || ''
    }
  } else {
    editingId.value = null
    form.value = {
      name: '', priority: '', responseTimeMin: 30, resolutionTimeMin: 240,
      supportHours: '5x8', availabilityPct: 99.9, status: 'active', description: ''
    }
  }
  showModal.value = true
}

async function handleSave() {
  if (!form.value.name.trim()) { toast.error(t('sla.nameRequired')); return }
  saving.value = true
  try {
    if (editingId.value) {
      await dataStore.updateSlaConfig(editingId.value, form.value)
      toast.success(t('sla.updated'))
    } else {
      await dataStore.createSlaConfig(form.value)
      toast.success(t('sla.created'))
    }
    showModal.value = false
    await loadData()
  } catch (e) {
    toast.error(e.response?.data?.message || t('common.saveFailed'))
  } finally {
    saving.value = false
  }
}

async function handleDelete(id) {
  if (!confirm(t('sla.confirmDelete'))) return
  try {
    await dataStore.deleteSlaConfig(id)
    toast.success(t('common.deleted'))
    await loadData()
  } catch (e) {
    toast.error(t('common.deleteFailed'))
  }
}

async function loadData() {
  loading.value = true
  try {
    const [configList, statsRes] = await Promise.all([
      dataStore.fetchSLAConfigs(),
      api.get('/support-tickets/stats'),
    ])
    configs.value = Array.isArray(configList) ? configList : []
    stats.value = statsRes.data?.data || statsRes.data || {}
  } catch (e) {
    toast.error(t('common.loadFailed'))
  } finally {
    loading.value = false
  }
}

onMounted(loadData)
</script>

<style scoped>
.modal-overlay { position: fixed; inset: 0; z-index: 1000; background: rgba(0,0,0,0.45); backdrop-filter: blur(4px); display: grid; place-items: center; }
.modal { background: var(--surface); border-radius: var(--radius); width: 520px; max-width: 92vw; max-height: 90vh; overflow-y: auto; box-shadow: 0 20px 60px rgba(0,0,0,0.2); }
.modal-header { display: flex; justify-content: space-between; align-items: center; padding: 20px 24px 0; }
.modal-header h2 { font: var(--text-lg); font-weight: 600; margin: 0; }
.modal-body { padding: 20px 24px; }
.modal-footer { display: flex; justify-content: flex-end; gap: 8px; padding: 0 24px 20px; }
.form-row { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; }
.form-group { margin-bottom: 16px; }
.form-label { display: block; font: var(--text-sm); font-weight: 500; color: var(--text-secondary); margin-bottom: 6px; }
.form-required::after { content: ' *'; color: var(--danger, #ef4444); }
.form-input, .form-select { width: 100%; padding: 8px 12px; border: 1px solid var(--border); border-radius: var(--radius-sm, 6px); font: var(--text-sm); color: var(--ink); background: var(--surface); }
.form-input:focus, .form-select:focus { outline: none; border-color: var(--primary); box-shadow: 0 0 0 3px color-mix(in srgb, var(--primary) 15%, transparent); }

.sla-summary-row { font-size: 13px; color: var(--text-secondary); margin-bottom: 12px; display: flex; align-items: center; gap: 4px; }

.table-wrap { background: var(--surface); border: 1px solid var(--border-light); border-radius: var(--radius); overflow: hidden; }
.table { width: 100%; border-collapse: collapse; }
.table th { text-align: left; padding: 12px 16px; font: var(--text-xs); font-weight: 600; text-transform: uppercase; letter-spacing: 0.05em; color: var(--text-tertiary); border-bottom: 1px solid var(--border-light); background: var(--bg-muted); }
.table td { padding: 12px 16px; font: var(--text-sm); color: var(--text-secondary); border-bottom: 1px solid var(--border-light); }
.table tr:last-child td { border-bottom: none; }
.table tbody tr:hover { background: var(--bg-muted); }

.badge { display: inline-block; padding: 2px 10px; border-radius: 100px; font: var(--text-xs); font-weight: 600; }
.badge-success { background: color-mix(in srgb, var(--success, #10b981) 15%, transparent); color: var(--success, #10b981); }
.badge-danger { background: color-mix(in srgb, var(--danger, #ef4444) 15%, transparent); color: var(--danger, #ef4444); }
.badge-primary { background: color-mix(in srgb, var(--primary) 15%, transparent); color: var(--primary); }
.badge-warning { background: color-mix(in srgb, var(--warning, #f59e0b) 15%, transparent); color: var(--warning, #f59e0b); }
.badge-neutral { background: var(--bg-muted); color: var(--text-tertiary); }
</style>
