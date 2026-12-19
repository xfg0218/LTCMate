<template>
  <div class="page-view" v-if="contract">
    <div class="detail-header">
      <div class="detail-title-group">
        <div style="display:flex;align-items:center;gap:8px">
          <button class="btn-ghost btn-icon" @click="$router.back()">←</button>
          <h1 class="detail-title">{{ contract.name }}</h1>
          <span class="badge" :class="statusBadge">{{ $t(`contract.status_${contract.status}`) || contract.status }}</span>
        </div>
        <p class="detail-subtitle">{{ contract.code }} · {{ getCustomerName(contract.customerId) }}</p>
      </div>
      <div class="detail-actions">
        <button class="btn btn-ai btn-sm" :disabled="aiReviewLoading" @click="handleAIReview">{{ aiReviewLoading ? '...' : '🤖' }} {{ aiReviewLoading ? $t('common.loading') : $t('ai.aiReview') }}</button>
        <AIResultPanel v-if="aiReviewResult" :generated-by="aiReviewResult.generatedBy || 'ai'" @regenerate="handleAIReview">{{ typeof aiReviewResult === 'string' ? aiReviewResult : JSON.stringify(aiReviewResult, null, 2) }}</AIResultPanel>
        <button v-if="contract.status === 'draft'" v-perm="'contract:submit'" class="btn btn-primary btn-sm" @click="handleSubmitSign">{{ $t('contract.submitSign') }}</button>
        <button v-if="contract.status === 'approved'" v-perm="'contract:edit'" class="btn btn-outline btn-sm" @click="advance()">{{ $t('contract.toSealing') }}</button>
        <button v-if="contract.status === 'sealing'" v-perm="'contract:edit'" class="btn btn-primary btn-sm" @click="advance()">{{ $t('contract.toSigned') }}</button>
        <button v-if="contract.status === 'signed'" v-perm="'contract:edit'" class="btn btn-outline btn-sm" @click="advance()">{{ $t('contract.toCompleted') }}</button>
        <button v-if="['signed', 'completed'].includes(contract.status)" class="btn-ghost btn-sm" @click="handleTerminate">{{ $t('contract.toTerminated') }}</button>
        <button v-perm="'contract:edit'" class="btn btn-outline" @click="openEditModal">{{ $t('common.edit') }}</button>
      </div>
    </div>

    <!-- CLM Tabs -->
    <div class="tab-bar">
      <div v-for="t in tabs" :key="t.key" class="tab-item" :class="{ active: activeTab === t.key }" @click="activeTab = t.key; loadTab(t.key)">{{ $t(t.label) }}</div>
    </div>

    <!-- Basic Info Tab -->
    <div v-if="activeTab === 'info'" class="detail-section">
      <div class="detail-grid-2col">
        <div class="card">
          <div class="card-header"><h3>{{ $t('contract.basicInfo') }}</h3></div>
          <div class="card-body">
            <div class="info-grid">
              <div class="info-item"><span class="info-label">{{ $t('contract.amount') }}</span><span class="info-value amount">¥{{ (contract.amount || 0).toLocaleString() }}</span></div>
              <div class="info-item"><span class="info-label">{{ $t('contract.signDate') }}</span><span class="info-value">{{ contract.signDate || '-' }}</span></div>
              <div class="info-item"><span class="info-label">{{ $t('contract.startDate') }}</span><span class="info-value">{{ contract.startDate || '-' }}</span></div>
              <div class="info-item"><span class="info-label">{{ $t('contract.endDate') }}</span><span class="info-value">{{ contract.endDate || '-' }}</span></div>
              <div class="info-item"><span class="info-label">{{ $t('contract.owner') }}</span><span class="info-value">{{ contract.owner }}</span></div>
            </div>
          </div>
        </div>

        <div class="card">
          <div class="card-header"><h3>{{ $t('contract.paymentMilestones') || '回款里程碑' }}</h3></div>
          <div class="card-body">
            <div class="milestone-list">
              <div v-for="m in contract.milestones" :key="m.id" class="milestone-item">
                <div class="milestone-status" :class="m.status"></div>
                <div class="milestone-info"><div class="milestone-name">{{ m.name }}</div><div class="milestone-date">{{ m.date }}</div></div>
                <div class="milestone-amount">¥{{ (m.amount || 0).toLocaleString() }}</div>
              </div>
              <div v-if="!contract.milestones?.length" style="padding:16px;text-align:center;color:var(--text-tertiary)">{{ $t('contract.noTemplates') }}</div>
            </div>
          </div>
        </div>
      </div>

      <!-- 寄送与归档 -->
      <div class="card" style="margin-top:16px">
        <div class="card-header"><h3>{{ $t('contract.shippingArchive') }}</h3></div>
        <div class="card-body">
          <div class="form-row" style="grid-template-columns:repeat(3,1fr)">
            <div class="form-group"><label class="form-label">{{ $t('contract.shippingMethod') }}</label>
              <select class="form-input" v-model="shipForm.shipping_method">
                <option value="">-</option>
                <option value="express">{{ $t('contract.shippingMethod_express') }}</option>
                <option value="courier">{{ $t('contract.shippingMethod_courier') }}</option>
                <option value="electronic">{{ $t('contract.shippingMethod_electronic') }}</option>
              </select>
            </div>
            <div class="form-group"><label class="form-label">{{ $t('contract.trackingNo') }}</label><input class="form-input" v-model="shipForm.tracking_no" /></div>
            <div class="form-group"><label class="form-label">{{ $t('contract.shippedAt') }}</label><input class="form-input" type="date" v-model="shipForm.shipped_at" /></div>
          </div>
          <div class="form-row">
            <div class="form-group"><label class="form-label">{{ $t('contract.scanFileUrl') }}</label><input class="form-input" v-model="shipForm.scan_file_url" /></div>
            <div class="form-group"><label class="form-label">{{ $t('contract.archiveLocation') }}</label><input class="form-input" v-model="shipForm.archive_location" :placeholder="$t('contract.archiveLocationPlaceholder')" /></div>
          </div>
          <button class="btn btn-outline btn-sm" @click="saveShipping">{{ $t('common.save') }}</button>
        </div>
      </div>
    </div>

    <!-- Negotiations Tab -->
    <div v-if="activeTab === 'negotiations'" class="detail-section">
      <div style="margin-bottom:12px"><button class="btn btn-primary btn-sm" @click="showNegoModal = true; negoForm = {}">+ {{ $t('contract.addNegotiation') }}</button></div>
      <div v-for="n in negotiations" :key="n.id" class="timeline-item">
        <div class="timeline-header">
          <span class="badge badge-info">{{ $t('contract.negoRound') }} {{ n.round }}</span>
          <span style="font-weight:600;font-size:14px">{{ n.topic }}</span>
          <span class="badge" :class="n.status === 'confirmed' ? 'badge-success' : n.status === 'closed' ? 'badge-neutral' : 'badge-warning'">{{ $t(`contract.negoStatus_${n.status}`) || n.status }}</span>
          <span style="font-size:12px;color:var(--text-tertiary)">{{ (n.createdAt || '').slice(0, 10) }} · {{ n.participants }}</span>
          <button class="btn-ghost btn-sm" @click="confirmNego(n)" v-if="n.status === 'ongoing'">{{ $t('contract.negoStatus_confirmed') }}</button>
        </div>
        <div v-if="n.content" style="margin-top:6px;font-size:13px">{{ n.content }}</div>
        <div style="margin-top:6px;font-size:13px;display:grid;grid-template-columns:1fr 1fr;gap:8px">
          <div v-if="n.consensus"><span class="badge badge-success" style="margin-right:6px">{{ $t('contract.consensus') }}</span>{{ n.consensus }}</div>
          <div v-if="n.disagreement"><span class="badge badge-danger" style="margin-right:6px">{{ $t('contract.disagreement') }}</span>{{ n.disagreement }}</div>
          <div v-if="n.concession > 0"><span class="badge badge-warning" style="margin-right:6px">{{ $t('contract.concession') }}</span>¥{{ n.concession.toLocaleString() }}</div>
          <div v-if="n.exchangeTerms"><span class="badge badge-neutral" style="margin-right:6px">{{ $t('contract.exchangeTerms') }}</span>{{ n.exchangeTerms }}</div>
        </div>
      </div>
      <div v-if="!negotiations.length" style="text-align:center;color:var(--text-tertiary);padding:20px">{{ $t('contract.noNegotiations') }}</div>
    </div>

    <!-- Seals Tab -->
    <div v-if="activeTab === 'seals'" class="detail-section">
      <div style="margin-bottom:12px"><button v-perm="'contract:seal'" class="btn btn-primary btn-sm" @click="showSealModal = true; sealForm = { sealType: 'contract_seal', copies: 2 }">+ {{ $t('contract.addSeal') }}</button></div>
      <table class="table">
        <thead><tr><th>{{ $t('contract.sealType') }}</th><th>{{ $t('contract.copies') }}</th><th>{{ $t('contract.applicantName') }}</th><th>{{ $t('contract.appliedAt') }}</th><th>{{ $t('common.status') }}</th><th></th></tr></thead>
        <tbody>
          <tr v-for="s in seals" :key="s.id">
            <td>{{ $t(`contract.sealType_${s.sealType}`) || s.sealType }}</td>
            <td>{{ s.copies }}</td>
            <td>{{ s.applicantName || '-' }}</td>
            <td>{{ s.appliedAt || '-' }}</td>
            <td><span class="badge" :class="sealBadge(s.status)">{{ $t(`contract.sealStatus_${s.status}`) || s.status }}</span></td>
            <td><button v-if="s.status === 'approved'" class="btn-ghost btn-sm" @click="markStamped(s)">{{ $t('contract.markStamped') }}</button></td>
          </tr>
          <tr v-if="!seals.length"><td colspan="6" style="text-align:center;color:var(--text-tertiary)">{{ $t('contract.noSeals') }}</td></tr>
        </tbody>
      </table>

      <h3 class="sub-title" style="margin-top:20px">{{ $t('contract.esignStatus') }}</h3>
      <div v-if="esignInfo?.hasFlow" style="padding:12px;background:var(--bg-secondary);border-radius:8px">
        <div style="display:flex;gap:16px;flex-wrap:wrap;align-items:center">
          <span><strong>{{ $t('contract.esignFlowId') }}:</strong> {{ esignInfo.flowId }}</span>
          <span class="badge" :class="{'badge-info': esignInfo.status === 'signing', 'badge-success': esignInfo.status === 'signed', 'badge-danger': esignInfo.status === 'revoked', 'badge-default': esignInfo.status === 'expired'}">
            {{ $t('contract.esign' + esignInfo.status?.charAt(0).toUpperCase() + esignInfo.status?.slice(1)) || esignInfo.status }}
          </span>
          <span><strong>{{ $t('contract.esignSignUrl') }}:</strong> <a v-if="esignInfo.signUrl" :href="esignInfo.signUrl" target="_blank" style="color:var(--primary-color)">{{ esignInfo.signUrl?.slice(0, 40) }}...</a></span>
          <span v-if="esignInfo.expireAt"><strong>{{ $t('contract.esignExpireAt') }}:</strong> {{ esignInfo.expireAt?.slice(0, 16).replace('T', ' ') }}</span>
          <span><strong>{{ $t('contract.esignProvider') }}:</strong> {{ esignInfo.provider }}</span>
        </div>
        <div v-if="esignInfo.status === 'signing'" style="margin-top:8px">
          <button class="btn btn-danger btn-sm" @click="revokeESign">{{ $t('contract.revokeESign') }}</button>
        </div>
      </div>
      <div v-else style="text-align:center;color:var(--text-tertiary);padding:12px">{{ $t('contract.esignNoFlow') }}</div>
    </div>

    <!-- Clauses Tab（条款库） -->
    <div v-if="activeTab === 'clauses'" class="detail-section">
      <p style="font-size:13px;color:var(--text-secondary);margin-bottom:12px">{{ $t('contract.clauseLib') }}</p>
      <table class="table"><thead><tr><th>{{ $t('contract.clauseName') }}</th><th>{{ $t('contract.clauseCategory') }}</th><th>{{ $t('contract.clauseContent') }}</th><th>{{ $t('contract.riskLevel') }}</th></tr></thead>
        <tbody>
          <tr v-for="c in clauses" :key="c.id"><td>{{ c.clauseName }}</td><td>{{ c.clauseCategory }}</td><td style="max-width:420px;font-size:13px">{{ c.clauseContent?.slice(0, 100) }}{{ (c.clauseContent?.length || 0) > 100 ? '...' : '' }}</td><td><span class="badge" :class="riskLevelBadge(c.riskLevel)">{{ $t(`contract.riskLevel_${c.riskLevel}`) || c.riskLevel }}</span></td></tr>
          <tr v-if="!clauses.length"><td colspan="4" style="text-align:center;color:var(--text-tertiary)">{{ $t('contract.noClauses') }}</td></tr>
        </tbody>
      </table>
    </div>

    <!-- 订单与回款 Tab（关联视图） -->
    <div v-if="activeTab === 'orders'" class="detail-section">
      <h3 style="margin-top:0">{{ $t('contract.contractOrders') }}</h3>
      <table class="table">
        <thead><tr><th>{{ $t('contract.orderNumber') }}</th><th>{{ $t('contract.moneyAmount') }}</th><th>{{ $t('common.status') }}</th><th>{{ $t('contract.collectionProgress') }}</th><th>{{ $t('contract.created') }}</th></tr></thead>
        <tbody>
          <tr v-for="o in contractOrders" :key="o.id">
            <td>{{ o.orderNumber || o.id }}</td>
            <td>¥{{ (o.amount || 0).toLocaleString() }}</td>
            <td><span class="status-pill" :class="'pill-' + (o.status || 'draft')">{{ orderStatusLabel(o.status) }}</span></td>
            <td>{{ o.paymentMethod || '-' }}</td>
            <td>{{ (o.createdAt || '').slice(0, 10) }}</td>
          </tr>
          <tr v-if="!contractOrders.length"><td colspan="5" style="text-align:center;color:var(--text-tertiary)">{{ $t('contract.noOrders') }}</td></tr>
        </tbody>
      </table>
      <h3 style="margin-top:24px">{{ $t('contract.collectionRecords') }}</h3>
      <table class="table">
        <thead><tr><th>{{ $t('contract.collectionDate') }}</th><th>{{ $t('contract.moneyAmount') }}</th><th>{{ $t('contract.collectionMethod') }}</th><th>{{ $t('common.status') }}</th><th>{{ $t('bid.remark') }}</th></tr></thead>
        <tbody>
          <tr v-for="p in contractPayments" :key="p.id">
            <td>{{ (p.paymentDate || p.createdAt || '').slice(0, 10) }}</td>
            <td>¥{{ (p.amount || 0).toLocaleString() }}</td>
            <td>{{ p.paymentMethod || '-' }}</td>
            <td><span class="badge" :class="p.confirmed ? 'badge-success' : 'badge-warning'">{{ p.confirmed ? $t('contract.collectionConfirmed') : $t('contract.collectionPending') }}</span></td>
            <td>{{ p.remark || '-' }}</td>
          </tr>
          <tr v-if="!contractPayments.length"><td colspan="5" style="text-align:center;color:var(--text-tertiary)">{{ $t('contract.noCollections') }}</td></tr>
        </tbody>
      </table>
    </div>

    <!-- Reviews Tab -->
    <div v-if="activeTab === 'reviews'" class="detail-section">
      <div style="margin-bottom:12px"><button class="btn btn-primary btn-sm" @click="showReviewModal = true; reviewForm = { reviewType: 'legal' }">+ {{ $t('contract.addReview') }}</button></div>
      <div v-for="r in contractReviews" :key="r.id" class="timeline-item">
        <div class="timeline-header">
          <span class="badge badge-info">{{ $t(`contract.reviewType_${r.reviewType}`) || r.reviewType }}</span>
          <span class="badge" :class="r.reviewResult === 'pass' ? 'badge-success' : r.reviewResult === 'reject' ? 'badge-danger' : 'badge-warning'">{{ $t(`contract.result_${r.reviewResult}`) || r.reviewResult }}</span>
          <span style="font-size:12px;color:var(--text-tertiary)">{{ (r.reviewedAt || r.createdAt || '').slice(0, 10) }}</span>
        </div>
        <div v-if="r.reviewNotes" style="margin-top:4px;font-size:13px">{{ r.reviewNotes }}</div>
      </div>
      <div v-if="!contractReviews.length" style="text-align:center;color:var(--text-tertiary);padding:20px">{{ $t('contract.noClauses') }}</div>
    </div>

    <!-- Changes Tab -->
    <div v-if="activeTab === 'changes'" class="detail-section">
      <div style="margin-bottom:12px"><button class="btn btn-primary btn-sm" @click="showChangeModal = true; changeForm = { changeType: 'supplement' }">+ {{ $t('contract.addChange') }}</button></div>
      <table class="table"><thead><tr><th>{{ $t('contract.changeType') }}</th><th>{{ $t('contract.changeReason') }}</th><th>{{ $t('contract.changeContent') }}</th><th>{{ $t('common.status') }}</th><th>{{ $t('common.date') }}</th></tr></thead>
        <tbody>
          <tr v-for="ch in contractChanges" :key="ch.id">
            <td>{{ $t(`contract.changeType_${ch.changeType}`) || ch.changeType }}</td>
            <td style="max-width:240px;font-size:13px">{{ ch.changeReason }}</td>
            <td style="max-width:300px;font-size:13px">{{ ch.changeContent || '-' }}</td>
            <td><span class="badge" :class="ch.status === 'active' || ch.status === 'approved' ? 'badge-success' : ch.status === 'rejected' ? 'badge-danger' : 'badge-warning'">{{ $t(`contract.changeStatus_${ch.status}`) || ch.status }}</span></td>
            <td>{{ (ch.createdAt || '').slice(0, 10) }}</td>
          </tr>
          <tr v-if="!contractChanges.length"><td colspan="5" style="text-align:center;color:var(--text-tertiary)">{{ $t('contract.noChanges') }}</td></tr>
        </tbody>
      </table>
    </div>

    <!-- Amendments Tab（变更审批流 Sprint9 #61） -->
    <div v-if="activeTab === 'amendments'" class="detail-section">
      <div style="margin-bottom:12px"><button class="btn btn-primary btn-sm" @click="showAmendmentModal = true; amendmentForm = { type: 'amount_change' }">+ {{ $t('contract.initiateAmendment') }}</button></div>
      <table class="table"><thead><tr><th>{{ $t('contract.changeType') }}</th><th>{{ $t('contract.description') }}</th><th>{{ $t('contract.originalValue') }}</th><th>{{ $t('contract.newValue') }}</th><th>{{ $t('common.status') }}</th><th>{{ $t('contract.requester') }}</th><th>{{ $t('contract.approver') }}</th><th>{{ $t('common.actions') }}</th></tr></thead>
        <tbody>
          <tr v-for="a in amendments" :key="a.id">
            <td><span class="badge badge-info">{{ amendmentTypeLabel(a.type) }}</span></td>
            <td style="max-width:240px;font-size:13px">{{ a.description }}</td>
            <td style="font-size:13px">{{ a.originalValue || '-' }}</td>
            <td style="font-size:13px">{{ a.newValue || '-' }}</td>
            <td><span class="badge" :class="amendmentBadge(a.status)">{{ amendmentStatusLabel(a.status) }}</span></td>
            <td style="font-size:13px">{{ a.requesterName || '-' }}</td>
            <td style="font-size:13px">{{ a.approverName || '-' }}<div v-if="a.approvedAt" style="font-size:11px;color:var(--text-tertiary)">{{ a.approvedAt.slice(0, 10) }}</div></td>
            <td>
              <button v-if="a.status === 'pending'" class="btn-ghost btn-sm" @click="openApproveModal(a)">{{ $t('contract.reviewAmendment') }}</button>
            </td>
          </tr>
          <tr v-if="!amendments.length"><td colspan="8" style="text-align:center;color:var(--text-tertiary)">{{ $t('contract.noAmendments') }}</td></tr>
        </tbody>
      </table>
    </div>

    <!-- Obligations Tab -->
    <div v-if="activeTab === 'obligations'" class="detail-section">
      <div style="margin-bottom:12px"><button class="btn btn-primary btn-sm" @click="showObligationModal = true; obligationForm = { obligationType: 'delivery' }">+ {{ $t('contract.addObligation') }}</button></div>
      <table class="table"><thead><tr><th>{{ $t('contract.obligationName') }}</th><th>{{ $t('contract.obligationType') }}</th><th>{{ $t('contract.dueDate') }}</th><th>{{ $t('common.status') }}</th><th></th></tr></thead>
        <tbody>
          <tr v-for="o in obligations" :key="o.id">
            <td style="max-width:320px">{{ o.description }}</td>
            <td>{{ $t(`contract.obligationType_${o.obligationType}`) || o.obligationType }}</td>
            <td>{{ o.dueDate || '-' }}</td>
            <td><span class="badge" :class="obligBadge(o.status)">{{ $t(`contract.obligStatus_${o.status}`) || o.status }}</span></td>
            <td>
              <button v-if="o.status !== 'completed'" class="btn-ghost btn-sm" @click="completeObligation(o)">✓</button>
              <button class="btn-ghost btn-sm" @click="deleteObligation(o)">✕</button>
            </td>
          </tr>
          <tr v-if="!obligations.length"><td colspan="5" style="text-align:center;color:var(--text-tertiary)">{{ $t('contract.noObligations') }}</td></tr>
        </tbody>
      </table>
    </div>

    <!-- Payment Plan Tab -->
    <div v-if="activeTab === 'paymentPlan'" class="detail-section">
      <div style="margin-bottom:12px"><button class="btn btn-primary btn-sm" @click="showPlanModal = true; planForm = { paymentType: 'advance' }">+ {{ $t('contract.addPlan') }}</button></div>
      <table class="table"><thead><tr><th>{{ $t('contract.installmentNo') }}</th><th>{{ $t('contract.paymentType') }}</th><th>{{ $t('contract.planAmount') }}</th><th>{{ $t('contract.percentage') }}</th><th>{{ $t('contract.planDate') }}</th><th>{{ $t('common.status') }}</th><th></th></tr></thead>
        <tbody>
          <tr v-for="p in paymentPlans" :key="p.id">
            <td>{{ p.installmentNo }}</td>
            <td>{{ $t(`contract.paymentType_${p.paymentType}`) || p.paymentType }}<div v-if="p.description" style="font-size:12px;color:var(--text-tertiary)">{{ p.description }}</div></td>
            <td style="font-weight:600">¥{{ (p.amount || 0).toLocaleString() }}</td>
            <td>{{ p.percentage ? p.percentage + '%' : '-' }}</td>
            <td>{{ p.plannedDate || '-' }}</td>
            <td><span class="badge" :class="planBadge(p.status)">{{ $t(`contract.planStatus_${p.status}`) || p.status }}</span></td>
            <td>
              <button v-if="p.status === 'pending'" class="btn-ghost btn-sm" @click="updatePlan(p, { status: 'invoiced' })">{{ $t('contract.planStatus_invoiced') }}</button>
              <button v-if="p.status === 'invoiced'" class="btn-ghost btn-sm" @click="updatePlan(p, { status: 'paid', actual_date: today() })">{{ $t('contract.planStatus_paid') }}</button>
              <button class="btn-ghost btn-sm" @click="deletePlan(p)">✕</button>
            </td>
          </tr>
          <tr v-if="!paymentPlans.length"><td colspan="7" style="text-align:center;color:var(--text-tertiary)">{{ $t('contract.noPlans') }}</td></tr>
        </tbody>
      </table>
    </div>

    <!-- Rule Review Tab（L1 规则版审查） -->
    <div v-if="activeTab === 'ruleReview'" class="detail-section">
      <div style="margin-bottom:12px;display:flex;align-items:center;gap:12px">
        <button class="btn btn-primary btn-sm" :disabled="ruleReviewing" @click="runRuleReview">
          {{ ruleReviewing ? '...' : $t('ruleReview.run') }}
        </button>
        <span v-if="ruleReview && ruleReview.riskLevel" class="badge" :class="riskBadge">
          {{ $t('ruleReview.level_' + ruleReview.riskLevel) }}
        </span>
        <span v-if="ruleReview && ruleReview.reviewedAt" style="font-size:12px;color:var(--text-tertiary)">
          {{ ruleReview.reviewedAt?.slice(0, 16).replace('T', ' ') }} · {{ ruleReview.reviewerName }}
        </span>
      </div>
      <div v-if="ruleReview && ruleReview.items?.length" class="rule-items">
        <div v-for="it in ruleReview.items" :key="it.rule" class="rule-item">
          <span class="badge" :class="itemBadge(it)">{{ itemSeverityLabel(it) }}</span>
          <span class="rule-name">{{ $t('ruleReview.rules.' + it.rule) }}</span>
          <span class="rule-msg" :class="{ fail: !it.passed }">{{ it.message }}</span>
        </div>
      </div>
      <div v-else style="text-align:center;color:var(--text-tertiary);padding:20px">{{ $t('ruleReview.empty') }}</div>

      <h3 class="sub-title" style="margin-top:24px">{{ $t('contract.compareWithTemplate') }}</h3>
      <div style="display:flex;gap:8px;align-items:center;margin-bottom:12px">
        <select class="form-input" style="width:240px" v-model="selectedTemplateId">
          <option value="">{{ $t('contract.selectTemplate') }}</option>
          <option v-for="t in templates" :key="t.id" :value="t.id">{{ t.name }}</option>
        </select>
        <button class="btn btn-outline btn-sm" :disabled="!selectedTemplateId || comparing" @click="runComparison">
          {{ comparing ? '...' : $t('contract.runComparison') }}
        </button>
      </div>
      <div v-if="comparisonResult" class="comparison-result">
        <div class="badge" :class="{'badge-danger': comparisonResult.riskLevel === 'high', 'badge-warning': comparisonResult.riskLevel === 'medium', 'badge-info': comparisonResult.riskLevel === 'low', 'badge-success': comparisonResult.riskLevel === 'none'}" style="margin-bottom:8px">
          {{ comparisonResult.summary }}
        </div>
        <div v-if="comparisonResult.missingClauses?.length" style="margin-bottom:8px">
          <strong style="color:var(--danger)">{{ $t('contract.missingClauses') }}:</strong>
          <span v-for="c in comparisonResult.missingClauses" :key="c" class="badge badge-danger" style="margin:2px">{{ c }}</span>
        </div>
        <div v-if="comparisonResult.modifiedClauses?.length" style="margin-bottom:8px">
          <strong style="color:var(--warning, #f5a623)">{{ $t('contract.modifiedClauses') }}:</strong>
          <span v-for="c in comparisonResult.modifiedClauses" :key="c" class="badge badge-warning" style="margin:2px">{{ c }}</span>
        </div>
        <div v-if="comparisonResult.addedClauses?.length">
          <strong style="color:var(--text-secondary)">{{ $t('contract.addedClauses') }}:</strong>
          <span v-for="c in comparisonResult.addedClauses" :key="c" class="badge badge-default" style="margin:2px">{{ c }}</span>
        </div>
      </div>
      <div v-else-if="comparisonLoaded" style="text-align:center;color:var(--text-tertiary);padding:12px">{{ $t('contract.noComparison') }}</div>
    </div>

    <!-- Edit Modal -->
    <Teleport to="body">
      <div v-if="showModal" class="modal-overlay" @click.self="showModal = false">
        <div class="modal">
          <div class="modal-header"><h3>{{ $t('common.edit') }} - {{ contract.code }}</h3><button class="btn-ghost btn-icon" @click="showModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-group"><label class="form-label form-required">{{ $t('contract.name') }}</label><input class="form-input" v-model="form.name" /></div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('contract.customer') }}</label>
                <select class="form-input" v-model="form.customerId" disabled><option v-for="c in dataStore.customers" :key="c.id" :value="c.id">{{ c.name }}</option></select>
              </div>
              <div class="form-group"><label class="form-label">{{ $t('contract.amount') }}</label><input class="form-input" type="number" v-model.number="form.amount" /></div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('contract.signDate') }}</label><input class="form-input" type="date" v-model="form.signDate" /></div>
              <div class="form-group"><label class="form-label">{{ $t('contract.status') }}</label>
                <select class="form-input" v-model="form.status" disabled>
                  <option value="draft">{{ $t('contract.status_draft') }}</option>
                  <option value="pending">{{ $t('contract.status_pending') }}</option>
                  <option value="approved">{{ $t('contract.status_approved') }}</option>
                  <option value="sealing">{{ $t('contract.status_sealing') }}</option>
                  <option value="signed">{{ $t('contract.status_signed') }}</option>
                  <option value="completed">{{ $t('contract.status_completed') }}</option>
                  <option value="terminated">{{ $t('contract.status_terminated') }}</option>
                </select>
              </div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('contract.startDate') }}</label><input class="form-input" type="date" v-model="form.startDate" /></div>
              <div class="form-group"><label class="form-label">{{ $t('contract.endDate') }}</label><input class="form-input" type="date" v-model="form.endDate" /></div>
            </div>
            <div class="form-group">
              <label class="form-label">{{ $t('ruleReview.terms') }}</label>
              <textarea class="form-input" rows="4" v-model="form.terms" :placeholder="$t('ruleReview.termsPlaceholder')"></textarea>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showModal = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="handleSave" :disabled="!form.name || submitting">{{ submitting ? '...' : $t('common.save') }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- Negotiation Modal -->
    <Teleport to="body">
      <div v-if="showNegoModal" class="modal-overlay" @click.self="showNegoModal = false">
        <div class="modal" style="max-width:640px">
          <div class="modal-header"><h3>{{ $t('contract.addNegotiation') }}</h3><button class="btn-ghost btn-icon" @click="showNegoModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('contract.negoRound') }}</label><input class="form-input" type="number" v-model.number="negoForm.round" /></div>
              <div class="form-group"><label class="form-label">{{ $t('contract.negoTopic') }}</label><input class="form-input" v-model="negoForm.topic" /></div>
            </div>
            <div class="form-group"><label class="form-label">{{ $t('contract.negoContent') }}</label><textarea class="form-input" rows="3" v-model="negoForm.content"></textarea></div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('contract.consensus') }}</label><textarea class="form-input" rows="2" v-model="negoForm.consensus"></textarea></div>
              <div class="form-group"><label class="form-label">{{ $t('contract.disagreement') }}</label><textarea class="form-input" rows="2" v-model="negoForm.disagreement"></textarea></div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('contract.concession') }}</label><input class="form-input" type="number" v-model.number="negoForm.concession" /></div>
              <div class="form-group"><label class="form-label">{{ $t('contract.exchangeTerms') }}</label><input class="form-input" v-model="negoForm.exchangeTerms" /></div>
            </div>
            <div class="form-group"><label class="form-label">{{ $t('contract.participants') }}</label><input class="form-input" v-model="negoForm.participants" /></div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showNegoModal = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="saveNego">{{ $t('common.save') }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- Seal Modal -->
    <Teleport to="body">
      <div v-if="showSealModal" class="modal-overlay" @click.self="showSealModal = false">
        <div class="modal">
          <div class="modal-header"><h3>{{ $t('contract.addSeal') }}</h3><button class="btn-ghost btn-icon" @click="showSealModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-group"><label class="form-label">{{ $t('contract.sealType') }}</label>
              <select class="form-input" v-model="sealForm.sealType">
                <option value="contract_seal">{{ $t('contract.sealType_contract_seal') }}</option>
                <option value="official_seal">{{ $t('contract.sealType_official_seal') }}</option>
                <option value="legal_seal">{{ $t('contract.sealType_legal_seal') }}</option>
              </select>
            </div>
            <div class="form-group"><label class="form-label">{{ $t('contract.copies') }}</label><input class="form-input" type="number" v-model.number="sealForm.copies" /></div>
            <div class="form-group"><label class="form-label">{{ $t('bid.remark') }}</label><textarea class="form-input" rows="2" v-model="sealForm.remark"></textarea></div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showSealModal = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="saveSeal">{{ $t('common.save') }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- Review Modal -->
    <Teleport to="body">
      <div v-if="showReviewModal" class="modal-overlay" @click.self="showReviewModal = false">
        <div class="modal">
          <div class="modal-header"><h3>{{ $t('contract.addReview') }}</h3><button class="btn-ghost btn-icon" @click="showReviewModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-group"><label class="form-label">{{ $t('contract.reviewType') }}</label>
              <select class="form-input" v-model="reviewForm.reviewType">
                <option value="legal">{{ $t('contract.reviewType_legal') }}</option>
                <option value="finance">{{ $t('contract.reviewType_finance') }}</option>
                <option value="business">{{ $t('contract.reviewType_business') }}</option>
                <option value="technical">{{ $t('contract.reviewType_technical') }}</option>
                <option value="management">{{ $t('contract.reviewType_management') }}</option>
              </select>
            </div>
            <div class="form-group"><label class="form-label">{{ $t('contract.reviewResult') }}</label>
              <select class="form-input" v-model="reviewForm.reviewResult">
                <option value="pass">{{ $t('contract.result_pass') }}</option>
                <option value="conditional">{{ $t('contract.result_conditional') }}</option>
                <option value="reject">{{ $t('contract.result_reject') }}</option>
              </select>
            </div>
            <div class="form-group"><label class="form-label">{{ $t('contract.reviewNotes') }}</label><textarea class="form-input" rows="3" v-model="reviewForm.reviewNotes"></textarea></div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showReviewModal = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="saveReview">{{ $t('common.save') }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- Change Modal -->
    <Teleport to="body">
      <div v-if="showChangeModal" class="modal-overlay" @click.self="showChangeModal = false">
        <div class="modal" style="max-width:640px">
          <div class="modal-header"><h3>{{ $t('contract.addChange') }}</h3><button class="btn-ghost btn-icon" @click="showChangeModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-group"><label class="form-label">{{ $t('contract.changeType') }}</label>
              <select class="form-input" v-model="changeForm.changeType">
                <option value="supplement">{{ $t('contract.changeType_supplement') }}</option>
                <option value="modification">{{ $t('contract.changeType_modification') }}</option>
                <option value="termination">{{ $t('contract.changeType_termination') }}</option>
                <option value="extension">{{ $t('contract.changeType_extension') }}</option>
              </select>
            </div>
            <div class="form-group"><label class="form-label">{{ $t('contract.changeReason') }} *</label><textarea class="form-input" rows="2" v-model="changeForm.changeReason"></textarea></div>
            <div class="form-group"><label class="form-label">{{ $t('contract.changeContent') }}</label><textarea class="form-input" rows="3" v-model="changeForm.changeContent"></textarea></div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showChangeModal = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="saveChange">{{ $t('common.save') }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- Amendment Modal（发起变更 Sprint9 #61） -->
    <Teleport to="body">
      <div v-if="showAmendmentModal" class="modal-overlay" @click.self="showAmendmentModal = false">
        <div class="modal" style="max-width:640px">
          <div class="modal-header"><h3>{{ $t('contract.initiateContractAmendment') }}</h3><button class="btn-ghost btn-icon" @click="showAmendmentModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-group"><label class="form-label">{{ $t('contract.changeType') }} *</label>
              <select class="form-input" v-model="amendmentForm.type">
                <option value="amount_change">{{ $t('contract.amendmentType_amount_change') }}</option>
                <option value="term_change">{{ $t('contract.amendmentType_term_change') }}</option>
                <option value="scope_change">{{ $t('contract.amendmentType_scope_change') }}</option>
                <option value="party_change">{{ $t('contract.amendmentType_party_change') }}</option>
                <option value="other">{{ $t('contract.amendmentType_other') }}</option>
              </select>
            </div>
            <div class="form-group"><label class="form-label">{{ $t('contract.amendmentDescription') }} *</label><textarea class="form-input" rows="3" v-model="amendmentForm.description" :placeholder="$t('contract.amendmentDescriptionPlaceholder')"></textarea></div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('contract.originalValue') }}</label><input class="form-input" v-model="amendmentForm.originalValue" :placeholder="$t('contract.originalValuePlaceholder')" /></div>
              <div class="form-group"><label class="form-label">{{ $t('contract.newValue') }}</label><input class="form-input" v-model="amendmentForm.newValue" :placeholder="$t('contract.newValuePlaceholder')" /></div>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showAmendmentModal = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="saveAmendment">{{ $t('contract.submitAmendment') }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- Approve Amendment Modal（审批变更 Sprint9 #61） -->
    <Teleport to="body">
      <div v-if="showApproveModal" class="modal-overlay" @click.self="showApproveModal = false">
        <div class="modal" style="max-width:520px">
          <div class="modal-header"><h3>{{ $t('contract.reviewAmendmentTitle') }}</h3><button class="btn-ghost btn-icon" @click="showApproveModal = false">✕</button></div>
          <div class="modal-body">
            <div style="padding:12px;background:var(--bg-secondary);border-radius:8px;margin-bottom:16px">
              <div style="font-size:13px"><strong>{{ $t('contract.changeType') }}: </strong>{{ amendmentTypeLabel(approvingAmendment?.type) }}</div>
              <div style="font-size:13px;margin-top:4px"><strong>{{ $t('contract.description') }}: </strong>{{ approvingAmendment?.description }}</div>
              <div style="font-size:13px;margin-top:4px;display:flex;gap:16px">
                <span><strong>{{ $t('contract.originalValue') }}: </strong>{{ approvingAmendment?.originalValue || '-' }}</span>
                <span><strong>{{ $t('contract.newValue') }}: </strong>{{ approvingAmendment?.newValue || '-' }}</span>
              </div>
              <div style="font-size:13px;margin-top:4px"><strong>{{ $t('contract.requester') }}: </strong>{{ approvingAmendment?.requesterName }}</div>
            </div>
            <div class="form-group"><label class="form-label">{{ $t('contract.approvalComment') }}</label><textarea class="form-input" rows="3" v-model="approveForm.comment" :placeholder="$t('contract.approvalCommentPlaceholder')"></textarea></div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showApproveModal = false">{{ $t('common.cancel') }}</button>
            <button class="btn" style="background:var(--danger);color:#fff" @click="handleApprove(false)">{{ $t('contract.result_reject') }}</button>
            <button class="btn btn-primary" @click="handleApprove(true)">{{ $t('contract.result_pass') }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- Obligation Modal -->
    <Teleport to="body">
      <div v-if="showObligationModal" class="modal-overlay" @click.self="showObligationModal = false">
        <div class="modal">
          <div class="modal-header"><h3>{{ $t('contract.addObligation') }}</h3><button class="btn-ghost btn-icon" @click="showObligationModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-group"><label class="form-label">{{ $t('contract.obligationName') }} *</label><textarea class="form-input" rows="2" v-model="obligationForm.description"></textarea></div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('contract.obligationType') }}</label>
                <select class="form-input" v-model="obligationForm.obligationType">
                  <option value="delivery">{{ $t('contract.obligationType_delivery') }}</option>
                  <option value="milestone">{{ $t('contract.obligationType_milestone') }}</option>
                  <option value="payment">{{ $t('contract.obligationType_payment') }}</option>
                  <option value="service">{{ $t('contract.obligationType_service') }}</option>
                  <option value="document">{{ $t('contract.obligationType_document') }}</option>
                </select>
              </div>
              <div class="form-group"><label class="form-label">{{ $t('contract.dueDate') }}</label><input class="form-input" type="date" v-model="obligationForm.dueDate" /></div>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showObligationModal = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="saveObligation">{{ $t('common.save') }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- Payment Plan Modal -->
    <Teleport to="body">
      <div v-if="showPlanModal" class="modal-overlay" @click.self="showPlanModal = false">
        <div class="modal">
          <div class="modal-header"><h3>{{ $t('contract.addPlan') }}</h3><button class="btn-ghost btn-icon" @click="showPlanModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('contract.installmentNo') }}</label><input class="form-input" type="number" v-model.number="planForm.installmentNo" /></div>
              <div class="form-group"><label class="form-label">{{ $t('contract.paymentType') }}</label>
                <select class="form-input" v-model="planForm.paymentType">
                  <option value="advance">{{ $t('contract.paymentType_advance') }}</option>
                  <option value="milestone">{{ $t('contract.paymentType_milestone') }}</option>
                  <option value="acceptance">{{ $t('contract.paymentType_acceptance') }}</option>
                  <option value="warranty">{{ $t('contract.paymentType_warranty') }}</option>
                </select>
              </div>
            </div>
            <div class="form-group"><label class="form-label">{{ $t('contract.planName') }}</label><input class="form-input" v-model="planForm.description" /></div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('contract.planAmount') }} *</label><input class="form-input" type="number" v-model.number="planForm.amount" /></div>
              <div class="form-group"><label class="form-label">{{ $t('contract.percentage') }}</label><input class="form-input" type="number" v-model.number="planForm.percentage" /></div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('contract.planDate') }}</label><input class="form-input" type="date" v-model="planForm.plannedDate" /></div>
              <div class="form-group"><label class="form-label">{{ $t('contract.triggerCondition') }}</label><input class="form-input" v-model="planForm.triggerCondition" /></div>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showPlanModal = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="savePlan">{{ $t('common.save') }}</button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
  <div v-else class="page-view" style="text-align:center;padding:80px"><p style="color:var(--text-tertiary)">{{ $t('common.loading') }}</p></div>
