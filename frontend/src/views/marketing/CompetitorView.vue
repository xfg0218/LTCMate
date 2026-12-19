<template>
  <div class="page-view">
    <AcquisitionOverview
      icon="⚔"
      :title="$t('competitor.title')"
      :desc="$t('competitor.subtitle')"
      :stats="competitorStats"
    >
      <template #actions>
        <button class="btn btn-primary" v-perm="'lead:edit'" @click="openCreateCustomer">{{ $t('competitor.addCustomer') }}</button>
      </template>
    </AcquisitionOverview>

    <div v-if="loading" style="text-align:center;padding:40px;color:var(--text-tertiary)">{{ $t('common.loading') }}</div>

    <template v-else>
      <div class="aq-toolbar">
        <div class="aq-seg">
          <div class="aq-seg-item" :class="{ active: tab === 'customers' }" @click="tab = 'customers'">{{ $t('competitor.tabCustomers') }}</div>
          <div class="aq-seg-item" :class="{ active: tab === 'competitors' }" @click="tab = 'competitors'">{{ $t('competitor.tabCompetitors') }}</div>
          <div class="aq-seg-item" :class="{ active: tab === 'intels' }" @click="tab = 'intels'; loadIntels()">{{ $t('competitor.tabIntels') }}</div>
          <div class="aq-seg-item" :class="{ active: tab === 'winloss' }" @click="tab = 'winloss'; loadWinLoss()">{{ $t('competitor.tabWinLoss') }}</div>
        </div>
        <template v-if="tab === 'customers'">
          <div class="aq-toolbar-spacer" />
          <div class="aq-chip" :class="{ active: statusFilter === '' }" @click="statusFilter = ''">{{ $t('common.all') }}</div>
          <div class="aq-chip" :class="{ active: statusFilter === 'new' }" @click="statusFilter = 'new'">{{ $t('competitor.statusNew') }}</div>
          <div class="aq-chip" :class="{ active: statusFilter === 'contacting' }" @click="statusFilter = 'contacting'">{{ $t('competitor.statusContacting') }}</div>
          <div class="aq-chip" :class="{ active: statusFilter === 'converted' }" @click="statusFilter = 'converted'">{{ $t('competitor.statusConverted') }}</div>
          <div class="aq-chip" :class="{ active: statusFilter === 'closed' }" @click="statusFilter = 'closed'">{{ $t('competitor.statusClosed') }}</div>
        </template>
        <template v-else-if="tab === 'competitors'">
          <div class="aq-toolbar-spacer" />
          <button class="btn btn-primary btn-sm" v-perm="'lead:edit'" @click="openCreateCompetitor">{{ $t('competitor.addCompetitor') }}</button>
        </template>
        <template v-else-if="tab === 'intels'">
          <div class="aq-toolbar-spacer" />
          <select class="form-input" style="width:180px;" v-model="intelFilter" @change="loadIntels()">
            <option value="">{{ $t('competitor.allCompetitors') }}</option>
            <option v-for="cp in competitors" :key="cp.id" :value="cp.id">{{ cp.name }}</option>
          </select>
          <button class="btn btn-primary btn-sm" v-perm="'lead:edit'" @click="openIntelEdit(null)">{{ $t('competitor.addIntel') }}</button>
        </template>
      </div>

      <!-- 竞品客户 -->
      <template v-if="tab === 'customers'">
        <div class="aq-count">{{ $t('competitor.countCustomers', { count: customers.length }) }}</div>
        <EmptyState v-if="customers.length === 0" icon="⚔" :title="$t('competitor.noCustomers')"
          :description="$t('competitor.noCustomersDesc')" />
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
                <div class="aq-meta-label">{{ $t('competitor.usingCompetitor') }}</div>
                <div class="aq-meta-value">{{ competitorName(cc.competitorId) }}<div v-if="cc.usingProduct" style="font-size:12px;color:var(--text-3)">{{ cc.usingProduct }}</div></div>
              </div>
              <div class="aq-meta">
                <div class="aq-meta-label">{{ $t('competitor.contactName') }}</div>
                <div class="aq-meta-value">{{ cc.contactName || '—' }}<div v-if="cc.phone" style="font-size:12px;color:var(--text-3)">{{ cc.phone }}</div></div>
              </div>
              <div class="aq-meta"><div class="aq-meta-label">{{ $t('competitor.painPoint') }}</div><div class="aq-meta-value" :title="cc.painPoint">{{ cc.painPoint || '—' }}</div></div>
              <div class="aq-meta">
                <div class="aq-meta-label">{{ $t('competitor.reach') }}</div>
                <div class="aq-meta-value">{{ $t('competitor.reachCount', { count: cc.reachCount }) }}<div v-if="cc.lastReachAt" style="font-size:12px;color:var(--text-3)">{{ cc.lastReachAt }}</div></div>
              </div>
            </div>
            <div class="aq-card-foot">
              <div class="aq-card-info"></div>
              <div class="aq-card-actions">
                <button class="btn-ghost btn-sm btn-action" v-perm="'lead:edit'" @click="openReach(cc)">{{ $t('competitor.reachAction') }}</button>
                <button v-if="!cc.convertedLeadId" class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="toLead(cc)">{{ $t('competitor.toLead') }}</button>
                <router-link v-else class="table-link" :to="`/leads/${cc.convertedLeadId}`">{{ $t('competitor.viewLead') }}</router-link>
                <button class="btn-ghost btn-sm" @click="viewReaches(cc)">{{ $t('competitor.records') }}</button>
                <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="deleteCustomer(cc)">✕</button>
              </div>
            </div>
          </div>
        </div>
      </template>

      <!-- 竞品主数据 -->
      <template v-else-if="tab === 'competitors'">
        <div class="aq-count">{{ $t('competitor.countCompetitors', { count: competitors.length }) }}</div>
        <EmptyState v-if="competitors.length === 0" icon="◈" :title="$t('competitor.noCompetitors')"
          :description="$t('competitor.noCompetitorsDesc')" />
        <div v-else class="aq-grid">
          <div v-for="cp in competitors" :key="cp.id" class="aq-card" :data-tone="threatTone(cp.threatLevel)">
            <div class="aq-card-head">
              <div class="aq-card-title">{{ cp.name }}</div>
              <div class="aq-card-badges">
                <span class="badge" :class="threatBadge(cp.threatLevel)">{{ threatLabel(cp.threatLevel) }}</span>
              </div>
            </div>
            <div class="aq-card-meta">
              <div class="aq-meta"><div class="aq-meta-label">{{ $t('competitor.strengths') }}</div><div class="aq-meta-value" :title="cp.strengths">{{ cp.strengths || '—' }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">{{ $t('competitor.weaknesses') }}</div><div class="aq-meta-value" :title="cp.weaknesses">{{ cp.weaknesses || '—' }}</div></div>
              <div class="aq-meta">
                <div class="aq-meta-label">{{ $t('competitor.website') }}</div>
                <div class="aq-meta-value"><a v-if="cp.website" :href="cp.website" target="_blank">{{ cp.website }}</a><span v-else>—</span></div>
              </div>
            </div>
            <div class="aq-card-foot">
              <div class="aq-card-info"></div>
              <div class="aq-card-actions">
                <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="openCreateCompetitor(cp)">{{ $t('common.edit') }}</button>
                <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="deleteCompetitor(cp)">✕</button>
              </div>
            </div>
          </div>
        </div>
      </template>

      <!-- 竞品情报库（#77） -->
      <template v-else-if="tab === 'intels'">
        <div class="aq-count">{{ $t('competitor.countIntels', { count: intels.length }) }}</div>
        <EmptyState v-if="intels.length === 0" icon="✎" :title="$t('competitor.noIntels')"
          :description="$t('competitor.noIntelsDesc')" />
        <div v-else class="aq-grid">
          <div v-for="item in intels" :key="item.id" class="aq-card" :data-tone="impactTone(item.impactLevel)">
            <div class="aq-card-head">
              <div class="aq-card-title">{{ item.title }}</div>
              <div class="aq-card-badges">
                <span class="badge" :class="intelCatBadge(item.category)">{{ intelCatLabel(item.category) }}</span>
                <span class="badge" :class="impactBadge(item.impactLevel)">{{ { high: $t('competitor.high'), medium: $t('competitor.medium'), low: $t('competitor.low') }[item.impactLevel] }}</span>
              </div>
            </div>
            <div v-if="item.content" class="aq-card-sub" :title="item.content">{{ item.content }}</div>
            <div class="aq-card-meta">
              <div class="aq-meta"><div class="aq-meta-label">{{ $t('competitor.intel') }}</div><div class="aq-meta-value">{{ item.competitorName }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">{{ $t('competitor.source') }}</div><div class="aq-meta-value">{{ item.source || '—' }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">{{ $t('competitor.createdBy') }}</div><div class="aq-meta-value">{{ item.createdByName || '—' }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">{{ $t('competitor.time') }}</div><div class="aq-meta-value">{{ (item.createdAt || '').slice(0, 10) }}</div></div>
            </div>
            <div class="aq-card-foot">
              <div class="aq-card-info"></div>
              <div class="aq-card-actions">
                <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="deleteIntel(item)">✕</button>
              </div>
            </div>
          </div>
        </div>
      </template>

      <!-- 战绩对标看板（#77） -->
      <template v-else>
        <div class="aq-count">{{ $t('competitor.countWinLoss', { count: winLoss.length }) }}</div>
        <EmptyState v-if="winLoss.length === 0" icon="▣" :title="$t('competitor.noWinLoss')"
          :description="$t('competitor.noWinLossDesc')" />
        <div v-else class="aq-grid">
          <div v-for="row in winLoss" :key="row.competitorName" class="aq-card" data-tone="primary">
            <div class="aq-card-head">
              <div class="aq-card-title">{{ row.competitorName }}</div>
            </div>
            <div class="aq-card-meta cols-3">
              <div class="aq-meta"><div class="aq-meta-label">{{ $t('competitor.encounter') }}</div><div class="aq-meta-value">{{ row.encounters }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">{{ $t('competitor.win') }}</div><div class="aq-meta-value positive">{{ row.wins }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">{{ $t('competitor.lose') }}</div><div class="aq-meta-value negative">{{ row.losses }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">{{ $t('competitor.winRate') }}</div><div class="aq-meta-value">{{ row.winRate.toFixed(1) }}%</div></div>
              <div class="aq-meta"><div class="aq-meta-label">{{ $t('competitor.avgWinRate') }}</div><div class="aq-meta-value">{{ row.avgWinRate.toFixed(1) }}%</div></div>
            </div>
          </div>
        </div>
      </template>
    </template>

    <!-- 竞品情报弹窗 -->
    <Teleport to="body">
      <div v-if="showIntelModal" class="modal-overlay" @click.self="showIntelModal = false">
        <div class="modal" style="width:560px;">
          <div class="modal-header"><h3>{{ $t('competitor.intelModalTitle') }}</h3><button class="btn-ghost btn-icon" @click="showIntelModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">{{ $t('competitor.competitorRequired') }}</label>
                <select class="form-input" v-model="intelForm.competitorId">
                  <option v-for="cp in competitors" :key="cp.id" :value="cp.id">{{ cp.name }}</option>
                </select>
              </div>
              <div class="form-group">
                <label class="form-label">{{ $t('competitor.category') }}</label>
                <select class="form-input" v-model="intelForm.category">
                  <option value="win">{{ $t('competitor.catWin') }}</option>
                  <option value="lose">{{ $t('competitor.catLose') }}</option>
                  <option value="product">{{ $t('competitor.catProduct') }}</option>
                  <option value="price">{{ $t('competitor.catPrice') }}</option>
                  <option value="personnel">{{ $t('competitor.catPersonnel') }}</option>
                  <option value="market">{{ $t('competitor.catMarket') }}</option>
                </select>
              </div>
            </div>
            <div class="form-group"><label class="form-label">{{ $t('competitor.titleRequired') }}</label><input class="form-input" v-model="intelForm.title" /></div>
            <div class="form-group"><label class="form-label">{{ $t('competitor.detail') }}</label><textarea class="form-input" rows="3" v-model="intelForm.content"></textarea></div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('competitor.infoSource') }}</label><input class="form-input" v-model="intelForm.source" :placeholder="$t('competitor.sourcePlaceholder')" /></div>
              <div class="form-group">
                <label class="form-label">{{ $t('competitor.impactLevel') }}</label>
                <select class="form-input" v-model="intelForm.impactLevel"><option value="high">{{ $t('competitor.high') }}</option><option value="medium">{{ $t('competitor.medium') }}</option><option value="low">{{ $t('competitor.low') }}</option></select>
              </div>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showIntelModal = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="saveIntel" :disabled="!intelForm.title || !intelForm.competitorId || saving">{{ saving ? '...' : $t('common.save') }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 竞品主数据弹窗 -->
    <Teleport to="body">
      <div v-if="showCompModal" class="modal-overlay" @click.self="showCompModal = false">
        <div class="modal" style="width:560px;">
          <div class="modal-header"><h3>{{ editingComp ? $t('competitor.editCompetitor') : $t('competitor.addCompetitorTitle') }}</h3><button class="btn-ghost btn-icon" @click="showCompModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('competitor.compNameRequired') }}</label><input class="form-input" v-model="compForm.name" /></div>
              <div class="form-group">
                <label class="form-label">{{ $t('competitor.threatLevel') }}</label>
                <select class="form-input" v-model="compForm.threatLevel"><option value="high">{{ $t('competitor.high') }}</option><option value="medium">{{ $t('competitor.medium') }}</option><option value="low">{{ $t('competitor.low') }}</option></select>
              </div>
            </div>
            <div class="form-group"><label class="form-label">{{ $t('competitor.officialWebsite') }}</label><input class="form-input" v-model="compForm.website" /></div>
            <div class="form-group"><label class="form-label">{{ $t('competitor.strengths') }}</label><textarea class="form-input" rows="2" v-model="compForm.strengths"></textarea></div>
            <div class="form-group"><label class="form-label">{{ $t('competitor.weaknesses') }}</label><textarea class="form-input" rows="2" v-model="compForm.weaknesses"></textarea></div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showCompModal = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="saveCompetitor" :disabled="!compForm.name || saving">{{ saving ? '...' : $t('common.save') }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 竞品客户弹窗 -->
    <Teleport to="body">
      <div v-if="showCustModal" class="modal-overlay" @click.self="showCustModal = false">
        <div class="modal" style="width:580px;">
          <div class="modal-header"><h3>{{ $t('competitor.addCustomer') }}</h3><button class="btn-ghost btn-icon" @click="showCustModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('competitor.companyNameRequired') }}</label><input class="form-input" v-model="custForm.companyName" /></div>
              <div class="form-group">
                <label class="form-label">{{ $t('competitor.usingCompetitor') }}</label>
                <select class="form-input" v-model="custForm.competitorId"><option value="">{{ $t('competitor.notSpecified') }}</option><option v-for="cp in competitors" :key="cp.id" :value="cp.id">{{ cp.name }}</option></select>
              </div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('competitor.contactName') }}</label><input class="form-input" v-model="custForm.contactName" /></div>
              <div class="form-group"><label class="form-label">{{ $t('competitor.phone') }}</label><input class="form-input" v-model="custForm.phone" /></div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('competitor.region') }}</label><input class="form-input" v-model="custForm.region" /></div>
              <div class="form-group"><label class="form-label">{{ $t('competitor.industry') }}</label><input class="form-input" v-model="custForm.industry" /></div>
            </div>
            <div class="form-group"><label class="form-label">{{ $t('competitor.usingProduct') }}</label><input class="form-input" v-model="custForm.usingProduct" /></div>
            <div class="form-group"><label class="form-label">{{ $t('competitor.painPoint') }}</label><textarea class="form-input" rows="2" v-model="custForm.painPoint"></textarea></div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showCustModal = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="saveCustomer" :disabled="!custForm.companyName || saving">{{ saving ? '...' : $t('common.save') }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 触达弹窗 -->
    <Teleport to="body">
      <div v-if="showReachModal" class="modal-overlay" @click.self="showReachModal = false">
        <div class="modal" style="width:520px;">
          <div class="modal-header"><h3>{{ $t('competitor.reachModalTitle') }} — {{ currentCust?.companyName }}</h3><button class="btn-ghost btn-icon" @click="showReachModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-group">
              <label class="form-label">{{ $t('competitor.reachMethod') }}</label>
              <select class="form-input" v-model="reachForm.method"><option value="phone">{{ $t('competitor.methodPhone') }}</option><option value="visit">{{ $t('competitor.methodVisit') }}</option><option value="email">{{ $t('competitor.methodEmail') }}</option><option value="wechat">{{ $t('competitor.methodWechat') }}</option></select>
            </div>
            <div class="form-group"><label class="form-label">{{ $t('competitor.communicationContent') }}</label><textarea class="form-input" rows="3" v-model="reachForm.content"></textarea></div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('competitor.result') }}</label><input class="form-input" v-model="reachForm.result" /></div>
              <div class="form-group"><label class="form-label">{{ $t('competitor.nextPlan') }}</label><input class="form-input" v-model="reachForm.nextPlan" /></div>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showReachModal = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="saveReach" :disabled="saving">{{ saving ? '...' : $t('common.save') }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 触达记录弹窗 -->
    <Teleport to="body">
      <div v-if="showReaches" class="modal-overlay" @click.self="showReaches = false">
        <div class="modal" style="width:720px;">
          <div class="modal-header"><h3>{{ currentCust?.companyName }} — {{ $t('competitor.reachRecords') }}</h3><button class="btn-ghost btn-icon" @click="showReaches = false">✕</button></div>
          <div class="modal-body" style="max-height:60vh;overflow:auto;">
            <table class="table">
              <thead><tr><th>{{ $t('competitor.thMethod') }}</th><th>{{ $t('competitor.thContent') }}</th><th>{{ $t('competitor.thResult') }}</th><th>{{ $t('competitor.thNext') }}</th><th>{{ $t('competitor.thOperator') }}</th><th>{{ $t('competitor.thTime') }}</th></tr></thead>
              <tbody>
                <tr v-if="reaches.length === 0"><td colspan="6" style="text-align:center;padding:24px;color:var(--text-tertiary)">{{ $t('competitor.noReachRecords') }}</td></tr>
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
import { useI18n } from 'vue-i18n'
import { api } from '@/stores/app'
import { useToast } from '@/composables/useToast'

const { t } = useI18n()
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
    { label: t('competitor.statsCustomers'), value: cs.length, tone: 'primary' },
    { label: t('competitor.statsContacting'), value: contacting, hint: t('competitor.statsConverted', { count: converted }) },
    { label: t('competitor.statsWinRate'), value: avgWin ?? '—', unit: avgWin !== null ? '%' : '', hint: avgWin !== null ? t('competitor.statsVsNote') : t('competitor.statsWinRateHint'), tone: 'accent' },
    { label: t('competitor.statsMasterData'), value: competitors.value.length, hint: t('competitor.statsIntelHint') },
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
const intelCatLabel = (c) => ({ win: t('competitor.catLabelWin'), lose: t('competitor.catLabelLose'), product: t('competitor.catLabelProduct'), price: t('competitor.catLabelPrice'), personnel: t('competitor.catLabelPersonnel'), market: t('competitor.catLabelMarket') }[c] || c)
const intelCatBadge = (c) => ({ win: 'badge-success', lose: 'badge-danger', product: 'badge-info', price: 'badge-warning', personnel: 'badge-default', market: 'badge-info' }[c] || 'badge-default')
const impactBadge = (l) => ({ high: 'badge-danger', medium: 'badge-warning', low: 'badge-default' }[l] || 'badge-default')

const custLabel = (s) => ({ new: t('competitor.custLabelNew'), contacting: t('competitor.custLabelContacting'), converted: t('competitor.custLabelConverted'), closed: t('competitor.custLabelClosed') }[s] || s)
const custBadge = (s) => ({ new: 'badge-info', contacting: 'badge-warning', converted: 'badge-success', closed: 'badge-danger' }[s] || 'badge-default')
const custTone = (s) => ({ new: 'info', contacting: 'warning', converted: 'success', closed: 'neutral' }[s] || '')
const threatLabel = (v) => ({ high: t('competitor.threatHigh'), medium: t('competitor.threatMedium'), low: t('competitor.threatLow') }[v] || v)
const threatBadge = (v) => ({ high: 'badge-danger', medium: 'badge-warning', low: 'badge-default' }[v] || 'badge-default')
const threatTone = (v) => ({ high: 'danger', medium: 'warning', low: 'neutral' }[v] || '')
const impactTone = (l) => ({ high: 'danger', medium: 'warning', low: 'neutral' }[l] || '')
const methodLabel = (m) => ({ phone: t('competitor.methodPhone'), visit: t('competitor.methodVisit'), email: t('competitor.methodEmail'), wechat: t('competitor.methodWechat') }[m] || m)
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
  } catch (e) { toast.error(t('competitor.loadFailed')) } finally { loading.value = false }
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
    toast.success(t('competitor.saved'))
    showCompModal.value = false
    await load()
  } catch (e) { toast.error(e.response?.data?.message || t('competitor.saveFailed')) } finally { saving.value = false }
}
async function deleteCompetitor(cp) {
  if (!confirm(t('competitor.confirmDeleteCompetitor', { name: cp.name }))) return
  try { await api.delete(`/competitor-profiles/${cp.id}`); toast.success(t('competitor.deleted')); await load() }
  catch (e) { toast.error(t('competitor.deleteFailed')) }
}

