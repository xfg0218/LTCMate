<template>
  <div class="page-view">
    <AcquisitionOverview
      icon="⌖"
      title="招标监控"
      desc="监控源登记 → 按关键词自动采集公告 → 人工补录 → 一键转线索 / 商机 / 投标项目"
      :stats="bidMonitorStats"
    >
      <template #actions>
        <button class="btn btn-primary" v-perm="'lead:edit'" @click="openCreate">+ 新增</button>
      </template>
    </AcquisitionOverview>

    <div v-if="loading" style="text-align:center;padding:40px;color:var(--text-tertiary)">加载中...</div>

    <template v-else>
      <div class="aq-toolbar">
        <div class="aq-seg">
          <div class="aq-seg-item" :class="{ active: tab === 'results' }" @click="tab = 'results'">监控结果</div>
          <div class="aq-seg-item" :class="{ active: tab === 'sources' }" @click="tab = 'sources'">监控源</div>
        </div>
        <template v-if="tab === 'results'">
          <div class="aq-toolbar-spacer" />
          <div class="aq-chip" :class="{ active: statusFilter === '' }" @click="statusFilter = ''">全部</div>
          <div class="aq-chip" :class="{ active: statusFilter === 'new' }" @click="statusFilter = 'new'">新录入</div>
          <div class="aq-chip" :class="{ active: statusFilter === 'qualified' }" @click="statusFilter = 'qualified'">已评估</div>
          <div class="aq-chip" :class="{ active: statusFilter === 'converted' }" @click="statusFilter = 'converted'">已转化</div>
          <div class="aq-chip" :class="{ active: statusFilter === 'ignored' }" @click="statusFilter = 'ignored'">已忽略</div>
        </template>
      </div>

      <!-- 监控结果 -->
      <template v-if="tab === 'results'">
        <div class="aq-count">共 {{ results.length }} 条</div>
        <EmptyState v-if="results.length === 0" icon="⌖" title="暂无监控结果"
          description="登记监控源与关键词后将自动采集公告，也可点击右上角「新增」手动录入" />
        <div v-else class="aq-grid">
          <div v-for="m in results" :key="m.id" class="aq-card" :data-tone="cardTone(m.status)">
            <div class="aq-card-head">
              <div class="aq-card-title">{{ m.projectName }}</div>
              <div class="aq-card-badges">
                <span class="badge" :class="resultBadge(m.status)">{{ resultLabel(m.status) }}</span>
              </div>
            </div>
            <div v-if="m.remark" class="aq-card-sub">{{ m.remark }}</div>
            <div class="aq-card-meta">
              <div class="aq-meta"><div class="aq-meta-label">采购单位</div><div class="aq-meta-value">{{ m.buyer || '—' }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">预算（万）</div><div class="aq-meta-value">{{ m.budget || '—' }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">区域</div><div class="aq-meta-value">{{ m.region || '—' }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">截止日期</div><div class="aq-meta-value">{{ m.deadline || '—' }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">监控源</div><div class="aq-meta-value">{{ sourceName(m.sourceId) }}</div></div>
            </div>
            <div class="aq-card-foot">
              <div class="aq-card-info">{{ m.publishDate || '' }}</div>
              <div class="aq-card-actions">
                <template v-if="m.status === 'new'">
                  <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="setStatus(m, 'qualified')">评估通过</button>
                  <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="setStatus(m, 'ignored')">忽略</button>
                </template>
                <template v-if="m.status !== 'converted' && m.status !== 'ignored'">
                  <button class="btn-ghost btn-sm btn-action" v-perm="'lead:edit'" @click="convert(m, 'lead')">转线索</button>
                  <button class="btn-ghost btn-sm btn-action" v-perm="'lead:edit'" @click="convert(m, 'opportunity')">转商机</button>
                  <button class="btn-ghost btn-sm btn-action" v-perm="'bidding:edit'" @click="convert(m, 'bid_project')">转投标</button>
                </template>
                <span v-if="m.status === 'converted'" class="badge badge-success">已转{{ { opportunity: '商机', bid_project: '投标项目' }[m.convertedType] || '线索' }}</span>
                <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="deleteResult(m)">✕</button>
              </div>
            </div>
          </div>
        </div>
      </template>

      <!-- 监控源 -->
      <template v-else>
        <div class="aq-count">共 {{ sources.length }} 个监控源</div>
        <EmptyState v-if="sources.length === 0" icon="◉" title="暂无监控源"
          description="点击右上角「新增」登记监控源网址与关键词" />
        <div v-else class="aq-grid">
          <div v-for="s in sources" :key="s.id" class="aq-card" :data-tone="s.status === 'active' ? 'primary' : 'neutral'">
            <div class="aq-card-head">
              <div class="aq-card-title">{{ s.name }}</div>
              <div class="aq-card-badges">
                <span class="badge" :class="s.status === 'active' ? 'badge-success' : 'badge-default'">{{ s.status === 'active' ? '监控中' : '已暂停' }}</span>
              </div>
            </div>
            <div v-if="s.remark" class="aq-card-sub">{{ s.remark }}</div>
            <div class="aq-card-meta">
              <div class="aq-meta">
                <div class="aq-meta-label">网址</div>
                <div class="aq-meta-value"><a v-if="s.url" :href="s.url" target="_blank">{{ s.url }}</a><span v-else>—</span></div>
              </div>
              <div class="aq-meta"><div class="aq-meta-label">区域</div><div class="aq-meta-value">{{ s.region || '—' }}</div></div>
            </div>
            <div v-if="s.keywords" class="aq-card-tags">
              <span v-for="k in s.keywords.split(/[,，]/).filter(x => x.trim())" :key="k" class="aq-tag">{{ k.trim() }}</span>
            </div>
            <div class="aq-card-foot">
              <div class="aq-card-info"></div>
              <div class="aq-card-actions">
                <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="openCreateSource(s)">编辑</button>
                <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="deleteSource(s)">✕</button>
              </div>
            </div>
          </div>
        </div>
      </template>
    </template>

    <!-- 监控源弹窗 -->
    <Teleport to="body">
      <div v-if="showSourceModal" class="modal-overlay" @click.self="showSourceModal = false">
        <div class="modal" style="width:520px;">
          <div class="modal-header"><h3>{{ editingSource ? '编辑监控源' : '登记监控源' }}</h3><button class="btn-ghost btn-icon" @click="showSourceModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-group"><label class="form-label">监控源名称 *</label><input class="form-input" v-model="sourceForm.name" placeholder="如：中国政府采购网" /></div>
            <div class="form-group"><label class="form-label">网址</label><input class="form-input" v-model="sourceForm.url" /></div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">区域</label><input class="form-input" v-model="sourceForm.region" /></div>
              <div class="form-group">
                <label class="form-label">状态</label>
                <select class="form-input" v-model="sourceForm.status"><option value="active">监控中</option><option value="paused">已暂停</option></select>
              </div>
            </div>
            <div class="form-group"><label class="form-label">监控关键词</label><input class="form-input" v-model="sourceForm.keywords" placeholder="逗号分隔，如：数字化平台,CRM" /></div>
            <div class="form-group"><label class="form-label">备注</label><input class="form-input" v-model="sourceForm.remark" /></div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showSourceModal = false">取消</button>
            <button class="btn btn-primary" @click="saveSource" :disabled="!sourceForm.name || saving">{{ saving ? '...' : '保存' }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 监控结果弹窗 -->
    <Teleport to="body">
      <div v-if="showResultModal" class="modal-overlay" @click.self="showResultModal = false">
        <div class="modal" style="width:560px;">
          <div class="modal-header"><h3>录入监控结果</h3><button class="btn-ghost btn-icon" @click="showResultModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-group"><label class="form-label">项目名称 *</label><input class="form-input" v-model="resultForm.projectName" /></div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">监控源</label>
                <select class="form-input" v-model="resultForm.sourceId"><option value="">未指定</option><option v-for="s in sources" :key="s.id" :value="s.id">{{ s.name }}</option></select>
              </div>
              <div class="form-group"><label class="form-label">采购单位</label><input class="form-input" v-model="resultForm.buyer" /></div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">预算（万元）</label><input class="form-input" type="number" v-model.number="resultForm.budget" /></div>
              <div class="form-group"><label class="form-label">区域</label><input class="form-input" v-model="resultForm.region" /></div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">发布日期</label><input class="form-input" type="date" v-model="resultForm.publishDate" /></div>
              <div class="form-group"><label class="form-label">截止日期</label><input class="form-input" type="date" v-model="resultForm.deadline" /></div>
            </div>
            <div class="form-group"><label class="form-label">备注</label><input class="form-input" v-model="resultForm.remark" /></div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showResultModal = false">取消</button>
            <button class="btn btn-primary" @click="saveResult" :disabled="!resultForm.projectName || saving">{{ saving ? '...' : '保存' }}</button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup>
import AcquisitionOverview from '@/components/common/AcquisitionOverview.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import { ref, computed, onMounted, reactive, watch } from 'vue'
import { api } from '@/stores/app'
import { useToast } from '@/composables/useToast'

const toast = useToast()
const tab = ref('results')
const loading = ref(true)
const saving = ref(false)
const sources = ref([])
const results = ref([])

// 招标监控总览 KPI
const bidMonitorStats = computed(() => {
  const rs = results.value
  const pending = rs.filter(m => m.status === 'new').length
  const converted = rs.filter(m => m.status === 'converted').length
  const activeSrc = sources.value.filter(s => s.status === 'active').length
  return [
    { label: '监控源', value: sources.value.length, hint: `监控中 ${activeSrc} 个`, tone: 'primary' },
    { label: '捕获公告', value: rs.length },
    { label: '待处理', value: pending, hint: '判定是否值得跟进', tone: pending > 0 ? 'accent' : '' },
    { label: '已转化', value: converted, hint: converted ? '→ 线索/商机/投标项目' : '暂无转化', tone: converted > 0 ? '' : '' },
  ]
})
const statusFilter = ref('')

const showSourceModal = ref(false)
const editingSource = ref(null)
const sourceForm = reactive({ name: '', url: '', region: '', keywords: '', status: 'active', remark: '' })
const showResultModal = ref(false)
const resultForm = reactive({ projectName: '', sourceId: '', buyer: '', budget: 0, region: '', publishDate: '', deadline: '', remark: '' })

const resultLabel = (s) => ({ new: '新录入', qualified: '已评估', converted: '已转化', ignored: '已忽略' }[s] || s)
const resultBadge = (s) => ({ new: 'badge-info', qualified: 'badge-warning', converted: 'badge-success', ignored: 'badge-default' }[s] || 'badge-default')
const cardTone = (s) => ({ new: 'info', qualified: 'warning', converted: 'success', ignored: 'neutral' }[s] || '')
const sourceName = (id) => sources.value.find(s => s.id === id)?.name || '—'

async function load() {
  loading.value = true
  try {
    const [s, r] = await Promise.all([
      api.get('/bid-sources'),
      api.get('/bid-monitor-results', { params: statusFilter.value ? { status: statusFilter.value } : {} }),
    ])
    sources.value = s.data?.data || []
    results.value = r.data?.data || []
  } catch (e) { toast.error('加载失败') } finally { loading.value = false }
}
onMounted(load)
watch(statusFilter, load)

function openCreate() {
  if (tab.value === 'sources') openCreateSource(null)
  else openCreateResult()
}

function openCreateSource(s) {
  editingSource.value = s || null
  Object.assign(sourceForm, s
    ? { name: s.name, url: s.url, region: s.region, keywords: s.keywords, status: s.status, remark: s.remark }
    : { name: '', url: '', region: '', keywords: '', status: 'active', remark: '' })
  showSourceModal.value = true
}
async function saveSource() {
  saving.value = true
  try {
    if (editingSource.value) await api.put(`/bid-sources/${editingSource.value.id}`, { ...sourceForm })
    else await api.post('/bid-sources', { ...sourceForm })
    toast.success('监控源已保存')
    showSourceModal.value = false
    await load()
  } catch (e) { toast.error(e.response?.data?.message || '保存失败') } finally { saving.value = false }
}
async function deleteSource(s) {
  if (!confirm(`确认删除监控源「${s.name}」？`)) return
  try { await api.delete(`/bid-sources/${s.id}`); toast.success('已删除'); await load() }
  catch (e) { toast.error('删除失败') }
}

function openCreateResult() {
  Object.assign(resultForm, { projectName: '', sourceId: '', buyer: '', budget: 0, region: '', publishDate: '', deadline: '', remark: '' })
  showResultModal.value = true
}
async function saveResult() {
  saving.value = true
  try {
    await api.post('/bid-monitor-results', { ...resultForm })
    toast.success('监控结果已录入')
    showResultModal.value = false
    await load()
  } catch (e) { toast.error(e.response?.data?.message || '保存失败') } finally { saving.value = false }
}
async function setStatus(m, status) {
  try { await api.put(`/bid-monitor-results/${m.id}`, { status }); toast.success('状态已更新'); await load() }
  catch (e) { toast.error('操作失败') }
}
async function convert(m, type) {
  const label = { opportunity: '商机', bid_project: '投标项目' }[type] || '线索'
  if (!confirm(`将「${m.projectName}」转为${label}？`)) return
  try {
    await api.post(`/bid-monitor-results/${m.id}/convert`, { type })
    toast.success(`已转为${label}`)
    await load()
  } catch (e) { toast.error(e.response?.data?.message || '转化失败') }
}
async function deleteResult(m) {
  if (!confirm(`确认删除监控结果「${m.projectName}」？`)) return
  try { await api.delete(`/bid-monitor-results/${m.id}`); toast.success('已删除'); await load() }
  catch (e) { toast.error('删除失败') }
}
</script>
