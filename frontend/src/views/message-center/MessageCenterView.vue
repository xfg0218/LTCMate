<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ $t('messageCenter.title') }}</h1>
        <p class="page-subtitle">{{ $t('messageCenter.subtitle') }}</p>
      </div>
      <div class="page-actions">
        <button class="btn btn-primary" v-perm="'lead:edit'" @click="openManual">+ {{ $t('common.create') }}</button>
      </div>
    </div>

    <!-- 模拟网关提示横幅 -->
    <div class="sim-banner">
      <span class="sim-icon">⚠</span>
      <span>{{ $t('messageCenter.simBanner') }}</span>
    </div>

    <div class="contract-summary">
      <div class="stat-card"><div class="stat-label">{{ $t('messageCenter.totalSent') }}</div><div class="stat-value">{{ stats.total || 0 }}</div></div>
      <div class="stat-card info"><div class="stat-label">{{ $t('messageCenter.delivered') }}</div><div class="stat-value">{{ stats.delivered || 0 }}</div></div>
      <div class="stat-card danger"><div class="stat-label">{{ $t('messageCenter.failed') }}</div><div class="stat-value">{{ stats.failed || 0 }}</div></div>
      <div class="stat-card accent"><div class="stat-label">{{ $t('messageCenter.deliveryRate') }}</div><div class="stat-value">{{ deliveredPct }}%</div></div>
      <div class="stat-card warning"><div class="stat-label">{{ $t('messageCenter.abExperiments') }}</div><div class="stat-value">{{ abTests.filter(t => t.status === 'running').length }}</div></div>
    </div>

    <div class="tab-bar">
      <button class="tab-item" :class="{ active: tab === 'channels' }" @click="tab = 'channels'">{{ $t('messageCenter.tabChannels') }}</button>
      <button class="tab-item" :class="{ active: tab === 'deliveries' }" @click="tab = 'deliveries'">{{ $t('messageCenter.tabDeliveries') }}</button>
      <button class="tab-item" :class="{ active: tab === 'abtests' }" @click="tab = 'abtests'">{{ $t('messageCenter.tabABTests') }}</button>
    </div>

    <!-- 渠道配置 -->
    <template v-if="tab === 'channels'">
      <div class="channel-grid">
        <div v-for="ch in channels" :key="ch.channel" class="card channel-card">
          <div class="card-header">
            <h3>{{ channelLabel(ch.channel) }} <span class="badge" :class="ch.enabled ? 'badge-success' : 'badge-default'">{{ ch.enabled ? $t('common.enable') : $t('common.disable') }}</span></h3>
          </div>
          <div class="card-body" style="display:flex;flex-direction:column;gap:10px;">
            <div class="form-group"><label class="form-label">{{ $t('messageCenter.providerLabel') }}</label>
              <input class="form-input" v-model="ch.provider" :placeholder="$t('messageCenter.providerPlaceholder')" />
            </div>
            <div class="form-group"><label class="form-label">{{ $t('messageCenter.remarkLabel') }}</label>
              <input class="form-input" v-model="ch.remark" :placeholder="$t('messageCenter.remarkPlaceholder')" />
            </div>
            <label style="display:flex;align-items:center;gap:6px;font-size:13px;">
              <input type="checkbox" v-model="ch.enabled" /> {{ $t('messageCenter.enableChannel') }}
            </label>
            <div style="display:flex;gap:8px;margin-top:4px;">
              <button class="btn btn-primary btn-sm" v-perm="'lead:edit'" @click="saveChannel(ch)">{{ $t('common.save') }}</button>
              <button class="btn btn-outline btn-sm" v-perm="'lead:edit'" @click="testChannel(ch)">{{ $t('messageCenter.testSend') }}</button>
            </div>
          </div>
        </div>
      </div>
      <p style="font-size:12px;color:var(--text-tertiary);margin-top:8px;">{{ $t('messageCenter.simNote') }}</p>
    </template>

    <!-- 送达记录 -->
    <template v-if="tab === 'deliveries'">
      <div class="customer-filters">
        <div class="filter-chip" :class="{ active: chFilter === '' }" @click="chFilter = ''">{{ $t('messageCenter.allChannels') }}</div>
        <div class="filter-chip" :class="{ active: chFilter === 'sms' }" @click="chFilter = 'sms'">{{ $t('messageCenter.sms') }}</div>
        <div class="filter-chip" :class="{ active: chFilter === 'email' }" @click="chFilter = 'email'">{{ $t('messageCenter.email') }}</div>
        <div class="filter-chip" :class="{ active: chFilter === 'wechat' }" @click="chFilter = 'wechat'">{{ $t('messageCenter.wechat') }}</div>
        <span style="width:12px"></span>
        <div class="filter-chip" :class="{ active: stFilter === '' }" @click="stFilter = ''">{{ $t('messageCenter.allStatus') }}</div>
        <div class="filter-chip" :class="{ active: stFilter === 'delivered' }" @click="stFilter = 'delivered'">{{ $t('messageCenter.statusDelivered') }}</div>
        <div class="filter-chip" :class="{ active: stFilter === 'sent' }" @click="stFilter = 'sent'">{{ $t('messageCenter.statusSent') }}</div>
        <div class="filter-chip" :class="{ active: stFilter === 'failed' }" @click="stFilter = 'failed'">{{ $t('messageCenter.statusFailed') }}</div>
      </div>
      <div class="table-wrap">
        <table class="table">
          <thead>
            <tr><th>{{ $t('messageCenter.thChannel') }}</th><th>{{ $t('messageCenter.thRecipient') }}</th><th>{{ $t('messageCenter.thSubject') }}</th><th>{{ $t('messageCenter.thStatus') }}</th><th>{{ $t('messageCenter.thAB') }}</th><th>{{ $t('messageCenter.thSource') }}</th><th>{{ $t('messageCenter.thTime') }}</th></tr>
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
            <tr v-if="!filteredDeliveries.length"><td colspan="7" style="text-align:center;color:var(--text-tertiary)">{{ $t('messageCenter.noRecords') }}</td></tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- A/B 测试 -->
    <template v-if="tab === 'abtests'">
      <div class="page-actions" style="margin:12px 0">
        <button class="btn btn-ghost" v-perm="'lead:edit'" @click="openABTest()">{{ $t('messageCenter.newExperiment') }}</button>
      </div>
      <div class="table-wrap">
        <table class="table">
          <thead>
            <tr><th>{{ $t('messageCenter.thExpName') }}</th><th>{{ $t('messageCenter.thChannel') }}</th><th>{{ $t('messageCenter.thSplitRatio') }}</th><th>{{ $t('messageCenter.thDeliveredAB') }}</th><th>{{ $t('messageCenter.thOpenRateAB') }}</th><th>{{ $t('messageCenter.thSignificance') }}</th><th>{{ $t('common.status') }}</th><th>{{ $t('messageCenter.thActions') }}</th></tr>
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
                <span v-else-if="abStatsMap[t.id].significant" class="badge badge-success">{{ $t('messageCenter.significant') }}（{{ abStatsMap[t.id].winner }} {{ $t('messageCenter.winner') }}，z={{ abStatsMap[t.id].zScore }}）</span>
                <span v-else class="badge badge-default">{{ $t('messageCenter.notSignificant') }}（z={{ abStatsMap[t.id].zScore ?? 0 }}）</span>
              </td>
              <td><span class="badge" :class="t.status === 'running' ? 'badge-success' : 'badge-default'">{{ t.status === 'running' ? $t('messageCenter.running') : $t('messageCenter.stopped') }}</span></td>
              <td style="white-space:nowrap">
                <button class="btn-ghost btn-sm" @click="loadABStats(t)">{{ $t('messageCenter.stats') }}</button>
                <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="simulateABOpens(t)">{{ $t('messageCenter.simulateOpens') }}</button>
                <button v-if="t.status === 'running'" class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="setABStatus(t, 'stopped')">{{ $t('messageCenter.stop') }}</button>
                <button v-else class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="setABStatus(t, 'running')">{{ $t('messageCenter.resume') }}</button>
                <button class="btn-ghost btn-sm" @click="openABTest(t)">{{ $t('messageCenter.view') }}</button>
                <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="removeABTest(t.id)">✕</button>
              </td>
            </tr>
            <tr v-if="!abTests.length"><td colspan="8" style="text-align:center;color:var(--text-tertiary)">{{ $t('messageCenter.noExperiments') }}</td></tr>
          </tbody>
        </table>
      </div>
      <p style="font-size:12px;color:var(--text-tertiary);margin-top:8px;">{{ $t('messageCenter.abNote') }}</p>
    </template>

    <!-- 手动发送弹窗 -->
    <div v-if="showManual" class="modal-overlay" @click.self="showManual = false">
      <div class="modal">
        <div class="modal-header"><h2>{{ $t('messageCenter.manualSend') }}</h2><button class="btn-ghost" @click="showManual = false">✕</button></div>
        <div class="modal-body">
          <!-- 模拟提示 -->
          <div class="sim-hint">
            <span class="sim-icon">⚠</span>
            <span>{{ $t('messageCenter.simBanner') }}</span>
          </div>
          <div class="form-grid2">
            <div class="form-group"><label>{{ $t('messageCenter.channelRequired') }}</label>
              <select class="form-input" v-model="manualForm.channel">
                <option value="sms">{{ $t('messageCenter.sms') }}</option><option value="email">{{ $t('messageCenter.email') }}</option><option value="wechat">{{ $t('messageCenter.wechat') }}</option>
              </select>
            </div>
            <div class="form-group"><label>{{ $t('messageCenter.recipientRequired') }}</label>
              <input class="form-input" v-model="manualForm.to" :placeholder="$t('messageCenter.recipientPlaceholder')" />
            </div>
          </div>
          <div class="form-group"><label>{{ $t('messageCenter.subject') }}</label><input class="form-input" v-model="manualForm.subject" /></div>
          <div class="form-group"><label>{{ $t('messageCenter.contentRequired') }}</label><textarea class="form-input" v-model="manualForm.content" rows="3"></textarea></div>
          <div class="form-group"><label>{{ $t('messageCenter.bindABTest') }}</label>
            <select class="form-input" v-model="manualForm.abTestId">
              <option value="">{{ $t('messageCenter.noABTest') }}</option>
              <option v-for="t in abTests.filter(t => t.status === 'running')" :key="t.id" :value="t.id">{{ t.name }}</option>
            </select>
          </div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-ghost" @click="showManual = false">{{ $t('common.cancel') }}</button>
          <button class="btn btn-primary" @click="handleManual" :disabled="!manualForm.to || !manualForm.content">{{ $t('messageCenter.send') }}</button>
        </div>
      </div>
    </div>

    <!-- A/B 实验弹窗 -->
    <div v-if="showABTest" class="modal-overlay" @click.self="showABTest = false">
      <div class="modal" style="max-width:640px">
        <div class="modal-header"><h2>{{ abForm.id ? $t('messageCenter.viewExperiment') : $t('messageCenter.newABExperiment') }}</h2><button class="btn-ghost" @click="showABTest = false">✕</button></div>
        <div class="modal-body">
          <div class="form-grid2">
            <div class="form-group"><label>{{ $t('messageCenter.expNameRequired') }}</label><input class="form-input" v-model="abForm.name" :disabled="!!abForm.id" /></div>
            <div class="form-group"><label>{{ $t('messageCenter.channel') }}</label>
              <select class="form-input" v-model="abForm.channel" :disabled="!!abForm.id">
                <option value="sms">{{ $t('messageCenter.sms') }}</option><option value="email">{{ $t('messageCenter.email') }}</option><option value="wechat">{{ $t('messageCenter.wechat') }}</option>
              </select>
            </div>
          </div>
          <div class="form-grid2">
            <div class="form-group"><label>{{ $t('messageCenter.subjectA') }}</label><input class="form-input" v-model="abForm.subjectA" :disabled="!!abForm.id" /></div>
            <div class="form-group"><label>{{ $t('messageCenter.subjectB') }}</label><input class="form-input" v-model="abForm.subjectB" :disabled="!!abForm.id" /></div>
          </div>
          <div class="form-grid2">
            <div class="form-group"><label>{{ $t('messageCenter.contentARequired') }}</label><textarea class="form-input" rows="3" v-model="abForm.contentA" :disabled="!!abForm.id"></textarea></div>
            <div class="form-group"><label>{{ $t('messageCenter.contentBRequired') }}</label><textarea class="form-input" rows="3" v-model="abForm.contentB" :disabled="!!abForm.id"></textarea></div>
          </div>
          <div class="form-group" style="max-width:240px;"><label>{{ $t('messageCenter.splitRatio') }}</label>
            <input class="form-input" type="number" min="1" max="99" v-model.number="abForm.splitPct" :disabled="!!abForm.id" />
          </div>
          <div v-if="abForm.id && abStatsMap[abForm.id]" class="form-group">
            <label>{{ $t('messageCenter.experimentResult') }}</label>
            <div style="font-size:13px;">
              {{ $t('messageCenter.deliveredAB', { a: abStatsMap[abForm.id].deliveredA, b: abStatsMap[abForm.id].deliveredB }) }}<br />
              {{ $t('messageCenter.openRateAB', { a: abStatsMap[abForm.id].openRateA ?? 0, b: abStatsMap[abForm.id].openRateB ?? 0 }) }}<br />
              {{ $t('messageCenter.significance', { result: abStatsMap[abForm.id].significant ? $t('messageCenter.significantResult', { winner: abStatsMap[abForm.id].winner }) : $t('messageCenter.noSignificantDiff'), z: abStatsMap[abForm.id].zScore ?? 0 }) }}
            </div>
          </div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-ghost" @click="showABTest = false">{{ $t('messageCenter.close') }}</button>
          <button v-if="!abForm.id" class="btn btn-primary" @click="saveABTest" :disabled="!abForm.name || !abForm.contentA || !abForm.contentB">{{ $t('messageCenter.create') }}</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { api } from '@/stores/app'

