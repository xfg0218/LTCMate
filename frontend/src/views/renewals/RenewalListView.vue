<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ $t('renewal.title') }}</h1>
        <p class="page-subtitle">到期预警 · 续约全流程 · 沟通谈判台账（到期 90/60 天自动建商机与跟进任务）</p>
      </div>
      <div class="page-actions">
        <button class="btn btn-outline" @click="$router.push('/renewals/pipeline')">管线视图</button>
        <button v-if="tab === 'renewal'" v-perm="'renewal:create'" class="btn btn-primary" @click="openCreate">+ 新建续约</button>
        <button v-if="tab === 'upsell'" class="btn btn-primary" @click="openGenericModal('upsell')">+ 新建增购</button>
        <button v-if="tab === 'crosssell'" class="btn btn-primary" @click="openGenericModal('crosssell')">+ 新建交叉销售</button>
        <button v-if="tab === 'wallet'" class="btn btn-primary" @click="openGenericModal('wallet')">+ 新建钱包份额分析</button>
        <button v-if="tab === 'expansion'" class="btn btn-primary" @click="openGenericModal('expansion')">+ 新建扩展记录</button>
      </div>
    </div>

    <div class="tab-bar">
      <div class="tab-item" :class="{ active: tab === 'alerts' }" @click="switchTab('alerts')">到期预警</div>
      <div class="tab-item" :class="{ active: tab === 'renewal' }" @click="switchTab('renewal')">{{ $t('renewal.tabRenewals') }}</div>
      <div class="tab-item" :class="{ active: tab === 'upsell' }" @click="switchTab('upsell')">{{ $t('renewal.tabUpsell') }}</div>
      <div class="tab-item" :class="{ active: tab === 'crosssell' }" @click="switchTab('crosssell')">{{ $t('renewal.tabCrossSell') }}</div>
      <div class="tab-item" :class="{ active: tab === 'wallet' }" @click="switchTab('wallet')">{{ $t('renewal.tabWalletShare') }}</div>
      <div class="tab-item" :class="{ active: tab === 'expansion' }" @click="switchTab('expansion')">客户扩展</div>
      <div class="tab-item" :class="{ active: tab === 'stats' }" @click="switchTab('stats')">统计分析</div>
    </div>

    <div v-if="loading" style="text-align:center;padding:40px;color:var(--text-tertiary)">{{ $t('common.loading') }}</div>

    <!-- Alerts Tab -->
    <template v-if="tab === 'alerts' && !loading">
      <div class="contract-summary">
        <div class="stat-card danger"><div class="stat-label">30 天内到期</div><div class="stat-value">{{ rstats.expiring?.['30d'] || 0 }}</div></div>
        <div class="stat-card warning"><div class="stat-label">60 天内到期</div><div class="stat-value">{{ rstats.expiring?.['60d'] || 0 }}</div></div>
        <div class="stat-card info"><div class="stat-label">90 天内到期</div><div class="stat-value">{{ rstats.expiring?.['90d'] || 0 }}</div></div>
        <div class="stat-card accent"><div class="stat-label">续约率</div><div class="stat-value">{{ rstats.renewalRate || '0.0' }}%</div></div>
        <div class="stat-card"><div class="stat-label">续约赢单金额</div><div class="stat-value">¥{{ Math.round(rstats.wonAmount || 0).toLocaleString() }}</div></div>
      </div>
      <div class="table-wrap">
        <table class="table">
          <thead><tr><th>合同</th><th>客户</th><th>到期日</th><th>剩余</th><th>金额</th><th>健康度</th><th>流失风险</th><th>续约进展</th></tr></thead>
          <tbody>
            <tr v-for="a in alerts" :key="a.contractId">
              <td>{{ a.contractName }}</td>
              <td>{{ a.customerName || '-' }}</td>
              <td :class="{ 'text-danger': a.daysLeft <= 30 }">{{ a.endDate }}</td>
              <td><span class="badge" :class="a.daysLeft < 0 ? 'badge-danger' : a.daysLeft <= 30 ? 'badge-warning' : 'badge-info'">{{ a.daysLeft < 0 ? '已过期' : a.daysLeft + ' 天' }}</span></td>
              <td style="font-weight:600">¥{{ (a.amount || 0).toLocaleString() }}</td>
              <td>{{ a.healthScore }}</td>
              <td><span class="badge" :class="a.churnRisk === 'red' ? 'badge-danger' : a.churnRisk === 'yellow' ? 'badge-warning' : 'badge-success'">{{ { none: '无', yellow: '黄色', red: '红色' }[a.churnRisk] || a.churnRisk }}</span></td>
              <td>
                <span v-if="a.renewalId" class="badge" :class="renewalStatusBadge(a.renewalStatus)">{{ renewalStatusLabel(a.renewalStatus) }}</span>
                <span v-else style="font-size:12px;color:var(--text-tertiary)">待创建</span>
              </td>
            </tr>
            <tr v-if="!alerts.length"><td colspan="8" style="text-align:center;color:var(--text-tertiary)">近 90 天无到期合同</td></tr>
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
                <button class="btn-ghost btn-sm" @click="openRecords(r)">记录</button>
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
                <button v-if="u.status === 'quoted' || u.status === 'negotiating'" class="btn btn-sm btn-primary" style="font-size:12px;padding:2px 8px" @click="openCloseWonModal(u)">赢单</button>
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
          <thead><tr><th>客户</th><th>扩展类型</th><th>目标实体</th><th>预估价值</th><th>实际价值</th><th>状态</th><th>负责人</th><th></th></tr></thead>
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
            <tr v-if="!expansions.length"><td colspan="8" style="text-align:center;color:var(--text-tertiary)">暂无扩展记录</td></tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- Statistics Tab -->
    <template v-if="tab === 'stats' && !loading">
      <!-- 续约率趋势图 (CSS-based) -->
      <h3 style="margin:0 0 12px;font-weight:600">月度续约率趋势</h3>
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
      <div v-else style="text-align:center;padding:40px;color:var(--text-tertiary)">暂无趋势数据</div>

      <!-- 分层分析表 -->
      <h3 style="margin:24px 0 12px;font-weight:600">客户分层续约分析</h3>
      <div class="table-wrap" v-if="renewalTierData.length">
        <table class="table">
          <thead>
            <tr>
              <th>层级</th>
              <th>续约数</th>
              <th>总金额</th>
              <th>续约率</th>
              <th>平均赢率</th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="tier in renewalTierData" :key="tier.tier">
              <td>
                <span class="badge" :class="{ strategic: 'badge-danger', key: 'badge-warning', normal: 'badge-info', small: 'badge-default' }[tier.tier] || 'badge-default'">
                  {{ { strategic: '战略客户', key: '重要客户', normal: '普通客户', small: '小客户' }[tier.tier] || tier.tier }}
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
      <div v-else style="text-align:center;padding:40px;color:var(--text-tertiary)">暂无分层数据</div>

      <!-- 流失原因分析 -->
      <h3 style="margin:24px 0 12px;font-weight:600">流失原因分析</h3>
      <div class="table-wrap" v-if="lossReasons.length">
        <table class="table">
          <thead>
            <tr>
              <th>流失原因</th>
              <th>出现次数</th>
              <th>占比</th>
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
      <div v-else style="text-align:center;padding:40px;color:var(--text-tertiary)">暂无流失续约记录</div>
    </template>

    <!-- 续约新建/编辑弹窗 -->
    <div v-if="showModal" class="modal-overlay" @click.self="showModal = false">
      <div class="modal">
        <div class="modal-header"><h2>{{ editing ? $t('renewal.edit') : '新建续约商机' }}</h2><button class="btn-ghost" @click="showModal = false">✕</button></div>
        <div class="modal-body">
          <div class="form-group" v-if="!editing"><label>标题 *</label><input class="form-input" v-model="form.title" placeholder="如：XX 系统年度续约" /></div>
          <div class="form-grid2" v-if="!editing">
            <div class="form-group"><label>客户 *</label>
              <select class="form-input" v-model="form.customerId">
                <option value="" disabled>选择客户</option>
                <option v-for="c in customers" :key="c.id" :value="c.id">{{ c.name }}</option>
              </select>
            </div>
            <div class="form-group"><label>原合同到期日</label><input class="form-input" type="date" v-model="form.expiryDate" /></div>
            <div class="form-group"><label>原合同金额</label><input class="form-input" type="number" v-model.number="form.currentAmount" /></div>
            <div class="form-group"><label>续约类型</label>
              <select class="form-input" v-model="form.renewalType"><option value="renewal">续约</option><option value="extension">延期</option><option value="re_sign">重签</option></select>
            </div>
          </div>
          <div class="form-grid2">
            <div class="form-group"><label>{{ $t('renewal.status') }}</label>
              <select class="form-input" v-model="form.status">
                <option value="identified">{{ $t('renewal.status_identified') }}</option><option value="contacted">沟通中</option>
                <option value="quoted">{{ $t('renewal.status_quoted') }}</option><option value="negotiating">谈判中</option>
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
        <div class="modal-header"><h2>续约记录 · {{ recordsTarget?.title }}</h2><button class="btn-ghost" @click="showRecords = false">✕</button></div>
        <div class="modal-body">
          <div v-if="!records.length" style="color:var(--text-tertiary);font-size:13px;padding:8px 0">暂无沟通/谈判记录</div>
          <div v-for="rec in records" :key="rec.id" style="border-bottom:1px solid var(--border-color);padding:8px 0">
            <div style="font-size:12px;color:var(--text-tertiary)">
              <span class="badge" :class="{ contact: 'badge-info', negotiation: 'badge-warning', concession: 'badge-danger' }[rec.recordType] || 'badge-default'">{{ { contact: '意向沟通', negotiation: '谈判', concession: '让步' }[rec.recordType] || rec.recordType }}</span>
              {{ rec.createdAt?.slice(0, 16) }} · {{ rec.operatorName || '系统' }}
            </div>
            <div style="font-size:13px;margin-top:4px">{{ rec.content }}</div>
          </div>
          <div class="form-grid2" style="margin-top:12px">
            <div class="form-group"><label>类型</label>
              <select class="form-input" v-model="recordForm.recordType"><option value="contact">意向沟通</option><option value="negotiation">谈判</option><option value="concession">让步</option></select>
            </div>
          </div>
          <div class="form-group"><label>内容 *</label><textarea class="form-input" rows="2" v-model="recordForm.content"></textarea></div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-ghost" @click="showRecords = false">关闭</button>
          <button class="btn btn-primary" @click="addRecord" :disabled="!recordForm.content">添加记录</button>
        </div>
      </div>
    </div>

    <!-- 增购赢单弹窗 -->
    <div v-if="showCloseWonModal" class="modal-overlay" @click.self="showCloseWonModal = false">
      <div class="modal" style="max-width:480px">
        <div class="modal-header"><h2>增购赢单</h2><button class="btn-ghost" @click="showCloseWonModal = false">✕</button></div>
        <div class="modal-body">
          <div class="form-group">
            <label>增购商机</label>
            <div style="font-weight:600">{{ closeWonTarget?.title }}</div>
          </div>
          <div class="form-group">
            <label>最终金额</label>
            <input type="number" class="form-input" v-model.number="closeWonForm.finalAmount" :placeholder="String(closeWonTarget?.estimatedAmount || 0)" />
          </div>
          <div class="form-group">
            <label>操作类型</label>
            <select class="form-select" v-model="closeWonForm.action">
              <option value="new_order">生成增购订单</option>
              <option value="amend_contract">仅标记赢单</option>
            </select>
          </div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-ghost" @click="showCloseWonModal = false">{{ $t('common.cancel') }}</button>
          <button class="btn btn-primary" :disabled="closeWonSaving" @click="handleCloseWon">
            {{ closeWonSaving ? '处理中...' : '确认赢单' }}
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
const genericTitle = ref('')
const genericFields = ref([])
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
function renewalStatusLabel(s) { return { identified: t('renewal.status_identified'), contacted: '沟通中', in_contact: t('renewal.status_in_contact'), quoted: t('renewal.status_quoted'), negotiating: '谈判中', won: t('renewal.status_won'), lost: t('renewal.status_lost'), canceled: '已取消', open: '进行中', in_progress: '进行中', closed: '已关闭' }[s] || s }
function renewalStatusBadge(s) { return { identified: 'badge-default', contacted: 'badge-info', in_contact: 'badge-info', quoted: 'badge-warning', negotiating: 'badge-warning', won: 'badge-success', lost: 'badge-danger', canceled: 'badge-default', open: 'badge-info', in_progress: 'badge-warning', closed: 'badge-default' }[s] || 'badge-default' }
function sharePct(w) { if (!w.customerTotalBudget) return 0; return Math.round((w.ourShare / w.customerTotalBudget) * 100) }
function formatCompetitors(cs) { if (!cs || !Array.isArray(cs)) return '-'; return cs.join('; ') }
function expansionTypeLabel(v) { return { upsell: '增购', cross_sell: '交叉销售', expansion: '扩展', upgrade: '升级', new_unit: '新单元' }[v] || v || '-' }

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
    alert(e.response?.data?.message || '操作失败')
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
    genericTitle.value = isEdit ? '编辑增购机会' : '新建增购机会'
    genericFields.value = [
      { key: 'customerId', label: '客户', type: 'select', required: true, options: customers.value.map(c => ({ value: c.id, label: c.name })) },
      { key: 'title', label: '产品/服务', type: 'text', required: true },
      { key: 'upsellType', label: '增购类型', type: 'select', options: [{ value: 'license', label: 'License 增购' }, { value: 'module', label: '模块追加' }, { value: 'capacity', label: '容量扩容' }, { value: 'user', label: '用户数增加' }, { value: 'other', label: '其他' }] },
      { key: 'estimatedAmount', label: '预估金额', type: 'number' },
      { key: 'probability', label: '赢率(%)', type: 'number' },
      { key: 'timeline', label: '时间线', type: 'text' },
      { key: 'status', label: '状态', type: 'select', options: [{ value: 'identified', label: '已识别' }, { value: 'contacted', label: '沟通中' }, { value: 'quoted', label: '已报价' }, { value: 'negotiating', label: '谈判中' }, { value: 'won', label: '赢单' }, { value: 'lost', label: '丢单' }] },
      { key: 'description', label: '描述', type: 'textarea' },
    ]
    genericSaveAction.value = async () => {
      if (isEdit) await store.updateUpsellOpportunity(existing.id, genericForm.value)
      else await store.createUpsellOpportunity(genericForm.value)
      upsells.value = await store.fetchUpsellOpportunities()
    }
  } else if (type === 'crosssell') {
    genericTitle.value = isEdit ? '编辑交叉销售' : '新建交叉销售'
    genericFields.value = [
      { key: 'customerId', label: '客户', type: 'select', required: true, options: customers.value.map(c => ({ value: c.id, label: c.name })) },
      { key: 'title', label: '推荐产品', type: 'text', required: true },
      { key: 'productLine', label: '产品线', type: 'text' },
      { key: 'estimatedAmount', label: '预估金额', type: 'number' },
      { key: 'probability', label: '赢率(%)', type: 'number' },
      { key: 'status', label: '状态', type: 'select', options: [{ value: 'identified', label: '已识别' }, { value: 'contacted', label: '沟通中' }, { value: 'quoted', label: '已报价' }, { value: 'negotiating', label: '谈判中' }, { value: 'won', label: '赢单' }, { value: 'lost', label: '丢单' }] },
      { key: 'source', label: '来源', type: 'text' },
      { key: 'description', label: '描述', type: 'textarea' },
    ]
    genericSaveAction.value = async () => {
      if (isEdit) await store.updateCrossSellOpportunity(existing.id, genericForm.value)
      else await store.createCrossSellOpportunity(genericForm.value)
      crossSells.value = await store.fetchCrossSellOpportunities()
    }
  } else if (type === 'wallet') {
    genericTitle.value = isEdit ? '编辑钱包份额分析' : '新建钱包份额分析'
    genericFields.value = [
      { key: 'customerId', label: '客户', type: 'select', required: true, options: customers.value.map(c => ({ value: c.id, label: c.name })) },
      { key: 'analysisPeriod', label: '分析周期', type: 'text' },
      { key: 'customerTotalBudget', label: '客户总预算', type: 'number' },
      { key: 'ourShare', label: '我方份额', type: 'number' },
      { key: 'growthPotential', label: '增长潜力', type: 'text' },
      { key: 'analysisSummary', label: '分析摘要', type: 'textarea' },
      { key: 'recommendations', label: '建议', type: 'textarea' },
    ]
    genericSaveAction.value = async () => {
      if (isEdit) await store.updateWalletShareAnalysis(existing.id, genericForm.value)
      else await store.createWalletShareAnalysis(genericForm.value)
      const res = await api.get('/wallet-share-analyses')
      walletShares.value = store._unwrap(res)
    }
  } else if (type === 'expansion') {
    genericTitle.value = isEdit ? '编辑扩展记录' : '新建客户扩展记录'
    genericFields.value = [
      { key: 'customerId', label: '客户', type: 'select', required: true, options: customers.value.map(c => ({ value: c.id, label: c.name })) },
      { key: 'expansionType', label: '扩展类型', type: 'select', options: [{ value: 'upsell', label: '增购' }, { value: 'cross_sell', label: '交叉销售' }, { value: 'expansion', label: '扩展' }, { value: 'upgrade', label: '升级' }, { value: 'new_unit', label: '新单元' }] },
      { key: 'targetEntity', label: '目标实体', type: 'text' },
      { key: 'estimatedValue', label: '预估价值', type: 'number' },
      { key: 'actualValue', label: '实际价值', type: 'number' },
      { key: 'contactPerson', label: '联系人', type: 'text' },
      { key: 'status', label: '状态', type: 'select', options: [{ value: 'identified', label: '已识别' }, { value: 'contacted', label: '沟通中' }, { value: 'won', label: '赢单' }, { value: 'lost', label: '丢单' }] },
      { key: 'description', label: '描述', type: 'textarea' },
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
