<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">全局仪表盘</h1>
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
          <div class="stat-label">总收入</div>
          <div class="stat-value">¥{{ formatAmount(dashboard.totalRevenue) }}</div>
        </div>
        <div class="stat-card accent">
          <div class="stat-label">客户总数</div>
          <div class="stat-value">{{ dashboard.customerCount }}</div>
        </div>
        <div class="stat-card info">
          <div class="stat-label">活跃商机</div>
          <div class="stat-value">{{ dashboard.activeOpportunities }}</div>
        </div>
        <div class="stat-card danger">
          <div class="stat-label">进行中项目</div>
          <div class="stat-value">{{ dashboard.activeProjects }}</div>
        </div>
      </div>

      <div class="workbench-main">
        <div>
          <div class="workbench-section">
            <div class="workbench-section-title">本月签约合同</div>
            <div class="card-flat">
              <div class="card-body">
                <table class="table">
                  <thead><tr><th>合同名称</th><th>客户</th><th>金额</th><th>签约日期</th></tr></thead>
                  <tbody>
                    <tr v-for="c in recentContracts" :key="c.id">
                      <td>{{ c.name }}</td>
                      <td>{{ c.customerName }}</td>
                      <td>¥{{ formatAmount(c.amount) }}</td>
                      <td>{{ c.signDate }}</td>
                    </tr>
                    <tr v-if="!recentContracts.length"><td colspan="4" style="text-align:center;color:var(--text-tertiary)">暂无数据</td></tr>
                  </tbody>
                </table>
              </div>
            </div>
          </div>

          <div class="workbench-section">
            <div class="workbench-section-title">收入趋势</div>
            <div class="card-flat">
              <div class="card-body">
                <p style="color:var(--text-secondary)">本月收入: ¥{{ formatAmount(dashboard.monthlyRevenue) }} | 季度收入: ¥{{ formatAmount(dashboard.quarterlyRevenue) }}</p>
                <p style="color:var(--text-tertiary);font-size:var(--text-sm)">同比{{ dashboard.yoyGrowth >= 0 ? '增长' : '下降' }} {{ Math.abs(dashboard.yoyGrowth) }}%</p>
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
import { useAppStore, api } from '@/stores/app'
import { useDataStore } from '@/stores/data'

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

function formatAmount(n) { return n >= 10000 ? (n / 10000).toFixed(1) + '万' : n?.toLocaleString() || '0' }
</script>
