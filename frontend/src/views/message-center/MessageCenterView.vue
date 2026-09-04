<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">消息中心</h1>
        <p class="page-subtitle">短信 / 邮件 / 微信网关配置 · 触达送达追踪 · A/B 文案实验</p>
      </div>
      <div class="page-actions">
        <button class="btn btn-primary" v-perm="'lead:edit'" @click="openManual">+ 手动发送</button>
      </div>
    </div>

    <div class="contract-summary">
      <div class="stat-card"><div class="stat-label">发送总数</div><div class="stat-value">{{ stats.total || 0 }}</div></div>
      <div class="stat-card info"><div class="stat-label">已送达</div><div class="stat-value">{{ stats.delivered || 0 }}</div></div>
      <div class="stat-card danger"><div class="stat-label">发送失败</div><div class="stat-value">{{ stats.failed || 0 }}</div></div>
      <div class="stat-card accent"><div class="stat-label">送达率</div><div class="stat-value">{{ deliveredPct }}%</div></div>
      <div class="stat-card warning"><div class="stat-label">A/B 实验</div><div class="stat-value">{{ abTests.filter(t => t.status === 'running').length }}</div></div>
    </div>

    <div class="tab-bar">
      <button class="tab-item" :class="{ active: tab === 'channels' }" @click="tab = 'channels'">渠道配置</button>
      <button class="tab-item" :class="{ active: tab === 'deliveries' }" @click="tab = 'deliveries'">送达记录</button>
      <button class="tab-item" :class="{ active: tab === 'abtests' }" @click="tab = 'abtests'">A/B 测试</button>
    </div>

    <!-- 渠道配置 -->
    <template v-if="tab === 'channels'">
      <div class="channel-grid">
        <div v-for="ch in channels" :key="ch.channel" class="card channel-card">
          <div class="card-header">
            <h3>{{ channelLabel(ch.channel) }} <span class="badge" :class="ch.enabled ? 'badge-success' : 'badge-default'">{{ ch.enabled ? '已启用' : '已停用' }}</span></h3>
          </div>
          <div class="card-body" style="display:flex;flex-direction:column;gap:10px;">
            <div class="form-group"><label class="form-label">网关服务商</label>
              <input class="form-input" v-model="ch.provider" placeholder="log（模拟）/ aliyun_sms / smtp / wecom" />
            </div>
            <div class="form-group"><label class="form-label">备注</label>
              <input class="form-input" v-model="ch.remark" placeholder="渠道说明" />
            </div>
            <label style="display:flex;align-items:center;gap:6px;font-size:13px;">
              <input type="checkbox" v-model="ch.enabled" /> 启用该渠道
            </label>
            <div style="display:flex;gap:8px;margin-top:4px;">
              <button class="btn btn-primary btn-sm" v-perm="'lead:edit'" @click="saveChannel(ch)">保存</button>
              <button class="btn btn-outline btn-sm" v-perm="'lead:edit'" @click="testChannel(ch)">测试发送</button>
            </div>
          </div>
        </div>
      </div>
      <p style="font-size:12px;color:var(--text-tertiary);margin-top:8px;">默认 log 为模拟网关：只记录送达、不真实外发；接入真实服务商请配置对应 provider 并补充网关实现。</p>
    </template>

    <!-- 送达记录 -->
    <template v-if="tab === 'deliveries'">
      <div class="customer-filters">
        <div class="filter-chip" :class="{ active: chFilter === '' }" @click="chFilter = ''">全部渠道</div>
        <div class="filter-chip" :class="{ active: chFilter === 'sms' }" @click="chFilter = 'sms'">短信</div>
        <div class="filter-chip" :class="{ active: chFilter === 'email' }" @click="chFilter = 'email'">邮件</div>
        <div class="filter-chip" :class="{ active: chFilter === 'wechat' }" @click="chFilter = 'wechat'">微信</div>
        <span style="width:12px"></span>
        <div class="filter-chip" :class="{ active: stFilter === '' }" @click="stFilter = ''">全部状态</div>
        <div class="filter-chip" :class="{ active: stFilter === 'delivered' }" @click="stFilter = 'delivered'">已送达</div>
        <div class="filter-chip" :class="{ active: stFilter === 'sent' }" @click="stFilter = 'sent'">已发送</div>
        <div class="filter-chip" :class="{ active: stFilter === 'failed' }" @click="stFilter = 'failed'">失败</div>
      </div>
      <div class="table-wrap">
        <table class="table">
          <thead>
            <tr><th>渠道</th><th>收件方</th><th>主题</th><th>状态</th><th>A/B</th><th>来源</th><th>时间</th></tr>
          </thead>
          <tbody>
            <tr v-for="d in filteredDeliveries" :key="d.id">
              <td>{{ channelLabel(d.channel) }}</td>
              <td style="font-family:var(--font-mono);font-size:12px;">{{ d.toAddr }}</td>
              <td>{{ d.subject || '-' }}</td>
              <td><span class="badge" :class="statusBadge(d.status)">{{ statusLabel(d.status) }}</span>
                <div v-if="d.error" style="font-size:11px;color:var(--text-tertiary);max-width:220px;">{{ d.error }}</div>
              </td>
              <td>{{ d.abVariant ? d.abVariant.toUpperCase() : '-' }}</td>
              <td style="font-size:12px;color:var(--text-secondary);">{{ sourceLabel(d.resourceType) }}</td>
              <td style="font-size:12px;color:var(--text-secondary);">{{ (d.sentAt || d.createdAt || '').replace('T', ' ').slice(0, 16) }}</td>
            </tr>
            <tr v-if="!filteredDeliveries.length"><td colspan="7" style="text-align:center;color:var(--text-tertiary)">暂无送达记录</td></tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- A/B 测试 -->
    <template v-if="tab === 'abtests'">
      <div class="page-actions" style="margin:12px 0">
        <button class="btn btn-ghost" v-perm="'lead:edit'" @click="openABTest()">+ 新建实验</button>
      </div>
      <div class="table-wrap">
        <table class="table">
          <thead>
            <tr><th>实验名称</th><th>渠道</th><th>分组比例(A%)</th><th>送达 A / B</th><th>打开率 A / B</th><th>显著性</th><th>状态</th><th></th></tr>
          </thead>
          <tbody>
            <tr v-for="t in abTests" :key="t.id">
              <td>{{ t.name }}</td>
              <td>{{ channelLabel(t.channel) }}</td>
              <td>{{ t.splitPct }} / {{ 100 - t.splitPct }}</td>
              <td>{{ abStatsMap[t.id] ? `${abStatsMap[t.id].deliveredA} / ${abStatsMap[t.id].deliveredB}` : '-' }}</td>
              <td>{{ abStatsMap[t.id] ? `${abStatsMap[t.id].openRateA ?? 0}% / ${abStatsMap[t.id].openRateB ?? 0}%` : '-' }}</td>
              <td>
                <span v-if="!abStatsMap[t.id]">-</span>
                <span v-else-if="abStatsMap[t.id].significant" class="badge badge-success">显著（{{ abStatsMap[t.id].winner }} 胜，z={{ abStatsMap[t.id].zScore }}）</span>
                <span v-else class="badge badge-default">不显著（z={{ abStatsMap[t.id].zScore ?? 0 }}）</span>
              </td>
              <td><span class="badge" :class="t.status === 'running' ? 'badge-success' : 'badge-default'">{{ t.status === 'running' ? '进行中' : '已停止' }}</span></td>
              <td style="white-space:nowrap">
                <button class="btn-ghost btn-sm" @click="loadABStats(t)">统计</button>
                <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="simulateABOpens(t)">模拟打开</button>
                <button v-if="t.status === 'running'" class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="setABStatus(t, 'stopped')">停止</button>
                <button v-else class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="setABStatus(t, 'running')">恢复</button>
                <button class="btn-ghost btn-sm" @click="openABTest(t)">查看</button>
                <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="removeABTest(t.id)">✕</button>
              </td>
            </tr>
            <tr v-if="!abTests.length"><td colspan="8" style="text-align:center;color:var(--text-tertiary)">暂无 A/B 实验</td></tr>
          </tbody>
        </table>
      </div>
      <p style="font-size:12px;color:var(--text-tertiary);margin-top:8px;">在培育步骤或手动发送时绑定实验后，系统将按分组比例随机选择 A/B 文案触达。</p>
    </template>

    <!-- 手动发送弹窗 -->
    <div v-if="showManual" class="modal-overlay" @click.self="showManual = false">
      <div class="modal">
        <div class="modal-header"><h2>手动发送</h2><button class="btn-ghost" @click="showManual = false">✕</button></div>
        <div class="modal-body">
          <div class="form-grid2">
            <div class="form-group"><label>渠道 *</label>
              <select class="form-input" v-model="manualForm.channel">
                <option value="sms">短信</option><option value="email">邮件</option><option value="wechat">微信</option>
              </select>
            </div>
            <div class="form-group"><label>收件方 *</label>
              <input class="form-input" v-model="manualForm.to" placeholder="手机号 / 邮箱" />
            </div>
          </div>
          <div class="form-group"><label>主题</label><input class="form-input" v-model="manualForm.subject" /></div>
          <div class="form-group"><label>内容 *</label><textarea class="form-input" v-model="manualForm.content" rows="3"></textarea></div>
          <div class="form-group"><label>绑定 A/B 实验（可选）</label>
            <select class="form-input" v-model="manualForm.abTestId">
              <option value="">不使用</option>
              <option v-for="t in abTests.filter(t => t.status === 'running')" :key="t.id" :value="t.id">{{ t.name }}</option>
            </select>
          </div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-ghost" @click="showManual = false">取消</button>
          <button class="btn btn-primary" @click="handleManual" :disabled="!manualForm.to || !manualForm.content">发送</button>
        </div>
      </div>
    </div>

    <!-- A/B 实验弹窗 -->
    <div v-if="showABTest" class="modal-overlay" @click.self="showABTest = false">
      <div class="modal" style="max-width:640px">
        <div class="modal-header"><h2>{{ abForm.id ? '查看实验' : '新建 A/B 实验' }}</h2><button class="btn-ghost" @click="showABTest = false">✕</button></div>
        <div class="modal-body">
          <div class="form-grid2">
            <div class="form-group"><label>实验名称 *</label><input class="form-input" v-model="abForm.name" :disabled="!!abForm.id" /></div>
            <div class="form-group"><label>渠道</label>
              <select class="form-input" v-model="abForm.channel" :disabled="!!abForm.id">
                <option value="sms">短信</option><option value="email">邮件</option><option value="wechat">微信</option>
              </select>
            </div>
          </div>
          <div class="form-grid2">
            <div class="form-group"><label>A 组主题</label><input class="form-input" v-model="abForm.subjectA" :disabled="!!abForm.id" /></div>
            <div class="form-group"><label>B 组主题</label><input class="form-input" v-model="abForm.subjectB" :disabled="!!abForm.id" /></div>
          </div>
          <div class="form-grid2">
            <div class="form-group"><label>A 组文案 *</label><textarea class="form-input" rows="3" v-model="abForm.contentA" :disabled="!!abForm.id"></textarea></div>
            <div class="form-group"><label>B 组文案 *</label><textarea class="form-input" rows="3" v-model="abForm.contentB" :disabled="!!abForm.id"></textarea></div>
          </div>
          <div class="form-group" style="max-width:240px;"><label>A 组流量比例（%）</label>
            <input class="form-input" type="number" min="1" max="99" v-model.number="abForm.splitPct" :disabled="!!abForm.id" />
          </div>
          <div v-if="abForm.id && abStatsMap[abForm.id]" class="form-group">
            <label>实验效果</label>
            <div style="font-size:13px;">
              送达：A 组 {{ abStatsMap[abForm.id].deliveredA }} 条 · B 组 {{ abStatsMap[abForm.id].deliveredB }} 条<br />
              打开率：A 组 {{ abStatsMap[abForm.id].openRateA ?? 0 }}% · B 组 {{ abStatsMap[abForm.id].openRateB ?? 0 }}%<br />
              显著性：{{ abStatsMap[abForm.id].significant ? `显著（${abStatsMap[abForm.id].winner} 组胜出）` : '暂无显著差异' }}（z={{ abStatsMap[abForm.id].zScore ?? 0 }}）
            </div>
          </div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-ghost" @click="showABTest = false">关闭</button>
          <button v-if="!abForm.id" class="btn btn-primary" @click="saveABTest" :disabled="!abForm.name || !abForm.contentA || !abForm.contentB">创建</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { api } from '@/stores/app'

