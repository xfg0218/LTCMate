<template>
  <div class="exec-page">
    <!-- 头部:问候 + 数据时间 -->
    <div class="exec-header">
      <div>
        <h1 class="exec-title">{{ greeting }},{{ appStore.userName }}</h1>
        <p class="exec-sub">{{ periodLabel }} · {{ $t('workbench.exec.dashboard') }} · {{ $t('workbench.exec.dataAsOf') }} {{ refreshedAt || '—' }}</p>
      </div>
      <button class="btn btn-outline btn-sm" :disabled="loading" @click="loadAll">
        {{ loading ? $t('workbench.exec.refreshing') : $t('workbench.exec.refresh') }}
      </button>
    </div>

    <!-- 加载骨架 -->
    <div v-if="loading" class="exec-skeleton">
      <div v-for="i in 5" :key="i" class="exec-skel-row"></div>
    </div>

    <template v-else>
      <!-- L1 核心 KPI 带 -->
      <div class="exec-kpis">
        <div class="exec-kpi">
          <div class="exec-kpi-label">{{ $t('workbench.exec.monthlyRevenue') }}</div>
          <div class="exec-kpi-value">{{ fmtMoney(kpi.monthlyRevenue) }}</div>
          <div class="exec-kpi-foot" :class="yoy >= 0 ? 'up' : 'down'">
            <span>{{ yoy >= 0 ? '▲' : '▼' }} {{ $t('workbench.exec.yoy', { n: Math.abs(yoy) }) }}</span><span>{{ $t('workbench.exec.quarterly', { v: fmtMoney(kpi.quarterlyRevenue) }) }}</span>
          </div>
          <div class="exec-kpi-spark" aria-hidden="true"><i v-for="(v, i) in sparkOf(trend)" :key="i" :style="{ height: v + '%' }"></i></div>
        </div>
        <div class="exec-kpi accent">
          <div class="exec-kpi-label">{{ $t('workbench.exec.pipelineInHand') }}</div>
          <div class="exec-kpi-value">{{ fmtMoney(insights.totalPipeline || 0) }}</div>
          <div class="exec-kpi-foot"><span>{{ $t('workbench.exec.activeOppsCount', { n: insights.activeOpps || 0 }) }}</span><span>{{ $t('workbench.exec.winRatePct', { n: insights.winRate || 0 }) }}</span></div>
        </div>
        <div class="exec-kpi">
          <div class="exec-kpi-label">{{ $t('workbench.exec.totalRevenue') }}</div>
          <div class="exec-kpi-value">{{ fmtMoney(kpi.totalRevenue) }}</div>
          <div class="exec-kpi-foot"><span>{{ $t('workbench.exec.avgDeal', { v: fmtMoney(insights.avgDealSize || 0) }) }}</span><span>{{ $t('workbench.exec.avgCycle', { n: insights.avgCycle || 0 }) }}</span></div>
        </div>
        <div class="exec-kpi" :class="overdueAmount > 0 ? 'danger' : ''">
          <div class="exec-kpi-label">{{ $t('workbench.exec.overdueReceivable') }}</div>
          <div class="exec-kpi-value">{{ fmtMoney(overdueAmount) }}</div>
          <div class="exec-kpi-foot" :class="overdueCount > 0 ? 'down' : ''">
            <span>{{ $t('workbench.exec.overdueCount', { n: overdueCount }) }}</span><span>{{ $t('workbench.exec.upcomingCount', { n: upcomingCount }) }}</span>
          </div>
        </div>
        <div class="exec-kpi">
          <div class="exec-kpi-label">{{ $t('workbench.exec.businessOverview') }}</div>
          <div class="exec-kpi-foot col">
            <span><b>{{ kpi.customerCount }}</b> {{ $t('workbench.exec.customers') }} · <b>{{ kpi.activeProjects }}</b> {{ $t('workbench.exec.activeProjects') }}</span>
            <span>{{ $t('workbench.exec.yearWonLost', { won: insights.wonCount || 0, lost: insights.lostCount || 0 }) }}</span>
          </div>
        </div>
      </div>

      <!-- L2 漏斗 + 趋势 -->
      <div class="exec-row exec-row-2">
        <section class="exec-card">
          <header class="exec-card-h"><h2>{{ $t('workbench.exec.funnelTitle') }}</h2><span class="exec-chip">{{ $t('workbench.exec.funnelChip') }}</span></header>
          <div class="exec-funnel">
            <div v-for="s in funnel" :key="s.key" class="exec-funnel-item">
              <span class="exec-funnel-name">{{ stageName(s.key) }}</span>
              <div class="exec-funnel-bar">
                <div class="exec-funnel-fill" :class="s.key === 'closed_won' ? 'won' : ''" :style="{ width: funnelWidth(s) }"></div>
              </div>
              <span class="exec-funnel-meta">{{ s.count }} · {{ fmtMoney(s.amount, true) }}</span>
            </div>
            <p v-if="!funnel.length" class="exec-empty">{{ $t('workbench.exec.noFunnelData') }}</p>
          </div>
        </section>

        <section class="exec-card">
          <header class="exec-card-h"><h2>{{ $t('workbench.exec.trendTitle') }}</h2></header>
          <div class="exec-trend" aria-hidden="true">
            <div class="exec-trend-bars">
              <div v-for="m in trend" :key="m.month" class="exec-trend-col" :title="`${m.month} · ¥${fmtNum(m.amount)}`">
                <div class="exec-trend-bar" :style="{ height: trendHeight(m.amount) }"></div>
                <span class="exec-trend-m">{{ $t('workbench.exec.monthLabel', { m: m.month?.slice(5) }) }}</span>
              </div>
            </div>
            <p v-if="!trend.length" class="exec-empty">{{ $t('workbench.exec.noTrendData') }}</p>
          </div>
        </section>
      </div>

      <!-- L3 决策收件箱 + 风险雷达 -->
      <div class="exec-row exec-row-2">
        <section class="exec-card">
          <header class="exec-card-h">
            <h2>{{ $t('workbench.exec.pendingDecisions') }}</h2>
            <span class="exec-chip" :class="pendingApprovals.length ? 'hot' : ''">{{ $t('workbench.exec.pendingCount', { n: pendingApprovals.length }) }}</span>
          </header>
          <ul class="exec-approve">
            <li v-for="a in pendingApprovals.slice(0, 6)" :key="a.id">
              <router-link :to="`/approvals`" class="exec-approve-link">
                <span class="exec-approve-dot" :class="a.type"></span>
                <div class="exec-approve-body">
                  <strong>{{ a.title }}</strong>
                  <span>{{ a.applicantName || '—' }} · {{ approvalTypeLabel(a.type) }}</span>
                </div>
                <span class="exec-approve-go">→</span>
              </router-link>
            </li>
            <li v-if="!pendingApprovals.length" class="exec-empty">{{ $t('workbench.exec.noApprovals') }}</li>
          </ul>
        </section>

        <section class="exec-card">
          <header class="exec-card-h">
            <h2>{{ $t('workbench.exec.riskRadar') }}</h2>
            <span class="exec-chip" :class="arAlerts.length ? 'hot' : ''">{{ $t('workbench.exec.alertCount', { n: arAlerts.length }) }}</span>
          </header>
          <ul class="exec-risk">
            <li v-for="r in arAlerts.slice(0, 6)" :key="r.id">
              <span class="exec-risk-tag" :class="r.level">{{ r.type === 'upcoming' ? $t('workbench.exec.upcoming') : $t('workbench.exec.overdue') }}</span>
              <div class="exec-risk-body">
                <strong>{{ fmtMoney(r.amount) }} <em class="exec-risk-days">{{ r.type === 'upcoming' ? $t('workbench.exec.dueInDays', { n: r.daysUntilDue }) : $t('workbench.exec.overdueDays', { n: r.daysOverdue || '?' }) }}</em></strong>
                <span>{{ r.message }}</span>
              </div>
            </li>
            <li v-if="!arAlerts.length" class="exec-empty">{{ $t('workbench.exec.noArAlerts') }}</li>
          </ul>
        </section>
      </div>

      <!-- L4 本月签约 + 团队排行 -->
      <div class="exec-row exec-row-2">
        <section class="exec-card">
          <header class="exec-card-h"><h2>{{ $t('workbench.exec.monthContracts') }}</h2><span class="exec-chip">{{ $t('workbench.exec.contractCount', { n: recentContracts.length }) }}</span></header>
          <table class="exec-table">
            <thead><tr><th>{{ $t('workbench.exec.colContract') }}</th><th>{{ $t('workbench.exec.colCustomer') }}</th><th class="num">{{ $t('workbench.exec.colAmount') }}</th><th>{{ $t('workbench.exec.colSignDate') }}</th></tr></thead>
            <tbody>
              <tr v-for="c in recentContracts" :key="c.id">
                <td class="exec-td-strong">{{ c.name }}</td>
                <td>{{ c.customerName }}</td>
                <td class="num">{{ fmtMoney(c.amount) }}</td>
                <td class="muted">{{ c.signDate }}</td>
              </tr>
              <tr v-if="!recentContracts.length"><td colspan="4" class="exec-empty">{{ $t('workbench.exec.noContracts') }}</td></tr>
            </tbody>
          </table>
        </section>

        <section class="exec-card">
          <header class="exec-card-h"><h2>{{ $t('workbench.exec.teamRank') }}</h2></header>
          <ul class="exec-rank">
            <li v-for="(r, i) in leaderboard.slice(0, 8)" :key="r.name">
              <span class="exec-rank-no" :class="i < 3 ? 'top' : ''">{{ i + 1 }}</span>
              <span class="exec-rank-name">{{ r.name }}</span>
              <div class="exec-rank-bar"><div class="exec-rank-fill" :style="{ width: rankWidth(r) }"></div></div>
              <span class="exec-rank-val">{{ fmtMoney(r.amount, true) }}</span>
            </li>
            <li v-if="!leaderboard.length" class="exec-empty">{{ $t('workbench.exec.noRankData') }}</li>
          </ul>
        </section>
      </div>
    </template>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useI18n } from 'vue-i18n'
