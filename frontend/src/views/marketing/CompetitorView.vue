<template>
  <div class="page-view">
    <AcquisitionOverview
      icon="⚔"
      title="竞品客户库"
      desc="竞品主数据 → 客户挖掘 → 触达跟进 → 一键转线索,配合战绩对标打遭遇战"
      :stats="competitorStats"
    >
      <template #actions>
        <button class="btn btn-outline" @click="tab = 'customers'">竞品客户</button>
        <button class="btn btn-outline" @click="tab = 'competitors'">竞品主数据</button>
        <button class="btn btn-outline" @click="tab = 'intels'; loadIntels()">竞品情报</button>
        <button class="btn btn-outline" @click="tab = 'winloss'; loadWinLoss()">战绩对标</button>
        <button class="btn btn-primary" v-perm="'lead:edit'" @click="openCreateCustomer">+ 新增竞品客户</button>
      </template>
    </AcquisitionOverview>

    <div v-if="loading" style="text-align:center;padding:40px;color:var(--text-tertiary)">加载中...</div>

    <!-- 竞品客户 -->
    <template v-else-if="tab === 'customers'">
      <div class="customer-filters">
        <div class="filter-chip" :class="{ active: statusFilter === '' }" @click="statusFilter = ''">全部</div>
        <div class="filter-chip" :class="{ active: statusFilter === 'new' }" @click="statusFilter = 'new'">新建</div>
        <div class="filter-chip" :class="{ active: statusFilter === 'contacting' }" @click="statusFilter = 'contacting'">触达中</div>
        <div class="filter-chip" :class="{ active: statusFilter === 'converted' }" @click="statusFilter = 'converted'">已转化</div>
        <div class="filter-chip" :class="{ active: statusFilter === 'closed' }" @click="statusFilter = 'closed'">已关闭</div>
      </div>
      <div class="table-wrap">
        <table class="table">
          <thead><tr><th>公司名称</th><th>在用竞品</th><th>联系人</th><th>痛点</th><th>状态</th><th>触达</th><th></th></tr></thead>
          <tbody>
            <tr v-if="customers.length === 0"><td colspan="7" style="text-align:center;padding:32px;color:var(--text-tertiary)">暂无竞品客户</td></tr>
            <tr v-for="cc in customers" :key="cc.id">
              <td>
                {{ cc.companyName }}
                <div style="font-size:12px;color:var(--text-tertiary)">{{ [cc.region, cc.industry].filter(Boolean).join(' / ') }}</div>
              </td>
              <td>{{ competitorName(cc.competitorId) }}<div v-if="cc.usingProduct" style="font-size:12px;color:var(--text-tertiary)">{{ cc.usingProduct }}</div></td>
              <td>{{ cc.contactName || '—' }}<div style="font-size:12px;color:var(--text-tertiary)">{{ cc.phone }}</div></td>
              <td style="max-width:220px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;" :title="cc.painPoint">{{ cc.painPoint || '—' }}</td>
              <td><span class="badge" :class="custBadge(cc.status)">{{ custLabel(cc.status) }}</span></td>
              <td>{{ cc.reachCount }} 次<div v-if="cc.lastReachAt" style="font-size:12px;color:var(--text-tertiary)">{{ cc.lastReachAt }}</div></td>
              <td style="white-space:nowrap;">
                <button class="btn-ghost btn-sm btn-action" v-perm="'lead:edit'" @click="openReach(cc)">触达</button>
                <button v-if="!cc.convertedLeadId" class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="toLead(cc)">转线索</button>
                <router-link v-else class="table-link" :to="`/leads/${cc.convertedLeadId}`">查看线索</router-link>
                <button class="btn-ghost btn-sm" @click="viewReaches(cc)">记录</button>
                <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="deleteCustomer(cc)">✕</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- 竞品主数据 -->
    <div v-else-if="tab === 'competitors'" class="table-wrap">
      <div style="margin-bottom:12px;"><button class="btn btn-primary btn-sm" v-perm="'lead:edit'" @click="openCreateCompetitor">+ 新增竞品</button></div>
      <table class="table">
        <thead><tr><th>竞品名称</th><th>威胁等级</th><th>优势</th><th>劣势</th><th>网站</th><th></th></tr></thead>
        <tbody>
          <tr v-if="competitors.length === 0"><td colspan="6" style="text-align:center;padding:32px;color:var(--text-tertiary)">暂无竞品档案</td></tr>
          <tr v-for="cp in competitors" :key="cp.id">
            <td>{{ cp.name }}</td>
            <td><span class="badge" :class="threatBadge(cp.threatLevel)">{{ threatLabel(cp.threatLevel) }}</span></td>
            <td style="max-width:240px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;" :title="cp.strengths">{{ cp.strengths || '—' }}</td>
            <td style="max-width:240px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;" :title="cp.weaknesses">{{ cp.weaknesses || '—' }}</td>
            <td>{{ cp.website || '—' }}</td>
            <td style="white-space:nowrap;">
              <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="openCreateCompetitor(cp)">编辑</button>
              <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="deleteCompetitor(cp)">✕</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- 竞品情报库（#77） -->
    <div v-else-if="tab === 'intels'">
      <div style="margin-bottom:12px;display:flex;gap:8px;align-items:center;">
        <button class="btn btn-primary btn-sm" v-perm="'lead:edit'" @click="openIntelEdit(null)">+ 新增情报</button>
        <select class="form-input" style="width:180px;" v-model="intelFilter" @change="loadIntels()">
          <option value="">全部竞品</option>
          <option v-for="cp in competitors" :key="cp.id" :value="cp.id">{{ cp.name }}</option>
        </select>
      </div>
      <div class="table-wrap">
        <table class="table">
          <thead><tr><th>标题</th><th>竞品</th><th>分类</th><th>影响</th><th>来源</th><th>录入人</th><th>时间</th><th></th></tr></thead>
          <tbody>
            <tr v-if="intels.length === 0"><td colspan="8" style="text-align:center;padding:32px;color:var(--text-tertiary)">暂无竞品情报</td></tr>
            <tr v-for="it in intels" :key="it.id">
              <td style="max-width:260px;">
                {{ it.title }}
                <div style="font-size:12px;color:var(--text-tertiary);overflow:hidden;text-overflow:ellipsis;white-space:nowrap;" :title="it.content">{{ it.content }}</div>
              </td>
              <td>{{ it.competitorName }}</td>
              <td><span class="badge" :class="intelCatBadge(it.category)">{{ intelCatLabel(it.category) }}</span></td>
              <td><span class="badge" :class="impactBadge(it.impactLevel)">{{ { high: '高', medium: '中', low: '低' }[it.impactLevel] }}</span></td>
              <td>{{ it.source || '—' }}</td>
              <td>{{ it.createdByName || '—' }}</td>
              <td style="font-size:12px;">{{ (it.createdAt || '').slice(0, 10) }}</td>
              <td><button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="deleteIntel(it)">✕</button></td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- 战绩对标看板（#77） -->
    <div v-else-if="tab === 'winloss'">
      <div class="table-wrap">
        <table class="table">
          <thead><tr><th>竞品</th><th>遭遇次数</th><th>赢</th><th>丢</th><th>胜率</th><th>主观胜率均值</th></tr></thead>
          <tbody>
            <tr v-if="winLoss.length === 0"><td colspan="6" style="text-align:center;padding:32px;color:var(--text-tertiary)">暂无遭遇战数据（在商机竞品登记中标记中标方）</td></tr>
            <tr v-for="row in winLoss" :key="row.competitorName">
              <td>{{ row.competitorName }}</td>
              <td>{{ row.encounters }}</td>
              <td style="color:var(--success,#10b981)">{{ row.wins }}</td>
              <td style="color:var(--danger,#ef4444)">{{ row.losses }}</td>
              <td>{{ row.winRate.toFixed(1) }}%</td>
              <td>{{ row.avgWinRate.toFixed(1) }}%</td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>

    <!-- 竞品情报弹窗 -->
    <Teleport to="body">
      <div v-if="showIntelModal" class="modal-overlay" @click.self="showIntelModal = false">
        <div class="modal" style="width:560px;">
          <div class="modal-header"><h3>新增竞品情报</h3><button class="btn-ghost btn-icon" @click="showIntelModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">竞品 *</label>
                <select class="form-input" v-model="intelForm.competitorId">
                  <option v-for="cp in competitors" :key="cp.id" :value="cp.id">{{ cp.name }}</option>
                </select>
              </div>
              <div class="form-group">
                <label class="form-label">分类</label>
                <select class="form-input" v-model="intelForm.category">
                  <option value="win">我方赢单复盘</option>
                  <option value="lose">我方丢单复盘</option>
                  <option value="product">产品动态</option>
                  <option value="price">价格政策</option>
                  <option value="personnel">人员变动</option>
                  <option value="market">市场动向</option>
                </select>
              </div>
            </div>
            <div class="form-group"><label class="form-label">标题 *</label><input class="form-input" v-model="intelForm.title" /></div>
            <div class="form-group"><label class="form-label">详情</label><textarea class="form-input" rows="3" v-model="intelForm.content"></textarea></div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">信息来源</label><input class="form-input" v-model="intelForm.source" placeholder="如：客户反馈/公开资料" /></div>
              <div class="form-group">
                <label class="form-label">影响等级</label>
                <select class="form-input" v-model="intelForm.impactLevel"><option value="high">高</option><option value="medium">中</option><option value="low">低</option></select>
              </div>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showIntelModal = false">取消</button>
            <button class="btn btn-primary" @click="saveIntel" :disabled="!intelForm.title || !intelForm.competitorId || saving">{{ saving ? '...' : '保存' }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 竞品主数据弹窗 -->
    <Teleport to="body">
      <div v-if="showCompModal" class="modal-overlay" @click.self="showCompModal = false">
        <div class="modal" style="width:560px;">
          <div class="modal-header"><h3>{{ editingComp ? '编辑竞品' : '新增竞品' }}</h3><button class="btn-ghost btn-icon" @click="showCompModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-row">
              <div class="form-group"><label class="form-label">竞品名称 *</label><input class="form-input" v-model="compForm.name" /></div>
              <div class="form-group">
                <label class="form-label">威胁等级</label>
                <select class="form-input" v-model="compForm.threatLevel"><option value="high">高</option><option value="medium">中</option><option value="low">低</option></select>
              </div>
            </div>
            <div class="form-group"><label class="form-label">官网</label><input class="form-input" v-model="compForm.website" /></div>
            <div class="form-group"><label class="form-label">优势</label><textarea class="form-input" rows="2" v-model="compForm.strengths"></textarea></div>
            <div class="form-group"><label class="form-label">劣势</label><textarea class="form-input" rows="2" v-model="compForm.weaknesses"></textarea></div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showCompModal = false">取消</button>
            <button class="btn btn-primary" @click="saveCompetitor" :disabled="!compForm.name || saving">{{ saving ? '...' : '保存' }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 竞品客户弹窗 -->
    <Teleport to="body">
      <div v-if="showCustModal" class="modal-overlay" @click.self="showCustModal = false">
        <div class="modal" style="width:580px;">
          <div class="modal-header"><h3>新增竞品客户</h3><button class="btn-ghost btn-icon" @click="showCustModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-row">
              <div class="form-group"><label class="form-label">公司名称 *</label><input class="form-input" v-model="custForm.companyName" /></div>
              <div class="form-group">
                <label class="form-label">在用竞品</label>
                <select class="form-input" v-model="custForm.competitorId"><option value="">未指定</option><option v-for="cp in competitors" :key="cp.id" :value="cp.id">{{ cp.name }}</option></select>
              </div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">联系人</label><input class="form-input" v-model="custForm.contactName" /></div>
              <div class="form-group"><label class="form-label">电话</label><input class="form-input" v-model="custForm.phone" /></div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">区域</label><input class="form-input" v-model="custForm.region" /></div>
              <div class="form-group"><label class="form-label">行业</label><input class="form-input" v-model="custForm.industry" /></div>
            </div>
            <div class="form-group"><label class="form-label">在用竞品产品</label><input class="form-input" v-model="custForm.usingProduct" /></div>
            <div class="form-group"><label class="form-label">痛点</label><textarea class="form-input" rows="2" v-model="custForm.painPoint"></textarea></div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showCustModal = false">取消</button>
            <button class="btn btn-primary" @click="saveCustomer" :disabled="!custForm.companyName || saving">{{ saving ? '...' : '保存' }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 触达弹窗 -->
    <Teleport to="body">
      <div v-if="showReachModal" class="modal-overlay" @click.self="showReachModal = false">
        <div class="modal" style="width:520px;">
          <div class="modal-header"><h3>登记触达 — {{ currentCust?.companyName }}</h3><button class="btn-ghost btn-icon" @click="showReachModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-group">
              <label class="form-label">触达方式</label>
              <select class="form-input" v-model="reachForm.method"><option value="phone">电话</option><option value="visit">拜访</option><option value="email">邮件</option><option value="wechat">微信</option></select>
            </div>
            <div class="form-group"><label class="form-label">沟通内容</label><textarea class="form-input" rows="3" v-model="reachForm.content"></textarea></div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">结果</label><input class="form-input" v-model="reachForm.result" /></div>
              <div class="form-group"><label class="form-label">下一步计划</label><input class="form-input" v-model="reachForm.nextPlan" /></div>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showReachModal = false">取消</button>
            <button class="btn btn-primary" @click="saveReach" :disabled="saving">{{ saving ? '...' : '保存' }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 触达记录弹窗 -->
    <Teleport to="body">
      <div v-if="showReaches" class="modal-overlay" @click.self="showReaches = false">
        <div class="modal" style="width:720px;">
          <div class="modal-header"><h3>{{ currentCust?.companyName }} — 触达记录</h3><button class="btn-ghost btn-icon" @click="showReaches = false">✕</button></div>
          <div class="modal-body" style="max-height:60vh;overflow:auto;">
            <table class="table">
              <thead><tr><th>方式</th><th>内容</th><th>结果</th><th>下一步</th><th>操作人</th><th>时间</th></tr></thead>
              <tbody>
                <tr v-if="reaches.length === 0"><td colspan="6" style="text-align:center;padding:24px;color:var(--text-tertiary)">暂无触达记录</td></tr>
                <tr v-for="r in reaches" :key="r.id">
                  <td>{{ methodLabel(r.method) }}</td>
                  <td style="max-width:220px;">{{ r.content || '—' }}</td>
                  <td>{{ r.result || '—' }}</td>
                  <td>{{ r.nextPlan || '—' }}</td>
                  <td>{{ r.operator }}</td>
                  <td>{{ r.reachedAt }}</td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup>
import AcquisitionOverview from '@/components/common/AcquisitionOverview.vue'
import { ref, computed, onMounted, reactive, watch } from 'vue'
import { api } from '@/stores/app'
import { useToast } from '@/composables/useToast'

const toast = useToast()
const tab = ref('customers')
const loading = ref(true)
const saving = ref(false)
const competitors = ref([])
const customers = ref([])

// 竞品总览 KPI:从已加载数据计算
const competitorStats = computed(() => {
  const cs = customers.value
  const contacting = cs.filter(c => c.status === 'contacting').length
  const converted = cs.filter(c => c.status === 'converted').length
  const avgWin = winLoss.value.length
    ? Math.round(winLoss.value.reduce((s, r) => s + (r.winRate || 0), 0) / winLoss.value.length)
    : null
  return [
    { label: '竞品客户', value: cs.length, tone: 'primary' },
    { label: '触达中', value: contacting, hint: `已转化 ${converted} 家` },
    { label: '遭遇战胜率', value: avgWin ?? '—', unit: avgWin !== null ? '%' : '', hint: avgWin !== null ? 'vs 商机竞品登记' : '加载战绩对标后显示', tone: 'accent' },
    { label: '竞品主数据', value: competitors.value.length, hint: '含情报条目' },
  ]
})
const reaches = ref([])
const statusFilter = ref('')
const currentCust = ref(null)
const showReaches = ref(false)

const showCompModal = ref(false)
const editingComp = ref(null)
const compForm = reactive({ name: '', threatLevel: 'medium', website: '', strengths: '', weaknesses: '' })
const showCustModal = ref(false)
const custForm = reactive({ companyName: '', competitorId: '', contactName: '', phone: '', region: '', industry: '', usingProduct: '', painPoint: '' })
const showReachModal = ref(false)
const reachForm = reactive({ method: 'phone', content: '', result: '', nextPlan: '' })

// 竞品情报（#77）
const intels = ref([])
const winLoss = ref([])
const intelFilter = ref('')
const showIntelModal = ref(false)
const intelForm = reactive({ competitorId: '', title: '', category: 'market', content: '', source: '', impactLevel: 'medium' })
const intelCatLabel = (c) => ({ win: '赢单复盘', lose: '丢单复盘', product: '产品动态', price: '价格政策', personnel: '人员变动', market: '市场动向' }[c] || c)
const intelCatBadge = (c) => ({ win: 'badge-success', lose: 'badge-danger', product: 'badge-info', price: 'badge-warning', personnel: 'badge-default', market: 'badge-info' }[c] || 'badge-default')
const impactBadge = (l) => ({ high: 'badge-danger', medium: 'badge-warning', low: 'badge-default' }[l] || 'badge-default')

const custLabel = (s) => ({ new: '新建', contacting: '触达中', converted: '已转化', closed: '已关闭' }[s] || s)
const custBadge = (s) => ({ new: 'badge-info', contacting: 'badge-warning', converted: 'badge-success', closed: 'badge-danger' }[s] || 'badge-default')
const threatLabel = (t) => ({ high: '高威胁', medium: '中威胁', low: '低威胁' }[t] || t)
const threatBadge = (t) => ({ high: 'badge-danger', medium: 'badge-warning', low: 'badge-default' }[t] || 'badge-default')
const methodLabel = (m) => ({ phone: '电话', visit: '拜访', email: '邮件', wechat: '微信' }[m] || m)
const competitorName = (id) => competitors.value.find(c => c.id === id)?.name || '—'

async function load() {
  loading.value = true
  try {
    const [cp, cu] = await Promise.all([
      api.get('/competitor-profiles'),
      api.get('/competitor-customers', { params: statusFilter.value ? { status: statusFilter.value } : {} }),
    ])
    competitors.value = cp.data?.data || []
    customers.value = cu.data?.data || []
  } catch (e) { toast.error('加载失败') } finally { loading.value = false }
}
onMounted(load)
watch(statusFilter, load)

function openCreateCompetitor(cp) {
  editingComp.value = cp || null
  Object.assign(compForm, cp
    ? { name: cp.name, threatLevel: cp.threatLevel, website: cp.website, strengths: cp.strengths, weaknesses: cp.weaknesses }
    : { name: '', threatLevel: 'medium', website: '', strengths: '', weaknesses: '' })
  showCompModal.value = true
}
async function saveCompetitor() {
  saving.value = true
  try {
    if (editingComp.value) await api.put(`/competitor-profiles/${editingComp.value.id}`, { ...compForm })
    else await api.post('/competitor-profiles', { ...compForm })
    toast.success('竞品已保存')
    showCompModal.value = false
    await load()
  } catch (e) { toast.error(e.response?.data?.message || '保存失败') } finally { saving.value = false }
}
async function deleteCompetitor(cp) {
  if (!confirm(`确认删除竞品「${cp.name}」？`)) return
  try { await api.delete(`/competitor-profiles/${cp.id}`); toast.success('已删除'); await load() }
  catch (e) { toast.error('删除失败') }
}

function openCreateCustomer() {
  Object.assign(custForm, { companyName: '', competitorId: '', contactName: '', phone: '', region: '', industry: '', usingProduct: '', painPoint: '' })
  showCustModal.value = true
}
async function saveCustomer() {
  saving.value = true
  try {
    await api.post('/competitor-customers', { ...custForm })
    toast.success('竞品客户已添加')
    showCustModal.value = false
    await load()
  } catch (e) { toast.error(e.response?.data?.message || '保存失败') } finally { saving.value = false }
}
async function deleteCustomer(cc) {
  if (!confirm(`确认删除竞品客户「${cc.companyName}」？`)) return
  try { await api.delete(`/competitor-customers/${cc.id}`); toast.success('已删除'); await load() }
  catch (e) { toast.error('删除失败') }
}

function openReach(cc) {
  currentCust.value = cc
  Object.assign(reachForm, { method: 'phone', content: '', result: '', nextPlan: '' })
  showReachModal.value = true
}
async function saveReach() {
  saving.value = true
  try {
    await api.post('/competitor-reaches', { customerId: currentCust.value.id, ...reachForm })
    toast.success('触达已登记')
    showReachModal.value = false
    await load()
  } catch (e) { toast.error(e.response?.data?.message || '保存失败') } finally { saving.value = false }
}
async function viewReaches(cc) {
  currentCust.value = cc
  showReaches.value = true
  try {
    const res = await api.get('/competitor-reaches', { params: { customerId: cc.id } })
    reaches.value = res.data?.data || []
  } catch (e) { toast.error('加载触达记录失败') }
}
async function toLead(cc) {
  if (!confirm(`将「${cc.companyName}」转为销售线索？`)) return
  try {
    await api.post(`/competitor-customers/${cc.id}/to-lead`)
    toast.success('已转为线索')
    await load()
  } catch (e) { toast.error(e.response?.data?.message || '转化失败') }
}

async function loadIntels() {
  try {
    const res = await api.get('/competitor-intels', { params: intelFilter.value ? { competitorId: intelFilter.value } : {} })
    intels.value = res.data?.data || []
  } catch (e) { toast.error('加载情报失败') }
}
async function loadWinLoss() {
  try {
    const res = await api.get('/competitor-win-loss')
    winLoss.value = (res.data?.data || []).sort((a, b) => b.encounters - a.encounters)
  } catch (e) { toast.error('加载对标数据失败') }
}
function openIntelEdit() {
  Object.assign(intelForm, { competitorId: competitors.value[0]?.id || '', title: '', category: 'market', content: '', source: '', impactLevel: 'medium' })
  showIntelModal.value = true
}
async function saveIntel() {
  saving.value = true
  try {
    const cp = competitors.value.find((x) => x.id === intelForm.competitorId)
    await api.post('/competitor-intels', { ...intelForm, competitorName: cp?.name || '' })
    toast.success('情报已录入')
    showIntelModal.value = false
    await loadIntels()
  } catch (e) { toast.error(e.response?.data?.message || '保存失败') } finally { saving.value = false }
}
async function deleteIntel(it) {
  if (!confirm(`确认删除情报「${it.title}」？`)) return
  try { await api.delete(`/competitor-intels/${it.id}`); toast.success('已删除'); await loadIntels() }
  catch (e) { toast.error('删除失败') }
}
</script>
