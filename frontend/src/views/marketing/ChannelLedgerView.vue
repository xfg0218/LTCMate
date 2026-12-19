<template>
  <div class="page-view">
    <AcquisitionOverview
      icon="⇶"
      :title="$t('channelLedger.title')"
      :desc="$t('channelLedger.subtitle')"
      :stats="channelStats"
    >
      <template #actions>
        <button class="btn btn-primary" v-perm="'lead:edit'" @click="openCreate">{{ $t('channelLedger.addNew') }}</button>
      </template>
    </AcquisitionOverview>

    <div v-if="loading" style="text-align:center;padding:40px;color:var(--text-tertiary)">{{ $t('common.loading') }}</div>

    <template v-else>
      <div class="aq-toolbar">
        <div class="aq-seg">
          <div class="aq-seg-item" :class="{ active: tab === 'keywords' }" @click="tab = 'keywords'">{{ $t('channelLedger.tabKeywords') }}</div>
          <div class="aq-seg-item" :class="{ active: tab === 'landing' }" @click="tab = 'landing'">{{ $t('channelLedger.tabLanding') }}</div>
          <div class="aq-seg-item" :class="{ active: tab === 'social' }" @click="tab = 'social'">{{ $t('channelLedger.tabSocial') }}</div>
          <div class="aq-seg-item" :class="{ active: tab === 'partner' }" @click="tab = 'partner'">{{ $t('channelLedger.tabPartner') }}</div>
        </div>
      </div>

      <!-- 关键词台账 -->
      <template v-if="tab === 'keywords'">
        <div class="aq-count">{{ $t('channelLedger.kwCount', { count: keywords.length }) }}</div>
        <EmptyState v-if="keywords.length === 0" icon="⌨" :title="$t('channelLedger.kwEmptyTitle')"
          :description="$t('channelLedger.kwEmptyDesc')" />
        <div v-else class="aq-grid">
          <div v-for="k in keywords" :key="k.id" class="aq-card" :data-tone="k.status === 'tracking' ? 'success' : 'neutral'">
            <div class="aq-card-head">
              <div class="aq-card-title">{{ k.keyword }}</div>
              <div class="aq-card-badges">
                <span class="badge" :class="k.channel === 'sem' ? 'badge-info' : 'badge-neutral'">{{ k.channel.toUpperCase() }}</span>
                <span class="badge" :class="k.status === 'tracking' ? 'badge-success' : 'badge-default'">{{ k.status === 'tracking' ? $t('channelLedger.statusTracking') : $t('channelLedger.statusPaused') }}</span>
              </div>
            </div>
            <div v-if="k.url" class="aq-card-sub">{{ k.url }}</div>
            <div class="aq-card-meta cols-3">
              <div class="aq-meta"><div class="aq-meta-label">{{ $t('channelLedger.metaRank') }}</div><div class="aq-meta-value">{{ k.position || '—' }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">{{ $t('channelLedger.metaMonthlySearch') }}</div><div class="aq-meta-value">{{ k.monthlySearch }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">{{ $t('channelLedger.metaCost') }}</div><div class="aq-meta-value">{{ k.cost }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">{{ $t('channelLedger.metaClicks') }}</div><div class="aq-meta-value">{{ k.clicks }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">{{ $t('channelLedger.metaFormLeads') }}</div><div class="aq-meta-value">{{ k.formLeads }}</div></div>
            </div>
            <div class="aq-card-foot">
              <div class="aq-card-info"></div>
              <div class="aq-card-actions">
                <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="openCreateKeyword(k)">{{ $t('common.edit') }}</button>
                <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="deleteKeyword(k)">✕</button>
              </div>
            </div>
          </div>
        </div>
      </template>

      <!-- 落地页 -->
      <template v-else-if="tab === 'landing'">
        <div class="aq-count">{{ $t('channelLedger.pageCount', { count: pages.length }) }}</div>
        <EmptyState v-if="pages.length === 0" icon="▤" :title="$t('channelLedger.pageEmptyTitle')"
          :description="$t('channelLedger.pageEmptyDesc')" />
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
              <div class="aq-meta"><div class="aq-meta-label">{{ $t('channelLedger.metaFormFields') }}</div><div class="aq-meta-value">{{ p.formFields || '—' }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">{{ $t('channelLedger.metaVisits') }}</div><div class="aq-meta-value">{{ p.visitCount }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">{{ $t('channelLedger.metaSubmits') }}</div><div class="aq-meta-value">{{ p.submitCount }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">{{ $t('channelLedger.metaLeads') }}</div><div class="aq-meta-value">{{ p.leadCount }}</div></div>
            </div>
            <div class="aq-card-foot">
              <div class="aq-card-info"></div>
              <div class="aq-card-actions">
                <button class="btn-ghost btn-sm btn-action" v-perm="'lead:edit'" @click="openSubmit(p)">{{ $t('channelLedger.btnSimulateForm') }}</button>
                <button class="btn-ghost btn-sm" @click="viewSubmissions(p)">{{ $t('channelLedger.btnSubmissions') }}</button>
                <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="openCreatePage(p)">{{ $t('common.edit') }}</button>
                <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="deletePage(p)">✕</button>
              </div>
            </div>
          </div>
        </div>
      </template>

      <!-- 社媒 -->
      <template v-else-if="tab === 'social'">
        <div class="aq-count">{{ $t('channelLedger.postCount', { count: posts.length }) }}</div>
        <EmptyState v-if="posts.length === 0" icon="✦" :title="$t('channelLedger.postEmptyTitle')"
          :description="$t('channelLedger.postEmptyDesc')" />
        <div v-else class="aq-grid">
          <div v-for="p in posts" :key="p.id" class="aq-card" data-tone="info">
            <div class="aq-card-head">
              <div class="aq-card-title">{{ p.title }}</div>
              <div class="aq-card-badges">
                <span class="badge badge-neutral">{{ platformLabel(p.platform) }}</span>
              </div>
            </div>
            <div v-if="p.publishUrl" class="aq-card-sub"><a :href="p.publishUrl" target="_blank" class="table-link">{{ $t('channelLedger.originalLink') }}</a></div>
            <div class="aq-card-meta cols-3">
              <div class="aq-meta"><div class="aq-meta-label">{{ $t('channelLedger.metaPublishTime') }}</div><div class="aq-meta-value">{{ p.publishAt || '—' }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">{{ $t('channelLedger.metaViews') }}</div><div class="aq-meta-value">{{ p.views }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">{{ $t('channelLedger.metaLikes') }}</div><div class="aq-meta-value">{{ p.likes }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">{{ $t('channelLedger.metaComments') }}</div><div class="aq-meta-value">{{ p.comments }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">{{ $t('channelLedger.metaLeads') }}</div><div class="aq-meta-value">{{ p.leadCount }}</div></div>
            </div>
            <div class="aq-card-foot">
              <div class="aq-card-info"></div>
              <div class="aq-card-actions">
                <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="openCreatePost(p)">{{ $t('common.edit') }}</button>
                <button class="btn-ghost btn-sm" v-perm="'lead:edit'" @click="deletePost(p)">✕</button>
              </div>
            </div>
          </div>
        </div>
      </template>

      <!-- 伙伴转介绍 -->
      <template v-else>
        <div class="aq-count">{{ $t('channelLedger.partnerCount', { count: partnerRows.length }) }}</div>
        <EmptyState v-if="partnerRows.length === 0" icon="⇄" :title="$t('channelLedger.partnerEmptyTitle')"
          :description="$t('channelLedger.partnerEmptyDesc')" />
        <div v-else class="aq-grid">
          <div v-for="p in partnerRows" :key="p.partnerId" class="aq-card" data-tone="primary">
            <div class="aq-card-head">
              <div class="aq-card-title">{{ p.partnerName }}</div>
              <div class="aq-card-badges">
                <span class="badge badge-neutral">{{ partnerTypeLabel(p.type) }}</span>
              </div>
            </div>
            <div class="aq-card-meta cols-3">
              <div class="aq-meta"><div class="aq-meta-label">{{ $t('channelLedger.metaReferralLeads') }}</div><div class="aq-meta-value">{{ p.referralLeads }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">{{ $t('channelLedger.metaConverted') }}</div><div class="aq-meta-value positive">{{ p.converted }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">{{ $t('channelLedger.metaRewardPending') }}</div><div class="aq-meta-value">{{ p.rewardPending.toFixed(2) }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">{{ $t('channelLedger.metaRewardPaid') }}</div><div class="aq-meta-value">{{ p.rewardPaid.toFixed(2) }}</div></div>
              <div class="aq-meta"><div class="aq-meta-label">{{ $t('channelLedger.metaCommissionSum') }}</div><div class="aq-meta-value">{{ p.commissionSum.toFixed(2) }}</div></div>
            </div>
          </div>
        </div>
      </template>
    </template>

    <!-- 关键词弹窗 -->
    <Teleport to="body">
      <div v-if="showKwModal" class="modal-overlay" @click.self="showKwModal = false">
        <div class="modal" style="width:560px;">
          <div class="modal-header"><h3>{{ editingKw ? $t('channelLedger.kwModalEdit') : $t('channelLedger.kwModalAdd') }}</h3><button class="btn-ghost btn-icon" @click="showKwModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('channelLedger.kwLabel') }}</label><input class="form-input" v-model="kwForm.keyword" /></div>
              <div class="form-group">
                <label class="form-label">{{ $t('channelLedger.channelLabel') }}</label>
                <select class="form-input" v-model="kwForm.channel"><option value="sem">SEM</option><option value="seo">SEO</option></select>
              </div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('channelLedger.rankLabel') }}</label><input class="form-input" type="number" v-model.number="kwForm.position" /></div>
              <div class="form-group"><label class="form-label">{{ $t('channelLedger.monthlySearchLabel') }}</label><input class="form-input" type="number" v-model.number="kwForm.monthlySearch" /></div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('channelLedger.costSemLabel') }}</label><input class="form-input" type="number" v-model.number="kwForm.cost" /></div>
              <div class="form-group"><label class="form-label">{{ $t('channelLedger.clicksLabel') }}</label><input class="form-input" type="number" v-model.number="kwForm.clicks" /></div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('channelLedger.formLeadsLabel') }}</label><input class="form-input" type="number" v-model.number="kwForm.formLeads" /></div>
              <div class="form-group"><label class="form-label">{{ $t('channelLedger.landingUrlLabel') }}</label><input class="form-input" v-model="kwForm.url" /></div>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showKwModal = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="saveKeyword" :disabled="!kwForm.keyword || saving">{{ saving ? '...' : $t('common.save') }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 落地页弹窗 -->
    <Teleport to="body">
      <div v-if="showPageModal" class="modal-overlay" @click.self="showPageModal = false">
        <div class="modal" style="width:520px;">
          <div class="modal-header"><h3>{{ editingPage ? $t('channelLedger.pageModalEdit') : $t('channelLedger.pageModalAdd') }}</h3><button class="btn-ghost btn-icon" @click="showPageModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-group"><label class="form-label">{{ $t('channelLedger.pageNameLabel') }}</label><input class="form-input" v-model="pageForm.name" /></div>
            <div class="form-group"><label class="form-label">{{ $t('channelLedger.urlLabel') }}</label><input class="form-input" v-model="pageForm.url" /></div>
            <div class="form-group"><label class="form-label">{{ $t('channelLedger.formFieldsLabel') }}</label><input class="form-input" v-model="pageForm.formFields" :placeholder="$t('channelLedger.formFieldsPlaceholder')" /></div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('channelLedger.visitCountLabel') }}</label><input class="form-input" type="number" v-model.number="pageForm.visitCount" /></div>
              <div class="form-group"><label class="form-label">{{ $t('channelLedger.submitCountLabel') }}</label><input class="form-input" type="number" v-model.number="pageForm.submitCount" /></div>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showPageModal = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="savePage" :disabled="!pageForm.name || saving">{{ saving ? '...' : $t('common.save') }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 社媒弹窗 -->
    <Teleport to="body">
      <div v-if="showPostModal" class="modal-overlay" @click.self="showPostModal = false">
        <div class="modal" style="width:560px;">
          <div class="modal-header"><h3>{{ editingPost ? $t('channelLedger.postModalEdit') : $t('channelLedger.postModalAdd') }}</h3><button class="btn-ghost btn-icon" @click="showPostModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('channelLedger.titleLabel') }}</label><input class="form-input" v-model="postForm.title" /></div>
              <div class="form-group">
                <label class="form-label">{{ $t('channelLedger.platformLabel') }}</label>
                <select class="form-input" v-model="postForm.platform">
                  <option value="wechat">{{ $t('channelLedger.platformWechat') }}</option><option value="weibo">{{ $t('channelLedger.platformWeibo') }}</option>
                  <option value="douyin">{{ $t('channelLedger.platformDouyin') }}</option><option value="xiaohongshu">{{ $t('channelLedger.platformXiaohongshu') }}</option><option value="zhihu">{{ $t('channelLedger.platformZhihu') }}</option>
                </select>
              </div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('channelLedger.publishTimeLabel') }}</label><input class="form-input" type="date" v-model="postForm.publishAt" /></div>
              <div class="form-group"><label class="form-label">{{ $t('channelLedger.originalLinkLabel') }}</label><input class="form-input" v-model="postForm.publishUrl" /></div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('channelLedger.viewsLabel') }}</label><input class="form-input" type="number" v-model.number="postForm.views" /></div>
              <div class="form-group"><label class="form-label">{{ $t('channelLedger.likesLabel') }}</label><input class="form-input" type="number" v-model.number="postForm.likes" /></div>
              <div class="form-group"><label class="form-label">{{ $t('channelLedger.commentsLabel') }}</label><input class="form-input" type="number" v-model.number="postForm.comments" /></div>
              <div class="form-group"><label class="form-label">{{ $t('channelLedger.leadCountLabel') }}</label><input class="form-input" type="number" v-model.number="postForm.leadCount" /></div>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showPostModal = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="savePost" :disabled="!postForm.title || saving">{{ saving ? '...' : $t('common.save') }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 模拟表单提交弹窗 -->
    <Teleport to="body">
      <div v-if="showSubmitModal" class="modal-overlay" @click.self="showSubmitModal = false">
        <div class="modal" style="width:480px;">
          <div class="modal-header"><h3>{{ $t('channelLedger.submitModalTitle', { name: currentPage?.name }) }}</h3><button class="btn-ghost btn-icon" @click="showSubmitModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-group"><label class="form-label">{{ $t('channelLedger.companyNameLabel') }}</label><input class="form-input" v-model="submitForm.companyName" /></div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('channelLedger.contactNameLabel') }}</label><input class="form-input" v-model="submitForm.contactName" /></div>
              <div class="form-group"><label class="form-label">{{ $t('channelLedger.phoneLabel') }}</label><input class="form-input" v-model="submitForm.phone" /></div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('channelLedger.emailLabel') }}</label><input class="form-input" v-model="submitForm.email" /></div>
              <div class="form-group"><label class="form-label">{{ $t('channelLedger.utmSourceLabel') }}</label><input class="form-input" v-model="submitForm.utmSource" :placeholder="$t('channelLedger.utmSourcePlaceholder')" /></div>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showSubmitModal = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="saveSubmit" :disabled="!submitForm.companyName || saving">{{ saving ? '...' : $t('channelLedger.metaSubmits') }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 提交记录弹窗 -->
    <Teleport to="body">
      <div v-if="showSubmissions" class="modal-overlay" @click.self="showSubmissions = false">
        <div class="modal" style="width:760px;">
          <div class="modal-header"><h3>{{ $t('channelLedger.submissionsTitle', { name: currentPage?.name }) }}</h3><button class="btn-ghost btn-icon" @click="showSubmissions = false">✕</button></div>
          <div class="modal-body" style="max-height:60vh;overflow:auto;">
            <table class="table">
              <thead><tr><th>{{ $t('channelLedger.thCompany') }}</th><th>{{ $t('channelLedger.thContact') }}</th><th>{{ $t('channelLedger.thPhoneEmail') }}</th><th>{{ $t('channelLedger.thUtm') }}</th><th>{{ $t('channelLedger.thLead') }}</th><th>{{ $t('channelLedger.thTime') }}</th></tr></thead>
              <tbody>
                <tr v-if="submissions.length === 0"><td colspan="6" style="text-align:center;padding:24px;color:var(--text-tertiary)">{{ $t('channelLedger.noSubmissions') }}</td></tr>
                <tr v-for="s in submissions" :key="s.id">
                  <td>{{ s.companyName }}</td>
                  <td>{{ s.contactName || '—' }}</td>
                  <td>{{ s.phone || '—' }}<div v-if="s.email" style="font-size:12px;color:var(--text-tertiary)">{{ s.email }}</div></td>
                  <td>{{ s.utmSource || '—' }}</td>
                  <td>
                    <router-link v-if="s.convertedLeadId" class="table-link" :to="`/leads/${s.convertedLeadId}`">{{ $t('channelLedger.convertedLead') }}</router-link>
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
import { useI18n } from 'vue-i18n'
import { api } from '@/stores/app'
import { useToast } from '@/composables/useToast'

const { t } = useI18n()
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
    { label: t('channelLedger.statSemTotalCost'), value: kw.totalCost || 0, unit: t('channelLedger.unitYuan'), tone: 'danger' },
    { label: t('channelLedger.statClickToLead'), value: `${kw.totalClicks || 0} → ${kw.totalLeads || 0}`, hint: t('channelLedger.statConversionHint', { rate: kw.totalClicks ? Math.round((kw.totalLeads || 0) / kw.totalClicks * 1000) / 10 : 0 }) },
    { label: t('channelLedger.statCostPerLead'), value: cpl, unit: t('channelLedger.unitYuan'), hint: cpl && cpl <= 200 ? t('channelLedger.hintCostHealthy') : t('channelLedger.hintMonitorEfficiency'), hintTone: cpl && cpl <= 200 ? 'up' : 'down', tone: 'accent' },
    { label: t('channelLedger.statChannelAssets'), value: t('channelLedger.statAssetsValue', { kw: keywords.value.length, pg: pages.value.length }), hint: t('channelLedger.statAssetsHint', { posts: posts.value.length, partners: partnerRows.value.length }), tone: 'primary' },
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

const platformLabel = (p) => ({
  wechat: t('channelLedger.platformWechat'),
  weibo: t('channelLedger.platformWeibo'),
  douyin: t('channelLedger.platformDouyin'),
  xiaohongshu: t('channelLedger.platformXiaohongshu'),
  zhihu: t('channelLedger.platformZhihu'),
}[p] || p)
const partnerTypeLabel = (type) => ({
  integrator: t('channelLedger.typeIntegrator'),
  isv: t('channelLedger.typeIsv'),
  channel: t('channelLedger.typeChannel'),
}[type] || type)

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
  } catch (e) { toast.error(t('channelLedger.loadFailed')) } finally { loading.value = false }
}
onMounted(load)

