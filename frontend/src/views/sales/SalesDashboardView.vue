<template>
  <div class="sda-page">
    <div class="sda-header">
      <h2 class="page-title">{{ t('sales.title') }}</h2>
      <button class="btn btn-primary" @click="showTargetModal = true">{{ t('sales.addTarget') }}</button>
    </div>

    <!-- 统计卡片 -->
    <div class="sda-stats">
      <div class="stat-card" v-for="s in stats" :key="s.key">
        <div class="stat-value" :style="{ color: s.color }">{{ s.value }}</div>
        <div class="stat-label">{{ s.label }}</div>
        <div class="stat-sub" v-if="s.sub">{{ s.sub }}</div>
      </div>
    </div>

    <!-- 排行榜 -->
    <div class="sda-section">
      <h3 class="section-title">🏆 {{ t('sales.ranking') }} <small v-if="period">{{ period }}</small></h3>
      <div class="ranking-list" v-if="ranking.length">
        <div class="rank-item" v-for="(r, i) in ranking" :key="r.id"
             :class="{ 'rank-top3': i < 3 }">
          <span class="rank-badge" :class="'rank-' + (i+1)">{{ i + 1 }}</span>
          <span class="rank-user">{{ r.userId }}</span>
          <span class="rank-bar-bg">
            <span class="rank-bar" :style="{ width: barWidth(r) }"></span>
          </span>
          <span class="rank-amount">¥{{ fmtNumber(r.revenueActual) }}</span>
          <span class="rank-pct" :class="pctClass(r.achievementPct)">
            {{ r.achievementPct ? r.achievementPct.toFixed(0) + '%' : '-' }}
          </span>
        </div>
      </div>
      <div class="empty-state" v-else>{{ t('sales.noTargets') }}</div>
    </div>

    <!-- 目标列表 -->
    <div class="sda-section">
      <h3 class="section-title">📊 {{ t('sales.targets') }}</h3>
      <table class="data-table" v-if="targets.length">
        <thead>
          <tr>
            <th>{{ t('sales.period') }}</th>
            <th>{{ t('sales.periodType') }}</th>
            <th>{{ t('sales.revenueTarget') }}</th>
            <th>{{ t('sales.orderTarget') }}</th>
            <th>{{ t('sales.newCustomerTarget') }}</th>
            <th>{{ t('sales.weight') }}</th>
            <th>{{ t('sales.status') }}</th>
            <th></th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="tgt in targets" :key="tgt.id">
            <td>{{ tgt.period }}</td>
            <td>{{ periodTypeLabel(tgt.periodType) }}</td>
            <td>¥{{ fmtNumber(tgt.revenueTarget) }}</td>
            <td>¥{{ fmtNumber(tgt.orderTarget) }}</td>
            <td>{{ tgt.newCustomerTarget }}</td>
            <td>{{ tgt.weight }}%</td>
            <td><span class="badge badge-blue">{{ targetStatusLabel(tgt.status) }}</span></td>
            <td><button class="btn btn-sm btn-danger" @click="delTarget(tgt.id)">✕</button></td>
          </tr>
        </tbody>
      </table>
      <div class="empty-state" v-else>{{ t('sales.noTargets') }} — {{ t('sales.noTargetsHint') }}</div>
    </div>

    <!-- 目标弹窗 -->
    <div class="modal-overlay" v-if="showTargetModal" @click.self="showTargetModal = false">
      <div class="modal">
        <div class="modal-header">
          <h4>{{ t('sales.addTarget') }}</h4>
          <button class="modal-close" @click="showTargetModal = false">✕</button>
        </div>
        <div class="modal-body">
          <div class="form-row">
            <div class="form-group">
              <label class="form-label">{{ t('sales.periodType') }}</label>
              <select class="form-input" v-model="targetForm.periodType">
                <option value="quarter">{{ t('sales.quarter') }}</option>
                <option value="half_year">{{ t('sales.halfYear') }}</option>
                <option value="year">{{ t('sales.year') }}</option>
              </select>
            </div>
            <div class="form-group">
              <label class="form-label">{{ t('sales.period') }}</label>
              <input class="form-input" v-model="targetForm.period" placeholder="2026-Q3" />
            </div>
          </div>
          <div class="form-row">
            <div class="form-group">
              <label class="form-label">{{ t('sales.revenueTarget') }}</label>
              <input class="form-input" type="number" v-model.number="targetForm.revenueTarget" />
            </div>
            <div class="form-group">
              <label class="form-label">{{ t('sales.orderTarget') }}</label>
              <input class="form-input" type="number" v-model.number="targetForm.orderTarget" />
            </div>
          </div>
          <div class="form-row">
            <div class="form-group">
              <label class="form-label">{{ t('sales.newCustomerTarget') }}</label>
              <input class="form-input" type="number" v-model.number="targetForm.newCustomerTarget" />
            </div>
            <div class="form-group">
              <label class="form-label">{{ t('sales.weight') }}</label>
              <input class="form-input" type="number" v-model.number="targetForm.weight" />
            </div>
          </div>
        </div>
        <div class="modal-footer">
          <button class="btn" @click="showTargetModal = false">{{ t('common.cancel') }}</button>
          <button class="btn btn-primary" @click="saveTarget">{{ t('common.save') }}</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, computed } from 'vue'
import { useI18n } from 'vue-i18n'
import { useDataStore } from '@/stores/data'
import { useToast } from '@/composables/useToast'

