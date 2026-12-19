<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ $t('workbench.portal.title') }}</h1>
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
          <div class="stat-label">{{ $t('workbench.ceo.activeProjects') }}</div>
          <div class="stat-value">{{ activeProjects.length }}</div>
        </div>
        <div class="stat-card accent">
          <div class="stat-label">{{ $t('workbench.portal.pendingAcceptance') }}</div>
          <div class="stat-value">{{ pendingAcceptance.length }}</div>
        </div>
        <div class="stat-card info">
          <div class="stat-label">{{ $t('workbench.portal.myTickets') }}</div>
          <div class="stat-value">{{ myTickets.length }}</div>
        </div>
        <div class="stat-card">
          <div class="stat-label">{{ $t('workbench.portal.satisfaction') }}</div>
          <div class="stat-value">{{ satisfactionScore }}</div>
        </div>
      </div>

      <div class="workbench-main">
        <div>
          <div class="workbench-section">
            <div class="workbench-section-title">{{ $t('workbench.portal.projectProgress') }}</div>
            <div class="card-flat">
              <div class="card-body">
                <table class="table">
                  <thead><tr><th>{{ $t('workbench.bidding.colProject') }}</th><th>{{ $t('workbench.portal.colProgress') }}</th><th>{{ $t('workbench.pm.colAssignee') }}</th><th>{{ $t('workbench.portal.colExpectedDelivery') }}</th></tr></thead>
                  <tbody>
                    <tr v-for="p in activeProjects" :key="p.id">
                      <td>{{ p.name }}</td>
                      <td>
                        <div style="display:flex;align-items:center;gap:8px">
                          <div class="progress-bar" style="width:80px"><div class="progress-fill" :style="{ width: p.progress + '%' }"></div></div>
                          <span>{{ p.progress }}%</span>
                        </div>
                      </td>
                      <td>{{ p.manager }}</td>
                      <td>{{ p.expectedDelivery }}</td>
                    </tr>
                    <tr v-if="!activeProjects.length"><td colspan="4" style="text-align:center;color:var(--text-tertiary)">{{ $t('workbench.portal.noActiveProjects') }}</td></tr>
                  </tbody>
                </table>
              </div>
            </div>
          </div>

          <div class="workbench-section">
            <div class="workbench-section-title">{{ $t('workbench.portal.myTickets') }}</div>
            <div class="card-flat">
              <div class="card-body">
                <table class="table">
                  <thead><tr><th>{{ $t('workbench.csm.colTicketTitle') }}</th><th>{{ $t('workbench.portal.colType') }}</th><th>{{ $t('common.status') }}</th><th>{{ $t('workbench.portal.colCreatedAt') }}</th></tr></thead>
                  <tbody>
                    <tr v-for="tk in myTickets" :key="tk.id">
                      <td>{{ tk.title }}</td>
                      <td>{{ tk.type }}</td>
                      <td><span class="badge badge-info">{{ tk.status }}</span></td>
                      <td>{{ tk.createdAt }}</td>
                    </tr>
                    <tr v-if="!myTickets.length"><td colspan="4" style="text-align:center;color:var(--text-tertiary)">{{ $t('workbench.portal.noTickets') }}</td></tr>
                  </tbody>
                </table>
              </div>
            </div>
          </div>
        </div>

        <div>
          <div class="workbench-section">
            <div class="workbench-section-title">{{ $t('workbench.portal.pendingDeliverables') }}</div>
            <div class="card-flat">
              <div class="card-body">
                <div v-for="d in pendingAcceptance" :key="d.id" style="padding:8px 0;border-bottom:1px solid var(--border-color)">
                  <div style="font-weight:500">{{ d.name }}</div>
                  <div style="font-size:var(--text-sm);color:var(--text-tertiary)">{{ d.projectName }} · {{ $t('workbench.portal.submittedOn') }} {{ d.submitDate }}</div>
                </div>
                <div v-if="!pendingAcceptance.length" style="padding:16px;text-align:center;color:var(--text-tertiary)">{{ $t('workbench.portal.noPendingDeliverables') }}</div>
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
const projects = ref([])
const tickets = ref([])

const activeProjects = computed(() => projects.value.filter(p => p.status === 'active').slice(0, 10))
const pendingAcceptance = computed(() => projects.value.filter(p => p.pendingAcceptance).slice(0, 5).map(p => ({ id: p.id, name: p.acceptanceName || p.name, projectName: p.name, submitDate: p.acceptanceDate })))
const myTickets = computed(() => tickets.value.slice(0, 10))
const satisfactionScore = computed(() => {
  const scores = tickets.value.map(tk => tk.satisfaction).filter(Boolean)
  if (!scores.length) return '-'
  return (scores.reduce((s, v) => s + v, 0) / scores.length).toFixed(1)
})

onMounted(async () => {
  try {
    const [pRes, tRes] = await Promise.all([api.get('/projects'), api.get('/all/support-tickets')])
    projects.value = pRes.data || []
    tickets.value = tRes.data || []
  } catch { /* 使用空数据 */ } finally {
    loading.value = false
  }
})

function formatAmount(n) { return n >= 10000 ? (n / 10000).toFixed(1) + t('workbench.exec.unitWan') : n?.toLocaleString() || '0' }
</script>
