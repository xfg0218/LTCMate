<template>
  <div class="page-view">
    <AcquisitionOverview
      icon="⇶"
      title="渠道台账"
      desc="SEO/SEM 关键词 · 广告落地页 · 社媒发布 · 伙伴转介绍,四类渠道投放记账与效果归因"
      :stats="channelStats"
    >
      <template #actions>
        <button class="btn btn-primary" v-perm="'lead:edit'" @click="openCreate">+ 新增</button>
      </template>
    </AcquisitionOverview>

    <div v-if="loading" style="text-align:center;padding:40px;color:var(--text-tertiary)">加载中...</div>

    <template v-else>
      <div class="aq-toolbar">
        <div class="aq-seg">
          <div class="aq-seg-item" :class="{ active: tab === 'keywords' }" @click="tab = 'keywords'">关键词</div>
          <div class="aq-seg-item" :class="{ active: tab === 'landing' }" @click="tab = 'landing'">落地页</div>
          <div class="aq-seg-item" :class="{ active: tab === 'social' }" @click="tab = 'social'">社媒</div>
          <div class="aq-seg-item" :class="{ active: tab === 'partner' }" @click="tab = 'partner'">伙伴转介绍</div>
        </div>
      </div>

      <!-- 关键词台账 -->
      <template v-if="tab === 'keywords'">
        <div class="aq-count">共 {{ keywords.length }} 个关键词</div>
        <EmptyState v-if="keywords.length === 0" icon="⌨" title="暂无关键词"
          description="点击右上角「新增」登记 SEO/SEM 关键词" />
        <div v-else class="aq-grid">
          <div v-for="k in keywords" :key="k.id" class="aq-card" :data-tone="k.status === 'tracking' ? 'success' : 'neutral'">
            <div class="aq-card-head">
              <div class="aq-card-title">{{ k.keyword }}</div>
              <div class="aq-card-badges">
                <span class="badge" :class="k.channel === 'sem' ? 'badge-info' : 'badge-neutral'">{{ k.channel.toUpperCase() }}</span>
                <span class="badge" :class="k.status === 'tracking' ? 'badge-success' : 'badge-default'">{{ k.status === 'tracking' ? '追踪中' : '已暂停' }}</span>
              </div>
            </div>
            <div v-if="k.url" class="aq-card-sub">{{ k.url }}</div>
            <div class="aq-card-meta cols-3">
              <div class="aq-meta"><div class="aq-meta-label">排名</div><div class="aq-meta-value">{{ k.position || '—' }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">月搜索量</div><div class="aq-meta-value">{{ k.monthlySearch }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">花费</div><div class="aq-meta-value">{{ k.cost }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">点击</div><div class="aq-meta-value">{{ k.clicks }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">表单线索</div><div class="aq-meta-value">{{ k.formLeads }}</div></div>
            </div>
            <div class="aq-card-foot">
              <div class="aq-card-info"></div>
              <div class="aq-card-actions">
                <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="openCreateKeyword(k)">编辑</button>
                <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="deleteKeyword(k)">✕</button>
              </div>
            </div>
          </div>
        </div>
      </template>

      <!-- 落地页 -->
      <template v-else-if="tab === 'landing'">
        <div class="aq-count">共 {{ pages.length }} 个落地页</div>
        <EmptyState v-if="pages.length === 0" icon="▤" title="暂无落地页"
          description="点击右上角「新增」登记广告落地页" />
        <div v-else class="aq-grid">
          <div v-for="p in pages" :key="p.id" class="aq-card" data-tone="primary">
            <div class="aq-card-head">
              <div class="aq-card-title">{{ p.name }}</div>
            </div>
            <div class="aq-card-sub"><a v-if="p.url" :href="p.url" target="_blank" class="table-link">{{ p.url }}</a><span v-else>—</span></div>
            <div class="aq-card-bar">
              <div class="aq-bar"><div class="aq-bar-fill" :style="{ width: (p.submitCount > 0 ? Math.round(p.leadCount / p.submitCount * 100) : 0) + '%' }"></div></div>
              <span class="aq-bar-num">{{ p.submitCount > 0 ? Math.round(p.leadCount / p.submitCount * 100) + '%' : '—' }}</span>
            </div>
            <div class="aq-card-meta">
              <div class="aq-meta"><div class="aq-meta-label">表单字段</div><div class="aq-meta-value">{{ p.formFields || '—' }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">访问</div><div class="aq-meta-value">{{ p.visitCount }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">提交</div><div class="aq-meta-value">{{ p.submitCount }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">线索</div><div class="aq-meta-value">{{ p.leadCount }}</div></div>
            </div>
            <div class="aq-card-foot">
              <div class="aq-card-info"></div>
              <div class="aq-card-actions">
                <button class="btn-ghost btn-sm btn-action" v-perm="'lead:edit'" @click="openSubmit(p)">模拟表单</button>
                <button class="btn-ghost btn-sm" @click="viewSubmissions(p)">提交记录</button>
                <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="openCreatePage(p)">编辑</button>
                <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="deletePage(p)">✕</button>
              </div>
            </div>
          </div>
        </div>
      </template>

      <!-- 社媒 -->
      <template v-else-if="tab === 'social'">
        <div class="aq-count">共 {{ posts.length }} 条发布</div>
        <EmptyState v-if="posts.length === 0" icon="✦" title="暂无发布记录"
          description="点击右上角「新增」登记社媒发布" />
        <div v-else class="aq-grid">
          <div v-for="p in posts" :key="p.id" class="aq-card" data-tone="info">
            <div class="aq-card-head">
              <div class="aq-card-title">{{ p.title }}</div>
              <div class="aq-card-badges">
                <span class="badge badge-neutral">{{ platformLabel(p.platform) }}</span>
              </div>
            </div>
            <div v-if="p.publishUrl" class="aq-card-sub"><a :href="p.publishUrl" target="_blank" class="table-link">原文链接</a></div>
            <div class="aq-card-meta cols-3">
              <div class="aq-meta"><div class="aq-meta-label">发布时间</div><div class="aq-meta-value">{{ p.publishAt || '—' }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">阅读</div><div class="aq-meta-value">{{ p.views }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">点赞</div><div class="aq-meta-value">{{ p.likes }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">评论</div><div class="aq-meta-value">{{ p.comments }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">线索</div><div class="aq-meta-value">{{ p.leadCount }}</div></div>
            </div>
            <div class="aq-card-foot">
              <div class="aq-card-info"></div>
              <div class="aq-card-actions">
                <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="openCreatePost(p)">编辑</button>
                <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="deletePost(p)">✕</button>
              </div>
            </div>
          </div>
        </div>
      </template>

      <!-- 伙伴转介绍 -->
      <template v-else>
        <div class="aq-count">共 {{ partnerRows.length }} 条伙伴数据</div>
        <EmptyState v-if="partnerRows.length === 0" icon="⇄" title="暂无伙伴数据"
          description="伙伴转介绍为只读台账，由伙伴推荐线索自动汇总" />
        <div v-else class="aq-grid">
          <div v-for="p in partnerRows" :key="p.partnerId" class="aq-card" data-tone="primary">
            <div class="aq-card-head">
              <div class="aq-card-title">{{ p.partnerName }}</div>
              <div class="aq-card-badges">
                <span class="badge badge-neutral">{{ partnerTypeLabel(p.type) }}</span>
              </div>
            </div>
            <div class="aq-card-meta cols-3">
              <div class="aq-meta"><div class="aq-meta-label">推荐线索</div><div class="aq-meta-value">{{ p.referralLeads }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">已转化</div><div class="aq-meta-value positive">{{ p.converted }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">奖励待付</div><div class="aq-meta-value">{{ p.rewardPending.toFixed(2) }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">奖励已付</div><div class="aq-meta-value">{{ p.rewardPaid.toFixed(2) }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">分成累计</div><div class="aq-meta-value">{{ p.commissionSum.toFixed(2) }}</div></div>
            </div>
          </div>
        </div>
      </template>
    </template>

    <!-- 关键词弹窗 -->
    <Teleport to="body">
      <div v-if="showKwModal" class="modal-overlay" @click.self="showKwModal = false">
        <div class="modal" style="width:560px;">
          <div class="modal-header"><h3>{{ editingKw ? '编辑关键词' : '新增关键词' }}</h3><button class="btn-ghost btn-icon" @click="showKwModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-row">
              <div class="form-group"><label class="form-label">关键词 *</label><input class="form-input" v-model="kwForm.keyword" /></div>
              <div class="form-group">
                <label class="form-label">渠道</label>
                <select class="form-input" v-model="kwForm.channel"><option value="sem">SEM</option><option value="seo">SEO</option></select>
              </div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">排名</label><input class="form-input" type="number" v-model.number="kwForm.position" /></div>
              <div class="form-group"><label class="form-label">月搜索量</label><input class="form-input" type="number" v-model.number="kwForm.monthlySearch" /></div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">花费（SEM）</label><input class="form-input" type="number" v-model.number="kwForm.cost" /></div>
              <div class="form-group"><label class="form-label">点击</label><input class="form-input" type="number" v-model.number="kwForm.clicks" /></div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">表单线索数</label><input class="form-input" type="number" v-model.number="kwForm.formLeads" /></div>
              <div class="form-group"><label class="form-label">落地URL</label><input class="form-input" v-model="kwForm.url" /></div>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showKwModal = false">取消</button>
            <button class="btn btn-primary" @click="saveKeyword" :disabled="!kwForm.keyword || saving">{{ saving ? '...' : '保存' }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 落地页弹窗 -->
    <Teleport to="body">
      <div v-if="showPageModal" class="modal-overlay" @click.self="showPageModal = false">
        <div class="modal" style="width:520px;">
          <div class="modal-header"><h3>{{ editingPage ? '编辑落地页' : '登记落地页' }}</h3><button class="btn-ghost btn-icon" @click="showPageModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-group"><label class="form-label">落地页名称 *</label><input class="form-input" v-model="pageForm.name" /></div>
            <div class="form-group"><label class="form-label">URL</label><input class="form-input" v-model="pageForm.url" /></div>
            <div class="form-group"><label class="form-label">表单字段</label><input class="form-input" v-model="pageForm.formFields" placeholder="公司名/姓名/电话/需求" /></div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">访问量</label><input class="form-input" type="number" v-model.number="pageForm.visitCount" /></div>
              <div class="form-group"><label class="form-label">提交量</label><input class="form-input" type="number" v-model.number="pageForm.submitCount" /></div>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showPageModal = false">取消</button>
            <button class="btn btn-primary" @click="savePage" :disabled="!pageForm.name || saving">{{ saving ? '...' : '保存' }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 社媒弹窗 -->
    <Teleport to="body">
      <div v-if="showPostModal" class="modal-overlay" @click.self="showPostModal = false">
        <div class="modal" style="width:560px;">
          <div class="modal-header"><h3>{{ editingPost ? '编辑发布' : '登记发布' }}</h3><button class="btn-ghost btn-icon" @click="showPostModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-row">
              <div class="form-group"><label class="form-label">标题 *</label><input class="form-input" v-model="postForm.title" /></div>
              <div class="form-group">
                <label class="form-label">平台</label>
                <select class="form-input" v-model="postForm.platform">
                  <option value="wechat">微信公众号</option><option value="weibo">微博</option>
                  <option value="douyin">抖音</option><option value="xiaohongshu">小红书</option><option value="zhihu">知乎</option>
                </select>
              </div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">发布时间</label><input class="form-input" type="date" v-model="postForm.publishAt" /></div>
              <div class="form-group"><label class="form-label">原文链接</label><input class="form-input" v-model="postForm.publishUrl" /></div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">阅读</label><input class="form-input" type="number" v-model.number="postForm.views" /></div>
              <div class="form-group"><label class="form-label">点赞</label><input class="form-input" type="number" v-model.number="postForm.likes" /></div>
              <div class="form-group"><label class="form-label">评论</label><input class="form-input" type="number" v-model.number="postForm.comments" /></div>
              <div class="form-group"><label class="form-label">线索数</label><input class="form-input" type="number" v-model.number="postForm.leadCount" /></div>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showPostModal = false">取消</button>
            <button class="btn btn-primary" @click="savePost" :disabled="!postForm.title || saving">{{ saving ? '...' : '保存' }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 模拟表单提交弹窗 -->
    <Teleport to="body">
      <div v-if="showSubmitModal" class="modal-overlay" @click.self="showSubmitModal = false">
        <div class="modal" style="width:480px;">
          <div class="modal-header"><h3>模拟表单提交 — {{ currentPage?.name }}</h3><button class="btn-ghost btn-icon" @click="showSubmitModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-group"><label class="form-label">公司名称 *</label><input class="form-input" v-model="submitForm.companyName" /></div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">联系人</label><input class="form-input" v-model="submitForm.contactName" /></div>
              <div class="form-group"><label class="form-label">电话 *</label><input class="form-input" v-model="submitForm.phone" /></div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">邮箱</label><input class="form-input" v-model="submitForm.email" /></div>
              <div class="form-group"><label class="form-label">UTM 来源</label><input class="form-input" v-model="submitForm.utmSource" placeholder="如：百度SEM" /></div>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showSubmitModal = false">取消</button>
            <button class="btn btn-primary" @click="saveSubmit" :disabled="!submitForm.companyName || saving">{{ saving ? '...' : '提交' }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 提交记录弹窗 -->
    <Teleport to="body">
      <div v-if="showSubmissions" class="modal-overlay" @click.self="showSubmissions = false">
        <div class="modal" style="width:760px;">
          <div class="modal-header"><h3>{{ currentPage?.name }} — 表单提交记录</h3><button class="btn-ghost btn-icon" @click="showSubmissions = false">✕</button></div>
          <div class="modal-body" style="max-height:60vh;overflow:auto;">
            <table class="table">
              <thead><tr><th>公司</th><th>联系人</th><th>电话/邮箱</th><th>UTM</th><th>线索</th><th>时间</th></tr></thead>
              <tbody>
                <tr v-if="submissions.length === 0"><td colspan="6" style="text-align:center;padding:24px;color:var(--text-tertiary)">暂无提交记录</td></tr>
                <tr v-for="s in submissions" :key="s.id">
                  <td>{{ s.companyName }}</td>
                  <td>{{ s.contactName || '—' }}</td>
                  <td>{{ s.phone || '—' }}<div v-if="s.email" style="font-size:12px;color:var(--text-tertiary)">{{ s.email }}</div></td>
                  <td>{{ s.utmSource || '—' }}</td>
                  <td>
                    <router-link v-if="s.convertedLeadId" class="table-link" :to="`/leads/${s.convertedLeadId}`">已转线索</router-link>
                    <span v-else style="color:var(--text-tertiary)">—</span>
                  </td>
                  <td>{{ s.createdAt }}</td>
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
import { ref, computed, onMounted, reactive } from 'vue'
import { api } from '@/stores/app'
import { useToast } from '@/composables/useToast'

const toast = useToast()
const tab = ref('keywords')
const loading = ref(true)
const saving = ref(false)
const keywords = ref([])
const kwStats = ref({})
const pages = ref([])
const posts = ref([])
const partnerRows = ref([])

// 渠道总览 KPI:SEM 汇总 + 四渠道资产计数
const channelStats = computed(() => {
  const kw = kwStats.value || {}
  const cpl = Number(kw.costPerLead) || 0
  return [
    { label: 'SEM 总花费', value: kw.totalCost || 0, unit: '元', tone: 'danger' },
    { label: '点击 → 线索', value: `${kw.totalClicks || 0} → ${kw.totalLeads || 0}`, hint: `转化 ${kw.totalClicks ? Math.round((kw.totalLeads || 0) / kw.totalClicks * 1000) / 10 : 0}%` },
    { label: '单线索成本', value: cpl, unit: '元', hint: cpl && cpl <= 200 ? '成本健康' : '关注投放效率', hintTone: cpl && cpl <= 200 ? 'up' : 'down', tone: 'accent' },
    { label: '渠道资产', value: `${keywords.value.length} 词 · ${pages.value.length} 页`, hint: `社媒 ${posts.value.length} · 转介绍 ${partnerRows.value.length} 条`, tone: 'primary' },
  ]
})
const submissions = ref([])
const currentPage = ref(null)
const showSubmissions = ref(false)

const showKwModal = ref(false)
const editingKw = ref(null)
const kwForm = reactive({ keyword: '', channel: 'sem', position: 0, monthlySearch: 0, cost: 0, clicks: 0, formLeads: 0, url: '' })
const showPageModal = ref(false)
const editingPage = ref(null)
const pageForm = reactive({ name: '', url: '', formFields: '', visitCount: 0, submitCount: 0 })
const showPostModal = ref(false)
const editingPost = ref(null)
const postForm = reactive({ title: '', platform: 'wechat', publishAt: '', publishUrl: '', views: 0, likes: 0, comments: 0, leadCount: 0 })
const showSubmitModal = ref(false)
const submitForm = reactive({ companyName: '', contactName: '', phone: '', email: '', utmSource: '' })

const platformLabel = (p) => ({ wechat: '微信公众号', weibo: '微博', douyin: '抖音', xiaohongshu: '小红书', zhihu: '知乎' }[p] || p)
const partnerTypeLabel = (t) => ({ integrator: '集成商', isv: 'ISV', channel: '渠道' }[t] || t)

async function load() {
  loading.value = true
  try {
    const [kw, ks, lp, sp, pl] = await Promise.all([
      api.get('/seo-keywords'), api.get('/keyword-stats'),
      api.get('/landing-pages'), api.get('/social-posts'),
      api.get('/partner-referral-ledger'),
    ])
    keywords.value = kw.data?.data || []
    kwStats.value = ks.data?.data || {}
    pages.value = lp.data?.data || []
    posts.value = sp.data?.data || []
    partnerRows.value = pl.data?.data || []
  } catch (e) { toast.error('加载失败') } finally { loading.value = false }
}
onMounted(load)

function openCreate() {
  if (tab.value === 'keywords') openCreateKeyword(null)
  else if (tab.value === 'landing') openCreatePage(null)
  else if (tab.value === 'social') openCreatePost(null)
  else toast.success('伙伴转介绍为只读台账')
}

function openCreateKeyword(k) {
  editingKw.value = k || null
  Object.assign(kwForm, k
    ? { keyword: k.keyword, channel: k.channel, position: k.position, monthlySearch: k.monthlySearch, cost: k.cost, clicks: k.clicks, formLeads: k.formLeads, url: k.url }
    : { keyword: '', channel: 'sem', position: 0, monthlySearch: 0, cost: 0, clicks: 0, formLeads: 0, url: '' })
  showKwModal.value = true
}
async function saveKeyword() {
  saving.value = true
  try {
    if (editingKw.value) await api.put(`/seo-keywords/${editingKw.value.id}`, { ...kwForm })
    else await api.post('/seo-keywords', { ...kwForm })
    toast.success('关键词已保存')
    showKwModal.value = false
    await load()
  } catch (e) { toast.error(e.response?.data?.message || '保存失败') } finally { saving.value = false }
}
async function deleteKeyword(k) {
  if (!confirm(`确认删除关键词「${k.keyword}」？`)) return
  try { await api.delete(`/seo-keywords/${k.id}`); toast.success('已删除'); await load() }
  catch (e) { toast.error('删除失败') }
}

function openCreatePage(p) {
  editingPage.value = p || null
  Object.assign(pageForm, p
    ? { name: p.name, url: p.url, formFields: p.formFields, visitCount: p.visitCount, submitCount: p.submitCount }
    : { name: '', url: '', formFields: '', visitCount: 0, submitCount: 0 })
  showPageModal.value = true
}
async function savePage() {
  saving.value = true
  try {
    if (editingPage.value) await api.put(`/landing-pages/${editingPage.value.id}`, { ...pageForm })
    else await api.post('/landing-pages', { ...pageForm })
    toast.success('落地页已保存')
    showPageModal.value = false
    await load()
  } catch (e) { toast.error(e.response?.data?.message || '保存失败') } finally { saving.value = false }
}
async function deletePage(p) {
  if (!confirm(`确认删除落地页「${p.name}」？`)) return
  try { await api.delete(`/landing-pages/${p.id}`); toast.success('已删除'); await load() }
  catch (e) { toast.error('删除失败') }
}

function openSubmit(p) {
  currentPage.value = p
  Object.assign(submitForm, { companyName: '', contactName: '', phone: '', email: '', utmSource: '' })
  showSubmitModal.value = true
}
async function saveSubmit() {
  saving.value = true
  try {
    const res = await api.post(`/landing-pages/${currentPage.value.id}/submit`, { ...submitForm })
    const r = res.data?.data || {}
    toast.success(r.converted ? '提交成功，已转为线索' : (r.message || '提交成功'))
    showSubmitModal.value = false
    await load()
  } catch (e) { toast.error(e.response?.data?.message || '提交失败') } finally { saving.value = false }
}
async function viewSubmissions(p) {
  currentPage.value = p
  showSubmissions.value = true
  try {
    const res = await api.get(`/landing-pages/${p.id}/submissions`)
    submissions.value = res.data?.data || []
  } catch (e) { toast.error('加载提交记录失败') }
}

function openCreatePost(p) {
  editingPost.value = p || null
  Object.assign(postForm, p
    ? { title: p.title, platform: p.platform, publishAt: p.publishAt, publishUrl: p.publishUrl, views: p.views, likes: p.likes, comments: p.comments, leadCount: p.leadCount }
    : { title: '', platform: 'wechat', publishAt: '', publishUrl: '', views: 0, likes: 0, comments: 0, leadCount: 0 })
  showPostModal.value = true
}
async function savePost() {
  saving.value = true
  try {
    if (editingPost.value) await api.put(`/social-posts/${editingPost.value.id}`, { ...postForm })
    else await api.post('/social-posts', { ...postForm })
    toast.success('发布记录已保存')
    showPostModal.value = false
    await load()
  } catch (e) { toast.error(e.response?.data?.message || '保存失败') } finally { saving.value = false }
}
async function deletePost(p) {
  if (!confirm(`确认删除发布「${p.title}」？`)) return
  try { await api.delete(`/social-posts/${p.id}`); toast.success('已删除'); await load() }
  catch (e) { toast.error('删除失败') }
}
</script>
