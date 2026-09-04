<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ $t('order.title') }}</h1>
        <p class="page-subtitle">{{ $t('app.subtitle') }}</p>
      </div>
      <div class="page-actions">
        <button class="btn btn-outline" @click="$router.push('/orders/board')">看板视图</button>
      </div>
    </div>

    <div class="contract-summary">
      <div class="stat-card"><div class="stat-label">{{ $t('order.totalAmount') }}</div><div class="stat-value">¥{{ totalOrders.toLocaleString() }}</div></div>
      <div class="stat-card accent"><div class="stat-label">{{ $t('invoice.title') }}</div><div class="stat-value">¥{{ totalInvoiced.toLocaleString() }}</div></div>
      <div class="stat-card info"><div class="stat-label">{{ $t('ar.totalReceived') }}</div><div class="stat-value">¥{{ totalPaid.toLocaleString() }}</div></div>
      <div class="stat-card danger"><div class="stat-label">{{ $t('ar.overdueAmount') }}</div><div class="stat-value">¥{{ overdueAmount.toLocaleString() }}</div></div>
      <div class="stat-card"><div class="stat-label">回款率</div><div class="stat-value">{{ (stats.collectionRate || 0).toFixed(1) }}%</div></div>
    </div>

    <div class="tab-bar">
      <div class="tab-item" :class="{ active: tab === 'orders' }" @click="tab = 'orders'">{{ $t('order.orders') }}</div>
      <div class="tab-item" :class="{ active: tab === 'invoices' }" @click="tab = 'invoices'">{{ $t('invoice.title') }}</div>
      <div class="tab-item" :class="{ active: tab === 'payments' }" @click="tab = 'payments'">{{ $t('payment.title') }}</div>
      <div class="tab-item" :class="{ active: tab === 'plans' }" @click="tab = 'plans'">回款计划</div>
      <div class="tab-item" :class="{ active: tab === 'dunning' }" @click="tab = 'dunning'">催收记录</div>
      <div class="tab-item" :class="{ active: tab === 'receivables' }" @click="tab = 'receivables'">{{ $t('ar.title') }}</div>
      <div class="tab-item" :class="{ active: tab === 'recon' }" @click="tab = 'recon'">对账</div>
      <div class="tab-item" :class="{ active: tab === 'baddebts' }" @click="tab = 'baddebts'">坏账</div>
      <div class="tab-item" :class="{ active: tab === 'aging' }" @click="tab = 'aging'">{{ $t('ar.agingAnalysis') }}</div>
      <div class="tab-item" :class="{ active: tab === 'alerts' }" @click="tab = 'alerts'">{{ $t('ar.alerts') }}</div>
      <div class="tab-item" :class="{ active: tab === 'stats' }" @click="tab = 'stats'">统计分析</div>
    </div>

    <div v-if="loading" style="text-align:center;padding:40px;color:var(--text-tertiary)">加载中...</div>

    <!-- 订单 Tab -->
    <template v-if="tab === 'orders' && !loading">
      <div class="customer-filters" style="margin-bottom:12px">
        <div class="search-box"><span class="search-icon">⌕</span><input class="form-input" v-model="orderSearch" :placeholder="$t('order.searchPlaceholder')" /></div>
        <div class="filter-chip" :class="{ active: orderStatus === 'all' }" @click="orderStatus = 'all'">{{ $t('common.all') }}</div>
        <div class="filter-chip" :class="{ active: orderStatus === 'draft' }" @click="orderStatus = 'draft'">草稿</div>
        <div class="filter-chip" :class="{ active: orderStatus === 'confirmed' }" @click="orderStatus = 'confirmed'">已确认</div>
        <div class="filter-chip" :class="{ active: orderStatus === 'approved' }" @click="orderStatus = 'approved'">已审批</div>
        <div class="filter-chip" :class="{ active: orderStatus === 'delivered' }" @click="orderStatus = 'delivered'">已交付</div>
        <div class="filter-chip" :class="{ active: orderStatus === 'completed' }" @click="orderStatus = 'completed'">已完成</div>
        <button v-perm="'order:create'" class="btn btn-primary" style="margin-left:auto" @click="openCreateOrder">＋ 新建订单</button>
      </div>
      <div class="table-wrap">
        <table class="table">
          <thead><tr>
            <th>订单编号</th><th>类型</th><th>金额</th><th>{{ $t('order.status') }}</th><th>{{ $t('common.date') }}</th><th>操作</th>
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
                <button v-if="o.status === 'draft'" class="btn-link" @click="submitOrderApproval(o)">提交审批</button>
                <button v-if="o.status === 'delivered' || o.status === 'shipping'" class="btn-link" @click="signoffOrder(o)">签收</button>
                <button v-if="['completed','delivered','canceled'].includes(o.status)" class="btn-link danger" @click="openCloseOrder(o)">关闭</button>
                <router-link :to="`/orders/${o.id}`" class="btn-link">详情</router-link>
              </td>
            </tr>
            <tr v-if="!filteredOrders.length"><td colspan="6" style="text-align:center;color:var(--text-tertiary)">暂无订单</td></tr>
          </tbody>
        </table>
      </div>
      <AIResultPanel v-if="aiCheckResult" :generated-by="aiCheckResult.generatedBy || 'ai'" @regenerate="handleAICheckOrder(aiCheckResult._order)">{{ typeof aiCheckResult === 'string' ? aiCheckResult : JSON.stringify(aiCheckResult, null, 2) }}</AIResultPanel>
    </template>

    <!-- 开票 Tab -->
    <template v-if="tab === 'invoices' && !loading">
      <div class="customer-filters" style="margin-bottom:12px">
        <span style="font-size:13px;color:var(--text-secondary)">开票申请 → 审批 → 开具 → 寄送 → 签收；异常走红冲/作废</span>
        <button v-perm="'invoice:create'" class="btn btn-primary" style="margin-left:auto" @click="openCreateInvoice">＋ 新建开票申请</button>
      </div>
      <!-- 发票统计卡片 -->
      <div class="stat-cards" style="margin-bottom:12px">
        <div class="stat-card"><span class="stat-label">总金额</span><span class="stat-value">¥{{ invoiceStats.total.toLocaleString() }}</span></div>
        <div class="stat-card"><span class="stat-label">已开具</span><span class="stat-value">{{ invoiceStats.issued }}</span></div>
        <div class="stat-card"><span class="stat-label">待开具</span><span class="stat-value">{{ invoiceStats.pending }}</span></div>
        <div class="stat-card"><span class="stat-label">已作废</span><span class="stat-value">{{ invoiceStats.voided }}</span></div>
      </div>
      <!-- 发票搜索过滤 -->
      <div class="filter-bar" style="margin-bottom:12px">
        <input class="form-input" style="width:200px" v-model="invoiceSearch" placeholder="搜索发票号/购方..." />
        <select class="form-input" style="width:120px" v-model="invoiceStatusFilter">
          <option value="">全部状态</option>
          <option value="draft">草稿</option>
          <option value="approved">已审批</option>
          <option value="issued">已开具</option>
          <option value="sent">已寄送</option>
          <option value="voided">已作废</option>
        </select>
        <select class="form-input" style="width:120px" v-model="invoiceTypeFilter">
          <option value="">全部类型</option>
          <option value="special">专用</option>
          <option value="common">普通</option>
          <option value="electronic">电子</option>
        </select>
      </div>
      <div class="table-wrap">
        <table class="table">
          <thead><tr><th>发票号</th><th>类型</th><th>金额</th><th>状态</th><th>申请日期</th><th>操作</th></tr></thead>
          <tbody>
            <tr v-for="inv in filteredInvoices" :key="inv.id">
              <td style="font-family:var(--font-mono);font-size:12px">{{ inv.invoiceNumber }}</td>
              <td>{{ { special: '专票', common: '普票', electronic: '电子票' }[inv.invoiceType] || inv.invoiceType || '-' }}</td>
              <td style="font-weight:600">¥{{ (inv.amount || 0).toLocaleString() }}</td>
              <td><span class="badge" :class="invoiceStatusBadge(inv.status)">{{ invoiceStatusLabel(inv.status) }}</span></td>
              <td>{{ (inv.createdAt || '').slice(0, 10) }}</td>
              <td>
                <button v-if="inv.status === 'draft'" class="btn-link" @click="submitInvoiceApproval(inv)">提交审批</button>
                <button v-if="inv.status === 'approved'" class="btn-link" @click="invoiceAction(inv, 'issue')">开具</button>
                <button v-if="inv.status === 'issued'" class="btn-link" @click="invoiceAction(inv, 'send')">寄送</button>
                <button v-if="inv.status === 'sent'" class="btn-link" @click="invoiceAction(inv, 'receive')">签收</button>
                <button v-if="['issued','sent','received'].includes(inv.status)" class="btn-link danger" @click="invoiceAction(inv, 'red_flush')">红冲</button>
              </td>
            </tr>
            <tr v-if="!filteredInvoices.length"><td colspan="6" style="text-align:center;color:var(--text-tertiary)">暂无开票记录</td></tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- 回款 Tab -->
    <template v-if="tab === 'payments' && !loading">
      <div class="customer-filters" style="margin-bottom:12px">
        <span style="font-size:13px;color:var(--text-secondary)">回款登记 → 确认核销（自动更新合同回款进度）；支持上传回款凭证</span>
        <button v-perm="'payment:confirm'" class="btn btn-primary" style="margin-left:auto" @click="openCreatePayment">＋ 登记回款</button>
      </div>
      <div class="table-wrap">
        <table class="table">
          <thead><tr><th>金额</th><th>回款日期</th><th>方式</th><th>状态</th><th>凭证</th><th>操作</th></tr></thead>
          <tbody>
            <tr v-for="p in payments" :key="p.id">
              <td style="font-weight:600">¥{{ (p.amount || 0).toLocaleString() }}</td>
              <td>{{ p.paymentDate }}</td>
              <td>{{ { bank_transfer: '银行转账', check: '支票', cash: '现金', other: '其他' }[p.paymentMethod] || p.paymentMethod || '-' }}</td>
              <td><span class="badge" :class="payBadge(p.status)">{{ { pending: '待确认', confirmed: '已确认', rejected: '已驳回' }[p.status] || p.status }}</span></td>
              <td>
                <template v-if="p.evidenceUrls && p.evidenceUrls.length">
                  <span v-for="(url, i) in p.evidenceUrls" :key="i"><a :href="url" target="_blank" class="btn-link">凭证{{ i+1 }}</a> </span>
                </template>
                <span v-else style="color:var(--text-tertiary)">-</span>
              </td>
              <td>
                <button v-if="p.status === 'pending'" class="btn-link" @click="confirmPayment(p, 'confirmed')">确认</button>
                <button v-if="p.status === 'pending'" class="btn-link danger" @click="confirmPayment(p, 'rejected')">驳回</button>
                <button class="btn-link" @click="openEvidenceModal(p)">凭证</button>
              </td>
            </tr>
            <tr v-if="!payments.length"><td colspan="6" style="text-align:center;color:var(--text-tertiary)">暂无回款记录</td></tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- 回款计划 Tab -->
    <template v-if="tab === 'plans' && !loading">
      <div class="table-wrap">
        <table class="table">
          <thead><tr><th>期次</th><th>类型</th><th>金额</th><th>计划日期</th><th>预计日期</th><th>逾期</th><th>提醒</th><th>状态</th><th>操作</th></tr></thead>
          <tbody>
            <tr v-for="p in plans" :key="p.id">
              <td>{{ p.installmentNo }}</td>
              <td>{{ { advance: '预付款', milestone: '里程碑款', acceptance: '验收款', warranty: '质保金' }[p.paymentType] || p.paymentType || '-' }}</td>
              <td style="font-weight:600">¥{{ (p.amount || 0).toLocaleString() }}</td>
              <td>{{ p.plannedDate || '-' }}</td>
              <td>{{ p.expectedDate || '-' }}</td>
              <td><span v-if="p.overdueDays > 0" class="badge badge-danger">{{ p.overdueDays }}天</span><span v-else>-</span></td>
              <td>
                <span class="badge" :class="remindBadge(p.remindStage)">{{ remindLabel(p.remindStage) }}</span>
              </td>
              <td><span class="badge" :class="planBadge(p.status)">{{ { pending: '待回款', invoiced: '已开票', paid: '已回款', overdue: '逾期' }[p.status] || p.status }}</span></td>
              <td><button class="btn-link" @click="openPlanTracking(p)">跟踪</button></td>
            </tr>
            <tr v-if="!plans.length"><td colspan="9" style="text-align:center;color:var(--text-tertiary)">暂无回款计划</td></tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- 催收记录 Tab -->
    <template v-if="tab === 'dunning' && !loading">
      <div class="customer-filters" style="margin-bottom:12px">
        <span style="font-size:13px;color:var(--text-secondary)">逾期 1 天系统自动启动催收（L1），&gt;30 天升级管理层（L3），&gt;180 天标记疑似坏账（L4）</span>
        <button class="btn btn-primary" style="margin-left:auto" @click="openCreateDunning">＋ 新增催收记录</button>
      </div>
      <!-- 催收效果统计 -->
      <div class="stat-cards" style="margin-bottom:12px">
        <div class="stat-card"><span class="stat-label">催收成功率</span><span class="stat-value">{{ (collectionEffectiveness.successRate || 0).toFixed(1) }}%</span></div>
        <div class="stat-card"><span class="stat-label">承诺回款率</span><span class="stat-value">{{ (collectionEffectiveness.promisedRate || 0).toFixed(1) }}%</span></div>
        <div class="stat-card"><span class="stat-label">平均催收天数</span><span class="stat-value">{{ collectionEffectiveness.avgDays || 0 }}</span></div>
        <div class="stat-card"><span class="stat-label">本月回款额</span><span class="stat-value">¥{{ (collectionEffectiveness.monthlyCollected || 0).toLocaleString() }}</span></div>
      </div>
      <!-- 催收时间线 -->
      <div class="collection-timeline" v-if="sortedDunnings.length">
        <div v-for="d in sortedDunnings" :key="d.id" class="timeline-item">
          <div class="timeline-dot" :class="{ L1: 'dot-info', L2: 'dot-warning', L3: 'dot-danger', L4: 'dot-critical' }[d.stage] || 'dot-default'"></div>
          <div class="timeline-content">
            <div class="timeline-header">
              <span class="badge" :class="{ L1: 'badge-warning', L2: 'badge-warning', L3: 'badge-danger', L4: 'badge-danger' }[d.stage] || 'badge-default'">{{ d.stage }}</span>
              <span class="timeline-method">{{ { phone: '电话', email: '邮件', letter: '函件', visit: '上门', system: '系统' }[d.method] || d.method }}</span>
              <span class="timeline-date">{{ (d.createdAt || '').slice(0, 10) }}</span>
              <span class="timeline-operator">{{ d.operatorName || '' }}</span>
            </div>
            <div class="timeline-body">
              <span>逾期 ¥{{ (d.overdueAmount || 0).toLocaleString() }} / {{ d.overdueDays || 0 }}天</span>
              <span v-if="d.result" class="timeline-result">
                → {{ { promised: '承诺回款', disputed: '争议', unreachable: '失联', paid: '已回款', other: '其他' }[d.result] || d.result }}
              </span>
            </div>
            <div v-if="d.nextStep" class="timeline-next">下一步: {{ d.nextStep }}</div>
          </div>
        </div>
      </div>
      <!-- 原有表格（可折叠） -->
      <details style="margin-top:12px">
        <summary style="cursor:pointer;font-size:13px;color:var(--text-secondary);padding:8px 0">查看表格视图</summary>
        <div class="table-wrap">
          <table class="table">
            <thead><tr><th>级别</th><th>方式</th><th>逾期金额</th><th>逾期天数</th><th>结果</th><th>操作人</th><th>时间</th></tr></thead>
            <tbody>
              <tr v-for="d in dunnings" :key="d.id">
                <td><span class="badge" :class="{ L1: 'badge-warning', L2: 'badge-warning', L3: 'badge-danger', L4: 'badge-danger' }[d.stage] || 'badge-default'">{{ d.stage }}</span></td>
                <td>{{ { phone: '电话', email: '邮件', letter: '函件', visit: '上门', system: '系统' }[d.method] || d.method }}</td>
                <td>¥{{ (d.overdueAmount || 0).toLocaleString() }}</td>
                <td>{{ d.overdueDays || '-' }}</td>
                <td>{{ { promised: '承诺回款', disputed: '争议', unreachable: '失联', paid: '已回款', other: '其他' }[d.result] || '-' }}</td>
                <td>{{ d.operatorName || '-' }}</td>
                <td>{{ (d.createdAt || '').slice(0, 10) }}</td>
              </tr>
              <tr v-if="!dunnings.length"><td colspan="7" style="text-align:center;color:var(--text-tertiary)">暂无催收记录</td></tr>
            </tbody>
          </table>
        </div>
      </details>
    </template>

    <!-- 应收 Tab -->
    <template v-if="tab === 'receivables' && !loading">
      <!-- 应收统计卡片 -->
      <div class="stat-cards" style="margin-bottom:12px">
        <div class="stat-card"><span class="stat-label">应收总额</span><span class="stat-value">¥{{ arStats.total.toLocaleString() }}</span></div>
        <div class="stat-card"><span class="stat-label">已回款</span><span class="stat-value">¥{{ arStats.received.toLocaleString() }}</span></div>
        <div class="stat-card"><span class="stat-label">待回款</span><span class="stat-value">¥{{ arStats.pending.toLocaleString() }}</span></div>
        <div class="stat-card"><span class="stat-label">逾期</span><span class="stat-value" style="color:var(--danger-color)">¥{{ arStats.overdue.toLocaleString() }}</span></div>
      </div>
      <!-- 应收搜索过滤 -->
      <div class="filter-bar" style="margin-bottom:12px">
        <input class="form-input" style="width:200px" v-model="arSearch" placeholder="搜索客户/合同号..." />
        <select class="form-input" style="width:120px" v-model="arStatusFilter">
          <option value="">全部状态</option>
          <option value="pending">待回款</option>
          <option value="overdue">逾期</option>
          <option value="paid">已回款</option>
        </select>
      </div>
      <div class="table-wrap">
        <table class="table">
          <thead><tr>
            <th>原始应收</th><th>已收</th><th>余额</th><th>到期日</th><th>账龄</th><th>{{ $t('order.status') }}</th><th>操作</th>
          </tr></thead>
          <tbody>
            <tr v-for="ar in filteredReceivables" :key="ar.id">
              <td>¥{{ (ar.originalAmount || 0).toLocaleString() }}</td>
              <td>¥{{ (ar.receivedAmount || 0).toLocaleString() }}</td>
              <td style="font-weight:600">¥{{ (ar.balance || 0).toLocaleString() }}</td>
              <td>{{ ar.dueDate || '-' }}</td>
              <td>{{ ar.agingDays || 0 }}天</td>
              <td><span class="badge" :class="arBadge(ar)">{{ arStatusLabel(ar) }}</span></td>
              <td>
                <button v-if="ar.balance > 0 && ar.status !== 'bad_debt'" class="btn-link" @click="showCollectionModal(ar)">{{ $t('ar.collectionAction') }}</button>
                <button v-if="ar.balance > 0 && ar.agingDays > 90" class="btn-link danger" @click="openCreateBadDebt(ar)">转坏账</button>
              </td>
            </tr>
            <tr v-if="!filteredReceivables.length"><td colspan="7" style="text-align:center;color:var(--text-tertiary)">暂无应收记录</td></tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- 对账 Tab -->
    <template v-if="tab === 'recon' && !loading">
      <div class="customer-filters" style="margin-bottom:12px">
        <span style="font-size:13px;color:var(--text-secondary)">按客户汇总应收余额生成对账单，录入客户确认金额自动计算差异</span>
        <button class="btn btn-primary" style="margin-left:auto" @click="openGenerateRecon">＋ 生成对账单</button>
      </div>
      <div class="table-wrap">
        <table class="table">
          <thead><tr><th>对账单号</th><th>期间</th><th>系统余额</th><th>客户确认</th><th>差异</th><th>状态</th><th>操作</th></tr></thead>
          <tbody>
            <tr v-for="s in recons" :key="s.id">
              <td style="font-family:var(--font-mono);font-size:12px">{{ s.statementNo }}</td>
              <td>{{ s.periodStart }} ~ {{ s.periodEnd }}</td>
              <td>¥{{ (s.systemAmount || 0).toLocaleString() }}</td>
              <td>{{ s.customerAmount ? '¥' + s.customerAmount.toLocaleString() : '-' }}</td>
              <td :style="{ color: s.difference ? 'var(--danger-color)' : 'inherit' }">{{ s.difference ? '¥' + s.difference.toLocaleString() : '-' }}</td>
              <td><span class="badge" :class="{ draft: 'badge-default', sent: 'badge-info', confirmed: 'badge-success', disputed: 'badge-danger' }[s.status] || 'badge-default'">{{ { draft: '草稿', sent: '已发送', confirmed: '已确认', disputed: '有差异' }[s.status] || s.status }}</span></td>
              <td><button v-if="s.status !== 'confirmed'" class="btn-link" @click="openConfirmRecon(s)">确认</button></td>
            </tr>
            <tr v-if="!recons.length"><td colspan="7" style="text-align:center;color:var(--text-tertiary)">暂无对账单</td></tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- 坏账 Tab -->
    <template v-if="tab === 'baddebts' && !loading">
      <div class="customer-filters" style="margin-bottom:12px">
        <span style="font-size:13px;color:var(--text-secondary)">坏账评估 → 审批 → 应收标记坏账；支持账龄比例法计提</span>
        <button class="btn" style="margin-left:auto" @click="batchProvision">批量计提</button>
        <button class="btn btn-primary" @click="openCreateBadDebt(null)">＋ 新增坏账申请</button>
      </div>
      <div class="table-wrap">
        <table class="table">
          <thead><tr><th>金额</th><th>计提比例</th><th>计提金额</th><th>状态</th><th>原因</th><th>操作</th></tr></thead>
          <tbody>
            <tr v-for="b in badDebts" :key="b.id">
              <td style="font-weight:600">¥{{ (b.amount || 0).toLocaleString() }}</td>
              <td>{{ b.provisionRatio || 0 }}%</td>
              <td>¥{{ (b.provisionAmount || 0).toLocaleString() }}</td>
              <td><span class="badge" :class="{ draft: 'badge-default', submitted: 'badge-warning', approved: 'badge-success', rejected: 'badge-danger', written_off: 'badge-default' }[b.status] || 'badge-default'">{{ { draft: '草稿', submitted: '已提交', approved: '已批准', rejected: '已驳回', written_off: '已核销' }[b.status] || b.status }}</span></td>
              <td style="max-width:240px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap">{{ b.reason || '-' }}</td>
              <td>
                <template v-if="b.status === 'draft' || b.status === 'submitted'">
                  <button class="btn-link" @click="reviewBadDebt(b, true)">批准</button>
                  <button class="btn-link danger" @click="reviewBadDebt(b, false)">驳回</button>
                </template>
                <span v-else>-</span>
              </td>
            </tr>
            <tr v-if="!badDebts.length"><td colspan="6" style="text-align:center;color:var(--text-tertiary)">暂无坏账记录</td></tr>
          </tbody>
        </table>
      </div>
      <h3 style="margin:20px 0 8px">坏账准备计提记录</h3>
      <div class="table-wrap">
        <table class="table">
          <thead><tr><th>期间</th><th>客户</th><th>账龄段</th><th>应收金额</th><th>计提比例</th><th>计提金额</th><th>状态</th><th>操作</th></tr></thead>
          <tbody>
            <tr v-for="p in provisions" :key="p.id">
              <td>{{ p.period }}</td>
              <td>{{ p.customerName || p.customerId }}</td>
              <td>{{ { current: '当前', d31_60: '31-60天', d61_90: '61-90天', d91_180: '91-180天', d180_plus: '180天+' }[p.agingBucket] || p.agingBucket }}</td>
              <td>¥{{ (p.totalArAmount || 0).toLocaleString() }}</td>
              <td>{{ p.provisionRatio || 0 }}%</td>
              <td style="font-weight:600">¥{{ (p.provisionAmount || 0).toLocaleString() }}</td>
              <td><span class="badge" :class="{ draft: 'badge-default', approved: 'badge-success' }[p.status] || 'badge-default'">{{ { draft: '草稿', approved: '已批准' }[p.status] || p.status }}</span></td>
              <td><button v-if="p.status === 'draft'" class="btn-link" @click="approveProvision(p)">批准</button><span v-else>-</span></td>
            </tr>
            <tr v-if="!provisions.length"><td colspan="8" style="text-align:center;color:var(--text-tertiary)">暂无计提记录</td></tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- 账龄 Tab -->
    <template v-if="tab === 'aging' && !loading">
      <div class="customer-filters" style="margin-bottom:12px">
        <span style="font-size:13px;color:var(--text-secondary)">账龄 &gt;90/&gt;180 天由回款调度器自动预警</span>
        <button class="btn" style="margin-left:auto" @click="recalculateAging">重算账龄</button>
      </div>
      <div class="aging-chart">
        <div v-for="(b, key) in agingData.buckets" :key="key" class="aging-bar-row">
          <div class="aging-label">{{ b.label }}</div>
          <div class="aging-bar-wrap"><div class="aging-bar" :style="{ width: agingBarWidth(b.amount) + '%' }"></div></div>
          <div class="aging-value"><span class="aging-count">{{ b.count }} 笔</span><span class="aging-amount">¥{{ (b.amount || 0).toLocaleString() }}</span></div>
        </div>
        <div v-if="agingData.dso !== undefined" style="margin-top:8px;font-size:13px;color:var(--text-secondary)">DSO（应收周转天数）：<b>{{ agingData.dso }}</b> 天</div>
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
        <div v-if="!alerts.length" style="text-align:center;color:var(--text-tertiary);padding:24px">暂无预警</div>
      </div>
    </template>

    <!-- 统计分析 Tab -->
    <template v-if="tab === 'stats' && !loading">
      <div class="contract-summary" style="margin-bottom:16px">
        <div class="stat-card"><div class="stat-label">计划回款总额</div><div class="stat-value">¥{{ (stats.totalPlanned || 0).toLocaleString() }}</div></div>
        <div class="stat-card info"><div class="stat-label">已回款</div><div class="stat-value">¥{{ (stats.totalReceived || 0).toLocaleString() }}</div></div>
        <div class="stat-card danger"><div class="stat-label">逾期金额</div><div class="stat-value">¥{{ (stats.totalOverdue || 0).toLocaleString() }}</div></div>
        <div class="stat-card accent"><div class="stat-label">回款率</div><div class="stat-value">{{ (stats.collectionRate || 0).toFixed(1) }}%</div></div>
        <div class="stat-card danger"><div class="stat-label">逾期率</div><div class="stat-value">{{ (stats.overdueRate || 0).toFixed(1) }}%</div></div>
      </div>
      <h3 style="margin:16px 0 8px">产品分析（销售额 / 利润率）</h3>
      <div class="table-wrap">
        <table class="table">
          <thead><tr><th>产品</th><th>类别</th><th>销量</th><th>销售额</th><th>利润</th><th>利润率</th></tr></thead>
          <tbody>
            <tr v-for="p in productStats" :key="p.name">
              <td>{{ p.name }}</td>
              <td>{{ { product: '产品', service: '服务', solution: '解决方案' }[p.category] || p.category || '-' }}</td>
              <td>{{ p.quantity }}</td>
              <td style="font-weight:600">¥{{ (p.revenue || 0).toLocaleString() }}</td>
              <td>¥{{ (p.profit || 0).toLocaleString() }}</td>
              <td :style="{ color: p.margin < 0 ? 'var(--danger-color)' : 'inherit' }">{{ (p.margin || 0).toFixed(1) }}%</td>
            </tr>
            <tr v-if="!productStats.length"><td colspan="6" style="text-align:center;color:var(--text-tertiary)">暂无订单明细数据</td></tr>
          </tbody>
        </table>
      </div>
      <h3 style="margin:20px 0 8px">回款预测
        <button class="btn" style="float:right" @click="loadForecast">刷新预测</button>
      </h3>
      <div class="contract-summary" style="margin-bottom:12px">
        <div class="stat-card"><div class="stat-label">预测回款总额</div><div class="stat-value">¥{{ (forecast.totalForecast || 0).toLocaleString() }}</div></div>
        <div class="stat-card info"><div class="stat-label">平均回款周期</div><div class="stat-value">{{ forecast.avgCycleDays || 30 }}天</div></div>
      </div>
      <div class="table-wrap">
        <table class="table">
          <thead><tr><th>月份</th><th>预测金额</th></tr></thead>
          <tbody>
            <tr v-for="(amount, month) in forecast.monthly" :key="month">
              <td>{{ month }}</td>
              <td style="font-weight:600">¥{{ (amount || 0).toLocaleString() }}</td>
            </tr>
            <tr v-if="!forecast.monthly || !Object.keys(forecast.monthly).length"><td colspan="2" style="text-align:center;color:var(--text-tertiary)">暂无预测数据</td></tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- 新建订单弹窗 -->
    <div v-if="createOrderModal.show" class="modal-overlay" @click.self="createOrderModal.show = false">
      <div class="modal">
        <div class="modal-header"><h3>新建订单</h3><button class="modal-close" @click="createOrderModal.show = false">×</button></div>
        <div class="modal-body">
          <div class="form-group"><label>关联合同 *</label>
            <select class="form-input" v-model="createOrderModal.contractId">
              <option value="">请选择合同</option>
              <option v-for="ct in contracts" :key="ct.id" :value="ct.id">{{ ct.name }}（¥{{ (ct.amount || 0).toLocaleString() }}）</option>
            </select>
          </div>
          <div class="form-group"><label>订单类型</label>
            <select class="form-input" v-model="createOrderModal.orderType">
              <option value="new">新购</option><option value="renewal">续约</option>
              <option value="upsell">增购</option><option value="cross_sell">交叉销售</option>
            </select>
          </div>
          <div class="form-group"><label>订单金额 *</label><input class="form-input" type="number" v-model.number="createOrderModal.amount" /></div>
          <div class="form-group"><label>备注</label><input class="form-input" v-model="createOrderModal.remark" /></div>
        </div>
        <div class="modal-footer">
          <button class="btn" @click="createOrderModal.show = false">取消</button>
          <button class="btn btn-primary" @click="submitCreateOrder">创建</button>
        </div>
      </div>
    </div>

    <!-- 新建开票申请弹窗 -->
    <div v-if="createInvoiceModal.show" class="modal-overlay" @click.self="createInvoiceModal.show = false">
      <div class="modal">
        <div class="modal-header"><h3>新建开票申请</h3><button class="modal-close" @click="createInvoiceModal.show = false">×</button></div>
        <div class="modal-body">
          <div class="form-group"><label>关联合同 *</label>
            <select class="form-input" v-model="createInvoiceModal.contractId" @change="fillInvoiceCustomer">
              <option value="">请选择合同</option>
              <option v-for="ct in contracts" :key="ct.id" :value="ct.id">{{ ct.name }}</option>
            </select>
          </div>
          <div class="form-group"><label>开票金额 *</label><input class="form-input" type="number" v-model.number="createInvoiceModal.amount" /></div>
          <div class="form-group"><label>发票类型</label>
            <select class="form-input" v-model="createInvoiceModal.invoiceType">
              <option value="special">增值税专票</option><option value="common">增值税普票</option><option value="electronic">电子发票</option>
            </select>
          </div>
          <div class="form-group"><label>购方名称</label><input class="form-input" v-model="createInvoiceModal.buyerName" /></div>
          <div class="form-group"><label>购方税号</label><input class="form-input" v-model="createInvoiceModal.buyerTaxNo" /></div>
        </div>
        <div class="modal-footer">
          <button class="btn" @click="createInvoiceModal.show = false">取消</button>
          <button class="btn btn-primary" @click="submitCreateInvoice">创建</button>
        </div>
      </div>
    </div>

    <!-- 登记回款弹窗 -->
    <div v-if="createPaymentModal.show" class="modal-overlay" @click.self="createPaymentModal.show = false">
      <div class="modal">
        <div class="modal-header"><h3>登记回款</h3><button class="modal-close" @click="createPaymentModal.show = false">×</button></div>
        <div class="modal-body">
          <div class="form-group"><label>关联合同 *</label>
            <select class="form-input" v-model="createPaymentModal.contractId">
              <option value="">请选择合同</option>
              <option v-for="ct in contracts" :key="ct.id" :value="ct.id">{{ ct.name }}</option>
            </select>
          </div>
          <div class="form-group"><label>回款金额 *</label><input class="form-input" type="number" v-model.number="createPaymentModal.amount" /></div>
          <div class="form-group"><label>回款日期 *</label><input class="form-input" type="date" v-model="createPaymentModal.paymentDate" /></div>
          <div class="form-group"><label>方式</label>
            <select class="form-input" v-model="createPaymentModal.method">
              <option value="bank_transfer">银行转账</option><option value="check">支票</option><option value="cash">现金</option><option value="other">其他</option>
            </select>
          </div>
          <div class="form-group"><label>银行流水号</label><input class="form-input" v-model="createPaymentModal.referenceNo" /></div>
        </div>
        <div class="modal-footer">
          <button class="btn" @click="createPaymentModal.show = false">取消</button>
          <button class="btn btn-primary" @click="submitCreatePayment">登记</button>
        </div>
      </div>
    </div>

    <!-- 回款跟踪弹窗 -->
    <div v-if="planModal.show" class="modal-overlay" @click.self="planModal.show = false">
      <div class="modal">
        <div class="modal-header"><h3>回款跟踪（第 {{ planModal.plan.installmentNo }} 期）</h3><button class="modal-close" @click="planModal.show = false">×</button></div>
        <div class="modal-body">
          <div class="form-group"><label>预计回款日期</label><input class="form-input" type="date" v-model="planModal.expectedDate" /></div>
          <div class="form-group"><label>备注</label><input class="form-input" v-model="planModal.remark" /></div>
        </div>
        <div class="modal-footer">
          <button class="btn" @click="planModal.show = false">取消</button>
          <button class="btn btn-primary" @click="submitPlanTracking">保存</button>
        </div>
      </div>
    </div>

    <!-- 催收记录弹窗 -->
    <div v-if="dunningModal.show" class="modal-overlay" @click.self="dunningModal.show = false">
      <div class="modal">
        <div class="modal-header"><h3>新增催收跟进</h3><button class="modal-close" @click="dunningModal.show = false">×</button></div>
        <div class="modal-body">
          <div class="form-group"><label>关联合同 *</label>
            <select class="form-input" v-model="dunningModal.contractId">
              <option value="">请选择合同</option>
              <option v-for="ct in contracts" :key="ct.id" :value="ct.id">{{ ct.name }}</option>
            </select>
          </div>
          <div class="form-group"><label>催收阶段</label>
            <select class="form-input" v-model="dunningModal.stage">
              <option value="L1">L1 启动</option><option value="L2">L2 加急</option><option value="L3">L3 升级管理层</option><option value="L4">L4 疑似坏账</option>
            </select>
          </div>
          <div class="form-group"><label>催收方式</label>
            <select class="form-input" v-model="dunningModal.method">
              <option value="phone">电话</option><option value="email">邮件</option><option value="letter">函件</option><option value="visit">上门</option>
            </select>
          </div>
          <div class="form-group"><label>催收内容</label><input class="form-input" v-model="dunningModal.content" /></div>
          <div class="form-group"><label>结果</label>
            <select class="form-input" v-model="dunningModal.result">
              <option value="promised">承诺回款</option><option value="disputed">争议</option><option value="unreachable">失联</option><option value="paid">已回款</option><option value="other">其他</option>
            </select>
          </div>
          <div class="form-group"><label>承诺回款日期</label><input class="form-input" type="date" v-model="dunningModal.promisedDate" /></div>
          <div class="form-group"><label>下一步行动</label><input class="form-input" v-model="dunningModal.nextStep" placeholder="如：3天后再次电话跟进" /></div>
        </div>
        <div class="modal-footer">
          <button class="btn" @click="dunningModal.show = false">取消</button>
          <button class="btn btn-primary" @click="submitCreateDunning">保存</button>
        </div>
      </div>
    </div>

    <!-- 生成对账单弹窗 -->
    <div v-if="reconModal.show" class="modal-overlay" @click.self="reconModal.show = false">
      <div class="modal">
        <div class="modal-header"><h3>生成对账单</h3><button class="modal-close" @click="reconModal.show = false">×</button></div>
        <div class="modal-body">
          <div class="form-group"><label>客户 *</label>
            <select class="form-input" v-model="reconModal.customerId">
              <option value="">请选择客户</option>
              <option v-for="cu in customers" :key="cu.id" :value="cu.id">{{ cu.name }}</option>
            </select>
          </div>
          <div class="form-group"><label>期间开始 *</label><input class="form-input" type="date" v-model="reconModal.periodStart" /></div>
          <div class="form-group"><label>期间结束 *</label><input class="form-input" type="date" v-model="reconModal.periodEnd" /></div>
        </div>
        <div class="modal-footer">
          <button class="btn" @click="reconModal.show = false">取消</button>
          <button class="btn btn-primary" @click="submitGenerateRecon">生成</button>
        </div>
      </div>
    </div>

    <!-- 对账确认弹窗 -->
    <div v-if="confirmReconModal.show" class="modal-overlay" @click.self="confirmReconModal.show = false">
      <div class="modal">
        <div class="modal-header"><h3>对账确认</h3><button class="modal-close" @click="confirmReconModal.show = false">×</button></div>
        <div class="modal-body">
          <p style="font-size:13px;color:var(--text-secondary)">系统应收余额：¥{{ (confirmReconModal.systemAmount || 0).toLocaleString() }}</p>
          <div class="form-group"><label>客户确认金额 *</label><input class="form-input" type="number" v-model.number="confirmReconModal.customerAmount" /></div>
        </div>
        <div class="modal-footer">
          <button class="btn" @click="confirmReconModal.show = false">取消</button>
          <button class="btn btn-primary" @click="submitConfirmRecon">确认</button>
        </div>
      </div>
    </div>

    <!-- 坏账申请弹窗 -->
    <div v-if="badDebtModal.show" class="modal-overlay" @click.self="badDebtModal.show = false">
      <div class="modal">
        <div class="modal-header"><h3>新增坏账申请</h3><button class="modal-close" @click="badDebtModal.show = false">×</button></div>
        <div class="modal-body">
          <div class="form-group"><label>关联合同 *</label>
            <select class="form-input" v-model="badDebtModal.contractId">
              <option value="">请选择合同</option>
              <option v-for="ct in contracts" :key="ct.id" :value="ct.id">{{ ct.name }}</option>
            </select>
          </div>
          <div class="form-group"><label>坏账金额 *</label><input class="form-input" type="number" v-model.number="badDebtModal.amount" /></div>
          <div class="form-group"><label>计提比例 %（账龄比例法）</label><input class="form-input" type="number" v-model.number="badDebtModal.provisionRatio" /></div>
          <div class="form-group"><label>原因</label><input class="form-input" v-model="badDebtModal.reason" /></div>
        </div>
        <div class="modal-footer">
          <button class="btn" @click="badDebtModal.show = false">取消</button>
          <button class="btn btn-primary" @click="submitCreateBadDebt">提交</button>
        </div>
      </div>
    </div>

    <!-- 催收动作弹窗（应收既有） -->
    <div v-if="collectionModal.show" class="modal-overlay" @click.self="collectionModal.show = false">
      <div class="modal">
        <div class="modal-header"><h3>{{ $t('ar.collectionAction') }}</h3><button class="modal-close" @click="collectionModal.show = false">×</button></div>
        <div class="modal-body">
          <div class="form-group"><label>动作</label>
            <select class="form-input" v-model="collectionModal.action">
              <option value="call">电话催收</option><option value="email">邮件催收</option><option value="letter">函件催收</option><option value="visit">上门催收</option>
            </select>
          </div>
          <div class="form-group"><label>备注</label><input class="form-input" v-model="collectionModal.note" /></div>
        </div>
        <div class="modal-footer">
          <button class="btn" @click="collectionModal.show = false">取消</button>
          <button class="btn btn-primary" @click="submitCollectionAction">提交</button>
        </div>
      </div>
    </div>

    <!-- 关闭订单弹窗 -->
    <div v-if="closeOrderModal.show" class="modal-overlay" @click.self="closeOrderModal.show = false">
      <div class="modal">
        <div class="modal-header"><h3>关闭订单</h3><button class="modal-close" @click="closeOrderModal.show = false">×</button></div>
        <div class="modal-body">
          <p style="font-size:13px;color:var(--text-secondary)">确认关闭订单 {{ closeOrderModal.orderNumber }}？关闭后不可恢复。</p>
          <div class="form-group"><label>关闭原因</label><input class="form-input" v-model="closeOrderModal.reason" placeholder="请输入关闭原因" /></div>
        </div>
        <div class="modal-footer">
          <button class="btn" @click="closeOrderModal.show = false">取消</button>
          <button class="btn btn-primary" @click="submitCloseOrder">确认关闭</button>
        </div>
      </div>
    </div>

    <!-- 回款凭证弹窗 -->
    <div v-if="evidenceModal.show" class="modal-overlay" @click.self="evidenceModal.show = false">
      <div class="modal">
        <div class="modal-header"><h3>回款凭证</h3><button class="modal-close" @click="evidenceModal.show = false">×</button></div>
        <div class="modal-body">
          <p style="font-size:13px;color:var(--text-secondary)">上传银行回单/转账截图 URL（每行一个）</p>
          <div class="form-group">
            <textarea class="form-input" rows="5" v-model="evidenceModal.urlsText" placeholder="https://example.com/receipt1.jpg&#10;https://example.com/receipt2.jpg"></textarea>
          </div>
        </div>
        <div class="modal-footer">
          <button class="btn" @click="evidenceModal.show = false">取消</button>
          <button class="btn btn-primary" @click="submitEvidence">保存</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, watch } from 'vue'
