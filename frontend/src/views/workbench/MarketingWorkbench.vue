<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ $t('workbench.marketing.title') }}</h1>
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
          <div class="stat-label">{{ $t('workbench.marketing.monthlyNewLeads') }}</div>
          <div class="stat-value">{{ monthlyNewLeads }}</div>
        </div>
        <div class="stat-card accent">
          <div class="stat-label">{{ $t('workbench.marketing.nurturingLeads') }}</div>
          <div class="stat-value">{{ nurturingCount }}</div>
        </div>
        <div class="stat-card info">
          <div class="stat-label">{{ $t('workbench.marketing.campaignCount') }}</div>
          <div class="stat-value">{{ campaigns.length }}</div>
        </div>
        <div class="stat-card danger">
          <div class="stat-label">{{ $t('workbench.marketing.conversionRate') }}</div>
          <div class="stat-value">{{ conversionRate }}%</div>
        </div>
      </div>

      <div class="workbench-main">
        <div>
          <div class="workbench-section">
            <div class="workbench-section-title">{{ $t('workbench.marketing.pendingLeads') }}</div>
            <div class="card-flat">
              <div class="card-body">
                <table class="table">
                  <thead><tr><th>{{ $t('workbench.marketing.colLeadName') }}</th><th>{{ $t('workbench.marketing.colSource') }}</th><th>{{ $t('common.status') }}</th><th>{{ $t('workbench.marketing.colCreatedAt') }}</th></tr></thead>
                  <tbody>
                    <tr v-for="l in pendingLeads" :key="l.id">
                      <td>{{ l.name }}</td>
                      <td>{{ l.source }}</td>
                      <td><span class="badge badge-info">{{ l.status }}</span></td>
                      <td>{{ l.createdAt }}</td>
                    </tr>
                    <tr v-if="!pendingLeads.length"><td colspan="4" style="text-align:center;color:var(--text-tertiary)">{{ $t('workbench.marketing.noPendingLeads') }}</td></tr>
                  </tbody>
                </table>
              </div>
            </div>
          </div>

          <div class="workbench-section">
            <div class="workbench-section-title">{{ $t('workbench.marketing.recentCampaigns') }}</div>
            <div class="card-flat">
              <div class="card-body">
                <div v-for="c in upcomingCampaigns" :key="c.id" style="padding:8px 0;border-bottom:1px solid var(--border-color)">
                  <div style="font-weight:500">{{ c.name }}</div>
                  <div style="font-size:var(--text-sm);color:var(--text-tertiary)">{{ c.type }} · {{ c.startDate }}</div>
                </div>
                <div v-if="!upcomingCampaigns.length" style="padding:16px;text-align:center;color:var(--text-tertiary)">{{ $t('workbench.marketing.noCampaigns') }}</div>
              </div>
            </div>
          </div>
        </div>

        <div>
          <div class="workbench-section">
            <div class="workbench-section-title">{{ $t('workbench.marketing.nurtureTasks') }}</div>
            <div class="card-flat">
              <div class="card-body">
                <div v-for="nt in nurtureTasks" :key="nt.id" style="padding:8px 0;border-bottom:1px solid var(--border-color)">
                  <div style="font-weight:500">{{ nt.leadName }}</div>
                  <div style="font-size:var(--text-sm);color:var(--text-tertiary)">{{ nt.action }} · {{ $t('workbench.marketing.duePrefix') }} {{ nt.dueDate }}</div>
                </div>
                <div v-if="!nurtureTasks.length" style="padding:16px;text-align:center;color:var(--text-tertiary)">{{ $t('workbench.marketing.noNurtureTasks') }}</div>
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
const leads = ref([])
const campaigns = ref([])

const now = new Date()
const monthStart = new Date(now.getFullYear(), now.getMonth(), 1)
const monthlyNewLeads = computed(() => leads.value.filter(l => new Date(l.createdAt) >= monthStart).length)
const nurturingCount = computed(() => leads.value.filter(l => l.status === 'nurturing').length)
const conversionRate = computed(() => {
  if (!leads.value.length) return 0
  return Math.round(leads.value.filter(l => l.status === 'converted').length / leads.value.length * 100)
})
const pendingLeads = computed(() => leads.value.filter(l => l.status === 'new' || l.status === 'nurturing').slice(0, 10))
const upcomingCampaigns = computed(() => campaigns.value.filter(c => new Date(c.startDate) >= now).slice(0, 5))
const nurtureTasks = computed(() => leads.value.filter(l => l.nextAction && l.status === 'nurturing').slice(0, 5).map(l => ({ id: l.id, leadName: l.name, action: l.nextAction, dueDate: l.nextActionDate })))

onMounted(async () => {
  try {
    const [leadsRes, campRes] = await Promise.all([api.get('/leads'), api.get('/campaigns')])
    leads.value = leadsRes.data || []
    campaigns.value = campRes.data || []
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
