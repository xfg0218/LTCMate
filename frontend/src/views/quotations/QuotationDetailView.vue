<template>
  <div class="page-view">
    <!-- Loading -->
    <LoadingSpinner v-if="loading" :text="t('common.loading')" />

    <!-- Not Found -->
    <EmptyState
      v-else-if="notFound"
      icon="?"
      :title="t('quotation.noData')"
    >
      <button class="btn btn-outline" @click="router.push('/quotations')">{{ t('common.back') }}</button>
    </EmptyState>

    <!-- Main Content -->
    <template v-else-if="quotation">
      <!-- Back link -->
      <router-link to="/quotations" class="back-link">&larr; {{ t('common.back') }}</router-link>

      <PageHeader :title="quotation.title || t('quotation.untitled')" :subtitle="headerSubtitle">
        <StatusBadge :status="quotation.status" :labels="statusLabels" :type="statusType" />
        <button class="btn btn-outline" @click="openEditModal">{{ t('quotation.edit') }}</button>
        <button class="btn btn-outline" @click="openPdfHtml">{{ t('quotation.pdfPrint') }}</button>
        <button class="btn btn-outline" @click="handleGeneratePPT">{{ t('quotation.pptOutline') }}</button>
        <button v-if="quotation.status === 'draft' || quotation.status === 'rejected'" class="btn btn-primary" @click="handleSubmitApproval">
          {{ t('quotation.submitApproval') }}
        </button>
        <span v-if="quotation.status === 'pending_approval'" class="approval-hint">
          ⏳ {{ t('quotation.approvalInProgress') }}
        </span>
        <button v-if="quotation.status === 'approved'" class="btn btn-primary" @click="handleSendToCustomer">
          {{ t('quotation.status_sent') }}
        </button>
      </PageHeader>

      <!-- Tabs -->
      <div class="tab-nav">
        <button
          v-for="tab in tabs"
          :key="tab.key"
          class="tab-btn"
          :class="{ active: activeTab === tab.key }"
          @click="activeTab = tab.key"
        >
          {{ t(tab.label) }}
        </button>
      </div>

      <!-- Tab 1: Basic Info + Line Items -->
      <div v-show="activeTab === 'items'" class="tab-content">
        <!-- Info Card -->
        <div class="card" style="margin-bottom:var(--sp-4)">
          <div class="card-header"><h3>{{ t('quotation.title') }}</h3></div>
          <div class="card-body">
            <div class="info-grid">
              <div class="info-item">
                <span class="info-label">{{ t('quotation.number') }}</span>
                <span class="info-value">{{ quotation.quotNumber || quotation.id }}</span>
              </div>
              <div class="info-item">
                <span class="info-label">{{ t('quotation.name') }}</span>
                <span class="info-value">{{ quotation.title || '-' }}</span>
              </div>
              <div class="info-item">
                <span class="info-label">{{ t('quotation.version') }}</span>
                <span class="info-value">v{{ quotation.version || 1 }}</span>
              </div>
              <div class="info-item">
                <span class="info-label">{{ t('quotation.status') }}</span>
                <span class="info-value">
                  <StatusBadge :status="quotation.status" :labels="statusLabels" :type="statusType" />
                </span>
              </div>
              <div class="info-item">
                <span class="info-label">{{ t('quotation.amount') }}</span>
                <span class="info-value">&yen;{{ formatNumber(quotation.totalAmount) }}</span>
              </div>
              <div class="info-item">
                <span class="info-label">{{ t('quotation.discount') }}</span>
                <span class="info-value">{{ quotation.discountRate || 100 }}%</span>
              </div>
              <div class="info-item">
                <span class="info-label">{{ t('quotation.finalAmount') }}</span>
                <span class="info-value" style="font-size:18px;font-weight:700;color:var(--primary)">
                  &yen;{{ formatNumber(finalAmount) }}
                </span>
              </div>
              <div class="info-item">
                <span class="info-label">{{ t('quotation.validUntil') }}</span>
                <span class="info-value">{{ quotation.validUntil || '-' }}</span>
              </div>
              <div class="info-item">
                <span class="info-label">{{ t('quotation.paymentTerms') }}</span>
                <span class="info-value">{{ quotation.paymentTerms || '-' }}</span>
              </div>
              <div class="info-item">
                <span class="info-label">{{ t('quotation.notesAndAssumptions') }}</span>
                <span class="info-value">{{ quotation.assumptions || quotation.scopeIncluded || '-' }}</span>
              </div>
              <div class="info-item" v-if="quotation.opportunityId">
                <span class="info-label">{{ t('quotation.linkedOpportunity') }}</span>
                <span class="info-value">
                  <router-link :to="`/opportunities/${quotation.opportunityId}`" class="table-link">
                    {{ getOpportunityName(quotation.opportunityId) }}
                  </router-link>
                </span>
              </div>
              <div class="info-item" v-if="quotation.notes">
                <span class="info-label">{{ t('quotation.remark') }}</span>
                <span class="info-value">{{ quotation.notes }}</span>
              </div>
              <div class="info-item" v-if="quotation.floorAmount != null || quotation.targetAmount != null">
                <span class="info-label">{{ t('quotation.negotiationTargets') }}</span>
                <span class="info-value">
                  {{ t('quotation.floorAndTarget', { floor: formatNumber(quotation.floorAmount), target: formatNumber(quotation.targetAmount) }) }}
                </span>
              </div>
              <div class="info-item" v-if="quotation.negoStrategy">
                <span class="info-label">{{ t('quotation.negotiationStrategy') }}</span>
                <span class="info-value">{{ quotation.negoStrategy }}</span>
              </div>
            </div>
          </div>
        </div>

        <!-- Line Items Table -->
        <div class="card">
          <div class="card-header">
            <h3>{{ t('quotation.items') }}</h3>
            <button class="btn btn-primary btn-sm" @click="openItemModal()">{{ t('quotation.itemAdd') }}</button>
          </div>
          <div class="card-body">
            <table v-if="items.length" class="data-table">
              <thead>
                <tr>
                  <th>{{ t('quotation.itemName') }}</th>
                  <th>{{ t('quotation.itemSpec') }}</th>
                  <th class="col-num">{{ t('quotation.itemQty') }}</th>
                  <th>{{ t('quotation.itemUnit') }}</th>
                  <th class="col-num">{{ t('quotation.itemPrice') }}</th>
                  <th class="col-num">{{ t('quotation.itemDiscount') }}</th>
                  <th class="col-num">{{ t('quotation.itemTotal') }}</th>
                  <th class="col-actions"></th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="item in items" :key="item.id">
                  <td>{{ item.itemName }}</td>
                  <td>{{ item.specification || '-' }}</td>
                  <td class="col-num">{{ item.quantity }}</td>
                  <td>{{ item.unit || '-' }}</td>
                  <td class="col-num">&yen;{{ formatNumber(item.unitPrice) }}</td>
                  <td class="col-num">{{ item.isCustom ? t('quotation.customItem') : t('quotation.standardItem') }}</td>
                  <td class="col-num" style="font-weight:600">&yen;{{ formatNumber(item.subtotal != null ? item.subtotal : calcItemTotal(item)) }}</td>
                  <td class="col-actions">
                    <button class="btn-ghost btn-sm" @click="openItemModal(item)">{{ t('common.edit') }}</button>
                    <button class="btn-ghost btn-sm" style="color:var(--danger)" @click="handleDeleteItem(item)">{{ t('common.delete') }}</button>
                  </td>
                </tr>
              </tbody>
              <tfoot>
                <tr>
                  <td colspan="6" style="text-align:right;font-weight:600">{{ t('quotation.amount') }}:</td>
                  <td class="col-num" style="font-weight:600">&yen;{{ formatNumber(totalAmount) }}</td>
                  <td></td>
                </tr>
                <tr>
                  <td colspan="6" style="text-align:right;font-weight:600">{{ t('quotation.discount') }}:</td>
                  <td class="col-num" style="font-weight:600">{{ quotation.discountRate || 100 }}%</td>
                  <td></td>
                </tr>
                <tr>
                  <td colspan="6" style="text-align:right;font-weight:700">{{ t('quotation.finalAmount') }}:</td>
                  <td class="col-num" style="font-weight:700;color:var(--primary)">&yen;{{ formatNumber(finalAmount) }}</td>
                  <td></td>
                </tr>
              </tfoot>
            </table>
            <EmptyState v-else :title="t('quotation.noItems')" />
          </div>
        </div>
      </div>

      <!-- Tab 2: Version History -->
      <div v-show="activeTab === 'versions'" class="tab-content">
        <div class="card">
          <div class="card-header"><h3>{{ t('quotation.versions') }}</h3></div>
          <div class="card-body">
            <div v-if="versions.length" class="version-timeline">
              <div v-for="ver in versions" :key="ver.id" class="version-item">
                <div class="version-marker"></div>
                <div class="version-body">
                  <div class="version-header">
                    <span class="version-num">v{{ ver.version }}</span>
                    <span class="version-date">{{ ver.createdAt || ver.created_at || '-' }}</span>
                    <span v-if="ver.operator" class="version-operator">{{ ver.operator }}</span>
                  </div>
                  <div class="version-amount">&yen;{{ formatNumber(ver.amount || ver.totalAmount) }}</div>
                  <div v-if="ver.snapshot || ver.summary" class="version-snapshot">
                    {{ t('quotation.versionSnapshot') }}: {{ ver.snapshot || ver.summary }}
                  </div>
                </div>
              </div>
            </div>
            <EmptyState v-else :title="t('quotation.noData')" />
          </div>
        </div>
      </div>

      <!-- Tab 3: Cost Estimation -->
      <div v-show="activeTab === 'cost'" class="tab-content">
        <div class="card">
          <div class="card-header">
            <h3>{{ t('costEstimation.title') }}</h3>
          </div>
          <div class="card-body">
            <div class="cost-form">
              <div v-for="field in costFields" :key="field.key" class="form-group cost-field">
                <label class="form-label">{{ t(field.label) }}</label>
                <input
                  class="form-input"
                  type="number"
                  min="0"
                  step="0.01"
                  v-model.number="costForm[field.key]"
                />
              </div>
            </div>

            <div class="cost-summary">
              <div class="cost-summary-row">
                <span>{{ t('costEstimation.total') }}</span>
                <span class="cost-value">&yen;{{ formatNumber(totalCost) }}</span>
              </div>
              <div class="cost-summary-row">
                <span>{{ t('quotation.finalAmount') }}</span>
                <span class="cost-value">&yen;{{ formatNumber(finalAmount) }}</span>
              </div>
              <div class="cost-summary-row">
                <span>{{ t('costEstimation.grossProfit') }}</span>
                <span class="cost-value" :class="{ 'text-danger': grossProfit < 0 }">&yen;{{ formatNumber(grossProfit) }}</span>
              </div>
              <div class="cost-summary-row">
                <span>{{ t('costEstimation.grossMargin') }}</span>
                <span class="cost-value" :class="marginClass">{{ grossMargin.toFixed(1) }}%</span>
              </div>
            </div>

            <div class="cost-actions">
              <button
                v-if="hasCostData"
                class="btn btn-primary"
                @click="handleSaveCost"
                :disabled="submitting"
              >
                {{ submitting ? '...' : t('costEstimation.update') }}
              </button>
              <button
                v-else
                class="btn btn-primary"
                @click="handleSaveCost"
                :disabled="submitting"
              >
                {{ submitting ? '...' : t('costEstimation.create') }}
              </button>
            </div>
          </div>
        </div>
      </div>

      <!-- Tab 4: Negotiation Records -->
      <div v-show="activeTab === 'negotiations'" class="tab-content">
        <div class="card">
          <div class="card-header">
            <h3>{{ t('negotiation.title') }}</h3>
            <button class="btn btn-primary btn-sm" @click="openNegoModal()">{{ t('negotiation.add') }}</button>
          </div>
          <div class="card-body">
            <div v-if="negotiations.length" class="nego-list">
              <div v-for="nego in negotiations" :key="nego.id" class="nego-card">
                <div class="nego-card-header">
                  <span class="nego-round">{{ t('negotiation.round') }} {{ nego.round }}</span>
                  <span class="nego-date">{{ nego.createdAt }}</span>
                  <span class="badge" :class="nego.status === 'closed' ? 'badge-success' : 'badge-warning'">
                    {{ nego.status === 'closed' ? t('negotiation.status_closed') : t('negotiation.status_ongoing') }}
                  </span>
                  <span class="nego-actions">
                    <button class="btn-ghost btn-sm" @click="openNegoModal(nego)">{{ t('common.edit') }}</button>
                  </span>
                </div>
                <div class="nego-card-body">
                  <div class="nego-field">
                    <span class="nego-field-label">{{ t('negotiation.topic') }}</span>
                    <span class="nego-field-value">{{ nego.topic || '-' }}</span>
                  </div>
                  <div class="nego-field" v-if="nego.content">
                    <span class="nego-field-label">{{ t('quotation.negotiationContent') }}</span>
                    <span class="nego-field-value">{{ nego.content }}</span>
                  </div>
                  <div class="nego-field">
                    <span class="nego-field-label">{{ t('quotation.consensus') }}</span>
                    <span class="nego-field-value">{{ nego.consensus || '-' }}</span>
                  </div>
                  <div class="nego-field">
                    <span class="nego-field-label">{{ t('quotation.disagreement') }}</span>
                    <span class="nego-field-value">{{ nego.disagreement || '-' }}</span>
                  </div>
                  <div class="nego-field">
                    <span class="nego-field-label">{{ t('negotiation.concession') }}</span>
                    <span class="nego-field-value">&yen;{{ formatNumber(nego.concession) }}{{ nego.concessionType ? ` (${concessionTypeLabel(nego.concessionType)})` : '' }}</span>
                  </div>
                  <div class="nego-field">
                    <span class="nego-field-label">{{ t('negotiation.exchange') }}</span>
                    <span class="nego-field-value">{{ nego.exchangeTerms || '-' }}</span>
                  </div>
                  <div class="nego-field" v-if="nego.participants">
                    <span class="nego-field-label">{{ t('quotation.participants') }}</span>
                    <span class="nego-field-value">{{ nego.participants }}</span>
                  </div>
                  <div class="nego-field" v-if="nego.nextRoundTime">
                    <span class="nego-field-label">{{ t('negotiation.nextStep') }}</span>
                    <span class="nego-field-value">{{ nego.nextRoundTime }}</span>
                  </div>
                </div>
              </div>
              <div v-if="negotiations.length" class="nego-summary">
                {{ t('quotation.totalConcession') }}: <b>&yen;{{ formatNumber(totalConcession) }}</b>
                <span v-if="quotation.floorAmount != null" style="margin-left:12px;">
                  {{ t('quotation.roomToFloor') }}: &yen;{{ formatNumber(Math.max(0, (quotation.finalAmount || 0) - quotation.floorAmount - totalConcession)) }}
                </span>
              </div>
            </div>
            <EmptyState v-else :title="t('negotiation.noData')" />
          </div>
        </div>
      </div>

      <!-- Tab: 客户阅读跟踪（#192） -->
      <div v-show="activeTab === 'tracking'" class="tab-content">
        <div class="card">
          <div class="card-header">
            <h3>{{ t('quotation.customerReadTracking') }}</h3>
            <button class="btn btn-outline btn-sm" @click="copyTrackLink">{{ t('quotation.copyTrackLink') }}</button>
          </div>
          <div class="card-body">
            <div class="info-grid" style="margin-bottom:var(--sp-4)">
              <div class="info-item">
                <span class="info-label">{{ t('quotation.openCount') }}</span>
                <span class="info-value" style="font-size:18px;font-weight:700;color:var(--primary)">{{ readSummary.openCount || 0 }}</span>
              </div>
              <div class="info-item">
                <span class="info-label">{{ t('quotation.lastRead') }}</span>
                <span class="info-value">{{ readSummary.lastReadAt || t('quotation.notYet') }}</span>
              </div>
            </div>
            <table class="table" v-if="readEvents.length">
              <thead>
                <tr><th>{{ t('quotation.eventTime') }}</th><th>{{ t('quotation.event') }}</th><th>{{ t('quotation.channel') }}</th><th>{{ t('quotation.customer') }}</th><th>{{ t('quotation.sourceIp') }}</th><th>{{ t('quotation.device') }}</th></tr>
              </thead>
              <tbody>
                <tr v-for="ev in readEvents" :key="ev.id">
                  <td>{{ formatTime(ev.createdAt) }}</td>
                  <td>
                    <span class="badge" :class="ev.eventType === 'sent' ? 'badge-info' : 'badge-success'">
                      {{ readEventLabel(ev.eventType) }}
                    </span>
                  </td>
                  <td>{{ readChannelLabel(ev.channel) }}</td>
                  <td>{{ ev.customerName || '-' }}</td>
                  <td>{{ ev.ip || '-' }}</td>
                  <td style="max-width:220px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap">{{ ev.device || '-' }}</td>
                </tr>
              </tbody>
            </table>
            <EmptyState v-else :title="t('quotation.noReadEvents')" />
          </div>
        </div>
      </div>

      <!-- Tab: ROI 测算（#203） -->
      <div v-show="activeTab === 'roi'" class="tab-content">
        <div class="card">
          <div class="card-header"><h3>{{ t('quotation.roiCalculator') }}</h3></div>
          <div class="card-body">
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">{{ t('quotation.annualSaving') }}</label>
                <input class="form-input" type="number" min="0" v-model.number="roiForm.annualSaving" />
              </div>
              <div class="form-group">
                <label class="form-label">{{ t('quotation.efficiencyGain') }}</label>
                <input class="form-input" type="number" min="0" v-model.number="roiForm.efficiencyGainPct" />
              </div>
              <div class="form-group">
                <label class="form-label">{{ t('quotation.annualRevenueBase') }}</label>
                <input class="form-input" type="number" min="0" v-model.number="roiForm.annualRevenueBase" />
              </div>
              <div class="form-group">
                <label class="form-label">{{ t('quotation.otherAnnualBenefit') }}</label>
                <input class="form-input" type="number" min="0" v-model.number="roiForm.otherBenefit" />
              </div>
              <div class="form-group">
                <label class="form-label">{{ t('quotation.calculationYears') }}</label>
                <input class="form-input" type="number" min="1" v-model.number="roiForm.years" />
              </div>
            </div>
            <button class="btn btn-primary" @click="handleSaveROI" :disabled="submitting">
              {{ submitting ? '...' : t('quotation.calculateAndSave') }}
            </button>
            <div v-if="roiOutputs" class="roi-result">
              <div class="roi-item"><span>{{ t('quotation.customerInvestment') }}</span><b>&yen;{{ formatNumber(roiOutputs.investment) }}</b></div>
              <div class="roi-item"><span>{{ t('quotation.estimatedAnnualBenefit') }}</span><b style="color:var(--success)">&yen;{{ formatNumber(roiOutputs.annualBenefit) }}</b></div>
              <div class="roi-item"><span>{{ t('quotation.paybackPeriod') }}</span><b>{{ t('quotation.months', { count: (roiOutputs.paybackMonths || 0).toFixed(1) }) }}</b></div>
              <div class="roi-item"><span>{{ t('quotation.totalBenefitYears', { years: roiForm.years || 3 }) }}</span><b>&yen;{{ formatNumber(roiOutputs.totalBenefit) }}</b></div>
              <div class="roi-item"><span>{{ t('quotation.roiYears', { years: roiForm.years || 3 }) }}</span><b :style="{ color: roiOutputs.roi3yPct >= 0 ? 'var(--success)' : 'var(--danger)' }">{{ (roiOutputs.roi3yPct || 0).toFixed(0) }}%</b></div>
            </div>
          </div>
        </div>
      </div>

      <!-- PPT 大纲弹窗（#201） -->
      <Teleport to="body">
        <div v-if="showPptModal" class="modal-overlay" @click.self="showPptModal = false">
          <div class="modal" style="max-width:720px">
            <div class="modal-header">
              <h3>{{ t('quotation.pptOutlineTitle') }}</h3>
              <button class="modal-close" @click="showPptModal = false">×</button>
            </div>
            <div class="modal-body">
              <div v-for="(sl, i) in pptSlides" :key="i" class="ppt-slide">
                <div class="ppt-slide-no">{{ t('quotation.slideNumber', { number: i + 1 }) }}</div>
                <div class="ppt-slide-title">{{ sl.title }}</div>
                <ul>
                  <li v-for="(b, j) in sl.bullets" :key="j">{{ b }}</li>
                </ul>
              </div>
            </div>
            <div class="modal-footer">
              <button class="btn btn-outline" @click="copyPptText">{{ t('quotation.copyOutline') }}</button>
              <button class="btn btn-primary" @click="showPptModal = false">{{ t('quotation.close') }}</button>
            </div>
          </div>
        </div>
      </Teleport>

      <!-- Edit Basic Info Modal -->
      <Teleport to="body">
        <div v-if="showEditModal" class="modal-overlay" @click.self="showEditModal = false">
          <div class="modal">
            <div class="modal-header">
              <h3>{{ t('quotation.edit') }}</h3>
              <button class="btn-ghost btn-icon" @click="showEditModal = false">&times;</button>
            </div>
            <div class="modal-body">
              <div class="form-group">
                <label class="form-label form-required">{{ t('quotation.name') }}</label>
                <input class="form-input" v-model="editForm.title" />
              </div>
              <div class="form-row">
                <div class="form-group">
                  <label class="form-label">{{ t('quotation.discount') }} (%)</label>
                  <input class="form-input" type="number" min="0" max="100" step="0.1" v-model.number="editForm.discountRate" />
                </div>
                <div class="form-group">
                  <label class="form-label">{{ t('quotation.validUntil') }}</label>
                  <input class="form-input" type="date" v-model="editForm.validUntil" />
                </div>
              </div>
              <div class="form-row">
                <div class="form-group">
                  <label class="form-label">{{ t('quotation.pricingStrategy') }}</label>
                  <select class="form-input" v-model="editForm.pricingStrategy">
                    <option value="">—</option>
                    <option value="penetration">{{ t('quotation.pricing_penetration') }}</option>
                    <option value="skimming">{{ t('quotation.pricing_skimming') }}</option>
                    <option value="competitive">{{ t('quotation.pricing_competitive') }}</option>
                    <option value="value">{{ t('quotation.pricing_value') }}</option>
                    <option value="bundled">{{ t('quotation.pricing_bundled') }}</option>
                  </select>
                </div>
                <div class="form-group">
                  <label class="form-label">{{ t('quotation.status') }}</label>
                  <select class="form-input" v-model="editForm.status">
                    <option value="draft">{{ t('quotation.status_draft') }}</option>
                    <option value="pending_approval">{{ t('quotation.status_pending') }}</option>
                    <option value="approved">{{ t('quotation.status_approved') }}</option>
                    <option value="sent">{{ t('quotation.status_sent') }}</option>
                    <option value="feedback">{{ t('quotation.status_feedback') }}</option>
                    <option value="negotiating">{{ t('quotation.status_negotiating') }}</option>
                    <option value="confirmed">{{ t('quotation.status_confirmed') }}</option>
                    <option value="contract">{{ t('quotation.status_contract') }}</option>
                    <option value="expired">{{ t('quotation.status_expired') }}</option>
                  </select>
                </div>
              </div>
              <div class="form-group">
                <label class="form-label">{{ t('quotation.paymentTerms') }}</label>
                <input class="form-input" v-model="editForm.paymentTerms" :placeholder="t('quotation.paymentTermsPlaceholder')" />
              </div>
              <div class="form-row">
                <div class="form-group">
                  <label class="form-label">{{ t('quotation.floorAmount') }}</label>
                  <input class="form-input" type="number" min="0" step="0.01" v-model.number="editForm.floorAmount" />
                </div>
                <div class="form-group">
                  <label class="form-label">{{ t('quotation.targetAmount') }}</label>
                  <input class="form-input" type="number" min="0" step="0.01" v-model.number="editForm.targetAmount" />
                </div>
              </div>
              <div class="form-group">
                <label class="form-label">{{ t('quotation.strategyAndConcessions') }}</label>
                <textarea class="form-input" rows="2" v-model="editForm.negoStrategy" :placeholder="t('quotation.strategyPlaceholder')"></textarea>
              </div>
              <div class="form-group">
                <label class="form-label">{{ t('quotation.scopeIncluded') }}</label>
                <textarea class="form-input" rows="2" v-model="editForm.scopeIncluded"></textarea>
              </div>
              <div class="form-group">
                <label class="form-label">{{ t('quotation.scopeExcluded') }}</label>
                <textarea class="form-input" rows="2" v-model="editForm.scopeExcluded"></textarea>
              </div>
              <div class="form-group">
                <label class="form-label">{{ t('quotation.assumptions') }}</label>
                <textarea class="form-input" rows="2" v-model="editForm.assumptions"></textarea>
              </div>
              <div class="form-group">
                <label class="form-label">{{ t('quotation.remark') }}</label>
                <textarea class="form-input" rows="2" v-model="editForm.notes"></textarea>
              </div>
            </div>
            <div class="modal-footer">
              <button class="btn btn-outline" @click="showEditModal = false">{{ t('common.cancel') }}</button>
              <button class="btn btn-primary" @click="handleSaveEdit" :disabled="!editForm.title || submitting">
                {{ submitting ? '...' : t('common.save') }}
              </button>
            </div>
          </div>
        </div>
      </Teleport>

      <!-- Item Modal -->
      <Teleport to="body">
        <div v-if="showItemModal" class="modal-overlay" @click.self="showItemModal = false">
          <div class="modal">
            <div class="modal-header">
              <h3>{{ editingItemId ? t('common.edit') : t('quotation.itemAdd') }}</h3>
              <button class="btn-ghost btn-icon" @click="showItemModal = false">&times;</button>
            </div>
            <div class="modal-body">
              <!-- Product picker -->
              <div class="product-picker-bar" v-if="!editingItemId">
                <button class="btn btn-sm btn-outline" @click="toggleProductPicker">
                  📦 {{ t('quotation.selectFromCatalog') }}
                </button>
                <span v-if="itemForm.productId" class="selected-product-hint">
                  {{ t('quotation.selectedProduct', { code: itemForm.productCode }) }}
                </span>
              </div>
              <div v-if="showProductPicker" class="product-picker-list">
                <div class="product-picker-search">
                  <input class="form-input" v-model="productSearch" :placeholder="t('quotation.searchProducts')" @input="fetchProductList" />
                </div>
                <div v-if="productList.length === 0" class="product-picker-empty">{{ t('quotation.noMatchingProducts') }}</div>
                <div
                  v-for="p in productList"
                  :key="p.id"
                  class="product-picker-item"
                  :class="{ selected: itemForm.productId === p.id }"
                  @click="selectProduct(p)"
                >
                  <div class="picker-item-left">
                    <span class="picker-item-code">{{ p.productCode }}</span>
                    <span class="picker-item-name">{{ p.name }}</span>
                  </div>
                  <span class="picker-item-price">¥{{ (p.unitPrice || 0).toLocaleString() }}/{{ p.unit }}</span>
                </div>
              </div>
              <div class="form-group">
                <label class="form-label form-required">{{ t('quotation.itemName') }}</label>
                <input class="form-input" v-model="itemForm.name" />
              </div>
              <div class="form-group">
                <label class="form-label">{{ t('quotation.itemSpec') }}</label>
                <input class="form-input" v-model="itemForm.spec" />
              </div>
              <div class="form-row">
                <div class="form-group">
                  <label class="form-label">{{ t('quotation.itemCategory') }}</label>
                  <select class="form-input" v-model="itemForm.category">
                    <option value="software">{{ t('quotation.category_software') }}</option>
                    <option value="hardware">{{ t('quotation.category_hardware') }}</option>
                    <option value="service">{{ t('quotation.category_service') }}</option>
                    <option value="custom_dev">{{ t('quotation.category_custom_dev') }}</option>
                    <option value="training">{{ t('quotation.category_training') }}</option>
                    <option value="maintenance">{{ t('quotation.category_maintenance') }}</option>
                    <option value="other">{{ t('quotation.category_other') }}</option>
                  </select>
                </div>
                <div class="form-group">
                  <label class="form-label">{{ t('quotation.itemUnit') }}</label>
                  <input class="form-input" v-model="itemForm.unit" :placeholder="t('quotation.unitPlaceholder')" />
                </div>
              </div>
              <div class="form-row">
                <div class="form-group">
                  <label class="form-label">{{ t('quotation.itemQty') }}</label>
                  <input class="form-input" type="number" min="0" step="0.01" v-model.number="itemForm.qty" />
                </div>
                <div class="form-group">
                  <label class="form-label">{{ t('quotation.itemPrice') }}</label>
                  <input class="form-input" type="number" min="0" step="0.01" v-model.number="itemForm.unitPrice" />
                </div>
              </div>
              <div class="item-preview" v-if="itemForm.name">
                <span>{{ t('quotation.itemTotal') }}:</span>
                <span style="font-weight:700;color:var(--primary)">&yen;{{ formatNumber(calcItemTotal(itemForm)) }}</span>
              </div>
            </div>
            <div class="modal-footer">
              <button class="btn btn-outline" @click="showItemModal = false">{{ t('common.cancel') }}</button>
              <button class="btn btn-primary" @click="handleSaveItem" :disabled="!itemForm.name || submitting">
                {{ submitting ? '...' : t('common.save') }}
              </button>
            </div>
          </div>
        </div>
      </Teleport>

      <!-- Negotiation Modal -->
      <Teleport to="body">
        <div v-if="showNegoModal" class="modal-overlay" @click.self="showNegoModal = false">
          <div class="modal">
            <div class="modal-header">
              <h3>{{ editingNegoId ? t('common.edit') : t('negotiation.add') }}</h3>
              <button class="btn-ghost btn-icon" @click="showNegoModal = false">&times;</button>
            </div>
            <div class="modal-body">
              <div class="form-row">
                <div class="form-group">
                  <label class="form-label">{{ t('negotiation.round') }}</label>
                  <input class="form-input" type="number" min="1" v-model.number="negoForm.round" />
                </div>
                <div class="form-group">
                  <label class="form-label">{{ t('negotiation.status') }}</label>
                  <select class="form-input" v-model="negoForm.status">
                    <option value="ongoing">{{ t('negotiation.status_ongoing') }}</option>
                    <option value="closed">{{ t('negotiation.status_closed') }}</option>
                  </select>
                </div>
              </div>
              <div class="form-group">
                <label class="form-label">{{ t('negotiation.topic') }}</label>
                <input class="form-input" v-model="negoForm.topic" />
              </div>
              <div class="form-group">
                <label class="form-label">{{ t('quotation.negotiationContent') }}</label>
                <textarea class="form-input" rows="2" v-model="negoForm.content"></textarea>
              </div>
              <div class="form-row">
                <div class="form-group">
                  <label class="form-label">{{ t('quotation.consensus') }}</label>
                  <textarea class="form-input" rows="2" v-model="negoForm.consensus"></textarea>
                </div>
                <div class="form-group">
                  <label class="form-label">{{ t('quotation.disagreement') }}</label>
                  <textarea class="form-input" rows="2" v-model="negoForm.disagreement"></textarea>
                </div>
              </div>
              <div class="form-row">
                <div class="form-group">
                  <label class="form-label">{{ t('quotation.concessionAmount') }}</label>
                  <input class="form-input" type="number" min="0" step="0.01" v-model.number="negoForm.concession" />
                </div>
                <div class="form-group">
                  <label class="form-label">{{ t('quotation.concessionType') }}</label>
                  <select class="form-input" v-model="negoForm.concessionType">
                    <option value="">—</option>
                    <option value="price">{{ t('quotation.concession_price') }}</option>
                    <option value="terms">{{ t('quotation.concession_terms') }}</option>
                    <option value="service">{{ t('quotation.concession_service') }}</option>
                  </select>
                </div>
              </div>
              <div class="form-group">
                <label class="form-label">{{ t('negotiation.exchange') }}</label>
                <input class="form-input" v-model="negoForm.exchangeTerms" />
              </div>
              <div class="form-row">
                <div class="form-group">
                  <label class="form-label">{{ t('quotation.participants') }}</label>
                  <input class="form-input" v-model="negoForm.participants" />
                </div>
                <div class="form-group">
                  <label class="form-label">{{ t('quotation.nextRoundTime') }}</label>
                  <input class="form-input" type="date" v-model="negoForm.nextRoundTime" />
                </div>
              </div>
            </div>
            <div class="modal-footer">
              <button class="btn btn-outline" @click="showNegoModal = false">{{ t('common.cancel') }}</button>
              <button class="btn btn-primary" @click="handleSaveNego" :disabled="submitting">
                {{ submitting ? '...' : t('common.save') }}
              </button>
            </div>
          </div>
        </div>
      </Teleport>
    </template>
  </div>