import { useDataStore } from '@/stores/data'
import { api } from '@/stores/app'
import AIResultPanel from '@/components/common/AIResultPanel.vue'
import { useToast } from '@/composables/useToast'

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

function orderTypeLabel(t) { return { new: '新购', standard: '标准', renewal: '续约', upsell: '增购', cross_sell: '交叉销售' }[t] || t || '-' }
function orderStatusLabel(s) { return { draft: '草稿', approved: '已审批', confirmed: '已确认', shipping: '发货中', delivered: '已交付', completed: '已完成', canceled: '已取消', closed: '已关闭' }[s] || s }
function orderStatusBadge(s) {
  return { draft: 'badge-default', approved: 'badge-info', confirmed: 'badge-info', shipping: 'badge-warning', delivered: 'badge-success', completed: 'badge-success', canceled: 'badge-danger', closed: 'badge-default' }[s] || 'badge-default'
}
function invoiceStatusLabel(s) { return { draft: '草稿', approved: '已审批', issued: '已开具', sent: '已寄送', received: '已签收', voided: '已作废', red_flushed: '已红冲' }[s] || s }
function invoiceStatusBadge(s) {
  return { draft: 'badge-default', approved: 'badge-info', issued: 'badge-success', sent: 'badge-warning', received: 'badge-success', voided: 'badge-danger', red_flushed: 'badge-danger' }[s] || 'badge-default'
}
function payBadge(s) { return { pending: 'badge-warning', confirmed: 'badge-success', rejected: 'badge-danger' }[s] || 'badge-default' }
function planBadge(s) { return { pending: 'badge-warning', invoiced: 'badge-info', paid: 'badge-success', overdue: 'badge-danger' }[s] || 'badge-default' }
function remindLabel(s) { return { '': '未提醒', '14': '14天提醒', '7': '7天提醒', '0': '到期当天', overdue: '已逾期' }[s || ''] || s || '未提醒' }
function remindBadge(s) { return { '': 'badge-default', '14': 'badge-info', '7': 'badge-warning', '0': 'badge-danger', overdue: 'badge-danger' }[s || ''] || 'badge-default' }
function arStatusLabel(ar) {
  if (ar.status === 'bad_debt') return '坏账'
  if (ar.balance <= 0 || ar.status === 'paid') return '已结清'
  if (ar.status === 'overdue') return '逾期'
  if ((ar.receivedAmount || 0) > 0) return '部分回款'
  return '未回款'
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
  if (!m.contractId || !m.amount) { alert('请选择合同并填写金额'); return }
  const ct = contracts.value.find(c => c.id === m.contractId)
  try {
    await api.post(`/contracts/${m.contractId}/orders`, {
      orderType: m.orderType, totalAmount: m.amount, finalAmount: m.amount,
      customerId: ct?.customerId || '', status: 'draft',
      ownerId: ct?.ownerId || '', remark: m.remark
    })
    m.show = false
    await loadData()
  } catch (e) { alert(e?.response?.data?.message || '创建失败') }
}
async function submitOrderApproval(o) {
  try { await api.post(`/orders/${o.id}/submit-approval`); await loadData() } catch (e) { alert(e?.response?.data?.message || '提交失败') }
}
async function signoffOrder(o) {
  if (!confirm(`确认签收订单 ${o.orderNumber}？`)) return
  try { await api.post(`/orders/${o.id}/signoff`); await loadData() } catch (e) { alert(e?.response?.data?.message || '签收失败') }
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
  if (!m.contractId || !m.amount) { alert('请选择合同并填写金额'); return }
  try {
    await api.post('/invoices', {
      contractId: m.contractId, customerId: m.customerId, amount: m.amount,
      invoiceType: m.invoiceType, buyerName: m.buyerName, buyerTaxNo: m.buyerTaxNo, status: 'draft'
    })
    m.show = false
    await loadData()
  } catch (e) { alert(e?.response?.data?.message || '创建失败') }
}
async function submitInvoiceApproval(inv) {
  try { await api.post(`/invoices/${inv.id}/submit`); await loadData() } catch (e) { alert(e?.response?.data?.message || '提交失败') }
}
async function invoiceAction(inv, action) {
  const labels = { issue: '开具', send: '寄送', receive: '签收', red_flush: '红冲', void: '作废' }
  if (!confirm(`确认对发票 ${inv.invoiceNumber} 执行「${labels[action]}」？`)) return
  try { await api.post(`/invoices/${inv.id}/action`, { action }); await loadData() } catch (e) { alert(e?.response?.data?.message || '操作失败') }
}

