<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ tr('renewalPipeline.dashboardTitle') }}</h1>
        <p class="page-subtitle">{{ tr('renewalPipeline.subtitle') }}</p>
      </div>
      <div class="page-actions">
        <button class="btn btn-outline" @click="$router.push('/renewals')">{{ tr('renewalPipeline.backToList') }}</button>
      </div>
    </div>

    <!-- 统计栏 -->
    <div class="pipeline-stats">
      <div class="stat-card">
        <div class="stat-label">{{ tr('renewalPipeline.total') }}</div>
        <div class="stat-value">{{ formatAmount(totalPipeline) }}</div>
      </div>
      <div class="stat-card accent">
        <div class="stat-label">{{ tr('renewalPipeline.renewalWinRate') }}</div>
        <div class="stat-value">{{ tr('renewalPipeline.percentage', { value: renewalWinRate }) }}</div>
      </div>
      <div class="stat-card">
        <div class="stat-label">{{ tr('renewalPipeline.avgCycle') }}</div>
        <div class="stat-value">{{ tr('renewalPipeline.days', { count: avgDealCycle || '-' }) }}</div>
      </div>
      <div class="stat-card" v-for="s in statusCounts" :key="s.key">
        <div class="stat-label">{{ s.label }}</div>
        <div class="stat-value">{{ s.count }}</div>
      </div>
    </div>

    <div v-if="loading" style="text-align:center;padding:40px;color:var(--text-tertiary)">{{ tr('common.loading') }}</div>

    <template v-else>
      <!-- 续约 Pipeline 漏斗 -->
      <div class="section-header">{{ tr('renewalPipeline.renewals') }}</div>
      <div class="pipeline-grid renewal-grid">
        <div v-for="col in renewalColumns" :key="col.key" class="pipeline-column">
          <div class="pipeline-col-header">
            <span>{{ col.label }}</span>
            <span class="col-count">{{ getColumnItems(renewals, col.key).length }}</span>
          </div>
          <div class="pipeline-col-body">
            <div v-for="item in getColumnItems(renewals, col.key)" :key="item.id" class="pipeline-card">
              <div class="card-top">
                <span class="card-customer">{{ item.customerName || (item.customerId ? item.customerId.slice(0, 8) : '-') }}</span>
                <span class="badge" :class="healthBadge(item.healthScore)">{{ item.healthScore ?? '-' }}</span>
              </div>
              <div class="card-row">
                <span class="card-label">{{ tr('renewalPipeline.expiryDate') }}</span>
                <span>{{ item.expiryDate || '-' }}</span>
              </div>
              <div class="card-row">
                <span class="card-label">{{ tr('renewalPipeline.amount') }}</span>
                <span class="card-amount">{{ formatAmount(item.proposedAmount || item.currentAmount || 0) }}</span>
              </div>
              <div class="card-row">
                <span class="card-label">{{ tr('renewalPipeline.owner') }}</span>
                <span>{{ item.ownerName || '-' }}</span>
              </div>
              <div class="card-row">
                <span class="card-label">{{ tr('renewalPipeline.winRate') }}</span>
                <span class="badge" :class="probBadge(item.winProbability)">{{ tr('renewalPipeline.percentage', { value: item.winProbability ?? 0 }) }}</span>
              </div>
            </div>
            <div v-if="!getColumnItems(renewals, col.key).length" class="pipeline-empty">{{ tr('renewalPipeline.empty') }}</div>
          </div>
        </div>
      </div>

      <!-- 增购 Pipeline -->
      <div class="section-header" style="margin-top:24px">{{ tr('renewalPipeline.upsells') }}</div>
      <div class="pipeline-grid upsell-grid">
        <div v-for="col in upsellColumns" :key="col.key" class="pipeline-column">
          <div class="pipeline-col-header">
            <span>{{ col.label }}</span>
            <span class="col-count">{{ getColumnItems(upsells, col.key).length }}</span>
          </div>
          <div class="pipeline-col-body">
            <div v-for="item in getColumnItems(upsells, col.key)" :key="item.id" class="pipeline-card">
              <div class="card-top">
                <span class="card-customer">{{ item.customerName || (item.customerId ? item.customerId.slice(0, 8) : '-') }}</span>
                <span class="badge" :class="upsellStatusBadge(item.status)">{{ upsellStatusLabel(item.status) }}</span>
              </div>
              <div class="card-row">
                <span class="card-label">{{ tr('renewalPipeline.type') }}</span>
                <span>{{ upsellTypeLabel(item.upsellType) }}</span>
              </div>
              <div class="card-row">
                <span class="card-label">{{ tr('renewalPipeline.estimatedAmount') }}</span>
                <span class="card-amount">{{ formatAmount(item.estimatedAmount || 0) }}</span>
              </div>
            </div>
            <div v-if="!getColumnItems(upsells, col.key).length" class="pipeline-empty">{{ tr('renewalPipeline.empty') }}</div>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { api } from '@/stores/app'

const { t: tr, locale } = useI18n()
const loading = ref(false)
const renewals = ref([])
const upsells = ref([])

const renewalColumns = computed(() => [
  { key: 'identified', label: tr('renewalPipeline.status.identified') }, { key: 'contacted', label: tr('renewalPipeline.status.contacted') },
  { key: 'quoted', label: tr('renewalPipeline.status.quoted') }, { key: 'negotiating', label: tr('renewalPipeline.status.negotiating') },
  { key: 'terminal', label: tr('renewalPipeline.terminal') },
])
const upsellColumns = computed(() => [
  { key: 'identified', label: tr('renewalPipeline.status.identified') }, { key: 'quoted', label: tr('renewalPipeline.status.quoted') },
  { key: 'negotiating', label: tr('renewalPipeline.status.negotiating') }, { key: 'won', label: tr('renewalPipeline.status.won') },
])

