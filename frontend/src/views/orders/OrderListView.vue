<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ $t('order.title') }}</h1>
        <p class="page-subtitle">{{ $t('app.subtitle') }}</p>
      </div>
      <div class="page-actions">
        <button class="btn btn-outline" @click="$router.push('/orders/board')">{{ $t('order.boardView') }}</button>
      </div>
    </div>

    <div class="contract-summary">
      <div class="stat-card"><div class="stat-label">{{ $t('order.totalAmount') }}</div><div class="stat-value">¥{{ totalOrders.toLocaleString() }}</div></div>
      <div class="stat-card accent"><div class="stat-label">{{ $t('invoice.title') }}</div><div class="stat-value">¥{{ totalInvoiced.toLocaleString() }}</div></div>
      <div class="stat-card info"><div class="stat-label">{{ $t('ar.totalReceived') }}</div><div class="stat-value">¥{{ totalPaid.toLocaleString() }}</div></div>
      <div class="stat-card danger"><div class="stat-label">{{ $t('ar.overdueAmount') }}</div><div class="stat-value">¥{{ overdueAmount.toLocaleString() }}</div></div>
      <div class="stat-card"><div class="stat-label">{{ $t('ar.collectionRate') }}</div><div class="stat-value">{{ (stats.collectionRate || 0).toFixed(1) }}%</div></div>
    </div>

    <div class="tab-bar">
      <div class="tab-item" :class="{ active: tab === 'orders' }" @click="tab = 'orders'">{{ $t('order.orders') }}</div>
      <div class="tab-item" :class="{ active: tab === 'invoices' }" @click="tab = 'invoices'">{{ $t('invoice.title') }}</div>
      <div class="tab-item" :class="{ active: tab === 'payments' }" @click="tab = 'payments'">{{ $t('payment.title') }}</div>
      <div class="tab-item" :class="{ active: tab === 'plans' }" @click="tab = 'plans'">{{ $t('order.tabPlans') }}</div>
      <div class="tab-item" :class="{ active: tab === 'dunning' }" @click="tab = 'dunning'">{{ $t('order.tabDunning') }}</div>
      <div class="tab-item" :class="{ active: tab === 'receivables' }" @click="tab = 'receivables'">{{ $t('ar.title') }}</div>
      <div class="tab-item" :class="{ active: tab === 'recon' }" @click="tab = 'recon'">{{ $t('order.tabRecon') }}</div>
      <div class="tab-item" :class="{ active: tab === 'baddebts' }" @click="tab = 'baddebts'">{{ $t('order.tabBadDebts') }}</div>
      <div class="tab-item" :class="{ active: tab === 'aging' }" @click="tab = 'aging'">{{ $t('ar.agingAnalysis') }}</div>
      <div class="tab-item" :class="{ active: tab === 'alerts' }" @click="tab = 'alerts'">{{ $t('ar.alerts') }}</div>
      <div class="tab-item" :class="{ active: tab === 'stats' }" @click="tab = 'stats'">{{ $t('order.tabStats') }}</div>
    </div>

    <div v-if="loading" style="text-align:center;padding:40px;color:var(--text-tertiary)">{{ $t('common.loading') }}</div>

    <!-- 订单 Tab -->
    <template v-if="tab === 'orders' && !loading">
      <div class="customer-filters" style="margin-bottom:12px">
        <div class="search-box"><span class="search-icon">⌕</span><input class="form-input" v-model="orderSearch" :placeholder="$t('order.searchPlaceholder')" /></div>
        <div class="filter-chip" :class="{ active: orderStatus === 'all' }" @click="orderStatus = 'all'">{{ $t('common.all') }}</div>
        <div class="filter-chip" :class="{ active: orderStatus === 'draft' }" @click="orderStatus = 'draft'">{{ $t('order.draft') }}</div>
        <div class="filter-chip" :class="{ active: orderStatus === 'confirmed' }" @click="orderStatus = 'confirmed'">{{ $t('order.confirmed') }}</div>
        <div class="filter-chip" :class="{ active: orderStatus === 'approved' }" @click="orderStatus = 'approved'">{{ $t('order.approved') }}</div>
        <div class="filter-chip" :class="{ active: orderStatus === 'delivered' }" @click="orderStatus = 'delivered'">{{ $t('order.delivered') }}</div>
        <div class="filter-chip" :class="{ active: orderStatus === 'completed' }" @click="orderStatus = 'completed'">{{ $t('order.status_completed') }}</div>
        <button v-perm="'order:create'" class="btn btn-primary" style="margin-left:auto" @click="openCreateOrder">＋ {{ $t('order.addOrder') }}</button>
      </div>
      <div class="table-wrap">
        <table class="table">
          <thead><tr>
            <th>{{ $t('order.orderNumber') }}</th><th>{{ $t('order.type') }}</th><th>{{ $t('order.amount') }}</th><th>{{ $t('order.status') }}</th><th>{{ $t('common.date') }}</th><th>{{ $t('common.actions') }}</th>
          </tr></thead>
          <tbody>
            <tr v-for="o in filteredOrders" :key="o.id">
              <td><router-link :to="`/orders/${o.id}`" style="font-family:var(--font-mono);font-size:12px;color:var(--primary-color)">{{ o.orderNumber }}</router-link></td>
              <td>{{ orderTypeLabel(o.orderType) }}</td>
              <td style="font-weight:600">¥{{ (o.finalAmount || o.totalAmount || 0).toLocaleString() }}</td>
              <td><span class="badge" :class="orderStatusBadge(o.status)">{{ orderStatusLabel(o.status) }}</span></td>
              <td>{{ (o.createdAt || '').slice(0, 10) || '-' }}</td>
              <td>
                <button class="btn-link btn-ai" :disabled="aiCheckLoading" @click="handleAICheckOrder(o)">{{ aiCheckLoading ? '...' : '🤖' }} {{ $t('ai.aiCheck') }}</button>
                <button v-if="o.status === 'draft'" class="btn-link" @click="submitOrderApproval(o)">{{ $t('order.submitApproval') }}</button>
                <button v-if="o.status === 'delivered' || o.status === 'shipping'" class="btn-link" @click="signoffOrder(o)">{{ $t('order.signoff') }}</button>
                <button v-if="['completed','delivered','canceled'].includes(o.status)" class="btn-link danger" @click="openCloseOrder(o)">{{ $t('order.close') }}</button>
                <router-link :to="`/orders/${o.id}`" class="btn-link">{{ $t('order.detail') }}</router-link>
              </td>
            </tr>
            <tr v-if="!filteredOrders.length"><td colspan="6" style="text-align:center;color:var(--text-tertiary)">{{ $t('order.noOrders') }}</td></tr>
          </tbody>
        </table>
      </div>
      <AIResultPanel v-if="aiCheckResult" :generated-by="aiCheckResult.generatedBy || 'ai'" @regenerate="handleAICheckOrder(aiCheckResult._order)">{{ typeof aiCheckResult === 'string' ? aiCheckResult : JSON.stringify(aiCheckResult, null, 2) }}</AIResultPanel>
    </template>

    <!-- 开票 Tab -->
    <template v-if="tab === 'invoices' && !loading">
      <div class="customer-filters" style="margin-bottom:12px">
        <span style="font-size:13px;color:var(--text-secondary)">{{ $t('order.invoiceFlowHint') }}</span>
        <button v-perm="'invoice:create'" class="btn btn-primary" style="margin-left:auto" @click="openCreateInvoice">＋ {{ $t('order.addInvoiceRequest') }}</button>
      </div>
      <!-- 发票统计卡片 -->
      <div class="stat-cards" style="margin-bottom:12px">
        <div class="stat-card"><span class="stat-label">{{ $t('order.grossAmount') }}</span><span class="stat-value">¥{{ invoiceStats.total.toLocaleString() }}</span></div>
        <div class="stat-card"><span class="stat-label">{{ $t('order.invoiceIssued') }}</span><span class="stat-value">{{ invoiceStats.issued }}</span></div>
        <div class="stat-card"><span class="stat-label">{{ $t('order.invoicePendingIssue') }}</span><span class="stat-value">{{ invoiceStats.pending }}</span></div>
        <div class="stat-card"><span class="stat-label">{{ $t('invoice.cancelled') }}</span><span class="stat-value">{{ invoiceStats.voided }}</span></div>
      </div>
      <!-- 发票搜索过滤 -->
      <div class="filter-bar" style="margin-bottom:12px">
        <input class="form-input" style="width:200px" v-model="invoiceSearch" :placeholder="$t('order.invoiceSearchPlaceholder')" />
        <select class="form-input" style="width:120px" v-model="invoiceStatusFilter">
          <option value="">{{ $t('order.allStatus') }}</option>
          <option value="draft">{{ $t('order.draft') }}</option>
          <option value="approved">{{ $t('order.approved') }}</option>
          <option value="issued">{{ $t('order.invoiceIssued') }}</option>
          <option value="sent">{{ $t('order.invoiceSent') }}</option>
          <option value="voided">{{ $t('invoice.cancelled') }}</option>
        </select>
        <select class="form-input" style="width:120px" v-model="invoiceTypeFilter">
          <option value="">{{ $t('order.allTypes') }}</option>
          <option value="special">{{ $t('order.invTypeSpecial') }}</option>
          <option value="common">{{ $t('order.invTypeCommon') }}</option>
          <option value="electronic">{{ $t('order.invTypeElectronic') }}</option>
        </select>
      </div>
      <div class="table-wrap">
        <table class="table">
          <thead><tr><th>{{ $t('order.invoiceNumber') }}</th><th>{{ $t('order.type') }}</th><th>{{ $t('order.amount') }}</th><th>{{ $t('order.status') }}</th><th>{{ $t('order.applyDate') }}</th><th>{{ $t('common.actions') }}</th></tr></thead>
          <tbody>
            <tr v-for="inv in filteredInvoices" :key="inv.id">
              <td style="font-family:var(--font-mono);font-size:12px">{{ inv.invoiceNumber }}</td>
              <td>{{ { special: $t('order.invSpecial'), common: $t('order.invCommon'), electronic: $t('order.invElectronic') }[inv.invoiceType] || inv.invoiceType || '-' }}</td>
              <td style="font-weight:600">¥{{ (inv.amount || 0).toLocaleString() }}</td>
              <td><span class="badge" :class="invoiceStatusBadge(inv.status)">{{ invoiceStatusLabel(inv.status) }}</span></td>
              <td>{{ (inv.createdAt || '').slice(0, 10) }}</td>
              <td>
                <button v-if="inv.status === 'draft'" class="btn-link" @click="submitInvoiceApproval(inv)">{{ $t('order.submitApproval') }}</button>
                <button v-if="inv.status === 'approved'" class="btn-link" @click="invoiceAction(inv, 'issue')">{{ $t('order.issueBtn') }}</button>
                <button v-if="inv.status === 'issued'" class="btn-link" @click="invoiceAction(inv, 'send')">{{ $t('order.sendBtn') }}</button>
                <button v-if="inv.status === 'sent'" class="btn-link" @click="invoiceAction(inv, 'receive')">{{ $t('order.signoff') }}</button>
                <button v-if="['issued','sent','received'].includes(inv.status)" class="btn-link danger" @click="invoiceAction(inv, 'red_flush')">{{ $t('order.redFlush') }}</button>
              </td>
            </tr>
            <tr v-if="!filteredInvoices.length"><td colspan="6" style="text-align:center;color:var(--text-tertiary)">{{ $t('order.noInvoiceRecords') }}</td></tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- 回款 Tab -->
    <template v-if="tab === 'payments' && !loading">
      <div class="customer-filters" style="margin-bottom:12px">
        <span style="font-size:13px;color:var(--text-secondary)">{{ $t('order.paymentFlowHint') }}</span>
        <button v-perm="'payment:confirm'" class="btn btn-primary" style="margin-left:auto" @click="openCreatePayment">＋ {{ $t('payment.addPayment') }}</button>
      </div>
      <div class="table-wrap">
        <table class="table">
          <thead><tr><th>{{ $t('order.amount') }}</th><th>{{ $t('order.paymentDate') }}</th><th>{{ $t('order.method') }}</th><th>{{ $t('order.status') }}</th><th>{{ $t('order.evidence') }}</th><th>{{ $t('common.actions') }}</th></tr></thead>
          <tbody>
            <tr v-for="p in payments" :key="p.id">
              <td style="font-weight:600">¥{{ (p.amount || 0).toLocaleString() }}</td>
              <td>{{ p.paymentDate }}</td>
              <td>{{ { bank_transfer: $t('payment.bankTransfer'), check: $t('payment.cheque'), cash: $t('payment.cash'), other: $t('common.other') }[p.paymentMethod] || p.paymentMethod || '-' }}</td>
              <td><span class="badge" :class="payBadge(p.status)">{{ { pending: $t('payment.pending'), confirmed: $t('payment.confirmed'), rejected: $t('order.rejected') }[p.status] || p.status }}</span></td>
              <td>
                <template v-if="p.evidenceUrls && p.evidenceUrls.length">
                  <span v-for="(url, i) in p.evidenceUrls" :key="i"><a :href="url" target="_blank" class="btn-link">{{ $t('order.evidenceNo', { n: i + 1 }) }}</a> </span>
                </template>
                <span v-else style="color:var(--text-tertiary)">-</span>
              </td>
              <td>
                <button v-if="p.status === 'pending'" class="btn-link" @click="confirmPayment(p, 'confirmed')">{{ $t('common.confirm') }}</button>
                <button v-if="p.status === 'pending'" class="btn-link danger" @click="confirmPayment(p, 'rejected')">{{ $t('order.rejectBtn') }}</button>
                <button class="btn-link" @click="openEvidenceModal(p)">{{ $t('order.evidence') }}</button>
              </td>
            </tr>
            <tr v-if="!payments.length"><td colspan="6" style="text-align:center;color:var(--text-tertiary)">{{ $t('payment.noPayments') }}</td></tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- 回款计划 Tab -->
    <template v-if="tab === 'plans' && !loading">
      <div class="table-wrap">
        <table class="table">
          <thead><tr><th>{{ $t('order.installmentNo') }}</th><th>{{ $t('order.type') }}</th><th>{{ $t('order.amount') }}</th><th>{{ $t('order.plannedDate') }}</th><th>{{ $t('order.expectedDate') }}</th><th>{{ $t('order.overdue') }}</th><th>{{ $t('order.remind') }}</th><th>{{ $t('order.status') }}</th><th>{{ $t('common.actions') }}</th></tr></thead>
          <tbody>
            <tr v-for="p in plans" :key="p.id">
              <td>{{ p.installmentNo }}</td>
              <td>{{ { advance: $t('order.ptAdvance'), milestone: $t('order.ptMilestone'), acceptance: $t('order.ptAcceptance'), warranty: $t('order.ptWarranty') }[p.paymentType] || p.paymentType || '-' }}</td>
              <td style="font-weight:600">¥{{ (p.amount || 0).toLocaleString() }}</td>
              <td>{{ p.plannedDate || '-' }}</td>
              <td>{{ p.expectedDate || '-' }}</td>
              <td><span v-if="p.overdueDays > 0" class="badge badge-danger">{{ $t('order.dayCount', { n: p.overdueDays }) }}</span><span v-else>-</span></td>
              <td>
                <span class="badge" :class="remindBadge(p.remindStage)">{{ remindLabel(p.remindStage) }}</span>
              </td>
              <td><span class="badge" :class="planBadge(p.status)">{{ { pending: $t('order.planPending'), invoiced: $t('order.planInvoiced'), paid: $t('order.paid'), overdue: $t('order.overdue') }[p.status] || p.status }}</span></td>
              <td><button class="btn-link" @click="openPlanTracking(p)">{{ $t('order.track') }}</button></td>
            </tr>
            <tr v-if="!plans.length"><td colspan="9" style="text-align:center;color:var(--text-tertiary)">{{ $t('order.noPlans') }}</td></tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- 催收记录 Tab -->
    <template v-if="tab === 'dunning' && !loading">
      <div class="customer-filters" style="margin-bottom:12px">
        <span style="font-size:13px;color:var(--text-secondary)">{{ $t('order.dunningHint') }}</span>
        <button class="btn btn-primary" style="margin-left:auto" @click="openCreateDunning">＋ {{ $t('order.addDunning') }}</button>
      </div>
      <!-- 催收效果统计 -->
      <div class="stat-cards" style="margin-bottom:12px">
        <div class="stat-card"><span class="stat-label">{{ $t('order.successRate') }}</span><span class="stat-value">{{ (collectionEffectiveness.successRate || 0).toFixed(1) }}%</span></div>
        <div class="stat-card"><span class="stat-label">{{ $t('order.promisedRate') }}</span><span class="stat-value">{{ (collectionEffectiveness.promisedRate || 0).toFixed(1) }}%</span></div>
        <div class="stat-card"><span class="stat-label">{{ $t('order.avgCollectionDays') }}</span><span class="stat-value">{{ collectionEffectiveness.avgDays || 0 }}</span></div>
        <div class="stat-card"><span class="stat-label">{{ $t('order.monthlyCollected') }}</span><span class="stat-value">¥{{ (collectionEffectiveness.monthlyCollected || 0).toLocaleString() }}</span></div>
      </div>
      <!-- 催收时间线 -->
      <div class="collection-timeline" v-if="sortedDunnings.length">
        <div v-for="d in sortedDunnings" :key="d.id" class="timeline-item">
          <div class="timeline-dot" :class="{ L1: 'dot-info', L2: 'dot-warning', L3: 'dot-danger', L4: 'dot-critical' }[d.stage] || 'dot-default'"></div>
          <div class="timeline-content">
            <div class="timeline-header">
              <span class="badge" :class="{ L1: 'badge-warning', L2: 'badge-warning', L3: 'badge-danger', L4: 'badge-danger' }[d.stage] || 'badge-default'">{{ d.stage }}</span>
              <span class="timeline-method">{{ { phone: $t('order.methodPhone'), email: $t('order.methodEmail'), letter: $t('order.methodLetter'), visit: $t('order.methodVisit'), system: $t('order.methodSystem') }[d.method] || d.method }}</span>
              <span class="timeline-date">{{ (d.createdAt || '').slice(0, 10) }}</span>
              <span class="timeline-operator">{{ d.operatorName || '' }}</span>
            </div>
            <div class="timeline-body">
              <span>{{ $t('order.overdue') }} ¥{{ (d.overdueAmount || 0).toLocaleString() }} / {{ $t('order.dayCount', { n: d.overdueDays || 0 }) }}</span>
              <span v-if="d.result" class="timeline-result">
                → {{ { promised: $t('order.resultPromised'), disputed: $t('order.resultDisputed'), unreachable: $t('order.resultUnreachable'), paid: $t('order.paid'), other: $t('common.other') }[d.result] || d.result }}
              </span>
            </div>
            <div v-if="d.nextStep" class="timeline-next">{{ $t('order.nextStep') }}: {{ d.nextStep }}</div>
          </div>
        </div>
      </div>
      <!-- 原有表格（可折叠） -->
      <details style="margin-top:12px">
        <summary style="cursor:pointer;font-size:13px;color:var(--text-secondary);padding:8px 0">{{ $t('order.viewTableView') }}</summary>
        <div class="table-wrap">
          <table class="table">
            <thead><tr><th>{{ $t('order.level') }}</th><th>{{ $t('order.method') }}</th><th>{{ $t('order.overdueAmount') }}</th><th>{{ $t('order.overdueDays') }}</th><th>{{ $t('order.result') }}</th><th>{{ $t('order.operator') }}</th><th>{{ $t('order.time') }}</th></tr></thead>
            <tbody>
              <tr v-for="d in dunnings" :key="d.id">
                <td><span class="badge" :class="{ L1: 'badge-warning', L2: 'badge-warning', L3: 'badge-danger', L4: 'badge-danger' }[d.stage] || 'badge-default'">{{ d.stage }}</span></td>
                <td>{{ { phone: $t('order.methodPhone'), email: $t('order.methodEmail'), letter: $t('order.methodLetter'), visit: $t('order.methodVisit'), system: $t('order.methodSystem') }[d.method] || d.method }}</td>
                <td>¥{{ (d.overdueAmount || 0).toLocaleString() }}</td>
                <td>{{ d.overdueDays || '-' }}</td>
                <td>{{ { promised: $t('order.resultPromised'), disputed: $t('order.resultDisputed'), unreachable: $t('order.resultUnreachable'), paid: $t('order.paid'), other: $t('common.other') }[d.result] || '-' }}</td>
                <td>{{ d.operatorName || '-' }}</td>
                <td>{{ (d.createdAt || '').slice(0, 10) }}</td>
              </tr>
              <tr v-if="!dunnings.length"><td colspan="7" style="text-align:center;color:var(--text-tertiary)">{{ $t('order.noDunnings') }}</td></tr>
            </tbody>
          </table>
        </div>
      </details>
    </template>

    <!-- 应收 Tab -->
    <template v-if="tab === 'receivables' && !loading">
      <!-- 应收统计卡片 -->
      <div class="stat-cards" style="margin-bottom:12px">
        <div class="stat-card"><span class="stat-label">{{ $t('ar.totalAr') }}</span><span class="stat-value">¥{{ arStats.total.toLocaleString() }}</span></div>
        <div class="stat-card"><span class="stat-label">{{ $t('order.paid') }}</span><span class="stat-value">¥{{ arStats.received.toLocaleString() }}</span></div>
        <div class="stat-card"><span class="stat-label">{{ $t('order.planPending') }}</span><span class="stat-value">¥{{ arStats.pending.toLocaleString() }}</span></div>
        <div class="stat-card"><span class="stat-label">{{ $t('order.overdue') }}</span><span class="stat-value" style="color:var(--danger-color)">¥{{ arStats.overdue.toLocaleString() }}</span></div>
      </div>
      <!-- 应收搜索过滤 -->
      <div class="filter-bar" style="margin-bottom:12px">
        <input class="form-input" style="width:200px" v-model="arSearch" :placeholder="$t('order.arSearchPlaceholder')" />
        <select class="form-input" style="width:120px" v-model="arStatusFilter">
          <option value="">{{ $t('order.allStatus') }}</option>
          <option value="pending">{{ $t('order.planPending') }}</option>
          <option value="overdue">{{ $t('order.overdue') }}</option>
          <option value="paid">{{ $t('order.paid') }}</option>
        </select>
      </div>
      <div class="table-wrap">
        <table class="table">
          <thead><tr>
            <th>{{ $t('order.originalAr') }}</th><th>{{ $t('order.receivedShort') }}</th><th>{{ $t('ar.balance') }}</th><th>{{ $t('ar.dueDate') }}</th><th>{{ $t('order.aging') }}</th><th>{{ $t('order.status') }}</th><th>{{ $t('common.actions') }}</th>
          </tr></thead>
          <tbody>
            <tr v-for="ar in filteredReceivables" :key="ar.id">
              <td>¥{{ (ar.originalAmount || 0).toLocaleString() }}</td>
              <td>¥{{ (ar.receivedAmount || 0).toLocaleString() }}</td>
              <td style="font-weight:600">¥{{ (ar.balance || 0).toLocaleString() }}</td>
              <td>{{ ar.dueDate || '-' }}</td>
              <td>{{ $t('order.dayCount', { n: ar.agingDays || 0 }) }}</td>
              <td><span class="badge" :class="arBadge(ar)">{{ arStatusLabel(ar) }}</span></td>
              <td>
                <button v-if="ar.balance > 0 && ar.status !== 'bad_debt'" class="btn-link" @click="showCollectionModal(ar)">{{ $t('ar.collectionAction') }}</button>
                <button v-if="ar.balance > 0 && ar.agingDays > 90" class="btn-link danger" @click="openCreateBadDebt(ar)">{{ $t('order.toBadDebt') }}</button>
              </td>
            </tr>
            <tr v-if="!filteredReceivables.length"><td colspan="7" style="text-align:center;color:var(--text-tertiary)">{{ $t('order.noReceivableRecords') }}</td></tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- 对账 Tab -->
    <template v-if="tab === 'recon' && !loading">
      <div class="customer-filters" style="margin-bottom:12px">
        <span style="font-size:13px;color:var(--text-secondary)">{{ $t('order.reconHint') }}</span>
        <button class="btn btn-primary" style="margin-left:auto" @click="openGenerateRecon">＋ {{ $t('order.generateRecon') }}</button>
      </div>
      <div class="table-wrap">
        <table class="table">
          <thead><tr><th>{{ $t('order.statementNo') }}</th><th>{{ $t('ar.period') }}</th><th>{{ $t('order.systemBalance') }}</th><th>{{ $t('order.customerConfirmed') }}</th><th>{{ $t('order.difference') }}</th><th>{{ $t('order.status') }}</th><th>{{ $t('common.actions') }}</th></tr></thead>
          <tbody>
            <tr v-for="s in recons" :key="s.id">
              <td style="font-family:var(--font-mono);font-size:12px">{{ s.statementNo }}</td>
              <td>{{ s.periodStart }} ~ {{ s.periodEnd }}</td>
              <td>¥{{ (s.systemAmount || 0).toLocaleString() }}</td>
              <td>{{ s.customerAmount ? '¥' + s.customerAmount.toLocaleString() : '-' }}</td>
              <td :style="{ color: s.difference ? 'var(--danger-color)' : 'inherit' }">{{ s.difference ? '¥' + s.difference.toLocaleString() : '-' }}</td>
              <td><span class="badge" :class="{ draft: 'badge-default', sent: 'badge-info', confirmed: 'badge-success', disputed: 'badge-danger' }[s.status] || 'badge-default'">{{ { draft: $t('order.draft'), sent: $t('order.sent'), confirmed: $t('order.confirmed'), disputed: $t('order.disputed') }[s.status] || s.status }}</span></td>
              <td><button v-if="s.status !== 'confirmed'" class="btn-link" @click="openConfirmRecon(s)">{{ $t('common.confirm') }}</button></td>
            </tr>
            <tr v-if="!recons.length"><td colspan="7" style="text-align:center;color:var(--text-tertiary)">{{ $t('order.noRecons') }}</td></tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- 坏账 Tab -->
    <template v-if="tab === 'baddebts' && !loading">
      <div class="customer-filters" style="margin-bottom:12px">
        <span style="font-size:13px;color:var(--text-secondary)">{{ $t('order.badDebtHint') }}</span>
        <button class="btn" style="margin-left:auto" @click="batchProvision">{{ $t('order.batchProvision') }}</button>
        <button class="btn btn-primary" @click="openCreateBadDebt(null)">＋ {{ $t('order.addBadDebt') }}</button>
      </div>
      <div class="table-wrap">
        <table class="table">
          <thead><tr><th>{{ $t('order.amount') }}</th><th>{{ $t('ar.provisionRatio') }}</th><th>{{ $t('ar.provisionAmount') }}</th><th>{{ $t('order.status') }}</th><th>{{ $t('order.reason') }}</th><th>{{ $t('common.actions') }}</th></tr></thead>
          <tbody>
            <tr v-for="b in badDebts" :key="b.id">
              <td style="font-weight:600">¥{{ (b.amount || 0).toLocaleString() }}</td>
              <td>{{ b.provisionRatio || 0 }}%</td>
              <td>¥{{ (b.provisionAmount || 0).toLocaleString() }}</td>
              <td><span class="badge" :class="{ draft: 'badge-default', submitted: 'badge-warning', approved: 'badge-success', rejected: 'badge-danger', written_off: 'badge-default' }[b.status] || 'badge-default'">{{ { draft: $t('order.draft'), submitted: $t('order.submitted'), approved: $t('order.bdApproved'), rejected: $t('order.rejected'), written_off: $t('order.writtenOff') }[b.status] || b.status }}</span></td>
              <td style="max-width:240px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap">{{ b.reason || '-' }}</td>
              <td>
                <template v-if="b.status === 'draft' || b.status === 'submitted'">
                  <button class="btn-link" @click="reviewBadDebt(b, true)">{{ $t('common.approve') }}</button>
                  <button class="btn-link danger" @click="reviewBadDebt(b, false)">{{ $t('order.rejectBtn') }}</button>
                </template>
                <span v-else>-</span>
              </td>
            </tr>
            <tr v-if="!badDebts.length"><td colspan="6" style="text-align:center;color:var(--text-tertiary)">{{ $t('order.noBadDebts') }}</td></tr>
          </tbody>
        </table>
      </div>
      <h3 style="margin:20px 0 8px">{{ $t('ar.provisionRecords') }}</h3>
      <div class="table-wrap">
        <table class="table">
          <thead><tr><th>{{ $t('ar.period') }}</th><th>{{ $t('order.customer') }}</th><th>{{ $t('order.agingStage') }}</th><th>{{ $t('order.receivableAmount') }}</th><th>{{ $t('ar.provisionRatio') }}</th><th>{{ $t('ar.provisionAmount') }}</th><th>{{ $t('order.status') }}</th><th>{{ $t('common.actions') }}</th></tr></thead>
          <tbody>
            <tr v-for="p in provisions" :key="p.id">
              <td>{{ p.period }}</td>
              <td>{{ p.customerName || p.customerId }}</td>
              <td>{{ { current: $t('ar.currentShort'), d31_60: $t('ar.within60'), d61_90: $t('ar.within90'), d91_180: $t('ar.within180'), d180_plus: $t('ar.over180Plus') }[p.agingBucket] || p.agingBucket }}</td>
              <td>¥{{ (p.totalArAmount || 0).toLocaleString() }}</td>
              <td>{{ p.provisionRatio || 0 }}%</td>
              <td style="font-weight:600">¥{{ (p.provisionAmount || 0).toLocaleString() }}</td>
              <td><span class="badge" :class="{ draft: 'badge-default', approved: 'badge-success' }[p.status] || 'badge-default'">{{ { draft: $t('order.draft'), approved: $t('order.bdApproved') }[p.status] || p.status }}</span></td>
              <td><button v-if="p.status === 'draft'" class="btn-link" @click="approveProvision(p)">{{ $t('common.approve') }}</button><span v-else>-</span></td>
            </tr>
            <tr v-if="!provisions.length"><td colspan="8" style="text-align:center;color:var(--text-tertiary)">{{ $t('ar.noProvisions') }}</td></tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- 账龄 Tab -->
    <template v-if="tab === 'aging' && !loading">
      <div class="customer-filters" style="margin-bottom:12px">
        <span style="font-size:13px;color:var(--text-secondary)">{{ $t('order.agingHint') }}</span>
        <button class="btn" style="margin-left:auto" @click="recalculateAging">{{ $t('ar.recalculateAging') }}</button>
      </div>
      <div class="aging-chart">
        <div v-for="(b, key) in agingData.buckets" :key="key" class="aging-bar-row">
          <div class="aging-label">{{ b.label }}</div>
          <div class="aging-bar-wrap"><div class="aging-bar" :style="{ width: agingBarWidth(b.amount) + '%' }"></div></div>
          <div class="aging-value"><span class="aging-count">{{ $t('order.entryCount', { n: b.count }) }}</span><span class="aging-amount">¥{{ (b.amount || 0).toLocaleString() }}</span></div>
        </div>
        <div v-if="agingData.dso !== undefined" style="margin-top:8px;font-size:13px;color:var(--text-secondary)">{{ $t('ar.dsoLabel') }}<b>{{ agingData.dso }}</b> {{ $t('common.days') }}</div>
      </div>
    </template>

    <!-- 预警 Tab -->
    <template v-if="tab === 'alerts' && !loading">
      <div class="alert-list">
        <div v-for="(a, i) in alerts" :key="i" class="alert-item" :class="a.level || a.severity || 'warning'">
          <div class="alert-icon">{{ { critical: '⛔', danger: '⚠', warning: '⚠' }[a.level || a.severity] || 'ℹ' }}</div>
          <div class="alert-body">
            <div class="alert-title">{{ a.title || a.message }}</div>
            <div class="alert-desc">{{ a.desc || a.detail || '' }}</div>
          </div>
        </div>
        <div v-if="!alerts.length" style="text-align:center;color:var(--text-tertiary);padding:24px">{{ $t('ar.noAlerts') }}</div>
      </div>
    </template>

    <!-- 统计分析 Tab -->
    <template v-if="tab === 'stats' && !loading">
      <div class="contract-summary" style="margin-bottom:16px">
        <div class="stat-card"><div class="stat-label">{{ $t('order.totalPlanned') }}</div><div class="stat-value">¥{{ (stats.totalPlanned || 0).toLocaleString() }}</div></div>
        <div class="stat-card info"><div class="stat-label">{{ $t('order.paid') }}</div><div class="stat-value">¥{{ (stats.totalReceived || 0).toLocaleString() }}</div></div>
        <div class="stat-card danger"><div class="stat-label">{{ $t('ar.overdueAmount') }}</div><div class="stat-value">¥{{ (stats.totalOverdue || 0).toLocaleString() }}</div></div>
        <div class="stat-card accent"><div class="stat-label">{{ $t('ar.collectionRate') }}</div><div class="stat-value">{{ (stats.collectionRate || 0).toFixed(1) }}%</div></div>
        <div class="stat-card danger"><div class="stat-label">{{ $t('order.overdueRate') }}</div><div class="stat-value">{{ (stats.overdueRate || 0).toFixed(1) }}%</div></div>
      </div>
      <h3 style="margin:16px 0 8px">{{ $t('order.productAnalysis') }}</h3>
      <div class="table-wrap">
        <table class="table">
          <thead><tr><th>{{ $t('order.product') }}</th><th>{{ $t('order.category') }}</th><th>{{ $t('order.salesVolume') }}</th><th>{{ $t('order.revenue') }}</th><th>{{ $t('order.profit') }}</th><th>{{ $t('order.margin') }}</th></tr></thead>
          <tbody>
            <tr v-for="p in productStats" :key="p.name">
              <td>{{ p.name }}</td>
              <td>{{ { product: $t('order.product'), service: $t('order.catService'), solution: $t('order.catSolution') }[p.category] || p.category || '-' }}</td>
              <td>{{ p.quantity }}</td>
              <td style="font-weight:600">¥{{ (p.revenue || 0).toLocaleString() }}</td>
              <td>¥{{ (p.profit || 0).toLocaleString() }}</td>
              <td :style="{ color: p.margin < 0 ? 'var(--danger-color)' : 'inherit' }">{{ (p.margin || 0).toFixed(1) }}%</td>
            </tr>
            <tr v-if="!productStats.length"><td colspan="6" style="text-align:center;color:var(--text-tertiary)">{{ $t('order.noOrderItemData') }}</td></tr>
          </tbody>
        </table>
      </div>
      <h3 style="margin:20px 0 8px">{{ $t('order.paymentForecast') }}
        <button class="btn" style="float:right" @click="loadForecast">{{ $t('order.refreshForecast') }}</button>
      </h3>
      <div class="contract-summary" style="margin-bottom:12px">
        <div class="stat-card"><div class="stat-label">{{ $t('order.forecastTotal') }}</div><div class="stat-value">¥{{ (forecast.totalForecast || 0).toLocaleString() }}</div></div>
        <div class="stat-card info"><div class="stat-label">{{ $t('order.avgCycle') }}</div><div class="stat-value">{{ $t('order.dayCount', { n: forecast.avgCycleDays || 30 }) }}</div></div>
      </div>
      <div class="table-wrap">
        <table class="table">
          <thead><tr><th>{{ $t('order.month') }}</th><th>{{ $t('order.forecastAmount') }}</th></tr></thead>
          <tbody>
            <tr v-for="(amount, month) in forecast.monthly" :key="month">
              <td>{{ month }}</td>
              <td style="font-weight:600">¥{{ (amount || 0).toLocaleString() }}</td>
            </tr>
            <tr v-if="!forecast.monthly || !Object.keys(forecast.monthly).length"><td colspan="2" style="text-align:center;color:var(--text-tertiary)">{{ $t('order.noForecast') }}</td></tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- 新建订单弹窗 -->
    <div v-if="createOrderModal.show" class="modal-overlay" @click.self="createOrderModal.show = false">
      <div class="modal">
        <div class="modal-header"><h3>{{ $t('order.addOrder') }}</h3><button class="modal-close" @click="createOrderModal.show = false">×</button></div>
        <div class="modal-body">
          <div class="form-group"><label>{{ $t('order.relatedContract') }} *</label>
            <select class="form-input" v-model="createOrderModal.contractId">
              <option value="">{{ $t('order.selectContract') }}</option>
              <option v-for="ct in contracts" :key="ct.id" :value="ct.id">{{ ct.name }}（¥{{ (ct.amount || 0).toLocaleString() }}）</option>
            </select>
          </div>
          <div class="form-group"><label>{{ $t('order.orderType') }}</label>
            <select class="form-input" v-model="createOrderModal.orderType">
              <option value="new">{{ $t('order.type_new') }}</option><option value="renewal">{{ $t('order.type_renewal') }}</option>
              <option value="upsell">{{ $t('order.type_upsell') }}</option><option value="cross_sell">{{ $t('order.type_crossSell') }}</option>
            </select>
          </div>
          <div class="form-group"><label>{{ $t('order.orderAmount') }} *</label><input class="form-input" type="number" v-model.number="createOrderModal.amount" /></div>
          <div class="form-group"><label>{{ $t('order.remark') }}</label><input class="form-input" v-model="createOrderModal.remark" /></div>
        </div>
        <div class="modal-footer">
          <button class="btn" @click="createOrderModal.show = false">{{ $t('common.cancel') }}</button>
          <button class="btn btn-primary" @click="submitCreateOrder">{{ $t('order.create') }}</button>
        </div>
      </div>
    </div>

    <!-- 新建开票申请弹窗 -->
    <div v-if="createInvoiceModal.show" class="modal-overlay" @click.self="createInvoiceModal.show = false">
      <div class="modal">
        <div class="modal-header"><h3>{{ $t('order.addInvoiceRequest') }}</h3><button class="modal-close" @click="createInvoiceModal.show = false">×</button></div>
        <div class="modal-body">
          <div class="form-group"><label>{{ $t('order.relatedContract') }} *</label>
            <select class="form-input" v-model="createInvoiceModal.contractId" @change="fillInvoiceCustomer">
              <option value="">{{ $t('order.selectContract') }}</option>
              <option v-for="ct in contracts" :key="ct.id" :value="ct.id">{{ ct.name }}</option>
            </select>
          </div>
          <div class="form-group"><label>{{ $t('invoice.amount') }} *</label><input class="form-input" type="number" v-model.number="createInvoiceModal.amount" /></div>
          <div class="form-group"><label>{{ $t('order.invoiceType') }}</label>
            <select class="form-input" v-model="createInvoiceModal.invoiceType">
              <option value="special">{{ $t('order.vatSpecial') }}</option><option value="common">{{ $t('order.vatGeneral') }}</option><option value="electronic">{{ $t('invoice.electronic') }}</option>
            </select>
          </div>
          <div class="form-group"><label>{{ $t('invoice.buyerName') }}</label><input class="form-input" v-model="createInvoiceModal.buyerName" /></div>
          <div class="form-group"><label>{{ $t('invoice.buyerTaxNo') }}</label><input class="form-input" v-model="createInvoiceModal.buyerTaxNo" /></div>
        </div>
        <div class="modal-footer">
          <button class="btn" @click="createInvoiceModal.show = false">{{ $t('common.cancel') }}</button>
          <button class="btn btn-primary" @click="submitCreateInvoice">{{ $t('order.create') }}</button>
        </div>
      </div>
    </div>

    <!-- 登记回款弹窗 -->
    <div v-if="createPaymentModal.show" class="modal-overlay" @click.self="createPaymentModal.show = false">
      <div class="modal">
        <div class="modal-header"><h3>{{ $t('payment.addPayment') }}</h3><button class="modal-close" @click="createPaymentModal.show = false">×</button></div>
        <div class="modal-body">
          <div class="form-group"><label>{{ $t('order.relatedContract') }} *</label>
            <select class="form-input" v-model="createPaymentModal.contractId">
              <option value="">{{ $t('order.selectContract') }}</option>
              <option v-for="ct in contracts" :key="ct.id" :value="ct.id">{{ ct.name }}</option>
            </select>
          </div>
          <div class="form-group"><label>{{ $t('order.paymentAmount') }} *</label><input class="form-input" type="number" v-model.number="createPaymentModal.amount" /></div>
          <div class="form-group"><label>{{ $t('order.paymentDate') }} *</label><input class="form-input" type="date" v-model="createPaymentModal.paymentDate" /></div>
          <div class="form-group"><label>{{ $t('order.method') }}</label>
            <select class="form-input" v-model="createPaymentModal.method">
              <option value="bank_transfer">{{ $t('payment.bankTransfer') }}</option><option value="check">{{ $t('payment.cheque') }}</option><option value="cash">{{ $t('payment.cash') }}</option><option value="other">{{ $t('common.other') }}</option>
            </select>
          </div>
          <div class="form-group"><label>{{ $t('order.bankReferenceNo') }}</label><input class="form-input" v-model="createPaymentModal.referenceNo" /></div>
        </div>
        <div class="modal-footer">
          <button class="btn" @click="createPaymentModal.show = false">{{ $t('common.cancel') }}</button>
          <button class="btn btn-primary" @click="submitCreatePayment">{{ $t('order.register') }}</button>
        </div>
      </div>
    </div>

    <!-- 回款跟踪弹窗 -->
    <div v-if="planModal.show" class="modal-overlay" @click.self="planModal.show = false">
      <div class="modal">
        <div class="modal-header"><h3>{{ $t('order.planTracking', { n: planModal.plan.installmentNo }) }}</h3><button class="modal-close" @click="planModal.show = false">×</button></div>
        <div class="modal-body">
          <div class="form-group"><label>{{ $t('order.expectedPayDate') }}</label><input class="form-input" type="date" v-model="planModal.expectedDate" /></div>
          <div class="form-group"><label>{{ $t('order.remark') }}</label><input class="form-input" v-model="planModal.remark" /></div>
        </div>
        <div class="modal-footer">
          <button class="btn" @click="planModal.show = false">{{ $t('common.cancel') }}</button>
          <button class="btn btn-primary" @click="submitPlanTracking">{{ $t('common.save') }}</button>
        </div>
      </div>
    </div>

    <!-- 催收记录弹窗 -->
    <div v-if="dunningModal.show" class="modal-overlay" @click.self="dunningModal.show = false">
      <div class="modal">
        <div class="modal-header"><h3>{{ $t('order.addDunningFollowUp') }}</h3><button class="modal-close" @click="dunningModal.show = false">×</button></div>
        <div class="modal-body">
          <div class="form-group"><label>{{ $t('order.relatedContract') }} *</label>
            <select class="form-input" v-model="dunningModal.contractId">
              <option value="">{{ $t('order.selectContract') }}</option>
              <option v-for="ct in contracts" :key="ct.id" :value="ct.id">{{ ct.name }}</option>
            </select>
          </div>
          <div class="form-group"><label>{{ $t('order.dunningStage') }}</label>
            <select class="form-input" v-model="dunningModal.stage">
              <option value="L1">{{ $t('order.stageL1') }}</option><option value="L2">{{ $t('order.stageL2') }}</option><option value="L3">{{ $t('order.stageL3') }}</option><option value="L4">{{ $t('order.stageL4') }}</option>
            </select>
          </div>
          <div class="form-group"><label>{{ $t('ar.actionType') }}</label>
            <select class="form-input" v-model="dunningModal.method">
              <option value="phone">{{ $t('order.methodPhone') }}</option><option value="email">{{ $t('order.methodEmail') }}</option><option value="letter">{{ $t('order.methodLetter') }}</option><option value="visit">{{ $t('order.methodVisit') }}</option>
            </select>
          </div>
          <div class="form-group"><label>{{ $t('order.dunningContent') }}</label><input class="form-input" v-model="dunningModal.content" /></div>
          <div class="form-group"><label>{{ $t('order.result') }}</label>
            <select class="form-input" v-model="dunningModal.result">
              <option value="promised">{{ $t('order.resultPromised') }}</option><option value="disputed">{{ $t('order.resultDisputed') }}</option><option value="unreachable">{{ $t('order.resultUnreachable') }}</option><option value="paid">{{ $t('order.paid') }}</option><option value="other">{{ $t('common.other') }}</option>
            </select>
          </div>
          <div class="form-group"><label>{{ $t('order.promisedDate') }}</label><input class="form-input" type="date" v-model="dunningModal.promisedDate" /></div>
          <div class="form-group"><label>{{ $t('order.nextAction') }}</label><input class="form-input" v-model="dunningModal.nextStep" :placeholder="$t('order.nextActionPlaceholder')" /></div>
        </div>
        <div class="modal-footer">
          <button class="btn" @click="dunningModal.show = false">{{ $t('common.cancel') }}</button>
          <button class="btn btn-primary" @click="submitCreateDunning">{{ $t('common.save') }}</button>
        </div>
      </div>
    </div>

    <!-- 生成对账单弹窗 -->
    <div v-if="reconModal.show" class="modal-overlay" @click.self="reconModal.show = false">
      <div class="modal">
        <div class="modal-header"><h3>{{ $t('order.generateRecon') }}</h3><button class="modal-close" @click="reconModal.show = false">×</button></div>
        <div class="modal-body">
          <div class="form-group"><label>{{ $t('order.customer') }} *</label>
            <select class="form-input" v-model="reconModal.customerId">
              <option value="">{{ $t('order.selectCustomer') }}</option>
              <option v-for="cu in customers" :key="cu.id" :value="cu.id">{{ cu.name }}</option>
            </select>
          </div>
          <div class="form-group"><label>{{ $t('order.periodStart') }} *</label><input class="form-input" type="date" v-model="reconModal.periodStart" /></div>
          <div class="form-group"><label>{{ $t('order.periodEnd') }} *</label><input class="form-input" type="date" v-model="reconModal.periodEnd" /></div>
        </div>
        <div class="modal-footer">
          <button class="btn" @click="reconModal.show = false">{{ $t('common.cancel') }}</button>
          <button class="btn btn-primary" @click="submitGenerateRecon">{{ $t('order.generate') }}</button>
        </div>
      </div>
    </div>

    <!-- 对账确认弹窗 -->
    <div v-if="confirmReconModal.show" class="modal-overlay" @click.self="confirmReconModal.show = false">
      <div class="modal">
        <div class="modal-header"><h3>{{ $t('order.reconConfirmTitle') }}</h3><button class="modal-close" @click="confirmReconModal.show = false">×</button></div>
        <div class="modal-body">
          <p style="font-size:13px;color:var(--text-secondary)">{{ $t('order.systemArBalance') }}：¥{{ (confirmReconModal.systemAmount || 0).toLocaleString() }}</p>
          <div class="form-group"><label>{{ $t('order.customerAmount') }} *</label><input class="form-input" type="number" v-model.number="confirmReconModal.customerAmount" /></div>
        </div>
        <div class="modal-footer">
          <button class="btn" @click="confirmReconModal.show = false">{{ $t('common.cancel') }}</button>
          <button class="btn btn-primary" @click="submitConfirmRecon">{{ $t('common.confirm') }}</button>
        </div>
      </div>
    </div>

    <!-- 坏账申请弹窗 -->
    <div v-if="badDebtModal.show" class="modal-overlay" @click.self="badDebtModal.show = false">
      <div class="modal">
        <div class="modal-header"><h3>{{ $t('order.addBadDebt') }}</h3><button class="modal-close" @click="badDebtModal.show = false">×</button></div>
        <div class="modal-body">
          <div class="form-group"><label>{{ $t('order.relatedContract') }} *</label>
            <select class="form-input" v-model="badDebtModal.contractId">
              <option value="">{{ $t('order.selectContract') }}</option>
              <option v-for="ct in contracts" :key="ct.id" :value="ct.id">{{ ct.name }}</option>
            </select>
          </div>
          <div class="form-group"><label>{{ $t('order.badDebtAmount') }} *</label><input class="form-input" type="number" v-model.number="badDebtModal.amount" /></div>
          <div class="form-group"><label>{{ $t('order.provisionRatioAging') }}</label><input class="form-input" type="number" v-model.number="badDebtModal.provisionRatio" /></div>
          <div class="form-group"><label>{{ $t('order.reason') }}</label><input class="form-input" v-model="badDebtModal.reason" /></div>
        </div>
        <div class="modal-footer">
          <button class="btn" @click="badDebtModal.show = false">{{ $t('common.cancel') }}</button>
          <button class="btn btn-primary" @click="submitCreateBadDebt">{{ $t('order.submit') }}</button>
        </div>
      </div>
    </div>

    <!-- 催收动作弹窗（应收既有） -->
    <div v-if="collectionModal.show" class="modal-overlay" @click.self="collectionModal.show = false">
      <div class="modal">
        <div class="modal-header"><h3>{{ $t('ar.collectionAction') }}</h3><button class="modal-close" @click="collectionModal.show = false">×</button></div>
        <div class="modal-body">
          <div class="form-group"><label>{{ $t('ar.actionLabel') }}</label>
            <select class="form-input" v-model="collectionModal.action">
              <option value="call">{{ $t('ar.actionCall') }}</option><option value="email">{{ $t('ar.actionEmail') }}</option><option value="letter">{{ $t('ar.actionLetter') }}</option><option value="visit">{{ $t('ar.actionVisit') }}</option>
            </select>
          </div>
          <div class="form-group"><label>{{ $t('order.remark') }}</label><input class="form-input" v-model="collectionModal.note" /></div>
        </div>
        <div class="modal-footer">
          <button class="btn" @click="collectionModal.show = false">{{ $t('common.cancel') }}</button>
          <button class="btn btn-primary" @click="submitCollectionAction">{{ $t('order.submit') }}</button>
        </div>
      </div>
    </div>

    <!-- 关闭订单弹窗 -->
    <div v-if="closeOrderModal.show" class="modal-overlay" @click.self="closeOrderModal.show = false">
      <div class="modal">
        <div class="modal-header"><h3>{{ $t('order.closeOrder') }}</h3><button class="modal-close" @click="closeOrderModal.show = false">×</button></div>
        <div class="modal-body">
          <p style="font-size:13px;color:var(--text-secondary)">{{ $t('order.closeOrderConfirm', { no: closeOrderModal.orderNumber }) }}</p>
          <div class="form-group"><label>{{ $t('order.closeReason') }}</label><input class="form-input" v-model="closeOrderModal.reason" :placeholder="$t('order.closeReasonPlaceholder')" /></div>
        </div>
        <div class="modal-footer">
          <button class="btn" @click="closeOrderModal.show = false">{{ $t('common.cancel') }}</button>
          <button class="btn btn-primary" @click="submitCloseOrder">{{ $t('order.confirmClose') }}</button>
        </div>
      </div>
    </div>

    <!-- 回款凭证弹窗 -->
    <div v-if="evidenceModal.show" class="modal-overlay" @click.self="evidenceModal.show = false">
      <div class="modal">
        <div class="modal-header"><h3>{{ $t('order.paymentEvidence') }}</h3><button class="modal-close" @click="evidenceModal.show = false">×</button></div>
        <div class="modal-body">
          <p style="font-size:13px;color:var(--text-secondary)">{{ $t('order.evidenceHint') }}</p>
          <div class="form-group">
            <textarea class="form-input" rows="5" v-model="evidenceModal.urlsText" placeholder="https://example.com/receipt1.jpg&#10;https://example.com/receipt2.jpg"></textarea>
          </div>
        </div>
        <div class="modal-footer">
          <button class="btn" @click="evidenceModal.show = false">{{ $t('common.cancel') }}</button>
          <button class="btn btn-primary" @click="submitEvidence">{{ $t('common.save') }}</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useDataStore } from '@/stores/data'
