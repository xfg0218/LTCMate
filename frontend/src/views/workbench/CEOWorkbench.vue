<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ $t('workbench.ceo.title') }}</h1>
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
          <div class="stat-label">{{ $t('workbench.ceo.totalRevenue') }}</div>
          <div class="stat-value">¥{{ formatAmount(dashboard.totalRevenue) }}</div>
        </div>
        <div class="stat-card accent">
          <div class="stat-label">{{ $t('workbench.ceo.customerCount') }}</div>
          <div class="stat-value">{{ dashboard.customerCount }}</div>
        </div>
        <div class="stat-card info">
          <div class="stat-label">{{ $t('workbench.activeOpps') }}</div>
          <div class="stat-value">{{ dashboard.activeOpportunities }}</div>
        </div>
        <div class="stat-card danger">
          <div class="stat-label">{{ $t('workbench.ceo.activeProjects') }}</div>
          <div class="stat-value">{{ dashboard.activeProjects }}</div>
        </div>
      </div>

      <div class="workbench-main">
        <div>
          <div class="workbench-section">
            <div class="workbench-section-title">{{ $t('workbench.exec.monthContracts') }}</div>
            <div class="card-flat">
              <div class="card-body">
                <table class="table">
                  <thead><tr><th>{{ $t('workbench.exec.colContract') }}</th><th>{{ $t('workbench.exec.colCustomer') }}</th><th>{{ $t('workbench.exec.colAmount') }}</th><th>{{ $t('workbench.exec.colSignDate') }}</th></tr></thead>
                  <tbody>
                    <tr v-for="c in recentContracts" :key="c.id">
                      <td>{{ c.name }}</td>
                      <td>{{ c.customerName }}</td>
                      <td>¥{{ formatAmount(c.amount) }}</td>
                      <td>{{ c.signDate }}</td>
                    </tr>
                    <tr v-if="!recentContracts.length"><td colspan="4" style="text-align:center;color:var(--text-tertiary)">{{ $t('common.noData') }}</td></tr>
                  </tbody>
                </table>
              </div>
            </div>
          </div>

          <div class="workbench-section">
            <div class="workbench-section-title">{{ $t('workbench.ceo.revenueTrend') }}</div>
            <div class="card-flat">
              <div class="card-body">
                <p style="color:var(--text-secondary)">{{ $t('workbench.ceo.monthlyRevenue') }}: ¥{{ formatAmount(dashboard.monthlyRevenue) }} | {{ $t('workbench.ceo.quarterlyRevenue') }}: ¥{{ formatAmount(dashboard.quarterlyRevenue) }}</p>
                <p style="color:var(--text-tertiary);font-size:var(--text-sm)">{{ dashboard.yoyGrowth >= 0 ? $t('workbench.ceo.yoyUp') : $t('workbench.ceo.yoyDown') }} {{ Math.abs(dashboard.yoyGrowth) }}%</p>
              </div>
            </div>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore, api } from '@/stores/app'
import { useDataStore } from '@/stores/data'

const { t } = useI18n()
const appStore = useAppStore()
const dataStore = useDataStore()
const loading = ref(true)
const dashboard = ref({})
const recentContracts = ref([])

onMounted(async () => {
  try {
    const { data } = await api.get('/reports/dashboard')
    dashboard.value = data
    recentContracts.value = data.recentContracts || []
  } catch {
    dashboard.value = { totalRevenue: 0, customerCount: 0, activeOpportunities: 0, activeProjects: 0, monthlyRevenue: 0, quarterlyRevenue: 0, yoyGrowth: 0 }
  } finally {
    loading.value = false
  }
})

function formatAmount(n) { return n >= 10000 ? (n / 10000).toFixed(1) + t('workbench.exec.unitWan') : n?.toLocaleString() || '0' }
</script>
