<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">SLA 监控看板</h1>
        <p class="page-subtitle">服务等级协议达标率、违约记录与升级分布</p>
      </div>
      <div class="page-actions">
        <button class="btn btn-outline" @click="loadData">刷新数据</button>
      </div>
    </div>

    <div v-if="loading" style="text-align:center;padding:60px;color:var(--text-tertiary)">
      <div style="font-size:24px;margin-bottom:8px">...</div>
      <div>加载中...</div>
    </div>

    <template v-else>
      <!-- KPI 卡片 -->
      <div class="workbench-grid">
        <div class="stat-card">
          <div class="stat-label">SLA 达标率</div>
          <div class="stat-value" :style="{ color: slaRate >= 95 ? 'var(--success)' : slaRate >= 80 ? 'var(--warning)' : 'var(--danger)' }">
            {{ slaRate }}%
          </div>
          <div class="stat-change" :class="slaRate >= 95 ? 'up' : 'down'">
            {{ slaTracked }} 个 SLA 跟踪工单
          </div>
        </div>
        <div class="stat-card accent">
          <div class="stat-label">平均响应时间</div>
          <div class="stat-value">{{ avgResponseHours }}h</div>
          <div class="stat-change up">目标 < 2h</div>
        </div>
        <div class="stat-card info">
          <div class="stat-label">平均解决时间</div>
          <div class="stat-value">{{ avgResolutionHours }}h</div>
        </div>
        <div class="stat-card danger">
          <div class="stat-label">违约工单</div>
          <div class="stat-value">{{ breached }}</div>
          <div class="stat-change down">{{ total }} 个工单总量</div>
        </div>
      </div>

      <div class="dashboard-grid">
        <!-- 优先级分布 -->
        <div class="card-flat">
          <h3 class="card-title">优先级分布</h3>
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
            <div v-if="Object.keys(byPriority).length === 0" class="empty-hint">暂无数据</div>
          </div>
        </div>

        <!-- 状态分布 -->
        <div class="card-flat">
          <h3 class="card-title">状态分布</h3>
          <div class="dist-list">
            <div v-for="(count, key) in byStatus" :key="key" class="dist-row">
              <span class="dist-label">{{ statusLabel(key) }}</span>
              <div class="dist-bar-track">
                <div class="dist-bar-fill" :style="{ width: distWidth(count, byStatus) + '%', background: statusColor(key) }"></div>
              </div>
              <span class="dist-value">{{ count }}</span>
            </div>
            <div v-if="Object.keys(byStatus).length === 0" class="empty-hint">暂无数据</div>
          </div>
        </div>
      </div>

      <!-- SLA 违约记录 -->
      <div class="card-flat" style="margin-top:20px">
        <h3 class="card-title">SLA 升级/违约工单</h3>
        <div class="table-wrap" style="border:none">
          <table class="table">
            <thead>
              <tr>
                <th>工单</th>
                <th>客户</th>
                <th>优先级</th>
                <th>状态</th>
                <th>SLA 阶段</th>
                <th>违约</th>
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
                  <span v-if="t.slaBreached" class="badge badge-danger">违约</span>
                  <span v-else class="badge badge-success">正常</span>
                </td>
              </tr>
              <tr v-if="slaTickets.length === 0">
                <td colspan="6" style="text-align:center;padding:40px;color:var(--text-tertiary)">
                  暂无 SLA 升级/违约工单
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>

      <!-- 满意度 -->
      <div class="card-flat" style="margin-top:20px">
        <h3 class="card-title">客户满意度</h3>
        <div style="display:flex;align-items:center;gap:24px;padding:16px 0">
          <div style="font-size:48px;font-weight:700;color:var(--primary)">
            {{ avgSatisfaction || '-' }}
          </div>
          <div>
            <div style="font:var(--text-sm);color:var(--text-secondary)">平均满意度评分</div>
            <div style="font:var(--text-xs);color:var(--text-tertiary);margin-top:4px">
              已解决 {{ resolved }} 个工单 · 开放 {{ open }} 个
            </div>
          </div>
        </div>
      </div>
    </template>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { api } from '@/stores/app'
import { useToast } from '@/composables/useToast'

const toast = useToast()
const loading = ref(true)
const stats = ref({})
const slaTickets = ref([])

const total = computed(() => stats.value.total || 0)
const open = computed(() => stats.value.open || 0)
const resolved = computed(() => stats.value.resolved || 0)
const breached = computed(() => stats.value.breached || 0)
const slaTracked = computed(() => stats.value.slaTracked || 0)
const slaRate = computed(() => stats.value.slaCompliancePct || 0)
const avgResolutionHours = computed(() => stats.value.avgResolutionHours ? Number(stats.value.avgResolutionHours).toFixed(1) : '-')
const avgResponseHours = computed(() => stats.value.avgResponseHours ? Number(stats.value.avgResponseHours).toFixed(1) : '-')
const avgSatisfaction = computed(() => stats.value.avgSatisfaction ? Number(stats.value.avgSatisfaction).toFixed(1) : '-')
const byPriority = computed(() => stats.value.byPriority || {})
const byStatus = computed(() => stats.value.byStatus || {})

function priorityClass(p) {
  return { P0: 'badge-danger', P1: 'badge-warning', P2: 'badge-primary', P3: 'badge-neutral' }[p] || 'badge-neutral'
}
function statusLabel(s) {
  return { open: '待处理', in_progress: '处理中', escalated: '已升级', resolved: '已解决', closed: '已关闭', pending_verify: '待验证' }[s] || s
}
function statusColor(s) {
  return { open: 'var(--primary)', in_progress: 'var(--warning)', escalated: 'var(--danger)', resolved: 'var(--success)', closed: 'var(--text-tertiary)' }[s] || 'var(--primary)'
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
    const [statsRes, ticketsRes] = await Promise.all([
      api.get('/support-tickets/stats'),
      api.get('/support-tickets?status=escalated'),
    ])
    stats.value = statsRes.data.data || {}
    // 也加载有 SLA 违约标记的工单
    const breachedRes = await api.get('/support-tickets?slaBreached=true')
    const escalated = ticketsRes.data.data || []
    const breachedList = breachedRes.data.data || []
    const map = new Map()
    for (const t of [...escalated, ...breachedList]) { map.set(t.id, t) }
    slaTickets.value = Array.from(map.values())
  } catch (e) {
    toast.error('加载 SLA 数据失败')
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
