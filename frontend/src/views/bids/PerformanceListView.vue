<template>
  <div class="page-view">
    <PageHeader :title="$t('bid.performanceRecords')" :subtitle="$t('bid.performanceSubtitle')">
      <button class="btn btn-primary btn-sm" @click="openModal()">+ {{ $t('bid.addPerformance') }}</button>
    </PageHeader>

    <div class="stat-row">
      <div class="stat-card"><div class="stat-label">{{ $t('bid.perfTotal') }}</div><div class="stat-value">{{ records.length }}</div></div>
      <div class="stat-card"><div class="stat-label">{{ $t('bid.perfVerified') }}</div><div class="stat-value">{{ records.filter(r => r.status === 'verified').length }}</div></div>
      <div class="stat-card"><div class="stat-label">{{ $t('bid.perfTotalAmount') }}</div><div class="stat-value">¥{{ totalAmount.toLocaleString() }}</div></div>
    </div>

    <div class="filter-bar">
      <input class="form-input" style="max-width:240px" :placeholder="$t('common.search')" v-model="keyword" @input="load" />
      <select class="form-input" style="max-width:140px" v-model="filterIndustry" @change="load">
        <option value="">{{ $t('bid.allIndustries') }}</option>
        <option v-for="ind in industries" :key="ind.value" :value="ind.value">{{ ind.label }}</option>
      </select>
      <select class="form-input" style="max-width:140px" v-model="filterRegion" @change="load">
        <option value="">{{ $t('bid.allRegions') }}</option>
        <option v-for="r in regions" :key="r.value" :value="r.value">{{ r.label }}</option>
      </select>
    </div>

    <table class="table">
      <thead><tr>
        <th>{{ $t('bid.projectName') }}</th><th>{{ $t('bid.customerName') }}</th>
        <th>{{ $t('bid.industry') }}</th><th>{{ $t('bid.region') }}</th>
        <th>{{ $t('bid.contractAmount') }}</th><th>{{ $t('bid.signDate') }}</th>
        <th>{{ $t('common.status') }}</th><th></th>
      </tr></thead>
      <tbody>
        <tr v-for="r in records" :key="r.id">
          <td style="max-width:200px">{{ r.projectName }}</td>
          <td>{{ r.customerName || '-' }}</td>
          <td>{{ industryLabel(r.industry) }}</td>
          <td>{{ regionLabel(r.region) }}</td>
          <td style="font-weight:600">¥{{ (r.contractAmount || 0).toLocaleString() }}</td>
          <td>{{ (r.signDate || '-').slice(0, 10) }}</td>
          <td>
            <span class="badge" :class="r.status === 'verified' ? 'badge-success' : r.status === 'archived' ? 'badge-default' : 'badge-warning'">
              {{ $t(`bid.perfStatus_${r.status}`) || r.status }}
            </span>
          </td>
          <td>
            <button v-if="r.status === 'draft'" class="btn-ghost btn-sm" @click="verify(r)">{{ $t('bid.verify') }}</button>
            <button class="btn-ghost btn-sm" @click="openModal(r)">✎</button>
            <button class="btn-ghost btn-sm" @click="handleDelete(r)">✕</button>
          </td>
        </tr>
        <tr v-if="!records.length"><td colspan="8" style="text-align:center;color:var(--text-tertiary)">{{ $t('bid.noPerformance') }}</td></tr>
      </tbody>
    </table>

    <div v-if="showModal" class="modal-overlay" @click.self="showModal = false">
      <div class="modal" style="max-width:640px">
        <div class="modal-header"><h2>{{ form.id ? $t('common.edit') : $t('bid.addPerformance') }}</h2><button class="btn-ghost" @click="showModal = false">✕</button></div>
        <div class="modal-body">
          <div class="form-group"><label>{{ $t('bid.projectName') }} *</label><input class="form-input" v-model="form.projectName" /></div>
          <div class="form-row">
            <div class="form-group"><label>{{ $t('bid.customerName') }}</label><input class="form-input" v-model="form.customerName" /></div>
            <div class="form-group"><label>{{ $t('bid.industry') }}</label><input class="form-input" v-model="form.industry" /></div>
          </div>
          <div class="form-row">
            <div class="form-group"><label>{{ $t('bid.region') }}</label><input class="form-input" v-model="form.region" /></div>
            <div class="form-group"><label>{{ $t('bid.contractAmount') }}</label><input class="form-input" type="number" v-model.number="form.contractAmount" /></div>
          </div>
          <div class="form-row">
            <div class="form-group"><label>{{ $t('bid.signDate') }}</label><input class="form-input" type="date" v-model="form.signDate" /></div>
            <div class="form-group"><label>{{ $t('bid.completionDate') }}</label><input class="form-input" type="date" v-model="form.completionDate" /></div>
          </div>
          <div class="form-group"><label>{{ $t('bid.projectScope') }}</label><textarea class="form-input" rows="2" v-model="form.projectScope"></textarea></div>
          <div class="form-group"><label>{{ $t('bid.techStack') }}</label><input class="form-input" v-model="form.techStack" /></div>
          <div class="form-row">
            <div class="form-group"><label>{{ $t('bid.contactName') }}</label><input class="form-input" v-model="form.contactName" /></div>
            <div class="form-group"><label>{{ $t('bid.contactPhone') }}</label><input class="form-input" v-model="form.contactPhone" /></div>
          </div>
          <div class="form-group"><label>{{ $t('bid.remark') }}</label><textarea class="form-input" rows="2" v-model="form.remark"></textarea></div>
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
import { api } from '@/stores/app'
import { useToast } from '@/composables/useToast'
import PageHeader from '@/components/common/PageHeader.vue'
import { useI18n } from 'vue-i18n'