import { useAppStore, api } from '@/stores/app'

const { t, locale } = useI18n()
const appStore = useAppStore()

const loading = ref(true)
const kpi = ref({})
const insights = ref({})
const arAlerts = ref([])
const pendingApprovals = ref([])
const refreshedAt = ref('')

const stageLabels = computed(() => ({
  discovery: t('workbench.exec.stageDiscovery'), qualification: t('workbench.exec.stageQualification'), proposal: t('workbench.exec.stageProposal'), negotiation: t('workbench.exec.stageNegotiation'), closed_won: t('workbench.exec.stageWon'), closed_lost: t('workbench.exec.stageLost')
}))
const typeLabels = computed(() => ({ contract_sign: t('workbench.exec.typeContractSign'), quotation_approve: t('workbench.exec.typeQuotationApprove'), order_confirm: t('workbench.exec.typeOrderConfirm'), invoice_issue: t('workbench.exec.typeInvoiceIssue'), bid_decision: t('workbench.exec.typeBidDecision'), custom: t('workbench.exec.typeCustom') }))

const funnel = computed(() => insights.value.funnel || [])
const trend = computed(() => (insights.value.revenueTrend || []).slice(-6))
const recentContracts = computed(() => kpi.value.recentContracts || [])
const leaderboard = computed(() => insights.value.repLeaderboard || [])
const yoy = computed(() => Number(kpi.value.yoyGrowth || 0).toFixed(1))
const overdueAmount = computed(() => arAlerts.value.filter(a => a.type !== 'upcoming').reduce((s, a) => s + (a.amount || 0), 0))
const overdueCount = computed(() => arAlerts.value.filter(a => a.type !== 'upcoming').length)
const upcomingCount = computed(() => arAlerts.value.filter(a => a.type === 'upcoming').length)
const greeting = computed(() => { const h = new Date().getHours(); return h < 12 ? t('workbench.exec.goodMorning') : h < 18 ? t('workbench.exec.goodAfternoon') : t('workbench.exec.goodEvening') })
const periodLabel = computed(() => { const d = new Date(); return t('workbench.exec.periodLabel', { y: d.getFullYear(), m: d.getMonth() + 1, w: Math.ceil(d.getDate() / 7) }) })

