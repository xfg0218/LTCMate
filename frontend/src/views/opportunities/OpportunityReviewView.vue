<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ $t('oppReview.title') }}</h1>
        <p class="page-subtitle">{{ $t('oppReview.subtitle') }}</p>
      </div>
      <div class="page-actions">
        <button class="btn btn-outline" @click="openForecastModal">{{ $t('oppReview.computeForecast') }}</button>
        <button class="btn btn-primary" @click="openCreateModal">+ {{ $t('oppReview.create') }}</button>
      </div>
    </div>

    <!-- Tabs -->
    <div class="tab-bar">
      <div class="tab-item" :class="{ active: tab === 'reviews' }" @click="tab = 'reviews'">{{ $t('oppReview.reviews') }}</div>
      <div class="tab-item" :class="{ active: tab === 'forecast' }" @click="tab = 'forecast'">{{ $t('oppReview.forecast') }}</div>
    </div>

    <div v-if="loading" style="text-align:center;padding:40px;color:var(--text-tertiary)">{{ $t('common.loading') }}</div>

    <!-- Reviews Tab -->
    <template v-if="tab === 'reviews' && !loading">
      <div class="table-wrap">
        <table class="table">
          <thead>
            <tr>
              <th>{{ $t('oppReview.reviewTitle') }}</th>
              <th>{{ $t('oppReview.period') }}</th>
              <th>{{ $t('oppReview.reviewDate') }}</th>
              <th>{{ $t('oppReview.organizer') }}</th>
              <th>{{ $t('oppReview.oppCount') }}</th>
              <th>{{ $t('oppReview.status') }}</th>
              <th>{{ $t('common.actions') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="rev in reviews" :key="rev.id">
              <td class="table-link" @click="openDetail(rev)">{{ rev.title }}</td>
              <td>{{ rev.period }}</td>
              <td>{{ rev.reviewDate }}</td>
              <td>{{ rev.organizer }}</td>
              <td><span class="badge badge-info">{{ (rev.opportunityIds || []).length }}</span></td>
              <td><span class="badge" :class="statusBadge(rev.status)">{{ $t(`oppReview.status_${rev.status}`) }}</span></td>
              <td>
                <button class="btn btn-sm btn-outline" @click="openDetail(rev)">{{ $t('common.view') }}</button>
                <button class="btn btn-sm btn-ghost" @click="deleteReview(rev)">{{ $t('common.delete') }}</button>
              </td>
            </tr>
            <tr v-if="!reviews.length"><td colspan="7" style="text-align:center;color:var(--text-tertiary)">{{ $t('oppReview.noReviews') }}</td></tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- Forecast Tab -->
    <template v-if="tab === 'forecast' && !loading">
      <div class="contract-summary" style="margin-bottom:16px">
        <div class="stat-card">
          <div class="stat-label">{{ $t('oppReview.pipelineAmount') }}</div>
          <div class="stat-value">¥{{ formatAmount(currentForecast.pipelineAmount) }}</div>
        </div>
        <div class="stat-card accent">
          <div class="stat-label">{{ $t('oppReview.weightedAmount') }}</div>
          <div class="stat-value">¥{{ formatAmount(currentForecast.weightedAmount) }}</div>
        </div>
        <div class="stat-card info">
          <div class="stat-label">{{ $t('oppReview.commitAmount') }}</div>
          <div class="stat-value">¥{{ formatAmount(currentForecast.commitAmount) }}</div>
        </div>
        <div class="stat-card danger">
          <div class="stat-label">{{ $t('oppReview.closedAmount') }}</div>
          <div class="stat-value">¥{{ formatAmount(currentForecast.closedAmount) }}</div>
        </div>
      </div>

      <div class="card">
        <div class="card-header">
          <h3>{{ $t('oppReview.forecastHistory') }}</h3>
          <button class="btn btn-sm btn-outline" @click="saveForecast">{{ $t('oppReview.saveForecast') }}</button>
        </div>
        <div class="card-body">
          <table class="table">
            <thead>
              <tr>
                <th>{{ $t('oppReview.period') }}</th>
                <th>{{ $t('oppReview.pipelineAmount') }}</th>
                <th>{{ $t('oppReview.weightedAmount') }}</th>
                <th>{{ $t('oppReview.commitAmount') }}</th>
                <th>{{ $t('oppReview.closedAmount') }}</th>
                <th>{{ $t('oppReview.targetAmount') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="fc in forecasts" :key="fc.id">
                <td>{{ fc.period }}</td>
                <td>¥{{ formatAmount(fc.pipelineAmount) }}</td>
                <td>¥{{ formatAmount(fc.weightedAmount) }}</td>
                <td>¥{{ formatAmount(fc.commitAmount) }}</td>
                <td>¥{{ formatAmount(fc.closedAmount) }}</td>
                <td>¥{{ formatAmount(fc.targetAmount) }}</td>
              </tr>
              <tr v-if="!forecasts.length"><td colspan="6" style="text-align:center;color:var(--text-tertiary)">{{ $t('oppReview.noForecasts') }}</td></tr>
            </tbody>
          </table>
        </div>
      </div>
    </template>

    <!-- Create/Edit Review Modal -->
    <div v-if="modal.show" class="modal-overlay" @click.self="modal.show = false">
      <div class="modal" style="width:640px">
        <div class="modal-header">
          <h3>{{ modal.isEdit ? $t('oppReview.edit') : $t('oppReview.create') }}</h3>
          <button class="modal-close" @click="modal.show = false">×</button>
        </div>
        <div class="modal-body">
          <div class="form-group">
            <label>{{ $t('oppReview.reviewTitle') }} *</label>
            <input v-model="form.title" class="form-input" :placeholder="$t('oppReview.titlePlaceholder')" />
          </div>
          <div style="display:grid;grid-template-columns:1fr 1fr;gap:12px">
            <div class="form-group">
              <label>{{ $t('oppReview.period') }}</label>
              <input v-model="form.period" class="form-input" placeholder="2026-08" />
            </div>
            <div class="form-group">
              <label>{{ $t('oppReview.reviewDate') }}</label>
              <input v-model="form.reviewDate" type="date" class="form-input" />
            </div>
          </div>
          <div class="form-group">
            <label>{{ $t('oppReview.organizer') }}</label>
            <input v-model="form.organizer" class="form-input" />
          </div>
          <div class="form-group">
            <label>{{ $t('oppReview.selectOpps') }}</label>
            <div class="opp-select-list">
              <label v-for="opp in activeOpps" :key="opp.id" class="opp-select-item">
                <input type="checkbox" :value="opp.id" v-model="form.opportunityIds" />
                <span class="opp-select-name">{{ opp.name }}</span>
                <span class="opp-select-amount">¥{{ formatAmount(opp.amount) }}</span>
              </label>
            </div>
          </div>
          <div class="form-group">
            <label>{{ $t('oppReview.status') }}</label>
            <select v-model="form.status" class="form-input">
              <option value="draft">{{ $t('oppReview.status_draft') }}</option>
              <option value="scheduled">{{ $t('oppReview.status_scheduled') }}</option>
              <option value="in_progress">{{ $t('oppReview.status_in_progress') }}</option>
              <option value="completed">{{ $t('oppReview.status_completed') }}</option>
            </select>
          </div>
          <div class="form-group">
            <label>{{ $t('oppReview.summary') }}</label>
            <textarea v-model="form.summary" class="form-input" rows="3"></textarea>
          </div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-outline" @click="modal.show = false">{{ $t('common.cancel') }}</button>
          <button class="btn btn-primary" @click="submitForm">{{ $t('common.confirm') }}</button>
        </div>
      </div>
    </div>

    <!-- Forecast Compute Modal -->
    <div v-if="forecastModal" class="modal-overlay" @click.self="forecastModal = false">
      <div class="modal">
        <div class="modal-header">
          <h3>{{ $t('oppReview.computeForecast') }}</h3>
          <button class="modal-close" @click="forecastModal = false">×</button>
        </div>
        <div class="modal-body">
          <div class="form-group">
            <label>{{ $t('oppReview.period') }}</label>
            <input v-model="forecastPeriod" class="form-input" placeholder="2026-08" />
          </div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-outline" @click="forecastModal = false">{{ $t('common.cancel') }}</button>
          <button class="btn btn-primary" @click="computeForecast">{{ $t('common.confirm') }}</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useDataStore } from '@/stores/data'
import { api } from '@/stores/app'
import { useToast } from '@/composables/useToast'

const { t } = useI18n()
const store = useDataStore()
const toast = useToast()
const loading = ref(false)
const tab = ref('reviews')
const reviews = ref([])
const forecasts = ref([])
const currentForecast = ref({})
const modal = ref({ show: false, isEdit: false, editId: null })
const forecastModal = ref(false)
const forecastPeriod = ref(new Date().toISOString().slice(0, 7))
const form = ref({ title: '', period: '', reviewDate: '', organizer: '', opportunityIds: [], status: 'draft', summary: '' })

const activeOpps = computed(() => store.opportunities.filter(o => !['closed_won', 'closed_lost'].includes(o.stage)))

function statusBadge(s) {
  return { draft: 'badge-default', scheduled: 'badge-info', in_progress: 'badge-warning', completed: 'badge-success', cancelled: 'badge-danger' }[s] || 'badge-default'
}

function formatAmount(val) {
  if (!val) return '0'
  if (val >= 10000) return t('oppReview.tenThousandAmount', { amount: (val / 10000).toFixed(1) })
  return Math.round(val).toLocaleString()
}

async function loadReviews() {
  loading.value = true
  try {
    const res = await api.get('/opportunity-reviews')
    reviews.value = store._unwrap(res) || []
  } catch (e) { console.error(e) }
  loading.value = false
}

async function loadForecasts() {
  loading.value = true
  try {
    const res = await api.get('/revenue-forecasts')
    forecasts.value = store._unwrap(res) || []
    if (forecasts.value.length) currentForecast.value = forecasts.value[0]
  } catch (e) { console.error(e) }
  loading.value = false
}

function openCreateModal() {
  form.value = {
    title: '',
    period: new Date().toISOString().slice(0, 7),
    reviewDate: new Date().toISOString().slice(0, 10),
    organizer: '',
    opportunityIds: [],
    status: 'draft',
    summary: ''
  }
  modal.value = { show: true, isEdit: false, editId: null }
}

function openDetail(rev) {
  form.value = {
    title: rev.title,
    period: rev.period,
    reviewDate: rev.reviewDate,
    organizer: rev.organizer,
    opportunityIds: rev.opportunityIds || [],
    status: rev.status,
    summary: rev.summary || ''
  }
  modal.value = { show: true, isEdit: true, editId: rev.id }
}

async function submitForm() {
  if (!form.value.title) {
    toast.error(t('oppReview.titleRequired'))
    return
  }
  try {
    if (modal.value.isEdit) {
      await api.put(`/opportunity-reviews/${modal.value.editId}`, form.value)
      toast.success(t('oppReview.updated'))
    } else {
      await api.post('/opportunity-reviews', form.value)
      toast.success(t('oppReview.created'))
    }
    modal.value.show = false
    await loadReviews()
  } catch (e) {
    toast.error(t('oppReview.operationFailed'))
  }
}

async function deleteReview(rev) {
  if (!confirm(t('oppReview.deleteConfirm', { title: rev.title }))) return
  try {
    await api.delete(`/opportunity-reviews/${rev.id}`)
    toast.success(t('oppReview.deleted'))
    await loadReviews()
  } catch (e) {
    toast.error(t('oppReview.deleteFailed'))
  }
}

function openForecastModal() {
  forecastModal.value = true
}

async function computeForecast() {
  try {
    const res = await api.post('/revenue-forecasts/compute', { period: forecastPeriod.value })
    currentForecast.value = store._unwrap(res)
    forecastModal.value = false
    toast.success(t('oppReview.forecastComputed'))
  } catch (e) {
    toast.error(t('oppReview.computeFailed'))
  }
}

async function saveForecast() {
  try {
    await api.post('/revenue-forecasts', { ...currentForecast.value, period: forecastPeriod.value })
    toast.success(t('oppReview.forecastSaved'))
    await loadForecasts()
  } catch (e) {
    toast.error(t('oppReview.saveFailed'))
  }
}

onMounted(async () => {
  await store.ensure(['opportunities'])
  await Promise.all([loadReviews(), loadForecasts()])
})

// Reload when tab changes
import { watch } from 'vue'
watch(tab, (newTab) => {
  if (newTab === 'reviews') loadReviews()
  else if (newTab === 'forecast') loadForecasts()
})
</script>

<style scoped>
.tab-bar { display: flex; gap: 4px; margin-bottom: 16px; border-bottom: 1px solid var(--border-color); }
.tab-item { padding: 8px 16px; cursor: pointer; font-size: 14px; color: var(--text-secondary); border-bottom: 2px solid transparent; transition: all .2s; }
.tab-item.active { color: var(--primary-color); border-bottom-color: var(--primary-color); font-weight: 600; }
.tab-item:hover { color: var(--primary-color); }

.opp-select-list {
  max-height: 240px;
  overflow-y: auto;
  border: 1px solid var(--border-color);
  border-radius: 6px;
  padding: 8px;
}
.opp-select-item {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 6px 8px;
  cursor: pointer;
  border-radius: 4px;
}
.opp-select-item:hover {
  background: var(--bg-secondary);
}
.opp-select-name {
  flex: 1;
  font-size: 13px;
}
.opp-select-amount {
  font-size: 12px;
  color: var(--text-tertiary);
}

.modal-overlay { position: fixed; inset: 0; background: rgba(0,0,0,0.5); display: flex; align-items: center; justify-content: center; z-index: 1000; }
.modal { background: var(--bg-primary); border-radius: 12px; width: 480px; max-width: 90vw; max-height: 90vh; overflow-y: auto; }
.modal-header { display: flex; justify-content: space-between; align-items: center; padding: 16px 20px; border-bottom: 1px solid var(--border-color); }
.modal-header h3 { margin: 0; }
.modal-close { background: none; border: none; font-size: 24px; cursor: pointer; color: var(--text-tertiary); }
.modal-body { padding: 20px; }
.modal-footer { display: flex; justify-content: flex-end; gap: 8px; padding: 16px 20px; border-top: 1px solid var(--border-color); }
.form-group { margin-bottom: 16px; }
.form-group label { display: block; margin-bottom: 6px; font-size: 13px; color: var(--text-secondary); }
.form-input { width: 100%; padding: 8px 12px; border: 1px solid var(--border-color); border-radius: 6px; background: var(--bg-primary); color: var(--text-primary); }
</style>
