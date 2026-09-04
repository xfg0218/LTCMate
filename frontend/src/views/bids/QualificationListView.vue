<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">资质证件库</h1>
        <p class="page-subtitle">投标资质/证照台账（#224）；有效期 90/60/30 天分级预警与过期提醒由调度任务自动推送</p>
      </div>
      <div class="page-actions">
        <button class="btn btn-primary" v-perm="'bidding:edit'" @click="openCreate">+ 新增资质</button>
      </div>
    </div>

    <div class="contract-summary">
      <div class="stat-card"><div class="stat-label">资质总数</div><div class="stat-value">{{ list.length }}</div></div>
      <div class="stat-card accent"><div class="stat-label">临期（90 天内）</div><div class="stat-value">{{ expiringCount }}</div></div>
      <div class="stat-card" style="border-color:var(--danger-color,#dc2626)"><div class="stat-label">已过期</div><div class="stat-value">{{ expiredCount }}</div></div>
    </div>

    <div class="customer-filters">
      <div class="search-box">
        <span class="search-icon">⌕</span>
        <input class="form-input" v-model="search" placeholder="搜索名称/证书编号/发证机构" />
      </div>
      <div v-for="f in ['all', 'valid', 'expiring', 'expired']" :key="f" class="filter-chip" :class="{ active: filter === f }" @click="filter = f">
        {{ { all: '全部', valid: '有效', expiring: '临期', expired: '已过期' }[f] }}
      </div>
    </div>

    <div v-if="loading" style="text-align:center;padding:40px;color:var(--text-tertiary)">加载中...</div>

    <div v-else class="table-wrap">
      <table class="table">
        <thead>
          <tr><th>资质名称</th><th>类别</th><th>证书编号</th><th>发证机构</th><th>有效期至</th><th>负责人</th><th>状态</th><th></th></tr>
        </thead>
        <tbody>
          <tr v-if="!filtered.length"><td colspan="8" style="text-align:center;padding:32px;color:var(--text-tertiary)">暂无资质记录</td></tr>
          <tr v-for="q in filtered" :key="q.id">
            <td>
              {{ q.name }}
              <div v-if="q.remark" style="font-size:12px;color:var(--text-tertiary)">{{ q.remark }}</div>
            </td>
            <td>{{ categoryLabel(q.category) }}</td>
            <td style="font-family:var(--font-mono);font-size:12px">{{ q.certNo || '—' }}</td>
            <td>{{ q.issuer || '—' }}</td>
            <td>
              {{ q.expireDate ? q.expireDate.slice(0, 10) : '长期' }}
              <span v-if="daysLeft(q) !== null" class="days-hint" :class="{ warn: daysLeft(q) <= 30, danger: daysLeft(q) < 0 }">（{{ daysLeft(q) < 0 ? `已过期 ${-daysLeft(q)} 天` : `剩 ${daysLeft(q)} 天` }}）</span>
            </td>
            <td>{{ q.ownerName || '—' }}</td>
            <td><span class="badge" :class="statusBadge(q.status)">{{ statusLabel(q.status) }}</span></td>
            <td style="white-space:nowrap">
              <button class="btn-ghost btn-sm" v-perm="'bidding:edit'" @click="openEdit(q)">✎</button>
              <button class="btn-ghost btn-sm" v-perm="'bidding:edit'" @click="remove(q)">✕</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <Teleport to="body">
      <div v-if="showModal" class="modal-overlay" @click.self="showModal = false">
        <div class="modal" style="width:600px">
          <div class="modal-header"><h3>{{ editing ? '编辑资质' : '新增资质' }}</h3><button class="btn-ghost btn-icon" @click="showModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-group"><label class="form-label">资质名称 *</label><input class="form-input" v-model="form.name" placeholder="如：ISO9001 质量管理体系认证" /></div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">类别</label>
                <select class="form-input" v-model="form.category">
                  <option value="license">营业执照</option>
                  <option value="qualification">行业资质</option>
                  <option value="certification">人员证书</option>
                  <option value="iso">体系认证</option>
                  <option value="other">其他</option>
                </select>
              </div>
              <div class="form-group"><label class="form-label">证书编号</label><input class="form-input" v-model="form.certNo" /></div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">发证机构</label><input class="form-input" v-model="form.issuer" /></div>
              <div class="form-group"><label class="form-label">负责人</label><input class="form-input" v-model="form.ownerName" /></div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">发证日期</label><input class="form-input" type="date" v-model="form.issueDate" /></div>
              <div class="form-group"><label class="form-label">有效期至（留空=长期）</label><input class="form-input" type="date" v-model="form.expireDate" /></div>
            </div>
            <div class="form-group"><label class="form-label">附件链接</label><input class="form-input" v-model="form.fileUrl" placeholder="扫描件地址（可选）" /></div>
            <div class="form-group"><label class="form-label">备注</label><input class="form-input" v-model="form.remark" /></div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showModal = false">取消</button>
            <button class="btn btn-primary" @click="save" :disabled="!form.name || saving">{{ saving ? '...' : '保存' }}</button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { api } from '@/stores/app'