</template>

<script setup>
import { computed, reactive, ref, onMounted } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useDataStore } from '@/stores/data'
import { useToast } from '@/composables/useToast'
import { api } from '@/stores/app'
import AIResultPanel from '@/components/common/AIResultPanel.vue'

const route = useRoute()
const { t } = useI18n()
const dataStore = useDataStore()
const toast = useToast()
const cid = route.params.id

const contract = computed(() => dataStore.getContractById(cid))
const activeTab = ref('info')
const clauses = ref([])
const contractReviews = ref([])
const contractChanges = ref([])
const amendments = ref([])
const obligations = ref([])
const paymentPlans = ref([])
const negotiations = ref([])
const seals = ref([])
const contractOrders = ref([])
const contractPayments = ref([])

const tabs = [
  { key: 'info', label: 'contract.basicInfo' },
  { key: 'negotiations', label: 'contract.negotiations' },
  { key: 'seals', label: 'contract.seals' },
  { key: 'ruleReview', label: 'ruleReview.tab' },
  { key: 'reviews', label: 'contract.reviews' },
  { key: 'changes', label: 'contract.changes' },
  { key: 'amendments', label: 'contract.amendments' },
  { key: 'obligations', label: 'contract.obligations' },
  { key: 'paymentPlan', label: 'contract.paymentPlan' },
  { key: 'orders', label: 'contract.ordersAndCollections' },
  { key: 'clauses', label: 'contract.clauses' },
]

