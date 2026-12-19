<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ $t('workbench.director.title') }}</h1>
        <p class="page-subtitle">{{ $t('workbench.subtitle', { name: appStore.userName }) }}</p>
      </div>
      <div class="page-actions">
        <button class="btn btn-outline" @click="$router.push('/insights')">{{ $t('workbench.director.dataInsights') }}</button>
        <button class="btn btn-primary" @click="$router.push('/approvals')">{{ $t('workbench.director.approvalCenter') }}</button>
      </div>
    </div>

    <div v-if="loading" style="text-align:center;padding:60px;color:var(--text-tertiary)">
      <div style="font-size:24px;margin-bottom:8px">...</div>
      <div>{{ $t('common.loading') }}</div>
    </div>

    <template v-else>
      <!-- Stats Row -->
      <div class="workbench-grid">
        <div class="stat-card">
          <div class="stat-label">{{ $t('workbench.director.teamOverview') }}</div>
          <div class="stat-value">{{ $t('workbench.director.teamSizeCount', { n: teamSize }) }}</div>
          <div class="stat-change up">{{ $t('workbench.director.activeSalesCount', { n: activeSales }) }}</div>
        </div>
        <div class="stat-card accent">
          <div class="stat-label">{{ $t('workbench.pipeline') }}</div>
          <div class="stat-value">¥{{ formatAmount(dataStore.weightedPipeline) }}</div>
          <div class="stat-change up">{{ activeOppCount }} {{ $t('workbench.activeOpps') }}</div>
        </div>
        <div class="stat-card info">
          <div class="stat-label">{{ $t('workbench.director.pendingApprovals') }}</div>
          <div class="stat-value">{{ dataStore.pendingApprovals.length }}</div>
          <div class="stat-change down">{{ $t('workbench.needsAction') }}</div>
        </div>
        <div class="stat-card danger">
          <div class="stat-label">{{ $t('workbench.director.paymentAlerts') }}</div>
          <div class="stat-value">{{ paymentAlerts.length }}</div>
          <div class="stat-change down">{{ $t('workbench.director.overduePayments') }}</div>
        </div>
      </div>

      <!-- Main Content -->
      <div class="workbench-main">
        <div>
          <!-- Team Funnel -->
          <div class="workbench-section">
            <div class="workbench-section-title">
              {{ $t('workbench.director.teamFunnel') }}
              <button class="btn-ghost btn-sm" @click="$router.push('/insights')">{{ $t('workbench.director.detailAnalysis') }} →</button>
            </div>
            <div class="card-flat">
              <div class="card-body">
                <div class="funnel-chart">
                  <div v-for="stage in funnelData" :key="stage.name" class="funnel-bar">
                    <div class="funnel-label">{{ stage.name }}</div>
                    <div class="funnel-fill" :style="{ width: stage.percent + '%' }">
                      <span class="funnel-value">{{ stage.count }}</span>
                    </div>
                    <div class="funnel-amount">¥{{ formatAmount(stage.amount) }}</div>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- Performance Ranking -->
          <div class="workbench-section">
            <div class="workbench-section-title">
              {{ $t('workbench.director.performanceRank') }}
              <button class="btn-ghost btn-sm" @click="$router.push('/insights')">{{ $t('common.viewAll') }} →</button>
            </div>
            <div class="card-flat">
              <div class="card-body">
                <table class="table">
                  <thead>
                    <tr>
                      <th>{{ $t('workbench.director.colRank') }}</th>
                      <th>{{ $t('workbench.director.colSales') }}</th>
                      <th>{{ $t('workbench.director.colWonAmount') }}</th>
                      <th>{{ $t('workbench.director.colWonCount') }}</th>
                      <th>{{ $t('workbench.director.colAttainment') }}</th>
                      <th>{{ $t('workbench.director.colTrend') }}</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr v-for="(rep, idx) in performanceRank" :key="rep.id">
                      <td>
                        <span class="rank-badge" :class="{ top: idx < 3 }">{{ idx + 1 }}</span>
                      </td>
                      <td>{{ rep.name }}</td>
                      <td>¥{{ formatAmount(rep.wonAmount) }}</td>
                      <td>{{ rep.wonCount }}</td>
                      <td>
                        <div class="progress-bar" style="width:80px;display:inline-block;vertical-align:middle">
                          <div class="progress-fill" :style="{ width: rep.attainment + '%' }"></div>
                        </div>
                        <span style="margin-left:8px">{{ rep.attainment }}%</span>
                      </td>
                      <td>
                        <span :class="rep.trend >= 0 ? 'trend-up' : 'trend-down'">
                          {{ rep.trend >= 0 ? '↑' : '↓' }} {{ Math.abs(rep.trend) }}%
                        </span>
                      </td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </div>
          </div>
        </div>

        <!-- Right Sidebar -->
        <div>
          <!-- Pending Approvals -->
          <div class="card">
            <div class="card-header">
              <h3>{{ $t('workbench.director.pendingApprovals') }}</h3>
              <span class="badge badge-primary badge-dot">{{ dataStore.pendingApprovals.length }}</span>
            </div>
            <div class="card-body">
              <div class="approval-list-compact">
                <div v-for="item in dataStore.pendingApprovals.slice(0, 5)" :key="item.id" class="approval-item-compact">
                  <div class="approval-info">
                    <div class="approval-title-compact">{{ item.title }}</div>
                    <div class="approval-meta-compact">{{ item.applicantName }} · {{ formatTime(item.createdAt) }}</div>
                  </div>
                  <div class="approval-actions-compact">
                    <button class="btn btn-sm btn-primary" @click="handleApprove(item)" :disabled="processingApproval === item.id">
                      {{ processingApproval === item.id ? '...' : $t('approval.approve') }}
                    </button>
                    <button class="btn btn-sm btn-outline" @click="handleReject(item)" :disabled="processingApproval === item.id">
                      {{ $t('approval.reject') }}
                    </button>
                  </div>
                </div>
                <div v-if="!dataStore.pendingApprovals.length" style="padding:16px;text-align:center;color:var(--text-tertiary)">
                  {{ $t('workbench.director.noPendingApprovals') }}
                </div>
              </div>
              <div v-if="dataStore.pendingApprovals.length > 5" style="text-align:center;margin-top:var(--sp-2)">
                <button class="btn-ghost btn-sm" @click="$router.push('/approvals')">{{ $t('workbench.director.viewAllCount', { n: dataStore.pendingApprovals.length }) }} →</button>
              </div>
            </div>
          </div>

          <!-- Payment Alerts -->
          <div class="card" style="margin-top: var(--sp-4)">
            <div class="card-header">
              <h3>{{ $t('workbench.director.paymentAlerts') }}</h3>
              <span class="badge badge-danger badge-dot">{{ paymentAlerts.length }}</span>
            </div>
            <div class="card-body">
              <div class="alert-list">
                <div v-for="alert in paymentAlerts" :key="alert.id" class="alert-item" @click="$router.push(`/contracts/${alert.contractId}`)">
                  <div class="alert-icon">⚠️</div>
                  <div class="alert-body">
                    <div class="alert-title">{{ alert.customerName }}</div>
                    <div class="alert-desc">{{ $t('workbench.director.overdueDaysAmount', { n: alert.overdueDays }) }} · ¥{{ formatAmount(alert.amount) }}</div>
                  </div>
                  <button class="btn btn-sm btn-outline">{{ $t('workbench.director.collect') }}</button>
                </div>
                <div v-if="!paymentAlerts.length" style="padding:16px;text-align:center;color:var(--text-tertiary)">
                  {{ $t('workbench.director.noPaymentAlerts') }}
                </div>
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
import { useI18n } from 'vue-i18n'
import { useAppStore } from '@/stores/app'
import { useDataStore } from '@/stores/data'
import { useToast } from '@/composables/useToast'