async function loadAll() {
  loading.value = true
  // 兼容两种响应:response.OK 信封 {code,message,data} 与直出对象(如 /reports/dashboard)
  const unwrap = r => { const d = r?.data; return d && typeof d === 'object' && 'data' in d && d.data !== undefined ? d.data : d }
  const jobs = [
    api.get('/reports/dashboard').then(r => { kpi.value = unwrap(r) || {} }).catch(() => { kpi.value = {} }),
    api.get('/insights').then(r => { insights.value = unwrap(r) || {} }).catch(() => { insights.value = {} }),
    api.get('/ar/alerts').then(r => { const d = unwrap(r); arAlerts.value = Array.isArray(d) ? d : (d?.items || []) }).catch(() => { arAlerts.value = [] }),
    api.get('/approvals?status=pending').then(r => { const d = unwrap(r); pendingApprovals.value = Array.isArray(d) ? d : (d?.items || []) }).catch(() => { pendingApprovals.value = [] }),
  ]
  await Promise.allSettled(jobs)
  refreshedAt.value = new Date().toLocaleTimeString('zh-CN', { hour: '2-digit', minute: '2-digit' })
  loading.value = false
}
onMounted(loadAll)

function fmtNum(n) { return Number(n || 0).toLocaleString() }
function fmtMoney(n, compact = false) {
  const v = Number(n || 0)
  if (compact || v >= 10000) {
    return String(locale.value).startsWith('zh')
      ? (v / 10000).toFixed(1).replace(/\.0$/, '') + ' ' + t('workbench.exec.unitWan')
      : (v / 1000).toFixed(0) + 'K'
  }
  return '¥' + v.toLocaleString()
}
function stageName(k) { return stageLabels.value[k] || k }
function approvalTypeLabel(type) { return typeLabels.value[type] || type || t('workbench.exec.typeGeneral') }
function funnelWidth(s) { const max = Math.max(1, ...funnel.value.map(f => f.amount || f.count || 0)); return Math.max(4, ((s.amount || s.count || 0) / max) * 100) + '%' }
function trendHeight(v) { const max = Math.max(1, ...trend.value.map(m => m.amount || 0)); return Math.max(6, ((v || 0) / max) * 100) + '%' }
function rankWidth(r) { const max = Math.max(1, ...leaderboard.value.map(x => x.amount || 0)); return Math.max(4, ((r.amount || 0) / max) * 100) + '%' }
function sparkOf(list) {
  const vals = (list || []).map(m => m.amount || 0); const max = Math.max(1, ...vals)
  return vals.length ? vals.map(v => Math.max(8, (v / max) * 100)) : [8, 8, 8]
}
</script>

