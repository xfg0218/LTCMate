<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ tr('sla.monitorTitle') }}</h1>
        <p class="page-subtitle">{{ tr('sla.monitorSubtitle') }}</p>
      </div>
      <div class="page-actions">
        <button class="btn btn-outline" @click="loadData">{{ tr('sla.refreshData') }}</button>
      </div>
    </div>

    <div v-if="loading" style="text-align:center;padding:60px;color:var(--text-tertiary)">
      <div style="font-size:24px;margin-bottom:8px">...</div>
      <div>{{ tr('common.loading') }}</div>
    </div>

    <template v-else>
      <!-- KPI 卡片 -->
      <div class="workbench-grid">
        <div class="stat-card">
          <div class="stat-label">{{ tr('sla.compliance') }}</div>
          <div class="stat-value" :style="{ color: slaRateColor }">
            {{ slaRateText }}
          </div>
          <div class="stat-change" :class="slaRate == null ? '' : (slaRate >= 95 ? 'up' : 'down')">
            {{ tr('sla.trackedTickets', { count: slaTracked }) }}
          </div>
        </div>
        <div class="stat-card accent">
          <div class="stat-label">{{ tr('sla.avgResponseTime') }}</div>
          <div class="stat-value">{{ tr('sla.hours', { value: avgResponseHours }) }}</div>
          <div class="stat-change up">{{ tr('sla.responseTarget') }}</div>
        </div>
        <div class="stat-card info">
          <div class="stat-label">{{ tr('sla.avgResolutionTime') }}</div>
          <div class="stat-value">{{ tr('sla.hours', { value: avgResolutionHours }) }}</div>
        </div>
        <div class="stat-card danger">
          <div class="stat-label">{{ tr('sla.breachedTicketCount') }}</div>
          <div class="stat-value">{{ breached }}</div>
          <div class="stat-change down">{{ tr('sla.totalTicketCount', { count: total }) }}</div>
        </div>
      </div>

      <div class="dashboard-grid">
        <!-- 优先级分布 -->
        <div class="card-flat">
          <h3 class="card-title">{{ tr('sla.priorityDistribution') }}</h3>
          <div class="dist-list">
            <div v-for="(count, key) in byPriority" :key="key" class="dist-row">
              <span class="dist-label">
                <span class="badge" :class="priorityClass(key)">{{ key }}</span>
              </span>
              <div class="dist-bar-track">
                <div class="dist-bar-fill" :style="{ width: distWidth(count, byPriority) + '%' }"></div>
              </div>
              <span class="dist-value">{{ count }}</span>
            </div>
            <div v-if="Object.keys(byPriority).length === 0" class="empty-hint">{{ tr('common.noData') }}</div>
          </div>
        </div>

        <!-- 状态分布 -->
        <div class="card-flat">
          <h3 class="card-title">{{ tr('sla.statusDistribution') }}</h3>
          <div class="dist-list">
            <div v-for="(count, key) in byStatus" :key="key" class="dist-row">
              <span class="dist-label">{{ statusLabel(key) }}</span>
              <div class="dist-bar-track">
                <div class="dist-bar-fill" :style="{ width: distWidth(count, byStatus) + '%', background: statusColor(key) }"></div>
              </div>
              <span class="dist-value">{{ count }}</span>
            </div>
            <div v-if="Object.keys(byStatus).length === 0" class="empty-hint">{{ tr('common.noData') }}</div>
          </div>
        </div>
      </div>

      <!-- SLA 违约记录 -->
      <div class="card-flat" style="margin-top:20px">
        <h3 class="card-title">{{ tr('sla.escalatedTickets') }}</h3>
        <div class="table-wrap" style="border:none">
          <table class="table">
            <thead>
              <tr>
                <th>{{ tr('sla.ticket') }}</th>
                <th>{{ tr('sla.customer') }}</th>
                <th>{{ tr('sla.priority') }}</th>
                <th>{{ tr('sla.status') }}</th>
                <th>{{ tr('sla.stage') }}</th>
                <th>{{ tr('sla.breached') }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="t in slaTickets" :key="t.id">
                <td style="font-weight:500;color:var(--ink)">{{ t.title }}</td>
                <td>{{ t.customerName || '-' }}</td>
                <td><span class="badge" :class="priorityClass(t.priority)">{{ t.priority }}</span></td>
                <td>{{ statusLabel(t.status) }}</td>
                <td>
                  <span class="badge" :class="slaStageClass(t.slaWarnStage)">{{ t.slaWarnStage || '-' }}</span>
                </td>
                <td>
                  <span v-if="t.slaBreached" class="badge badge-danger">{{ tr('sla.breached') }}</span>
                  <span v-else class="badge badge-success">{{ tr('sla.normal') }}</span>
                </td>
              </tr>
              <tr v-if="slaTickets.length === 0">
                <td colspan="6" style="text-align:center;padding:40px;color:var(--text-tertiary)">
                  {{ tr('sla.noEscalatedTickets') }}
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <!-- 满意度 -->
      <div class="card-flat" style="margin-top:20px">
        <h3 class="card-title">{{ tr('sla.customerSatisfaction') }}</h3>
        <div style="display:flex;align-items:center;gap:24px;padding:16px 0">
          <div style="font-size:48px;font-weight:700;color:var(--primary)">
            {{ avgSatisfaction || '-' }}
          </div>
          <div>
            <div style="font:var(--text-sm);color:var(--text-secondary)">{{ tr('sla.avgSatisfaction') }}</div>
            <div style="font:var(--text-xs);color:var(--text-tertiary);margin-top:4px">
              {{ tr('sla.ticketSummary', { resolved, open }) }}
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
import { api } from '@/stores/app'
import { useToast } from '@/composables/useToast'

const { t: tr } = useI18n()
const toast = useToast()
const loading = ref(true)
const stats = ref({})
const slaTickets = ref([])

const total = computed(() => stats.value.total || 0)
const open = computed(() => stats.value.open || 0)
const resolved = computed(() => stats.value.resolved || 0)
const breached = computed(() => stats.value.breached || 0)
const slaTracked = computed(() => stats.value.slaTracked || 0)
// #24：无完结样本时后端返回 null，显示"-"而非假 100%
const slaRate = computed(() => stats.value.slaCompliancePct == null ? null : Number(stats.value.slaCompliancePct))
const slaRateText = computed(() => slaRate.value == null ? '-' : tr('sla.percentage', { value: slaRate.value }))
const slaRateColor = computed(() => slaRate.value == null ? 'var(--text-tertiary)' : slaRate.value >= 95 ? 'var(--success)' : slaRate.value >= 80 ? 'var(--warning)' : 'var(--danger)')
const avgResolutionHours = computed(() => stats.value.avgResolutionHours ? Number(stats.value.avgResolutionHours).toFixed(1) : '-')
const avgResponseHours = computed(() => stats.value.avgResponseHours ? Number(stats.value.avgResponseHours).toFixed(1) : '-')
const avgSatisfaction = computed(() => stats.value.avgSatisfaction ? Number(stats.value.avgSatisfaction).toFixed(1) : '-')
// #24：后端 byPriority/byStatus 为 [{k,v}] 数组，转对象供模板遍历
function kvListToMap(list) {
  const out = {}
  for (const item of Array.isArray(list) ? list : []) out[item.k] = item.v
  return out
}
const byPriority = computed(() => kvListToMap(stats.value.byPriority))
const byStatus = computed(() => kvListToMap(stats.value.byStatus))

function priorityClass(p) {
  return { P0: 'badge-danger', P1: 'badge-warning', P2: 'badge-primary', P3: 'badge-neutral' }[p] || 'badge-neutral'
}
function statusLabel(s) {
  const keys = ['open', 'assigned', 'in_progress', 'waiting', 'reopened', 'escalated', 'resolved', 'verified', 'closed']
  return keys.includes(s) ? tr('sla.ticketStatus.' + s) : s
}
function statusColor(s) {
  return { open: 'var(--primary)', assigned: 'var(--primary)', in_progress: 'var(--warning)', waiting: 'var(--text-tertiary)', reopened: 'var(--warning)', escalated: 'var(--danger)', resolved: 'var(--success)', verified: 'var(--success)', closed: 'var(--text-tertiary)' }[s] || 'var(--primary)'
}
function slaStageClass(stage) {
  return { '50': 'badge-primary', '80': 'badge-warning', '100': 'badge-danger' }[stage] || 'badge-neutral'
}
function distWidth(count, map) {
  const max = Math.max(...Object.values(map), 1)
  return Math.max((count / max) * 100, count > 0 ? 3 : 0)
}

async function loadData() {
  loading.value = true
  try {
    // #24：全量工单列表路由为 /all/support-tickets（/support-tickets 无列表端点）
    const [statsRes, ticketsRes] = await Promise.all([
      api.get('/support-tickets/stats'),
      api.get('/all/support-tickets?status=escalated'),
    ])
    stats.value = statsRes.data.data || {}
    // 也加载有 SLA 违约标记的工单
    const breachedRes = await api.get('/all/support-tickets?slaBreached=true')
    const escalated = ticketsRes.data.data || []
    const breachedList = breachedRes.data.data || []
    const map = new Map()
    for (const t of [...escalated, ...breachedList]) { map.set(t.id, t) }
    slaTickets.value = Array.from(map.values())
  } catch (e) {
    toast.error(tr('sla.loadDashboardFailed'))
  } finally {
    loading.value = false
  }
}

onMounted(loadData)
</script>

<style scoped>
.dashboard-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 20px; margin-top: 20px; }
.card-flat { background: var(--surface); border: 1px solid var(--border-light); border-radius: var(--radius); padding: 20px; }
.card-title { font: var(--text-base); font-weight: 600; margin: 0 0 16px; }