</template>

<script setup>
import { ref, computed, reactive, onMounted } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useDataStore } from '@/stores/data'
import { useAppStore, api } from '@/stores/app'
import { useToast } from '@/composables/useToast'
import StatusBadge from '@/components/common/StatusBadge.vue'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import PageHeader from '@/components/common/PageHeader.vue'

const { t, locale } = useI18n()
const router = useRouter()
const route = useRoute()
const dataStore = useDataStore()
const toast = useToast()

// ── State ──
const loading = ref(true)
const notFound = ref(false)
const submitting = ref(false)
const activeTab = ref('items')

const items = ref([])
const versions = ref([])
const costData = ref(null)
const negotiations = ref([])

// ── 阶段6补强：阅读跟踪 / ROI / PPT ──
const readEvents = ref([])
const readSummary = ref({})
const roiForm = reactive({ annualSaving: 0, efficiencyGainPct: 0, annualRevenueBase: 0, otherBenefit: 0, years: 3 })
const roiOutputs = ref(null)
const showPptModal = ref(false)
const pptSlides = ref([])

// ── Tabs ──
const tabs = [
  { key: 'items', label: 'quotation.items' },
  { key: 'versions', label: 'quotation.versions' },
  { key: 'cost', label: 'costEstimation.title' },
  { key: 'negotiations', label: 'negotiation.title' },
  { key: 'tracking', label: 'quotation.readTracking' },
  { key: 'roi', label: 'quotation.roiCalculation' },
]

