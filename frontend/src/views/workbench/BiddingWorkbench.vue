<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ $t('workbench.bidding.title') }}</h1>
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
          <div class="stat-label">{{ $t('workbench.bidding.activeBids') }}</div>
          <div class="stat-value">{{ activeBids.length }}</div>
        </div>
        <div class="stat-card accent">
          <div class="stat-label">{{ $t('workbench.bidding.dueThisWeek') }}</div>
          <div class="stat-value">{{ expiringThisWeek.length }}</div>
        </div>
        <div class="stat-card danger">
          <div class="stat-label">{{ $t('workbench.bidding.qualWarnings') }}</div>
          <div class="stat-value">{{ qualificationWarnings.length }}</div>
        </div>
        <div class="stat-card info">
          <div class="stat-label">{{ $t('workbench.bidding.winRate') }}</div>
          <div class="stat-value">{{ winRate }}%</div>
        </div>
      </div>

      <div class="workbench-main">
        <div>
          <div class="workbench-section">
            <div class="workbench-section-title">{{ $t('workbench.bidding.upcomingDeadlines') }}</div>
            <div class="card-flat">
              <div class="card-body">
                <table class="table">
                  <thead><tr><th>{{ $t('workbench.bidding.colProject') }}</th><th>{{ $t('workbench.bidding.colTenderee') }}</th><th>{{ $t('workbench.bidding.colDeadline') }}</th><th>{{ $t('workbench.bidding.colBudget') }}</th></tr></thead>
                  <tbody>
                    <tr v-for="b in expiringThisWeek" :key="b.id">
                      <td>{{ b.name }}</td>
                      <td>{{ b.tenderee }}</td>
                      <td><span class="badge badge-danger">{{ b.deadline }}</span></td>
                      <td>¥{{ formatAmount(b.budget) }}</td>
                    </tr>
                    <tr v-if="!expiringThisWeek.length"><td colspan="4" style="text-align:center;color:var(--text-tertiary)">{{ $t('workbench.bidding.noUpcomingDeadlines') }}</td></tr>
                  </tbody>
                </table>
              </div>
            </div>
          </div>

          <div class="workbench-section">
            <div class="workbench-section-title">{{ $t('workbench.bidding.recentOpenings') }}</div>
            <div class="card-flat">
              <div class="card-body">
                <table class="table">
                  <thead><tr><th>{{ $t('workbench.bidding.colProject') }}</th><th>{{ $t('workbench.bidding.colTenderee') }}</th><th>{{ $t('workbench.bidding.colOpenDate') }}</th><th>{{ $t('common.status') }}</th></tr></thead>
                  <tbody>
                    <tr v-for="b in upcomingOpenings" :key="b.id">
                      <td>{{ b.name }}</td>
                      <td>{{ b.tenderee }}</td>
                      <td>{{ b.openDate }}</td>
                      <td><span class="badge badge-info">{{ b.status }}</span></td>
                    </tr>
                    <tr v-if="!upcomingOpenings.length"><td colspan="4" style="text-align:center;color:var(--text-tertiary)">{{ $t('workbench.bidding.noRecentOpenings') }}</td></tr>
                  </tbody>
                </table>
              </div>
            </div>
          </div>
        </div>

        <div>
          <div class="workbench-section">
            <div class="workbench-section-title">{{ $t('workbench.bidding.qualExpiryAlerts') }}</div>
            <div class="card-flat">
              <div class="card-body">
                <div v-for="q in qualificationWarnings" :key="q.id" style="padding:8px 0;border-bottom:1px solid var(--border-color)">
                  <div style="font-weight:500">{{ q.name }}</div>
                  <div style="font-size:var(--text-sm);color:var(--danger-color)">{{ $t('workbench.bidding.expiryDate') }}: {{ q.expiryDate }}</div>
                </div>
                <div v-if="!qualificationWarnings.length" style="padding:16px;text-align:center;color:var(--text-tertiary)">{{ $t('workbench.bidding.noWarnings') }}</div>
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
const bidProjects = ref([])

const activeBids = computed(() => bidProjects.value.filter(b => b.status === 'active'))
const now = new Date()
const weekLater = new Date(now.getTime() + 7 * 86400000)
const expiringThisWeek = computed(() => bidProjects.value.filter(b => b.status === 'active' && new Date(b.deadline) <= weekLater).sort((a, b) => new Date(a.deadline) - new Date(b.deadline)))
const upcomingOpenings = computed(() => bidProjects.value.filter(b => b.openDate && new Date(b.openDate) >= now).sort((a, b) => new Date(a.openDate) - new Date(b.openDate)).slice(0, 5))
const qualificationWarnings = computed(() => bidProjects.value.filter(b => b.qualificationExpiry && new Date(b.qualificationExpiry) <= weekLater).slice(0, 5))
const winRate = computed(() => {
  const finished = bidProjects.value.filter(b => ['won', 'lost'].includes(b.result))
  if (!finished.length) return 0
  return Math.round(finished.filter(b => b.result === 'won').length / finished.length * 100)
})

onMounted(async () => {
  try {
    const { data } = await api.get('/bid-projects')
    bidProjects.value = data || []
  } catch { /* 使用空数据 */ } finally {
    loading.value = false
  }
})

function formatAmount(n) { return n >= 10000 ? (n / 10000).toFixed(1) + t('workbench.exec.unitWan') : n?.toLocaleString() || '0' }
</script>
