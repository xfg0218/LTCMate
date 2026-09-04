<template>
  <div class="page-view">
    <AcquisitionOverview
      icon="◎"
      title="线索管理"
      desc="线索全生命周期:录入 → 查重 → 清洗 → 分配 → 跟进 → 转化客户"
      :stats="leadStats"
    >
      <template #actions>
        <button class="btn btn-outline" @click="openDedupeScan">批量查重</button>
        <button class="btn btn-outline" @click="openReferralBoard">转介绍看板</button>
        <button class="btn btn-outline" @click="poolTab = !poolTab">
          {{ poolTab ? '返回列表' : '公海池' }}
        </button>
        <button class="btn btn-primary" v-perm="'lead:edit'" @click="openCreate">+ 新建线索</button>
      </template>
    </AcquisitionOverview>

    <!-- Status Filter Tabs -->
    <div class="customer-filters" v-if="!poolTab">
      <div class="search-box">
        <span class="search-icon">⌕</span>
        <input class="form-input" v-model="search" placeholder="搜索公司名称、联系人、电话..." />
      </div>
      <div class="filter-chip" :class="{ active: statusFilter === 'all' }" @click="statusFilter = 'all'">全部</div>
      <div class="filter-chip" :class="{ active: statusFilter === 'new' }" @click="statusFilter = 'new'">
        新建 <span class="chip-count">{{ leadsByStatus('new').length }}</span>
      </div>
      <div class="filter-chip" :class="{ active: statusFilter === 'assigned' }" @click="statusFilter = 'assigned'">
        已分配 <span class="chip-count">{{ leadsByStatus('assigned').length }}</span>
      </div>
      <div class="filter-chip" :class="{ active: statusFilter === 'following' }" @click="statusFilter = 'following'">
        跟进中 <span class="chip-count">{{ leadsByStatus('following').length }}</span>
      </div>
      <div class="filter-chip" :class="{ active: statusFilter === 'converted' }" @click="statusFilter = 'converted'">
        已转化 <span class="chip-count">{{ leadsByStatus('converted').length }}</span>
      </div>
      <div class="filter-chip" :class="{ active: statusFilter === 'closed' }" @click="statusFilter = 'closed'">
        已关闭 <span class="chip-count">{{ leadsByStatus('closed').length }}</span>
      </div>
    </div>

    <div v-if="poolTab" style="margin-bottom: 16px;">
      <div class="pool-banner">
        <span>📦 公海池 — 未分配或无主的线索，销售可在此领取</span>
        <span style="opacity:.6;font-size:13px;">每人每日可领取 5 条 · 领取后 7 天未跟进将自动回收</span>
      </div>
    </div>

    <div v-if="loading" style="text-align:center;padding:40px;color:var(--text-tertiary)">加载中...</div>

    <template v-else>
    <div class="table-wrap">
      <table class="table">
        <thead>
          <tr>
            <th>公司名称</th>
            <th>联系人</th>
            <th>来源</th>
            <th>状态</th>
            <th>清洗/SLA</th>
            <th>评分</th>
            <th>负责人</th>
            <th>创建时间</th>
            <th></th>
          </tr>
        </thead>
        <tbody>
          <tr v-if="filteredLeads.length === 0">
            <td colspan="9" style="text-align:center;padding:32px;color:var(--text-tertiary)">暂无线索</td>
          </tr>
          <tr v-for="l in filteredLeads" :key="l.id">
            <td>
              <router-link :to="`/leads/${l.id}`" class="table-link">{{ l.companyName }}</router-link>
              <div v-if="l.tags && l.tags.length" style="margin-top:4px;display:flex;gap:4px;flex-wrap:wrap;">
                <span v-for="t in l.tags.slice(0,3)" :key="t" class="mini-tag">{{ t }}</span>
              </div>
            </td>
            <td>
              <div>{{ l.contactName }}</div>
              <div style="font-size:12px;color:var(--text-tertiary)">{{ l.phone }}</div>
            </td>
            <td>
              <span class="source-badge">{{ sourceLabel(l.sourcePrimary, l.sourceSecondary) }}</span>
            </td>
            <td>
              <span class="badge" :class="statusBadge(l.status)">{{ statusLabel(l.status) }}</span>
              <div v-if="l.grade" style="margin-top:4px;">
                <span class="grade-badge" :class="'grade-' + l.grade">{{ gradeLabel(l.grade) }}</span>
              </div>
              <div v-if="l.mqlStatus === 'mql' || l.sqlStatus === 'sql'" style="margin-top:4px;display:flex;gap:4px;">
                <span v-if="l.mqlStatus === 'mql'" class="badge badge-info" style="font-size:11px;" title="营销合格线索">MQL</span>
                <span v-if="l.sqlStatus === 'sql'" class="badge badge-success" style="font-size:11px;" title="销售合格线索（BANT）">SQL</span>
              </div>
            </td>
            <td>
              <div v-if="l.cleaningStatus && l.cleaningStatus !== 'clean'" class="cleaning-badge" :class="'cleaning-' + l.cleaningStatus">
                {{ cleaningLabel(l.cleaningStatus) }}
              </div>
              <div v-if="l.validated" class="verify-badge" title="已验证">
                ✓ {{ verifyMethodLabel(l.verifyMethod) }}
              </div>
              <div v-if="!l.validated && l.status !== 'new' && l.ownerId" class="verify-badge unverified" title="未验证">
                ⚠ 未验证
              </div>
              <div v-if="l.responseMinutes > 0" class="sla-text" :class="{ 'sla-over': l.responseMinutes > 5 }">
                {{ l.responseMinutes }}分钟响应
              </div>
            </td>
            <td>
              <div class="score-display">
                <div class="score-bar">
                  <div class="score-fill" :style="{ width: l.score + '%', background: scoreColor(l.score) }"></div>
                </div>
                <span class="score-num">{{ l.score }}</span>
              </div>
            </td>
            <td>{{ l.owner || '—' }}</td>
            <td>{{ l.createdAt }}</td>
            <td style="white-space:nowrap;">
              <button v-if="poolTab" class="btn-ghost btn-sm btn-action" @click="handleClaim(l)">领取</button>
              <button v-else-if="l.status === 'new'" class="btn-ghost btn-sm btn-action" @click="openAssign(l)">分配</button>
              <button v-if="l.status !== 'converted' && l.status !== 'closed' && l.ownerId && !poolTab" class="btn-ghost btn-sm" @click="handleReclaim(l)">回收</button>
              <button v-if="l.status !== 'converted' && l.status !== 'closed' && !poolTab" class="btn-ghost btn-sm btn-action" @click="openConvert(l)">转化</button>
              <button v-if="!l.validated && !poolTab" class="btn-ghost btn-sm" @click="handleVerify(l)" title="验证">☑</button>
              <button v-if="!l.autoCompleted && !poolTab" class="btn-ghost btn-sm" @click="handleAutoComplete(l)" title="智能补全">⚡</button>
              <button v-if="!poolTab" class="btn-ghost btn-sm" @click="handleDelete(l)">✕</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <div class="pagination">
      <span>显示 {{ filteredLeads.length }} 条</span>
    </div>
    </template>

    <!-- Create/Edit Modal -->
    <Teleport to="body">
      <div v-if="showModal" class="modal-overlay" @click.self="showModal = false">
        <div class="modal" style="width:580px;">
          <div class="modal-header">
            <h3>{{ editingId ? '编辑线索' : '录入新线索' }}</h3>
            <button class="btn-ghost btn-icon" @click="showModal = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">公司名称 *</label>
                <input class="form-input" v-model="form.companyName" placeholder="请输入公司名称" @blur="checkDup" />
                <span v-if="dupWarning" style="color:#f59e0b;font-size:12px;">⚠ 已存在相同线索</span>
                <span v-else-if="fuzzySuspects.length" style="color:#3b82f6;font-size:12px;">
                  疑似重复：{{ fuzzySuspects.map(s => s.companyName + '(' + Math.round(s.similarity * 100) + '%)').join('、') }}
                </span>
              </div>
              <div class="form-group">
                <label class="form-label">联系人 *</label>
                <input class="form-input" v-model="form.contactName" placeholder="联系人姓名" />
              </div>
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">电话 *</label>
                <input class="form-input" v-model="form.phone" placeholder="联系电话" @blur="checkDup" />
              </div>
              <div class="form-group">
                <label class="form-label">邮箱</label>
                <input class="form-input" v-model="form.email" placeholder="联系邮箱" />
              </div>
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">一级来源</label>
                <select class="form-input" v-model="form.sourcePrimary" @change="form.sourceSecondary = ''">
                  <option value="">请选择来源</option>
                  <option v-for="cat in dataStore.leadSources" :key="cat.key" :value="cat.key">{{ cat.label }}</option>
                </select>
              </div>
              <div class="form-group">
                <label class="form-label">二级来源</label>
                <select class="form-input" v-model="form.sourceSecondary">
                  <option value="">请选择</option>
                  <option v-for="opt in secondaryOptions" :key="opt.key" :value="opt.key">{{ opt.label }}</option>
                </select>
              </div>
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">行业</label>
                <input class="form-input" v-model="form.industry" placeholder="行业" />
              </div>
              <div class="form-group">
                <label class="form-label">规模</label>
                <select class="form-input" v-model="form.scale">
                  <option value="">请选择</option>
                  <option value="large">大型</option>
                  <option value="medium">中型</option>
                  <option value="small">小型</option>
                </select>
              </div>
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">区域</label>
                <input class="form-input" v-model="form.region" placeholder="所在区域" />
              </div>
              <div class="form-group">
                <label class="form-label">具体活动</label>
                <input class="form-input" v-model="form.sourceActivity" placeholder="如：深圳高交会" />
              </div>
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">介绍人类型</label>
                <select class="form-input" v-model="form.referrerType">
                  <option value="">无介绍人</option>
                  <option value="customer">老客户</option>
                  <option value="partner">合作伙伴</option>
                  <option value="user">内部员工</option>
                </select>
              </div>
              <div class="form-group">
                <label class="form-label">介绍人名称</label>
                <input class="form-input" v-model="form.referrerName" placeholder="如：张三 / XX公司" :disabled="!form.referrerType" />
              </div>
            </div>
            <div class="form-group">
              <label class="form-label">需求描述</label>
              <textarea class="form-input" v-model="form.demand" rows="2" placeholder="客户需求简述"></textarea>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showModal = false">取消</button>
            <button class="btn btn-primary" @click="handleSubmit" :disabled="!form.companyName || !form.contactName || !form.phone || submitting">
              {{ submitting ? '...' : '保存' }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- Assign Modal -->
    <Teleport to="body">
      <div v-if="showAssign" class="modal-overlay" @click.self="showAssign = false">
        <div class="modal" style="width:400px;">
          <div class="modal-header">
            <h3>分配线索</h3>
            <button class="btn-ghost btn-icon" @click="showAssign = false">✕</button>
          </div>
          <div class="modal-body">
            <p style="margin-bottom:16px;color:var(--text-secondary);">将线索「{{ assignTarget?.companyName }}」分配给：</p>
            <div class="form-group">
              <label class="form-label">负责人</label>
              <select class="form-input" v-model="assignForm.ownerId">
                <option value="">请选择负责人</option>
                <option v-for="u in salesUsers" :key="u.id" :value="u.id">{{ u.name }} ({{ u.username }})</option>
              </select>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showAssign = false">取消</button>
            <button class="btn btn-primary" @click="handleAssign" :disabled="!assignForm.ownerId">确认分配</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- Convert Modal -->
    <Teleport to="body">
      <div v-if="showConvert" class="modal-overlay" @click.self="showConvert = false">
        <div class="modal" style="width:480px;">
          <div class="modal-header">
            <h3>转化为客户</h3>
            <button class="btn-ghost btn-icon" @click="showConvert = false">✕</button>
          </div>
          <div class="modal-body">
            <p style="margin-bottom:16px;color:var(--text-secondary);">将线索「{{ convertTarget?.companyName }}」转化为正式客户</p>
            <div class="form-group">
              <label class="form-label">客户名称 *</label>
              <input class="form-input" v-model="convertForm.name" placeholder="客户名称" />
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">类型</label>
                <select class="form-input" v-model="convertForm.type">
                  <option value="enterprise">企业</option>
                  <option value="partner">合作伙伴</option>
                  <option value="normal">普通</option>
                </select>
              </div>
              <div class="form-group">
                <label class="form-label">等级</label>
                <select class="form-input" v-model="convertForm.level">
                  <option value="A">A</option>
                  <option value="B">B</option>
                  <option value="C">C</option>
                </select>
              </div>
            </div>
            <div class="form-group">
              <label class="form-label">行业</label>
              <input class="form-input" v-model="convertForm.industry" placeholder="自动填充线索行业" />
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showConvert = false">取消</button>
            <button class="btn btn-primary" @click="handleConvert" :disabled="!convertForm.name">确认转化</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- Dedupe Scan Modal (#31) -->
    <Teleport to="body">
      <div v-if="showDedupe" class="modal-overlay" @click.self="showDedupe = false">
        <div class="modal" style="width:720px;max-height:86vh;display:flex;flex-direction:column;">
          <div class="modal-header">
            <h3>批量查重扫描（模糊匹配 + 同电话）</h3>
            <button class="btn-ghost btn-icon" @click="showDedupe = false">✕</button>
          </div>
          <div class="modal-body" style="overflow-y:auto;">
            <div v-if="dedupeLoading" style="text-align:center;padding:24px;color:var(--text-tertiary)">扫描中...</div>
            <div v-else-if="!dedupeGroups.length" style="text-align:center;padding:24px;color:var(--text-tertiary)">未发现疑似重复线索 ✓</div>
            <div v-for="(g, gi) in dedupeGroups" :key="gi" class="dedupe-group">
              <div class="dedupe-group-title">分组 {{ gi + 1 }} · {{ g.reason }}</div>
              <table class="table" style="font-size:13px;">
                <thead>
                  <tr><th>公司名称</th><th>联系人</th><th>电话</th><th>状态</th><th>负责人</th><th></th></tr>
                </thead>
                <tbody>
                  <tr v-for="(it, ii) in g.items" :key="it.id">
                    <td>{{ it.companyName }}<span v-if="ii === 0" class="mini-tag" style="margin-left:6px;">保留</span></td>
                    <td>{{ it.contactName }}</td>
                    <td>{{ it.phone }}</td>
                    <td>{{ statusLabel(it.status) }}</td>
                    <td>{{ it.owner || '—' }}</td>
                    <td>
                      <button v-if="ii > 0 && it.status !== 'converted'" class="btn-ghost btn-sm btn-action" @click="handleMerge(it, g.items[0])">并入首条</button>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- Referral Board Modal (#8) -->
    <Teleport to="body">
      <div v-if="showReferral" class="modal-overlay" @click.self="showReferral = false">
        <div class="modal" style="width:760px;max-height:86vh;display:flex;flex-direction:column;">
          <div class="modal-header">
            <h3>转介绍看板</h3>
            <button class="btn-ghost btn-icon" @click="showReferral = false">✕</button>
          </div>
          <div class="modal-body" style="overflow-y:auto;">
            <div v-if="referralStats" class="referral-cards">
              <div class="referral-card"><div class="referral-num">{{ referralStats.totalReferralLeads }}</div><div class="referral-label">转介绍线索</div></div>
              <div class="referral-card"><div class="referral-num">{{ referralStats.converted }}</div><div class="referral-label">已转化</div></div>
              <div class="referral-card"><div class="referral-num">{{ referralStats.conversionRate }}%</div><div class="referral-label">转化率</div></div>
              <div class="referral-card"><div class="referral-num">¥{{ referralStats.pendingAmount.toFixed(0) }}</div><div class="referral-label">待发奖励</div></div>
              <div class="referral-card"><div class="referral-num">¥{{ referralStats.paidAmount.toFixed(0) }}</div><div class="referral-label">已发奖励</div></div>
            </div>
            <h4 style="margin:16px 0 8px;font-size:14px;">奖励记录</h4>
            <table class="table" style="font-size:13px;">
              <thead>
                <tr><th>介绍人</th><th>线索</th><th>规则</th><th>金额</th><th>状态</th><th></th></tr>
              </thead>
              <tbody>
                <tr v-if="!referralRewards.length"><td colspan="6" style="text-align:center;padding:20px;color:var(--text-tertiary)">暂无奖励记录</td></tr>
                <tr v-for="rr in referralRewards" :key="rr.id">
                  <td>{{ rr.referrerName || rr.referrerId }}<span class="mini-tag" style="margin-left:6px;">{{ referrerTypeLabel(rr.referrerType) }}</span></td>
                  <td>{{ rr.leadName }}</td>
                  <td>{{ rr.ruleName }}</td>
                  <td>¥{{ Number(rr.amount).toFixed(0) }}</td>
                  <td><span class="badge" :class="rewardBadge(rr.status)">{{ rewardLabel(rr.status) }}</span></td>
                  <td style="white-space:nowrap;">
                    <button v-if="rr.status === 'pending'" class="btn-ghost btn-sm btn-action" @click="handleReward(rr, 'approved')">批准</button>
                    <button v-if="rr.status === 'approved'" class="btn-ghost btn-sm btn-action" @click="handleReward(rr, 'paid')">发放</button>
                  </td>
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
import { ref, computed, onMounted, reactive } from 'vue'
import { useDataStore } from '@/stores/data'
import { api } from '@/stores/app'
import { useToast } from '@/composables/useToast'
import AcquisitionOverview from '@/components/common/AcquisitionOverview.vue'

const dataStore = useDataStore()
const toast = useToast()

// 线索总览 KPI:全部从已加载线索数据计算
const leadStats = computed(() => {
  const all = dataStore.leads
  const converted = all.filter(l => l.status === 'converted').length
  const following = all.filter(l => l.status === 'following' || l.status === 'assigned').length
  const thisMonth = new Date().toISOString().slice(0, 7)
  const monthNew = all.filter(l => (l.createdAt || '').slice(0, 7) === thisMonth).length
  const rate = all.length ? Math.round(converted / all.length * 100) : 0
  return [
    { label: '线索总量', value: all.length, tone: 'primary' },
    { label: '跟进中', value: following, hint: `含已分配 ${all.filter(l => l.status === 'assigned').length} 条` },
    { label: '已转化客户', value: converted, hint: `转化率 ${rate}%`, hintTone: rate >= 20 ? 'up' : '' },
    { label: '本月新增', value: monthNew, hint: `未验证 ${all.filter(l => !l.validated && l.status !== 'new').length} 条`, tone: 'accent' },
  ]
})
const search = ref('')
const statusFilter = ref('all')
const poolTab = ref(false)
const showModal = ref(false)
const showAssign = ref(false)
const showConvert = ref(false)
const editingId = ref(null)
const submitting = ref(false)
const loading = ref(true)
const dupWarning = ref(false)
const assignTarget = ref(null)
const convertTarget = ref(null)
const salesUsers = ref([])

const form = reactive({
  companyName: '', contactName: '', phone: '', email: '',
  sourcePrimary: '', sourceSecondary: '', sourceActivity: '',
  industry: '', scale: '', region: '', demand: '',
  referrerType: '', referrerName: ''
})
const assignForm = reactive({ ownerId: '', ownerName: '' })
const convertForm = reactive({ name: '', type: 'enterprise', level: 'A', industry: '' })

// #31 批量查重
const showDedupe = ref(false)
const dedupeLoading = ref(false)
const dedupeGroups = ref([])
const fuzzySuspects = ref([])
// #8 转介绍看板
const showReferral = ref(false)
const referralStats = ref(null)
const referralRewards = ref([])

onMounted(async () => {
  if (!dataStore.loaded) {
    try { await dataStore.fetchAll() } catch (e) { toast.error('加载失败') }
  }
  try {
    const res = await api.get('/users/lookup')
    salesUsers.value = res.data?.data || []
  } catch (e) { /* non-critical */ }
  loading.value = false
})

const leadsByStatus = (status) => dataStore.leads.filter(l => l.status === status)

const filteredLeads = computed(() => {
  let list = poolTab.value ? dataStore.leads.filter(l => l.status === 'new' && !l.ownerId) : dataStore.leads
  if (statusFilter.value !== 'all') list = list.filter(l => l.status === statusFilter.value)
  if (search.value.trim()) {
    const q = search.value.toLowerCase()
    list = list.filter(l =>
      l.companyName.toLowerCase().includes(q) ||
      l.contactName.toLowerCase().includes(q) ||
      l.phone.includes(q)
    )
  }
  return list
})

const secondaryOptions = computed(() => {
  const cat = dataStore.leadSources.find(s => s.key === form.sourcePrimary)
  return cat ? cat.children : []
})

function sourceLabel(primary, secondary) {
  const cat = dataStore.leadSources.find(s => s.key === primary)
  if (!cat) return primary || '—'
  const opt = cat.children.find(c => c.key === secondary)
  return opt ? `${cat.label} / ${opt.label}` : cat.label
}

function cleaningLabel(status) {
  const m = { needs_cleaning: '待清洗', invalid_phone: '无效号码', wrong_industry: '非目标行业', no_demand: '无需求', duplicate: '重复' }
  return m[status] || status
}
function verifyMethodLabel(method) {
  const m = { phone: '电话验证', sms: '短信验证', email: '邮箱验证' }
  return m[method] || method
}

async function handleVerify(l) {
  try {
    await dataStore.verifyLead(l.id, 'phone')
    toast.success('线索已验证')
  } catch (e) { toast.error('验证失败') }
}

async function handleAutoComplete(l) {
  try {
    const res = await dataStore.autoCompleteLead(l.id)
    toast.success(`已补全：${res.completedFields?.join('、')}`)
  } catch (e) { toast.error('补全失败') }
}

function statusLabel(status) {
  const map = { new: '新建', assigned: '已分配', following: '跟进中', converted: '已转化', closed: '已关闭' }
  return map[status] || status
}

function statusBadge(status) {
  const map = { new: 'badge-info', assigned: 'badge-neutral', following: 'badge-warning', converted: 'badge-success', closed: 'badge-danger' }
  return map[status] || ''
}

function gradeLabel(grade) {
  const map = { hot: '热线索', warm: '温线索', cold: '冷线索' }
  return map[grade] || grade
}

function scoreColor(score) {
  if (score >= 80) return '#10b981'
  if (score >= 50) return '#f59e0b'
  return '#ef4444'
}

function resetForm() {
  form.companyName = ''; form.contactName = ''; form.phone = ''; form.email = ''
  form.sourcePrimary = ''; form.sourceSecondary = ''; form.sourceActivity = ''
  form.industry = ''; form.scale = ''; form.region = ''; form.demand = ''
  form.referrerType = ''; form.referrerName = ''
  dupWarning.value = false
  fuzzySuspects.value = []
}

function openCreate() {
  editingId.value = null
  resetForm()
  showModal.value = true
}

async function checkDup() {
  if (!form.phone && !form.companyName) return
  try {
    const res = await api.get('/leads/check/fuzzy-duplicate', {
      params: { companyName: form.companyName, phone: form.phone }
    })
    const data = res.data?.data || {}
    dupWarning.value = !!data.exactHit
    fuzzySuspects.value = data.exactHit ? [] : (data.suspected || [])
  } catch (e) { /* ignore */ }
}

// ── #31 批量查重 ──
async function openDedupeScan() {
  showDedupe.value = true
  dedupeLoading.value = true
  dedupeGroups.value = []
  try {
    const res = await api.get('/leads/dedupe-scan')
    dedupeGroups.value = res.data?.data?.groups || []
  } catch (e) {
    toast.error('查重扫描失败')
  } finally {
    dedupeLoading.value = false
  }
}

async function handleMerge(source, target) {
  if (!confirm(`确定将「${source.companyName}」并入「${target.companyName}」？\n来源线索将关闭并标记为重复，跟进记录会并入目标。`)) return
  try {
    await api.post(`/leads/${target.id}/merge`, { sourceId: source.id })
    toast.success('合并成功')
    await openDedupeScan()
    try { await dataStore.fetchLeads?.() } catch (e) { /* non-critical */ }
  } catch (e) {
    toast.error(e.response?.data?.message || '合并失败')
  }
}

// ── #8 转介绍看板 ──
async function openReferralBoard() {
  showReferral.value = true
  referralStats.value = null
  referralRewards.value = []
  try {
    const [stats, rewards] = await Promise.all([
      api.get('/referral-stats'),
      api.get('/referral-rewards'),
    ])
    referralStats.value = stats.data?.data || null
    referralRewards.value = rewards.data?.data || []
  } catch (e) {
    toast.error('加载转介绍数据失败')
  }
}

async function handleReward(rr, status) {
  try {
    await api.put(`/referral-rewards/${rr.id}`, { status })
    toast.success(status === 'approved' ? '奖励已批准' : '奖励已发放')
    await openReferralBoard()
  } catch (e) {
    toast.error('操作失败')
  }
}

function referrerTypeLabel(t) {
  const m = { customer: '老客户', partner: '伙伴', user: '员工' }
  return m[t] || t || '未知'
}
function rewardLabel(s) {
  const m = { pending: '待审核', approved: '已批准', paid: '已发放' }
  return m[s] || s
}
function rewardBadge(s) {
  const m = { pending: 'badge-warning', approved: 'badge-info', paid: 'badge-success' }
  return m[s] || ''
}

async function handleSubmit() {
  if (!form.companyName || !form.contactName || !form.phone) return
  submitting.value = true
  try {
    await dataStore.createLead({ ...form })
    toast.success('创建成功')
    showModal.value = false
  } catch (e) {
    toast.error(e.response?.data?.message || '操作失败')
  } finally {
    submitting.value = false
  }
}

async function handleDelete(l) {
  if (!confirm(`确定删除线索「${l.companyName}」？`)) return
  try {
    await dataStore.deleteLead(l.id)
    toast.success('删除成功')
  } catch (e) {
    toast.error('删除失败')
  }
}

function openAssign(l) {
  assignTarget.value = l
  assignForm.ownerId = ''
  assignForm.ownerName = ''
  showAssign.value = true
}

async function handleAssign() {
  const user = salesUsers.value.find(u => u.id === assignForm.ownerId)
  if (!user) return
  try {
    await dataStore.assignLead(assignTarget.value.id, user.id, user.name)
    toast.success('线索分配成功')
    showAssign.value = false
  } catch (e) {
    toast.error('分配失败')
  }
}

async function handleClaim(l) {
  try {
    await dataStore.claimLead(l.id)
    toast.success('线索领取成功')
  } catch (e) {
    toast.error('领取失败：' + (e.response?.data?.message || '线索可能已被领取'))
  }
}

async function handleReclaim(l) {
  if (!confirm('确定要将该线索回收至公海吗？')) return
  try {
    await dataStore.reclaimLead(l.id)
    toast.success('已回收至公海')
  } catch (e) {
    toast.error('回收失败')
  }
}

function openConvert(l) {
  convertTarget.value = l
  convertForm.name = l.companyName
  convertForm.industry = l.industry || ''
  convertForm.type = 'enterprise'
  convertForm.level = 'A'
  showConvert.value = true
}

async function handleConvert() {
  if (!convertForm.name) return
  try {
    await dataStore.convertLead(convertTarget.value.id, { ...convertForm })
    toast.success('线索已成功转化为客户')
    showConvert.value = false
  } catch (e) {
    toast.error('转化失败：' + (e.response?.data?.message || '未知错误'))
  }
}
</script>

<style scoped>
.pool-banner {
  display: flex; flex-direction: column; gap: 4px;
  padding: 12px 16px; border-radius: 8px;
  background: linear-gradient(135deg, #eff6ff, #f0fdf4);
  border: 1px solid #dbeafe; font-size: 14px;
}
.mini-tag {
  font-size: 11px; padding: 1px 6px; border-radius: 4px;
  background: var(--bg-secondary); color: var(--text-secondary);
}
.source-badge {
  font-size: 12px; padding: 2px 8px; border-radius: 4px;
  background: #f3f0ff; color: #7c3aed;
}
.grade-badge {
  font-size: 11px; padding: 1px 6px; border-radius: 4px;
}
.grade-hot { background: #fef2f2; color: #dc2626; }
.grade-warm { background: #fffbeb; color: #d97706; }
.grade-cold { background: #f3f4f6; color: #6b7280; }

.cleaning-badge {
  display: inline-block;
  padding: 2px 6px;
  border-radius: 10px;
  font-size: 11px;
  font-weight: 500;
}
.cleaning-badge.cleaning-needs_cleaning { background: #fef3c7; color: #92400e; }
.cleaning-badge.cleaning-invalid_phone { background: #fee2e2; color: #991b1b; }
.cleaning-badge.cleaning-wrong_industry { background: #fef3c7; color: #92400e; }
.cleaning-badge.cleaning-no_demand { background: #e5e7eb; color: #374151; }
.cleaning-badge.cleaning-duplicate { background: #fee2e2; color: #991b1b; }

.verify-badge {
  font-size: 11px;
  color: #059669;
  margin-top: 2px;
}
.verify-badge.unverified { color: #d97706; }

.sla-text {
  font-size: 11px;
  color: #059669;
  margin-top: 2px;
}
.sla-text.sla-over { color: #dc2626; font-weight: 500; }
.score-display {
  display: flex; align-items: center; gap: 8px; min-width: 80px;
}
.score-bar {
  width: 60px; height: 4px; border-radius: 2px;
  background: var(--bg-secondary); overflow: hidden;
}
.score-fill {
  height: 100%; border-radius: 2px; transition: width .3s;
}
.score-num {
  font-size: 13px; font-weight: 600; color: var(--text-primary);
}
.chip-count {
  font-size: 11px; opacity: .6;
}
.btn-action {
  color: #3b82f6 !important;
}

/* Reuse modal styles */
.modal-overlay {
  position: fixed; inset: 0; z-index: 1000;
  background: rgba(0,0,0,.45); backdrop-filter: blur(4px);
  display: grid; place-items: center;
}
.modal-card {
  background: var(--bg-card, #fff); border-radius: 12px;
  max-width: 92vw; max-height: 90vh; overflow-y: auto;
  box-shadow: 0 20px 60px rgba(0,0,0,.2);
}
.modal-header {
  display: flex; justify-content: space-between; align-items: center;
  padding: 20px 24px 0;
}
.modal-header h3 { font-size: 16px; font-weight: 600; margin: 0; }
.modal-body { padding: 20px 24px; }
.modal-footer {
  display: flex; justify-content: flex-end; gap: 8px;
  padding: 0 24px 20px;
}
.form-row { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; }

.dedupe-group {
  border: 1px solid var(--border, #e5e7eb); border-radius: 8px;
  padding: 12px; margin-bottom: 12px;
}
.dedupe-group-title {
  font-size: 13px; font-weight: 600; margin-bottom: 8px;
  color: var(--text-secondary);
}
.referral-cards {
  display: grid; grid-template-columns: repeat(5, 1fr); gap: 12px;
}
.referral-card {
  background: var(--bg-secondary, #f9fafb); border-radius: 8px;
  padding: 14px; text-align: center;
}
.referral-num { font-size: 20px; font-weight: 700; color: var(--text-primary); }
.referral-label { font-size: 12px; color: var(--text-tertiary); margin-top: 4px; }
</style>