const statusBadge = computed(() => {
  const map = { draft: 'badge-neutral', pending: 'badge-warning', approved: 'badge-info', sealing: 'badge-warning', signed: 'badge-success', completed: 'badge-info', terminated: 'badge-danger', expired: 'badge-neutral' }
  return map[contract.value?.status] || 'badge-neutral'
})

function getCustomerName(id) { return dataStore.getCustomerById(id)?.name || contract.value?.customerName || '-' }
function sealBadge(s) { return { draft: 'badge-neutral', approved: 'badge-info', stamped: 'badge-success', rejected: 'badge-danger' }[s] || 'badge-neutral' }
function obligBadge(s) { return { pending: 'badge-warning', in_progress: 'badge-info', completed: 'badge-success', overdue: 'badge-danger' }[s] || 'badge-neutral' }
function planBadge(s) { return { pending: 'badge-warning', invoiced: 'badge-info', paid: 'badge-success', overdue: 'badge-danger' }[s] || 'badge-neutral' }
function riskLevelBadge(l) { return { low: 'badge-success', medium: 'badge-warning', high: 'badge-danger' }[l] || 'badge-neutral' }
function today() { return new Date().toISOString().slice(0, 10) }

async function loadTab(key) {
  try {
    if (key === 'clauses') clauses.value = await dataStore.fetchContractClauses()
    else if (key === 'reviews') contractReviews.value = await dataStore.fetchContractReviews(cid)
    else if (key === 'changes') contractChanges.value = await dataStore.fetchContractChanges(cid)
    else if (key === 'amendments') amendments.value = await dataStore.fetchContractAmendments(cid)
    else if (key === 'obligations') obligations.value = await dataStore.fetchContractObligations(cid)
    else if (key === 'paymentPlan') paymentPlans.value = await dataStore.fetchContractPaymentPlans(cid)
    else if (key === 'negotiations') negotiations.value = await dataStore.fetchContractNegotiations(cid)
    else if (key === 'seals') seals.value = await dataStore.fetchContractSeals(cid)
    else if (key === 'ruleReview') ruleReview.value = await dataStore.fetchContractRuleReview(cid)
    else if (key === 'orders') { contractOrders.value = await dataStore.fetchOrders(cid) || []; contractPayments.value = await dataStore.fetchPaymentRecords(cid) || [] }
  } catch (e) { console.error(e) }
}