const tab = ref('channels')
const stats = ref({})
const channels = ref([])
const deliveries = ref([])
const abTests = ref([])
const abStatsMap = ref({})
const chFilter = ref('')
const stFilter = ref('')
const showManual = ref(false)
const manualForm = ref({})
const showABTest = ref(false)
const abForm = ref({})

const deliveredPct = computed(() => {
  const total = stats.value.total || 0
  return total ? ((stats.value.delivered || 0) / total * 100).toFixed(1) : '0.0'
})
const filteredDeliveries = computed(() => deliveries.value.filter(d =>
  (!chFilter.value || d.channel === chFilter.value) && (!stFilter.value || d.status === stFilter.value)))

const channelLabel = ch => ({ sms: '短信', email: '邮件', wechat: '微信' })[ch] || ch || '-'
const statusLabel = s => ({ pending: '待发送', sent: '已发送', delivered: '已送达', failed: '失败' })[s] || s
const statusBadge = s => ({ pending: 'badge-warning', sent: 'badge-info', delivered: 'badge-success', failed: 'badge-danger' })[s] || 'badge-default'
const sourceLabel = t => ({ nurture_execution: '培育触达', manual: '手动发送', channel_test: '渠道测试', campaign: '市场活动' })[t] || t || '-'

async function saveChannel(ch) {
  try {
    await api.put(`/message-channels/${ch.channel}`, { provider: ch.provider || 'log', enabled: ch.enabled, remark: ch.remark })
    await loadData()
  } catch (e) { alert(e.response?.data?.message || '保存失败') }
}
async function testChannel(ch) {
  try {
    await api.post(`/message-channels/${ch.channel}/test`, {})
    await loadData()
    tab.value = 'deliveries'
  } catch (e) { alert(e.response?.data?.message || '测试发送失败（渠道可能未启用）') }
}