const toast = useToast()

const { t } = useI18n()
const store = useDataStore()

const targets = ref([])
const ranking = ref([])
const period = ref('')
const showTargetModal = ref(false)

const targetForm = reactive({
  periodType: 'quarter', period: '2026-Q3',
  revenueTarget: 0, orderTarget: 0, newCustomerTarget: 0, weight: 100
})

const stats = computed(() => {
  const totalRev = ranking.value.reduce((s, r) => s + (r.revenueActual || 0), 0)
  const totalWon = ranking.value.reduce((s, r) => s + (r.wonDealsCount || 0), 0)
  const avgWin = ranking.value.length > 0
    ? ranking.value.reduce((s, r) => s + (r.winRate || 0), 0) / ranking.value.length
    : 0
  return [
    { key: 'rev', label: t('sales.totalRevenue'), value: '¥' + fmtNumber(totalRev), color: '#10b981' },
    { key: 'won', label: t('sales.totalWonDeals'), value: totalWon, color: '#3b82f6' },
    { key: 'winRate', label: t('sales.avgWinRate'), value: avgWin.toFixed(1) + '%', color: '#f59e0b' },
    { key: 'rank', label: t('sales.rankedPeople'), value: ranking.value.length, color: '#8b5cf6' }
  ]
})

function fmtNumber(n) { return (n || 0).toLocaleString('zh-CN', { maximumFractionDigits: 2 }) }

function targetStatusLabel(status) {
  return { active: t('sales.active'), adjusted: t('sales.adjusted'), closed: t('sales.closed') }[status] || status
}

function periodTypeLabel(periodType) {
  return { quarter: t('sales.quarter'), half_year: t('sales.halfYear'), year: t('sales.year') }[periodType] || periodType
}

function barWidth(r) {
  const max = Math.max(...ranking.value.map(x => x.revenueActual || 0), 1)
  return ((r.revenueActual || 0) / max * 60) + '%'
}

function pctClass(pct) {
  if (!pct) return ''
  return pct >= 100 ? 'green' : pct >= 70 ? 'yellow' : 'red'
}

async function loadData() {
  try {
    targets.value = await store.fetchSalesTargets()
    ranking.value = await store.fetchSalesRanking({ periodType: 'quarter' })
    if (targets.value.length) period.value = targets.value[0].period
  } catch (e) {
    console.warn('销售看板数据加载失败:', e)
    toast.error(t('sales.loadFailed'))
  }
}

async function saveTarget() {
  try {
    await store.createSalesTarget({ ...targetForm, userId: '' })
    showTargetModal.value = false
    await loadData()
  } catch (e) {
    console.warn('保存销售目标失败:', e)
    toast.error(t('sales.saveTargetFailed'))
  }
}

async function delTarget(id) {
  await store.deleteSalesTarget(id)
  await loadData()
}

onMounted(loadData)
</script>

<style scoped>
.sda-page { max-width: 1100px; margin: 0 auto; padding: 24px; }
.sda-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 20px; }

.sda-stats { display: grid; grid-template-columns: repeat(4, 1fr); gap: 16px; margin-bottom: 28px; }
.stat-card { background: var(--bg-card); border-radius: 12px; padding: 20px; text-align: center; border: 1px solid var(--border); }
.stat-value { font-size: 28px; font-weight: 700; }
.stat-label { font-size: 13px; color: var(--text-secondary); margin-top: 4px; }
.stat-sub { font-size: 12px; color: var(--text-tertiary); }

.sda-section { background: var(--bg-card); border-radius: 12px; padding: 20px; margin-bottom: 20px; border: 1px solid var(--border); }
.section-title { font-size: 16px; font-weight: 600; margin-bottom: 16px; color: var(--text-primary); }
.section-title small { font-size: 13px; color: var(--text-tertiary); font-weight: normal; margin-left: 8px; }

.ranking-list { display: flex; flex-direction: column; gap: 8px; }
.rank-item { display: flex; align-items: center; gap: 12px; padding: 10px 12px; border-radius: 8px; background: var(--bg-secondary); }
.rank-item.rank-top3 { background: linear-gradient(135deg, #fef3c7, #fde68a); }
.rank-badge { width: 28px; height: 28px; border-radius: 50%; display: flex; align-items: center; justify-content: center; font-weight: 700; font-size: 14px; color: #fff; background: #9ca3af; flex-shrink: 0; }
.rank-1 { background: #f59e0b; }
.rank-2 { background: #8b5cf6; }
.rank-3 { background: #06b6d4; }
.rank-user { min-width: 80px; font-weight: 500; }
.rank-bar-bg { flex: 1; height: 8px; background: var(--border); border-radius: 4px; overflow: hidden; }
.rank-bar { height: 100%; background: linear-gradient(90deg, #3b82f6, #10b981); border-radius: 4px; transition: width 0.5s ease; }
.rank-amount { font-weight: 600; min-width: 100px; text-align: right; }
.rank-pct { font-size: 13px; min-width: 50px; text-align: center; font-weight: 600; }
.rank-pct.green { color: #10b981; }
.rank-pct.yellow { color: #f59e0b; }
.rank-pct.red { color: #ef4444; }

.empty-state { text-align: center; padding: 40px 20px; color: var(--text-tertiary); font-size: 14px; }

@media (max-width: 768px) {
  .sda-stats { grid-template-columns: repeat(2, 1fr); }
}
</style>
