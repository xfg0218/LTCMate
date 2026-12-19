<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ $t('workbench.sales.title') }}</h1>
        <p class="page-subtitle">{{ $t('workbench.subtitle', { name: appStore.userName }) }}</p>
      </div>
      <div class="page-actions">
        <button class="btn btn-outline" @click="$router.push('/customers')">+ {{ $t('workbench.sales.newCustomer') }}</button>
        <button class="btn btn-primary" @click="$router.push('/opportunities')">+ {{ $t('workbench.sales.newOpportunity') }}</button>
      </div>
    </div>

    <div v-if="loading" style="text-align:center;padding:60px;color:var(--text-tertiary)">
      <div style="font-size:24px;margin-bottom:8px">...</div>
      <div>{{ $t('common.loading') }}</div>
    </div>

    <template v-else>
      <!-- Stats Row -->
      <div class="workbench-grid">
        <div class="stat-card">
          <div class="stat-label">{{ $t('workbench.pipeline') }}</div>
          <div class="stat-value">¥{{ formatAmount(dataStore.weightedPipeline) }}</div>
          <div class="stat-change up">{{ activeOppCount }} {{ $t('workbench.activeOpps') }}</div>
        </div>
        <div class="stat-card accent">
          <div class="stat-label">{{ $t('workbench.sales.monthlyProgress') }}</div>
          <div class="stat-value">{{ monthlyProgress }}%</div>
          <div class="stat-change" :class="monthlyProgress >= 100 ? 'up' : 'down'">
            ¥{{ formatAmount(monthlyWonAmount) }} / ¥{{ formatAmount(monthlyTarget) }}
          </div>
        </div>
        <div class="stat-card info">
          <div class="stat-label">{{ $t('workbench.sales.todayFollowUps') }}</div>
          <div class="stat-value">{{ todayFollowUps.length }}</div>
          <div class="stat-change down">{{ $t('workbench.needsAction') }}</div>
        </div>
        <div class="stat-card danger">
          <div class="stat-label">{{ $t('workbench.pendingApprovals') }}</div>
          <div class="stat-value">{{ dataStore.pendingApprovals.length }}</div>
          <div class="stat-change down">{{ $t('workbench.needsAction') }}</div>
        </div>
      </div>

      <!-- Main Content -->
      <div class="workbench-main">
        <div>
          <!-- My Opportunities Board -->
          <div class="workbench-section">
            <div class="workbench-section-title">
              {{ $t('workbench.sales.myOpportunities') }}
              <button class="btn-ghost btn-sm" @click="$router.push('/opportunities')">{{ $t('common.viewAll') }} →</button>
            </div>
            <div class="card-flat">
              <div class="card-body">
                <div class="opp-board">
                  <div v-for="stage in oppStages" :key="stage.key" class="opp-stage-col">
                    <div class="opp-stage-header">
                      <span class="opp-stage-name">{{ stage.name }}</span>
                      <span class="opp-stage-count">{{ getOppsByStage(stage.key).length }}</span>
                    </div>
                    <div class="opp-stage-list">
                      <div v-for="opp in getOppsByStage(stage.key).slice(0, 3)" :key="opp.id" class="opp-card" @click="$router.push(`/opportunities/${opp.id}`)">
                        <div class="opp-card-title">{{ opp.name }}</div>
                        <div class="opp-card-amount">¥{{ formatAmount(opp.amount) }}</div>
                        <div class="opp-card-customer">{{ opp.customerName }}</div>
                      </div>
                      <div v-if="getOppsByStage(stage.key).length > 3" class="opp-more">
                        {{ $t('workbench.sales.moreCount', { n: getOppsByStage(stage.key).length - 3 }) }}
                      </div>
                      <div v-if="!getOppsByStage(stage.key).length" class="opp-empty">{{ $t('workbench.sales.stageEmpty') }}</div>
                    </div>
                  </div>
                </div>
              </div>
            </div>
          </div>

          <!-- Top Deals -->
          <div class="workbench-section">
            <div class="workbench-section-title">
              {{ $t('workbench.sales.topDeals') }}
              <button class="btn-ghost btn-sm" @click="$router.push('/opportunities')">{{ $t('common.viewAll') }} →</button>
            </div>
            <div class="card-flat">
              <div class="card-body">
                <table class="table">
                  <thead>
                    <tr>
                      <th>{{ $t('workbench.presales.colOppName') }}</th>
                      <th>{{ $t('workbench.presales.colCustomer') }}</th>
                      <th>{{ $t('workbench.presales.colAmount') }}</th>
                      <th>{{ $t('workbench.presales.colStage') }}</th>
                      <th>{{ $t('workbench.winRate') }}</th>
                    </tr>
                  </thead>
                  <tbody>
                    <tr v-for="opp in topDeals" :key="opp.id" @click="$router.push(`/opportunities/${opp.id}`)" style="cursor:pointer">
                      <td class="table-link">{{ opp.name }}</td>
                      <td>{{ opp.customerName }}</td>
                      <td>¥{{ formatAmount(opp.amount) }}</td>
                      <td><span class="badge badge-info">{{ opp.stageName }}</span></td>
                      <td>{{ opp.probability }}%</td>
                    </tr>
                  </tbody>
                </table>
              </div>
            </div>
          </div>
        </div>

        <!-- Right Sidebar -->
        <div>
          <!-- Onboarding Checklist（新手引导：10分钟首单录入，MVP v2 验收场景 7） -->
          <div v-if="onboardingDone < onboardingSteps.length" class="card" style="margin-bottom: var(--sp-4); border-color: var(--primary-color)">
            <div class="card-header">
              <h3>🚀 {{ $t('onboarding.title') }}</h3>
              <span class="badge badge-primary">{{ onboardingDone }}/{{ onboardingSteps.length }}</span>
            </div>
            <div class="card-body">
              <div class="onboard-list">
                <div
                  v-for="s in onboardingSteps"
                  :key="s.key"
                  class="onboard-item"
                  :class="{ done: s.done }"
                  @click="!s.done && $router.push(s.link)"
                >
                  <span class="onboard-check">{{ s.done ? '✓' : (s.index + 1) }}</span>
                  <span class="onboard-label">{{ $t(s.labelKey) }}</span>
                </div>
              </div>
              <div class="progress-bar" style="margin-top:12px">
                <div class="progress-fill" :style="{ width: (onboardingDone / onboardingSteps.length * 100) + '%' }"></div>
              </div>
            </div>
          </div>

          <!-- Quick Create -->
          <div class="card">
            <div class="card-header">
              <h3>{{ $t('workbench.sales.quickCreate') }}</h3>
            </div>
            <div class="card-body">
              <div class="quick-create-grid">
                <button class="quick-create-btn" @click="$router.push('/customers')">
                  <span class="quick-create-icon">🏢</span>
                  <span>{{ $t('workbench.sales.newCustomer') }}</span>
                </button>
                <button class="quick-create-btn" @click="$router.push('/opportunities')">
                  <span class="quick-create-icon">💼</span>
                  <span>{{ $t('workbench.sales.newOpportunity') }}</span>
                </button>
                <button class="quick-create-btn" @click="$router.push('/leads')">
                  <span class="quick-create-icon">📋</span>
                  <span>{{ $t('workbench.sales.newFollowUp') }}</span>
                </button>
              </div>
            </div>
          </div>

          <!-- Today's Follow-ups -->
          <div class="card" style="margin-top: var(--sp-4)">
            <div class="card-header">
              <h3>{{ $t('workbench.sales.todayFollowUps') }}</h3>
              <span class="badge badge-primary badge-dot">{{ todayFollowUps.length }}</span>
            </div>
            <div class="card-body">
              <div class="todo-list">
                <div v-for="fu in todayFollowUps" :key="fu.id" class="todo-item" @click="$router.push(`/opportunities/${fu.opportunityId}`)">
                  <div class="todo-check"></div>
                  <span class="todo-text">{{ fu.content }}</span>
                  <span class="todo-due">{{ fu.time }}</span>
                </div>
                <div v-if="!todayFollowUps.length" style="padding:16px;text-align:center;color:var(--text-tertiary)">{{ $t('workbench.sales.noFollowUpsToday') }}</div>
              </div>
            </div>
          </div>

          <!-- Quick Stats -->
          <div class="card" style="margin-top: var(--sp-4)">
            <div class="card-header">
              <h3>{{ $t('workbench.quickStats') }}</h3>
            </div>
            <div class="card-body">
              <div style="display:flex;flex-direction:column;gap:var(--sp-4)">
                <div>
                  <div style="display:flex;justify-content:space-between;margin-bottom:4px">
                    <span style="font:var(--text-xs);color:var(--text-secondary)">{{ $t('workbench.winRate') }}</span>
                    <span style="font:var(--text-xs);font-weight:600">{{ winRate }}%</span>
                  </div>
                  <div class="progress-bar"><div class="progress-fill" :style="{ width: winRate + '%' }"></div></div>
                </div>
                <div>
                  <div style="display:flex;justify-content:space-between;margin-bottom:4px">
                    <span style="font:var(--text-xs);color:var(--text-secondary)">{{ $t('workbench.quotaAttainment') }}</span>
                    <span style="font:var(--text-xs);font-weight:600">{{ monthlyProgress }}%</span>
                  </div>
                  <div class="progress-bar"><div class="progress-fill warning" :style="{ width: monthlyProgress + '%' }"></div></div>
                </div>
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
import { useAppStore } from '@/stores/app'
import { useDataStore } from '@/stores/data'
import { useToast } from '@/composables/useToast'

