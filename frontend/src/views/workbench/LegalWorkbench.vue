<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ $t('workbench.legal.title') }}</h1>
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
          <div class="stat-label">{{ $t('workbench.legal.pendingReview') }}</div>
          <div class="stat-value">{{ pendingReview.length }}</div>
        </div>
        <div class="stat-card accent">
          <div class="stat-label">{{ $t('workbench.legal.expiringContracts') }}</div>
          <div class="stat-value">{{ expiringContracts.length }}</div>
        </div>
        <div class="stat-card info">
          <div class="stat-label">{{ $t('workbench.legal.approvalTodo') }}</div>
          <div class="stat-value">{{ pendingApprovals.length }}</div>
        </div>
        <div class="stat-card danger">
          <div class="stat-label">{{ $t('workbench.legal.complianceWarning') }}</div>
          <div class="stat-value">{{ complianceWarnings.length }}</div>
        </div>
      </div>

      <div class="workbench-main">
        <div>
          <div class="workbench-section">
            <div class="workbench-section-title">{{ $t('workbench.legal.pendingReviewList') }}</div>
            <div class="card-flat">
              <div class="card-body">
                <table class="table">
                  <thead><tr><th>{{ $t('workbench.legal.colContractName') }}</th><th>{{ $t('workbench.legal.colParty') }}</th><th>{{ $t('workbench.legal.colAmount') }}</th><th>{{ $t('workbench.legal.colSubmitDate') }}</th></tr></thead>
                  <tbody>
                    <tr v-for="c in pendingReview" :key="c.id">
                      <td>{{ c.name }}</td>
                      <td>{{ c.partyName }}</td>
                      <td>¥{{ formatAmount(c.amount) }}</td>
                      <td>{{ c.submitDate }}</td>
                    </tr>
                    <tr v-if="!pendingReview.length"><td colspan="4" style="text-align:center;color:var(--text-tertiary)">{{ $t('workbench.legal.noPendingReview') }}</td></tr>
                  </tbody>
                </table>
              </div>
            </div>
          </div>

          <div class="workbench-section">
            <div class="workbench-section-title">{{ $t('workbench.legal.expiringContracts') }}</div>
            <div class="card-flat">
              <div class="card-body">
                <table class="table">
                  <thead><tr><th>{{ $t('workbench.legal.colContractName') }}</th><th>{{ $t('workbench.legal.colParty') }}</th><th>{{ $t('workbench.legal.colExpiryDate') }}</th><th>{{ $t('common.status') }}</th></tr></thead>
                  <tbody>
                    <tr v-for="c in expiringContracts" :key="c.id">
                      <td>{{ c.name }}</td>
                      <td>{{ c.partyName }}</td>
                      <td><span class="badge badge-warning">{{ c.expiryDate }}</span></td>
                      <td>{{ c.status }}</td>
                    </tr>
                    <tr v-if="!expiringContracts.length"><td colspan="4" style="text-align:center;color:var(--text-tertiary)">{{ $t('workbench.legal.noExpiring') }}</td></tr>
                  </tbody>
                </table>
              </div>
            </div>
          </div>
        </div>

        <div>
          <div class="workbench-section">
            <div class="workbench-section-title">{{ $t('workbench.legal.approvalTodo') }}</div>
            <div class="card-flat">
              <div class="card-body">
                <div v-for="a in pendingApprovals" :key="a.id" style="padding:8px 0;border-bottom:1px solid var(--border-color)">
                  <div style="font-weight:500">{{ a.title }}</div>
                  <div style="font-size:var(--text-sm);color:var(--text-tertiary)">{{ a.type }} · {{ $t('workbench.legal.submitter') }}: {{ a.submitter }}</div>
                </div>
                <div v-if="!pendingApprovals.length" style="padding:16px;text-align:center;color:var(--text-tertiary)">{{ $t('workbench.legal.noApproval') }}</div>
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
const contracts = ref([])
const approvals = ref([])

const now = new Date()
const thirtyDaysLater = new Date(now.getTime() + 30 * 86400000)
const pendingReview = computed(() => contracts.value.filter(c => c.status === 'pending_review').slice(0, 10))
const expiringContracts = computed(() => contracts.value.filter(c => c.expiryDate && new Date(c.expiryDate) >= now && new Date(c.expiryDate) <= thirtyDaysLater).sort((a, b) => new Date(a.expiryDate) - new Date(b.expiryDate)).slice(0, 10))
const pendingApprovals = computed(() => approvals.value.filter(a => a.status === 'pending').slice(0, 10))
const complianceWarnings = computed(() => contracts.value.filter(c => c.complianceRisk).slice(0, 5))

onMounted(async () => {
  try {
    const [cRes, aRes] = await Promise.all([api.get('/contracts'), api.get('/approvals')])
    contracts.value = cRes.data || []
    approvals.value = aRes.data || []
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
