<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ $t('ar.analysisTitle') }}</h1>
        <p class="page-subtitle">{{ $t('ar.analysisSubtitle') }}</p>
      </div>
      <div class="page-actions">
        <button class="btn btn-outline" @click="exportAR">{{ $t('ar.exportLedger') }}</button>
        <button class="btn btn-primary" @click="calculateProvision" :disabled="calculating">
          {{ calculating ? $t('ar.calculating') : $t('ar.runProvision') }}
        </button>
      </div>
    </div>

    <div v-if="loading" style="text-align:center;padding:60px;color:var(--text-tertiary)">
      <div style="font-size:24px;margin-bottom:8px">...</div>
      <div>{{ $t('common.loading') }}</div>
    </div>

    <template v-else>
      <!-- 账龄分布卡片 -->
      <div class="workbench-grid">
        <div class="stat-card" v-for="bucket in agingBuckets" :key="bucket.key">
          <div class="stat-label">{{ bucket.label }}</div>
          <div class="stat-value">¥{{ formatAmount(bucket.amount) }}</div>
          <div class="stat-change" :class="bucket.ratio > 0 ? 'down' : 'up'">
            {{ $t('ar.provisionRatio') }} {{ bucket.ratio }}%
          </div>
        </div>
      </div>

      <!--  tabs -->
      <div class="ar-tabs">
        <button v-for="tk in tabs" :key="tk.key" class="tab-btn" :class="{ active: activeTab === tk.key }"
          @click="activeTab = tk.key">{{ $t(tk.labelKey) }}</button>
      </div>

      <!-- 应收台账 -->
      <div v-if="activeTab === 'ar'" class="table-wrap">
        <div class="filter-bar">
          <input class="form-input" v-model="arSearch" :placeholder="$t('ar.searchArPlaceholder')" style="max-width:300px" />
          <select class="form-select" v-model="arStatusFilter" style="width:auto;min-width:120px">
            <option value="">{{ $t('ar.allStatus') }}</option>
            <option value="pending">{{ $t('ar.stPending') }}</option>
            <option value="overdue">{{ $t('ar.stOverdue') }}</option>
            <option value="paid">{{ $t('ar.stPaid') }}</option>
          </select>
        </div>
        <table class="table">
          <thead>
            <tr>
              <th>{{ $t('ar.customer') }}</th>
              <th>{{ $t('ar.contractNo') }}</th>
              <th>{{ $t('ar.originalAmount') }}</th>
              <th>{{ $t('ar.receivedAmount') }}</th>
              <th>{{ $t('ar.balance') }}</th>
              <th>{{ $t('ar.dueDate') }}</th>
              <th>{{ $t('ar.agingDays') }}</th>
              <th>{{ $t('ar.status') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="ar in filteredAR" :key="ar.id">
              <td>{{ ar.customerName || '-' }}</td>
              <td><span style="font-family:var(--font-mono);font-size:12px">{{ ar.contractNo || '-' }}</span></td>
              <td>¥{{ formatAmount(ar.amount) }}</td>
              <td>¥{{ formatAmount(ar.paidAmount) }}</td>
              <td style="font-weight:600">¥{{ formatAmount(ar.balance) }}</td>
              <td>{{ ar.dueDate || '-' }}</td>
              <td>
                <span :class="{'text-danger': ar.agingDays > 90, 'text-warning': ar.agingDays > 30 && ar.agingDays <= 90}">
                  {{ ar.agingDays || 0 }}
                </span>
              </td>
              <td>
                <span class="badge" :class="arBadgeClass(ar.status)">{{ arStatusLabel(ar.status) }}</span>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- 坏账准备 -->
      <div v-if="activeTab === 'provision'" class="table-wrap">
        <table class="table">
          <thead>
            <tr>
              <th>{{ $t('ar.period') }}</th>
              <th>{{ $t('ar.customer') }}</th>
              <th>{{ $t('ar.bucket') }}</th>
              <th>{{ $t('ar.totalAr') }}</th>
              <th>{{ $t('ar.provisionRatio') }}</th>
              <th>{{ $t('ar.provisionAmount') }}</th>
              <th>{{ $t('ar.status') }}</th>
              <th>{{ $t('common.actions') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="p in provisions" :key="p.id">
              <td>{{ p.period }}</td>
              <td>{{ p.customerName || '-' }}</td>
              <td>{{ bucketLabel(p.agingBucket) }}</td>
              <td>¥{{ formatAmount(p.totalArAmount) }}</td>
              <td>{{ p.provisionRatio }}%</td>
              <td style="font-weight:600;color:var(--danger)">¥{{ formatAmount(p.provisionAmount) }}</td>
              <td>
                <span class="badge" :class="p.status === 'approved' ? 'badge-success' : 'badge-neutral'">
                  {{ p.status === 'approved' ? $t('invoice.approved') : $t('order.draft') }}
                </span>
              </td>
              <td>
                <button v-if="p.status === 'draft'" class="btn btn-ghost btn-sm"
                  @click="approveProvision(p.id)" style="color:var(--success)">{{ $t('ar.approveBtn') }}</button>
              </td>
            </tr>
            <tr v-if="provisions.length === 0">
              <td colspan="8" style="text-align:center;padding:40px;color:var(--text-tertiary)">
                {{ $t('ar.noProvisionsEmpty') }}
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- 账龄趋势 -->
      <div v-if="activeTab === 'trend'" class="table-wrap" style="padding:24px">
        <h3 style="margin-bottom:16px;font:var(--text-lg);font-weight:600">{{ $t('ar.agingOverview') }}</h3>
        <div class="aging-chart">
          <div v-for="bucket in agingBuckets" :key="bucket.key" class="aging-bar-wrap">
            <div class="aging-bar-label">{{ bucket.label }}</div>
            <div class="aging-bar-track">
              <div class="aging-bar-fill" :style="{ width: barWidth(bucket.amount) + '%', background: bucketColor(bucket.key) }"></div>
            </div>
            <div class="aging-bar-value">¥{{ formatAmount(bucket.amount) }}</div>
          </div>
        </div>
      </div>

      <!-- 趋势分析区 -->
      <div v-if="activeTab === 'agingTrend'" class="table-wrap" style="padding:24px">
        <h3 style="margin-bottom:16px;font:var(--text-lg);font-weight:600">{{ $t('ar.monthlyTrend') }}</h3>
        <div v-if="agingTrendData.length" class="trend-chart">
          <div v-for="month in agingTrendData" :key="month.month" class="trend-month">
            <div class="trend-month-label">{{ month.month }}</div>
            <div class="trend-bars">
              <div class="trend-bar-stack">
                <div v-for="bucket in trendBuckets" :key="bucket.key" class="trend-bar-segment"
                  :style="{ height: trendSegmentHeight(month, bucket.key) + 'px', background: bucket.color }"
                  :title="bucket.label + ': ¥' + formatAmount(month[bucket.key] || 0)">
                </div>
              </div>
              <div class="trend-month-total">¥{{ formatAmount(month.total) }}</div>
            </div>
          </div>
        </div>
        <div v-else style="text-align:center;padding:40px;color:var(--text-tertiary)">{{ $t('ar.noTrendData') }}</div>
        <!-- 图例 -->
        <div class="trend-legend">
          <span v-for="bucket in trendBuckets" :key="bucket.key" class="trend-legend-item">
            <span class="trend-legend-color" :style="{ background: bucket.color }"></span>
            {{ bucket.label }}
          </span>
        </div>
      </div>

      <!-- 客户维度 -->
      <div v-if="activeTab === 'customerDim'" class="table-wrap">
        <div class="filter-bar">
          <input class="form-input" v-model="customerDimSearch" :placeholder="$t('ar.searchCustomerPlaceholder')" style="max-width:300px" />
        </div>
        <table class="table">
          <thead>
            <tr>
              <th class="sortable" @click="sortCustomerDim('customer_name')">
                {{ $t('ar.customerName') }} <span v-if="customerDimSort.key === 'customer_name'">{{ customerDimSort.order === 'asc' ? '▲' : '▼' }}</span>
              </th>
              <th class="sortable" @click="sortCustomerDim('total_balance')">
                {{ $t('ar.totalBalance') }} <span v-if="customerDimSort.key === 'total_balance'">{{ customerDimSort.order === 'asc' ? '▲' : '▼' }}</span>
              </th>
              <th class="sortable" @click="sortCustomerDim('avg_aging_days')">
                {{ $t('ar.avgAgingDays') }} <span v-if="customerDimSort.key === 'avg_aging_days'">{{ customerDimSort.order === 'asc' ? '▲' : '▼' }}</span>
              </th>
              <th class="sortable" @click="sortCustomerDim('max_overdue_days')">
                {{ $t('ar.maxOverdueDays') }} <span v-if="customerDimSort.key === 'max_overdue_days'">{{ customerDimSort.order === 'asc' ? '▲' : '▼' }}</span>
              </th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="c in sortedCustomerDim" :key="c.customer_name">
              <td style="font-weight:500">{{ c.customer_name }}</td>
              <td style="font-weight:600">¥{{ formatAmount(c.total_balance) }}</td>
              <td>
                <span :class="{'text-danger': c.avg_aging_days > 90, 'text-warning': c.avg_aging_days > 30 && c.avg_aging_days <= 90}">
                  {{ c.avg_aging_days || 0 }}
                </span>
              </td>
              <td>
                <span :class="{'text-danger': c.max_overdue_days > 90, 'text-warning': c.max_overdue_days > 30 && c.max_overdue_days <= 90}">
                  {{ c.max_overdue_days || 0 }}
                </span>
              </td>
            </tr>
            <tr v-if="!sortedCustomerDim.length">
              <td colspan="4" style="text-align:center;padding:40px;color:var(--text-tertiary)">{{ $t('ar.noCustomerData') }}</td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- 坏账建议 -->
      <div v-if="activeTab === 'badDebtAdvice'" class="table-wrap" style="padding:24px">
        <h3 style="margin-bottom:16px;font:var(--text-lg);font-weight:600">{{ $t('ar.provisionAdviceTitle') }}</h3>
        <div class="stat-cards" style="margin-bottom:20px">
          <div class="stat-card">
            <span class="stat-label">{{ $t('ar.totalAr') }}</span>
            <span class="stat-value">¥{{ formatAmount(badDebtAdvice.totalAR) }}</span>
          </div>
          <div class="stat-card">
            <span class="stat-label">{{ $t('ar.recommended') }}</span>
            <span class="stat-value" style="color:var(--danger)">¥{{ formatAmount(badDebtAdvice.recommendedProvision) }}</span>
          </div>
          <div class="stat-card">
            <span class="stat-label">{{ $t('ar.alreadyProvisioned') }}</span>
            <span class="stat-value">¥{{ formatAmount(badDebtAdvice.alreadyProvisioned) }}</span>
          </div>
          <div class="stat-card">
            <span class="stat-label">{{ $t('ar.gap') }}</span>
            <span class="stat-value" :style="{ color: badDebtAdvice.gap > 0 ? 'var(--danger)' : 'var(--success)' }">
              ¥{{ formatAmount(badDebtAdvice.gap) }}
            </span>
          </div>
        </div>
        <table class="table" style="max-width:600px">
          <thead>
            <tr>
              <th>{{ $t('ar.bucket') }}</th>
              <th>{{ $t('ar.amount') }}</th>
              <th>{{ $t('ar.provisionRatio') }}</th>
              <th>{{ $t('ar.recommended') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="row in badDebtAdviceRows" :key="row.key">
              <td>{{ row.label }}</td>
              <td>¥{{ formatAmount(row.amount) }}</td>
              <td>{{ row.ratio }}%</td>
              <td style="font-weight:600;color:var(--danger)">¥{{ formatAmount(row.provision) }}</td>
            </tr>
          </tbody>
        </table>
      </div>
    </template>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { api } from '@/stores/app'
import { useToast } from '@/composables/useToast'

const { t, locale } = useI18n()
const toast = useToast()
const loading = ref(true)
const calculating = ref(false)
const activeTab = ref('ar')
const arSearch = ref('')
const arStatusFilter = ref('')

const arList = ref([])
const provisions = ref([])
const agingData = ref([])
const agingTrendData = ref([])
const agingByCustomerData = ref([])
const customerDimSearch = ref('')
const customerDimSort = ref({ key: 'total_balance', order: 'desc' })

const tabs = [
  { key: 'ar', labelKey: 'ar.tabAr' },
  { key: 'provision', labelKey: 'ar.tabProvision' },
  { key: 'trend', labelKey: 'ar.tabTrend' },
  { key: 'agingTrend', labelKey: 'ar.tabAgingTrend' },
  { key: 'customerDim', labelKey: 'ar.tabCustomerDim' },
  { key: 'badDebtAdvice', labelKey: 'ar.tabBadDebtAdvice' },
]

const agingBuckets = computed(() => {
  const map = { current: 0, d31_60: 0, d61_90: 0, d91_180: 0, d180_plus: 0 }
  for (const ar of arList.value) {
    if (ar.status === 'paid' || ar.status === 'bad_debt') continue
    const days = ar.agingDays || 0
    if (days > 180) map.d180_plus += (ar.balance || 0)
    else if (days > 90) map.d91_180 += (ar.balance || 0)
    else if (days > 60) map.d61_90 += (ar.balance || 0)
    else if (days > 30) map.d31_60 += (ar.balance || 0)
    else map.current += (ar.balance || 0)
  }
  return [
    { key: 'current', label: t('ar.bucketCurrent30'), amount: map.current, ratio: 0 },
    { key: 'd31_60', label: t('ar.within60'), amount: map.d31_60, ratio: 5 },
    { key: 'd61_90', label: t('ar.within90'), amount: map.d61_90, ratio: 20 },
    { key: 'd91_180', label: t('ar.within180'), amount: map.d91_180, ratio: 50 },
    { key: 'd180_plus', label: t('ar.over180'), amount: map.d180_plus, ratio: 100 },
  ]
})

const filteredAR = computed(() => {
  let result = arList.value
  if (arSearch.value.trim()) {
    const q = arSearch.value.trim().toLowerCase()
    result = result.filter(ar =>
      (ar.customerName || '').toLowerCase().includes(q) ||
      (ar.contractNo || '').toLowerCase().includes(q)
    )
  }
  if (arStatusFilter.value) {
    result = result.filter(ar => ar.status === arStatusFilter.value)
  }
  return result
})

const maxBucketAmount = computed(() => Math.max(...agingBuckets.value.map(b => b.amount), 1))

// 趋势分析 - 账龄桶定义
const trendBuckets = computed(() => [
  { key: 'current', label: t('ar.currentShort'), color: '#10b981' },
  { key: 'within30', label: t('ar.trendWithin30'), color: '#3b82f6' },
  { key: 'within60', label: t('ar.trendWithin60'), color: '#eab308' },
  { key: 'within90', label: t('ar.trendWithin90'), color: '#f97316' },
  { key: 'over90', label: t('ar.over90'), color: '#ef4444' },
  { key: 'over180', label: t('ar.over180'), color: '#8b0000' },
])

// 客户维度排序
const sortedCustomerDim = computed(() => {
  let list = agingByCustomerData.value
  if (customerDimSearch.value.trim()) {
    const q = customerDimSearch.value.trim().toLowerCase()
    list = list.filter(c => (c.customer_name || '').toLowerCase().includes(q))
  }
  const { key, order } = customerDimSort.value
  return [...list].sort((a, b) => {
    const va = a[key] || 0
    const vb = b[key] || 0
    if (typeof va === 'string') return order === 'asc' ? va.localeCompare(vb) : vb.localeCompare(va)
    return order === 'asc' ? va - vb : vb - va
  })
})

function sortCustomerDim(key) {
  if (customerDimSort.value.key === key) {
    customerDimSort.value.order = customerDimSort.value.order === 'asc' ? 'desc' : 'asc'
  } else {
    customerDimSort.value = { key, order: 'desc' }
  }
}

// 趋势柱图高度计算
const maxTrendTotal = computed(() => {
  if (!agingTrendData.value.length) return 1
  return Math.max(...agingTrendData.value.map(m => m.total || 0), 1)
})

function trendSegmentHeight(month, bucketKey) {
  const val = month[bucketKey] || 0
  const total = month.total || 1
  // 最大高度 160px
  return Math.max((val / maxTrendTotal.value) * 160, val > 0 ? 2 : 0)
}

// 坏账建议
const provisionRatios = { current: 1, within30: 5, within60: 15, within90: 30, over90: 60, over180: 100 }

const badDebtAdvice = computed(() => {
  const buckets = agingBuckets.value
  const totalAR = buckets.reduce((s, b) => s + b.amount, 0)
  // 映射到建议比例
  const ratioMap = { current: 1, d31_60: 5, d61_90: 15, d91_180: 30, d180_plus: 100 }
  const recommendedProvision = buckets.reduce((s, b) => s + b.amount * (ratioMap[b.key] || 0) / 100, 0)
  const alreadyProvisioned = provisions.value
    .filter(p => p.status === 'approved')
    .reduce((s, p) => s + (p.provisionAmount || 0), 0)
  return {
    totalAR,
    recommendedProvision,
    alreadyProvisioned,
    gap: recommendedProvision - alreadyProvisioned,
  }
})

const badDebtAdviceRows = computed(() => {
  const ratioMap = { current: 1, d31_60: 5, d61_90: 15, d91_180: 30, d180_plus: 100 }
  const labelMap = { current: t('ar.bucketCurrent30'), d31_60: t('ar.within60'), d61_90: t('ar.within90'), d91_180: t('ar.within180'), d180_plus: t('ar.over180') }
  return agingBuckets.value.map(b => ({
    key: b.key,
    label: labelMap[b.key] || b.key,
    amount: b.amount,
    ratio: ratioMap[b.key] || 0,
    provision: b.amount * (ratioMap[b.key] || 0) / 100,
  }))
})

function barWidth(amount) { return Math.max((amount / maxBucketAmount.value) * 100, amount > 0 ? 2 : 0) }
function bucketColor(key) {
  const colors = { current: 'var(--success)', d31_60: 'var(--primary)', d61_90: 'var(--warning)', d91_180: '#f97316', d180_plus: 'var(--danger)' }
  return colors[key] || 'var(--primary)'
}
function bucketLabel(key) {
  const labels = { current: t('ar.currentShort'), d31_60: t('ar.within60'), d61_90: t('ar.within90'), d91_180: t('ar.within180'), d180_plus: t('ar.over180Plus') }
  return labels[key] || key
}
function arStatusLabel(s) {
  return { pending: t('ar.stPending'), overdue: t('ar.stOverdue'), paid: t('ar.stPaid'), bad_debt: t('ar.stBadDebt') }[s] || s
}
function arBadgeClass(s) {
  return { pending: 'badge-primary', overdue: 'badge-danger', paid: 'badge-success', bad_debt: 'badge-neutral' }[s] || 'badge-neutral'
}
function formatAmount(n) {
  if (!n && n !== 0) return '0'
  if (n >= 10000) return t('ar.bigAmount', { value: locale.value === 'zh-CN' ? (n / 10000).toFixed(1) : Math.round(n).toLocaleString(locale.value) })
  return Number(n).toLocaleString()
}

async function loadData() {
  loading.value = true
  try {
    const [arRes, provRes, trendRes, customerRes] = await Promise.all([
      api.get('/accounts-receivable'),
      api.get('/bad-debt-provisions'),
      api.get('/ar/aging-trend').catch(() => ({ data: { data: [] } })),
      api.get('/ar/aging-by-customer').catch(() => ({ data: { data: [] } })),
    ])
    arList.value = arRes.data.data || []
    provisions.value = provRes.data.data || []
    agingTrendData.value = trendRes.data.data || []
    agingByCustomerData.value = customerRes.data.data || []
  } catch (e) {
    toast.error(t('ar.loadFailed'))
  } finally {
    loading.value = false
  }
}

async function calculateProvision() {
  calculating.value = true
  try {
    const res = await api.post('/bad-debt-provisions/calculate', {})
    toast.success(t('ar.provisionGenerated', { n: res.data.data?.count || 0 }))
    await loadData()
  } catch (e) {
    toast.error(e.response?.data?.message || t('ar.provisionFailed'))
  } finally {
    calculating.value = false
  }
}

async function approveProvision(id) {
  try {
    await api.post(`/bad-debt-provisions/${id}/approve`)
    toast.success(t('ar.approveSuccess'))
    await loadData()
  } catch (e) {
    toast.error(e.response?.data?.message || t('ar.approveFailed'))
  }
}

function exportAR() {
  const rows = [[t('ar.customer'), t('ar.contractNo'), t('ar.originalAmount'), t('ar.receivedAmount'), t('ar.balance'), t('ar.dueDate'), t('ar.agingDays'), t('ar.status')]]
  for (const ar of filteredAR.value) {
    rows.push([ar.customerName || '', ar.contractNo || '', ar.amount || 0, ar.paidAmount || 0, ar.balance || 0, ar.dueDate || '', ar.agingDays || 0, arStatusLabel(ar.status)])
  }
  const csv = '\uFEFF' + rows.map(r => r.join(',')).join('\n')
  const blob = new Blob([csv], { type: 'text/csv;charset=utf-8' })
  const url = URL.createObjectURL(blob)
  const a = document.createElement('a')
  a.href = url
  a.download = `${t('ar.ledgerFile')}_${new Date().toISOString().slice(0, 10)}.csv`
  a.click()
  URL.revokeObjectURL(url)
}

onMounted(loadData)
</script>

<style scoped>
.ar-tabs {
  display: flex;
  gap: 4px;
  margin: 20px 0 16px;
  border-bottom: 1px solid var(--border-light);
}
.tab-btn {
  padding: 8px 20px;
  border: none;
  background: none;
  font: var(--text-sm);
  font-weight: 500;
  color: var(--text-tertiary);
  cursor: pointer;
  border-bottom: 2px solid transparent;
  transition: all 0.15s;
}
.tab-btn.active {
  color: var(--primary);
  border-bottom-color: var(--primary);
}
.tab-btn:hover { color: var(--ink); }

.filter-bar {
  display: flex;
  gap: 12px;
  padding: 16px;
  border-bottom: 1px solid var(--border-light);
}
.table-wrap {
  background: var(--surface);
  border: 1px solid var(--border-light);
  border-radius: var(--radius);
  overflow: hidden;
}
.table { width: 100%; border-collapse: collapse; }
.table th {
  text-align: left;
  padding: 12px 16px;
  font: var(--text-xs);
  font-weight: 600;
  text-transform: uppercase;
  letter-spacing: 0.05em;
  color: var(--text-tertiary);
  border-bottom: 1px solid var(--border-light);
  background: var(--bg-muted);
}
.table td {
  padding: 12px 16px;
  font: var(--text-sm);
  color: var(--text-secondary);
  border-bottom: 1px solid var(--border-light);
}
.table tr:last-child td { border-bottom: none; }
.table tbody tr:hover { background: var(--bg-muted); }

.badge { display: inline-block; padding: 2px 10px; border-radius: 100px; font: var(--text-xs); font-weight: 600; }
.badge-success { background: color-mix(in srgb, var(--success, #10b981) 15%, transparent); color: var(--success, #10b981); }
.badge-danger { background: color-mix(in srgb, var(--danger, #ef4444) 15%, transparent); color: var(--danger, #ef4444); }
.badge-primary { background: color-mix(in srgb, var(--primary) 15%, transparent); color: var(--primary); }
.badge-neutral { background: var(--bg-muted); color: var(--text-tertiary); }

.text-danger { color: var(--danger, #ef4444); font-weight: 600; }
.text-warning { color: var(--warning, #f59e0b); font-weight: 600; }

.aging-chart { display: flex; flex-direction: column; gap: 16px; }
.aging-bar-wrap { display: flex; align-items: center; gap: 12px; }
.aging-bar-label { width: 100px; font: var(--text-sm); color: var(--text-secondary); text-align: right; flex-shrink: 0; }
.aging-bar-track { flex: 1; height: 24px; background: var(--bg-muted); border-radius: 4px; overflow: hidden; }
.aging-bar-fill { height: 100%; border-radius: 4px; transition: width 0.5s ease; min-width: 2px; }
.aging-bar-value { width: 100px; font: var(--text-sm); font-weight: 600; color: var(--ink); flex-shrink: 0; }

/* 趋势分析 */
.trend-chart { display: flex; gap: 12px; align-items: flex-end; padding: 16px 0; overflow-x: auto; }
.trend-month { display: flex; flex-direction: column; align-items: center; min-width: 60px; }
.trend-month-label { font: var(--text-xs); color: var(--text-tertiary); margin-bottom: 8px; }
.trend-bars { display: flex; flex-direction: column; align-items: center; gap: 4px; }
.trend-bar-stack { display: flex; flex-direction: column-reverse; width: 40px; border-radius: 4px; overflow: hidden; }
.trend-bar-segment { width: 100%; min-height: 2px; transition: height 0.3s; }
.trend-month-total { font: var(--text-xs); font-weight: 600; color: var(--ink); margin-top: 4px; }
.trend-legend { display: flex; gap: 16px; flex-wrap: wrap; margin-top: 16px; padding-top: 12px; border-top: 1px solid var(--border-light); }
.trend-legend-item { display: flex; align-items: center; gap: 6px; font: var(--text-xs); color: var(--text-secondary); }
.trend-legend-color { width: 12px; height: 12px; border-radius: 2px; }

/* 客户维度排序 */
.sortable { cursor: pointer; user-select: none; }
.sortable:hover { color: var(--primary); }

/* 统计卡片 */
.stat-cards { display: grid; grid-template-columns: repeat(auto-fit, minmax(180px, 1fr)); gap: 12px; }
.stat-card { background: var(--surface); border: 1px solid var(--border-light); border-radius: var(--radius); padding: 16px; display: flex; flex-direction: column; gap: 4px; }
.stat-label { font: var(--text-xs); color: var(--text-tertiary); }
.stat-value { font-size: 20px; font-weight: 700; color: var(--ink); }
</style>