// ── Cost Fields（与后端 cost_estimations 七项成本对齐，#177）──
const costFields = [
  { key: 'laborCost', label: 'quotation.cost_labor' },
  { key: 'hardwareCost', label: 'quotation.cost_hardware' },
  { key: 'softwareCost', label: 'quotation.cost_software' },
  { key: 'outsourcing', label: 'quotation.cost_outsourcing' },
  { key: 'travelCost', label: 'quotation.cost_travel' },
  { key: 'managementCost', label: 'quotation.cost_management' },
  { key: 'riskReserve', label: 'quotation.cost_riskReserve' },
]

// ── Computed ──
const quotation = computed(() =>
  dataStore.quotations.find(q => q.id === route.params.id)
)

const headerSubtitle = computed(() => {
  const q = quotation.value
  if (!q) return ''
  const parts = [q.quotNumber || q.id, `v${q.version || 1}`]
  if (q.opportunityId) parts.push(getOpportunityName(q.opportunityId))
  return parts.join(' \u00b7 ')
})

const statusLabels = computed(() => ({
  draft: t('quotation.status_draft'),
  pending_approval: t('quotation.status_pending'),
  approved: t('quotation.status_approved'),
  sent: t('quotation.status_sent'),
  feedback: t('quotation.status_feedback'),
  negotiating: t('quotation.status_negotiating'),
  confirmed: t('quotation.status_confirmed'),
  contract: t('quotation.status_contract'),
  expired: t('quotation.status_expired'),
}))