const { t, locale } = useI18n()
const appStore = useAppStore()
const dataStore = useDataStore()
const toast = useToast()
const loading = ref(true)

const oppStages = computed(() => [
  { key: 'discovery', name: t('opportunity.stage_discovery') },
  { key: 'qualification', name: t('opportunity.stage_qualification') },
  { key: 'proposal', name: t('opportunity.stage_proposal') },
  { key: 'negotiation', name: t('opportunity.stage_negotiation') },
  { key: 'closed_won', name: t('opportunity.stage_closed_won') },
])

const activeOppCount = computed(() => dataStore.opportunities.filter(o => !['closed_won', 'closed_lost'].includes(o.stage)).length)
const monthlyTarget = 10000000
const monthlyWonAmount = computed(() => {
  const now = new Date()
  const startOfMonth = new Date(now.getFullYear(), now.getMonth(), 1)
  return dataStore.opportunities
    .filter(o => o.stage === 'closed_won' && new Date(o.updatedAt) >= startOfMonth)
    .reduce((s, o) => s + o.amount, 0)
})
const monthlyProgress = computed(() => Math.min(100, Math.round(monthlyWonAmount.value / monthlyTarget * 100)))
const winRate = computed(() => {
  const total = dataStore.opportunities.length
  if (!total) return 0
  const won = dataStore.opportunities.filter(o => o.stage === 'closed_won').length
  return Math.round(won / total * 100)
})

