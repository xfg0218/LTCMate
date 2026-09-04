<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">客户生命周期</h1>
        <p class="page-subtitle">阶段分布 · 流失风险 · NPS 趋势 · 客户赢回计划（每日自动重算）</p>
      </div>
      <div class="page-actions">
        <button class="btn btn-primary" v-perm="'customer:edit'" @click="openPlan()">+ 新建赢回计划</button>
      </div>
    </div>

    <div class="contract-summary">
      <div class="stat-card"><div class="stat-label">客户总数</div><div class="stat-value">{{ totalCustomers }}</div></div>
      <div class="stat-card info"><div class="stat-label">成长 + 成熟期</div><div class="stat-value">{{ stageCount('growth') + stageCount('mature') }}</div></div>
      <div class="stat-card warning"><div class="stat-label">衰退期</div><div class="stat-value">{{ stageCount('decline') }}</div></div>
      <div class="stat-card danger"><div class="stat-label">已流失 / 高风险</div><div class="stat-value">{{ stageCount('lost') }} / {{ riskCount('red') }}</div></div>
      <div class="stat-card accent"><div class="stat-label">赢回中 / 已赢回</div><div class="stat-value">{{ stats.winbackOpen || 0 }} / {{ stats.winbackWon || 0 }}</div></div>
    </div>

    <div class="lifecycle-grid">
      <!-- 阶段分布 -->
      <div class="card">
        <div class="card-header"><h3>生命周期阶段分布</h3></div>
        <div class="card-body" style="display:flex;flex-direction:column;gap:10px;">
          <div v-for="s in stageOrder" :key="s.key" style="display:flex;align-items:center;gap:10px;">
            <span style="width:64px;font-size:13px;text-align:right;color:var(--text-secondary)">{{ s.label }}</span>
            <div class="progress-bar" style="flex:1">
              <div class="progress-fill" :style="{ width: stagePct(s.key) + '%', background: s.color }"></div>
            </div>
            <span style="width:56px;font-size:13px;font-weight:600;">{{ stageCount(s.key) }} 家</span>
          </div>
        </div>
      </div>

      <!-- 流失风险 -->
      <div class="card">
        <div class="card-header"><h3>流失风险分布</h3></div>
        <div class="card-body" style="display:flex;flex-direction:column;gap:10px;">
          <div v-for="rk in riskOrder" :key="rk.key" style="display:flex;align-items:center;gap:10px;">
            <span style="width:64px;font-size:13px;text-align:right;color:var(--text-secondary)">{{ rk.label }}</span>
            <div class="progress-bar" style="flex:1">
              <div class="progress-fill" :style="{ width: riskPct(rk.key) + '%', background: rk.color }"></div>
            </div>
            <span style="width:56px;font-size:13px;font-weight:600;">{{ riskCount(rk.key) }} 家</span>
          </div>
          <p style="font-size:12px;color:var(--text-tertiary);margin-top:4px;">高风险（红）客户建议优先安排关怀拜访或创建赢回计划。</p>
        </div>
      </div>
    </div>

    <!-- NPS 趋势 -->
    <div class="card" style="margin-top:16px;">
      <div class="card-header"><h3>NPS 趋势（按调研周期均值）</h3></div>
      <div class="card-body">
        <div v-if="!npsTrend.length" style="color:var(--text-tertiary);font-size:13px;padding:12px 0;">暂无 NPS 调研数据</div>
        <div v-else class="bar-chart">
          <div v-for="bar in npsTrend" :key="bar.period" class="bar-item">
            <div class="bar-value">{{ bar.avgNps.toFixed(1) }}（{{ bar.cnt }}份）</div>
            <div class="bar-track">
              <div class="bar-fill" :style="{ height: npsPct(bar.avgNps) + '%' }"></div>
            </div>
            <div class="bar-label">{{ bar.period }}</div>
          </div>
        </div>
      </div>
    </div>

    <!-- 赢回计划 -->
    <div class="card" style="margin-top:16px;">
      <div class="card-header"><h3>客户赢回计划</h3></div>
      <div class="card-body">
        <div class="table-wrap">
          <table class="table">
            <thead>
              <tr><th>客户</th><th>计划名称</th><th>策略</th><th>开始日期</th><th>状态</th><th></th></tr>
            </thead>
            <tbody>
              <tr v-for="p in plans" :key="p.id">
                <td>{{ customerName(p.customerId) }}</td>
                <td>{{ p.planName }}</td>
                <td style="max-width:280px;font-size:13px;color:var(--text-secondary);">{{ p.strategy || '-' }}</td>
                <td style="font-size:12px;">{{ p.startDate || '-' }}</td>
                <td><span class="badge" :class="planBadge(p.status)">{{ planLabel(p.status) }}</span>
                  <div v-if="p.wonDate" style="font-size:11px;color:var(--text-tertiary);">赢回于 {{ p.wonDate }}</div>
                </td>
                <td style="white-space:nowrap">
                  <button v-if="p.status === 'open'" class="btn-ghost btn-sm" v-perm="'customer:edit'" @click="advance(p, 'in_progress')">启动</button>
                  <button v-if="p.status === 'in_progress'" class="btn-ghost btn-sm" v-perm="'customer:edit'" @click="advance(p, 'won')">赢回成功</button>
                  <button v-if="p.status === 'in_progress'" class="btn-ghost btn-sm" v-perm="'customer:edit'" @click="advance(p, 'lost')">失败</button>
                  <button class="btn-ghost btn-sm" v-perm="'customer:edit'" @click="removePlan(p.id)">✕</button>
                </td>
              </tr>
              <tr v-if="!plans.length"><td colspan="6" style="text-align:center;color:var(--text-tertiary)">暂无赢回计划（衰退/流失客户被重算为活跃阶段时将自动生成）</td></tr>
            </tbody>
          </table>
        </div>
      </div>
    </div>

    <!-- 新建赢回计划弹窗 -->
    <div v-if="showPlan" class="modal-overlay" @click.self="showPlan = false">
      <div class="modal">
        <div class="modal-header"><h2>新建赢回计划</h2><button class="btn-ghost" @click="showPlan = false">✕</button></div>
        <div class="modal-body">
          <div class="form-group"><label>客户 *</label>
            <select class="form-input" v-model="planForm.customerId">
              <option value="" disabled>选择客户</option>
              <option v-for="c in customers" :key="c.id" :value="c.id">{{ c.name }}</option>
            </select>
          </div>
          <div class="form-group"><label>计划名称 *</label><input class="form-input" v-model="planForm.planName" placeholder="如：XX公司挽回方案" /></div>
          <div class="form-group"><label>策略</label><textarea class="form-input" rows="3" v-model="planForm.strategy" placeholder="挽回策略与关键动作"></textarea></div>
          <div class="form-group"><label>开始日期</label><input class="form-input" type="date" v-model="planForm.startDate" /></div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-ghost" @click="showPlan = false">取消</button>
          <button class="btn btn-primary" @click="savePlan" :disabled="!planForm.customerId || !planForm.planName">创建</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { api } from '@/stores/app'