const statusType = computed(() => {
  const map = {
    draft: 'neutral',
    pending_approval: 'warning',
    approved: 'success',
    sent: 'info',
    feedback: 'info',
    negotiating: 'warning',
    confirmed: 'success',
    contract: 'success',
    expired: 'danger',
  }
  return map[quotation.value?.status] || 'neutral'
})

const totalAmount = computed(() =>
  items.value.reduce((sum, item) => sum + (item.subtotal != null ? Number(item.subtotal) : calcItemTotal(item)), 0)
)

const finalAmount = computed(() => {
  const q = quotation.value
  if (!q) return 0
  if (q.finalAmount != null) return Number(q.finalAmount) || 0
  return totalAmount.value * ((Number(q.discountRate) || 100) / 100)
})

const totalConcession = computed(() =>
  negotiations.value.reduce((sum, n) => sum + (Number(n.concession) || 0), 0)
)

// ── Cost Estimation ──
const costForm = reactive({
  laborCost: 0,
  hardwareCost: 0,
  softwareCost: 0,
  outsourcing: 0,
  travelCost: 0,
  managementCost: 0,
  riskReserve: 0,
})

const totalCost = computed(() =>
  costFields.reduce((sum, f) => sum + (Number(costForm[f.key]) || 0), 0)
)

