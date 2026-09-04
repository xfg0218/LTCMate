<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ $t('workbench.director.title') }}</h1>
        <p class="page-subtitle">{{ $t('workbench.subtitle', { name: appStore.userName }) }}</p>
      </div>
      <div class="page-actions">
        <button class="btn btn-outline" @click="$router.push('/insights')">数据洞察</button>
        <button class="btn btn-primary" @click="$router.push('/approvals')">审批中心</button>
      </div>
    </div>

    <div v-if="loading" style="text-align:center;padding:60px;color:var(--text-tertiary)">
      <div style="font-size:24px;margin-bottom:8px">...</div>
      <div>加载中...</div>
    </div>

    <template v-else>
      <!-- Stats Row -->
      <div class="workbench-grid">
        <div class="stat-card">
          <div class="stat-label">{{ $t('workbench.director.teamOverview') }}</div>
          <div class="stat-value">{{ teamSize }}人</div>
          <div class="stat-change up">{{ activeSales }} 活跃销售</div>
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
          <div class="stat-change down">逾期回款</div>
        </div>
      </div>

      <!-- Main Content -->
      <div class="workbench-main">
        <div>
          <!-- Team Funnel -->
          <div class="workbench-section">
            <div class="workbench-section-title">
              {{ $t('workbench.director.teamFunnel') }}
              <button class="btn-ghost btn-sm" @click="$router.push('/insights')">详细分析 →</button>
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
              <button class="btn-ghost btn-sm" @click="$router.push('/insights')">查看全部 →</button>
            </div>
            <div class="card-flat">
              <div class="card-body">
                <table class="table">
                  <thead>
                    <tr>
                      <th>排名</th>
                      <th>销售</th>
                      <th>赢单金额</th>
                      <th>赢单数</th>
                      <th>达成率</th>
                      <th>趋势</th>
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
                      {{ processingApproval === item.id ? '...' : '通过' }}
                    </button>
                    <button class="btn btn-sm btn-outline" @click="handleReject(item)" :disabled="processingApproval === item.id">
                      驳回
                    </button>
                  </div>
                </div>
                <div v-if="!dataStore.pendingApprovals.length" style="padding:16px;text-align:center;color:var(--text-tertiary)">
                  暂无待审批
                </div>
              </div>
              <div v-if="dataStore.pendingApprovals.length > 5" style="text-align:center;margin-top:var(--sp-2)">
                <button class="btn-ghost btn-sm" @click="$router.push('/approvals')">查看全部 {{ dataStore.pendingApprovals.length }} 条 →</button>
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
                    <div class="alert-desc">逾期 {{ alert.overdueDays }} 天 · ¥{{ formatAmount(alert.amount) }}</div>
                  </div>
                  <button class="btn btn-sm btn-outline">催收</button>
                </div>
                <div v-if="!paymentAlerts.length" style="padding:16px;text-align:center;color:var(--text-tertiary)">
                  暂无回款预警 🎉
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
import { useAppStore } from '@/stores/app'
import { useDataStore } from '@/stores/data'
import { useToast } from '@/composables/useToast'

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
    { key: 'discovery', name: '发现' },
    { key: 'qualification', name: '确认' },
    { key: 'proposal', name: '方案' },
    { key: 'negotiation', name: '谈判' },
    { key: 'closed_won', name: '赢单' },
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
    { id: 1, name: '张伟', wonAmount: 2500000, wonCount: 5, attainment: 85, trend: 12 },
    { id: 2, name: '李娜', wonAmount: 2200000, wonCount: 4, attainment: 78, trend: 8 },
    { id: 3, name: '王强', wonAmount: 1800000, wonCount: 3, attainment: 65, trend: -3 },
    { id: 4, name: '赵敏', wonAmount: 1500000, wonCount: 3, attainment: 58, trend: 5 },
    { id: 5, name: '陈杰', wonAmount: 1200000, wonCount: 2, attainment: 45, trend: -8 },
  ]
})

const paymentAlerts = computed(() => {
  // Mock data - in real implementation, this would come from an API
  return [
    { id: 1, customerName: '华为科技', contractId: 'c1', amount: 500000, overdueDays: 15 },
    { id: 2, customerName: '中兴通讯', contractId: 'c2', amount: 300000, overdueDays: 8 },
  ]
})

onMounted(async () => {
  try {
    await dataStore.fetchAll()
  } catch (e) {
    toast.error('加载数据失败')
  } finally {
    loading.value = false
  }
})

async function handleApprove(item) {
  if (!confirm(`确定批准「${item.title}」？`)) return
  processingApproval.value = item.id
  try {
    await dataStore.approveApproval(item.id)
    toast.success('已批准')
  } catch (e) {
    toast.error('操作失败')
  } finally {
    processingApproval.value = null
  }
}

async function handleReject(item) {
  if (!confirm(`确定驳回「${item.title}」？`)) return
  processingApproval.value = item.id
  try {
    await dataStore.rejectApproval(item.id)
    toast.success('已驳回')
  } catch (e) {
    toast.error('操作失败')
  } finally {
    processingApproval.value = null
  }
}

function formatAmount(val) {
  if (val >= 10000) return (val / 10000).toFixed(1) + '万'
  return Math.round(val).toLocaleString()
}

function formatTime(t) {
  if (!t) return ''
  const d = new Date(t)
  const now = new Date()
  const diff = now - d
  if (diff < 3600000) return Math.ceil(diff / 60000) + '分钟前'
  if (diff < 86400000) return Math.ceil(diff / 3600000) + '小时前'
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