// ── 状态流转 ──
async function handleSubmitSign() {
  try {
    await dataStore.submitContractSign(cid)
    toast.success(t('contract.signApprovalSubmitted'))
  } catch (e) { toast.error(e.response?.data?.message || t('contract.submitFailed')) }
}
async function advance() {
  try {
    await dataStore.advanceContract(cid)
    toast.success(t('contract.statusUpdated'))
    if (contract.value?.status === 'signed' && !contract.value.signDate) await dataStore.fetchContracts()
  } catch (e) { toast.error(e.response?.data?.message || t('contract.operationFailed')) }
}
async function handleTerminate() {
  if (!confirm(t('contract.terminateConfirm', { name: contract.value?.name }))) return
  await dataStore.updateContract(cid, { status: 'terminated' })
  toast.success(t('contract.terminated'))
}

// ── 寄送与归档 ──
const shipForm = reactive({ shipping_method: '', tracking_no: '', shipped_at: '', scan_file_url: '', archive_location: '' })
function initShipForm() {
  const c = contract.value
  if (!c) return
  shipForm.shipping_method = c.shippingMethod || ''
  shipForm.tracking_no = c.trackingNo || ''
  shipForm.shipped_at = c.shippedAt || ''
  shipForm.scan_file_url = c.scanFileUrl || ''
  shipForm.archive_location = c.archiveLocation || ''
}
async function saveShipping() {
  const payload = { ...shipForm }
  if (!payload.shipped_at && payload.shipping_method) payload.shipped_at = today()
  await dataStore.updateContract(cid, payload)
  toast.success(t('contract.shippingSaved'))
}