import { api } from '@/stores/app'
import AIResultPanel from '@/components/common/AIResultPanel.vue'
import { useToast } from '@/composables/useToast'

const { t } = useI18n()
const store = useDataStore()
const toast = useToast()
const loading = ref(false)
const tab = ref('orders')
const orders = ref([])
const invoices = ref([])
const payments = ref([])
const plans = ref([])
const dunnings = ref([])
const recons = ref([])
const badDebts = ref([])
const receivables = ref([])
const agingData = ref({})
const alerts = ref([])
const stats = ref({})
const productStats = ref([])
const provisions = ref([])
const forecast = ref({})
const contracts = ref([])
const customers = ref([])
const collectionModal = ref({ show: false, arId: '', action: 'call', note: '' })
const closeOrderModal = ref({ show: false, orderId: '', orderNumber: '', reason: '' })
const evidenceModal = ref({ show: false, paymentId: '', urlsText: '' })

const orderSearch = ref('')
const orderStatus = ref('all')

// 发票搜索过滤
const invoiceSearch = ref('')
const invoiceStatusFilter = ref('')
const invoiceTypeFilter = ref('')

// 应收搜索过滤
const arSearch = ref('')
const arStatusFilter = ref('')

// 催收效果
const collectionEffectiveness = ref({})

