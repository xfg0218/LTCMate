<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">续约 & 增购 Pipeline</h1>
        <p class="page-subtitle">看板视图 · 续约漏斗与增购管线全景</p>
      </div>
      <div class="page-actions">
        <button class="btn btn-outline" @click="$router.push('/renewals')">返回列表</button>
      </div>
    </div>

    <!-- 统计栏 -->
    <div class="pipeline-stats">
      <div class="stat-card">
        <div class="stat-label">Pipeline 总额</div>
        <div class="stat-value">¥{{ totalPipeline.toLocaleString() }}</div>
      </div>
      <div class="stat-card accent">
        <div class="stat-label">续约赢率</div>
        <div class="stat-value">{{ renewalWinRate }}%</div>
      </div>
      <div class="stat-card">
        <div class="stat-label">平均周期</div>
        <div class="stat-value">{{ avgDealCycle || '-' }} 天</div>
      </div>
      <div class="stat-card" v-for="s in statusCounts" :key="s.key">
        <div class="stat-label">{{ s.label }}</div>
        <div class="stat-value">{{ s.count }}</div>
      </div>
    </div>

    <div v-if="loading" style="text-align:center;padding:40px;color:var(--text-tertiary)">加载中...</div>

    <template v-else>
      <!-- 续约 Pipeline 漏斗 -->
      <div class="section-header">续约 Pipeline</div>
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
                <span class="card-label">到期日</span>
                <span>{{ item.expiryDate || '-' }}</span>
              </div>
              <div class="card-row">
                <span class="card-label">金额</span>
                <span class="card-amount">¥{{ (item.proposedAmount || item.currentAmount || 0).toLocaleString() }}</span>
              </div>
              <div class="card-row">
                <span class="card-label">负责人</span>
                <span>{{ item.ownerName || '-' }}</span>
              </div>
              <div class="card-row">
                <span class="card-label">赢率</span>
                <span class="badge" :class="probBadge(item.winProbability)">{{ item.winProbability ?? 0 }}%</span>
              </div>
            </div>
            <div v-if="!getColumnItems(renewals, col.key).length" class="pipeline-empty">暂无</div>
          </div>
        </div>
      </div>

      <!-- 增购 Pipeline -->
      <div class="section-header" style="margin-top:24px">增购 Pipeline</div>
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
                <span class="card-label">类型</span>
                <span>{{ upsellTypeLabel(item.upsellType) }}</span>
              </div>
              <div class="card-row">
                <span class="card-label">预估金额</span>
                <span class="card-amount">¥{{ (item.estimatedAmount || 0).toLocaleString() }}</span>
              </div>
            </div>
            <div v-if="!getColumnItems(upsells, col.key).length" class="pipeline-empty">暂无</div>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { api } from '@/stores/app'

const loading = ref(false)
const renewals = ref([])
const upsells = ref([])

const renewalColumns = [
  { key: 'identified', label: '已识别' }, { key: 'contacted', label: '已联系' },
  { key: 'quoted', label: '已报价' }, { key: 'negotiating', label: '谈判中' },
  { key: 'terminal', label: '赢单/丢单' },
]
const upsellColumns = [
  { key: 'identified', label: '已识别' }, { key: 'quoted', label: '已报价' },
  { key: 'negotiating', label: '谈判中' }, { key: 'won', label: '赢单' },
]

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
  const labels = { identified: '已识别', contacted: '已联系', quoted: '已报价', negotiating: '谈判中', won: '赢单', lost: '丢单' }
  return Object.entries(labels).map(([key, label]) => ({ key, label, count: renewals.value.filter(r => r.status === key).length }))
})

function healthBadge(score) {
  if (score == null) return 'badge-default'
  if (score > 80) return 'badge-success'
  if (score >= 60) return 'badge-warning'
  return 'badge-danger'
}
function probBadge(p) { return p >= 70 ? 'badge-success' : p >= 40 ? 'badge-warning' : 'badge-danger' }
function upsellStatusLabel(s) { return { identified: '已识别', contacted: '已联系', quoted: '已报价', negotiating: '谈判中', won: '赢单', lost: '丢单' }[s] || s }
function upsellStatusBadge(s) { return { identified: 'badge-default', contacted: 'badge-info', quoted: 'badge-warning', negotiating: 'badge-warning', won: 'badge-success', lost: 'badge-danger' }[s] || 'badge-default' }
function upsellTypeLabel(t) { return { license: 'License 增购', module: '模块追加', capacity: '容量扩容', user: '用户数增加', other: '其他' }[t] || t || '-' }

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