// ── 谈判 ──
const showNegoModal = ref(false)
const negoForm = ref({})
async function saveNego() {
  await dataStore.createContractNegotiation(cid, negoForm.value)
  showNegoModal.value = false
  negotiations.value = await dataStore.fetchContractNegotiations(cid)
}
async function confirmNego(n) {
  await dataStore.updateContractNegotiation(n.id, { status: 'confirmed' })
  negotiations.value = await dataStore.fetchContractNegotiations(cid)
}

// ── 用印 ──
const showSealModal = ref(false)
const sealForm = ref({})
async function saveSeal() {
  await dataStore.createContractSeal(cid, sealForm.value)
  showSealModal.value = false
  seals.value = await dataStore.fetchContractSeals(cid)
}
async function markStamped(s) {
  await dataStore.updateContractSeal(s.id, { status: 'stamped' })
  seals.value = await dataStore.fetchContractSeals(cid)
}

// ── 评审/变更/义务/付款计划 ──
const showReviewModal = ref(false); const reviewForm = ref({})
async function saveReview() {
  await dataStore.createContractReview(cid, reviewForm.value)
  showReviewModal.value = false
  contractReviews.value = await dataStore.fetchContractReviews(cid)
}
const showChangeModal = ref(false); const changeForm = ref({})
async function saveChange() {
  if (!changeForm.value.changeReason) return
  await dataStore.createContractChange(cid, changeForm.value)
  showChangeModal.value = false
  contractChanges.value = await dataStore.fetchContractChanges(cid)
}