function formatAmount(value) {
  return tr('renewalPipeline.currencyAmount', { value: value.toLocaleString(locale.value) })
}

function getColumnItems(list, key) {
  if (key === 'terminal') return list.filter(i => i.status === 'won' || i.status === 'lost')
  return list.filter(i => i.status === key)
}

const totalPipeline = computed(() => {
  const rSum = renewals.value.reduce((s, r) => s + (r.proposedAmount || r.currentAmount || 0), 0)
  const uSum = upsells.value.reduce((s, u) => s + (u.estimatedAmount || 0), 0)
  return rSum + uSum
})
const renewalWinRate = computed(() => {
  const total = renewals.value.length
  if (!total) return '0.0'
  return ((renewals.value.filter(r => r.status === 'won').length / total) * 100).toFixed(1)
})
const avgDealCycle = computed(() => {
  const cycles = renewals.value.filter(r => r.dealCycleDays).map(r => r.dealCycleDays)
  return cycles.length ? Math.round(cycles.reduce((a, b) => a + b, 0) / cycles.length) : null
})
const statusCounts = computed(() => {
  const labels = { identified: tr('renewalPipeline.status.identified'), contacted: tr('renewalPipeline.status.contacted'), quoted: tr('renewalPipeline.status.quoted'), negotiating: tr('renewalPipeline.status.negotiating'), won: tr('renewalPipeline.status.won'), lost: tr('renewalPipeline.status.lost') }
  return Object.entries(labels).map(([key, label]) => ({ key, label, count: renewals.value.filter(r => r.status === key).length }))
})

function healthBadge(score) {
  if (score == null) return 'badge-default'
  if (score > 80) return 'badge-success'
  if (score >= 60) return 'badge-warning'
  return 'badge-danger'
}
function probBadge(p) { return p >= 70 ? 'badge-success' : p >= 40 ? 'badge-warning' : 'badge-danger' }
function upsellStatusLabel(s) { return { identified: tr('renewalPipeline.status.identified'), contacted: tr('renewalPipeline.status.contacted'), quoted: tr('renewalPipeline.status.quoted'), negotiating: tr('renewalPipeline.status.negotiating'), won: tr('renewalPipeline.status.won'), lost: tr('renewalPipeline.status.lost') }[s] || s }
function upsellStatusBadge(s) { return { identified: 'badge-default', contacted: 'badge-info', quoted: 'badge-warning', negotiating: 'badge-warning', won: 'badge-success', lost: 'badge-danger' }[s] || 'badge-default' }
function upsellTypeLabel(t) { return { license: tr('renewalPipeline.upsellTypes.license'), module: tr('renewalPipeline.upsellTypes.module'), capacity: tr('renewalPipeline.upsellTypes.capacity'), user: tr('renewalPipeline.upsellTypes.user'), other: tr('renewalPipeline.upsellTypes.other') }[t] || t || '-' }

onMounted(async () => {
  loading.value = true
  try {
    const [rRes, uRes] = await Promise.all([api.get('/renewal-opportunities'), api.get('/upsell-opportunities')])
    renewals.value = rRes.data?.data || rRes.data || []
    upsells.value = uRes.data?.data || uRes.data || []
  } catch (e) { console.error('Pipeline load failed', e) }
  loading.value = false
})
</script>

<style scoped>
.pipeline-stats {
  display: flex; gap: 12px; margin-bottom: 20px; flex-wrap: wrap;
}
.pipeline-stats .stat-card {
  background: var(--bg-card, #fff); border-radius: 8px; padding: 12px 16px;
  box-shadow: 0 1px 3px rgba(0,0,0,.08); min-width: 120px;
}
.stat-label { font-size: 12px; color: var(--text-tertiary); margin-bottom: 4px; }
.stat-value { font-size: 20px; font-weight: 700; }

.section-header {
  font-size: 15px; font-weight: 600; padding-bottom: 8px;
  border-bottom: 2px solid var(--border-color); margin-bottom: 12px;
}

.pipeline-grid {
  display: grid; gap: 12px;
}
.renewal-grid { grid-template-columns: repeat(5, 1fr); }
.upsell-grid { grid-template-columns: repeat(4, 1fr); }

.pipeline-column {
  background: var(--bg-secondary, #f7f8fa); border-radius: 8px; padding: 8px;
  min-height: 160px;
}
.pipeline-col-header {
  display: flex; justify-content: space-between; align-items: center;
  font-size: 13px; font-weight: 600; padding: 4px 8px 8px;
  border-bottom: 1px solid var(--border-color); margin-bottom: 8px;
}
.col-count {
  font-size: 12px; font-weight: 500; color: var(--text-tertiary);
  background: var(--bg-card, #fff); border-radius: 10px; padding: 0 8px;
}
.pipeline-col-body { display: flex; flex-direction: column; gap: 8px; }

.pipeline-card {
  background: var(--bg-card, #fff); border-radius: 8px; padding: 10px 12px;
  box-shadow: 0 1px 3px rgba(0,0,0,.06);
}
.card-top {
  display: flex; justify-content: space-between; align-items: center; margin-bottom: 6px;
}
.card-customer { font-size: 13px; font-weight: 600; }
.card-row {
  display: flex; justify-content: space-between; align-items: center;
  font-size: 12px; color: var(--text-secondary); margin-top: 4px;
}
.card-label { color: var(--text-tertiary); }
.card-amount { font-weight: 600; color: var(--text-primary, #1a1a1a); }
.pipeline-empty {
  text-align: center; color: var(--text-tertiary); font-size: 12px; padding: 20px 0;
}
</style>