const createOrderModal = ref({ show: false, contractId: '', orderType: 'new', amount: 0, remark: '' })
const createInvoiceModal = ref({ show: false, contractId: '', customerId: '', amount: 0, invoiceType: 'special', buyerName: '', buyerTaxNo: '' })
const createPaymentModal = ref({ show: false, contractId: '', amount: 0, paymentDate: '', method: 'bank_transfer', referenceNo: '' })
const planModal = ref({ show: false, plan: {}, expectedDate: '', remark: '' })
const dunningModal = ref({ show: false, contractId: '', stage: 'L1', method: 'phone', content: '', result: 'promised', promisedDate: '', nextStep: '' })
const reconModal = ref({ show: false, customerId: '', periodStart: '', periodEnd: '' })
const confirmReconModal = ref({ show: false, id: '', systemAmount: 0, customerAmount: 0 })
const badDebtModal = ref({ show: false, contractId: '', amount: 0, provisionRatio: 0, reason: '', arId: '' })

const filteredOrders = computed(() => {
  let list = orders.value
  if (orderSearch.value) {
    const s = orderSearch.value.toLowerCase()
    list = list.filter(o => o.orderNumber?.toLowerCase().includes(s))
  }
  if (orderStatus.value !== 'all') list = list.filter(o => o.status === orderStatus.value)
  return list
})

