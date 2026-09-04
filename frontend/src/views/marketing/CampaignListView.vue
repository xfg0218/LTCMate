<template>
  <div class="page-view">
    <AcquisitionOverview
      icon="⛺"
      title="营销活动"
      desc="11 类获客渠道活动台账:筹备 → 进行中 → 报名签到 → 导入线索 → ROI 复盘"
      :stats="campaignStats"
    >
      <template #actions>
        <button class="btn btn-outline" @click="openLedger">渠道台账</button>
        <button class="btn btn-primary" v-perm="'lead:edit'" @click="openEdit(null)">+ 新建活动</button>
      </template>
      <template #extra>
        <div class="cp-types">
          <span class="cp-types-label">类型分布</span>
          <span v-for="t in typeDist" :key="t.type" class="cp-type-chip">
            {{ t.label }}<b>{{ t.count }}</b>
          </span>
        </div>
      </template>
    </AcquisitionOverview>

    <div v-if="loading" style="text-align:center;padding:40px;color:var(--text-tertiary)">加载中...</div>

    <div v-else class="table-wrap">
      <table class="table">
        <thead>
          <tr>
            <th>活动名称</th>
            <th>类型</th>
            <th>起止日期</th>
            <th>预算 / 成本</th>
            <th>状态</th>
            <th>报名 / 签到</th>
            <th>已导入线索</th>
            <th></th>
          </tr>
        </thead>
        <tbody>
          <tr v-if="campaigns.length === 0">
            <td colspan="8" style="text-align:center;padding:32px;color:var(--text-tertiary)">暂无营销活动</td>
          </tr>
          <tr v-for="cp in campaigns" :key="cp.id">
            <td>
              <a class="table-link" @click="openDetail(cp)">{{ cp.name }}</a>
            </td>
            <td><span class="badge badge-default">{{ typeLabel(cp.type) }}</span></td>
            <td style="font-size:13px;">{{ cp.startDate || '—' }} ~ {{ cp.endDate || '—' }}</td>
            <td style="font-size:13px;">¥{{ fmt(cp.budget) }} / ¥{{ fmt(cp.cost) }}</td>
            <td><span class="badge" :class="statusBadge(cp.status)">{{ statusLabel(cp.status) }}</span></td>
            <td>{{ regStats(cp.id).total }} / {{ regStats(cp.id).attended }}</td>
            <td>{{ regStats(cp.id).imported }}</td>
            <td style="white-space:nowrap;">
              <button class="btn-ghost btn-sm btn-action" @click="openDetail(cp)">详情</button>
              <button class="btn-ghost btn-sm btn-action" @click="openROI(cp)">ROI</button>
              <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="openEdit(cp)">编辑</button>
              <button class="btn-ghost btn-sm btn-action" v-perm="'lead:edit'" @click="handleImport(cp)">导入线索</button>
              <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="handleDelete(cp)">✕</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <!-- 活动详情（报名/签到/导入） -->
    <Teleport to="body">
      <div v-if="detail" class="modal-overlay" @click.self="detail = null">
        <div class="modal" style="width:760px;">
          <div class="modal-header">
            <h3>{{ detail.name }} — 报名与签到</h3>
            <button class="btn-ghost btn-icon" @click="detail = null">✕</button>
          </div>
          <div class="modal-body">
            <div style="display:flex;gap:8px;margin-bottom:12px;flex-wrap:wrap;">
              <span class="badge badge-info">{{ typeLabel(detail.type) }}</span>
              <span class="badge" :class="statusBadge(detail.status)">{{ statusLabel(detail.status) }}</span>
              <span style="font-size:13px;color:var(--text-secondary);align-self:center;">
                预算 ¥{{ fmt(detail.budget) }} · 实际成本 ¥{{ fmt(detail.cost) }}（计入渠道 CAC）
              </span>
            </div>
            <div class="form-row" v-perm="'lead:edit'">
              <div class="form-group"><input class="form-input" v-model="regForm.company" placeholder="公司名称" /></div>
              <div class="form-group"><input class="form-input" v-model="regForm.contactName" placeholder="联系人 *" /></div>
              <div class="form-group"><input class="form-input" v-model="regForm.phone" placeholder="电话 *" /></div>
              <button class="btn btn-outline" @click="handleAddReg" :disabled="!regForm.contactName || !regForm.phone">+ 报名</button>
            </div>
            <div class="table-wrap">
              <table class="table">
                <thead>
                  <tr><th>公司</th><th>联系人</th><th>电话</th><th>签到</th><th>线索</th><th></th></tr>
                </thead>
                <tbody>
                  <tr v-if="regs.length === 0">
                    <td colspan="6" style="text-align:center;padding:20px;color:var(--text-tertiary)">暂无报名</td>
                  </tr>
                  <tr v-for="r in regs" :key="r.id">
                    <td>{{ r.company || '—' }}</td>
                    <td>{{ r.contactName }}</td>
                    <td>{{ r.phone }}</td>
                    <td>
                      <span v-if="r.attended" class="badge badge-success">✓ {{ r.checkedInAt }}</span>
                      <button v-else class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="handleCheckin(r)">签到</button>
                    </td>
                    <td>
                      <router-link v-if="r.importedLeadId" :to="`/leads/${r.importedLeadId}`" class="table-link">已导入</router-link>
                      <span v-else style="color:var(--text-tertiary)">—</span>
                    </td>
                    <td><button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="handleDeleteReg(r)">✕</button></td>
                  </tr>
                </tbody>
              </table>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="detail = null">关闭</button>
            <button class="btn btn-primary" v-perm="'lead:edit'" @click="handleImport(detail)">一键导入线索</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 活动 ROI -->
    <Teleport to="body">
      <div v-if="showROI" class="modal-overlay" @click.self="showROI = false">
        <div class="modal" style="width:560px;">
          <div class="modal-header">
            <h3>{{ roiCampaign?.name }} — 活动 ROI</h3>
            <button class="btn-ghost btn-icon" @click="showROI = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="roi-grid">
              <div class="roi-item"><div class="roi-label">报名 / 签到</div><div class="roi-value">{{ roi.registrations || 0 }} / {{ roi.checkins || 0 }}</div></div>
              <div class="roi-item"><div class="roi-label">导入线索（目标）</div><div class="roi-value">{{ roi.importedLeads || 0 }}（{{ roi.targetLeads || 0 }}）</div></div>
              <div class="roi-item"><div class="roi-label">转化客户</div><div class="roi-value">{{ roi.convertedLeads || 0 }}</div></div>
              <div class="roi-item"><div class="roi-label">赢单金额</div><div class="roi-value">¥{{ fmt(roi.wonAmount) }}</div></div>
              <div class="roi-item"><div class="roi-label">预算 / 实际成本</div><div class="roi-value">¥{{ fmt(roi.budget) }} / ¥{{ fmt(roi.cost) }}</div></div>
              <div class="roi-item"><div class="roi-label">单线索成本 CAC</div><div class="roi-value">¥{{ Number(roi.cac || 0).toFixed(0) }}</div></div>
              <div class="roi-item roi-highlight"><div class="roi-label">ROI</div>
                <div class="roi-value" :style="{ color: Number(roi.roiPct || 0) >= 0 ? '#10b981' : '#ef4444' }">{{ roi.roiPct || '0.0' }}%</div>
              </div>
            </div>
            <p style="font-size:12px;color:var(--text-tertiary);margin-top:10px;">ROI =（转化客户赢单金额 − 实际成本）/ 实际成本；CAC = 实际成本 / 导入线索数。</p>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showROI = false">关闭</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 新建/编辑活动 -->
    <Teleport to="body">
      <div v-if="showEdit" class="modal-overlay" @click.self="showEdit = false">
        <div class="modal" style="width:560px;">
          <div class="modal-header">
            <h3>{{ form.id ? '编辑活动' : '新建活动' }}</h3>
            <button class="btn-ghost btn-icon" @click="showEdit = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">活动名称 *</label>
                <input class="form-input" v-model="form.name" placeholder="如：2026 智能制造 Webinar" />
              </div>
              <div class="form-group">
                <label class="form-label">类型</label>
                <select class="form-input" v-model="form.type">
                  <option value="webinar">线上研讨会/直播</option>
                  <option value="exhibition">线下展会/峰会</option>
                  <option value="salon">沙龙/路演</option>
                  <option value="content">内容营销</option>
                  <option value="ad">线上广告投放</option>
                  <option value="outbound">电话外呼</option>
                  <option value="seo_sem">SEO/SEM 自然流量</option>
                  <option value="social">社交媒体</option>
                  <option value="edm">邮件营销 EDM</option>
                </select>
              </div>
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">开始日期</label>
                <input class="form-input" type="date" v-model="form.startDate" />
              </div>
              <div class="form-group">
                <label class="form-label">结束日期</label>
                <input class="form-input" type="date" v-model="form.endDate" />
              </div>
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">预算（元）</label>
                <input class="form-input" type="number" v-model.number="form.budget" />
              </div>
              <div class="form-group">
                <label class="form-label">实际成本（元）</label>
                <input class="form-input" type="number" v-model.number="form.cost" />
              </div>
            </div>
            <div class="form-group">
              <label class="form-label">状态</label>
              <select class="form-input" v-model="form.status">
                <option value="planning">筹备中</option>
                <option value="ongoing">进行中</option>
                <option value="finished">已结束</option>
                <option value="cancelled">已取消</option>
              </select>
            </div>
            <div class="form-group">
              <label class="form-label">描述</label>
              <textarea class="form-input" rows="2" v-model="form.description"></textarea>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showEdit = false">取消</button>
            <button class="btn btn-primary" @click="handleSave" :disabled="!form.name || saving">{{ saving ? '...' : '保存' }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 渠道台账 (#21) -->
    <Teleport to="body">
      <div v-if="showLedger" class="modal-overlay" @click.self="showLedger = false">
        <div class="modal" style="width:860px;max-height:88vh;display:flex;flex-direction:column;">
          <div class="modal-header">
            <h3>获客渠道台账（活动 / 成本 / 线索 / 转化 / CAC）</h3>
            <button class="btn-ghost btn-icon" @click="showLedger = false">✕</button>
          </div>
          <div class="modal-body" style="overflow-y:auto;">
            <div v-if="ledgerLoading" style="text-align:center;padding:24px;color:var(--text-tertiary)">加载中...</div>
            <table v-else class="table" style="font-size:13px;">
              <thead>
                <tr>
                  <th>渠道</th><th>事项</th><th>活动数</th><th>预算</th><th>成本</th>
                  <th>线索</th><th>转化</th><th>转化率</th><th>CAC</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="row in ledgerRows" :key="row.key">
                  <td>{{ row.name }}</td>
                  <td style="color:var(--text-tertiary)">{{ row.item }}</td>
                  <td>{{ row.campaignCount }}</td>
                  <td>¥{{ fmt(row.budget) }}</td>
                  <td>¥{{ fmt(row.cost) }}</td>
                  <td>{{ row.leadCount }}</td>
                  <td>{{ row.converted }}</td>
                  <td>{{ row.conversionRate }}%</td>
                  <td>{{ row.converted > 0 ? '¥' + fmt(row.cac) : '—' }}</td>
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
import { ref, reactive, computed, onMounted } from 'vue'
import { api } from '@/stores/app'
import { useToast } from '@/composables/useToast'
import AcquisitionOverview from '@/components/common/AcquisitionOverview.vue'

const toast = useToast()
const loading = ref(true)
const campaigns = ref([])
const regsMap = ref({})
const detail = ref(null)
const regs = ref([])
const showEdit = ref(false)
const saving = ref(false)
const form = reactive({})
const regForm = reactive({ company: '', contactName: '', phone: '' })
const showROI = ref(false)
const roi = ref({})
const roiCampaign = ref(null)
const showLedger = ref(false)
const ledgerLoading = ref(false)
const ledgerRows = ref([])

async function openLedger() {
  showLedger.value = true
  ledgerLoading.value = true
  try {
    const res = await api.get('/campaigns/channel-ledger')
    ledgerRows.value = res.data?.data?.channels || []
  } catch (e) {
    toast.error('加载渠道台账失败')
  } finally {
    ledgerLoading.value = false
  }
}

const typeLabel = (t) => ({ webinar: '线上研讨会/直播', exhibition: '线下展会/峰会', salon: '沙龙/路演', content: '内容营销', ad: '线上广告', outbound: '电话外呼', seo_sem: 'SEO/SEM', social: '社交媒体', edm: 'EDM 邮件', partner: '伙伴推荐', referral: '转介绍', directory: '名录资源' }[t] || t)
const statusLabel = (s) => ({ planning: '筹备中', ongoing: '进行中', finished: '已结束', cancelled: '已取消' }[s] || s)
const statusBadge = (s) => ({ planning: 'badge-default', ongoing: 'badge-info', finished: 'badge-success', cancelled: 'badge-danger' }[s] || 'badge-default')
const fmt = (v) => Number(v || 0).toLocaleString()

const regStats = (id) => {
  const list = regsMap.value[id] || []
  return {
    total: list.length,
    attended: list.filter((r) => r.attended).length,
    imported: list.filter((r) => r.importedLeadId).length
  }
}

// 汇总所有活动的报名/签到/导入
const globalReg = computed(() => {
  let total = 0, attended = 0, imported = 0
  for (const id of Object.keys(regsMap.value)) {
    const s = regStats(id); total += s.total; attended += s.attended; imported += s.imported
  }
  return { total, attended, imported }
})

const campaignStats = computed(() => {
  const cs = campaigns.value
  const budget = cs.reduce((s, c) => s + (Number(c.budget) || 0), 0)
  const cost = cs.reduce((s, c) => s + (Number(c.cost) || 0), 0)
  const rate = globalReg.value.total ? Math.round(globalReg.value.imported / globalReg.value.total * 100) : 0
  return [
    { label: '活动总量', value: cs.length, hint: `进行中 ${cs.filter(c => c.status === 'ongoing').length} · 筹备 ${cs.filter(c => c.status === 'planning').length}`, tone: 'primary' },
    { label: '预算 / 实际', value: `¥${fmt(budget)}`, hint: `已投入 ¥${fmt(cost)}（${budget ? Math.round(cost / budget * 100) : 0}%）`, tone: cost > budget ? 'danger' : '' },
    { label: '报名 → 签到', value: `${globalReg.value.total} → ${globalReg.value.attended}`, hint: `到场率 ${globalReg.value.total ? Math.round(globalReg.value.attended / globalReg.value.total * 100) : 0}%` },
    { label: '导入线索', value: globalReg.value.imported, hint: `报名转化率 ${rate}%`, hintTone: rate >= 30 ? 'up' : '', tone: 'accent' },
  ]
})

const typeDist = computed(() => {
  const m = {}
  for (const c of campaigns.value) m[c.type] = (m[c.type] || 0) + 1
  return Object.entries(m).filter(([, n]) => n > 0)
    .sort((a, b) => b[1] - a[1])
    .map(([type, count]) => ({ type, count, label: typeLabel(type) }))
})

async function load() {
  loading.value = true
  try {
    const res = await api.get('/campaigns')
    campaigns.value = res.data?.data || []
    const entries = await Promise.all(campaigns.value.map(async (cp) => {
      const r = await api.get(`/campaigns/${cp.id}/registrations`)
      return [cp.id, r.data?.data || []]
    }))
    regsMap.value = Object.fromEntries(entries)
  } finally {
    loading.value = false
  }
}

async function openDetail(cp) {
  detail.value = cp
  const r = await api.get(`/campaigns/${cp.id}/registrations`)
  regs.value = r.data?.data || []
}

function openEdit(cp) {
  Object.keys(form).forEach((k) => delete form[k])
  Object.assign(form, cp
    ? { ...cp }
    : { name: '', type: 'webinar', startDate: '', endDate: '', budget: 0, cost: 0, status: 'planning', description: '' })
  showEdit.value = true
}

async function handleSave() {
  saving.value = true
  try {
    if (form.id) {
      await api.put(`/campaigns/${form.id}`, form)
    } else {
      await api.post('/campaigns', form)
    }
    toast.success('保存成功')
    showEdit.value = false
    await load()
  } catch (e) {
    toast.error(e.response?.data?.message || '保存失败')
  } finally {
    saving.value = false
  }
}

async function handleDelete(cp) {
  if (!confirm(`确认删除活动「${cp.name}」？`)) return
  await api.delete(`/campaigns/${cp.id}`)
  toast.success('已删除')
  await load()
}

async function handleAddReg() {
  try {
    await api.post(`/campaigns/${detail.value.id}/registrations`, { ...regForm })
    regForm.company = ''
    regForm.contactName = ''
    regForm.phone = ''
    await openDetail(detail.value)
    await load()
  } catch (e) {
    toast.error(e.response?.data?.message || '报名失败')
  }
}

async function handleCheckin(r) {
  await api.post(`/campaigns/${detail.value.id}/registrations/${r.id}/checkin`)
  toast.success('已签到')
  await openDetail(detail.value)
  await load()
}

async function handleDeleteReg(r) {
  await api.delete(`/campaigns/${detail.value.id}/registrations/${r.id}`)
  await openDetail(detail.value)
  await load()
}

async function handleImport(cp) {
  try {
    const res = await api.post(`/campaigns/${cp.id}/import-leads`)
    const d = res.data?.data || {}
    toast.success(`导入完成：新增 ${d.imported || 0} 条，跳过 ${d.skipped || 0} 条`)
    if (detail.value) await openDetail(detail.value)
    await load()
  } catch (e) {
    toast.error(e.response?.data?.message || '导入失败')
  }
}

async function openROI(cp) {
  try {
    const res = await api.get(`/campaigns/${cp.id}/roi`)
    roi.value = res.data?.data || {}
    roiCampaign.value = cp
    showROI.value = true
  } catch (e) {
    toast.error(e.response?.data?.message || 'ROI 加载失败')
  }
}

onMounted(load)
</script>

<style scoped>
.cp-types { grid-column: 1 / -1; display: flex; align-items: center; flex-wrap: wrap; gap: 8px; padding-top: 4px; }
.cp-types-label { font-size: 12px; color: var(--text-tertiary); margin-right: 2px; }
.cp-type-chip { font-size: 12px; color: var(--text-secondary); background: var(--surface-2, #f6f5f2); border: 1px solid var(--border); border-radius: 999px; padding: 3px 10px; }
.cp-type-chip b { color: var(--primary); margin-left: 4px; font-variant-numeric: tabular-nums; }
.roi-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 10px; }
.roi-item { background: var(--bg-secondary); border-radius: 8px; padding: 10px 12px; }
.roi-item.roi-highlight { background: var(--bg-primary); border: 1px solid var(--border-color); }
.roi-label { font-size: 12px; color: var(--text-tertiary); margin-bottom: 4px; }
.roi-value { font-size: 16px; font-weight: 700; }
</style>