// ── 变更审批流（Sprint9 #61） ──
const showAmendmentModal = ref(false)
const amendmentForm = ref({})
const showApproveModal = ref(false)
const approvingAmendment = ref(null)
const approveForm = ref({ comment: '' })

function orderStatusLabel(status) {
  return ['draft', 'approved', 'shipping', 'delivered', 'completed', 'canceled'].includes(status) ? t(`contract.orderStatus_${status}`) : status
}
function amendmentTypeLabel(type) {
  return ['amount_change', 'term_change', 'scope_change', 'party_change', 'other'].includes(type) ? t(`contract.amendmentType_${type}`) : type
}
function amendmentStatusLabel(status) {
  return ['draft', 'pending', 'approved', 'rejected'].includes(status) ? t(`contract.amendmentStatus_${status}`) : status
}
function amendmentBadge(status) {
  return { draft: 'badge-neutral', pending: 'badge-warning', approved: 'badge-success', rejected: 'badge-danger' }[status] || 'badge-neutral'
}
async function saveAmendment() {
  if (!amendmentForm.value.description) return
  await dataStore.createContractAmendment(cid, amendmentForm.value)
  showAmendmentModal.value = false
  amendments.value = await dataStore.fetchContractAmendments(cid)
  toast.success(t('contract.amendmentSubmitted'))
}
function openApproveModal(a) {
  approvingAmendment.value = a
  approveForm.value = { comment: '' }
  showApproveModal.value = true
}
async function handleApprove(approved) {
  try {
    await dataStore.approveContractAmendment(cid, approvingAmendment.value.id, {
      approved,
      comment: approveForm.value.comment,
    })
    showApproveModal.value = false
    amendments.value = await dataStore.fetchContractAmendments(cid)
    toast.success(t(approved ? 'contract.amendmentApproved' : 'contract.amendmentRejected'))
  } catch (e) {
    toast.error(e.response?.data?.message || t('contract.operationFailed'))
  }
}