const totalOrders = computed(() => orders.value.reduce((s, o) => s + (o.finalAmount || o.totalAmount || 0), 0))
const totalInvoiced = computed(() => invoices.value.reduce((s, i) => s + (i.amount || 0), 0))
const totalPaid = computed(() => receivables.value.reduce((s, ar) => s + (ar.receivedAmount || 0), 0))
const overdueAmount = computed(() => receivables.value.filter(ar => ar.status === 'overdue').reduce((s, ar) => s + (ar.balance || 0), 0))

// 发票过滤与统计
const filteredInvoices = computed(() => {
  let list = invoices.value
  if (invoiceSearch.value.trim()) {
    const q = invoiceSearch.value.trim().toLowerCase()
    list = list.filter(inv =>
      (inv.invoiceNumber || '').toLowerCase().includes(q) ||
      (inv.buyerName || '').toLowerCase().includes(q)
    )
  }
  if (invoiceStatusFilter.value) list = list.filter(inv => inv.status === invoiceStatusFilter.value)
  if (invoiceTypeFilter.value) list = list.filter(inv => inv.invoiceType === invoiceTypeFilter.value)
  return list
})

const invoiceStats = computed(() => ({
  total: invoices.value.reduce((s, inv) => s + (inv.amount || 0), 0),
  issued: invoices.value.filter(inv => ['issued', 'sent', 'received'].includes(inv.status)).length,
  pending: invoices.value.filter(inv => ['draft', 'approved'].includes(inv.status)).length,
  voided: invoices.value.filter(inv => inv.status === 'voided').length,
}))

