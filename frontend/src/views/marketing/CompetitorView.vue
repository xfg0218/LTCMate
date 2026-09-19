<template>
  <div class="page-view">
    <AcquisitionOverview
      icon="⚔"
      title="竞品客户库"
      desc="竞品主数据 → 客户挖掘 → 触达跟进 → 一键转线索,配合战绩对标打遭遇战"
      :stats="competitorStats"
    >
      <template #actions>
        <button class="btn btn-primary" v-perm="'lead:edit'" @click="openCreateCustomer">+ 新增竞品客户</button>
      </template>
    </AcquisitionOverview>

    <div v-if="loading" style="text-align:center;padding:40px;color:var(--text-tertiary)">加载中...</div>

    <template v-else>
      <div class="aq-toolbar">
        <div class="aq-seg">
          <div class="aq-seg-item" :class="{ active: tab === 'customers' }" @click="tab = 'customers'">竞品客户</div>
          <div class="aq-seg-item" :class="{ active: tab === 'competitors' }" @click="tab = 'competitors'">竞品主数据</div>
          <div class="aq-seg-item" :class="{ active: tab === 'intels' }" @click="tab = 'intels'; loadIntels()">竞品情报</div>
          <div class="aq-seg-item" :class="{ active: tab === 'winloss' }" @click="tab = 'winloss'; loadWinLoss()">战绩对标</div>
        </div>
        <template v-if="tab === 'customers'">
          <div class="aq-toolbar-spacer" />
          <div class="aq-chip" :class="{ active: statusFilter === '' }" @click="statusFilter = ''">全部</div>
          <div class="aq-chip" :class="{ active: statusFilter === 'new' }" @click="statusFilter = 'new'">新建</div>
          <div class="aq-chip" :class="{ active: statusFilter === 'contacting' }" @click="statusFilter = 'contacting'">触达中</div>
          <div class="aq-chip" :class="{ active: statusFilter === 'converted' }" @click="statusFilter = 'converted'">已转化</div>
          <div class="aq-chip" :class="{ active: statusFilter === 'closed' }" @click="statusFilter = 'closed'">已关闭</div>
        </template>
        <template v-else-if="tab === 'competitors'">
          <div class="aq-toolbar-spacer" />
          <button class="btn btn-primary btn-sm" v-perm="'lead:edit'" @click="openCreateCompetitor">+ 新增竞品</button>
        </template>
        <template v-else-if="tab === 'intels'">
          <div class="aq-toolbar-spacer" />
          <select class="form-input" style="width:180px;" v-model="intelFilter" @change="loadIntels()">
            <option value="">全部竞品</option>
            <option v-for="cp in competitors" :key="cp.id" :value="cp.id">{{ cp.name }}</option>
          </select>
          <button class="btn btn-primary btn-sm" v-perm="'lead:edit'" @click="openIntelEdit(null)">+ 新增情报</button>
        </template>
      </div>

      <!-- 竞品客户 -->
      <template v-if="tab === 'customers'">
        <div class="aq-count">共 {{ customers.length }} 家</div>
        <EmptyState v-if="customers.length === 0" icon="⚔" title="暂无竞品客户"
          description="点击右上角「新增竞品客户」登记在用竞品的潜在客户" />
        <div v-else class="aq-grid">
          <div v-for="cc in customers" :key="cc.id" class="aq-card" :data-tone="custTone(cc.status)">
            <div class="aq-card-head">
              <div class="aq-card-title">{{ cc.companyName }}</div>
              <div class="aq-card-badges">
                <span class="badge" :class="custBadge(cc.status)">{{ custLabel(cc.status) }}</span>
              </div>
            </div>
            <div v-if="[cc.region, cc.industry].filter(Boolean).length" class="aq-card-sub">{{ [cc.region, cc.industry].filter(Boolean).join(' / ') }}</div>
            <div class="aq-card-meta">
              <div class="aq-meta">
                <div class="aq-meta-label">在用竞品</div>
                <div class="aq-meta-value">{{ competitorName(cc.competitorId) }}<div v-if="cc.usingProduct" style="font-size:12px;color:var(--text-3)">{{ cc.usingProduct }}</div></div>
              </div>
              <div class="aq-meta">
                <div class="aq-meta-label">联系人</div>
                <div class="aq-meta-value">{{ cc.contactName || '—' }}<div v-if="cc.phone" style="font-size:12px;color:var(--text-3)">{{ cc.phone }}</div></div>
              </div>
              <div class="aq-meta"><div class="aq-meta-label">痛点</div><div class="aq-meta-value" :title="cc.painPoint">{{ cc.painPoint || '—' }}</div></div>
              <div class="aq-meta">
                <div class="aq-meta-label">触达</div>
                <div class="aq-meta-value">{{ cc.reachCount }} 次<div v-if="cc.lastReachAt" style="font-size:12px;color:var(--text-3)">{{ cc.lastReachAt }}</div></div>
              </div>
            </div>
            <div class="aq-card-foot">
              <div class="aq-card-info"></div>
              <div class="aq-card-actions">
                <button class="btn-ghost btn-sm btn-action" v-perm="'lead:edit'" @click="openReach(cc)">触达</button>
                <button v-if="!cc.convertedLeadId" class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="toLead(cc)">转线索</button>
                <router-link v-else class="table-link" :to="`/leads/${cc.convertedLeadId}`">查看线索</router-link>
                <button class="btn-ghost btn-sm" @click="viewReaches(cc)">记录</button>
                <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="deleteCustomer(cc)">✕</button>
              </div>
            </div>
          </div>
        </div>
      </template>

      <!-- 竞品主数据 -->
      <template v-else-if="tab === 'competitors'">
        <div class="aq-count">共 {{ competitors.length }} 个竞品</div>
        <EmptyState v-if="competitors.length === 0" icon="◈" title="暂无竞品档案"
          description="点击右上角「新增竞品」建立竞品主数据" />
        <div v-else class="aq-grid">
          <div v-for="cp in competitors" :key="cp.id" class="aq-card" :data-tone="threatTone(cp.threatLevel)">
            <div class="aq-card-head">
              <div class="aq-card-title">{{ cp.name }}</div>
              <div class="aq-card-badges">
                <span class="badge" :class="threatBadge(cp.threatLevel)">{{ threatLabel(cp.threatLevel) }}</span>
              </div>
            </div>
            <div class="aq-card-meta">
              <div class="aq-meta"><div class="aq-meta-label">优势</div><div class="aq-meta-value" :title="cp.strengths">{{ cp.strengths || '—' }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">劣势</div><div class="aq-meta-value" :title="cp.weaknesses">{{ cp.weaknesses || '—' }}</div></div>
              <div class="aq-meta">
                <div class="aq-meta-label">网站</div>
                <div class="aq-meta-value"><a v-if="cp.website" :href="cp.website" target="_blank">{{ cp.website }}</a><span v-else>—</span></div>
              </div>
            </div>
            <div class="aq-card-foot">
              <div class="aq-card-info"></div>
              <div class="aq-card-actions">
                <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="openCreateCompetitor(cp)">编辑</button>
                <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="deleteCompetitor(cp)">✕</button>
              </div>
            </div>
          </div>
        </div>
      </template>

      <!-- 竞品情报库（#77） -->
      <template v-else-if="tab === 'intels'">
        <div class="aq-count">共 {{ intels.length }} 条情报</div>
        <EmptyState v-if="intels.length === 0" icon="✎" title="暂无竞品情报"
          description="点击工具栏「新增情报」录入赢丢单复盘与市场动态" />
        <div v-else class="aq-grid">
          <div v-for="it in intels" :key="it.id" class="aq-card" :data-tone="impactTone(it.impactLevel)">
            <div class="aq-card-head">
              <div class="aq-card-title">{{ it.title }}</div>
              <div class="aq-card-badges">
                <span class="badge" :class="intelCatBadge(it.category)">{{ intelCatLabel(it.category) }}</span>
                <span class="badge" :class="impactBadge(it.impactLevel)">{{ { high: '高', medium: '中', low: '低' }[it.impactLevel] }}</span>
              </div>
            </div>
            <div v-if="it.content" class="aq-card-sub" :title="it.content">{{ it.content }}</div>
            <div class="aq-card-meta">
              <div class="aq-meta"><div class="aq-meta-label">竞品</div><div class="aq-meta-value">{{ it.competitorName }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">来源</div><div class="aq-meta-value">{{ it.source || '—' }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">录入人</div><div class="aq-meta-value">{{ it.createdByName || '—' }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">时间</div><div class="aq-meta-value">{{ (it.createdAt || '').slice(0, 10) }}</div></div>
            </div>
            <div class="aq-card-foot">
              <div class="aq-card-info"></div>
              <div class="aq-card-actions">
                <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="deleteIntel(it)">✕</button>
              </div>
            </div>
          </div>
        </div>
      </template>

      <!-- 战绩对标看板（#77） -->
      <template v-else>
        <div class="aq-count">共 {{ winLoss.length }} 个竞品</div>
        <EmptyState v-if="winLoss.length === 0" icon="▣" title="暂无遭遇战数据"
          description="在商机竞品登记中标记中标方后自动生成对标" />
        <div v-else class="aq-grid">
          <div v-for="row in winLoss" :key="row.competitorName" class="aq-card" data-tone="primary">
            <div class="aq-card-head">
              <div class="aq-card-title">{{ row.competitorName }}</div>
            </div>
            <div class="aq-card-meta cols-3">
              <div class="aq-meta"><div class="aq-meta-label">遭遇</div><div class="aq-meta-value">{{ row.encounters }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">赢</div><div class="aq-meta-value positive">{{ row.wins }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">丢</div><div class="aq-meta-value negative">{{ row.losses }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">胜率</div><div class="aq-meta-value">{{ row.winRate.toFixed(1) }}%</div></div>
              <div class="aq-meta"><div class="aq-meta-label">主观胜率均值</div><div class="aq-meta-value">{{ row.avgWinRate.toFixed(1) }}%</div></div>
            </div>
          </div>
        </div>
      </template>
    </template>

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
import EmptyState from '@/components/common/EmptyState.vue'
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
const custTone = (s) => ({ new: 'info', contacting: 'warning', converted: 'success', closed: 'neutral' }[s] || '')
const threatLabel = (t) => ({ high: '高威胁', medium: '中威胁', low: '低威胁' }[t] || t)
const threatBadge = (t) => ({ high: 'badge-danger', medium: 'badge-warning', low: 'badge-default' }[t] || 'badge-default')
const threatTone = (t) => ({ high: 'danger', medium: 'warning', low: 'neutral' }[t] || '')
const impactTone = (l) => ({ high: 'danger', medium: 'warning', low: 'neutral' }[l] || '')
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