// ── 回款操作 ──
function openCreatePayment() { createPaymentModal.value = { show: true, contractId: '', amount: 0, paymentDate: new Date().toISOString().slice(0, 10), method: 'bank_transfer', referenceNo: '' }; loadLookups() }
async function submitCreatePayment() {
  const m = createPaymentModal.value
  if (!m.contractId || !m.amount || !m.paymentDate) { alert('请完整填写合同/金额/日期'); return }
  const ct = contracts.value.find(c => c.id === m.contractId)
  try {
    await api.post(`/contracts/${m.contractId}/payments`, {
      customerId: ct?.customerId || '', amount: m.amount, paymentDate: m.paymentDate,
      paymentMethod: m.method, referenceNo: m.referenceNo, status: 'pending'
    })
    m.show = false
    await loadData()
  } catch (e) { alert(e?.response?.data?.message || '登记失败') }
}
async function confirmPayment(p, status) {
  try { await api.put(`/payments/${p.id}`, { status }); await loadData() } catch (e) { alert(e?.response?.data?.message || '操作失败') }
}

// ── 回款计划跟踪 ──
function openPlanTracking(p) { planModal.value = { show: true, plan: p, expectedDate: p.expectedDate || '', remark: '' } }
async function submitPlanTracking() {
  const m = planModal.value
  try {
    await api.put(`/payment-plans/${m.plan.id}/tracking`, { expectedDate: m.expectedDate, remark: m.remark })
    m.show = false
    await loadData()
  } catch (e) { alert(e?.response?.data?.message || '保存失败') }
}