// 应收过滤与统计
const filteredReceivables = computed(() => {
  let list = receivables.value
  if (arSearch.value.trim()) {
    const q = arSearch.value.trim().toLowerCase()
    list = list.filter(ar =>
      (ar.customerName || '').toLowerCase().includes(q) ||
      (ar.contractNo || '').toLowerCase().includes(q) ||
      (ar.contractId || '').toLowerCase().includes(q)
    )
  }
  if (arStatusFilter.value) {
    list = list.filter(ar => {
      if (arStatusFilter.value === 'paid') return ar.balance <= 0 || ar.status === 'paid'
      if (arStatusFilter.value === 'overdue') return ar.status === 'overdue'
      if (arStatusFilter.value === 'pending') return ar.balance > 0 && ar.status !== 'overdue' && ar.status !== 'paid'
      return true
    })
  }
  return list
})

const arStats = computed(() => ({
  total: receivables.value.reduce((s, ar) => s + (ar.originalAmount || 0), 0),
  received: receivables.value.reduce((s, ar) => s + (ar.receivedAmount || 0), 0),
  pending: receivables.value.filter(ar => ar.balance > 0 && ar.status !== 'overdue').reduce((s, ar) => s + (ar.balance || 0), 0),
  overdue: receivables.value.filter(ar => ar.status === 'overdue').reduce((s, ar) => s + (ar.balance || 0), 0),
}))

