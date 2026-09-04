<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">项目交付</h1>
        <p class="page-subtitle">管理项目立项、里程碑、任务、风险与交付物</p>
      </div>
      <div class="page-actions">
        <button class="btn btn-primary" v-perm="'project:edit'" @click="openCreate">+ 新建项目</button>
      </div>
    </div>

    <div class="contract-summary">
      <div class="stat-card"><div class="stat-label">项目总数</div><div class="stat-value">{{ projects.length }}</div></div>
      <div class="stat-card accent"><div class="stat-label">进行中</div><div class="stat-value">{{ statusCount('in_progress') }}</div></div>
      <div class="stat-card info"><div class="stat-label">已完工</div><div class="stat-value">{{ statusCount('completed') }}</div></div>
      <div class="stat-card danger"><div class="stat-label">延期</div><div class="stat-value">{{ delayedCount }}</div></div>
    </div>

    <div class="customer-filters">
      <div class="search-box">
        <span class="search-icon">⌕</span>
        <input class="form-input" v-model="search" placeholder="搜索项目..." />
      </div>
      <div class="filter-chip" :class="{ active: statusFilter === 'all' }" @click="statusFilter = 'all'">全部</div>
      <div class="filter-chip" :class="{ active: statusFilter === 'initiated' }" @click="statusFilter = 'initiated'">立项中</div>
      <div class="filter-chip" :class="{ active: statusFilter === 'in_progress' }" @click="statusFilter = 'in_progress'">进行中</div>
      <div class="filter-chip" :class="{ active: statusFilter === 'completed' }" @click="statusFilter = 'completed'">已完工</div>
      <div class="filter-chip" :class="{ active: statusFilter === 'suspended' }" @click="statusFilter = 'suspended'">暂停</div>
    </div>

    <div v-if="loading" style="text-align:center;padding:40px;color:var(--text-tertiary)">加载中...</div>

    <template v-else>
      <div class="table-wrap">
        <table class="table">
          <thead>
            <tr>
              <th>项目编号</th><th>项目名称</th><th>客户</th><th>项目经理</th>
              <th>进度</th><th>预算</th><th>状态</th><th>健康度</th><th></th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="p in filteredProjects" :key="p.id">
              <td><span style="font-family:var(--font-mono);font-size:12px">{{ p.projectNumber }}</span></td>
              <td><router-link :to="`/projects/${p.id}`" class="table-link">{{ p.name }}</router-link></td>
              <td>{{ customerName(p.customerId) }}</td>
              <td>{{ p.projectManager || '-' }}</td>
              <td>
                <div class="progress-bar"><div class="progress-fill" :style="{ width: (p.progressPct || 0) + '%' }"></div></div>
                <span style="font-size:11px">{{ p.progressPct || 0 }}%</span>
              </td>
              <td>¥{{ (p.budgetAmount || 0).toLocaleString() }}</td>
              <td><span class="badge" :class="projStatusBadge(p.status)">{{ projStatusLabel(p.status) }}</span></td>
              <td><span class="health-dot" :class="'health-' + (p.healthStatus || 'green')"></span></td>
              <td>
                <button class="btn-ghost btn-sm" @click="openEdit(p)">✎</button>
                <button class="btn-ghost btn-sm" @click="handleDelete(p)">✕</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </template>

    <div v-if="showModal" class="modal-overlay" @click.self="showModal = false">
      <div class="modal" style="max-width:640px">
        <div class="modal-header"><h2>{{ editing ? '编辑项目' : '新建项目' }}</h2><button class="btn-ghost" @click="showModal = false">✕</button></div>
        <div class="modal-body">
          <div class="form-grid">
            <div class="form-group"><label>项目名称 *</label><input class="form-input" v-model="form.name" /></div>
            <div class="form-group"><label>客户ID</label><input class="form-input" v-model="form.customerId" /></div>
            <div class="form-group"><label>项目类型</label>
              <select class="form-input" v-model="form.projectType">
                <option value="">请选择</option>
                <option value="software">软件开发</option>
                <option value="implementation">系统实施</option>
                <option value="consulting">咨询服务</option>
                <option value="integration">系统集成</option>
                <option value="outsourcing">运维外包</option>
              </select>
            </div>
            <div class="form-group"><label>优先级</label>
              <select class="form-input" v-model="form.priority">
                <option value="high">高</option><option value="medium">中</option><option value="low">低</option>
              </select>
            </div>
            <div class="form-group"><label>预算金额</label><input class="form-input" type="number" v-model.number="form.budgetAmount" /></div>
            <div class="form-group"><label>开始日期</label><input class="form-input" type="date" v-model="form.startDate" /></div>
            <div class="form-group"><label>计划完工</label><input class="form-input" type="date" v-model="form.plannedEndDate" /></div>
            <div class="form-group"><label>合同ID</label><input class="form-input" v-model="form.contractId" /></div>
            <div class="form-group full"><label>描述</label><textarea class="form-input" v-model="form.description" rows="2"></textarea></div>
          </div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-ghost" @click="showModal = false">取消</button>
          <button class="btn btn-primary" @click="handleSave">保存</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useDataStore } from '@/stores/data'

