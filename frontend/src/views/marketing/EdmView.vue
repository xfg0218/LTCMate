<template>
  <div class="page-view">
    <AcquisitionOverview
      icon="✉"
      title="EDM 营销"
      desc="邮件模板 → 群发活动 → 送达/打开追踪 → 退订管理"
      :stats="edmStats"
    >
      <template #actions>
        <button class="btn btn-primary" v-perm="'lead:edit'" @click="openCreateCampaign">+ 新建群发</button>
      </template>
    </AcquisitionOverview>

    <div v-if="loading" style="text-align:center;padding:40px;color:var(--text-tertiary)">加载中...</div>

    <template v-else>
      <div class="aq-toolbar">
        <div class="aq-seg">
          <div class="aq-seg-item" :class="{ active: tab === 'campaigns' }" @click="tab = 'campaigns'">群发活动</div>
          <div class="aq-seg-item" :class="{ active: tab === 'templates' }" @click="tab = 'templates'">邮件模板</div>
          <div class="aq-seg-item" :class="{ active: tab === 'unsubscribes' }" @click="tab = 'unsubscribes'">退订台账</div>
        </div>
        <div class="aq-toolbar-spacer" />
        <button v-if="tab === 'templates'" class="btn btn-primary btn-sm" v-perm="'lead:edit'" @click="openCreateTemplate">+ 新建模板</button>
        <button v-if="tab === 'unsubscribes'" class="btn btn-outline btn-sm" v-perm="'lead:edit'" @click="showUnsubModal = true">+ 登记退订</button>
      </div>

      <!-- 群发活动 -->
      <template v-if="tab === 'campaigns'">
        <div class="aq-count">共 {{ campaigns.length }} 个活动</div>
        <EmptyState v-if="campaigns.length === 0" icon="✉" title="暂无群发活动"
          description="点击右上角「+ 新建群发」创建活动，可引用模板一键回填主题与内容" />
        <div v-else class="aq-grid">
          <div v-for="cp in campaigns" :key="cp.id" class="aq-card" :data-tone="cardTone(cp.status)">
            <div class="aq-card-head">
              <div class="aq-card-title">{{ cp.name }}</div>
              <div class="aq-card-badges">
                <span class="badge" :class="cp.status === 'sent' ? 'badge-success' : 'badge-default'">{{ cp.status === 'sent' ? '已发送' : '草稿' }}</span>
              </div>
            </div>
            <div v-if="cp.subject" class="aq-card-sub">{{ cp.subject }}</div>
            <div class="aq-card-meta">
              <div class="aq-meta"><div class="aq-meta-label">目标</div><div class="aq-meta-value">{{ cp.targetScope === 'customers' ? '客户联系人' : '全部线索' }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">送达</div><div class="aq-meta-value">{{ cp.deliveredCount }}/{{ cp.totalCount }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">退订</div><div class="aq-meta-value" :class="cp.unsubscribeCount > 0 ? 'negative' : ''">{{ cp.unsubscribeCount }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">发送时间</div><div class="aq-meta-value">{{ cp.sentAt || '—' }}</div></div>
            </div>
            <div class="aq-card-bar">
              <div class="aq-bar"><div class="aq-bar-fill" :style="{ width: openRate(cp) + '%' }"></div></div>
              <span class="aq-bar-num">打开 {{ cp.openCount }}（{{ openRate(cp) }}%）</span>
            </div>
            <div class="aq-card-foot">
              <div class="aq-card-info"></div>
              <div class="aq-card-actions">
                <button v-if="cp.status === 'draft'" class="btn-ghost btn-sm btn-action" v-perm="'lead:edit'" @click="sendCampaign(cp)">发送</button>
                <button v-else class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="simulateOpens(cp)">模拟打开</button>
                <button class="btn-ghost btn-sm" @click="viewDeliveries(cp)">明细</button>
                <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="deleteCampaign(cp)">✕</button>
              </div>
            </div>
          </div>
        </div>
      </template>

      <!-- 模板 -->
      <template v-else-if="tab === 'templates'">
        <div class="aq-count">共 {{ templates.length }} 个模板</div>
        <EmptyState v-if="templates.length === 0" icon="▤" title="暂无模板"
          description="创建邮件模板后，新建群发时可引用并自动回填" />
        <div v-else class="aq-grid">
          <div v-for="t in templates" :key="t.id" class="aq-card" data-tone="neutral">
            <div class="aq-card-head">
              <div class="aq-card-title">{{ t.name }}</div>
              <div class="aq-card-badges">
                <span class="badge badge-neutral">{{ t.category || '未分类' }}</span>
              </div>
            </div>
            <div v-if="t.content" class="aq-card-sub">{{ t.content }}</div>
            <div class="aq-card-meta">
              <div class="aq-meta"><div class="aq-meta-label">主题</div><div class="aq-meta-value">{{ t.subject || '—' }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">创建人</div><div class="aq-meta-value">{{ t.createdBy || '—' }}</div></div>
            </div>
            <div class="aq-card-foot">
              <div class="aq-card-info"></div>
              <div class="aq-card-actions">
                <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="openCreateTemplate(t)">编辑</button>
                <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="deleteTemplate(t)">✕</button>
              </div>
            </div>
          </div>
        </div>
      </template>

      <!-- 退订台账 -->
      <template v-else>
        <div class="aq-count">共 {{ unsubscribes.length }} 条退订</div>
        <EmptyState v-if="unsubscribes.length === 0" icon="✉" title="暂无退订记录"
          description="用户退订后自动记录在此，群发时自动排除" />
        <div v-else class="aq-grid">
          <div v-for="u in unsubscribes" :key="u.id" class="aq-card" data-tone="danger">
            <div class="aq-card-head">
              <div class="aq-card-title">{{ u.email }}</div>
              <div class="aq-card-badges">
                <span class="badge badge-neutral">{{ u.channel }}</span>
              </div>
            </div>
            <div class="aq-card-meta">
              <div class="aq-meta"><div class="aq-meta-label">姓名</div><div class="aq-meta-value">{{ u.name || '—' }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">时间</div><div class="aq-meta-value">{{ u.createdAt }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">原因</div><div class="aq-meta-value">{{ u.reason || '—' }}</div></div>
            </div>
            <div class="aq-card-foot">
              <div class="aq-card-info"></div>
              <div class="aq-card-actions">
                <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="deleteUnsubscribe(u)">恢复订阅</button>
              </div>
            </div>
          </div>
        </div>
      </template>
    </template>

    <!-- 群发弹窗 -->
    <Teleport to="body">
      <div v-if="showCampaignModal" class="modal-overlay" @click.self="showCampaignModal = false">
        <div class="modal" style="width:600px;">
          <div class="modal-header"><h3>新建群发活动</h3><button class="btn-ghost btn-icon" @click="showCampaignModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-group"><label class="form-label">活动名称 *</label><input class="form-input" v-model="campaignForm.name" /></div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">引用模板</label>
                <select class="form-input" v-model="campaignForm.templateId" @change="applyTemplate">
                  <option value="">不使用模板</option>
                  <option v-for="t in templates" :key="t.id" :value="t.id">{{ t.name }}</option>
                </select>
              </div>
              <div class="form-group">
                <label class="form-label">发送目标</label>
                <select class="form-input" v-model="campaignForm.targetScope"><option value="all">全部线索（有邮箱）</option><option value="customers">客户联系人</option></select>
              </div>
            </div>
            <div class="form-group"><label class="form-label">邮件主题</label><input class="form-input" v-model="campaignForm.subject" /></div>
            <div class="form-group"><label class="form-label">邮件内容</label><textarea class="form-input" rows="6" v-model="campaignForm.content"></textarea></div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showCampaignModal = false">取消</button>
            <button class="btn btn-primary" @click="saveCampaign" :disabled="!campaignForm.name || saving">{{ saving ? '...' : '保存草稿' }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 模板弹窗 -->
    <Teleport to="body">
      <div v-if="showTemplateModal" class="modal-overlay" @click.self="showTemplateModal = false">
        <div class="modal" style="width:600px;">
          <div class="modal-header"><h3>{{ editingTemplate ? '编辑模板' : '新建模板' }}</h3><button class="btn-ghost btn-icon" @click="showTemplateModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-row">
              <div class="form-group"><label class="form-label">模板名称 *</label><input class="form-input" v-model="templateForm.name" /></div>
              <div class="form-group">
                <label class="form-label">分类</label>
                <select class="form-input" v-model="templateForm.category"><option value="培育">培育</option><option value="活动邀约">活动邀约</option><option value="资讯">资讯</option><option value="促销">促销</option></select>
              </div>
            </div>
            <div class="form-group"><label class="form-label">邮件主题</label><input class="form-input" v-model="templateForm.subject" /></div>
            <div class="form-group"><label class="form-label">邮件内容</label><textarea class="form-input" rows="6" v-model="templateForm.content"></textarea></div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showTemplateModal = false">取消</button>
            <button class="btn btn-primary" @click="saveTemplate" :disabled="!templateForm.name || saving">{{ saving ? '...' : '保存' }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 退订登记弹窗 -->
    <Teleport to="body">
      <div v-if="showUnsubModal" class="modal-overlay" @click.self="showUnsubModal = false">
        <div class="modal" style="width:440px;">
          <div class="modal-header"><h3>登记退订</h3><button class="btn-ghost btn-icon" @click="showUnsubModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-group"><label class="form-label">邮箱 *</label><input class="form-input" v-model="unsubForm.email" /></div>
            <div class="form-group"><label class="form-label">姓名</label><input class="form-input" v-model="unsubForm.name" /></div>
            <div class="form-group"><label class="form-label">原因</label><input class="form-input" v-model="unsubForm.reason" /></div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showUnsubModal = false">取消</button>
            <button class="btn btn-primary" @click="saveUnsubscribe" :disabled="!unsubForm.email || saving">{{ saving ? '...' : '保存' }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 送达明细弹窗 -->
    <Teleport to="body">
      <div v-if="showDeliveries" class="modal-overlay" @click.self="showDeliveries = false">
        <div class="modal" style="width:680px;">
          <div class="modal-header"><h3>{{ deliveryCampaign?.name }} — 送达明细</h3><button class="btn-ghost btn-icon" @click="showDeliveries = false">✕</button></div>
          <div class="modal-body" style="max-height:60vh;overflow:auto;">
            <table class="table">
              <thead><tr><th>收件人</th><th>状态</th><th>发送时间</th><th>错误</th></tr></thead>
              <tbody>
                <tr v-if="deliveries.length === 0"><td colspan="4" style="text-align:center;padding:24px;color:var(--text-tertiary)">无送达记录</td></tr>
                <tr v-for="d in deliveries" :key="d.id">
                  <td>{{ d.toAddr }}</td>
                  <td><span class="badge" :class="d.status === 'delivered' || d.status === 'sent' ? 'badge-success' : 'badge-danger'">{{ d.status }}</span></td>
                  <td>{{ d.sentAt || d.createdAt }}</td>
                  <td>{{ d.error || '—' }}</td>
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
const tab = ref('campaigns')
const loading = ref(true)
const saving = ref(false)
const campaigns = ref([])

// EDM 总览 KPI:从群发活动数据计算
const edmStats = computed(() => {
  const cps = campaigns.value
  const delivered = cps.reduce((s, c) => s + (Number(c.deliveredCount) || 0), 0)
  const opened = cps.reduce((s, c) => s + (Number(c.openCount) || 0), 0)
  const total = cps.reduce((s, c) => s + (Number(c.totalCount) || 0), 0)
  const unsub = cps.reduce((s, c) => s + (Number(c.unsubscribeCount) || 0), 0)
  const openRate = delivered ? Math.round(opened / delivered * 100) : 0
  return [
    { label: '群发活动', value: cps.length, hint: `草稿 ${cps.filter(c => c.status === 'draft').length} 个`, tone: 'primary' },
    { label: '累计送达', value: delivered, hint: `目标 ${total} 人` },
    { label: '平均打开率', value: openRate, unit: '%', hint: openRate >= 15 ? '高于 15% 行业均值' : '低于 15% 行业均值', hintTone: openRate >= 15 ? 'up' : 'down', tone: 'accent' },
    { label: '退订数', value: unsub, hint: unsub > 0 ? '建议核查频次与内容' : '订阅健康', tone: unsub > 0 ? 'danger' : '' },
  ]
})
const templates = ref([])
const unsubscribes = ref([])
const deliveries = ref([])
const deliveryCampaign = ref(null)
const showDeliveries = ref(false)

const openRate = (cp) => (cp.deliveredCount > 0 ? Math.round(cp.openCount / cp.deliveredCount * 100) : 0)
const cardTone = (s) => ({ sent: 'success', draft: 'neutral' }[s] || '')

const showCampaignModal = ref(false)
const campaignForm = reactive({ name: '', templateId: '', targetScope: 'all', subject: '', content: '' })
const showTemplateModal = ref(false)
const editingTemplate = ref(null)
const templateForm = reactive({ name: '', category: '培育', subject: '', content: '' })
const showUnsubModal = ref(false)
const unsubForm = reactive({ email: '', name: '', reason: '' })

async function load() {
  loading.value = true
  try {
    const [cp, tp, un] = await Promise.all([
      api.get('/edm-campaigns'), api.get('/email-templates'), api.get('/unsubscribes'),
    ])
    campaigns.value = cp.data?.data || []
    templates.value = tp.data?.data || []
    unsubscribes.value = un.data?.data || []
  } catch (e) { toast.error('加载失败') } finally { loading.value = false }
}
onMounted(load)

function openCreateCampaign() {
  Object.assign(campaignForm, { name: '', templateId: '', targetScope: 'all', subject: '', content: '' })
  showCampaignModal.value = true
}
function applyTemplate() {
  const t = templates.value.find(x => x.id === campaignForm.templateId)
  if (t) { campaignForm.subject = t.subject; campaignForm.content = t.content }
}
async function saveCampaign() {
  saving.value = true
  try {
    await api.post('/edm-campaigns', { ...campaignForm })
    toast.success('草稿已保存')
    showCampaignModal.value = false
    await load()
  } catch (e) { toast.error(e.response?.data?.message || '保存失败') } finally { saving.value = false }
}
async function sendCampaign(cp) {
  if (!confirm(`确认群发「${cp.name}」？将向目标邮箱发送（log 模拟网关）。`)) return
  try {
    const res = await api.post(`/edm-campaigns/${cp.id}/send`)
    const r = res.data?.data || {}
    toast.success(`发送完成：目标 ${r.total}，送达 ${r.delivered}${r.failed ? `，失败 ${r.failed}` : ''}`)
    await load()
  } catch (e) { toast.error(e.response?.data?.message || '发送失败') }
}
async function simulateOpens(cp) {
  try {
    const res = await api.post(`/edm-campaigns/${cp.id}/simulate-opens`, { count: 3 })
    const r = res.data?.data || {}
    toast.success(`已模拟打开 ${r.opened} 封，累计 ${r.totalOpens}`)
    await load()
  } catch (e) { toast.error(e.response?.data?.message || '操作失败') }
}
async function viewDeliveries(cp) {
  deliveryCampaign.value = cp
  showDeliveries.value = true
  try {
    const res = await api.get(`/edm-campaigns/${cp.id}/deliveries`)
    deliveries.value = res.data?.data || []
  } catch (e) { toast.error('加载明细失败') }
}
async function deleteCampaign(cp) {
  if (!confirm(`确认删除活动「${cp.name}」？`)) return
  try { await api.delete(`/edm-campaigns/${cp.id}`); toast.success('已删除'); await load() }
  catch (e) { toast.error('删除失败') }
}

function openCreateTemplate(t) {
  editingTemplate.value = t || null
  Object.assign(templateForm, t ? { name: t.name, category: t.category || '培育', subject: t.subject, content: t.content } : { name: '', category: '培育', subject: '', content: '' })
  showTemplateModal.value = true
}
async function saveTemplate() {
  saving.value = true
  try {
    if (editingTemplate.value) await api.put(`/email-templates/${editingTemplate.value.id}`, { ...templateForm })
    else await api.post('/email-templates', { ...templateForm })
    toast.success('模板已保存')
    showTemplateModal.value = false
    await load()
  } catch (e) { toast.error(e.response?.data?.message || '保存失败') } finally { saving.value = false }
}
async function deleteTemplate(t) {
  if (!confirm(`确认删除模板「${t.name}」？`)) return
  try { await api.delete(`/email-templates/${t.id}`); toast.success('已删除'); await load() }
  catch (e) { toast.error('删除失败') }
}

async function saveUnsubscribe() {
  saving.value = true
  try {
    await api.post('/unsubscribes', { ...unsubForm })
    toast.success('已登记退订')
    showUnsubModal.value = false
    Object.assign(unsubForm, { email: '', name: '', reason: '' })
    await load()
  } catch (e) { toast.error(e.response?.data?.message || '保存失败') } finally { saving.value = false }
}
async function deleteUnsubscribe(u) {
  try { await api.delete(`/unsubscribes/${u.id}`); toast.success('已恢复订阅'); await load() }
  catch (e) { toast.error('操作失败') }
}
</script>