// 催收时间线（按时间倒序）
const sortedDunnings = computed(() => {
  return [...dunnings.value].sort((a, b) => {
    const da = new Date(a.createdAt || 0)
    const db = new Date(b.createdAt || 0)
    return db - da
  })
})

function orderTypeLabel(ty) { return { new: t('order.type_new'), standard: t('order.type_standard'), renewal: t('order.type_renewal'), upsell: t('order.type_upsell'), cross_sell: t('order.type_crossSell') }[ty] || ty || '-' }
function orderStatusLabel(s) { return { draft: t('order.draft'), approved: t('order.approved'), confirmed: t('order.confirmed'), shipping: t('order.shipping'), delivered: t('order.delivered'), completed: t('order.status_completed'), canceled: t('order.cancelled'), closed: t('order.closed') }[s] || s }
function orderStatusBadge(s) {
  return { draft: 'badge-default', approved: 'badge-info', confirmed: 'badge-info', shipping: 'badge-warning', delivered: 'badge-success', completed: 'badge-success', canceled: 'badge-danger', closed: 'badge-default' }[s] || 'badge-default'
}
function invoiceStatusLabel(s) { return { draft: t('order.draft'), approved: t('order.approved'), issued: t('order.invoiceIssued'), sent: t('order.invoiceSent'), received: t('invoice.received'), voided: t('invoice.cancelled'), red_flushed: t('order.redFlushed') }[s] || s }
function invoiceStatusBadge(s) {
  return { draft: 'badge-default', approved: 'badge-info', issued: 'badge-success', sent: 'badge-warning', received: 'badge-success', voided: 'badge-danger', red_flushed: 'badge-danger' }[s] || 'badge-default'
}
function payBadge(s) { return { pending: 'badge-warning', confirmed: 'badge-success', rejected: 'badge-danger' }[s] || 'badge-default' }
function planBadge(s) { return { pending: 'badge-warning', invoiced: 'badge-info', paid: 'badge-success', overdue: 'badge-danger' }[s] || 'badge-default' }
function remindLabel(s) { return { '': t('order.remindNone'), '14': t('order.remind14'), '7': t('order.remind7'), '0': t('order.remindDue'), overdue: t('order.remindOverdue') }[s || ''] || s || t('order.remindNone') }
function remindBadge(s) { return { '': 'badge-default', '14': 'badge-info', '7': 'badge-warning', '0': 'badge-danger', overdue: 'badge-danger' }[s || ''] || 'badge-default' }
function arStatusLabel(ar) {
  if (ar.status === 'bad_debt') return t('ar.stBadDebt')
  if (ar.balance <= 0 || ar.status === 'paid') return t('ar.settled')
  if (ar.status === 'overdue') return t('ar.stOverdue')
  if ((ar.receivedAmount || 0) > 0) return t('ar.partial')
  return t('ar.unpaid')
}
function arBadge(ar) {
  if (ar.status === 'bad_debt') return 'badge-danger'
  if (ar.balance <= 0 || ar.status === 'paid') return 'badge-success'
  if (ar.status === 'overdue') return 'badge-danger'
  if ((ar.receivedAmount || 0) > 0) return 'badge-warning'
  return 'badge-info'
}

