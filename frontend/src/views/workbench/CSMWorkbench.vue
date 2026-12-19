<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ $t('workbench.csm.title') }}</h1>
        <p class="page-subtitle">{{ $t('workbench.subtitle', { name: appStore.userName }) }}</p>
      </div>
    </div>

    <div v-if="loading" style="text-align:center;padding:60px;color:var(--text-tertiary)">
      <div style="font-size:24px;margin-bottom:8px">...</div>
      <div>{{ $t('common.loading') }}</div>
    </div>

    <template v-else>
      <div class="workbench-grid">
        <div class="stat-card danger">
          <div class="stat-label">{{ $t('workbench.csm.lowHealthScore') }}</div>
          <div class="stat-value">{{ unhealthyCustomers.length }}</div>
        </div>
        <div class="stat-card accent">
          <div class="stat-label">{{ $t('workbench.csm.renewalWarnings') }}</div>
          <div class="stat-value">{{ renewalWarnings.length }}</div>
        </div>
        <div class="stat-card info">
          <div class="stat-label">{{ $t('workbench.csm.pendingTickets') }}</div>
          <div class="stat-value">{{ pendingTickets.length }}</div>
        </div>
        <div class="stat-card">
          <div class="stat-label">{{ $t('workbench.csm.npsScore') }}</div>
          <div class="stat-value">{{ npsScore }}</div>
        </div>
      </div>

      <div class="workbench-main">
        <div>
          <div class="workbench-section">
            <div class="workbench-section-title">{{ $t('workbench.csm.lowHealthCustomers') }}</div>
            <div class="card-flat">
              <div class="card-body">
                <table class="table">
                  <thead><tr><th>{{ $t('workbench.csm.colCustomerName') }}</th><th>{{ $t('workbench.csm.colHealthScore') }}</th><th>{{ $t('workbench.csm.colIndustry') }}</th><th>{{ $t('workbench.pm.colAssignee') }}</th></tr></thead>
                  <tbody>
                    <tr v-for="c in unhealthyCustomers" :key="c.id">
                      <td>{{ c.name }}</td>
                      <td><span class="badge badge-danger">{{ c.healthScore }}</span></td>
                      <td>{{ c.industry }}</td>
                      <td>{{ c.owner }}</td>
                    </tr>
                    <tr v-if="!unhealthyCustomers.length"><td colspan="4" style="text-align:center;color:var(--text-tertiary)">{{ $t('workbench.csm.noLowHealthCustomers') }}</td></tr>
                  </tbody>
                </table>
              </div>
            </div>
          </div>

          <div class="workbench-section">
            <div class="workbench-section-title">{{ $t('workbench.csm.customerTickets') }}</div>
            <div class="card-flat">
              <div class="card-body">
                <table class="table">
                  <thead><tr><th>{{ $t('workbench.csm.colTicketTitle') }}</th><th>{{ $t('workbench.exec.colCustomer') }}</th><th>{{ $t('workbench.csm.colPriority') }}</th><th>{{ $t('common.status') }}</th></tr></thead>
                  <tbody>
                    <tr v-for="tk in pendingTickets" :key="tk.id">
                      <td>{{ tk.title }}</td>
                      <td>{{ tk.customerName }}</td>
                      <td><span class="badge" :class="tk.priority === 'high' ? 'badge-danger' : 'badge-info'">{{ tk.priority }}</span></td>
                      <td>{{ tk.status }}</td>
                    </tr>
                    <tr v-if="!pendingTickets.length"><td colspan="4" style="text-align:center;color:var(--text-tertiary)">{{ $t('workbench.csm.noPendingTickets') }}</td></tr>
                  </tbody>
                </table>
              </div>
            </div>
          </div>
        </div>

        <div>
          <div class="workbench-section">
            <div class="workbench-section-title">{{ $t('workbench.csm.renewalWarnings') }}</div>
            <div class="card-flat">
              <div class="card-body">
                <div v-for="r in renewalWarnings" :key="r.id" style="padding:8px 0;border-bottom:1px solid var(--border-color)">
                  <div style="font-weight:500">{{ r.customerName }}</div>
                  <div style="font-size:var(--text-sm);color:var(--text-tertiary)">{{ $t('workbench.bidding.expiryDate') }}: {{ r.expiryDate }} · {{ $t('workbench.exec.colAmount') }}: ¥{{ formatAmount(r.amount) }}</div>
                </div>
                <div v-if="!renewalWarnings.length" style="padding:16px;text-align:center;color:var(--text-tertiary)">{{ $t('workbench.csm.noRenewalWarnings') }}</div>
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

const { t } = useI18n()
const appStore = useAppStore()
const dataStore = useDataStore()
const loading = ref(true)
const customers = ref([])
const tickets = ref([])

const unhealthyCustomers = computed(() => customers.value.filter(c => c.healthScore < 60).sort((a, b) => a.healthScore - b.healthScore).slice(0, 10))
const renewalWarnings = computed(() => {
  const now = new Date()
  const sixtyDays = new Date(now.getTime() + 60 * 86400000)
  return customers.value.filter(c => c.contractExpiry && new Date(c.contractExpiry) <= sixtyDays).sort((a, b) => new Date(a.contractExpiry) - new Date(b.contractExpiry)).slice(0, 10)
})
const pendingTickets = computed(() => tickets.value.filter(tk => tk.status === 'open' || tk.status === 'pending').slice(0, 10))
const npsScore = computed(() => {
  const scores = customers.value.map(c => c.nps).filter(Boolean)
  if (!scores.length) return '-'
  return Math.round(scores.reduce((s, v) => s + v, 0) / scores.length)
})

onMounted(async () => {
  try {
    const [cRes, tRes] = await Promise.all([api.get('/customers'), api.get('/support-tickets')])
    customers.value = cRes.data || []
    tickets.value = tRes.data || []
  } catch { /* 使用空数据 */ } finally {
    loading.value = false
  }
})

function formatAmount(n) { return n >= 10000 ? (n / 10000).toFixed(1) + t('workbench.exec.unitWan') : n?.toLocaleString() || '0' }
</script>
