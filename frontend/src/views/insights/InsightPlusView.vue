<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ $t('insightPlus.title') }}</h1>
        <p class="page-subtitle">{{ $t('insightPlus.subtitle') }}</p>
      </div>
      <div class="page-actions">
        <button class="btn btn-outline" @click="loadAll">{{ $t('common.refresh') }}</button>
      </div>
    </div>

    <!-- Tabs -->
    <div class="tab-bar">
      <div class="tab-item" :class="{ active: tab === 'channel' }" @click="tab = 'channel'">{{ $t('insightPlus.channelROI') }}</div>
      <div class="tab-item" :class="{ active: tab === 'presales' }" @click="tab = 'presales'">{{ $t('insightPlus.presalesEff') }}</div>
    </div>

    <div v-if="loading" style="text-align:center;padding:40px;color:var(--text-tertiary)">{{ $t('common.loading') }}</div>

    <!-- Channel ROI Tab -->
    <template v-if="tab === 'channel' && !loading">
      <div class="workbench-grid">
        <div class="stat-card">
          <div class="stat-label">{{ $t('insightPlus.totalLeads') }}</div>
          <div class="stat-value">{{ channelData.totalLeads || 0 }}</div>
        </div>
        <div class="stat-card accent">
          <div class="stat-label">{{ $t('insightPlus.totalOpps') }}</div>
          <div class="stat-value">{{ channelData.totalOpps || 0 }}</div>
        </div>
        <div class="stat-card info">
          <div class="stat-label">{{ $t('insightPlus.bestChannel') }}</div>
          <div class="stat-value">{{ bestChannel?.channel || '-' }}</div>
          <div class="stat-change up">¥{{ formatAmount(bestChannel?.wonAmount || 0) }}</div>
        </div>
        <div class="stat-card danger">
          <div class="stat-label">{{ $t('insightPlus.totalWonAmount') }}</div>
          <div class="stat-value">¥{{ formatAmount(totalWonAmount) }}</div>
        </div>
      </div>

      <div class="card" style="margin-top:16px">
        <div class="card-header"><h3>{{ $t('insightPlus.channelROI') }}</h3></div>
        <div class="card-body">
          <div class="table-wrap">
            <table class="table">
              <thead>
                <tr>
                  <th>{{ $t('insightPlus.channel') }}</th>
                  <th>{{ $t('insightPlus.leads') }}</th>
                  <th>{{ $t('insightPlus.opps') }}</th>
                  <th>{{ $t('insightPlus.convRate') }}</th>
                  <th>{{ $t('insightPlus.wonDeals') }}</th>
                  <th>{{ $t('insightPlus.winRate') }}</th>
                  <th>{{ $t('insightPlus.totalAmount') }}</th>
                  <th>{{ $t('insightPlus.wonAmount') }}</th>
                  <th>{{ $t('insightPlus.roi') }}</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="c in channelData.channels" :key="c.channel">
                  <td><span class="badge badge-info">{{ c.channel }}</span></td>
                  <td>{{ c.leadCount }}</td>
                  <td>{{ c.oppCount }}</td>
                  <td>
                    <div class="progress-bar" style="width:60px;display:inline-block;vertical-align:middle">
                      <div class="progress-fill" :style="{ width: c.conversionRate + '%' }"></div>
                    </div>
                    <span style="margin-left:6px">{{ c.conversionRate.toFixed(1) }}%</span>
                  </td>
                  <td>{{ c.wonCount }}</td>
                  <td>
                    <div class="progress-bar" style="width:60px;display:inline-block;vertical-align:middle">
                      <div class="progress-fill success" :style="{ width: c.winRate + '%' }"></div>
                    </div>
                    <span style="margin-left:6px">{{ c.winRate.toFixed(1) }}%</span>
                  </td>
                  <td>¥{{ formatAmount(c.totalAmount) }}</td>
                  <td><strong>¥{{ formatAmount(c.wonAmount) }}</strong></td>
                  <td>
                    <span class="badge" :class="roiBadge(c.roi)">¥{{ formatAmount(c.roi) }}/{{ $t('insightPlus.perLead') }}</span>
                  </td>
                </tr>
                <tr v-if="!channelData.channels?.length">
                  <td colspan="9" style="text-align:center;color:var(--text-tertiary)">{{ $t('insightPlus.noData') }}</td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>
    </template>

    <!-- Presales Efficiency Tab -->
    <template v-if="tab === 'presales' && !loading">
      <div class="workbench-grid">
        <div class="stat-card">
          <div class="stat-label">{{ $t('insightPlus.totalTasks') }}</div>
          <div class="stat-value">{{ presalesData.totalTasks || 0 }}</div>
          <div class="stat-change up">{{ presalesData.completedTasks || 0 }} {{ $t('insightPlus.completed') }}</div>
        </div>
        <div class="stat-card accent">
          <div class="stat-label">{{ $t('insightPlus.completionRate') }}</div>
          <div class="stat-value">{{ (presalesData.completionRate || 0).toFixed(1) }}%</div>
          <div class="stat-change" :class="(presalesData.completionRate || 0) >= 70 ? 'up' : 'down'">{{ $t('insightPlus.target') }} 70%</div>
        </div>
        <div class="stat-card info">
          <div class="stat-label">{{ $t('insightPlus.totalHours') }}</div>
          <div class="stat-value">{{ (presalesData.totalHours || 0).toFixed(1) }}h</div>
          <div class="stat-change up">{{ $t('insightPlus.avgPerTask') }} {{ (presalesData.avgHoursPerTask || 0).toFixed(1) }}h</div>
        </div>
        <div class="stat-card danger">
          <div class="stat-label">{{ $t('insightPlus.pendingTasks') }}</div>
          <div class="stat-value">{{ presalesData.pendingTasks || 0 }}</div>
          <div class="stat-change down">{{ $t('insightPlus.needsAction') }}</div>
        </div>
      </div>

      <div style="display:grid;grid-template-columns:1fr 1fr;gap:16px;margin-top:16px">
        <div class="card">
          <div class="card-header"><h3>{{ $t('insightPlus.tasksByType') }}</h3></div>
          <div class="card-body">
            <div class="bar-list">
              <div v-for="item in presalesData.tasksByType" :key="item.key" class="bar-item">
                <div class="bar-label">{{ typeLabel(item.key) }}</div>
                <div class="bar-wrap">
                  <div class="bar-fill" :style="{ width: barWidth(item.value, presalesData.tasksByType) + '%' }"></div>
                </div>
                <div class="bar-value">{{ item.value }}</div>
              </div>
              <div v-if="!presalesData.tasksByType?.length" style="padding:32px;text-align:center;color:var(--text-tertiary)">
                {{ $t('insightPlus.noData') }}
              </div>
            </div>
          </div>
        </div>

        <div class="card">
          <div class="card-header"><h3>{{ $t('insightPlus.tasksByAssignee') }}</h3></div>
          <div class="card-body">
            <div class="bar-list">
              <div v-for="item in presalesData.tasksByAssignee" :key="item.key" class="bar-item">
                <div class="bar-label">{{ item.key }}</div>
                <div class="bar-wrap">
                  <div class="bar-fill success" :style="{ width: barWidth(item.value, presalesData.tasksByAssignee) + '%' }"></div>
                </div>
                <div class="bar-value">{{ item.value }}</div>
              </div>
              <div v-if="!presalesData.tasksByAssignee?.length" style="padding:32px;text-align:center;color:var(--text-tertiary)">
                {{ $t('insightPlus.noData') }}
              </div>
            </div>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { api } from '@/stores/app'