async function loadLookups() {
  if (!contracts.value.length) {
    try { contracts.value = await store.fetchContracts() } catch (e) { contracts.value = [] }
  }
  if (!customers.value.length) {
    try { customers.value = await store.fetchCustomers() } catch (e) { customers.value = [] }
  }
}

async function loadData() {
  loading.value = true
  try {
    if (tab.value === 'orders') {
      orders.value = store._unwrap(await api.get('/all/orders'))
    } else if (tab.value === 'invoices') {
      invoices.value = await store.fetchInvoices()
    } else if (tab.value === 'payments') {
      payments.value = store._unwrap(await api.get('/all/payments'))
    } else if (tab.value === 'plans') {
      plans.value = store._unwrap(await api.get('/payment-plans'))
    } else if (tab.value === 'dunning') {
      const [dRes, ceRes] = await Promise.all([
        api.get('/dunning-records'),
        api.get('/ar/collection-effectiveness').catch(() => ({ data: { data: {} } })),
      ])
      dunnings.value = store._unwrap(dRes)
      collectionEffectiveness.value = ceRes.data.data || {}
    } else if (tab.value === 'receivables') {
      receivables.value = await store.fetchAccountsReceivable()
    } else if (tab.value === 'recon') {
      recons.value = store._unwrap(await api.get('/reconciliation-statements'))
    } else if (tab.value === 'baddebts') {
      badDebts.value = store._unwrap(await api.get('/bad-debts'))
      provisions.value = store._unwrap(await api.get('/bad-debt-provisions'))
    } else if (tab.value === 'aging') {
      agingData.value = store._unwrap(await api.get('/ar/aging-analysis'))
    } else if (tab.value === 'alerts') {
      alerts.value = store._unwrap(await api.get('/ar/alerts'))
    } else if (tab.value === 'stats') {
      stats.value = store._unwrap(await api.get('/ar/collection-stats'))
      const pa = store._unwrap(await api.get('/reports/product-analysis'))
      productStats.value = pa.products || []
      forecast.value = store._unwrap(await api.get('/ar/payment-forecast'))
    }
  } catch (e) { console.error(e) }
  loading.value = false
}

function agingBarWidth(amount) {
  const max = Math.max(...Object.values(agingData.value.buckets || {}).map(b => b.amount || 0), 1)
  return Math.round((amount || 0) / max * 100)
}

async function recalculateAging() {
  try { await api.post('/ar/recalculate-aging'); await loadData() } catch (e) { console.error(e) }
}

// ── 订单操作 ──
function openCreateOrder() { createOrderModal.value = { show: true, contractId: '', orderType: 'new', amount: 0, remark: '' }; loadLookups() }
async function submitCreateOrder() {
  const m = createOrderModal.value
  if (!m.contractId || !m.amount) { alert(t('order.selectContractAmount')); return }
  const ct = contracts.value.find(c => c.id === m.contractId)
  try {
    await api.post(`/contracts/${m.contractId}/orders`, {
      orderType: m.orderType, totalAmount: m.amount, finalAmount: m.amount,
      customerId: ct?.customerId || '', status: 'draft',
      ownerId: ct?.ownerId || '', remark: m.remark
    })
    m.show = false
    await loadData()
  } catch (e) { alert(e?.response?.data?.message || t('order.createFailed')) }
}
async function submitOrderApproval(o) {
  try { await api.post(`/orders/${o.id}/submit-approval`); await loadData() } catch (e) { alert(e?.response?.data?.message || t('order.submitFailed')) }
}
async function signoffOrder(o) {
  if (!confirm(t('order.signoffOrderNoConfirm', { no: o.orderNumber }))) return
  try { await api.post(`/orders/${o.id}/signoff`); await loadData() } catch (e) { alert(e?.response?.data?.message || t('order.signoffFailed')) }
}

// ── 开票操作 ──
function openCreateInvoice() { createInvoiceModal.value = { show: false, contractId: '', customerId: '', amount: 0, invoiceType: 'special', buyerName: '', buyerTaxNo: '' }; createInvoiceModal.value.show = true; loadLookups() }
function fillInvoiceCustomer() {
  const ct = contracts.value.find(c => c.id === createInvoiceModal.value.contractId)
  if (ct) {
    createInvoiceModal.value.customerId = ct.customerId
    createInvoiceModal.value.buyerName = ct.customerName || ''
  }
}
async function submitCreateInvoice() {
  const m = createInvoiceModal.value
  if (!m.contractId || !m.amount) { alert(t('order.selectContractAmount')); return }
  try {
    await api.post('/invoices', {
      contractId: m.contractId, customerId: m.customerId, amount: m.amount,
      invoiceType: m.invoiceType, buyerName: m.buyerName, buyerTaxNo: m.buyerTaxNo, status: 'draft'
    })
    m.show = false
    await loadData()
  } catch (e) { alert(e?.response?.data?.message || t('order.createFailed')) }
}
async function submitInvoiceApproval(inv) {
  try { await api.post(`/invoices/${inv.id}/submit`); await loadData() } catch (e) { alert(e?.response?.data?.message || t('order.submitFailed')) }
}
async function invoiceAction(inv, action) {
  const labels = { issue: t('order.issueBtn'), send: t('order.sendBtn'), receive: t('order.signoff'), red_flush: t('order.redFlush'), void: t('order.voidBtn') }
  if (!confirm(t('order.invoiceActionConfirm', { no: inv.invoiceNumber, action: labels[action] }))) return
  try { await api.post(`/invoices/${inv.id}/action`, { action }); await loadData() } catch (e) { alert(e?.response?.data?.message || t('order.operationFailed')) }
}

// ── 回款操作 ──
function openCreatePayment() { createPaymentModal.value = { show: true, contractId: '', amount: 0, paymentDate: new Date().toISOString().slice(0, 10), method: 'bank_transfer', referenceNo: '' }; loadLookups() }
async function submitCreatePayment() {
  const m = createPaymentModal.value
  if (!m.contractId || !m.amount || !m.paymentDate) { alert(t('order.fillPaymentFields')); return }
  const ct = contracts.value.find(c => c.id === m.contractId)
  try {
    await api.post(`/contracts/${m.contractId}/payments`, {
      customerId: ct?.customerId || '', amount: m.amount, paymentDate: m.paymentDate,
      paymentMethod: m.method, referenceNo: m.referenceNo, status: 'pending'
    })
    m.show = false
    await loadData()
  } catch (e) { alert(e?.response?.data?.message || t('order.registerFailed')) }
}
async function confirmPayment(p, status) {
  try { await api.put(`/payments/${p.id}`, { status }); await loadData() } catch (e) { alert(e?.response?.data?.message || t('order.operationFailed')) }
}

// ── 回款计划跟踪 ──
function openPlanTracking(p) { planModal.value = { show: true, plan: p, expectedDate: p.expectedDate || '', remark: '' } }
async function submitPlanTracking() {
  const m = planModal.value
  try {
    await api.put(`/payment-plans/${m.plan.id}/tracking`, { expectedDate: m.expectedDate, remark: m.remark })
    m.show = false
    await loadData()
  } catch (e) { alert(e?.response?.data?.message || t('common.saveFailed')) }
}

// ── 催收记录 ──
function openCreateDunning() { dunningModal.value = { show: true, contractId: '', stage: 'L1', method: 'phone', content: '', result: 'promised', promisedDate: '', nextStep: '' }; loadLookups() }
async function submitCreateDunning() {
  const m = dunningModal.value
  if (!m.contractId) { alert(t('order.selectContract')); return }
  try {
    await api.post('/dunning-records', { contractId: m.contractId, stage: m.stage, method: m.method, content: m.content, result: m.result, promisedDate: m.promisedDate, nextStep: m.nextStep })
    m.show = false
    await loadData()
  } catch (e) { alert(e?.response?.data?.message || t('common.saveFailed')) }
}

// ── 对账 ──
function openGenerateRecon() {
  const today = new Date().toISOString().slice(0, 10)
  reconModal.value = { show: true, customerId: '', periodStart: today.slice(0, 8) + '01', periodEnd: today }
  loadLookups()
}
async function submitGenerateRecon() {
  const m = reconModal.value
  if (!m.customerId || !m.periodStart || !m.periodEnd) { alert(t('order.fillCustomerPeriod')); return }
  try {
    await api.post('/reconciliation-statements/generate', { customerId: m.customerId, periodStart: m.periodStart, periodEnd: m.periodEnd })
    m.show = false
    await loadData()
  } catch (e) { alert(e?.response?.data?.message || t('order.generateFailed')) }
}
function openConfirmRecon(s) { confirmReconModal.value = { show: true, id: s.id, systemAmount: s.systemAmount, customerAmount: s.systemAmount } }
async function submitConfirmRecon() {
  const m = confirmReconModal.value
  try {
    await api.post(`/reconciliation-statements/${m.id}/confirm`, { customerAmount: m.customerAmount })
    m.show = false
    await loadData()
  } catch (e) { alert(e?.response?.data?.message || t('order.confirmFailed')) }
}