const grossProfit = computed(() => finalAmount.value - totalCost.value)

const grossMargin = computed(() => {
  if (finalAmount.value <= 0) return 0
  return (grossProfit.value / finalAmount.value) * 100
})

const marginClass = computed(() => {
  const m = grossMargin.value
  if (m > 30) return 'margin-green'
  if (m >= 15) return 'margin-yellow'
  return 'margin-red'
})

const hasCostData = computed(() => !!costData.value)

// ── Helpers ──
function formatNumber(val) {
  const n = Number(val) || 0
  return n.toLocaleString(locale.value, { minimumFractionDigits: 2, maximumFractionDigits: 2 })
}

function calcItemTotal(item) {
  const qty = Number(item.quantity ?? item.qty) || 0
  const price = Number(item.unitPrice) || 0
  return qty * price
}

function getOpportunityName(oppId) {
  const opp = dataStore.opportunities.find(o => o.id === oppId)
  return opp ? opp.name : oppId || '-'
}

function todayStr() {
  return new Date().toISOString().slice(0, 10)
}

function formatTime(v) {
  if (!v) return '-'
  return String(v).replace('T', ' ').slice(0, 16)
}
function readEventLabel(value) {
  return ['sent', 'opened', 'viewed'].includes(value) ? t(`quotation.readEvent_${value}`) : value
}
function readChannelLabel(value) {
  return ['email', 'link', 'wechat', 'print'].includes(value) ? t(`quotation.readChannel_${value}`) : value || '-'
}
function concessionTypeLabel(value) {
  return ['price', 'terms', 'service'].includes(value) ? t(`quotation.concession_${value}`) : value
}

// ── 阶段6补强方法 ──
async function openPdfHtml() {
  try {
    const res = await api.get(`/quotations/${route.params.id}/pdf-html`, { responseType: 'blob' })
    const url = URL.createObjectURL(new Blob([res.data], { type: 'text/html' }))
    window.open(url, '_blank')
    await loadReadEvents()
  } catch (e) {
    toast.error(t('message.networkError'))
  }
}

function trackLink() {
  return `${window.location.origin}/quotations/${route.params.id}?track=1`
}

async function copyTrackLink() {
  try {
    await navigator.clipboard.writeText(trackLink())
    toast.success(t('quotation.trackLinkCopied'))
  } catch (e) {
    toast.error(t('quotation.copyLinkFailed', { link: trackLink() }))
  }
}

async function loadReadEvents() {
  try {
    const data = await dataStore.fetchQuotationReadEvents(route.params.id)
    readEvents.value = data?.items || []
    readSummary.value = { openCount: data?.openCount || 0, lastReadAt: data?.lastReadAt || '' }
  } catch (e) { /* keep empty */ }
}

async function loadROICalc() {
  try {
    const calc = await dataStore.fetchQuotationROICalc(route.params.id)
    if (calc) {
      try { Object.assign(roiForm, JSON.parse(calc.inputs || '{}')) } catch (e) { /* ignore */ }
      try { roiOutputs.value = JSON.parse(calc.outputs || 'null') } catch (e) { roiOutputs.value = null }
    }
  } catch (e) { /* no calc yet */ }
}