function openManual() {
  manualForm.value = { channel: 'sms', to: '', subject: '', content: '', abTestId: '' }
  showManual.value = true
}
async function handleManual() {
  try {
    const payload = { ...manualForm.value }
    if (!payload.abTestId) delete payload.abTestId
    await api.post('/message-gateway/send', payload)
    showManual.value = false
    await loadData()
    tab.value = 'deliveries'
  } catch (e) { alert(e.response?.data?.message || '发送失败') }
}

function openABTest(t) {
  abForm.value = t ? { ...t } : { name: '', channel: 'sms', subjectA: '', contentA: '', subjectB: '', contentB: '', splitPct: 50 }
  showABTest.value = true
  if (t) loadABStats(t)
}
async function saveABTest() {
  try {
    await api.post('/ab-tests', abForm.value)
    showABTest.value = false
    await loadData()
  } catch (e) { alert(e.response?.data?.message || '创建失败') }
}
async function setABStatus(t, status) {
  await api.put(`/ab-tests/${t.id}`, { status })
  await loadData()
}
async function removeABTest(id) {
  if (!confirm('确认删除该实验？')) return
  await api.delete(`/ab-tests/${id}`)
  await loadData()
}
async function loadABStats(t) {
  const res = await api.get(`/ab-tests/${t.id}/stats`)
  abStatsMap.value[t.id] = res.data?.data || {}
}
async function simulateABOpens(t) {
  const res = await api.post(`/ab-tests/${t.id}/simulate-opens`, null, { params: { count: 6 } })
  alert(`已模拟打开 ${res.data?.data?.opened ?? 0} 条`)
  await loadABStats(t)
}

async function loadData() {
  try {
    const [st, ch, dv, ab] = await Promise.all([
      api.get('/message-deliveries/stats'),
      api.get('/message-channels'),
      api.get('/message-deliveries', { params: { limit: 200 } }),
      api.get('/ab-tests'),
    ])
    stats.value = st.data?.data || {}
    channels.value = ch.data?.data || []
    deliveries.value = dv.data?.data || []
    abTests.value = ab.data?.data || []
    await Promise.all(abTests.value.map((t) => loadABStats(t)))
  } catch (e) { alert(e.response?.data?.message || '加载失败') }
}
onMounted(loadData)
</script>

<style scoped>
.channel-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(280px, 1fr)); gap: 16px; margin-top: 12px; }
.channel-card .card-body { padding: 16px; }
.form-grid2 { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; }
</style>