// ── 坏账 ──
function openCreateBadDebt(ar) { badDebtModal.value = { show: true, contractId: ar?.contractId || '', amount: ar?.balance || 0, provisionRatio: 0, reason: '', arId: ar?.id || '' }; loadLookups() }
async function submitCreateBadDebt() {
  const m = badDebtModal.value
  if (!m.contractId || !m.amount) { alert(t('order.selectContractAmount')); return }
  try {
    await api.post('/bad-debts', { contractId: m.contractId, amount: m.amount, provisionRatio: m.provisionRatio || 0, reason: m.reason, arId: m.arId, status: 'submitted' })
    m.show = false
    await loadData()
  } catch (e) { alert(e?.response?.data?.message || t('order.submitFailed')) }
}
async function reviewBadDebt(b, approve) {
  if (!confirm(approve ? t('order.approveBadDebtConfirm') : t('order.rejectBadDebtConfirm'))) return
  try { await api.post(`/bad-debts/${b.id}/review`, { approve }); await loadData() } catch (e) { alert(e?.response?.data?.message || t('order.operationFailed')) }
}

// ── 应收催收动作（既有） ──
function showCollectionModal(ar) { collectionModal.value = { show: true, arId: ar.id, action: 'call', note: '' } }
async function submitCollectionAction() {
  try {
    await api.post(`/ar/${collectionModal.value.arId}/collection-action`, { action: collectionModal.value.action, note: collectionModal.value.note })
    collectionModal.value.show = false
    await loadData()
  } catch (e) { console.error(e) }
}

// ── 坏账计提 ──
async function batchProvision() {
  if (!confirm(t('order.batchProvisionConfirm'))) return
  try {
    const result = store._unwrap(await api.post('/bad-debt-provisions/calculate', {}))
    alert(t('order.provisionDone', { n: result.count || 0 }))
    await loadData()
  } catch (e) { alert(e?.response?.data?.message || t('ar.provisionFailed')) }
}
async function approveProvision(p) {
  if (!confirm(t('order.approveProvisionConfirm', { name: p.customerName || p.customerId }))) return
  try { await api.post(`/bad-debt-provisions/${p.id}/approve`); await loadData() } catch (e) { alert(e?.response?.data?.message || t('order.operationFailed')) }
}

// ── 订单关闭 ──
function openCloseOrder(o) { closeOrderModal.value = { show: true, orderId: o.id, orderNumber: o.orderNumber, reason: '' } }
async function submitCloseOrder() {
  const m = closeOrderModal.value
  if (!m.reason) { alert(t('order.fillCloseReason')); return }
  try { await api.post(`/orders/${m.orderId}/close`, { reason: m.reason }); m.show = false; await loadData() } catch (e) { alert(e?.response?.data?.message || t('order.closeFailed')) }
}

// ── 回款凭证 ──
function openEvidenceModal(p) {
  const existing = (p.evidenceUrls || []).join('\n')
  evidenceModal.value = { show: true, paymentId: p.id, urlsText: existing }
}
async function submitEvidence() {
  const urls = evidenceModal.value.urlsText.split('\n').map(s => s.trim()).filter(Boolean)
  try { await api.put(`/payments/${evidenceModal.value.paymentId}/evidence`, { evidenceUrls: urls }); evidenceModal.value.show = false; await loadData() } catch (e) { alert(e?.response?.data?.message || t('common.saveFailed')) }
}

// ── 回款预测 ──
async function loadForecast() {
  try { forecast.value = store._unwrap(await api.get('/ar/payment-forecast')) } catch (e) { console.error(e) }
}

watch(tab, loadData)
onMounted(loadData)

// ── Sprint12 AI 订单审查 ──
const aiCheckResult = ref(null)
const aiCheckLoading = ref(false)
async function handleAICheckOrder(order) {
  aiCheckLoading.value = true
  try {
    const result = await store.aiCheckOrder(order.id)
    aiCheckResult.value = { ...(typeof result === 'object' ? result : { summary: result }), _order: order }
    toast.success(t('order.aiCheckDone'))
  } catch (e) { toast.error(t('order.aiCheckFailed')) }
  finally { aiCheckLoading.value = false }
}
</script>

<style scoped>
.tab-bar { display: flex; gap: 4px; margin-bottom: 16px; border-bottom: 1px solid var(--border-color); flex-wrap: wrap; }
.tab-item { padding: 8px 16px; cursor: pointer; font-size: 14px; color: var(--text-secondary); border-bottom: 2px solid transparent; transition: all .2s; }
.tab-item.active { color: var(--primary-color); border-bottom-color: var(--primary-color); font-weight: 600; }
.tab-item:hover { color: var(--primary-color); }

.btn-link { background: none; border: none; color: var(--primary-color); cursor: pointer; font-size: 13px; padding: 2px 6px; }
.btn-link.danger { color: var(--danger-color); }
.btn-link:hover { text-decoration: underline; }

.aging-chart { display: flex; flex-direction: column; gap: 12px; }
.aging-bar-row { display: flex; align-items: center; gap: 12px; }
.aging-label { width: 80px; font-size: 13px; color: var(--text-secondary); }
.aging-bar-wrap { flex: 1; height: 24px; background: var(--bg-secondary); border-radius: 4px; overflow: hidden; }
.aging-bar { height: 100%; background: linear-gradient(90deg, var(--primary-color), var(--primary-light)); border-radius: 4px; transition: width 0.3s; }
.aging-value { display: flex; gap: 12px; min-width: 140px; justify-content: flex-end; }
.aging-count { font-size: 12px; color: var(--text-tertiary); }
.aging-amount { font-size: 13px; font-weight: 600; }

.alert-list { display: flex; flex-direction: column; gap: 8px; }
.alert-item { display: flex; align-items: center; gap: 12px; padding: 12px; background: var(--bg-secondary); border-radius: 8px; border-left: 3px solid var(--border-color); }
.alert-item.warning { border-left-color: var(--warning-color); }
.alert-item.danger { border-left-color: var(--danger-color); }
.alert-item.critical { border-left-color: var(--danger-color); background: var(--danger-bg); }
.alert-icon { font-size: 20px; }
.alert-body { flex: 1; }
.alert-title { font-weight: 500; margin-bottom: 4px; }
.alert-desc { font-size: 12px; color: var(--text-tertiary); }

.modal-overlay { position: fixed; inset: 0; background: rgba(0,0,0,0.5); display: flex; align-items: center; justify-content: center; z-index: 1000; }
.modal { background: var(--bg-primary); border-radius: 12px; width: 480px; max-width: 90vw; }
.modal-header { display: flex; justify-content: space-between; align-items: center; padding: 16px 20px; border-bottom: 1px solid var(--border-color); }
.modal-header h3 { margin: 0; }
.modal-close { background: none; border: none; font-size: 24px; cursor: pointer; color: var(--text-tertiary); }
.modal-body { padding: 20px; }
.modal-footer { display: flex; justify-content: flex-end; gap: 8px; padding: 16px 20px; border-top: 1px solid var(--border-color); }
.form-group { margin-bottom: 16px; }
.form-group label { display: block; margin-bottom: 6px; font-size: 13px; color: var(--text-secondary); }
.form-input { width: 100%; padding: 8px 12px; border: 1px solid var(--border-color); border-radius: 6px; background: var(--bg-primary); color: var(--text-primary); }

/* 统计卡片 */
.stat-cards { display: grid; grid-template-columns: repeat(auto-fit, minmax(160px, 1fr)); gap: 12px; }
.stat-card { background: var(--bg-secondary); border: 1px solid var(--border-color); border-radius: 8px; padding: 14px; display: flex; flex-direction: column; gap: 4px; }
.stat-label { font-size: 12px; color: var(--text-tertiary); }
.stat-value { font-size: 20px; font-weight: 700; color: var(--text-primary); }

/* 过滤栏 */
.filter-bar { display: flex; gap: 8px; align-items: center; flex-wrap: wrap; }

/* 催收时间线 */
.collection-timeline { display: flex; flex-direction: column; gap: 0; position: relative; padding-left: 24px; }
.collection-timeline::before { content: ''; position: absolute; left: 10px; top: 8px; bottom: 8px; width: 2px; background: var(--border-color); }
.timeline-item { display: flex; gap: 12px; position: relative; padding: 10px 0; }
.timeline-dot { width: 12px; height: 12px; border-radius: 50%; position: absolute; left: -20px; top: 14px; border: 2px solid var(--bg-primary); z-index: 1; }
.dot-info { background: #3b82f6; }
.dot-warning { background: #f59e0b; }
.dot-danger { background: #ef4444; }
.dot-critical { background: #8b0000; }
.dot-default { background: #9ca3af; }
.timeline-content { flex: 1; background: var(--bg-secondary); border: 1px solid var(--border-color); border-radius: 8px; padding: 12px; }
.timeline-header { display: flex; gap: 8px; align-items: center; flex-wrap: wrap; margin-bottom: 6px; }
.timeline-method { font-size: 13px; color: var(--text-secondary); font-weight: 500; }
.timeline-date { font-size: 12px; color: var(--text-tertiary); }
.timeline-operator { font-size: 12px; color: var(--text-tertiary); margin-left: auto; }
.timeline-body { font-size: 13px; color: var(--text-secondary); display: flex; gap: 8px; align-items: center; }
.timeline-result { color: var(--text-primary); font-weight: 500; }
.timeline-next { font-size: 12px; color: var(--primary-color); margin-top: 6px; padding-top: 6px; border-top: 1px dashed var(--border-color); }
</style>