const todayFollowUps = computed(() => {
  const today = new Date().toDateString()
  return dataStore.activities
    .filter(a => a.type === 'follow_up' && new Date(a.time).toDateString() === today)
    .slice(0, 5)
})

const topDeals = computed(() => {
  return dataStore.opportunities
    .filter(o => !['closed_won', 'closed_lost'].includes(o.stage))
    .sort((a, b) => b.amount - a.amount)
    .slice(0, 5)
    .map(o => ({
      ...o,
      stageName: oppStages.value.find(s => s.key === o.stage)?.name || o.stage,
      probability: o.probability || 50
    }))
})

function getOppsByStage(stage) {
  return dataStore.opportunities.filter(o => o.stage === stage)
}

// ── 新手引导清单（MVP v2 验收场景 7：首单录入路径） ──
const onboardingSteps = computed(() => {
  const hasCustomer = dataStore.customers.length > 0
  const hasRegInfo = dataStore.customers.some(c => c.creditCode || c.regSource)
  const hasOpp = dataStore.opportunities.length > 0
  const oppAdvanced = dataStore.opportunities.some(o => o.stage && o.stage !== 'discovery')
  const hasContract = dataStore.contracts.length > 0
  const hasApproval = dataStore.approvals.length > 0
  return [
    { key: 'customer', index: 0, labelKey: 'onboarding.s1', link: '/customers', done: hasCustomer },
    { key: 'reg', index: 1, labelKey: 'onboarding.s2', link: '/customers', done: hasRegInfo },
    { key: 'opp', index: 2, labelKey: 'onboarding.s3', link: '/opportunities', done: hasOpp },
    { key: 'stage', index: 3, labelKey: 'onboarding.s4', link: '/opportunities', done: oppAdvanced },
    { key: 'contract', index: 4, labelKey: 'onboarding.s5', link: '/contracts', done: hasContract },
    { key: 'approval', index: 5, labelKey: 'onboarding.s6', link: '/approvals', done: hasApproval },
  ]
})
const onboardingDone = computed(() => onboardingSteps.value.filter(s => s.done).length)