const { t, locale } = useI18n()
const appStore = useAppStore()
const dataStore = useDataStore()
const toast = useToast()
const loading = ref(true)
const processingApproval = ref(null)

const teamSize = computed(() => 12) // Mock
const activeSales = computed(() => 8) // Mock
const activeOppCount = computed(() => dataStore.opportunities.filter(o => !['closed_won', 'closed_lost'].includes(o.stage)).length)

const funnelData = computed(() => {
  const stages = [
    { key: 'discovery', name: t('opportunity.stage_discovery') },
    { key: 'qualification', name: t('opportunity.stage_qualification') },
    { key: 'proposal', name: t('opportunity.stage_proposal') },
    { key: 'negotiation', name: t('opportunity.stage_negotiation') },
    { key: 'closed_won', name: t('opportunity.stage_closed_won') },
  ]
  const maxCount = Math.max(...stages.map(s => dataStore.opportunities.filter(o => o.stage === s.key).length), 1)
  return stages.map(s => {
    const opps = dataStore.opportunities.filter(o => o.stage === s.key)
    return {
      name: s.name,
      count: opps.length,
      amount: opps.reduce((sum, o) => sum + o.amount, 0),
      percent: Math.round(opps.length / maxCount * 100)
    }
  })
})

const performanceRank = computed(() => {
  // Mock data - in real implementation, this would come from an API
  return [
    { id: 1, name: t('workbench.director.demoRep1'), wonAmount: 2500000, wonCount: 5, attainment: 85, trend: 12 },
    { id: 2, name: t('workbench.director.demoRep2'), wonAmount: 2200000, wonCount: 4, attainment: 78, trend: 8 },
    { id: 3, name: t('workbench.director.demoRep3'), wonAmount: 1800000, wonCount: 3, attainment: 65, trend: -3 },
    { id: 4, name: t('workbench.director.demoRep4'), wonAmount: 1500000, wonCount: 3, attainment: 58, trend: 5 },
    { id: 5, name: t('workbench.director.demoRep5'), wonAmount: 1200000, wonCount: 2, attainment: 45, trend: -8 },
  ]
})