function openCreateCustomer() {
  Object.assign(custForm, { companyName: '', competitorId: '', contactName: '', phone: '', region: '', industry: '', usingProduct: '', painPoint: '' })
  showCustModal.value = true
}
async function saveCustomer() {
  saving.value = true
  try {
    await api.post('/competitor-customers', { ...custForm })
    toast.success(t('competitor.customerAdded'))
    showCustModal.value = false
    await load()
  } catch (e) { toast.error(e.response?.data?.message || t('competitor.saveFailed')) } finally { saving.value = false }
}
async function deleteCustomer(cc) {
  if (!confirm(t('competitor.confirmDeleteCustomer', { name: cc.companyName }))) return
  try { await api.delete(`/competitor-customers/${cc.id}`); toast.success(t('competitor.deleted')); await load() }
  catch (e) { toast.error(t('competitor.deleteFailed')) }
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
    toast.success(t('competitor.reachRegistered'))
    showReachModal.value = false
    await load()
  } catch (e) { toast.error(e.response?.data?.message || t('competitor.saveFailed')) } finally { saving.value = false }
}
async function viewReaches(cc) {
  currentCust.value = cc
  showReaches.value = true
  try {
    const res = await api.get('/competitor-reaches', { params: { customerId: cc.id } })
    reaches.value = res.data?.data || []
  } catch (e) { toast.error(t('competitor.loadReachFailed')) }
}
async function toLead(cc) {
  if (!confirm(t('competitor.confirmToLead', { name: cc.companyName }))) return
  try {
    await api.post(`/competitor-customers/${cc.id}/to-lead`)
    toast.success(t('competitor.toLeadSuccess'))
    await load()
  } catch (e) { toast.error(e.response?.data?.message || t('competitor.toLeadFailed')) }
}

async function loadIntels() {
  try {
    const res = await api.get('/competitor-intels', { params: intelFilter.value ? { competitorId: intelFilter.value } : {} })
    intels.value = res.data?.data || []
  } catch (e) { toast.error(t('competitor.loadIntelFailed')) }
}
async function loadWinLoss() {
  try {
    const res = await api.get('/competitor-win-loss')
    winLoss.value = (res.data?.data || []).sort((a, b) => b.encounters - a.encounters)
  } catch (e) { toast.error(t('competitor.loadWinLossFailed')) }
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
    toast.success(t('competitor.intelSaved'))
    showIntelModal.value = false
    await loadIntels()
  } catch (e) { toast.error(e.response?.data?.message || t('competitor.saveFailed')) } finally { saving.value = false }
}
async function deleteIntel(item) {
  if (!confirm(t('competitor.confirmDeleteIntel', { name: item.title }))) return
  try { await api.delete(`/competitor-intels/${item.id}`); toast.success(t('competitor.deleted')); await loadIntels() }
  catch (e) { toast.error(t('competitor.deleteFailed')) }
}
</script>