function openCreate() {
  if (tab.value === 'keywords') openCreateKeyword(null)
  else if (tab.value === 'landing') openCreatePage(null)
  else if (tab.value === 'social') openCreatePost(null)
  else toast.success(t('channelLedger.readOnlyPartner'))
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
    toast.success(t('channelLedger.kwSaved'))
    showKwModal.value = false
    await load()
  } catch (e) { toast.error(e.response?.data?.message || t('channelLedger.saveFailed')) } finally { saving.value = false }
}
async function deleteKeyword(k) {
  if (!confirm(t('channelLedger.confirmDeleteKw', { name: k.keyword }))) return
  try { await api.delete(`/seo-keywords/${k.id}`); toast.success(t('channelLedger.deleted')); await load() }
  catch (e) { toast.error(t('channelLedger.deleteFailed')) }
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
    toast.success(t('channelLedger.pageSaved'))
    showPageModal.value = false
    await load()
  } catch (e) { toast.error(e.response?.data?.message || t('channelLedger.saveFailed')) } finally { saving.value = false }
}
async function deletePage(p) {
  if (!confirm(t('channelLedger.confirmDeletePage', { name: p.name }))) return
  try { await api.delete(`/landing-pages/${p.id}`); toast.success(t('channelLedger.deleted')); await load() }
  catch (e) { toast.error(t('channelLedger.deleteFailed')) }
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
    toast.success(r.converted ? t('channelLedger.submitSuccessConverted') : (r.message || t('channelLedger.submitSuccess')))
    showSubmitModal.value = false
    await load()
  } catch (e) { toast.error(e.response?.data?.message || t('channelLedger.submitFailed')) } finally { saving.value = false }
}
async function viewSubmissions(p) {
  currentPage.value = p
  showSubmissions.value = true
  try {
    const res = await api.get(`/landing-pages/${p.id}/submissions`)
    submissions.value = res.data?.data || []
  } catch (e) { toast.error(t('channelLedger.loadSubmissionsFailed')) }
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
    toast.success(t('channelLedger.postSaved'))
    showPostModal.value = false
    await load()
  } catch (e) { toast.error(e.response?.data?.message || t('channelLedger.saveFailed')) } finally { saving.value = false }
}
async function deletePost(p) {
  if (!confirm(t('channelLedger.confirmDeletePost', { title: p.title }))) return
  try { await api.delete(`/social-posts/${p.id}`); toast.success(t('channelLedger.deleted')); await load() }
  catch (e) { toast.error(t('channelLedger.deleteFailed')) }
}
</script>