.dist-list { display: flex; flex-direction: column; gap: 10px; }
.dist-row { display: flex; align-items: center; gap: 12px; }
.dist-label { width: 60px; flex-shrink: 0; font: var(--text-sm); color: var(--text-secondary); }
.dist-bar-track { flex: 1; height: 20px; background: var(--bg-muted); border-radius: 4px; overflow: hidden; }
.dist-bar-fill { height: 100%; background: var(--primary); border-radius: 4px; transition: width 0.5s ease; }
.dist-value { width: 40px; text-align: right; font: var(--text-sm); font-weight: 600; color: var(--ink); flex-shrink: 0; }
.empty-hint { text-align: center; padding: 20px; color: var(--text-tertiary); font: var(--text-sm); }

.table-wrap { background: var(--surface); border: 1px solid var(--border-light); border-radius: var(--radius); overflow: hidden; }
.table { width: 100%; border-collapse: collapse; }
.table th { text-align: left; padding: 12px 16px; font: var(--text-xs); font-weight: 600; text-transform: uppercase; letter-spacing: 0.05em; color: var(--text-tertiary); border-bottom: 1px solid var(--border-light); background: var(--bg-muted); }
.table td { padding: 12px 16px; font: var(--text-sm); color: var(--text-secondary); border-bottom: 1px solid var(--border-light); }
.table tr:last-child td { border-bottom: none; }
.table tbody tr:hover { background: var(--bg-muted); }

.badge { display: inline-block; padding: 2px 10px; border-radius: 100px; font: var(--text-xs); font-weight: 600; }
.badge-success { background: color-mix(in srgb, var(--success, #10b981) 15%, transparent); color: var(--success, #10b981); }
.badge-danger { background: color-mix(in srgb, var(--danger, #ef4444) 15%, transparent); color: var(--danger, #ef4444); }
.badge-primary { background: color-mix(in srgb, var(--primary) 15%, transparent); color: var(--primary); }
.badge-warning { background: color-mix(in srgb, var(--warning, #f59e0b) 15%, transparent); color: var(--warning, #f59e0b); }
.badge-neutral { background: var(--bg-muted); color: var(--text-tertiary); }

@media (max-width: 768px) { .dashboard-grid { grid-template-columns: 1fr; } }
</style>