const stats = ref({})
const npsTrend = ref([])
const plans = ref([])
const customers = ref([])
const customerMap = ref({})
const showPlan = ref(false)
const planForm = ref({})

const stageOrder = [
  { key: 'new', label: '新客户', color: '#3b82f6' },
  { key: 'growth', label: '成长期', color: '#10b981' },
  { key: 'mature', label: '成熟期', color: '#6366f1' },
  { key: 'decline', label: '衰退期', color: '#f59e0b' },
  { key: 'lost', label: '已流失', color: '#ef4444' },
  { key: 'none', label: '未设置', color: '#9ca3af' },
]
const riskOrder = [
  { key: 'none', label: '低风险', color: '#10b981' },
  { key: 'yellow', label: '黄色预警', color: '#f59e0b' },
  { key: 'red', label: '高风险', color: '#ef4444' },
]

const byStage = computed(() => stats.value.byStage || [])
const byRisk = computed(() => stats.value.byChurnRisk || [])
const totalCustomers = computed(() => byStage.value.reduce((s, x) => s + Number(x.v || 0), 0))
const stageCount = k => Number(byStage.value.find(x => x.k === k)?.v || 0)
const riskCount = k => Number(byRisk.value.find(x => x.k === k)?.v || 0)
const stagePct = k => totalCustomers.value ? (stageCount(k) / totalCustomers.value * 100).toFixed(1) : 0
const riskPct = k => totalCustomers.value ? (riskCount(k) / totalCustomers.value * 100).toFixed(1) : 0
const npsPct = v => Math.max(4, Math.min(100, ((Number(v) + 100) / 200) * 100))

const customerName = id => customerMap.value[id] || (id ? id.slice(0, 8) : '-')
const planLabel = s => ({ open: '待启动', in_progress: '进行中', won: '已赢回', lost: '已失败', cancelled: '已取消' })[s] || s
const planBadge = s => ({ open: 'badge-warning', in_progress: 'badge-info', won: 'badge-success', lost: 'badge-danger', cancelled: 'badge-default' })[s] || 'badge-default'

function openPlan() {
  planForm.value = { customerId: '', planName: '', strategy: '', startDate: new Date().toISOString().slice(0, 10) }
  showPlan.value = true
}
async function savePlan() {
  try {
    await api.post('/winback-plans', planForm.value)
    showPlan.value = false
    await loadData()
  } catch (e) { alert(e.response?.data?.message || '创建失败') }
}
async function advance(p, status) {
  await api.put(`/winback-plans/${p.id}`, { status })
  await loadData()
}
async function removePlan(id) {
  if (!confirm('确认删除该赢回计划？')) return
  await api.delete(`/winback-plans/${id}`)
  await loadData()
}

async function loadData() {
  try {
    const [st, nps, wp, cp] = await Promise.all([
      api.get('/lifecycle/stats'),
      api.get('/nps/trend'),
      api.get('/winback-plans'),
      api.get('/customers'),
    ])
    stats.value = st.data?.data || {}
    npsTrend.value = nps.data?.data || []
    plans.value = wp.data?.data || []
    customers.value = cp.data?.data || []
    customerMap.value = Object.fromEntries(customers.value.map(c => [c.id, c.name]))
  } catch (e) { alert(e.response?.data?.message || '加载失败') }
}
onMounted(loadData)
</script>

<style scoped>
.lifecycle-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 16px; margin-top: 12px; }
@media (max-width: 900px) { .lifecycle-grid { grid-template-columns: 1fr; } }
.bar-chart { display: flex; align-items: flex-end; gap: 12px; height: 180px; padding: 8px 0; overflow-x: auto; }
.bar-item { flex: 1; min-width: 56px; display: flex; flex-direction: column; align-items: center; height: 100%; }
.bar-value { font-size: 10px; color: var(--text-tertiary); margin-bottom: 4px; white-space: nowrap; }
.bar-track { flex: 1; width: 100%; max-width: 40px; background: var(--bg-muted, #f3f4f6); border-radius: 4px 4px 0 0; display: flex; align-items: flex-end; overflow: hidden; }
.bar-fill { width: 100%; background: var(--primary); border-radius: 4px 4px 0 0; min-height: 4px; transition: height 0.3s; }
.bar-label { font-size: 11px; color: var(--text-secondary); margin-top: 4px; }
</style>
