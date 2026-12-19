<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ $t('workbench.ops.title') }}</h1>
        <p class="page-subtitle">{{ $t('workbench.subtitle', { name: appStore.userName }) }}</p>
      </div>
    </div>

    <div v-if="loading" style="text-align:center;padding:60px;color:var(--text-tertiary)">
      <div style="font-size:24px;margin-bottom:8px">...</div>
      <div>{{ $t('common.loading') }}</div>
    </div>

    <template v-else>
      <div class="workbench-grid">
        <div class="stat-card">
          <div class="stat-label">{{ $t('workbench.ops.pendingTickets') }}</div>
          <div class="stat-value">{{ pendingTickets.length }}</div>
        </div>
        <div class="stat-card accent">
          <div class="stat-label">{{ $t('workbench.ops.slaCompliance') }}</div>
          <div class="stat-value">{{ slaCompliance }}%</div>
        </div>
        <div class="stat-card info">
          <div class="stat-label">{{ $t('workbench.ops.deploymentStatus') }}</div>
          <div class="stat-value">{{ deploymentStatus }}</div>
        </div>
        <div class="stat-card danger">
          <div class="stat-label">{{ $t('workbench.ops.opsProjects') }}</div>
          <div class="stat-value">{{ opsProjectCount }}</div>
        </div>
      </div>

      <div class="workbench-main">
        <div>
          <div class="workbench-section">
            <div class="workbench-section-title">{{ $t('workbench.ops.pendingTickets') }}</div>
            <div class="card-flat">
              <div class="card-body">
                <table class="table">
                  <thead><tr><th>{{ $t('workbench.ops.colTicketTitle') }}</th><th>{{ $t('workbench.ops.colCustomer') }}</th><th>{{ $t('workbench.ops.colPriority') }}</th><th>{{ $t('workbench.ops.colCreatedAt') }}</th></tr></thead>
                  <tbody>
                    <tr v-for="tk in pendingTickets" :key="tk.id">
                      <td>{{ tk.title }}</td>
                      <td>{{ tk.customerName }}</td>
                      <td><span class="badge" :class="tk.priority === 'high' ? 'badge-danger' : 'badge-info'">{{ tk.priority }}</span></td>
                      <td>{{ tk.createdAt }}</td>
                    </tr>
                    <tr v-if="!pendingTickets.length"><td colspan="4" style="text-align:center;color:var(--text-tertiary)">{{ $t('workbench.ops.noTickets') }}</td></tr>
                  </tbody>
                </table>
              </div>
            </div>
          </div>

          <div class="workbench-section">
            <div class="workbench-section-title">{{ $t('workbench.ops.recentDeployments') }}</div>
            <div class="card-flat">
              <div class="card-body">
                <table class="table">
                  <thead><tr><th>{{ $t('workbench.ops.colProjectName') }}</th><th>{{ $t('common.version') }}</th><th>{{ $t('workbench.ops.colDeployTime') }}</th><th>{{ $t('common.status') }}</th></tr></thead>
                  <tbody>
                    <tr v-for="d in recentDeployments" :key="d.id">
                      <td>{{ d.projectName }}</td>
                      <td>{{ d.version }}</td>
                      <td>{{ d.deployTime }}</td>
                      <td><span class="badge" :class="d.status === 'success' ? 'badge-success' : 'badge-danger'">{{ d.status }}</span></td>
                    </tr>
                    <tr v-if="!recentDeployments.length"><td colspan="4" style="text-align:center;color:var(--text-tertiary)">{{ $t('workbench.ops.noDeployments') }}</td></tr>
                  </tbody>
                </table>
              </div>
            </div>
          </div>
        </div>

        <div>
          <div class="workbench-section">
            <div class="workbench-section-title">{{ $t('workbench.ops.slaBreachRecords') }}</div>
            <div class="card-flat">
              <div class="card-body">
                <div v-for="s in slaBreaches" :key="s.id" style="padding:8px 0;border-bottom:1px solid var(--border-color)">
                  <div style="font-weight:500">{{ s.ticketTitle }}</div>
                  <div style="font-size:var(--text-sm);color:var(--danger-color)">{{ $t('workbench.ops.overdueHours', { n: s.overdueHours }) }} · {{ s.customerName }}</div>
                </div>
                <div v-if="!slaBreaches.length" style="padding:16px;text-align:center;color:var(--text-tertiary)">{{ $t('workbench.ops.noSlaBreach') }}</div>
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
import { useAppStore, api } from '@/stores/app'
import { useDataStore } from '@/stores/data'

const { t, locale } = useI18n()
const appStore = useAppStore()
const dataStore = useDataStore()
const loading = ref(true)
const tickets = ref([])
const deployments = ref([])

const pendingTickets = computed(() => tickets.value.filter(x => x.status === 'open' || x.status === 'pending').slice(0, 10))
const slaBreaches = computed(() => tickets.value.filter(x => x.slaBreached).slice(0, 5))
const slaCompliance = computed(() => {
  if (!tickets.value.length) return 100
  return Math.round((1 - slaBreaches.value.length / tickets.value.length) * 100)
})
const deploymentStatus = computed(() => {
  const latest = deployments.value[0]
  return latest?.status === 'success' ? t('workbench.ops.statusNormal') : (latest?.status || t('workbench.ops.statusNoRecord'))
})
const opsProjectCount = computed(() => new Set(tickets.value.map(x => x.projectId)).size)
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

function formatAmount(n) {
  const v = Number(n || 0)
  if (v >= 10000) {
    return String(locale.value).startsWith('zh')
      ? (v / 10000).toFixed(1) + t('workbench.exec.unitWan')
      : (v / 1000).toFixed(0) + 'K'
  }
  return v?.toLocaleString() || '0'
}
</script>