const showObligationModal = ref(false); const obligationForm = ref({})
async function saveObligation() {
  if (!obligationForm.value.description) return
  await dataStore.createContractObligation(cid, obligationForm.value)
  showObligationModal.value = false
  obligations.value = await dataStore.fetchContractObligations(cid)
}
async function completeObligation(o) {
  await dataStore.updateContractObligation(cid, o.id, { status: 'completed', completed_at: new Date().toISOString() })
  obligations.value = await dataStore.fetchContractObligations(cid)
}
async function deleteObligation(o) {
  if (!confirm(t('contract.deleteObligationConfirm'))) return
  await dataStore.deleteContractObligation(cid, o.id)
  obligations.value = await dataStore.fetchContractObligations(cid)
}
const showPlanModal = ref(false); const planForm = ref({})
async function savePlan() {
  if (!planForm.value.amount) return
  if (!planForm.value.installmentNo) planForm.value.installmentNo = paymentPlans.value.length + 1
  await dataStore.createContractPaymentPlan(cid, planForm.value)
  showPlanModal.value = false
  paymentPlans.value = await dataStore.fetchContractPaymentPlans(cid)
}
async function updatePlan(p, updates) {
  await dataStore.updateContractPaymentPlan(cid, p.id, updates)
  paymentPlans.value = await dataStore.fetchContractPaymentPlans(cid)
}
async function deletePlan(p) {
  if (!confirm(t('contract.deletePlanConfirm'))) return
  await dataStore.deleteContractPaymentPlan(cid, p.id)
  paymentPlans.value = await dataStore.fetchContractPaymentPlans(cid)
}

