<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">市场工作台</h1>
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
          <div class="stat-label">本月新增线索</div>
          <div class="stat-value">{{ monthlyNewLeads }}</div>
        </div>
        <div class="stat-card accent">
          <div class="stat-label">培育中线索</div>
          <div class="stat-value">{{ nurturingCount }}</div>
        </div>
        <div class="stat-card info">
          <div class="stat-label">活动数</div>
          <div class="stat-value">{{ campaigns.length }}</div>
        </div>
        <div class="stat-card danger">
          <div class="stat-label">转化率</div>
          <div class="stat-value">{{ conversionRate }}%</div>
        </div>
      </div>

      <div class="workbench-main">
        <div>
          <div class="workbench-section">
            <div class="workbench-section-title">待跟进线索</div>
            <div class="card-flat">
              <div class="card-body">
                <table class="table">
                  <thead><tr><th>线索名称</th><th>来源</th><th>状态</th><th>创建时间</th></tr></thead>
                  <tbody>
                    <tr v-for="l in pendingLeads" :key="l.id">
                      <td>{{ l.name }}</td>
                      <td>{{ l.source }}</td>
                      <td><span class="badge badge-info">{{ l.status }}</span></td>
                      <td>{{ l.createdAt }}</td>
                    </tr>
                    <tr v-if="!pendingLeads.length"><td colspan="4" style="text-align:center;color:var(--text-tertiary)">暂无待跟进线索</td></tr>
                  </tbody>
                </table>
              </div>
            </div>
          </div>

          <div class="workbench-section">
            <div class="workbench-section-title">近期活动</div>
            <div class="card-flat">
              <div class="card-body">
                <div v-for="c in upcomingCampaigns" :key="c.id" style="padding:8px 0;border-bottom:1px solid var(--border-color)">
                  <div style="font-weight:500">{{ c.name }}</div>
                  <div style="font-size:var(--text-sm);color:var(--text-tertiary)">{{ c.type }} · {{ c.startDate }}</div>
                </div>
                <div v-if="!upcomingCampaigns.length" style="padding:16px;text-align:center;color:var(--text-tertiary)">暂无近期活动</div>
              </div>
            </div>
          </div>
        </div>

        <div>
          <div class="workbench-section">
            <div class="workbench-section-title">培育任务</div>
            <div class="card-flat">
              <div class="card-body">
                <div v-for="t in nurtureTasks" :key="t.id" style="padding:8px 0;border-bottom:1px solid var(--border-color)">
                  <div style="font-weight:500">{{ t.leadName }}</div>
                  <div style="font-size:var(--text-sm);color:var(--text-tertiary)">{{ t.action }} · 截止 {{ t.dueDate }}</div>
                </div>
                <div v-if="!nurtureTasks.length" style="padding:16px;text-align:center;color:var(--text-tertiary)">暂无培育任务</div>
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

function formatAmount(n) { return n >= 10000 ? (n / 10000).toFixed(1) + '万' : n?.toLocaleString() || '0' }
</script>
