<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h2 class="page-title">日报 / 周报</h2>
        <p class="page-desc">销售 · 售前 · 交付 · 售后四角色工作报告，关联客户 / 商机 / 项目 / 工单</p>
      </div>
      <button class="btn btn-primary" @click="openCreate">+ 写报告</button>
    </div>

    <div class="customer-filters">
      <div class="filter-chip" :class="{ active: typeFilter === '' }" @click="typeFilter = ''">全部</div>
      <div class="filter-chip" :class="{ active: typeFilter === 'daily' }" @click="typeFilter = 'daily'">日报</div>
      <div class="filter-chip" :class="{ active: typeFilter === 'weekly' }" @click="typeFilter = 'weekly'">周报</div>
      <span style="width:1px;height:18px;background:var(--border);margin:0 6px"></span>
      <div class="filter-chip" :class="{ active: roleFilter === '' }" @click="roleFilter = ''">全部角色</div>
      <div class="filter-chip" :class="{ active: roleFilter === 'sales' }" @click="roleFilter = 'sales'">销售</div>
      <div class="filter-chip" :class="{ active: roleFilter === 'presales' }" @click="roleFilter = 'presales'">售前</div>
      <div class="filter-chip" :class="{ active: roleFilter === 'delivery' }" @click="roleFilter = 'delivery'">交付</div>
      <div class="filter-chip" :class="{ active: roleFilter === 'support' }" @click="roleFilter = 'support'">售后</div>
      <span style="width:1px;height:18px;background:var(--border);margin:0 6px"></span>
      <div class="filter-chip" :class="{ active: mineOnly }" @click="mineOnly = !mineOnly">只看我的</div>
    </div>

    <div v-if="summary" class="report-summary">
      <span class="report-summary-title">「{{ summary.reportType === 'daily' ? '今日日报' : summary.reportDate + ' 周报' }}」提交情况</span>
      <span v-for="r in summary.byRole" :key="r.roleType" class="report-summary-item">
        {{ roleLabel(r.roleType) }}：
        <b :style="{ color: r.submitted > 0 ? '#0a7d55' : 'var(--danger)' }">{{ r.submitted }}</b>
        <span v-if="r.authors && r.authors.length" style="color:var(--text-tertiary)">（{{ r.authors.join('、') }}）</span>
      </span>
    </div>

    <div v-if="loading" style="text-align:center;padding:40px;color:var(--text-tertiary)">加载中...</div>
    <div class="table-wrap" v-else>
      <table class="table">
        <thead>
          <tr>
            <th>日期</th><th>类型</th><th>角色</th><th>提交人</th>
            <th>关联实体</th><th>工作内容</th><th>工时</th><th>状态</th><th></th>
          </tr>
        </thead>
        <tbody>
          <tr v-if="reports.length === 0">
            <td colspan="9" style="text-align:center;padding:32px;color:var(--text-tertiary)">暂无报告</td>
          </tr>
          <tr v-for="w in reports" :key="w.id">
            <td style="white-space:nowrap">{{ w.reportDate }}</td>
            <td><span class="badge" :class="w.reportType === 'daily' ? 'badge-info' : 'badge-warning'">{{ typeLabel(w.reportType) }}</span></td>
            <td>{{ roleLabel(w.roleType) }}</td>
            <td>{{ w.authorName || '—' }}</td>
            <td style="max-width:280px">
              <span v-if="w.projectName" class="mini-tag">项目 {{ w.projectName }}</span>
              <span v-if="w.opportunityName" class="mini-tag">商机 {{ w.opportunityName }}</span>
              <span v-if="w.customerName" class="mini-tag">客户 {{ w.customerName }}</span>
              <span v-if="w.ticketNumber" class="mini-tag">工单 {{ w.ticketNumber }}</span>
              <span v-if="!w.projectName && !w.opportunityName && !w.customerName && !w.ticketNumber">—</span>
            </td>
            <td style="max-width:320px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap" :title="w.done">{{ w.done }}</td>
            <td>{{ w.hours || '—' }}</td>
            <td><span class="badge" :class="w.status === 'submitted' ? 'badge-success' : 'badge-default'">{{ w.status === 'submitted' ? '已提交' : '草稿' }}</span></td>
            <td style="white-space:nowrap">
              <button class="btn-ghost btn-sm" @click="openEdit(w)">编辑</button>
              <button v-if="w.status !== 'submitted'" class="btn-ghost btn-sm btn-action" @click="submit(w)">提交</button>
              <button class="btn-ghost btn-sm" @click="remove(w)">✕</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- 写报告弹窗 -->
    <Teleport to="body">
      <div v-if="showModal" class="modal-overlay" @click.self="showModal = false">
        <div class="modal" style="width:680px;max-width:94vw">
          <div class="modal-header">
            <h3>{{ editing ? '编辑报告' : '写报告' }}</h3>
            <button class="btn-ghost btn-sm" @click="showModal = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">类型 *</label>
                <select class="form-input" v-model="form.reportType">
                  <option value="daily">日报</option>
                  <option value="weekly">周报</option>
                </select>
              </div>
              <div class="form-group">
                <label class="form-label">角色 *</label>
                <select class="form-input" v-model="form.roleType">
                  <option value="sales">销售</option>
                  <option value="presales">售前</option>
                  <option value="delivery">交付</option>
                  <option value="support">售后</option>
                </select>
              </div>
              <div class="form-group">
                <label class="form-label">{{ form.reportType === 'daily' ? '日期 *' : '周次 *（如 2026-W36）' }}</label>
                <input v-if="form.reportType === 'daily'" type="date" class="form-input" v-model="form.reportDate">
                <input v-else class="form-input" v-model="form.reportDate" placeholder="2026-W36">
              </div>
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">关联项目</label>
                <select class="form-input" v-model="form.projectId">
                  <option value="">— 不关联 —</option>
                  <option v-for="p in projects" :key="p.id" :value="p.id">{{ p.name }}</option>
                </select>
              </div>
              <div class="form-group">
                <label class="form-label">关联商机</label>
                <select class="form-input" v-model="form.opportunityId">
                  <option value="">— 不关联 —</option>
                  <option v-for="o in opportunities" :key="o.id" :value="o.id">{{ o.name }}</option>
                </select>
              </div>
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">关联客户</label>
                <select class="form-input" v-model="form.customerId">
                  <option value="">— 不关联 —</option>
                  <option v-for="c in customers" :key="c.id" :value="c.id">{{ c.name }}</option>
                </select>
              </div>
              <div class="form-group">
                <label class="form-label">关联工单</label>
                <select class="form-input" v-model="form.ticketId">
                  <option value="">— 不关联 —</option>
                  <option v-for="t in tickets" :key="t.id" :value="t.id">{{ t.ticketNumber }} · {{ t.title }}</option>
                </select>
              </div>
            </div>
            <div class="form-group">
              <label class="form-label">{{ form.reportType === 'daily' ? '今日完成 *' : '本周完成 *' }}</label>
              <textarea class="form-input" rows="4" v-model="form.done" placeholder="完成了哪些工作、推进到什么状态"></textarea>
            </div>
            <div class="form-group">
              <label class="form-label">{{ form.reportType === 'daily' ? '明日计划' : '下周计划' }}</label>
              <textarea class="form-input" rows="3" v-model="form.plan"></textarea>
            </div>
            <div class="form-row">
              <div class="form-group" style="flex:2">
                <label class="form-label">问题与所需支持</label>
                <textarea class="form-input" rows="2" v-model="form.issues"></textarea>
              </div>
              <div class="form-group" style="flex:1">
                <label class="form-label">投入工时</label>
                <input type="number" min="0" step="0.5" class="form-input" v-model.number="form.hours">
              </div>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showModal = false">取消</button>
            <button class="btn btn-primary" :disabled="!form.done || !form.reportDate || saving" @click="save">{{ saving ? '保存中...' : '保存' }}</button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted, watch } from 'vue'
