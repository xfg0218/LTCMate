<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ $t('oppAnalytics.title') }}</h1>
        <p class="page-subtitle">{{ $t('oppAnalytics.subtitle') }}</p>
      </div>
      <div class="page-actions">
        <button class="btn btn-outline" @click="load">{{ $t('common.refresh') }}</button>
      </div>
    </div>

    <div v-if="loading" style="text-align:center;padding:40px;color:var(--text-tertiary)">{{ $t('common.loading') }}</div>

    <template v-else>
      <!-- Overview Cards -->
      <div class="workbench-grid">
        <div class="stat-card">
          <div class="stat-label">{{ $t('oppAnalytics.totalOpps') }}</div>
          <div class="stat-value">{{ data.overview?.totalCount || 0 }}</div>
          <div class="stat-change up">{{ data.overview?.activeCount || 0 }} {{ $t('oppAnalytics.active') }}</div>
        </div>
        <div class="stat-card accent">
          <div class="stat-label">{{ $t('oppAnalytics.overallWinRate') }}</div>
          <div class="stat-value">{{ (data.overview?.overallWinRate || 0).toFixed(1) }}%</div>
          <div class="stat-change" :class="(data.overview?.overallWinRate || 0) >= 50 ? 'up' : 'down'">
            {{ data.overview?.wonCount || 0 }} / {{ (data.overview?.wonCount || 0) + (data.overview?.lostCount || 0) }}
          </div>
        </div>
        <div class="stat-card info">
          <div class="stat-label">{{ $t('oppAnalytics.avgDealSize') }}</div>
          <div class="stat-value">¥{{ formatAmount(data.overview?.avgDealSize || 0) }}</div>
          <div class="stat-change up">{{ $t('oppAnalytics.wonAmount') }} ¥{{ formatAmount(data.overview?.wonAmount || 0) }}</div>
        </div>
        <div class="stat-card danger">
          <div class="stat-label">{{ $t('oppAnalytics.avgCycleDays') }}</div>
          <div class="stat-value">{{ data.overview?.avgCycleDays || 0 }}</div>
          <div class="stat-change down">{{ $t('common.days') }}</div>
        </div>
      </div>

      <!-- Stage Conversion Funnel -->
      <div class="card" style="margin-top:16px">
        <div class="card-header"><h3>{{ $t('oppAnalytics.stageConversion') }}</h3></div>
        <div class="card-body">
          <div class="funnel-chart">
            <div v-for="(s, i) in data.stageConversion" :key="s.stage" class="funnel-row">
              <div class="funnel-label">{{ s.label }}</div>
              <div class="funnel-bar-wrap">
                <div class="funnel-bar" :style="{ width: s.rate + '%', background: getStageColor(i) }">
                  <span class="funnel-value">{{ s.count }}</span>
                </div>
              </div>
              <div class="funnel-rate">{{ s.rate.toFixed(1) }}%</div>
              <div class="funnel-amount">¥{{ formatAmount(s.amount) }}</div>
            </div>
          </div>
        </div>
      </div>

      <!-- Two Column Layout -->
      <div style="display:grid;grid-template-columns:1fr 1fr;gap:16px;margin-top:16px">
        <!-- Lose Reasons -->
        <div class="card">
          <div class="card-header"><h3>{{ $t('oppAnalytics.loseReasons') }}</h3></div>
          <div class="card-body">
            <div class="reason-list">
              <div v-for="r in data.loseReasons" :key="r.reason" class="reason-item">
                <div class="reason-name">{{ r.reason }}</div>
                <div class="reason-bar-wrap">
                  <div class="reason-bar" :style="{ width: reasonBarWidth(r.count) + '%' }"></div>
                </div>
                <div class="reason-count">{{ r.count }}</div>
              </div>
              <div v-if="!data.loseReasons?.length" style="padding:32px;text-align:center;color:var(--text-tertiary)">
                {{ $t('oppAnalytics.noLoseData') }}
              </div>
            </div>
          </div>
        </div>

        <!-- By Industry -->
        <div class="card">
          <div class="card-header"><h3>{{ $t('oppAnalytics.byIndustry') }}</h3></div>
          <div class="card-body">
            <table class="table">
              <thead>
                <tr>
                  <th>{{ $t('oppAnalytics.industry') }}</th>
                  <th>{{ $t('oppAnalytics.won') }}</th>
                  <th>{{ $t('oppAnalytics.lost') }}</th>
                  <th>{{ $t('oppAnalytics.winRate') }}</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="ind in data.byIndustry" :key="ind.name">
                  <td>{{ ind.name }}</td>
                  <td><span class="badge badge-success">{{ ind.won }}</span></td>
                  <td><span class="badge badge-danger">{{ ind.lost }}</span></td>
                  <td>
                    <div class="progress-bar" style="width:60px;display:inline-block;vertical-align:middle">
                      <div class="progress-fill" :style="{ width: ind.winRate + '%' }"></div>
                    </div>
                    <span style="margin-left:8px">{{ ind.winRate.toFixed(0) }}%</span>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>

        <!-- By Region -->
        <div class="card">
          <div class="card-header"><h3>{{ $t('oppAnalytics.byRegion') }}</h3></div>
          <div class="card-body">
            <table class="table">
              <thead>
                <tr>
                  <th>{{ $t('oppAnalytics.region') }}</th>
                  <th>{{ $t('oppAnalytics.won') }}</th>
                  <th>{{ $t('oppAnalytics.lost') }}</th>
                  <th>{{ $t('oppAnalytics.winRate') }}</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="r in data.byRegion" :key="r.name">
                  <td>{{ r.name }}</td>
                  <td><span class="badge badge-success">{{ r.won }}</span></td>
                  <td><span class="badge badge-danger">{{ r.lost }}</span></td>
                  <td>
                    <div class="progress-bar" style="width:60px;display:inline-block;vertical-align:middle">
                      <div class="progress-fill" :style="{ width: r.winRate + '%' }"></div>
                    </div>
                    <span style="margin-left:8px">{{ r.winRate.toFixed(0) }}%</span>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>

        <!-- By Source -->
        <div class="card">
          <div class="card-header"><h3>{{ $t('oppAnalytics.bySource') }}</h3></div>
          <div class="card-body">
            <table class="table">
              <thead>
                <tr>
                  <th>{{ $t('oppAnalytics.source') }}</th>
                  <th>{{ $t('oppAnalytics.won') }}</th>
                  <th>{{ $t('oppAnalytics.lost') }}</th>
                  <th>{{ $t('oppAnalytics.winRate') }}</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="s in data.bySource" :key="s.name">
                  <td>{{ s.name }}</td>
                  <td><span class="badge badge-success">{{ s.won }}</span></td>
                  <td><span class="badge badge-danger">{{ s.lost }}</span></td>
                  <td>
                    <div class="progress-bar" style="width:60px;display:inline-block;vertical-align:middle">
                      <div class="progress-fill" :style="{ width: s.winRate + '%' }"></div>
                    </div>
                    <span style="margin-left:8px">{{ s.winRate.toFixed(0) }}%</span>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { api } from '@/stores/app'