const { t } = useI18n()
const toast = useToast()
const records = ref([])
const keyword = ref('')
const filterIndustry = ref('')
const filterRegion = ref('')
const showModal = ref(false)
const form = ref({})

const industries = computed(() => ['government', 'finance', 'telecom', 'energy', 'manufacturing', 'education', 'medical', 'other'].map(value => ({ value, label: t(`bid.industry_${value}`) })))
// Region values are persisted business data; only their labels are translated.
const regions = computed(() => [
  { value: '华东', label: t('bid.region_east') },
  { value: '华南', label: t('bid.region_south') },
  { value: '华北', label: t('bid.region_north') },
  { value: '华中', label: t('bid.region_central') },
  { value: '西南', label: t('bid.region_southwest') },
  { value: '西北', label: t('bid.region_northwest') },
  { value: '东北', label: t('bid.region_northeast') },
])
function industryLabel(value) { return industries.value.find(option => option.value === value)?.label || value || '-' }
function regionLabel(value) { return regions.value.find(option => option.value === value)?.label || value || '-' }

const totalAmount = computed(() => records.value.reduce((s, r) => s + (r.contractAmount || 0), 0))

async function load() {
  const params = new URLSearchParams()
  if (keyword.value) params.set('keyword', keyword.value)
  if (filterIndustry.value) params.set('industry', filterIndustry.value)
  if (filterRegion.value) params.set('region', filterRegion.value)
  const res = await api.get(`/performance-records?${params}`)
  records.value = res.data?.data || res.data || []
}

function openModal(r) {
  form.value = r ? { ...r } : { contractAmount: 0 }
  showModal.value = true
}

async function handleSave() {
  if (!form.value.projectName) return toast.error(t('bid.projectNameRequired'))
  if (form.value.id) {
    const { id, createdAt, updatedAt, ...u } = form.value
    await api.put(`/performance-records/${id}`, u)
  } else {
    await api.post('/performance-records', form.value)
  }
  showModal.value = false
  toast.success(t('bid.saved'))
  await load()
}

async function verify(r) {
  await api.post(`/performance-records/${r.id}/verify`)
  toast.success(t('bid.verified'))
  await load()
}

async function handleDelete(r) {
  if (!confirm(t('bid.deletePerformanceConfirm', { name: r.projectName }))) return
  await api.delete(`/performance-records/${r.id}`)
  toast.success(t('message.deleteSuccess'))
  await load()
}

onMounted(load)
</script>

<style scoped>
.stat-row { display: flex; gap: 16px; margin-bottom: 16px; }
.stat-card { flex: 1; padding: 16px; background: var(--bg-secondary); border-radius: 8px; }
.stat-label { font-size: 12px; color: var(--text-tertiary); }
.stat-value { font-size: 22px; font-weight: 700; margin-top: 4px; }
.filter-bar { display: flex; gap: 8px; margin-bottom: 16px; }
.form-row { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; }
</style>
