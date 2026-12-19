<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ $t('renewal.title') }}</h1>
        <p class="page-subtitle">{{ $t('renewal.ui.subtitle') }}</p>
      </div>
      <div class="page-actions">
        <button class="btn btn-outline" @click="$router.push('/renewals/pipeline')">{{ $t('renewal.ui.pipeline') }}</button>
        <button v-if="tab === 'renewal'" v-perm="'renewal:create'" class="btn btn-primary" @click="openCreate">+ {{ $t('renewal.ui.newRenewal') }}</button>
        <button v-if="tab === 'upsell'" class="btn btn-primary" @click="openGenericModal('upsell')">+ {{ $t('renewal.ui.newUpsell') }}</button>
        <button v-if="tab === 'crosssell'" class="btn btn-primary" @click="openGenericModal('crosssell')">+ {{ $t('renewal.ui.newCrossSell') }}</button>
        <button v-if="tab === 'wallet'" class="btn btn-primary" @click="openGenericModal('wallet')">+ {{ $t('renewal.ui.newWallet') }}</button>
        <button v-if="tab === 'expansion'" class="btn btn-primary" @click="openGenericModal('expansion')">+ {{ $t('renewal.ui.newExpansion') }}</button>
      </div>
    </div>

    <div class="tab-bar">
      <div class="tab-item" :class="{ active: tab === 'alerts' }" @click="switchTab('alerts')">{{ $t('renewal.ui.alerts') }}</div>
      <div class="tab-item" :class="{ active: tab === 'renewal' }" @click="switchTab('renewal')">{{ $t('renewal.tabRenewals') }}</div>
      <div class="tab-item" :class="{ active: tab === 'upsell' }" @click="switchTab('upsell')">{{ $t('renewal.tabUpsell') }}</div>
      <div class="tab-item" :class="{ active: tab === 'crosssell' }" @click="switchTab('crosssell')">{{ $t('renewal.tabCrossSell') }}</div>
      <div class="tab-item" :class="{ active: tab === 'wallet' }" @click="switchTab('wallet')">{{ $t('renewal.tabWalletShare') }}</div>
      <div class="tab-item" :class="{ active: tab === 'expansion' }" @click="switchTab('expansion')">{{ $t('renewal.ui.expansion') }}</div>
      <div class="tab-item" :class="{ active: tab === 'stats' }" @click="switchTab('stats')">{{ $t('renewal.ui.statistics') }}</div>
    </div>

    <div v-if="loading" style="text-align:center;padding:40px;color:var(--text-tertiary)">{{ $t('common.loading') }}</div>

    <!-- Alerts Tab -->
    <template v-if="tab === 'alerts' && !loading">
      <div class="contract-summary">
        <div class="stat-card danger"><div class="stat-label">{{ $t('renewal.ui.expiring30') }}</div><div class="stat-value">{{ rstats.expiring?.['30d'] || 0 }}</div></div>
        <div class="stat-card warning"><div class="stat-label">{{ $t('renewal.ui.expiring60') }}</div><div class="stat-value">{{ rstats.expiring?.['60d'] || 0 }}</div></div>
        <div class="stat-card info"><div class="stat-label">{{ $t('renewal.ui.expiring90') }}</div><div class="stat-value">{{ rstats.expiring?.['90d'] || 0 }}</div></div>
        <div class="stat-card accent"><div class="stat-label">{{ $t('renewal.ui.renewalRate') }}</div><div class="stat-value">{{ rstats.renewalRate || '0.0' }}%</div></div>
        <div class="stat-card"><div class="stat-label">{{ $t('renewal.ui.wonAmount') }}</div><div class="stat-value">¥{{ Math.round(rstats.wonAmount || 0).toLocaleString() }}</div></div>
      </div>
      <div class="table-wrap">
        <table class="table">
          <thead><tr><th>{{ $t('renewal.contract') }}</th><th>{{ $t('renewal.customer') }}</th><th>{{ $t('renewal.ui.expiryDate') }}</th><th>{{ $t('renewal.ui.remaining') }}</th><th>{{ $t('renewal.ui.amount') }}</th><th>{{ $t('renewal.ui.healthScore') }}</th><th>{{ $t('renewal.ui.churnRisk') }}</th><th>{{ $t('renewal.ui.progress') }}</th></tr></thead>
          <tbody>
            <tr v-for="a in alerts" :key="a.contractId">
              <td>{{ a.contractName }}</td>
              <td>{{ a.customerName || '-' }}</td>
              <td :class="{ 'text-danger': a.daysLeft <= 30 }">{{ a.endDate }}</td>
              <td><span class="badge" :class="a.daysLeft < 0 ? 'badge-danger' : a.daysLeft <= 30 ? 'badge-warning' : 'badge-info'">{{ a.daysLeft < 0 ? $t('renewal.ui.expired') : $t('renewal.ui.daysLeft', { count: a.daysLeft }) }}</span></td>
              <td style="font-weight:600">¥{{ (a.amount || 0).toLocaleString() }}</td>
              <td>{{ a.healthScore }}</td>
              <td><span class="badge" :class="a.churnRisk === 'red' ? 'badge-danger' : a.churnRisk === 'yellow' ? 'badge-warning' : 'badge-success'">{{ { none: $t('renewal.ui.none'), yellow: $t('renewal.ui.yellow'), red: $t('renewal.ui.red') }[a.churnRisk] || a.churnRisk }}</span></td>
              <td>
                <span v-if="a.renewalId" class="badge" :class="renewalStatusBadge(a.renewalStatus)">{{ renewalStatusLabel(a.renewalStatus) }}</span>
                <span v-else style="font-size:12px;color:var(--text-tertiary)">{{ $t('renewal.ui.pendingCreate') }}</span>
              </td>
            </tr>
            <tr v-if="!alerts.length"><td colspan="8" style="text-align:center;color:var(--text-tertiary)">{{ $t('renewal.ui.noAlerts') }}</td></tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- Renewal Tab -->
    <template v-if="tab === 'renewal' && !loading">
      <div class="contract-summary">
        <div class="stat-card"><div class="stat-label">{{ $t('renewal.totalAmount') }}</div><div class="stat-value">¥{{ renewalTotal.toLocaleString() }}</div></div>
        <div class="stat-card accent"><div class="stat-label">{{ $t('renewal.highProb') }}</div><div class="stat-value">{{ renewalHighProb }}</div></div>
        <div class="stat-card warning"><div class="stat-label">{{ $t('renewal.expiringSoon') }}</div><div class="stat-value">{{ renewalExpiring }}</div></div>
      </div>
      <div class="table-wrap">
        <table class="table">
          <thead><tr><th>{{ $t('renewal.number') }}</th><th>{{ $t('renewal.customer') }}</th><th>{{ $t('renewal.contract') }}</th><th>{{ $t('renewal.expiryDate') }}</th><th>{{ $t('renewal.amount') }}</th><th>{{ $t('renewal.probability') }}</th><th>{{ $t('renewal.riskFactors') }}</th><th>{{ $t('renewal.status') }}</th><th></th></tr></thead>
          <tbody>
            <tr v-for="r in renewals" :key="r.id">
              <td><span style="font-family:var(--font-mono);font-size:12px">{{ r.renewalNumber }}</span></td>
              <td>{{ customerName(r.customerId) }}</td>
              <td>{{ r.originalContractId?.slice(0, 8) || '-' }}</td>
              <td :class="{ 'text-danger': isExpiringSoon(r.expiryDate) }">{{ r.expiryDate || '-' }}</td>
              <td style="font-weight:600">¥{{ (r.proposedAmount || r.currentAmount || 0).toLocaleString() }}</td>
              <td><span class="badge" :class="probBadge(r.winProbability)">{{ r.winProbability || 0 }}%</span></td>
              <td style="max-width:160px;font-size:12px">{{ (r.riskFactors || []).join(', ') || '-' }}</td>
              <td><span class="badge" :class="renewalStatusBadge(r.status)">{{ renewalStatusLabel(r.status) }}</span></td>
              <td style="white-space:nowrap">
                <button class="btn-ghost btn-sm" @click="openRecords(r)">{{ $t('renewal.ui.records') }}</button>
                <button v-perm="'renewal:edit'" class="btn-ghost btn-sm" @click="openEdit(r)">&#x270E;</button>
                <button class="btn-ghost btn-sm" @click="handleDelete(r.id)">✕</button>
              </td>
            </tr>
            <tr v-if="!renewals.length"><td colspan="9" style="text-align:center;color:var(--text-tertiary)">{{ $t('renewal.noData') }}</td></tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- Upsell Tab -->
    <template v-if="tab === 'upsell' && !loading">
      <div class="table-wrap">
        <table class="table">
          <thead><tr><th>{{ $t('renewal.customer') }}</th><th>{{ $t('renewal.productService') }}</th><th>{{ $t('renewal.estimatedAmount') }}</th><th>{{ $t('renewal.probability') }}</th><th>{{ $t('renewal.timeline') }}</th><th>{{ $t('renewal.status') }}</th><th></th></tr></thead>
          <tbody>
            <tr v-for="u in upsells" :key="u.id">
              <td>{{ customerName(u.customerId) }}</td>
              <td>{{ u.title || '-' }}</td>
              <td style="font-weight:600">¥{{ (u.estimatedAmount || 0).toLocaleString() }}</td>
              <td><span class="badge" :class="probBadge(u.probability)">{{ u.probability || 0 }}%</span></td>
              <td>{{ u.timeline || '-' }}</td>
              <td><span class="badge" :class="renewalStatusBadge(u.status)">{{ renewalStatusLabel(u.status) }}</span></td>
              <td style="white-space:nowrap">
                <button v-if="u.status === 'quoted' || u.status === 'negotiating'" class="btn btn-sm btn-primary" style="font-size:12px;padding:2px 8px" @click="openCloseWonModal(u)">{{ $t('renewal.ui.won') }}</button>
                <button class="btn-ghost btn-sm" @click="openGenericModal('upsell', u)">✎</button>
                <button class="btn-ghost btn-sm" @click="handleDeleteUpsell(u.id)">✕</button>
              </td>
            </tr>
            <tr v-if="!upsells.length"><td colspan="7" style="text-align:center;color:var(--text-tertiary)">{{ $t('renewal.noUpsell') }}</td></tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- Cross-sell Tab -->
    <template v-if="tab === 'crosssell' && !loading">
      <div class="table-wrap">
        <table class="table">
          <thead><tr><th>{{ $t('renewal.customer') }}</th><th>{{ $t('renewal.recommendedProduct') }}</th><th>{{ $t('renewal.estimatedAmount') }}</th><th>{{ $t('renewal.probability') }}</th><th>{{ $t('renewal.status') }}</th><th></th></tr></thead>
          <tbody>
            <tr v-for="c in crossSells" :key="c.id">
              <td>{{ customerName(c.customerId) }}</td>
              <td>{{ c.title || c.productLine || '-' }}</td>
              <td style="font-weight:600">¥{{ (c.estimatedAmount || 0).toLocaleString() }}</td>
              <td><span class="badge" :class="probBadge(c.probability)">{{ c.probability || 0 }}%</span></td>
              <td><span class="badge" :class="renewalStatusBadge(c.status)">{{ renewalStatusLabel(c.status) }}</span></td>
              <td style="white-space:nowrap">
                <button class="btn-ghost btn-sm" @click="openGenericModal('crosssell', c)">✎</button>
                <button class="btn-ghost btn-sm" @click="handleDeleteCrossSell(c.id)">✕</button>
              </td>
            </tr>
            <tr v-if="!crossSells.length"><td colspan="6" style="text-align:center;color:var(--text-tertiary)">{{ $t('renewal.noCrossSell') }}</td></tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- Wallet Share Tab -->
    <template v-if="tab === 'wallet' && !loading">
      <div class="table-wrap">
        <table class="table">
          <thead><tr><th>{{ $t('renewal.customer') }}</th><th>{{ $t('renewal.ourShare') }}</th><th>{{ $t('renewal.totalBudget') }}</th><th>{{ $t('renewal.sharePct') }}</th><th>{{ $t('renewal.competitors') }}</th><th>{{ $t('renewal.analyzedAt') }}</th><th></th></tr></thead>
          <tbody>
            <tr v-for="w in walletShares" :key="w.id">
              <td>{{ customerName(w.customerId) }}</td>
              <td style="font-weight:600">¥{{ (w.ourShare || 0).toLocaleString() }}</td>
              <td>¥{{ (w.customerTotalBudget || 0).toLocaleString() }}</td>
              <td>
                <div class="progress-bar"><div class="progress-fill" :style="{ width: sharePct(w) + '%' }"></div></div>
                <span style="font-size:11px">{{ sharePct(w) }}%</span>
              </td>
              <td style="max-width:200px;font-size:12px">{{ formatCompetitors(w.competitorShares) }}</td>
              <td>{{ w.analyzedAt?.slice(0, 10) || '-' }}</td>
              <td style="white-space:nowrap">
                <button class="btn-ghost btn-sm" @click="openGenericModal('wallet', w)">✎</button>
              </td>
            </tr>
            <tr v-if="!walletShares.length"><td colspan="7" style="text-align:center;color:var(--text-tertiary)">{{ $t('renewal.noWalletShare') }}</td></tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- Expansion Tab -->
    <template v-if="tab === 'expansion' && !loading">
      <div class="table-wrap">
        <table class="table">
          <thead><tr><th>{{ $t('renewal.customer') }}</th><th>{{ $t('renewal.ui.expansionType') }}</th><th>{{ $t('renewal.ui.targetEntity') }}</th><th>{{ $t('renewal.ui.estimatedValue') }}</th><th>{{ $t('renewal.ui.actualValue') }}</th><th>{{ $t('common.status') }}</th><th>{{ $t('renewal.ui.owner') }}</th><th></th></tr></thead>
          <tbody>
            <tr v-for="e in expansions" :key="e.id">
              <td>{{ customerName(e.customerId) }}</td>
              <td><span class="badge badge-info">{{ expansionTypeLabel(e.expansionType) }}</span></td>
              <td>{{ e.targetEntity || '-' }}</td>
              <td style="font-weight:600">¥{{ (e.estimatedValue || 0).toLocaleString() }}</td>
              <td>¥{{ (e.actualValue || 0).toLocaleString() }}</td>
              <td><span class="badge" :class="renewalStatusBadge(e.status)">{{ renewalStatusLabel(e.status) }}</span></td>
              <td>{{ e.ownerId?.slice(0, 8) || '-' }}</td>
              <td style="white-space:nowrap">
                <button class="btn-ghost btn-sm" @click="openGenericModal('expansion', e)">✎</button>
                <button class="btn-ghost btn-sm" @click="handleDeleteExpansion(e.id)">✕</button>
              </td>
            </tr>
            <tr v-if="!expansions.length"><td colspan="8" style="text-align:center;color:var(--text-tertiary)">{{ $t('renewal.ui.noExpansions') }}</td></tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- Statistics Tab -->
    <template v-if="tab === 'stats' && !loading">
      <!-- 续约率趋势图 (CSS-based) -->
      <h3 style="margin:0 0 12px;font-weight:600">{{ $t('renewal.ui.monthlyTrend') }}</h3>
      <div class="renewal-trend-chart" v-if="renewalTrendData.length">
        <div v-for="point in renewalTrendData" :key="point.month" class="trend-point">
          <div class="trend-bar-container">
            <div class="trend-bar" :style="{ height: trendBarHeight(point.rate) + '%' }">
              <span class="trend-bar-label">{{ point.rate.toFixed(1) }}%</span>
            </div>
          </div>
          <div class="trend-month-label">{{ point.month }}</div>
        </div>
      </div>
      <div v-else style="text-align:center;padding:40px;color:var(--text-tertiary)">{{ $t('renewal.ui.noTrend') }}</div>

      <!-- 分层分析表 -->
      <h3 style="margin:24px 0 12px;font-weight:600">{{ $t('renewal.ui.tierAnalysis') }}</h3>
      <div class="table-wrap" v-if="renewalTierData.length">
        <table class="table">
          <thead>
            <tr>
              <th>{{ $t('renewal.ui.tier') }}</th>
              <th>{{ $t('renewal.ui.renewalCount') }}</th>
              <th>{{ $t('renewal.ui.totalAmount') }}</th>
              <th>{{ $t('renewal.ui.renewalRate') }}</th>
              <th>{{ $t('renewal.ui.averageWinRate') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="tier in renewalTierData" :key="tier.tier">
              <td>
                <span class="badge" :class="{ strategic: 'badge-danger', key: 'badge-warning', normal: 'badge-info', small: 'badge-default' }[tier.tier] || 'badge-default'">
                  {{ { strategic: $t('renewal.ui.strategicCustomer'), key: $t('renewal.ui.keyCustomer'), normal: $t('renewal.ui.normalCustomer'), small: $t('renewal.ui.smallCustomer') }[tier.tier] || tier.tier }}
                </span>
              </td>
              <td style="font-weight:600">{{ tier.count || 0 }}</td>
              <td style="font-weight:600">¥{{ (tier.totalAmount || 0).toLocaleString() }}</td>
              <td>
                <div class="progress-bar" style="width:100px">
                  <div class="progress-fill" :style="{ width: (tier.renewalRate || 0) + '%', background: (tier.renewalRate || 0) >= 70 ? '#10b981' : (tier.renewalRate || 0) >= 40 ? '#f59e0b' : '#ef4444' }"></div>
                </div>
                <span style="font-size:12px;margin-left:4px">{{ (tier.renewalRate || 0).toFixed(1) }}%</span>
              </td>
              <td>{{ (tier.avgWinRate || 0).toFixed(1) }}%</td>
            </tr>
          </tbody>
        </table>
      </div>
      <div v-else style="text-align:center;padding:40px;color:var(--text-tertiary)">{{ $t('renewal.ui.noTiers') }}</div>

      <!-- 流失原因分析 -->
      <h3 style="margin:24px 0 12px;font-weight:600">{{ $t('renewal.ui.lossAnalysis') }}</h3>
      <div class="table-wrap" v-if="lossReasons.length">
        <table class="table">
          <thead>
            <tr>
              <th>{{ $t('renewal.ui.lossReason') }}</th>
              <th>{{ $t('renewal.ui.occurrences') }}</th>
              <th>{{ $t('renewal.ui.percentage') }}</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="reason in lossReasons" :key="reason.reason">
              <td>{{ reason.reason }}</td>
              <td style="font-weight:600">{{ reason.count }}</td>
              <td>
                <div class="progress-bar" style="width:120px">
                  <div class="progress-fill" :style="{ width: reason.pct + '%', background: '#ef4444' }"></div>
                </div>
                <span style="font-size:12px;margin-left:4px">{{ reason.pct.toFixed(1) }}%</span>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
      <div v-else style="text-align:center;padding:40px;color:var(--text-tertiary)">{{ $t('renewal.ui.noLostRenewals') }}</div>
    </template>

    <!-- 续约新建/编辑弹窗 -->
    <div v-if="showModal" class="modal-overlay" @click.self="showModal = false">
      <div class="modal">
        <div class="modal-header"><h2>{{ editing ? $t('renewal.edit') : $t('renewal.ui.newOpportunity') }}</h2><button class="btn-ghost" @click="showModal = false">✕</button></div>
        <div class="modal-body">
          <div class="form-group" v-if="!editing"><label>{{ $t('renewal.ui.title') }} *</label><input class="form-input" v-model="form.title" :placeholder="$t('renewal.ui.titlePlaceholder')" /></div>
          <div class="form-grid2" v-if="!editing">
            <div class="form-group"><label>{{ $t('renewal.customer') }} *</label>
              <select class="form-input" v-model="form.customerId">
                <option value="" disabled>{{ $t('renewal.ui.selectCustomer') }}</option>
                <option v-for="c in customers" :key="c.id" :value="c.id">{{ c.name }}</option>
              </select>
            </div>
            <div class="form-group"><label>{{ $t('renewal.ui.originalExpiry') }}</label><input class="form-input" type="date" v-model="form.expiryDate" /></div>
            <div class="form-group"><label>{{ $t('renewal.ui.originalAmount') }}</label><input class="form-input" type="number" v-model.number="form.currentAmount" /></div>
            <div class="form-group"><label>{{ $t('renewal.ui.renewalType') }}</label>
              <select class="form-input" v-model="form.renewalType"><option value="renewal">{{ $t('renewal.ui.renewal') }}</option><option value="extension">{{ $t('renewal.ui.extension') }}</option><option value="re_sign">{{ $t('renewal.ui.reSign') }}</option></select>
            </div>
          </div>
          <div class="form-grid2">
            <div class="form-group"><label>{{ $t('renewal.status') }}</label>
              <select class="form-input" v-model="form.status">
                <option value="identified">{{ $t('renewal.status_identified') }}</option><option value="contacted">{{ $t('renewal.status_in_contact') }}</option>
                <option value="quoted">{{ $t('renewal.status_quoted') }}</option><option value="negotiating">{{ $t('renewal.ui.negotiating') }}</option>
                <option value="won">{{ $t('renewal.status_won') }}</option><option value="lost">{{ $t('renewal.status_lost') }}</option>
              </select>
            </div>
            <div class="form-group"><label>{{ $t('renewal.probability') }}(%)</label><input class="form-input" type="number" v-model.number="form.winProbability" /></div>
            <div class="form-group"><label>{{ $t('renewal.proposedAmount') }}</label><input class="form-input" type="number" v-model.number="form.proposedAmount" /></div>
            <div class="form-group"><label>{{ $t('renewal.expiryDate') }}</label><input class="form-input" type="date" v-model="form.expiryDate" /></div>
          </div>
          <div class="form-group"><label>{{ $t('renewal.remark') }}</label><textarea class="form-input" v-model="form.remark" rows="2"></textarea></div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-ghost" @click="showModal = false">{{ $t('common.cancel') }}</button>
          <button class="btn btn-primary" @click="handleSave" :disabled="!editing && !form.title">{{ $t('common.save') }}</button>
        </div>
      </div>
    </div>

    <!-- 通用新建/编辑弹窗（增购/交叉销售/钱包份额/扩展记录） -->
    <div v-if="showGenericModal" class="modal-overlay" @click.self="showGenericModal = false">
      <div class="modal">
        <div class="modal-header"><h2>{{ genericTitle }}</h2><button class="btn-ghost" @click="showGenericModal = false">✕</button></div>
        <div class="modal-body">
          <div v-for="f in genericFields" :key="f.key" class="form-group">
            <label>{{ f.label }}{{ f.required ? ' *' : '' }}</label>
            <select v-if="f.type === 'select'" class="form-input" v-model="genericForm[f.key]">
              <option v-for="o in f.options" :key="o.value" :value="o.value">{{ o.label }}</option>
            </select>
            <textarea v-else-if="f.type === 'textarea'" class="form-input" v-model="genericForm[f.key]" rows="3"></textarea>
            <input v-else :type="f.type || 'text'" class="form-input" v-model="genericForm[f.key]" />
          </div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-ghost" @click="showGenericModal = false">{{ $t('common.cancel') }}</button>
          <button class="btn btn-primary" @click="handleGenericSave">{{ $t('common.save') }}</button>
        </div>
      </div>
    </div>

    <!-- 沟通/谈判记录弹窗 -->
    <div v-if="showRecords" class="modal-overlay" @click.self="showRecords = false">
      <div class="modal" style="max-width:640px">
        <div class="modal-header"><h2>{{ $t('renewal.ui.renewalRecords') }} · {{ recordsTarget?.title }}</h2><button class="btn-ghost" @click="showRecords = false">✕</button></div>
        <div class="modal-body">
          <div v-if="!records.length" style="color:var(--text-tertiary);font-size:13px;padding:8px 0">{{ $t('renewal.ui.noRecords') }}</div>
          <div v-for="rec in records" :key="rec.id" style="border-bottom:1px solid var(--border-color);padding:8px 0">
            <div style="font-size:12px;color:var(--text-tertiary)">
              <span class="badge" :class="{ contact: 'badge-info', negotiation: 'badge-warning', concession: 'badge-danger' }[rec.recordType] || 'badge-default'">{{ { contact: $t('renewal.ui.intentContact'), negotiation: $t('renewal.ui.negotiation'), concession: $t('renewal.ui.concession') }[rec.recordType] || rec.recordType }}</span>
              {{ rec.createdAt?.slice(0, 16) }} · {{ rec.operatorName || $t('renewal.ui.system') }}
            </div>
            <div style="font-size:13px;margin-top:4px">{{ rec.content }}</div>
          </div>
          <div class="form-grid2" style="margin-top:12px">
            <div class="form-group"><label>{{ $t('renewal.ui.type') }}</label>
              <select class="form-input" v-model="recordForm.recordType"><option value="contact">{{ $t('renewal.ui.intentContact') }}</option><option value="negotiation">{{ $t('renewal.ui.negotiation') }}</option><option value="concession">{{ $t('renewal.ui.concession') }}</option></select>
            </div>
          </div>
          <div class="form-group"><label>{{ $t('renewal.ui.content') }} *</label><textarea class="form-input" rows="2" v-model="recordForm.content"></textarea></div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-ghost" @click="showRecords = false">{{ $t('renewal.ui.close') }}</button>
          <button class="btn btn-primary" @click="addRecord" :disabled="!recordForm.content">{{ $t('renewal.ui.addRecord') }}</button>
        </div>
      </div>
    </div>

    <!-- 增购赢单弹窗 -->
    <div v-if="showCloseWonModal" class="modal-overlay" @click.self="showCloseWonModal = false">
      <div class="modal" style="max-width:480px">
        <div class="modal-header"><h2>{{ $t('renewal.ui.closeWon') }}</h2><button class="btn-ghost" @click="showCloseWonModal = false">✕</button></div>
        <div class="modal-body">
          <div class="form-group">
            <label>{{ $t('renewal.ui.upsellOpportunity') }}</label>
            <div style="font-weight:600">{{ closeWonTarget?.title }}</div>
          </div>
          <div class="form-group">
            <label>{{ $t('renewal.ui.finalAmount') }}</label>
            <input type="number" class="form-input" v-model.number="closeWonForm.finalAmount" :placeholder="String(closeWonTarget?.estimatedAmount || 0)" />
          </div>
          <div class="form-group">
            <label>{{ $t('renewal.ui.actionType') }}</label>
            <select class="form-select" v-model="closeWonForm.action">
              <option value="new_order">{{ $t('renewal.ui.createOrder') }}</option>
              <option value="amend_contract">{{ $t('renewal.ui.markWon') }}</option>
            </select>
          </div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-ghost" @click="showCloseWonModal = false">{{ $t('common.cancel') }}</button>
          <button class="btn btn-primary" :disabled="closeWonSaving" @click="handleCloseWon">
            {{ closeWonSaving ? $t('renewal.ui.processing') : $t('renewal.ui.confirmWon') }}
          </button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useDataStore } from '@/stores/data'
import { api } from '@/stores/app'
import { useI18n } from 'vue-i18n'

const { t } = useI18n()
const store = useDataStore()
const loading = ref(false)
const tab = ref('alerts')
const renewals = ref([])
const upsells = ref([])
const crossSells = ref([])
const walletShares = ref([])
const expansions = ref([])
const alerts = ref([])
const rstats = ref({})
const customers = ref([])
const customerMap = ref({})
const showModal = ref(false)
const editing = ref(false)
const form = ref({})
const showRecords = ref(false)
const recordsTarget = ref(null)
const records = ref([])
const recordForm = ref({ recordType: 'contact', content: '' })

// 统计分析数据
const renewalTrendData = ref([])
const renewalTierData = ref([])

// 通用弹窗
const showGenericModal = ref(false)
const genericTitleFactory = ref(() => '')
const genericFieldsFactory = ref(() => [])
const genericTitle = computed(() => genericTitleFactory.value())
const genericFields = computed(() => genericFieldsFactory.value())
const genericForm = ref({})
const genericSaveAction = ref(null)

const renewalTotal = computed(() => renewals.value.reduce((s, r) => s + (r.proposedAmount || r.currentAmount || 0), 0))
const renewalHighProb = computed(() => renewals.value.filter(r => (r.winProbability || 0) >= 70).length)
const renewalExpiring = computed(() => renewals.value.filter(r => isExpiringSoon(r.expiryDate)).length)

// 流失原因分析 - 从 lost 续约中聚合 risk_factors
const lossReasons = computed(() => {
  const lostRenewals = renewals.value.filter(r => r.status === 'lost')
  const reasonMap = {}
  let totalFactors = 0
  for (const r of lostRenewals) {
    const factors = r.riskFactors || []
    for (const f of factors) {
      reasonMap[f] = (reasonMap[f] || 0) + 1
      totalFactors++
    }
  }
  return Object.entries(reasonMap)
    .map(([reason, count]) => ({ reason, count, pct: totalFactors > 0 ? (count / totalFactors) * 100 : 0 }))
    .sort((a, b) => b.count - a.count)
})

function trendBarHeight(rate) {
  return Math.max(Math.min(rate, 100), 2)
}

function customerName(id) { return customerMap.value[id] || (id ? id.slice(0, 8) : '-') }
function isExpiringSoon(date) { if (!date) return false; const d = new Date(date); const now = new Date(); const diff = (d - now) / (1000 * 60 * 60 * 24); return diff <= 30 && diff >= 0 }
function probBadge(p) { if (p >= 70) return 'badge-success'; if (p >= 40) return 'badge-warning'; return 'badge-danger' }
function renewalStatusLabel(s) { return { identified: t('renewal.status_identified'), contacted: t('renewal.status_in_contact'), in_contact: t('renewal.status_in_contact'), quoted: t('renewal.status_quoted'), negotiating: t('renewal.ui.negotiating'), won: t('renewal.status_won'), lost: t('renewal.status_lost'), canceled: t('renewal.ui.cancelled'), open: t('renewal.ui.ongoing'), in_progress: t('renewal.ui.ongoing'), closed: t('renewal.ui.closed') }[s] || s }
function renewalStatusBadge(s) { return { identified: 'badge-default', contacted: 'badge-info', in_contact: 'badge-info', quoted: 'badge-warning', negotiating: 'badge-warning', won: 'badge-success', lost: 'badge-danger', canceled: 'badge-default', open: 'badge-info', in_progress: 'badge-warning', closed: 'badge-default' }[s] || 'badge-default' }
function sharePct(w) { if (!w.customerTotalBudget) return 0; return Math.round((w.ourShare / w.customerTotalBudget) * 100) }
function formatCompetitors(cs) { if (!cs || !Array.isArray(cs)) return '-'; return cs.join('; ') }
function expansionTypeLabel(v) { return { upsell: t('renewal.ui.upsell'), cross_sell: t('renewal.tabCrossSell'), expansion: t('renewal.ui.expand'), upgrade: t('renewal.ui.upgrade'), new_unit: t('renewal.ui.newUnit') }[v] || v || '-' }

// ── 续约 CRUD ──
function openCreate() { editing.value = false; form.value = { status: 'identified', winProbability: 50, renewalType: 'renewal' }; showModal.value = true }
function openEdit(r) { editing.value = true; form.value = { ...r }; showModal.value = true }
async function handleSave() {
  if (editing.value) await store.updateRenewalOpportunity(form.value.id, form.value)
  else await store.createRenewalOpportunity(form.value)
  showModal.value = false
  await loadRenewals()
}
async function handleDelete(id) {
  if (!confirm(t('common.confirmDelete'))) return
  await store.deleteRenewalOpportunity(id)
  await loadRenewals()
}
async function openRecords(r) {
  recordsTarget.value = r
  recordForm.value = { recordType: 'contact', content: '' }
  showRecords.value = true
  await loadRecords(r.id)
}
async function loadRecords(id) {
  const res = await api.get(`/renewal-opportunities/${id}/records`)
  records.value = res.data?.data || []
}
async function addRecord() {
  await api.post(`/renewal-opportunities/${recordsTarget.value.id}/records`, recordForm.value)
  recordForm.value = { recordType: recordForm.value.recordType, content: '' }
  await loadRecords(recordsTarget.value.id)
}

// ── 增购 CRUD ──
async function handleDeleteUpsell(id) {
  if (!confirm(t('common.confirmDelete'))) return
  await store.deleteUpsellOpportunity(id)
  upsells.value = await store.fetchUpsellOpportunities()
}

// ── 增购赢单 ──
const showCloseWonModal = ref(false)
const closeWonTarget = ref(null)
const closeWonForm = ref({ finalAmount: 0, action: 'new_order' })
const closeWonSaving = ref(false)

function openCloseWonModal(u) {
  closeWonTarget.value = u
  closeWonForm.value = { finalAmount: u.estimatedAmount || 0, action: 'new_order' }
  showCloseWonModal.value = true
}
async function handleCloseWon() {
  closeWonSaving.value = true
  try {
    await api.post(`/upsell-opportunities/${closeWonTarget.value.id}/close-won`, closeWonForm.value)
    showCloseWonModal.value = false
    upsells.value = await store.fetchUpsellOpportunities()
  } catch (e) {
    alert(e.response?.data?.message || t('renewal.ui.operationFailed'))
  } finally {
    closeWonSaving.value = false
  }
}

// ── 交叉销售 CRUD ──
async function handleDeleteCrossSell(id) {
  if (!confirm(t('common.confirmDelete'))) return
  await store.deleteCrossSellOpportunity(id)
  crossSells.value = await store.fetchCrossSellOpportunities()
}

// ── 扩展记录 CRUD ──
async function handleDeleteExpansion(id) {
  if (!confirm(t('common.confirmDelete'))) return
  await store.deleteCustomerExpansionRecord(id)
  expansions.value = await store.fetchCustomerExpansionRecords()
}

// ── 通用弹窗逻辑 ──
function openGenericModal(type, existing) {
  const isEdit = !!existing
  genericForm.value = existing ? { ...existing } : {}

  if (type === 'upsell') {
    genericTitleFactory.value = () => isEdit ? t('renewal.ui.editUpsell') : t('renewal.ui.newUpsellOpportunity')
    genericFieldsFactory.value = () => [
      { key: 'customerId', label: t('renewal.customer'), type: 'select', required: true, options: customers.value.map(c => ({ value: c.id, label: c.name })) },
      { key: 'title', label: t('renewal.productService'), type: 'text', required: true },
      { key: 'upsellType', label: t('renewal.ui.upsellType'), type: 'select', options: [{ value: 'license', label: t('renewal.ui.license') }, { value: 'module', label: t('renewal.ui.module') }, { value: 'capacity', label: t('renewal.ui.capacity') }, { value: 'user', label: t('renewal.ui.user') }, { value: 'other', label: t('common.other') }] },
      { key: 'estimatedAmount', label: t('renewal.estimatedAmount'), type: 'number' },
      { key: 'probability', label: t('renewal.ui.winRatePercent'), type: 'number' },
      { key: 'timeline', label: t('renewal.ui.timeline'), type: 'text' },
      { key: 'status', label: t('common.status'), type: 'select', options: [{ value: 'identified', label: t('renewal.status_identified') }, { value: 'contacted', label: t('renewal.status_in_contact') }, { value: 'quoted', label: t('renewal.status_quoted') }, { value: 'negotiating', label: t('renewal.ui.negotiating') }, { value: 'won', label: t('renewal.ui.won') }, { value: 'lost', label: t('renewal.ui.lost') }] },
      { key: 'description', label: t('renewal.ui.description'), type: 'textarea' },
    ]
    genericSaveAction.value = async () => {
      if (isEdit) await store.updateUpsellOpportunity(existing.id, genericForm.value)
      else await store.createUpsellOpportunity(genericForm.value)
      upsells.value = await store.fetchUpsellOpportunities()
    }
  } else if (type === 'crosssell') {
    genericTitleFactory.value = () => isEdit ? t('renewal.ui.editCrossSell') : t('renewal.ui.newCrossSell')
    genericFieldsFactory.value = () => [
      { key: 'customerId', label: t('renewal.customer'), type: 'select', required: true, options: customers.value.map(c => ({ value: c.id, label: c.name })) },
      { key: 'title', label: t('renewal.recommendedProduct'), type: 'text', required: true },
      { key: 'productLine', label: t('renewal.ui.productLine'), type: 'text' },
      { key: 'estimatedAmount', label: t('renewal.estimatedAmount'), type: 'number' },
      { key: 'probability', label: t('renewal.ui.winRatePercent'), type: 'number' },
      { key: 'status', label: t('common.status'), type: 'select', options: [{ value: 'identified', label: t('renewal.status_identified') }, { value: 'contacted', label: t('renewal.status_in_contact') }, { value: 'quoted', label: t('renewal.status_quoted') }, { value: 'negotiating', label: t('renewal.ui.negotiating') }, { value: 'won', label: t('renewal.ui.won') }, { value: 'lost', label: t('renewal.ui.lost') }] },
      { key: 'source', label: t('renewal.ui.source'), type: 'text' },
      { key: 'description', label: t('renewal.ui.description'), type: 'textarea' },
    ]
    genericSaveAction.value = async () => {
      if (isEdit) await store.updateCrossSellOpportunity(existing.id, genericForm.value)
      else await store.createCrossSellOpportunity(genericForm.value)
      crossSells.value = await store.fetchCrossSellOpportunities()
    }
  } else if (type === 'wallet') {
    genericTitleFactory.value = () => isEdit ? t('renewal.ui.editWallet') : t('renewal.ui.newWallet')
    genericFieldsFactory.value = () => [
      { key: 'customerId', label: t('renewal.customer'), type: 'select', required: true, options: customers.value.map(c => ({ value: c.id, label: c.name })) },
      { key: 'analysisPeriod', label: t('renewal.ui.analysisPeriod'), type: 'text' },
      { key: 'customerTotalBudget', label: t('renewal.totalBudget'), type: 'number' },
      { key: 'ourShare', label: t('renewal.ourShare'), type: 'number' },
      { key: 'growthPotential', label: t('renewal.ui.growthPotential'), type: 'text' },
      { key: 'analysisSummary', label: t('renewal.ui.analysisSummary'), type: 'textarea' },
      { key: 'recommendations', label: t('renewal.ui.recommendations'), type: 'textarea' },
    ]
    genericSaveAction.value = async () => {
      if (isEdit) await store.updateWalletShareAnalysis(existing.id, genericForm.value)
      else await store.createWalletShareAnalysis(genericForm.value)
      const res = await api.get('/wallet-share-analyses')
      walletShares.value = store._unwrap(res)
    }
  } else if (type === 'expansion') {
    genericTitleFactory.value = () => isEdit ? t('renewal.ui.editExpansion') : t('renewal.ui.newCustomerExpansion')
    genericFieldsFactory.value = () => [
      { key: 'customerId', label: t('renewal.customer'), type: 'select', required: true, options: customers.value.map(c => ({ value: c.id, label: c.name })) },
      { key: 'expansionType', label: t('renewal.ui.expansionType'), type: 'select', options: [{ value: 'upsell', label: t('renewal.ui.upsell') }, { value: 'cross_sell', label: t('renewal.tabCrossSell') }, { value: 'expansion', label: t('renewal.ui.expand') }, { value: 'upgrade', label: t('renewal.ui.upgrade') }, { value: 'new_unit', label: t('renewal.ui.newUnit') }] },
      { key: 'targetEntity', label: t('renewal.ui.targetEntity'), type: 'text' },
      { key: 'estimatedValue', label: t('renewal.ui.estimatedValue'), type: 'number' },
      { key: 'actualValue', label: t('renewal.ui.actualValue'), type: 'number' },
      { key: 'contactPerson', label: t('renewal.ui.contact'), type: 'text' },
      { key: 'status', label: t('common.status'), type: 'select', options: [{ value: 'identified', label: t('renewal.status_identified') }, { value: 'contacted', label: t('renewal.status_in_contact') }, { value: 'won', label: t('renewal.ui.won') }, { value: 'lost', label: t('renewal.ui.lost') }] },
      { key: 'description', label: t('renewal.ui.description'), type: 'textarea' },
    ]
    genericSaveAction.value = async () => {
      if (isEdit) await store.updateCustomerExpansionRecord(existing.id, genericForm.value)
      else await store.createCustomerExpansionRecord(genericForm.value)
      expansions.value = await store.fetchCustomerExpansionRecords()
    }
  }
  showGenericModal.value = true
}
async function handleGenericSave() {
  if (genericSaveAction.value) await genericSaveAction.value()
  showGenericModal.value = false
}

// ── Tab 切换 ──
async function switchTab(tb) {
  tab.value = tb
  loading.value = true
  try {
    if (tb === 'alerts') {
      const [a, s] = await Promise.all([api.get('/renewal-alerts'), api.get('/renewal-opportunities/stats')])
      alerts.value = a.data?.data || []
      rstats.value = s.data?.data || {}
    } else if (tb === 'renewal' && !renewals.value.length) renewals.value = await store.fetchRenewalOpportunities()
    else if (tb === 'upsell') { const res = await api.get('/upsell-opportunities'); upsells.value = store._unwrap(res) }
    else if (tb === 'crosssell') { const res = await api.get('/cross-sell-opportunities'); crossSells.value = store._unwrap(res) }
    else if (tb === 'wallet') { const res = await api.get('/wallet-share-analyses'); walletShares.value = store._unwrap(res) }
    else if (tb === 'expansion') { expansions.value = await store.fetchCustomerExpansionRecords() }
    else if (tb === 'stats') {
      try {
        const [trendRes, tierRes] = await Promise.all([
          api.get('/renewal-opportunities/stats-trend').catch(() => ({ data: { data: [] } })),
          api.get('/renewal-opportunities/stats-by-tier').catch(() => ({ data: { data: [] } })),
        ])
        renewalTrendData.value = trendRes.data.data || []
        renewalTierData.value = tierRes.data.data || []
      } catch (e) { console.error(e) }
      // 确保续约数据已加载（用于流失原因分析）
      if (!renewals.value.length) renewals.value = await store.fetchRenewalOpportunities()
    }
  } catch (e) { console.error(e) }
  loading.value = false
}
async function loadRenewals() { renewals.value = await store.fetchRenewalOpportunities() }

onMounted(async () => {
  loading.value = true
  try {
    const [cp, a, s] = await Promise.all([
      api.get('/customers'), api.get('/renewal-alerts'), api.get('/renewal-opportunities/stats'),
    ])
    customers.value = cp.data?.data || []
    customerMap.value = Object.fromEntries(customers.value.map(c => [c.id, c.name]))
    alerts.value = a.data?.data || []
    rstats.value = s.data?.data || {}
    await loadRenewals()
  } catch (e) { console.error(e) }
  loading.value = false
})
</script>

<style scoped>
.tab-bar { display: flex; gap: 4px; margin-bottom: 16px; border-bottom: 1px solid var(--border-color); }
.tab-item { padding: 8px 16px; cursor: pointer; font-size: 14px; color: var(--text-secondary); border-bottom: 2px solid transparent; }
.tab-item.active { color: var(--primary-color); border-bottom-color: var(--primary-color); font-weight: 600; }
.form-grid2 { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; }
.text-danger { color: #ef4444; font-weight: 600; }
.progress-bar { width: 80px; height: 6px; background: var(--bg-secondary); border-radius: 3px; overflow: hidden; display: inline-block; vertical-align: middle; margin-right: 4px; }
.progress-fill { height: 100%; background: var(--primary-color); }

/* 续约趋势图 */
.renewal-trend-chart { display: flex; gap: 8px; align-items: flex-end; padding: 16px; background: var(--bg-secondary); border-radius: 8px; border: 1px solid var(--border-color); min-height: 200px; }
.trend-point { display: flex; flex-direction: column; align-items: center; flex: 1; min-width: 50px; }
.trend-bar-container { width: 100%; height: 160px; display: flex; align-items: flex-end; justify-content: center; }
.trend-bar { width: 32px; background: linear-gradient(180deg, var(--primary-color), color-mix(in srgb, var(--primary-color) 60%, white)); border-radius: 4px 4px 0 0; position: relative; transition: height 0.3s; min-height: 4px; display: flex; align-items: flex-start; justify-content: center; }
.trend-bar-label { font-size: 10px; font-weight: 600; color: var(--text-primary); position: absolute; top: -18px; white-space: nowrap; }
.trend-month-label { font-size: 11px; color: var(--text-tertiary); margin-top: 6px; }

/* 表格 */
.table-wrap { background: var(--bg-primary); border: 1px solid var(--border-color); border-radius: 8px; overflow: hidden; }
.table { width: 100%; border-collapse: collapse; }
.table th { text-align: left; padding: 10px 14px; font-size: 12px; font-weight: 600; text-transform: uppercase; letter-spacing: 0.05em; color: var(--text-tertiary); border-bottom: 1px solid var(--border-color); background: var(--bg-secondary); }
.table td { padding: 10px 14px; font-size: 13px; color: var(--text-secondary); border-bottom: 1px solid var(--border-color); }
.table tr:last-child td { border-bottom: none; }
.table tbody tr:hover { background: var(--bg-secondary); }
</style>