<style scoped>
.exec-page { display: flex; flex-direction: column; gap: var(--sp-5, 20px); }
.exec-header { display: flex; justify-content: space-between; align-items: flex-start; gap: var(--sp-4); }
.exec-title { font-family: var(--font-display); font-size: 22px; font-weight: 700; color: var(--ink); margin: 0; }
.exec-sub { font-size: 13px; color: var(--text-secondary); margin: 4px 0 0; }

/* 骨架 */
.exec-skeleton { display: flex; flex-direction: column; gap: 12px; }
.exec-skel-row { height: 92px; border-radius: var(--radius-md, 10px); background: linear-gradient(90deg, var(--surface-hover) 25%, var(--surface-2) 50%, var(--surface-hover) 75%); background-size: 200% 100%; animation: execShimmer 1.2s infinite; }
@keyframes execShimmer { to { background-position: -200% 0; } }

/* KPI 带 */
.exec-kpis { display: grid; grid-template-columns: repeat(5, 1fr); gap: var(--sp-4); }
.exec-kpi { position: relative; overflow: hidden; background: var(--surface); border: 1px solid var(--border); border-radius: var(--radius-md, 10px); padding: 16px 18px; }
.exec-kpi.accent { border-color: rgba(14,124,102,.35); background: linear-gradient(150deg, #f2faf7, var(--surface)); }
.exec-kpi.danger { border-color: rgba(204,63,65,.4); background: linear-gradient(150deg, #fdf4f4, var(--surface)); }
.exec-kpi-label { font-size: 12px; color: var(--text-secondary); letter-spacing: .02em; }
.exec-kpi-value { font-family: var(--font-display); font-size: 26px; font-weight: 700; color: var(--ink); margin: 6px 0 8px; font-variant-numeric: tabular-nums; }
.exec-kpi-foot { display: flex; gap: 12px; font-size: 12px; color: var(--text-secondary); }
.exec-kpi-foot.col { flex-direction: column; gap: 4px; margin-top: 10px; }
.exec-kpi-foot b { color: var(--ink); }
.exec-kpi-foot.up { color: #0a7d55; } .exec-kpi-foot.down { color: #c03f41; }
.exec-kpi-spark { position: absolute; right: 14px; bottom: 14px; display: flex; gap: 3px; align-items: flex-end; height: 26px; }
.exec-kpi-spark i { width: 5px; background: rgba(14,124,102,.4); border-radius: 2px; min-height: 3px; }

/* 行布局 */
.exec-row-2 { display: grid; grid-template-columns: 1fr 1fr; gap: var(--sp-4); }
.exec-card { background: var(--surface); border: 1px solid var(--border); border-radius: var(--radius-md, 10px); }
.exec-card-h { display: flex; justify-content: space-between; align-items: center; padding: 14px 18px 0; }
.exec-card-h h2 { font-size: 14px; font-weight: 600; color: var(--ink); margin: 0; }
.exec-chip { font-size: 11px; color: var(--text-secondary); background: var(--surface-2); border: 1px solid var(--border); border-radius: 999px; padding: 2px 10px; }
.exec-chip.hot { color: #a93234; background: #fdf1f1; border-color: rgba(204,63,65,.3); }

/* 漏斗 */
.exec-funnel { padding: 14px 18px 16px; display: flex; flex-direction: column; gap: 10px; }
.exec-funnel-item { display: grid; grid-template-columns: 64px 1fr 110px; gap: 10px; align-items: center; }
.exec-funnel-name { font-size: 12px; color: var(--text-secondary); }
.exec-funnel-bar { height: 14px; background: var(--surface-2); border-radius: 4px; overflow: hidden; }
.exec-funnel-fill { height: 100%; border-radius: 4px; background: linear-gradient(90deg, #0e7c66, #14a087); }
.exec-funnel-fill.won { background: linear-gradient(90deg, #c98f2b, #e8b04b); }
.exec-funnel-meta { font-size: 12px; color: var(--ink); text-align: right; font-variant-numeric: tabular-nums; }

/* 趋势 */
.exec-trend { padding: 14px 18px 16px; }
.exec-trend-bars { display: flex; align-items: flex-end; gap: 14px; height: 140px; }
.exec-trend-col { flex: 1; display: flex; flex-direction: column; align-items: center; justify-content: flex-end; height: 100%; gap: 6px; }
.exec-trend-bar { width: 100%; max-width: 46px; border-radius: 6px 6px 2px 2px; background: linear-gradient(180deg, #14a087, #0e7c66); }
.exec-trend-m { font-size: 11px; color: var(--text-tertiary); }

/* 待审批 */
.exec-approve { list-style: none; margin: 0; padding: 10px 12px 14px; }
.exec-approve li { border-radius: var(--radius-sm, 8px); }
.exec-approve li:not(.exec-empty):hover { background: var(--surface-2); }
.exec-approve-link { display: flex; align-items: center; gap: 10px; padding: 8px 8px; text-decoration: none; color: inherit; }
.exec-approve-dot { flex: none; width: 8px; height: 8px; border-radius: 50%; background: var(--primary); }
.exec-approve-dot.contract_sign, .exec-approve-dot.order_confirm { background: #c98f2b; }
.exec-approve-dot.quotation_approve, .exec-approve-dot.invoice_issue { background: #4a6fa5; }
.exec-approve-body { flex: 1; min-width: 0; }
.exec-approve-body strong { display: block; font-size: 13px; color: var(--ink); white-space: nowrap; overflow: hidden; text-overflow: ellipsis; }
.exec-approve-body span { font-size: 12px; color: var(--text-tertiary); }
.exec-approve-go { color: var(--text-tertiary); }

/* 风险雷达 */
.exec-risk { list-style: none; margin: 0; padding: 10px 12px 14px; display: flex; flex-direction: column; gap: 8px; }
.exec-risk li { display: flex; gap: 10px; align-items: flex-start; padding: 6px 8px; border-radius: var(--radius-sm, 8px); }
.exec-risk li:not(.exec-empty):hover { background: var(--surface-2); }
.exec-risk-tag { flex: none; font-size: 11px; padding: 2px 8px; border-radius: 999px; margin-top: 2px; }
.exec-risk-tag.danger { color: #a93234; background: #fdf1f1; }
.exec-risk-tag.critical { color: #fff; background: #c03f41; }
.exec-risk-tag.warning { color: #8a6116; background: #faf0dc; }
.exec-risk-body strong { display: block; font-size: 13px; color: var(--ink); font-variant-numeric: tabular-nums; }
.exec-risk-days { font-style: normal; font-size: 12px; color: var(--text-secondary); font-weight: 400; margin-left: 6px; }
.exec-risk-body span { font-size: 12px; color: var(--text-tertiary); }

/* 表格 */
.exec-table { width: 100%; border-collapse: collapse; padding: 0 18px 16px; }
.exec-table th { text-align: left; font-size: 12px; font-weight: 500; color: var(--text-tertiary); padding: 10px 18px 6px; border-bottom: 1px solid var(--border); }
.exec-table td { font-size: 13px; padding: 9px 18px; border-bottom: 1px solid var(--border); color: var(--ink); }
.exec-table tr:last-child td { border-bottom: none; }
.exec-td-strong { font-weight: 500; max-width: 220px; overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.num { text-align: right; font-variant-numeric: tabular-nums; }
.muted { color: var(--text-tertiary); }

/* 排行 */
.exec-rank { list-style: none; margin: 0; padding: 12px 18px 16px; display: flex; flex-direction: column; gap: 9px; }
.exec-rank li { display: grid; grid-template-columns: 22px 64px 1fr 70px; gap: 10px; align-items: center; }
.exec-rank-no { font-family: var(--font-display); font-size: 13px; color: var(--text-tertiary); text-align: center; }
.exec-rank-no.top { color: #c98f2b; font-weight: 700; }
.exec-rank-name { font-size: 13px; color: var(--ink); overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
.exec-rank-bar { height: 10px; background: var(--surface-2); border-radius: 5px; overflow: hidden; }
.exec-rank-fill { height: 100%; border-radius: 5px; background: linear-gradient(90deg, #0a5f4e, #0e7c66); }
.exec-rank-val { font-size: 12px; color: var(--ink); text-align: right; font-variant-numeric: tabular-nums; }

.exec-empty { font-size: 13px; color: var(--text-tertiary); text-align: center; padding: 18px; list-style: none; width: 100%; }

/* 响应式 */
@media (max-width: 1100px) { .exec-kpis { grid-template-columns: repeat(3, 1fr); } }
@media (max-width: 800px) {
  .exec-kpis { grid-template-columns: 1fr 1fr; }
  .exec-row-2 { grid-template-columns: 1fr; }
}
</style>