// ── 规则版审查（L1） ──
const ruleReview = ref(null)
const ruleReviewing = ref(false)

const riskBadge = computed(() => ({
  high: 'badge-danger', medium: 'badge-warning', low: 'badge-info', none: 'badge-success',
}[ruleReview.value?.riskLevel] || 'badge-neutral'))

function itemBadge(it) {
  if (it.passed) return 'badge-success'
  return { risk: 'badge-danger', warning: 'badge-warning', info: 'badge-neutral' }[it.severity] || 'badge-neutral'
}
function itemSeverityLabel(it) {
  if (it.passed) return '✓'
  return ['risk', 'warning', 'info'].includes(it.severity) ? t(`contract.ruleSeverity_${it.severity}`) : it.severity
}
async function runRuleReview() {
  ruleReviewing.value = true
  try {
    ruleReview.value = await dataStore.ruleReviewContract(cid)
    toast.success(t('ruleReview.done'))
  } catch (e) {
    toast.error(e.response?.data?.message || t('ruleReview.failed'))
  } finally {
    ruleReviewing.value = false
  }
}

// ── 模板比对 ──
const templates = ref([])
const selectedTemplateId = ref('')
const comparing = ref(false)
const comparisonResult = ref(null)
const comparisonLoaded = ref(false)

async function loadTemplates() {
  try {
    templates.value = await dataStore.fetchContractTemplates()
  } catch { templates.value = [] }
}

async function runComparison() {
  if (!selectedTemplateId.value) return
  comparing.value = true
  comparisonLoaded.value = false
  try {
    comparisonResult.value = await dataStore.compareContractWithTemplate(cid, selectedTemplateId.value)
    comparisonLoaded.value = true
  } catch (e) {
    toast.error(e.response?.data?.message || t('contract.comparisonFailed'))
    comparisonResult.value = null
    comparisonLoaded.value = true
  } finally {
    comparing.value = false
  }
}

// ── 电子签状态 ──
const esignInfo = ref(null)

async function loadESignStatus() {
  try {
    const res = await api.get(`/contracts/${cid}/e-sign/status`)
    esignInfo.value = res.data?.data || res.data
  } catch { esignInfo.value = null }
}

async function revokeESign() {
  if (!confirm(t('contract.revokeESignConfirm'))) return
  try {
    await api.post(`/contracts/${cid}/e-sign/revoke`)
    toast.success(t('contract.esignRevokedSuccess'))
    await loadESignStatus()
  } catch (e) {
    toast.error(e.response?.data?.message || t('contract.revokeFailed'))
  }
}

onMounted(async () => {
  if (!dataStore.loaded) {
    try { await dataStore.ensure(['customers']) } catch (e) { toast.error(t('contract.loadFailed')) }
  }
  initShipForm()
  loadTemplates()
  loadESignStatus()
})

// Edit Modal
const showModal = ref(false)
const submitting = ref(false)
const form = reactive({ name: '', customerId: '', amount: 0, signDate: '', startDate: '', endDate: '', status: 'draft', terms: '' })

function openEditModal() {
  const c = contract.value
  form.name = c.name; form.customerId = c.customerId; form.amount = c.amount
  form.signDate = c.signDate || ''; form.startDate = c.startDate || ''; form.endDate = c.endDate || ''
  form.status = c.status
  form.terms = c.terms || ''
  showModal.value = true
}

async function handleSave() {
  if (!form.name) return
  submitting.value = true
  try {
    const payload = {
      name: form.name, customer_id: form.customerId, amount: Number(form.amount),
      sign_date: form.signDate, start_date: form.startDate, end_date: form.endDate,
      status: form.status, terms: form.terms,
    }
    await dataStore.updateContract(cid, payload)
    toast.success(t('message.updateSuccess'))
    showModal.value = false
  } catch (e) { toast.error(e.response?.data?.message || t('contract.operationFailed')) }
  finally { submitting.value = false }
}

// ── Sprint12 AI 合同智能审查 ──
const aiReviewResult = ref(null)
const aiReviewLoading = ref(false)
async function handleAIReview() {
  aiReviewLoading.value = true
  try {
    aiReviewResult.value = await dataStore.aiImpactAnalysis(cid)
    toast.success(t('contract.aiReviewDone'))
  } catch (e) { toast.error(t('contract.aiReviewFailed')) }
  finally { aiReviewLoading.value = false }
}
</script>

<style scoped>
.tab-bar { display: flex; gap: 4px; margin-bottom: 16px; border-bottom: 1px solid var(--border-color); overflow-x: auto; }
.tab-item { padding: 8px 16px; cursor: pointer; font-size: 14px; color: var(--text-secondary); border-bottom: 2px solid transparent; white-space: nowrap; transition: all .2s; }
.tab-item.active { color: var(--primary-color); border-bottom-color: var(--primary-color); font-weight: 600; }
.tab-item:hover { color: var(--primary-color); }
.detail-grid-2col { display: grid; grid-template-columns: 1fr 1fr; gap: 16px; }
@media (max-width: 900px) { .detail-grid-2col { grid-template-columns: 1fr; } }
.info-value.amount { font-size: 18px; font-weight: 700; color: var(--primary); }
.timeline-item { padding: 12px 0; border-bottom: 1px solid var(--border-color); }
.timeline-header { display: flex; align-items: center; gap: 8px; }
.modal-overlay { position: fixed; inset: 0; z-index: 1000; background: rgba(0,0,0,.45); backdrop-filter: blur(4px); display: grid; place-items: center; }
.modal-header { display: flex; justify-content: space-between; align-items: center; padding: 20px 24px 0; }
.modal-header h3 { font-size: 16px; font-weight: 600; margin: 0; }
.modal-body { padding: 20px 24px; }
.modal-footer { display: flex; justify-content: flex-end; gap: 8px; padding: 0 24px 20px; }
.form-row { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; }
.form-required::after { content: ' *'; color: var(--danger); }
.rule-items { display: flex; flex-direction: column; gap: 8px; }
.rule-item { display: flex; align-items: center; gap: 10px; padding: 10px 12px; border: 1px solid var(--border-color); border-radius: 8px; font-size: 13px; }
.rule-name { font-weight: 600; white-space: nowrap; }
.rule-msg { color: var(--text-secondary); }
.rule-msg.fail { color: var(--danger, #e5484d); }
</style>