import { useI18n } from 'vue-i18n'

const { t } = useI18n()
const loading = ref(true)
const data = ref({})

async function load() {
  loading.value = true
  try {
    const res = await api.get('/opportunity-analytics')
    data.value = res.data?.data || res.data || {}
  } catch (e) {
    console.error(e)
  } finally {
    loading.value = false
  }
}

function formatAmount(val) {
  if (!val) return '0'
  if (val >= 10000) return (val / 10000).toFixed(1) + t('oppAnalytics.tenThousandUnit')
  return Math.round(val).toLocaleString()
}

function getStageColor(i) {
  const colors = ['#8b5cf6', '#6366f1', '#3b82f6', '#10b981', '#f59e0b', '#ef4444']
  return colors[i % colors.length]
}

function reasonBarWidth(count) {
  const max = Math.max(...(data.value.loseReasons || []).map(r => r.count), 1)
  return Math.round(count / max * 100)
}

onMounted(load)
</script>

<style scoped>
.funnel-chart {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.funnel-row {
  display: grid;
  grid-template-columns: 80px 1fr 60px 100px;
  align-items: center;
  gap: 12px;
}
.funnel-label {
  font-size: 13px;
  color: var(--text-secondary);
}
.funnel-bar-wrap {
  height: 28px;
  background: var(--bg-secondary);
  border-radius: 4px;
  overflow: hidden;
}
.funnel-bar {
  height: 100%;
  display: flex;
  align-items: center;
  justify-content: flex-end;
  padding-right: 8px;
  border-radius: 4px;
  transition: width 0.3s;
}
.funnel-value {
  color: white;
  font-weight: 600;
  font-size: 13px;
}
.funnel-rate {
  font-size: 13px;
  color: var(--text-secondary);
  text-align: right;
}
.funnel-amount {
  font-size: 13px;
  color: var(--text-secondary);
  text-align: right;
}

.reason-list {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
.reason-item {
  display: grid;
  grid-template-columns: 140px 1fr 40px;
  align-items: center;
  gap: 12px;
}
.reason-name {
  font-size: 13px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.reason-bar-wrap {
  height: 16px;
  background: var(--bg-secondary);
  border-radius: 4px;
  overflow: hidden;
}
.reason-bar {
  height: 100%;
  background: linear-gradient(90deg, #ef4444, #f87171);
  border-radius: 4px;
  transition: width 0.3s;
}
.reason-count {
  font-size: 13px;
  font-weight: 600;
  text-align: right;
}
</style>