async function handleSaveROI() {
  submitting.value = true
  try {
    const calc = await dataStore.saveQuotationROICalc(route.params.id, { ...roiForm })
    try { roiOutputs.value = JSON.parse(calc?.outputs || 'null') } catch (e) { roiOutputs.value = null }
    toast.success(t('quotation.roiSaved'))
  } catch (e) {
    toast.error(e.response?.data?.message || t('message.networkError'))
  } finally {
    submitting.value = false
  }
}

async function handleGeneratePPT() {
  try {
    const data = await dataStore.generateQuotationPPT(route.params.id)
    pptSlides.value = data?.slides || []
    showPptModal.value = true
  } catch (e) {
    toast.error(e.response?.data?.message || t('message.networkError'))
  }
}

async function copyPptText() {
  const text = pptSlides.value.map((sl, i) => `${t('quotation.slideHeading', { number: i + 1, title: sl.title })}\n${sl.bullets.map(b => '  - ' + b).join('\n')}`).join('\n\n')
  try {
    await navigator.clipboard.writeText(text)
    toast.success(t('quotation.pptCopied'))
  } catch (e) {
    toast.error(t('quotation.copyFailed'))
  }
}

// ── Data Loading ──
async function loadDetailData() {
  const qtnId = route.params.id
  const q = quotation.value
  const oppId = q?.opportunityId || ''
  const results = await Promise.allSettled([
    dataStore.fetchQuotationItems(qtnId),
    dataStore.fetchQuotationVersions(qtnId),
    oppId ? dataStore.fetchCostEstimations(oppId) : Promise.resolve([]),
    oppId ? dataStore.fetchNegotiations(oppId) : Promise.resolve([]),
  ])

  items.value = results[0].status === 'fulfilled' ? (results[0].value || []) : []
  versions.value = results[1].status === 'fulfilled' ? (results[1].value || []) : []
  // 成本：优先取与本报价单关联的测算，其次取该商机最新一条
  const costs = results[2].status === 'fulfilled' ? (results[2].value || []) : []
  costData.value = costs.find(c => c.quotationId === qtnId) || costs[0] || null
  // 谈判：优先本报价单的记录，无则显示商机全部谈判记录
  const negos = results[3].status === 'fulfilled' ? (results[3].value || []) : []
  const ownNegos = negos.filter(n => n.quotationId === qtnId)
  negotiations.value = ownNegos.length ? ownNegos : negos

  // Populate cost form
  if (costData.value) {
    costFields.forEach(f => {
      costForm[f.key] = Number(costData.value[f.key]) || 0
    })
  }

  // 阶段6：阅读轨迹与 ROI
  loadReadEvents()
  loadROICalc()
}

async function refreshItems() {
  try {
    items.value = (await dataStore.fetchQuotationItems(route.params.id)) || []
  } catch (e) { /* keep existing */ }
}

async function refreshVersions() {
  try {
    versions.value = (await dataStore.fetchQuotationVersions(route.params.id)) || []
  } catch (e) { /* keep existing */ }
}

async function refreshNegotiations() {
  try {
    negotiations.value = (await dataStore.fetchNegotiations(route.params.id)) || []
  } catch (e) { /* keep existing */ }
}

// ── Lifecycle ──
onMounted(async () => {
  // #192 客户经跟踪链接（?track=1）打开时匿名上报阅读事件
  if (route.query.track) {
    try {
      await api.post(`/quotations/${route.params.id}/read-track`, {
        eventType: 'opened',
        channel: 'link',
        detail: '客户经跟踪链接打开报价单',
      })
    } catch (e) { /* 匿名上报失败不影响页面 */ }
  }
  loading.value = true
  try {
    if (!dataStore.loaded) {
      try { await dataStore.ensure(['opportunities']) } catch (e) { /* partial load ok */ }
    }
    // Quotations are not part of fetchAll
    if (!dataStore.quotations.length) {
      try { await dataStore.fetchQuotations() } catch (e) { /* keep existing */ }
    }

    if (!quotation.value) {
      notFound.value = true
      return
    }

    await loadDetailData()
  } catch (e) {
    toast.error(t('message.networkError'))
  } finally {
    loading.value = false
  }
})

// ── Status Actions ──
async function handleSubmitApproval() {
  try {
    await dataStore.updateQuotationStatus(route.params.id, 'pending_approval')
    toast.success(t('quotation.approvalSubmitted'))
  } catch (e) {
    toast.error(e.response?.data?.message || t('message.networkError'))
  }
}

async function handleSendToCustomer() {
  try {
    await dataStore.updateQuotationStatus(route.params.id, 'sent')
    toast.success(t('message.updateSuccess'))
  } catch (e) {
    toast.error(e.response?.data?.message || t('message.networkError'))
  }
}

// ── Edit Basic Info ──
const showEditModal = ref(false)
const editForm = reactive({
  title: '',
  discountRate: 100,
  validUntil: '',
  status: 'draft',
  pricingStrategy: '',
  paymentTerms: '',
  floorAmount: null,
  targetAmount: null,
  negoStrategy: '',
  scopeIncluded: '',
  scopeExcluded: '',
  assumptions: '',
  notes: '',
})

function openEditModal() {
  const q = quotation.value
  editForm.title = q.title || ''
  editForm.discountRate = Number(q.discountRate) || 100
  editForm.validUntil = q.validUntil || ''
  editForm.status = q.status || 'draft'
  editForm.pricingStrategy = q.pricingStrategy || ''
  editForm.paymentTerms = q.paymentTerms || ''
  editForm.floorAmount = q.floorAmount ?? null
  editForm.targetAmount = q.targetAmount ?? null
  editForm.negoStrategy = q.negoStrategy || ''
  editForm.scopeIncluded = q.scopeIncluded || ''
  editForm.scopeExcluded = q.scopeExcluded || ''
  editForm.assumptions = q.assumptions || ''
  editForm.notes = q.notes || ''
  showEditModal.value = true
}

async function handleSaveEdit() {
  if (!editForm.title) return
  submitting.value = true
  try {
    await dataStore.updateQuotation(route.params.id, {
      title: editForm.title,
      discountRate: Number(editForm.discountRate) || 100,
      validUntil: editForm.validUntil,
      pricingStrategy: editForm.pricingStrategy,
      paymentTerms: editForm.paymentTerms,
      floorAmount: editForm.floorAmount === '' ? null : Number(editForm.floorAmount),
      targetAmount: editForm.targetAmount === '' ? null : Number(editForm.targetAmount),
      negoStrategy: editForm.negoStrategy,
      scopeIncluded: editForm.scopeIncluded,
      scopeExcluded: editForm.scopeExcluded,
      assumptions: editForm.assumptions,
      notes: editForm.notes,
    })
    toast.success(t('message.updateSuccess'))
    showEditModal.value = false
  } catch (e) {
    toast.error(e.response?.data?.message || t('message.networkError'))
  } finally {
    submitting.value = false
  }
}

// ── Line Items ──
const showItemModal = ref(false)
const editingItemId = ref(null)
const itemForm = reactive({
  name: '',
  spec: '',
  qty: 1,
  unit: '',
  unitPrice: 0,
  category: 'software',
  productId: '',
  productCode: '',
})

// Product Picker
const showProductPicker = ref(false)
const productSearch = ref('')
const productList = ref([])
let productFetchTimer = null

function toggleProductPicker() {
  showProductPicker.value = !showProductPicker.value
  if (showProductPicker.value) fetchProductList()
}

async function fetchProductList() {
  clearTimeout(productFetchTimer)
  productFetchTimer = setTimeout(async () => {
    try {
      const res = await api.get('/products', { params: { search: productSearch.value, status: 'active' } })
      productList.value = res.data?.data ?? res.data ?? []
    } catch (e) { /* ignore */ }
  }, 200)
}

function selectProduct(p) {
  itemForm.name = p.name
  itemForm.spec = (p.specifications || []).map(s => `${s.name}: ${s.value}${s.unit || ''}`).join('; ')
  itemForm.unit = p.unit
  itemForm.unitPrice = p.unitPrice || 0
  itemForm.productId = p.id
  itemForm.productCode = p.productCode
  showProductPicker.value = false
}