import { useI18n } from 'vue-i18n'

const { t } = useI18n()
const loading = ref(false)
const tab = ref('channel')
const channelData = ref({})
const presalesData = ref({})

const bestChannel = computed(() => channelData.value.channels?.[0])
const totalWonAmount = computed(() => (channelData.value.channels || []).reduce((s, c) => s + c.wonAmount, 0))

function formatAmount(val) {
  if (!val) return '0'
  if (val >= 10000) return (val / 10000).toFixed(1) + t('insightPlus.tenThousandUnit')
  return Math.round(val).toLocaleString()
}

function roiBadge(roi) {
  if (roi >= 100000) return 'badge-success'
  if (roi >= 50000) return 'badge-info'
  if (roi >= 10000) return 'badge-warning'
  return 'badge-default'
}

function typeLabel(k) {
  const map = {
    solution: t('insightPlus.typeSolution'),
    demo: t('insightPlus.typeDemo'),
    poc: t('insightPlus.typePoc'),
    bid: t('insightPlus.typeBid'),
    tech: t('insightPlus.typeTech'),
    other: t('insightPlus.typeOther'),
  }
  return map[k] || k
}

function barWidth(val, list) {
  const max = Math.max(...(list || []).map(x => x.value), 1)
  return Math.round(val / max * 100)
}

async function loadAll() {
  loading.value = true
  try {
    const [cRes, pRes] = await Promise.all([
      api.get('/insights/channel-roi'),
      api.get('/insights/presales-efficiency')
    ])
    channelData.value = cRes.data?.data || cRes.data || {}
    presalesData.value = pRes.data?.data || pRes.data || {}
  } catch (e) {
    console.error(e)
  } finally {
    loading.value = false
  }
}

onMounted(loadAll)
</script>

<style scoped>
.tab-bar { display: flex; gap: 4px; margin-bottom: 16px; border-bottom: 1px solid var(--border-color); }
.tab-item { padding: 8px 16px; cursor: pointer; font-size: 14px; color: var(--text-secondary); border-bottom: 2px solid transparent; transition: all .2s; }
.tab-item.active { color: var(--primary-color); border-bottom-color: var(--primary-color); font-weight: 600; }

.bar-list { display: flex; flex-direction: column; gap: 8px; }
.bar-item { display: grid; grid-template-columns: 100px 1fr 40px; align-items: center; gap: 12px; }
.bar-label { font-size: 13px; color: var(--text-secondary); }
.bar-wrap { height: 16px; background: var(--bg-secondary); border-radius: 4px; overflow: hidden; }
.bar-fill { height: 100%; background: linear-gradient(90deg, var(--primary-color), var(--primary-light)); border-radius: 4px; transition: width 0.3s; }
.bar-fill.success { background: linear-gradient(90deg, var(--success-color), #34d399); }
.bar-value { font-size: 13px; font-weight: 600; text-align: right; }

.progress-fill.success { background: var(--success-color); }
</style>