import { useToast } from '@/composables/useToast'

const toast = useToast()
const loading = ref(true)
const saving = ref(false)
const list = ref([])
const search = ref('')
const filter = ref('all')
const showModal = ref(false)
const editing = ref(null)
const form = reactive({ name: '', category: 'qualification', certNo: '', issuer: '', ownerName: '', issueDate: '', expireDate: '', fileUrl: '', remark: '' })

const categoryLabel = (c) => ({ license: '营业执照', qualification: '行业资质', certification: '人员证书', iso: '体系认证', other: '其他' }[c] || '其他')
const statusLabel = (s) => ({ valid: '有效', expiring: '临期', expired: '已过期' }[s] || s)
const statusBadge = (s) => ({ valid: 'badge-success', expiring: 'badge-warning', expired: 'badge-danger' }[s] || 'badge-default')

function daysLeft(q) {
  if (!q.expireDate) return null
  return Math.floor((new Date(q.expireDate) - Date.now()) / 86400000)
}

const expiringCount = computed(() => list.value.filter(q => q.status === 'expiring').length)
const expiredCount = computed(() => list.value.filter(q => q.status === 'expired').length)
const filtered = computed(() => {
  let out = list.value
  if (filter.value !== 'all') out = out.filter(q => q.status === filter.value)
  if (search.value) {
    const s = search.value.toLowerCase()
    out = out.filter(q => (q.name || '').toLowerCase().includes(s) || (q.certNo || '').toLowerCase().includes(s) || (q.issuer || '').toLowerCase().includes(s))
  }
  return out
})

async function load() {
  loading.value = true
  try {
    const res = await api.get('/qualifications')
    list.value = res.data?.data || []
  } catch (e) {
    toast.error('加载资质列表失败')
  } finally {
    loading.value = false
  }
}
onMounted(load)

function openCreate() {
  editing.value = null
  Object.assign(form, { name: '', category: 'qualification', certNo: '', issuer: '', ownerName: '', issueDate: '', expireDate: '', fileUrl: '', remark: '' })
  showModal.value = true
}
function openEdit(q) {
  editing.value = q
  Object.assign(form, { name: q.name, category: q.category || 'qualification', certNo: q.certNo || '', issuer: q.issuer || '', ownerName: q.ownerName || '', issueDate: (q.issueDate || '').slice(0, 10), expireDate: (q.expireDate || '').slice(0, 10), fileUrl: q.fileUrl || '', remark: q.remark || '' })
  showModal.value = true
}
async function save() {
  saving.value = true
  try {
    if (editing.value) {
      await api.put(`/qualifications/${editing.value.id}`, { ...form })
    } else {
      await api.post('/qualifications', { ...form })
    }
    toast.success('已保存')
    showModal.value = false
    await load()
  } catch (e) {
    toast.error(e.response?.data?.message || '保存失败')
  } finally {
    saving.value = false
  }
}
async function remove(q) {
  if (!confirm(`确认删除资质「${q.name}」？`)) return
  try {
    await api.delete(`/qualifications/${q.id}`)
    toast.success('已删除')
    await load()
  } catch (e) {
    toast.error('删除失败')
  }
}
</script>

<style scoped>
.days-hint { font-size: 12px; color: var(--text-tertiary); }
.days-hint.warn { color: var(--warning-color, #d97706); }
.days-hint.danger { color: var(--danger-color, #dc2626); font-weight: 600; }
.form-row { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; }
</style>