function openItemModal(item = null) {
  if (item) {
    editingItemId.value = item.id
    itemForm.name = item.itemName || ''
    itemForm.spec = item.specification || ''
    itemForm.qty = Number(item.quantity) || 1
    itemForm.unit = item.unit || ''
    itemForm.unitPrice = Number(item.unitPrice) || 0
    itemForm.category = item.itemCategory || 'software'
    itemForm.productId = ''
    itemForm.productCode = ''
  } else {
    editingItemId.value = null
    itemForm.name = ''
    itemForm.spec = ''
    itemForm.qty = 1
    itemForm.unit = ''
    itemForm.unitPrice = 0
    itemForm.category = 'software'
    itemForm.productId = ''
    itemForm.productCode = ''
  }
  showItemModal.value = true
}

async function handleSaveItem() {
  if (!itemForm.name) return
  submitting.value = true
  try {
    const qty = Number(itemForm.qty) || 0
    const price = Number(itemForm.unitPrice) || 0
    const payload = {
      itemCategory: itemForm.category,
      itemName: itemForm.name,
      specification: itemForm.spec,
      quantity: qty,
      unit: itemForm.unit,
      unitPrice: price,
      subtotal: qty * price,
      isCustom: itemForm.category === 'custom_dev',
      note: itemForm.productId ? `产品: ${itemForm.productCode || itemForm.productId}` : '',
    }
    if (editingItemId.value) {
      await dataStore.updateQuotationItem(route.params.id, editingItemId.value, payload)
    } else {
      await dataStore.createQuotationItem(route.params.id, payload)
    }
    toast.success(t('message.updateSuccess'))
    showItemModal.value = false
    await refreshItems()
  } catch (e) {
    toast.error(e.response?.data?.message || t('message.networkError'))
  } finally {
    submitting.value = false
  }
}

async function handleDeleteItem(item) {
  if (!confirm(t('message.deleteConfirm'))) return
  try {
    await dataStore.deleteQuotationItem(route.params.id, item.id)
    toast.success(t('message.deleteSuccess'))
    await refreshItems()
  } catch (e) {
    toast.error(e.response?.data?.message || t('message.networkError'))
  }
}

// ── Cost Estimation ──
async function handleSaveCost() {
  const oppId = quotation.value?.opportunityId
  if (!oppId) {
    toast.error(t('quotation.costOpportunityRequired'))
    return
  }
  submitting.value = true
  try {
    const payload = { quotationId: route.params.id }
    for (const f of costFields) {
      payload[f.key] = Number(costForm[f.key]) || 0
    }
    if (hasCostData.value) {
      await dataStore.updateCostEstimation(oppId, costData.value.id, payload)
      costData.value = { ...costData.value, ...payload }
    } else {
      const result = await dataStore.createCostEstimation(oppId, payload)
      costData.value = result
    }
    toast.success(t('message.updateSuccess'))
  } catch (e) {
    toast.error(e.response?.data?.message || t('message.networkError'))
  } finally {
    submitting.value = false
  }
}

// ── Negotiations ──
const showNegoModal = ref(false)
const editingNegoId = ref(null)
const negoForm = reactive({
  round: 1,
  topic: '',
  content: '',
  consensus: '',
  disagreement: '',
  concession: 0,
  concessionType: '',
  exchangeTerms: '',
  participants: '',
  nextRoundTime: '',
  status: 'ongoing',
})

function openNegoModal(nego = null) {
  if (nego) {
    editingNegoId.value = nego.id
    negoForm.round = Number(nego.round) || 1
    negoForm.topic = nego.topic || ''
    negoForm.content = nego.content || ''
    negoForm.consensus = nego.consensus || ''
    negoForm.disagreement = nego.disagreement || ''
    negoForm.concession = Number(nego.concession) || 0
    negoForm.concessionType = nego.concessionType || ''
    negoForm.exchangeTerms = nego.exchangeTerms || ''
    negoForm.participants = nego.participants || ''
    negoForm.nextRoundTime = nego.nextRoundTime || ''
    negoForm.status = nego.status || 'ongoing'
  } else {
    editingNegoId.value = null
    const maxRound = negotiations.value.reduce((max, n) => Math.max(max, Number(n.round) || 0), 0)
    negoForm.round = maxRound + 1
    negoForm.topic = ''
    negoForm.content = ''
    negoForm.consensus = ''
    negoForm.disagreement = ''
    negoForm.concession = 0
    negoForm.concessionType = ''
    negoForm.exchangeTerms = ''
    negoForm.participants = ''
    negoForm.nextRoundTime = ''
    negoForm.status = 'ongoing'
  }
  showNegoModal.value = true
}

async function handleSaveNego() {
  const oppId = quotation.value?.opportunityId
  if (!oppId) {
    toast.error(t('quotation.negotiationOpportunityRequired'))
    return
  }
  submitting.value = true
  try {
    const payload = {
      quotationId: route.params.id,
      round: Number(negoForm.round),
      topic: negoForm.topic,
      content: negoForm.content,
      consensus: negoForm.consensus,
      disagreement: negoForm.disagreement,
      concession: Number(negoForm.concession) || 0,
      concessionType: negoForm.concessionType,
      exchangeTerms: negoForm.exchangeTerms,
      participants: negoForm.participants,
      nextRoundTime: negoForm.nextRoundTime,
      status: negoForm.status,
    }
    if (editingNegoId.value) {
      await dataStore.updateNegotiation(oppId, editingNegoId.value, payload)
    } else {
      await dataStore.createNegotiation(oppId, payload)
    }
    toast.success(t('message.updateSuccess'))
    showNegoModal.value = false
    await refreshNegotiations()
  } catch (e) {
    toast.error(e.response?.data?.message || t('message.networkError'))
  } finally {
    submitting.value = false
  }
}
</script>

<style scoped>
.back-link {
  display: inline-block;
  font-size: 13px;
  color: var(--primary);
  text-decoration: none;
  margin-bottom: var(--sp-3);
}