import { api } from '@/stores/app'
import { useAppStore } from '@/stores/app'
import { useToast } from '@/composables/useToast'

const toast = useToast()
const appStore = useAppStore()

const reports = ref([])
const loading = ref(true)
const typeFilter = ref('')
const roleFilter = ref('')
const mineOnly = ref(false)
const summary = ref(null)

const projects = ref([])
const opportunities = ref([])
const customers = ref([])
const tickets = ref([])

const showModal = ref(false)
const editing = ref(null)
const saving = ref(false)
const form = reactive({
  reportType: 'daily', roleType: 'sales', reportDate: '',
  projectId: '', opportunityId: '', customerId: '', ticketId: '',
  done: '', plan: '', issues: '', hours: null
})

const roleLabel = (r) => ({ sales: '销售', presales: '售前', delivery: '交付', support: '售后' }[r] || r)
const typeLabel = (t) => ({ daily: '日报', weekly: '周报' }[t] || t)

const today = () => new Date().toISOString().slice(0, 10)

async function load() {
  loading.value = true
  try {
    const params = {}
    if (typeFilter.value) params.reportType = typeFilter.value
    if (roleFilter.value) params.roleType = roleFilter.value
    if (mineOnly.value && appStore.user) params.authorId = appStore.user.id
    const res = await api.get('/work-reports', { params })
    reports.value = res.data || []
  } catch (e) {
    toast.error('加载报告失败')
  } finally {
    loading.value = false
  }
}