// ── 催收记录 ──
function openCreateDunning() { dunningModal.value = { show: true, contractId: '', stage: 'L1', method: 'phone', content: '', result: 'promised', promisedDate: '', nextStep: '' }; loadLookups() }
async function submitCreateDunning() {
  const m = dunningModal.value
  if (!m.contractId) { alert('请选择合同'); return }
  try {
    await api.post('/dunning-records', { contractId: m.contractId, stage: m.stage, method: m.method, content: m.content, result: m.result, promisedDate: m.promisedDate, nextStep: m.nextStep })
    m.show = false
    await loadData()
  } catch (e) { alert(e?.response?.data?.message || '保存失败') }
}

// ── 对账 ──
function openGenerateRecon() {
  const today = new Date().toISOString().slice(0, 10)
  reconModal.value = { show: true, customerId: '', periodStart: today.slice(0, 8) + '01', periodEnd: today }
  loadLookups()
}
async function submitGenerateRecon() {
  const m = reconModal.value
  if (!m.customerId || !m.periodStart || !m.periodEnd) { alert('请完整填写客户与期间'); return }
  try {
    await api.post('/reconciliation-statements/generate', { customerId: m.customerId, periodStart: m.periodStart, periodEnd: m.periodEnd })
    m.show = false
    await loadData()
  } catch (e) { alert(e?.response?.data?.message || '生成失败') }
}
function openConfirmRecon(s) { confirmReconModal.value = { show: true, id: s.id, systemAmount: s.systemAmount, customerAmount: s.systemAmount } }
async function submitConfirmRecon() {
  const m = confirmReconModal.value
  try {
    await api.post(`/reconciliation-statements/${m.id}/confirm`, { customerAmount: m.customerAmount })
    m.show = false
    await loadData()
  } catch (e) { alert(e?.response?.data?.message || '确认失败') }
}