.approval-hint {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 6px 14px;
  border-radius: 8px;
  font-size: 13px;
  color: var(--warning, #ed6c02);
  background: color-mix(in srgb, var(--warning, #ed6c02) 12%, transparent);
}

.nego-summary {
  margin-top: 12px;
  padding: 10px 14px;
  border-radius: 8px;
  background: var(--surface, #f6f7f9);
  font-size: 13px;
  color: var(--text-secondary);
}

/* Tab Navigation */
.tab-nav {
  display: flex;
  gap: 0;
  border-bottom: 1px solid var(--border);
  margin-bottom: var(--sp-4);
}
.tab-btn {
  padding: 10px 20px;
  font-size: 14px;
  font-weight: 500;
  color: var(--text-tertiary);
  background: none;
  border: none;
  border-bottom: 2px solid transparent;
  cursor: pointer;
  transition: color 0.2s, border-color 0.2s;
}
.tab-btn:hover {
  color: var(--text-primary);
}
.tab-btn.active {
  color: var(--primary);
  border-bottom-color: var(--primary);
}
.tab-content {
  min-height: 300px;
}

/* Cards */
.card {
  background: var(--bg-card, #fff);
  border-radius: 10px;
  border: 1px solid var(--border);
  overflow: hidden;
}
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 16px 20px;
  border-bottom: 1px solid var(--border);
}
.card-header h3 {
  font-size: 15px;
  font-weight: 600;
  margin: 0;
}
.card-body {
  padding: 20px;
}

/* Info Grid */
.info-grid {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 8px 24px;
}
.info-item {
  display: flex;
  flex-direction: column;
  gap: 2px;
  padding: 6px 0;
  border-bottom: 1px solid var(--border);
}
.info-label {
  font-size: 12px;
  color: var(--text-tertiary);
}
.info-value {
  font-size: 14px;
  color: var(--text-primary);
  word-break: break-all;
}

/* Data Table */
.data-table {
  width: 100%;
  border-collapse: collapse;
}
.data-table th,
.data-table td {
  padding: 10px 12px;
  text-align: left;
  font-size: 13px;
  border-bottom: 1px solid var(--border);
}
.data-table th {
  font-weight: 600;
  color: var(--text-tertiary);
  background: var(--bg-secondary, #f9fafb);
}
.data-table tfoot td {
  border-bottom: none;
  padding: 8px 12px;
}
.col-num {
  text-align: right;
}
.col-actions {
  text-align: right;
  white-space: nowrap;
}
.col-actions button {
  margin-left: 4px;
}

/* Version Timeline */
.version-timeline {
  position: relative;
  padding-left: 28px;
}
.version-timeline::before {
  content: '';
  position: absolute;
  left: 7px;
  top: 0;
  bottom: 0;
  width: 2px;
  background: var(--border);
}
.version-item {
  position: relative;
  margin-bottom: 20px;
}
.version-marker {
  position: absolute;
  left: -28px;
  top: 4px;
  width: 16px;
  height: 16px;
  border-radius: 50%;
  background: var(--primary);
  border: 2px solid var(--bg-card, #fff);
  z-index: 1;
}
.version-body {
  padding-left: 8px;
}
.version-header {
  display: flex;
  align-items: center;
  gap: 12px;
  margin-bottom: 4px;
}
.version-num {
  font-weight: 600;
  color: var(--primary);
}
.version-date {
  font-size: 12px;
  color: var(--text-tertiary);
}
.version-operator {
  font-size: 12px;
  color: var(--text-secondary);
}
.version-amount {
  font-size: 15px;
  font-weight: 600;
  color: var(--text-primary);
}
.version-snapshot {
  font-size: 13px;
  color: var(--text-secondary);
  margin-top: 4px;
}

/* Cost Estimation */
.cost-form {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(220px, 1fr));
  gap: 16px;
  margin-bottom: 24px;
}
.cost-field .form-label {
  font-size: 13px;
}
.cost-summary {
  background: var(--bg-secondary, #f9fafb);
  border-radius: 8px;
  padding: 16px 20px;
  margin-bottom: 16px;
}
.cost-summary-row {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 6px 0;
  font-size: 14px;
}
.cost-value {
  font-weight: 600;
  font-size: 15px;
}
.margin-green {
  color: #10b981;
}
.margin-yellow {
  color: #f59e0b;
}
.margin-red {
  color: #ef4444;
}
.text-danger {
  color: #ef4444;
}
.cost-actions {
  display: flex;
  justify-content: flex-end;
}

/* Negotiation List */
.nego-list {
  display: flex;
  flex-direction: column;
  gap: 12px;
}
.nego-card {
  border: 1px solid var(--border);
  border-radius: 8px;
  overflow: hidden;
}
.nego-card-header {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 10px 16px;
  background: var(--bg-secondary, #f9fafb);
  border-bottom: 1px solid var(--border);
  flex-wrap: wrap;
}
.nego-round {
  font-weight: 600;
  color: var(--primary);
  font-size: 14px;
}
.nego-date {
  font-size: 12px;
  color: var(--text-tertiary);
}
.nego-actions {
  margin-left: auto;
  display: flex;
  gap: 4px;
}
.nego-card-body {
  padding: 12px 16px;
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 8px 24px;
}
.nego-field {
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.nego-field-label {
  font-size: 12px;
  color: var(--text-tertiary);
}
.nego-field-value {
  font-size: 14px;
  color: var(--text-primary);
  word-break: break-all;
}

/* Modals */
.modal-overlay {
  position: fixed;
  inset: 0;
  z-index: 1000;
  background: rgba(0, 0, 0, 0.45);
  backdrop-filter: blur(4px);
  display: grid;
  place-items: center;
}
.modal-card {
  background: var(--bg-card, #fff);
  border-radius: 12px;
  width: 560px;
  max-width: 92vw;
  max-height: 90vh;
  overflow-y: auto;
  box-shadow: 0 20px 60px rgba(0, 0, 0, 0.2);
}
.modal-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 20px 24px 0;
}
.modal-header h3 {
  font-size: 16px;
  font-weight: 600;
  margin: 0;
}
.modal-body {
  padding: 20px 24px;
}
.modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  padding: 0 24px 20px;
}
.form-row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
}
.form-group {
  margin-bottom: 12px;
}
.form-label {
  display: block;
  font-size: 13px;
  font-weight: 500;
  color: var(--text-secondary);
  margin-bottom: 4px;
}
.form-required::after {
  content: ' *';
  color: var(--danger, #ef4444);
}
.form-input {
  width: 100%;
  padding: 8px 12px;
  font-size: 14px;
  border: 1px solid var(--border);
  border-radius: 6px;
  background: var(--bg-card, #fff);
  color: var(--text-primary);
  box-sizing: border-box;
}
.form-input:focus {
  outline: none;
  border-color: var(--primary);
}
.item-preview {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 10px 12px;
  background: var(--bg-secondary, #f9fafb);
  border-radius: 6px;
  font-size: 14px;
}

/* Shared button styles (rely on global) */
.btn-sm {
  padding: 4px 10px;
  font-size: 12px;
}
.btn-icon {
  padding: 4px 8px;
  font-size: 16px;
  line-height: 1;
}

@media (max-width: 768px) {
  .info-grid {
    grid-template-columns: 1fr;
  }
  .nego-card-body {
    grid-template-columns: 1fr;
  }
  .cost-form {
    grid-template-columns: 1fr;
  }
  .form-row {
    grid-template-columns: 1fr;
  }
}

/* Product Picker */
.product-picker-bar {
  display: flex;
  align-items: center;
  gap: 10px;
  margin-bottom: 14px;
  padding: 10px 14px;
  background: #f0f7ff;
  border-radius: 8px;
  border: 1px dashed #90caf9;
}
.selected-product-hint {
  font-size: 12px;
  color: #1565c0;
  font-weight: 500;
}
.product-picker-list {
  margin-bottom: 14px;
  border: 1px solid var(--border-color, #ddd);
  border-radius: 8px;
  max-height: 200px;
  overflow-y: auto;
}
.product-picker-search {
  padding: 8px;
  border-bottom: 1px solid var(--border-color, #eee);
  position: sticky;
  top: 0;
  background: var(--bg-card, #fff);
}
.product-picker-search .form-input {
  width: 100%;
  font-size: 13px;
}
.product-picker-empty {
  padding: 16px;
  text-align: center;
  font-size: 13px;
  color: var(--text-tertiary, #999);
}
.product-picker-item {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 10px 12px;
  cursor: pointer;
  border-bottom: 1px solid var(--border-color, #f0f0f0);
  transition: background 0.15s;
}
.product-picker-item:hover { background: var(--bg-hover, #f5f8ff); }
.product-picker-item.selected { background: #e3f2fd; }
.picker-item-left {
  display: flex;
  flex-direction: column;
  gap: 2px;
}
.picker-item-code {
  font-size: 11px;
  font-family: var(--font-mono, monospace);
  color: var(--text-tertiary, #999);
}
.picker-item-name {
  font-size: 13px;
  font-weight: 500;
}
.picker-item-price {
  font-size: 13px;
  font-weight: 600;
  color: #e65100;
}
/* ── 阶段6：ROI 结果与 PPT 大纲 ── */
.roi-result {
  display: flex;
  flex-wrap: wrap;
  gap: 12px;
  margin-top: var(--sp-4);
}
.roi-item {
  flex: 1 1 160px;
  border: 1px solid var(--border);
  border-radius: 10px;
  padding: 12px 14px;
  display: flex;
  flex-direction: column;
  gap: 4px;
}
.roi-item span {
  font-size: 12px;
  color: var(--text-tertiary);
}
.roi-item b {
  font-size: 17px;
}
.ppt-slide {
  border: 1px solid var(--border);
  border-radius: 10px;
  padding: 12px 14px;
  margin-bottom: 10px;
}
.ppt-slide-no {
  font-size: 11px;
  color: var(--text-tertiary);
}
.ppt-slide-title {
  font-size: 15px;
  font-weight: 700;
  margin: 2px 0 6px;
}
.ppt-slide ul {
  margin: 0;
  padding-left: 20px;
  font-size: 13px;
  color: var(--text-secondary);
}
</style>
