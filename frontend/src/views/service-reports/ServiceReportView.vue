<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">服务报告</h1>
        <p class="page-subtitle">运维月报 / 季度 / 年度报告 · 服务改进计划跟踪（每月 1 日自动生成）</p>
      </div>
      <div class="page-actions">
        <button class="btn btn-primary" @click="openGenerate">+ 生成报告</button>
      </div>
    </div>

    <div class="contract-summary">
      <div class="stat-card"><div class="stat-label">报告总数</div><div class="stat-value">{{ reports.length }}</div></div>
      <div class="stat-card info"><div class="stat-label">草稿</div><div class="stat-value">{{ countBy('status', 'draft') }}</div></div>
      <div class="stat-card accent"><div class="stat-label">已发布</div><div class="stat-value">{{ countBy('status', 'published') }}</div></div>
      <div class="stat-card warning"><div class="stat-label">自动生成</div><div class="stat-value">{{ reports.filter(r => r.isAuto).length }}</div></div>
      <div class="stat-card danger"><div class="stat-label">待改进项</div><div class="stat-value">{{ plans.filter(p => p.status !== 'done' && p.status !== 'cancelled').length }}</div></div>
    </div>

    <div class="tab-bar">
      <button class="tab-item" :class="{ active: tab === 'reports' }" @click="tab = 'reports'">服务报告</button>
      <button class="tab-item" :class="{ active: tab === 'plans' }" @click="tab = 'plans'">改进计划</button>
    </div>

    <template v-if="tab === 'reports'">
      <div class="customer-filters">
        <div class="filter-chip" :class="{ active: typeFilter === '' }" @click="typeFilter = ''">全部</div>
        <div class="filter-chip" :class="{ active: typeFilter === 'monthly' }" @click="typeFilter = 'monthly'">月度</div>
        <div class="filter-chip" :class="{ active: typeFilter === 'quarterly' }" @click="typeFilter = 'quarterly'">季度</div>
        <div class="filter-chip" :class="{ active: typeFilter === 'annual' }" @click="typeFilter = 'annual'">年度</div>
      </div>
      <div class="table-wrap">
        <table class="table">
          <thead>
            <tr><th>编号</th><th>客户</th><th>类型</th><th>周期</th><th>工单</th><th>SLA 达成率</th><th>满意度</th><th>状态</th><th></th></tr>
          </thead>
          <tbody>
            <tr v-for="r in filteredReports" :key="r.id">
              <td><span style="font-family:var(--font-mono);font-size:12px">{{ r.reportNumber }}</span></td>
              <td>{{ r.customerName || r.customerId?.slice(0, 8) }}</td>
              <td>{{ typeLabel(r.reportType) }}</td>
              <td>{{ r.period }}</td>
              <td>{{ r.ticketTotal }}（已解决 {{ r.ticketResolved }}）</td>
              <td>{{ Number(r.slaCompliancePct || 0).toFixed(1) }}%</td>
              <td>{{ r.avgSatisfaction ? Number(r.avgSatisfaction).toFixed(1) : '-' }}</td>
              <td><span class="badge" :class="r.status === 'published' ? 'badge-success' : 'badge-warning'">{{ r.status === 'published' ? '已发布' : '草稿' }}</span></td>
              <td style="white-space:nowrap">
                <button class="btn-ghost btn-sm" @click="openDetail(r)">详情</button>
                <button v-if="r.status !== 'published'" class="btn-ghost btn-sm" @click="publish(r)">发布</button>
                <button class="btn-ghost btn-sm" @click="remove(r.id)">✕</button>
              </td>
            </tr>
            <tr v-if="!filteredReports.length"><td colspan="9" style="text-align:center;color:var(--text-tertiary)">暂无报告</td></tr>
          </tbody>
        </table>
      </div>
    </template>

    <template v-if="tab === 'plans'">
      <div class="page-actions" style="margin:12px 0">
        <button class="btn btn-ghost" @click="openPlan()">+ 新建改进项</button>
      </div>
      <div class="table-wrap">
        <table class="table">
          <thead><tr><th>改进项</th><th>客户</th><th>优先级</th><th>截止</th><th>状态</th><th></th></tr></thead>
          <tbody>
            <tr v-for="p in plans" :key="p.id">
              <td>{{ p.title }}</td>
              <td>{{ customerName(p.customerId) }}</td>
              <td><span class="badge" :class="p.priority === 'high' ? 'badge-danger' : p.priority === 'low' ? 'badge-default' : 'badge-warning'">{{ { high: '高', medium: '中', low: '低' }[p.priority] || p.priority }}</span></td>
              <td>{{ p.dueDate || '-' }}</td>
              <td><span class="badge" :class="planBadge(p.status)">{{ planStatusLabel(p.status) }}</span></td>
              <td style="white-space:nowrap">
                <button v-if="p.status === 'open'" class="btn-ghost btn-sm" @click="advancePlan(p, 'in_progress')">开始</button>
                <button v-if="p.status === 'in_progress'" class="btn-ghost btn-sm" @click="advancePlan(p, 'done')">完成</button>
                <button class="btn-ghost btn-sm" @click="removePlan(p.id)">✕</button>
              </td>
            </tr>
            <tr v-if="!plans.length"><td colspan="6" style="text-align:center;color:var(--text-tertiary)">暂无改进项</td></tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- 生成报告弹窗 -->
    <div v-if="showGenerate" class="modal-overlay" @click.self="showGenerate = false">
      <div class="modal">
        <div class="modal-header"><h2>生成服务报告</h2><button class="btn-ghost" @click="showGenerate = false">✕</button></div>
        <div class="modal-body">
          <div class="form-group"><label>客户 *</label>
            <select class="form-input" v-model="genForm.customerId">
              <option value="" disabled>选择客户</option>
              <option v-for="c in customers" :key="c.id" :value="c.id">{{ c.name }}</option>
            </select>
          </div>
          <div class="form-grid2">
            <div class="form-group"><label>类型</label>
              <select class="form-input" v-model="genForm.reportType">
                <option value="monthly">运维月报</option><option value="quarterly">季度报告</option><option value="annual">年度报告</option>
              </select>
            </div>
            <div class="form-group"><label>周期</label><input class="form-input" v-model="genForm.period" :placeholder="periodPlaceholder" /></div>
          </div>
          <p style="font-size:12px;color:var(--text-tertiary)">按周期自动汇总工单 / SLA / 故障 / 满意度 / 健康度；同客户同周期不重复生成。</p>
        </div>
        <div class="modal-footer">
          <button class="btn btn-ghost" @click="showGenerate = false">取消</button>
          <button class="btn btn-primary" @click="handleGenerate" :disabled="!genForm.customerId">生成</button>
        </div>
      </div>
    </div>

    <!-- 报告详情弹窗 -->
    <div v-if="showDetail" class="modal-overlay" @click.self="showDetail = false">
      <div class="modal" style="max-width:640px">
        <div class="modal-header"><h2>{{ detail.reportNumber }} · {{ detail.customerName }}</h2><button class="btn-ghost" @click="showDetail = false">✕</button></div>
        <div class="modal-body">
          <div class="form-grid2">
            <div class="form-group"><label>类型 / 周期</label><div>{{ typeLabel(detail.reportType) }} · {{ detail.period }}</div></div>
            <div class="form-group"><label>健康度</label><div>{{ detail.healthScore ?? '-' }}</div></div>
            <div class="form-group"><label>工单</label><div>{{ detail.ticketTotal }}（已解决 {{ detail.ticketResolved }}）</div></div>
            <div class="form-group"><label>SLA 达成率 / 故障</label><div>{{ Number(detail.slaCompliancePct || 0).toFixed(1) }}% / {{ detail.incidentCount }}</div></div>
          </div>
          <div class="form-group"><label>运维工作总结</label><textarea class="form-input" rows="4" v-model="detail.opsSummary"></textarea></div>
          <div class="form-group"><label>改进建议</label><textarea class="form-input" rows="3" v-model="detail.improvement"></textarea></div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-ghost" @click="showDetail = false">取消</button>
          <button class="btn btn-primary" @click="saveDetail">保存</button>
        </div>
      </div>
    </div>

    <!-- 改进项弹窗 -->
    <div v-if="showPlan" class="modal-overlay" @click.self="showPlan = false">
      <div class="modal">
        <div class="modal-header"><h2>新建改进项</h2><button class="btn-ghost" @click="showPlan = false">✕</button></div>
        <div class="modal-body">
          <div class="form-group"><label>标题 *</label><input class="form-input" v-model="planForm.title" /></div>
          <div class="form-group"><label>客户 *</label>
            <select class="form-input" v-model="planForm.customerId">
              <option value="" disabled>选择客户</option>
              <option v-for="c in customers" :key="c.id" :value="c.id">{{ c.name }}</option>
            </select>
          </div>
          <div class="form-grid2">
            <div class="form-group"><label>优先级</label>
              <select class="form-input" v-model="planForm.priority"><option value="high">高</option><option value="medium">中</option><option value="low">低</option></select>
            </div>
            <div class="form-group"><label>截止日期</label><input class="form-input" type="date" v-model="planForm.dueDate" /></div>
          </div>
          <div class="form-group"><label>改进措施</label><textarea class="form-input" rows="3" v-model="planForm.measures"></textarea></div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-ghost" @click="showPlan = false">取消</button>
          <button class="btn btn-primary" @click="savePlan" :disabled="!planForm.title || !planForm.customerId">保存</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { api } from '@/stores/app'