const store = useDataStore()
const loading = ref(false)
const search = ref('')
const statusFilter = ref('all')
const showModal = ref(false)
const editing = ref(false)
const form = ref({})

const projects = computed(() => store.projects)
const filteredProjects = computed(() => {
  let list = projects.value
  if (search.value) {
    const s = search.value.toLowerCase()
    list = list.filter(p => p.name?.toLowerCase().includes(s) || p.projectNumber?.toLowerCase().includes(s))
  }
  if (statusFilter.value !== 'all') list = list.filter(p => p.status === statusFilter.value)
  return list
})
const statusCount = (s) => projects.value.filter(p => p.status === s).length
const delayedCount = computed(() => projects.value.filter(p => p.status === 'in_progress' && p.plannedEndDate && new Date(p.plannedEndDate) < new Date()).length)

function customerName(id) { const c = store.customers.find(c => c.id === id); return c ? c.name : id?.slice(0, 8) || '-' }
function projStatusLabel(s) { return { draft: '待立项', pending_initiation: '立项审批中', initiation_rejected: '立项驳回', initiated: '已立项', in_progress: '进行中', completed: '已完工', suspended: '暂停', cancelled: '已取消' }[s] || s }
function projStatusBadge(s) { return { draft: 'badge-default', pending_initiation: 'badge-warning', initiation_rejected: 'badge-danger', initiated: 'badge-default', in_progress: 'badge-info', completed: 'badge-success', suspended: 'badge-warning', cancelled: 'badge-danger' }[s] || 'badge-default' }

function openCreate() { editing.value = false; form.value = { priority: 'medium', status: 'initiated' }; showModal.value = true }
function openEdit(p) { editing.value = true; form.value = { ...p }; showModal.value = true }
async function handleSave() {
  if (!form.value.name) return
  if (editing.value) await store.updateProject(form.value.id, form.value)
  else await store.createProject(form.value)
  showModal.value = false
}
async function handleDelete(p) {
  if (!confirm(`确认删除项目"${p.name}"？`)) return
  await store.deleteProject(p.id)
}

onMounted(async () => {
  loading.value = true
  await Promise.all([store.fetchProjects(), store.fetchCustomers ? store.fetchCustomers() : Promise.resolve()])
  loading.value = false
})
</script>

<style scoped>
.form-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; }
.form-group.full { grid-column: 1 / -1; }
.progress-bar { width: 80px; height: 6px; background: var(--bg-secondary); border-radius: 3px; overflow: hidden; display: inline-block; vertical-align: middle; margin-right: 4px; }
.progress-fill { height: 100%; background: var(--primary-color); transition: width 0.3s; }
.health-dot { display: inline-block; width: 10px; height: 10px; border-radius: 50%; }
.health-green { background: #22c55e; }
.health-yellow { background: #f59e0b; }
.health-red { background: #ef4444; }
</style>