onMounted(async () => {
  try {
    await dataStore.ensure(['activities', 'approvals', 'contracts', 'customers', 'opportunities'])
  } catch (e) {
    toast.error(t('common.loadFailed'))
  } finally {
    loading.value = false
  }
})

function formatAmount(val) {
  if (val >= 10000) {
    return String(locale.value).startsWith('zh')
      ? (val / 10000).toFixed(1) + t('workbench.exec.unitWan')
      : (val / 1000).toFixed(0) + 'K'
  }
  return Math.round(val).toLocaleString()
}
</script>

<style scoped>
.opp-board {
  display: grid;
  grid-template-columns: repeat(5, 1fr);
  gap: var(--sp-3);
  min-height: 200px;
}
.opp-stage-col {
  background: var(--bg-secondary);
  border-radius: var(--radius-md);
  padding: var(--sp-3);
}
.opp-stage-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: var(--sp-3);
  padding-bottom: var(--sp-2);
  border-bottom: 1px solid var(--border-color);
}
.opp-stage-name {
  font-weight: 600;
  font-size: var(--text-sm);
}
.opp-stage-count {
  background: var(--primary-color);
  color: white;
  border-radius: 50%;
  width: 20px;
  height: 20px;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: var(--text-xs);
}
.opp-stage-list {
  display: flex;
  flex-direction: column;
  gap: var(--sp-2);
}
.opp-card {
  background: var(--bg-primary);
  border-radius: var(--radius-sm);
  padding: var(--sp-2);
  cursor: pointer;
  transition: transform 0.2s, box-shadow 0.2s;
}
.opp-card:hover {
  transform: translateY(-2px);
  box-shadow: var(--shadow-md);
}
.opp-card-title {
  font-weight: 500;
  font-size: var(--text-sm);
  margin-bottom: 4px;
  white-space: nowrap;
  overflow: hidden;
  text-overflow: ellipsis;
}
.opp-card-amount {
  color: var(--primary-color);
  font-weight: 600;
  font-size: var(--text-sm);
}
.opp-card-customer {
  color: var(--text-tertiary);
  font-size: var(--text-xs);
}
.opp-more {
  text-align: center;
  color: var(--text-tertiary);
  font-size: var(--text-xs);
  padding: var(--sp-2);
}
.opp-empty {
  text-align: center;
  color: var(--text-tertiary);
  font-size: var(--text-xs);
  padding: var(--sp-4);
}
.quick-create-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: var(--sp-3);
}
.quick-create-btn {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: var(--sp-2);
  padding: var(--sp-3);
  background: var(--bg-secondary);
  border: 1px solid var(--border-color);
  border-radius: var(--radius-md);
  cursor: pointer;
  transition: all 0.2s;
}
.quick-create-btn:hover {
  background: var(--primary-color);
  color: white;
  border-color: var(--primary-color);
}
.quick-create-icon {
  font-size: 24px;
}
.onboard-list { display: flex; flex-direction: column; gap: 8px; }
.onboard-item {
  display: flex; align-items: center; gap: 10px;
  padding: 6px 8px; border-radius: 8px; font-size: 13px; cursor: pointer;
}
.onboard-item:hover { background: var(--bg-secondary, #f7f7f8); }
.onboard-item.done { cursor: default; }
.onboard-item.done .onboard-label { color: var(--text-tertiary, #999); text-decoration: line-through; }
.onboard-check {
  width: 20px; height: 20px; border-radius: 50%; flex-shrink: 0;
  font-size: 11px; line-height: 20px; text-align: center;
  border: 1.5px solid var(--primary-color, #1a73e8); color: var(--primary-color, #1a73e8); font-weight: 700;
}
.onboard-item.done .onboard-check { background: #27ae60; border-color: #27ae60; color: #fff; }
</style>
