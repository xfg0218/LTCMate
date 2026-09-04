<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">运维工作台</h1>
        <p class="page-subtitle">{{ $t('workbench.subtitle', { name: appStore.userName }) }}</p>
      </div>
    </div>

    <div v-if="loading" style="text-align:center;padding:60px;color:var(--text-tertiary)">
      <div style="font-size:24px;margin-bottom:8px">...</div>
      <div>加载中...</div>
    </div>

    <template v-else>
      <div class="workbench-grid">
        <div class="stat-card">
          <div class="stat-label">待处理工单</div>
          <div class="stat-value">{{ pendingTickets.length }}</div>
        </div>
        <div class="stat-card accent">
          <div class="stat-label">SLA达标率</div>
          <div class="stat-value">{{ slaCompliance }}%</div>
        </div>
        <div class="stat-card info">
          <div class="stat-label">部署状态</div>
          <div class="stat-value">{{ deploymentStatus }}</div>
        </div>
        <div class="stat-card danger">
          <div class="stat-label">运维项目</div>
          <div class="stat-value">{{ opsProjectCount }}</div>
        </div>
      </div>

      <div class="workbench-main">
        <div>
          <div class="workbench-section">
            <div class="workbench-section-title">待处理工单</div>
            <div class="card-flat">
              <div class="card-body">
                <table class="table">
                  <thead><tr><th>工单标题</th><th>客户</th><th>优先级</th><th>创建时间</th></tr></thead>
                  <tbody>
                    <tr v-for="t in pendingTickets" :key="t.id">
                      <td>{{ t.title }}</td>
                      <td>{{ t.customerName }}</td>
                      <td><span class="badge" :class="t.priority === 'high' ? 'badge-danger' : 'badge-info'">{{ t.priority }}</span></td>
                      <td>{{ t.createdAt }}</td>
                    </tr>
                    <tr v-if="!pendingTickets.length"><td colspan="4" style="text-align:center;color:var(--text-tertiary)">暂无待处理工单</td></tr>
                  </tbody>
                </table>
              </div>
            </div>
          </div>

          <div class="workbench-section">
            <div class="workbench-section-title">近期部署</div>
            <div class="card-flat">
              <div class="card-body">
                <table class="table">
                  <thead><tr><th>项目名称</th><th>版本</th><th>部署时间</th><th>状态</th></tr></thead>
                  <tbody>
                    <tr v-for="d in recentDeployments" :key="d.id">
                      <td>{{ d.projectName }}</td>
                      <td>{{ d.version }}</td>
                      <td>{{ d.deployTime }}</td>
                      <td><span class="badge" :class="d.status === 'success' ? 'badge-success' : 'badge-danger'">{{ d.status }}</span></td>
                    </tr>
                    <tr v-if="!recentDeployments.length"><td colspan="4" style="text-align:center;color:var(--text-tertiary)">暂无部署记录</td></tr>
                  </tbody>
                </table>
              </div>
            </div>
          </div>
        </div>

        <div>
          <div class="workbench-section">
            <div class="workbench-section-title">SLA违约记录</div>
            <div class="card-flat">
              <div class="card-body">
                <div v-for="s in slaBreaches" :key="s.id" style="padding:8px 0;border-bottom:1px solid var(--border-color)">
                  <div style="font-weight:500">{{ s.ticketTitle }}</div>
                  <div style="font-size:var(--text-sm);color:var(--danger-color)">超时 {{ s.overdueHours }}h · {{ s.customerName }}</div>
                </div>
                <div v-if="!slaBreaches.length" style="padding:16px;text-align:center;color:var(--text-tertiary)">暂无SLA违约</div>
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
import { useAppStore, api } from '@/stores/app'
import { useDataStore } from '@/stores/data'

const appStore = useAppStore()
const dataStore = useDataStore()
const loading = ref(true)
const tickets = ref([])
const deployments = ref([])

const pendingTickets = computed(() => tickets.value.filter(t => t.status === 'open' || t.status === 'pending').slice(0, 10))
const slaBreaches = computed(() => tickets.value.filter(t => t.slaBreached).slice(0, 5))
const slaCompliance = computed(() => {
  if (!tickets.value.length) return 100
  return Math.round((1 - slaBreaches.value.length / tickets.value.length) * 100)
})
const deploymentStatus = computed(() => {
  const latest = deployments.value[0]
  return latest?.status === 'success' ? '正常' : latest?.status || '无记录'
})
const opsProjectCount = computed(() => new Set(tickets.value.map(t => t.projectId)).size)
const recentDeployments = computed(() => deployments.value.slice(0, 5))

onMounted(async () => {
  try {
    const [tRes, dRes] = await Promise.all([api.get('/support-tickets'), api.get('/deployments')])
    tickets.value = tRes.data || []
    deployments.value = dRes.data || []
  } catch { /* 使用空数据 */ } finally {
    loading.value = false
  }
})

function formatAmount(n) { return n >= 10000 ? (n / 10000).toFixed(1) + '万' : n?.toLocaleString() || '0' }
</script>