// ── 坏账 ──
function openCreateBadDebt(ar) { badDebtModal.value = { show: true, contractId: ar?.contractId || '', amount: ar?.balance || 0, provisionRatio: 0, reason: '', arId: ar?.id || '' }; loadLookups() }
async function submitCreateBadDebt() {
  const m = badDebtModal.value
  if (!m.contractId || !m.amount) { alert('请选择合同并填写金额'); return }
  try {
    await api.post('/bad-debts', { contractId: m.contractId, amount: m.amount, provisionRatio: m.provisionRatio || 0, reason: m.reason, arId: m.arId, status: 'submitted' })
    m.show = false
    await loadData()
  } catch (e) { alert(e?.response?.data?.message || '提交失败') }
}
async function reviewBadDebt(b, approve) {
  if (!confirm(approve ? '批准坏账申请？关联应收将标记坏账' : '驳回坏账申请？')) return
  try { await api.post(`/bad-debts/${b.id}/review`, { approve }); await loadData() } catch (e) { alert(e?.response?.data?.message || '操作失败') }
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
  if (!confirm('确认按账龄比例法执行批量计提？')) return
  try {
    const result = store._unwrap(await api.post('/bad-debt-provisions/calculate', {}))
    alert(`计提完成，生成 ${result.count || 0} 条记录`)
    await loadData()
  } catch (e) { alert(e?.response?.data?.message || '计提失败') }
}
async function approveProvision(p) {
  if (!confirm(`批准「${p.customerName || p.customerId}」的计提记录？`)) return
  try { await api.post(`/bad-debt-provisions/${p.id}/approve`); await loadData() } catch (e) { alert(e?.response?.data?.message || '操作失败') }
}

// ── 订单关闭 ──
function openCloseOrder(o) { closeOrderModal.value = { show: true, orderId: o.id, orderNumber: o.orderNumber, reason: '' } }
async function submitCloseOrder() {
  const m = closeOrderModal.value
  if (!m.reason) { alert('请填写关闭原因'); return }
  try { await api.post(`/orders/${m.orderId}/close`, { reason: m.reason }); m.show = false; await loadData() } catch (e) { alert(e?.response?.data?.message || '关闭失败') }
}

// ── 回款凭证 ──
function openEvidenceModal(p) {
  const existing = (p.evidenceUrls || []).join('\n')
  evidenceModal.value = { show: true, paymentId: p.id, urlsText: existing }
}
async function submitEvidence() {
  const urls = evidenceModal.value.urlsText.split('\n').map(s => s.trim()).filter(Boolean)
  try { await api.put(`/payments/${evidenceModal.value.paymentId}/evidence`, { evidenceUrls: urls }); evidenceModal.value.show = false; await loadData() } catch (e) { alert(e?.response?.data?.message || '保存失败') }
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
    toast.success('AI 审查完成')
  } catch (e) { toast.error('AI 审查失败') }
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