const paymentAlerts = computed(() => {
  // Mock data - in real implementation, this would come from an API
  return [
    { id: 1, customerName: t('workbench.director.demoCustomer1'), contractId: 'c1', amount: 500000, overdueDays: 15 },
    { id: 2, customerName: t('workbench.director.demoCustomer2'), contractId: 'c2', amount: 300000, overdueDays: 8 },
  ]
})

onMounted(async () => {
  try {
    await dataStore.ensure(['opportunities', 'approvals'])
  } catch (e) {
    toast.error(t('common.loadFailed'))
  } finally {
    loading.value = false
  }
})

async function handleApprove(item) {
  if (!confirm(t('workbench.director.confirmApprove', { title: item.title }))) return
  processingApproval.value = item.id
  try {
    await dataStore.approveApproval(item.id)
    toast.success(t('approval.approvedMsg'))
  } catch (e) {
    toast.error(t('approval.actionFailed'))
  } finally {
    processingApproval.value = null
  }
}

async function handleReject(item) {
  if (!confirm(t('workbench.director.confirmReject', { title: item.title }))) return
  processingApproval.value = item.id
  try {
    await dataStore.rejectApproval(item.id)
    toast.success(t('approval.rejectedMsg'))
  } catch (e) {
    toast.error(t('approval.actionFailed'))
  } finally {
    processingApproval.value = null
  }
}

function formatAmount(val) {
  if (val >= 10000) {
    return String(locale.value).startsWith('zh')
      ? (val / 10000).toFixed(1) + t('workbench.exec.unitWan')
      : (val / 1000).toFixed(0) + 'K'
  }
  return Math.round(val).toLocaleString()
}

function formatTime(ts) {
  if (!ts) return ''
  const d = new Date(ts)
  const now = new Date()
  const diff = now - d
  if (diff < 3600000) return t('workbench.admin.minsAgo', { n: Math.ceil(diff / 60000) })
  if (diff < 86400000) return t('workbench.admin.hoursAgo', { n: Math.ceil(diff / 3600000) })
  return d.toLocaleDateString('zh-CN')
}
</script>

<style scoped>
.funnel-chart {
  display: flex;
  flex-direction: column;
  gap: var(--sp-2);
}
.funnel-bar {
  display: flex;
  align-items: center;
  gap: var(--sp-3);
}
.funnel-label {
  width: 60px;
  font-size: var(--text-sm);
  color: var(--text-secondary);
}
.funnel-fill {
  height: 32px;
  background: linear-gradient(90deg, var(--primary-color), var(--primary-light));
  border-radius: var(--radius-sm);
  display: flex;
  align-items: center;
  justify-content: flex-end;
  padding-right: var(--sp-2);
  min-width: 40px;
  transition: width 0.3s;
}
.funnel-value {
  color: white;
  font-weight: 600;
  font-size: var(--text-sm);
}
.funnel-amount {
  font-size: var(--text-sm);
  color: var(--text-secondary);
  min-width: 80px;
  text-align: right;
}
.rank-badge {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 24px;
  height: 24px;
  border-radius: 50%;
  background: var(--bg-secondary);
  font-size: var(--text-xs);
  font-weight: 600;
}
.rank-badge.top {
  background: var(--primary-color);
  color: white;
}
.trend-up { color: var(--success-color); }
.trend-down { color: var(--danger-color); }
.approval-list-compact {
  display: flex;
  flex-direction: column;
  gap: var(--sp-2);
}
.approval-item-compact {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: var(--sp-2);
  background: var(--bg-secondary);
  border-radius: var(--radius-sm);
}
.approval-info {
  flex: 1;
}
.approval-title-compact {
  font-weight: 500;
  font-size: var(--text-sm);
  margin-bottom: 2px;
}
.approval-meta-compact {
  font-size: var(--text-xs);
  color: var(--text-tertiary);
}
.approval-actions-compact {
  display: flex;
  gap: var(--sp-1);
}
.alert-list {
  display: flex;
  flex-direction: column;
  gap: var(--sp-2);
}
.alert-item {
  display: flex;
  align-items: center;
  gap: var(--sp-3);
  padding: var(--sp-2);
  background: var(--bg-secondary);
  border-radius: var(--radius-sm);
  cursor: pointer;
}
.alert-icon {
  font-size: 20px;
}
.alert-body {
  flex: 1;
}
.alert-title {
  font-weight: 500;
  font-size: var(--text-sm);
}
.alert-desc {
  font-size: var(--text-xs);
  color: var(--danger-color);
}
</style>