const { t } = useI18n()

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

const channelLabel = ch => ({ sms: t('messageCenter.sms'), email: t('messageCenter.email'), wechat: t('messageCenter.wechat') })[ch] || ch || '-'
const statusLabel = s => ({ pending: t('messageCenter.statusPending'), sent: t('messageCenter.statusSent'), delivered: t('messageCenter.statusDelivered'), failed: t('messageCenter.statusFailed') })[s] || s
const statusBadge = s => ({ pending: 'badge-warning', sent: 'badge-info', delivered: 'badge-success', failed: 'badge-danger' })[s] || 'badge-default'
const sourceLabel = r => ({ nurture_execution: t('messageCenter.sourceNurture'), manual: t('messageCenter.sourceManual'), channel_test: t('messageCenter.sourceChannelTest'), campaign: t('messageCenter.sourceCampaign') })[r] || r || '-'

async function saveChannel(ch) {
  try {
    await api.put(`/message-channels/${ch.channel}`, { provider: ch.provider || 'log', enabled: ch.enabled, remark: ch.remark })
    await loadData()
  } catch (e) { alert(e.response?.data?.message || t('messageCenter.saveFailed')) }
}
async function testChannel(ch) {
  try {
    await api.post(`/message-channels/${ch.channel}/test`, {})
    await loadData()
    tab.value = 'deliveries'
  } catch (e) { alert(e.response?.data?.message || t('messageCenter.testSendFailed')) }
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
  } catch (e) { alert(e.response?.data?.message || t('messageCenter.sendFailed')) }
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
  } catch (e) { alert(e.response?.data?.message || t('messageCenter.createFailed')) }
}
async function setABStatus(t, status) {
  await api.put(`/ab-tests/${t.id}`, { status })
  await loadData()
}
async function removeABTest(id) {
  if (!confirm(t('messageCenter.confirmDeleteExp'))) return
  await api.delete(`/ab-tests/${id}`)
  await loadData()
}
async function loadABStats(t) {
  const res = await api.get(`/ab-tests/${t.id}/stats`)
  abStatsMap.value[t.id] = res.data?.data || {}
}
async function simulateABOpens(t) {
  const res = await api.post(`/ab-tests/${t.id}/simulate-opens`, null, { params: { count: 6 } })
  alert(t('messageCenter.simulatedOpens', { count: res.data?.data?.opened ?? 0 }))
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
  } catch (e) { alert(e.response?.data?.message || t('messageCenter.loadFailed')) }
}
onMounted(loadData)
</script>

<style scoped>
.sim-banner {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 10px 16px;
  margin-bottom: 16px;
  background: var(--color-warning-bg, #fff8e1);
  border: 1px solid var(--color-warning-border, #ffe082);
  border-radius: 6px;
  font-size: 13px;
  color: var(--color-warning-text, #8d6e00);
}
.sim-hint {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 8px 12px;
  margin-bottom: 12px;
  background: var(--color-warning-bg, #fff8e1);
  border: 1px solid var(--color-warning-border, #ffe082);
  border-radius: 6px;
  font-size: 12px;
  color: var(--color-warning-text, #8d6e00);
}
.sim-icon { font-size: 16px; flex-shrink: 0; }
.channel-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(280px, 1fr)); gap: 16px; margin-top: 12px; }
.channel-card .card-body { padding: 16px; }
.form-grid2 { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; }
</style>