async function loadSummary() {
  try {
    const res = await api.get('/work-reports/summary', { params: { reportType: 'daily', reportDate: today() } })
    summary.value = res.data
  } catch (e) { /* 摘要非关键 */ }
}

async function loadRefs() {
  const safe = (p) => p.then(r => r.data || []).catch(() => [])
  const [ps, os, cs, ts] = await Promise.all([
    safe(api.get('/projects')),
    safe(api.get('/opportunities')),
    safe(api.get('/customers')),
    safe(api.get('/all/support-tickets'))
  ])
  projects.value = ps
  opportunities.value = os
  customers.value = cs
  tickets.value = ts
}

function resetForm() {
  Object.assign(form, {
    reportType: 'daily', roleType: 'sales', reportDate: today(),
    projectId: '', opportunityId: '', customerId: '', ticketId: '',
    done: '', plan: '', issues: '', hours: null
  })
}

function openCreate() {
  editing.value = null
  resetForm()
  showModal.value = true
}

function openEdit(w) {
  editing.value = w
  Object.assign(form, {
    reportType: w.reportType, roleType: w.roleType, reportDate: w.reportDate,
    projectId: w.projectId || '', opportunityId: w.opportunityId || '',
    customerId: w.customerId || '', ticketId: w.ticketId || '',
    done: w.done, plan: w.plan || '', issues: w.issues || '', hours: w.hours || null
  })
  showModal.value = true
}

async function save() {
  saving.value = true
  const payload = {
    reportType: form.reportType, roleType: form.roleType, reportDate: form.reportDate,
    projectId: form.projectId, opportunityId: form.opportunityId,
    customerId: form.customerId, ticketId: form.ticketId,
    done: form.done, plan: form.plan, issues: form.issues, hours: form.hours
  }
  try {
    if (editing.value) {
      await api.put(`/work-reports/${editing.value.id}`, payload)
      toast.success('已更新')
    } else {
      await api.post('/work-reports', payload)
      toast.success('已保存')
    }
    showModal.value = false
    load(); loadSummary()
  } catch (e) {
    toast.error(e?.response?.data?.message || '保存失败')
  } finally {
    saving.value = false
  }
}

async function submit(w) {
  try {
    await api.post(`/work-reports/${w.id}/submit`)
    toast.success('已提交')
    load(); loadSummary()
  } catch (e) {
    toast.error('提交失败')
  }
}

async function remove(w) {
  if (!confirm('确定删除该报告？')) return
  try {
    await api.delete(`/work-reports/${w.id}`)
    toast.success('已删除')
    load(); loadSummary()
  } catch (e) {
    toast.error('删除失败')
  }
}

watch([typeFilter, roleFilter, mineOnly], load)
onMounted(() => {
  load()
  loadSummary()
  loadRefs()
})
</script>

<style scoped>
.page-header {
  display: flex; align-items: flex-start; justify-content: space-between;
  margin-bottom: var(--sp-4);
}
.page-title { font-family: var(--font-display); font-size: 20px; font-weight: 700; color: var(--ink); }
.page-desc { font-size: 13px; color: var(--text-tertiary); margin-top: 4px; }
.report-summary {
  display: flex; flex-wrap: wrap; gap: 8px 18px; align-items: center;
  padding: 10px 14px; margin-bottom: var(--sp-3);
  background: var(--surface-2); border: 1px solid var(--border);
  border-radius: var(--r-md); font-size: 13px; color: var(--text);
}
.report-summary-title { font-weight: 600; color: var(--ink); }
.mini-tag {
  display: inline-block; font-size: 11px; padding: 1px 7px; margin: 1px 4px 1px 0;
  border-radius: var(--r-sm); background: var(--neutral-soft); color: var(--text-2);
}
</style>
