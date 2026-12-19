<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ $t('workbench.finance.title') }}</h1>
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
          <div class="stat-label">{{ $t('workbench.finance.totalReceivable') }}</div>
          <div class="stat-value">¥{{ formatAmount(totalReceivable) }}</div>
        </div>
        <div class="stat-card accent">
          <div class="stat-label">{{ $t('workbench.finance.monthlyCollection') }}</div>
          <div class="stat-value">¥{{ formatAmount(monthlyCollection) }}</div>
        </div>
        <div class="stat-card info">
          <div class="stat-label">{{ $t('workbench.finance.pendingInvoices') }}</div>
          <div class="stat-value">{{ pendingInvoices.length }}</div>
        </div>
        <div class="stat-card danger">
          <div class="stat-label">{{ $t('workbench.finance.overdueAmount') }}</div>
          <div class="stat-value">¥{{ formatAmount(overdueAmount) }}</div>
        </div>
      </div>

      <div class="workbench-main">
        <div>
          <div class="workbench-section">
            <div class="workbench-section-title">{{ $t('workbench.finance.overdueList') }}</div>
            <div class="card-flat">
              <div class="card-body">
                <table class="table">
                  <thead><tr><th>{{ $t('workbench.finance.colCustomer') }}</th><th>{{ $t('workbench.finance.colAmount') }}</th><th>{{ $t('workbench.finance.colOverdueDays') }}</th><th>{{ $t('common.status') }}</th></tr></thead>
                  <tbody>
                    <tr v-for="ar in overdueList" :key="ar.id">
                      <td>{{ ar.customerName }}</td>
                      <td>¥{{ formatAmount(ar.amount) }}</td>
                      <td><span class="badge badge-danger">{{ ar.overdueDays }}{{ $t('common.days') }}</span></td>
                      <td>{{ ar.status }}</td>
                    </tr>
                    <tr v-if="!overdueList.length"><td colspan="4" style="text-align:center;color:var(--text-tertiary)">{{ $t('workbench.finance.noOverdue') }}</td></tr>
                  </tbody>
                </table>
              </div>
            </div>
          </div>

          <div class="workbench-section">
            <div class="workbench-section-title">{{ $t('workbench.finance.pendingInvoiceList') }}</div>
            <div class="card-flat">
              <div class="card-body">
                <table class="table">
                  <thead><tr><th>{{ $t('workbench.finance.colContract') }}</th><th>{{ $t('workbench.finance.colCustomer') }}</th><th>{{ $t('workbench.finance.colAmount') }}</th><th>{{ $t('workbench.finance.colApplyDate') }}</th></tr></thead>
                  <tbody>
                    <tr v-for="inv in pendingInvoices" :key="inv.id">
                      <td>{{ inv.contractName }}</td>
                      <td>{{ inv.customerName }}</td>
                      <td>¥{{ formatAmount(inv.amount) }}</td>
                      <td>{{ inv.applyDate }}</td>
                    </tr>
                    <tr v-if="!pendingInvoices.length"><td colspan="4" style="text-align:center;color:var(--text-tertiary)">{{ $t('workbench.finance.noPendingInvoice') }}</td></tr>
                  </tbody>
                </table>
              </div>
            </div>
          </div>
        </div>

        <div>
          <div class="workbench-section">
            <div class="workbench-section-title">{{ $t('workbench.finance.badDebtWarning') }}</div>
            <div class="card-flat">
              <div class="card-body">
                <div v-for="w in badDebtWarnings" :key="w.id" style="padding:8px 0;border-bottom:1px solid var(--border-color)">
                  <div style="font-weight:500">{{ w.customerName }}</div>
                  <div style="font-size:var(--text-sm);color:var(--text-tertiary)">¥{{ formatAmount(w.amount) }} · {{ w.reason }}</div>
                </div>
                <div v-if="!badDebtWarnings.length" style="padding:16px;text-align:center;color:var(--text-tertiary)">{{ $t('workbench.finance.noWarning') }}</div>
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
const receivables = ref([])
const pendingInvoices = ref([])

const overdueList = computed(() => receivables.value.filter(r => r.overdueDays > 0))
const totalReceivable = computed(() => receivables.value.reduce((s, r) => s + r.amount, 0))
const monthlyCollection = computed(() => receivables.value.filter(r => r.collectedThisMonth).reduce((s, r) => s + r.collectedAmount, 0))
const overdueAmount = computed(() => overdueList.value.reduce((s, r) => s + r.amount, 0))
const badDebtWarnings = computed(() => receivables.value.filter(r => r.overdueDays > 90).slice(0, 5))

onMounted(async () => {
  try {
    const [arRes, invRes] = await Promise.all([api.get('/accounts-receivable'), api.get('/invoices')])
    receivables.value = arRes.data || []
    pendingInvoices.value = (invRes.data || []).filter(i => i.status === 'pending')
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