const tab = ref('reports')
const typeFilter = ref('')
const reports = ref([])
const plans = ref([])
const customers = ref([])
const customerMap = ref({})
const showGenerate = ref(false)
const genForm = ref({})
const showDetail = ref(false)
const detail = ref({})
const showPlan = ref(false)
const planForm = ref({})

const filteredReports = computed(() => typeFilter.value ? reports.value.filter(r => r.reportType === typeFilter.value) : reports.value)
const countBy = (k, v) => reports.value.filter(r => r[k] === v).length
const customerName = id => customerMap.value[id] || (id ? id.slice(0, 8) : '-')
const typeLabel = t => ({ monthly: '运维月报', quarterly: '季度报告', annual: '年度报告' })[t] || t
const planStatusLabel = s => ({ open: '待处理', in_progress: '进行中', done: '已完成', cancelled: '已取消' })[s] || s
const planBadge = s => ({ open: 'badge-warning', in_progress: 'badge-info', done: 'badge-success', cancelled: 'badge-default' })[s] || 'badge-default'
const periodPlaceholder = computed(() => genForm.value.reportType === 'quarterly' ? '如 2026-Q3' : genForm.value.reportType === 'annual' ? '如 2026' : '如 2026-07')

function openGenerate() {
  const now = new Date()
  genForm.value = { customerId: '', reportType: 'monthly', period: now.toISOString().slice(0, 7) }
  showGenerate.value = true
}
async function handleGenerate() {
  try {
    await api.post('/service-reports/generate', genForm.value)
    showGenerate.value = false
    await loadData()
  } catch (e) { alert(e.response?.data?.message || '生成失败') }
}
function openDetail(r) { detail.value = { ...r }; showDetail.value = true }
async function saveDetail() {
  await api.put(`/service-reports/${detail.value.id}`, { opsSummary: detail.value.opsSummary, improvement: detail.value.improvement })
  showDetail.value = false
  await loadData()
}
async function publish(r) {
  await api.put(`/service-reports/${r.id}`, { status: 'published' })
  await loadData()
}
async function remove(id) {
  if (!confirm('确认删除该报告？')) return
  await api.delete(`/service-reports/${id}`)
  await loadData()
}
function openPlan() { planForm.value = { priority: 'medium' }; showPlan.value = true }
async function savePlan() {
  await api.post('/service-improvement-plans', planForm.value)
  showPlan.value = false
  await loadData()
}
async function advancePlan(p, status) {
  await api.put(`/service-improvement-plans/${p.id}`, { status })
  await loadData()
}
async function removePlan(id) {
  if (!confirm('确认删除该改进项？')) return
  await api.delete(`/service-improvement-plans/${id}`)
  await loadData()
}

async function loadData() {
  const [rp, pp, cp] = await Promise.all([
    api.get('/service-reports'),
    api.get('/service-improvement-plans'),
    api.get('/customers'),
  ])
  reports.value = rp.data?.data || []
  plans.value = pp.data?.data || []
  customers.value = cp.data?.data || []
  customerMap.value = Object.fromEntries(customers.value.map(c => [c.id, c.name]))
}
onMounted(loadData)
</script>

<style scoped>
.form-grid2 { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; }
</style>
