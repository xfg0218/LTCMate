<template>
  <div class="page-view" v-if="opp">
    <!-- Header -->
    <div class="detail-header">
      <div class="detail-title-group">
        <div style="display:flex;align-items:center;gap:var(--sp-3)">
          <button class="btn-ghost btn-icon" @click="$router.push('/opportunities')">←</button>
          <h1 class="detail-title">{{ opp.name }}</h1>
          <span class="stage-badge" :style="{ background: stageColor, color: '#fff' }">
            {{ stageLabel }}
          </span>
          <span v-if="stallAlertLabel" class="stall-badge" :class="'stall-' + opp.stallAlertLevel">
            ⏳ {{ stallAlertLabel }} · {{ t('opportunity.detail.stayed') }} {{ opp.stageDays || 0 }} {{ t('opportunity.detail.days') }}
          </span>
          <span v-if="opp.isKeyOpp" class="tag tag-accent">{{ t('opportunity.isKey') }}</span>
          <span v-if="opp.isSelectOpp" class="tag tag-info">{{ t('opportunity.isSelect') }}</span>
          <span v-if="opp.closeApprovalStatus === 'pending'" class="tag tag-warning">{{ t('opportunity.detail.closeApprovalPending') }}</span>
          <span v-if="opp.transferApprovalStatus === 'pending'" class="tag tag-warning">{{ t('opportunity.detail.transferApprovalPending') }}</span>
        </div>
        <p class="detail-subtitle">
          {{ getCustomerName(opp.customerId) }} · {{ opp.owner }} · {{ opp.number || '' }}
        </p>
      </div>
      <div class="detail-actions">
        <button class="btn btn-outline" @click="openEditModal">{{ t('common.edit') }}</button>
        <button v-if="canAdvance" class="btn btn-primary" @click="doAdvanceStage">
          {{ t('opportunity.advanceStage') }} →
        </button>
        <button class="btn btn-ghost" style="color:var(--danger)" @click="handleDelete">✕</button>
      </div>
    </div>

    <!-- 阶段步进条:S1→S6 可视化进度,当前阶段高亮,已过阶段实心 -->
    <div class="od-stagebar" :aria-label="t('opportunity.detail.stageProgressLabel')">
      <template v-for="(s, i) in stepperStages" :key="s.key">
        <div class="od-stage" :class="{ done: s.done, current: s.key === opp.stage }" :style="s.key === opp.stage ? { borderColor: s.color, background: s.color + '14' } : {}">
          <span class="od-stage-dot" :style="{ background: s.done || s.key === opp.stage ? s.color : 'var(--border)' }">{{ s.stdCode || i + 1 }}</span>
          <span class="od-stage-name">{{ s.label }}</span>
          <span class="od-stage-prob">{{ s.probability }}%</span>
        </div>
        <div v-if="i < stepperStages.length - 1" class="od-stage-link" :class="{ done: stepperStages[i + 1]?.done || stepperStages[i + 1]?.key === opp.stage }"></div>
      </template>
    </div>

    <!-- Quick Stats Row -->
    <div class="stats-row">
      <div class="stat-item od-kpi od-kpi-primary"><span class="stat-label">{{ t('opportunity.weightedAmount') }}</span><span class="stat-value">¥{{ weightedAmount.toLocaleString() }}</span></div>
      <div class="stat-item od-kpi"><span class="stat-label">{{ t('opportunity.winRate') }} <button class="btn-ghost btn-sm" style="padding:0 4px;font-size:11px;" @click="loadWinFactors">{{ t('opportunity.detail.factorBtn') }}</button></span><span class="stat-value">{{ opp.winRateManual || opp.winRateSys || opp.probability || 0 }}%</span></div>
      <div class="stat-item od-kpi"><span class="stat-label">{{ t('opportunity.stageDays') }}</span><span class="stat-value">{{ opp.stageDays || '—' }}{{ t('opportunity.detail.days') }}</span></div>
      <div class="stat-item od-kpi"><span class="stat-label">{{ t('opportunity.lastActivityAt') }}</span><span class="stat-value">{{ opp.lastActivityAt || '—' }}</span></div>
      <div class="stat-item od-kpi"><span class="stat-label">{{ t('opportunity.grade') }}</span><span class="stat-value grade-badge" :class="'grade-' + (opp.oppGrade || 'c')">{{ opp.oppGrade || 'C' }}</span></div>
    </div>

    <!-- 赢率因子明细弹窗（阶段4赢率引擎） -->
    <Teleport to="body">
      <div v-if="showWinFactors" class="modal-overlay" @click.self="showWinFactors = false">
        <div class="modal" style="width:500px;">
          <div class="modal-header"><h3>{{ t('opportunity.detail.winFactorTitle') }}</h3><button class="btn-ghost btn-icon" @click="showWinFactors = false">✕</button></div>
          <div class="modal-body">
            <table class="table">
              <thead><tr><th>{{ t('opportunity.detail.factor') }}</th><th>{{ t('opportunity.detail.delta') }}</th><th>{{ t('opportunity.detail.note') }}</th></tr></thead>
              <tbody>
                <tr v-for="(f, i) in winFactors" :key="i">
                  <td>{{ f.name }}</td>
                  <td :style="{ color: f.delta >= 0 ? 'var(--success)' : 'var(--danger)' }">{{ f.delta >= 0 ? '+' : '' }}{{ f.delta }}</td>
                  <td style="font-size:12px;">{{ f.note }}</td>
                </tr>
              </tbody>
            </table>
            <p style="margin-top:8px;font-size:12px;color:var(--text-tertiary)">{{ t('opportunity.detail.systemWinRateNote') }}</p>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- Tab Navigation:18 个 Tab 按语义分组 -->
    <nav class="od-tabs">
      <div v-for="g in tabGroups" :key="g.title" class="od-tab-group">
        <span class="od-tab-title">{{ g.title }}</span>
        <div class="od-segment">
          <button v-for="tab in g.items" :key="tab.key" :class="{ active: activeTab === tab.key }" @click="switchTab(tab.key)">
            {{ tab.label }}
          </button>
        </div>
      </div>
    </nav>

    <!-- Tab: Overview -->
    <div v-show="activeTab === 'overview'" class="tab-panel">
      <div class="detail-grid">
        <div class="card">
          <div class="card-header"><h3>{{ t('opportunity.basicInfo') }}</h3></div>
          <div class="card-body">
            <div class="info-grid">
              <div class="info-item"><span class="info-label">{{ t('opportunity.number') }}</span><span class="info-value">{{ opp.oppNumber || opp.number || '—' }}</span></div>
              <div class="info-item"><span class="info-label">{{ t('opportunity.type') }}</span><span class="info-value">{{ opp.oppType || '—' }}</span></div>
              <div class="info-item"><span class="info-label">{{ t('opportunity.source') }}</span><span class="info-value">{{ opp.sourceChannel || '—' }}</span></div>
              <div class="info-item"><span class="info-label">{{ t('opportunity.customer') }}</span><span class="info-value">{{ getCustomerName(opp.customerId) }}</span></div>
              <div class="info-item"><span class="info-label">{{ t('opportunity.amount') }}</span><span class="info-value" style="font-size:18px;font-weight:700;color:var(--primary)">¥{{ opp.amount.toLocaleString() }}</span></div>
              <div class="info-item"><span class="info-label">{{ t('opportunity.weightedAmount') }}</span><span class="info-value">¥{{ weightedAmount.toLocaleString() }}</span></div>
              <div class="info-item"><span class="info-label">{{ t('opportunity.estimatedCloseDate') }}</span><span class="info-value">{{ opp.estimatedCloseDate || '—' }}</span></div>
              <div class="info-item"><span class="info-label">{{ t('opportunity.feasibility') }}</span><span class="info-value">{{ opp.feasibilityConclusion || '—' }}</span></div>
              <div class="info-item">
                <span class="info-label">{{ t('opportunity.detail.customerBudget') }}</span>
                <span class="info-value">
                  {{ opp.customerBudget != null ? '¥' + Number(opp.customerBudget).toLocaleString() : '—' }}
                  <span v-if="opp.budgetSource" class="text-dim" style="font-size:11px;margin-left:4px;">{{ ({direct:t('opportunity.detail.budgetDirect'),bid_file:t('opportunity.detail.budgetBidFile'),history:t('opportunity.detail.budgetHistory'),industry:t('opportunity.detail.budgetIndustry'),indirect:t('opportunity.detail.budgetIndirect')})[opp.budgetSource] || opp.budgetSource }}</span>
                  <span v-if="opp.priceSensitivity" class="text-dim" style="font-size:11px;margin-left:4px;">{{ t('opportunity.detail.priceSensitivity') }}:{{ ({high:t('opportunity.detail.sensitivityHigh'),mid:t('opportunity.detail.sensitivityMid'),low:t('opportunity.detail.sensitivityLow')})[opp.priceSensitivity] }}</span>
                </span>
              </div>
              <div class="info-item span-2"><span class="info-label">{{ t('opportunity.needOverview') }}</span><span class="info-value">{{ opp.needOverview || '—' }}</span></div>
              <div class="info-item span-2"><span class="info-label">{{ t('opportunity.productLines') }}</span><span class="info-value">{{ (opp.productLines || []).join('、') || '—' }}</span></div>
            </div>
          </div>
        </div>

        <div class="card">
          <div class="card-header"><h3>{{ t('opportunity.stageFlow') }}</h3></div>
          <div class="card-body">
            <div class="stage-pipeline">
              <div v-for="(s, idx) in activeStages" :key="s.key" class="stage-step" :class="{ active: stageIdx >= idx, current: stageIdx === idx }" :style="{ '--stage-color': s.color }">
                <div class="stage-dot">{{ idx + 1 }}</div>
                <div class="stage-label">{{ getStageLabel(s.key) }}</div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <!-- Related Contracts -->
      <div class="card" style="margin-top:var(--sp-4)">
        <div class="card-header"><h3>{{ t('opportunity.detail.relatedContracts') }}</h3></div>
        <div class="card-body">
          <div v-if="relatedContracts.length" style="display:flex;flex-direction:column;gap:8px">
            <div v-for="c in relatedContracts" :key="c.id" class="link-card" @click="$router.push(`/contracts/${c.id}`)">
              <div style="font-weight:500">{{ c.name }}</div>
              <div style="font-size:12px;color:var(--text-tertiary)">{{ c.code }} · ¥{{ c.amount.toLocaleString() }}</div>
            </div>
          </div>
          <EmptyState v-else icon="▤" :title="t('opportunity.detail.noRelatedContracts')" />
        </div>
      </div>

      <!-- Related Quotations -->
      <div class="card" style="margin-top:var(--sp-4)">
        <div class="card-header"><h3>{{ t('quotation.title') }}</h3></div>
        <div class="card-body">
          <div v-if="relatedQuotations.length" style="display:flex;flex-direction:column;gap:8px">
            <div v-for="q in relatedQuotations" :key="q.id" class="link-card" @click="$router.push(`/quotations/${q.id}`)">
              <div style="font-weight:500">{{ q.name }}</div>
              <div style="font-size:12px;color:var(--text-tertiary)">{{ q.number || 'QTN-' + q.id }} · v{{ q.version || 1 }} · ¥{{ (q.finalAmount || q.amount || 0).toLocaleString() }} · {{ t('quotation.status_' + q.status) }}</div>
            </div>
          </div>
          <EmptyState v-else icon="◇" :title="t('quotation.noData')" />
          <div style="margin-top:12px">
            <button class="btn btn-outline btn-sm" @click="createQuotation">+ {{ t('quotation.create') }}</button>
          </div>
        </div>
      </div>
    </div>

    <!-- Tab: BANT -->
    <div v-show="activeTab === 'bant'" class="tab-panel">
      <LoadingSpinner v-if="bantLoading" :text="t('common.loading')" />
      <template v-else>
        <div class="card" style="margin-bottom:var(--sp-4)">
          <div class="card-header"><h3>{{ t('oppBant.title') }}</h3></div>
          <div class="card-body">
            <div class="bant-grid" v-if="bantData">
              <div class="bant-item"><div class="bant-dim">{{ t('oppBant.budget') }}</div><div class="bant-score">{{ bantData.budgetScore }}/5</div><div class="bant-bar"><div class="bant-fill" :style="{ width: (bantData.budgetScore/5*100)+'%' }"></div></div><div class="bant-hint">{{ t('oppBant.budgetHint') }}</div></div>
              <div class="bant-item"><div class="bant-dim">{{ t('oppBant.authority') }}</div><div class="bant-score">{{ bantData.authorityScore }}/5</div><div class="bant-bar"><div class="bant-fill" :style="{ width: (bantData.authorityScore/5*100)+'%' }"></div></div><div class="bant-hint">{{ t('oppBant.authorityHint') }}</div></div>
              <div class="bant-item"><div class="bant-dim">{{ t('oppBant.need') }}</div><div class="bant-score">{{ bantData.needScore }}/5</div><div class="bant-bar"><div class="bant-fill" :style="{ width: (bantData.needScore/5*100)+'%' }"></div></div><div class="bant-hint">{{ t('oppBant.needHint') }}</div></div>
              <div class="bant-item"><div class="bant-dim">{{ t('oppBant.timeline') }}</div><div class="bant-score">{{ bantData.timelineScore }}/5</div><div class="bant-bar"><div class="bant-fill" :style="{ width: (bantData.timelineScore/5*100)+'%' }"></div></div><div class="bant-hint">{{ t('oppBant.timelineHint') }}</div></div>
            </div>
            <div class="bant-total">
              <span>{{ t('oppBant.total') }}: <strong>{{ bantTotal }}</strong></span>
              <span class="bant-pass" :class="{ pass: bantTotal >= 12, fail: bantTotal < 12 }">
                {{ bantTotal >= 12 ? '✓ ' + t('oppBant.passed') : '✕ ' + t('oppBant.failed') }}
              </span>
              <span style="font-size:12px;color:var(--text-tertiary)">{{ t('oppBant.threshold') }}</span>
            </div>
          </div>
        </div>
        <div class="card">
          <div class="card-header"><h3>{{ t('common.edit') }} BANT</h3></div>
          <div class="card-body">
            <div class="bant-form">
              <div class="form-group" v-for="dim in ['budgetScore','authorityScore','needScore','timelineScore']" :key="dim">
                <label class="form-label">{{ t('oppBant.' + dim) }} (1–5)</label>
                <input type="range" min="1" max="5" v-model.number="bantForm[dim]" class="slider" />
                <span style="margin-left:8px;font-weight:600;min-width:20px">{{ bantForm[dim] }}</span>
              </div>
              <button class="btn btn-primary btn-sm" @click="saveBANT" :disabled="bantSaving">{{ bantSaving ? t('common.saving') : t('common.save') }}</button>
            </div>
          </div>
        </div>
      </template>
    </div>

    <!-- Tab: Score -->
    <div v-show="activeTab === 'score'" class="tab-panel">
      <LoadingSpinner v-if="scoreLoading" :text="t('common.loading')" />
      <template v-else>
        <div class="card" v-if="scoreData">
          <div class="card-header"><h3>{{ t('oppScore.title') }}</h3></div>
          <div class="card-body">
            <div class="score-grid">
              <div v-for="dim in scoreDims" :key="dim.key" class="score-item">
                <div class="score-dim">{{ t('oppScore.' + dim.key) }} <span style="font-size:11px;color:var(--text-tertiary)">({{ dim.weight }}%)</span></div>
                <div class="score-bar"><div class="score-fill" :style="{ width: (scoreData[dim.key]/10*100)+'%' }"></div></div>
                <span class="score-val">{{ scoreData[dim.key] }}/10</span>
              </div>
            </div>
            <div class="score-total">
              <span>{{ t('oppScore.total') }}: <strong style="font-size:24px">{{ scoreTotal }}</strong></span>
              <span class="grade-badge-large" :class="'grade-'+scoreGrade">{{ t('oppScore.grade_'+scoreGrade) }}</span>
            </div>
          </div>
        </div>
        <div class="card" style="margin-top:var(--sp-4)">
          <div class="card-header"><h3>{{ t('common.edit') }} {{ t('oppScore.title') }}</h3></div>
          <div class="card-body">
            <div class="score-form">
              <div class="form-group" v-for="dim in scoreDims" :key="dim.key">
                <label class="form-label">{{ t('oppScore.' + dim.key) }} (1–10)</label>
                <input type="range" min="1" max="10" v-model.number="scoreForm[dim.key]" class="slider" />
                <span style="margin-left:8px;font-weight:600">{{ scoreForm[dim.key] }}</span>
              </div>
              <button class="btn btn-primary btn-sm" @click="saveScore" :disabled="scoreSaving">{{ scoreSaving ? t('common.saving') : t('common.save') }}</button>
            </div>
          </div>
        </div>
      </template>
    </div>

    <!-- Tab: Value Assessment (#103) -->
    <div v-show="activeTab === 'value'" class="tab-panel">
      <div class="card">
        <div class="card-header"><h3>{{ t('opportunity.detail.overallRating') }}</h3></div>
        <div class="card-body">
          <div class="val-rating-row">
            <span class="val-rating-label">{{ t('opportunity.detail.overallValueRating') }}</span>
            <span class="val-rating-badge" :class="'val-rating-' + (opp.valueRating || 'none')">{{ valRatingLabel(opp.valueRating) }}</span>
            <span class="val-rating-label val-rating-gap">{{ t('opportunity.detail.oppGrade') }}</span>
            <span class="grade-badge" :class="'grade-' + (opp.oppGrade || 'C').toLowerCase()">{{ opp.oppGrade || 'C' }}</span>
          </div>
        </div>
      </div>
      <div class="card" style="margin-top:var(--sp-4)">
        <div class="card-header"><h3>{{ t('opportunity.detail.valueAssessment') }}</h3></div>
        <div class="card-body">
          <div class="val-form">
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">{{ t('opportunity.detail.estGrossMargin') }}</label>
                <input class="form-input" type="number" min="0" max="100" v-model.number="valForm.estGrossMargin" :placeholder="t('opportunity.detail.grossMarginPlaceholder')" />
              </div>
              <div class="form-group">
                <label class="form-label">{{ t('opportunity.detail.strategicValue') }}</label>
                <select class="form-input" v-model="valForm.strategicValue">
                  <option value="">{{ t('opportunity.detail.selectOption') }}</option>
                  <option value="high">{{ t('opportunity.detail.valHigh') }}</option>
                  <option value="mid">{{ t('opportunity.detail.valMid') }}</option>
                  <option value="low">{{ t('opportunity.detail.valLow') }}</option>
                </select>
              </div>
            </div>
            <div class="form-group">
              <label class="form-label">{{ t('opportunity.detail.derivativeValue') }}</label>
              <textarea class="form-input" rows="3" v-model="valForm.derivativeValue" :placeholder="t('opportunity.detail.derivativePlaceholder')"></textarea>
            </div>
            <button class="btn btn-primary btn-sm" @click="saveValueAssessment" :disabled="valSaving">{{ valSaving ? t('common.saving') : t('common.save') }}</button>
          </div>
        </div>
      </div>
    </div>

    <!-- Tab: Competitors -->
    <div v-show="activeTab === 'competitors'" class="tab-panel">
      <LoadingSpinner v-if="compLoading" :text="t('common.loading')" />
      <template v-else>
        <div style="margin-bottom:16px"><button class="btn btn-outline btn-sm" @click="openCompetitor()">+ {{ t('oppCompetitor.add') }}</button></div>
        <div class="competitor-grid" v-if="competitors.length">
          <div v-for="c in competitors" :key="c.id" class="comp-card">
            <div class="comp-header">
              <strong>{{ c.competitorName }}</strong>
              <span class="status-pill" :class="'pill-'+c.status">{{ t('oppCompetitor.status_'+c.status) }}</span>
            </div>
            <div class="comp-body">
              <div class="comp-row"><span class="comp-label">{{ t('oppCompetitor.product') }}</span><span>{{ c.competitorProduct || '—' }}</span></div>
              <div class="comp-row"><span class="comp-label">{{ t('oppCompetitor.priceLevel') }}</span><span>{{ t('oppCompetitor.price'+c.priceLevel.charAt(0).toUpperCase()+c.priceLevel.slice(1)) }}</span></div>
              <div class="comp-row"><span class="comp-label">{{ t('oppCompetitor.relationship') }}</span><span>{{ t('oppCompetitor.rel'+c.ourStanding.charAt(0).toUpperCase()+c.ourStanding.slice(1)) }}</span></div>
              <div class="comp-row"><span class="comp-label">{{ t('oppCompetitor.winRate') }}</span><span>{{ c.winRate || 0 }}%</span></div>
              <div class="comp-row"><span class="comp-label">{{ t('oppCompetitor.strategy') }}</span><span>{{ c.strategy || '—' }}</span></div>
            </div>
            <div class="comp-footer">
              <button class="btn-ghost btn-sm" @click="openCompetitor(c)">✎</button>
              <button class="btn-ghost btn-sm" style="color:var(--danger)" @click="deleteCompetitor(c.id)">✕</button>
            </div>
          </div>
        </div>
        <EmptyState v-else :title="t('oppCompetitor.noData')" />
      </template>
    </div>

    <!-- Tab: Battle Map (#121) -->
    <div v-show="activeTab === 'battle'" class="tab-panel">
      <LoadingSpinner v-if="battleLoading" :text="t('common.loading')" />
      <template v-else-if="battleData">
        <!-- 盲区预警 -->
        <div v-if="(battleData.blindSpots || []).length" class="battle-blind">
          ⚠️ {{ t('opportunity.detail.blindSpotWarning') }} {{ battleData.blindSpots.map(blindRoleLabel).join('、') }}
        </div>

        <!-- 联系人作战网格 -->
        <div class="card" style="margin-bottom:var(--sp-4)">
          <div class="card-header"><h3>{{ t('opportunity.detail.contactBattleGrid') }}</h3></div>
          <div class="card-body">
            <div v-if="battleContacts.length" class="battle-grid">
              <div v-for="ct in battleContacts" :key="ct.id" class="battle-contact">
                <div class="battle-contact-head">
                  <strong>{{ ct.name }}</strong>
                  <span class="battle-stance" :class="'stance-' + (ct.stance || 'unknown')">{{ stanceLabel(ct.stance) }}</span>
                </div>
                <div class="battle-contact-title">{{ ct.title || '—' }}</div>
                <div class="battle-roles">
                  <span v-for="r in contactRoles(ct)" :key="r" class="battle-role-chip">{{ battleRoleLabel(r) }}</span>
                  <span v-if="!contactRoles(ct).length" class="battle-role-empty">{{ t('opportunity.detail.noRoleMarked') }}</span>
                </div>
                <div v-if="ct.reportsTo" class="battle-reports">{{ t('opportunity.detail.reportsTo') }}：{{ ct.reportsTo }}</div>
                <div class="battle-depth">
                  <label class="battle-depth-label">{{ t('opportunity.detail.relationDepth') }}</label>
                  <select class="form-input battle-depth-select" :value="ct.relationDepth || 'none'" @change="changeRelationDepth(ct, $event.target.value)">
                    <option value="strong">{{ t('opportunity.detail.depthStrong') }}</option>
                    <option value="medium">{{ t('opportunity.detail.depthMedium') }}</option>
                    <option value="weak">{{ t('opportunity.detail.depthWeak') }}</option>
                    <option value="none">{{ t('opportunity.detail.depthNone') }}</option>
                    <option value="opposed">{{ t('opportunity.detail.depthOpposed') }}</option>
                  </select>
                </div>
              </div>
            </div>
            <EmptyState v-else icon="👥" :title="t('opportunity.detail.noContactsMsg')" />
          </div>
        </div>

        <!-- 关系边列表 -->
        <div class="card" style="margin-bottom:var(--sp-4)">
          <div class="card-header"><h3>{{ t('opportunity.detail.internalRelNet') }}</h3></div>
          <div class="card-body">
            <div v-if="(battleData.relations || []).length" class="battle-relations">
              <div v-for="(rel, i) in battleData.relations" :key="i" class="battle-relation">
                <span class="battle-relation-name">{{ rel.from }}</span>
                <span class="battle-relation-arrow">—{{ relationTypeLabel(rel.type) }}→</span>
                <span class="battle-relation-name">{{ rel.to }}</span>
                <span v-if="rel.note" class="battle-relation-note">{{ rel.note }}</span>
              </div>
            </div>
            <EmptyState v-else icon="🔗" :title="t('opportunity.detail.noRelationData')" />
          </div>
        </div>

        <!-- 竞品覆盖表 -->
        <div class="card" style="margin-bottom:var(--sp-4)">
          <div class="card-header"><h3>{{ t('opportunity.detail.competitorCoverage') }}</h3></div>
          <div class="card-body">
            <div v-if="(battleData.competitors || []).length" class="table-wrap">
              <table class="table">
                <thead><tr><th>{{ t('opportunity.detail.thCompetitor') }}</th><th>{{ t('opportunity.detail.thStanding') }}</th><th>{{ t('opportunity.detail.thCoveredContacts') }}</th><th></th></tr></thead>
                <tbody>
                  <tr v-for="comp in battleData.competitors" :key="comp.id">
                    <td>
                      <strong>{{ comp.competitorName }}</strong>
                      <div v-if="comp.competitorProduct" style="font-size:12px;color:var(--text-tertiary)">{{ comp.competitorProduct }}</div>
                    </td>
                    <td><span class="battle-standing" :class="'standing-' + (comp.ourStanding || 'unknown')">{{ standingLabel(comp.ourStanding) }}</span></td>
                    <td>
                      <div v-if="(comp.coveredContacts || []).length" class="battle-covered">
                        <span v-for="cn in comp.coveredContacts" :key="cn" class="battle-covered-chip">{{ cn }}</span>
                      </div>
                      <span v-else style="color:var(--text-tertiary)">{{ t('opportunity.detail.notCovered') }}</span>
                    </td>
                    <td><button class="btn btn-outline btn-sm" @click="editCoveredContacts(comp)">{{ t('opportunity.detail.editBtn') }}</button></td>
                  </tr>
                </tbody>
              </table>
            </div>
            <EmptyState v-else icon="⚔" :title="t('opportunity.detail.noCompetitorData')" />
          </div>
        </div>

        <!-- 赢单策略 -->
        <div class="card">
          <div class="card-header"><h3>{{ t('opportunity.detail.winStrategy') }}</h3></div>
          <div class="card-body">
            <div class="form-group">
              <textarea class="form-input" rows="4" v-model="battleStrategyForm" :placeholder="t('opportunity.detail.winStrategyPlaceholder')"></textarea>
            </div>
            <button class="btn btn-primary btn-sm" @click="saveBattleStrategy" :disabled="battleStrategySaving">{{ battleStrategySaving ? t('common.saving') : t('common.save') }}</button>
          </div>
        </div>
      </template>
    </div>

    <!-- Tab: Team -->
    <div v-show="activeTab === 'team'" class="tab-panel">
      <LoadingSpinner v-if="collabLoading" :text="t('common.loading')" />
      <template v-else>
        <div style="margin-bottom:16px"><button class="btn btn-outline btn-sm" @click="showAddCollab = true">+ {{ t('oppCollaboration.add') }}</button></div>
        <div class="team-grid" v-if="collaborators.length">
          <div v-for="m in collaborators" :key="m.id" class="team-card">
            <div class="avatar avatar-sm">{{ (m.userName || m.userId || '?').charAt(0) }}</div>
            <div class="team-info">
              <span class="team-name">{{ m.userName || m.userId }}</span>
              <span class="team-role">{{ t('oppCollaboration.role_'+m.role) }}</span>
            </div>
            <button class="btn-ghost btn-sm" style="color:var(--danger)" @click="removeCollaborator(m.id)">✕</button>
          </div>
        </div>
        <EmptyState v-else :title="t('oppCollaboration.noData')" />
      </template>
    </div>

    <!-- Tab: Stage History -->
    <div v-show="activeTab === 'history'" class="tab-panel">
      <LoadingSpinner v-if="histLoading" :text="t('common.loading')" />
      <div v-else-if="history.length" class="timeline">
        <div v-for="h in history" :key="h.id" class="timeline-item">
          <div class="timeline-dot"></div>
          <div class="timeline-content">
            <div class="timeline-header">
              <span class="stage-badge-sm" :style="{ background: getStageColor(h.from), color:'#fff' }">{{ getStageLabel(h.from) }}</span>
              <span>→</span>
              <span class="stage-badge-sm" :style="{ background: getStageColor(h.to), color:'#fff' }">{{ getStageLabel(h.to) }}</span>
            </div>
            <div class="timeline-meta">{{ h.operatorName || h.operatorId }} · {{ h.createdAt }} · {{ h.durationDays || 0 }}{{ t('opportunity.detail.days') }}</div>
            <div v-if="h.comment" class="timeline-comment">{{ h.comment }}</div>
          </div>
        </div>
      </div>
      <EmptyState v-else :title="t('oppStageHistory.noData')" />
    </div>

    <!-- Tab: Follow-ups -->
    <div v-show="activeTab === 'followups'" class="tab-panel">
      <LoadingSpinner v-if="fuLoading" :text="t('common.loading')" />
      <template v-else>
        <div style="margin-bottom:16px"><button class="btn btn-outline btn-sm" @click="openFollowUp()">+ {{ t('oppFollowUp.add') }}</button></div>
        <div class="fu-list" v-if="followUps.length">
          <div v-for="fu in followUps" :key="fu.id" class="fu-card">
            <div class="fu-header">
              <span class="fu-type">{{ followTypeLabel(fu.followType) }}</span>
              <span class="fu-sentiment" :class="'sent-'+fu.sentiment">{{ t('oppFollowUp.sentiment_'+fu.sentiment) }}</span>
              <span class="fu-date">{{ fu.createdAt }}</span>
            </div>
            <div class="fu-content">{{ fu.content }}</div>
            <div v-if="fu.nextAction" class="fu-next">{{ t('oppFollowUp.nextStep') }}: {{ fu.nextAction }}</div>
            <div class="fu-actions">
              <button class="btn-ghost btn-sm" @click="openFollowUp(fu)">✎</button>
              <button class="btn-ghost btn-sm" style="color:var(--danger)" @click="deleteOppFollowUp(fu.id)">✕</button>
            </div>
          </div>
        </div>
        <EmptyState v-else :title="t('oppFollowUp.noData')" />
      </template>
    </div>

    <!-- Tab: Action Tasks (#111) -->
    <div v-show="activeTab === 'tasks'" class="tab-panel">
      <LoadingSpinner v-if="ptaskLoading" :text="t('common.loading')" />
      <template v-else>
        <div style="margin-bottom:16px"><button class="btn btn-outline btn-sm" @click="openTaskModal()">+ {{ t('opportunity.detail.newTask') }}</button></div>
        <div class="ptask-list" v-if="actionTasks.length">
          <div v-for="task in actionTasks" :key="task.id" class="ptask-card">
            <div class="ptask-header">
              <strong class="ptask-title">{{ task.title }}</strong>
              <span class="ptask-status" :class="'ptask-status-' + task.status">{{ ptaskStatusLabel(task.status) }}</span>
            </div>
            <div v-if="task.description" class="ptask-desc">{{ task.description }}</div>
            <div class="ptask-meta">
              <span>{{ t('opportunity.detail.assignee') }}：{{ task.assigneeName || t('opportunity.detail.assigneeLabel') }}</span>
              <span>{{ t('opportunity.detail.deadline') }}：{{ task.dueDate || '—' }}</span>
              <span v-if="task.createdByName">{{ t('opportunity.detail.createdBy') }}：{{ task.createdByName }}</span>
            </div>
            <div v-if="task.status === 'done' && task.result" class="ptask-result">{{ t('opportunity.detail.resultLabel') }}：{{ task.result }}</div>
            <div class="ptask-actions">
              <button v-if="task.status !== 'done' && task.status !== 'cancelled'" class="btn btn-outline btn-sm" @click="openCompleteTask(task)">{{ t('opportunity.detail.complete') }}</button>
              <button class="btn-ghost btn-sm" style="color:var(--danger)" @click="deleteTask(task)">✕</button>
            </div>
          </div>
        </div>
        <EmptyState v-else icon="✅" :title="t('opportunity.detail.noActionTasks')" />
      </template>
    </div>

    <!-- Tab: Resources -->
    <div v-show="activeTab === 'resources'" class="tab-panel">
      <LoadingSpinner v-if="resLoading" :text="t('common.loading')" />
      <template v-else>
        <div style="margin-bottom:16px"><button class="btn btn-outline btn-sm" @click="openResource()">+ {{ t('oppResource.add') }}</button></div>
        <div class="table-wrap" v-if="resources.length">
          <table class="table">
            <thead><tr><th>{{ t('oppResource.type') }}</th><th>{{ t('oppResource.hours') }}</th><th>{{ t('oppResource.resourceDesc') }}</th><th>{{ t('oppResource.status') }}</th><th></th></tr></thead>
            <tbody>
              <tr v-for="r in resources" :key="r.id">
                <td>{{ resTypeLabel(r.resourceType) }}</td>
                <td>{{ r.hours || '—' }}</td>
                <td>
                  {{ r.resourceDesc || '—' }}
                  <div v-if="r.assigneeName" class="res-assignee">{{ t('opportunity.detail.handler') }}：{{ r.assigneeName }}</div>
                  <div v-if="r.briefing || r.outcome" class="res-extra">
                    <button class="btn-ghost btn-sm res-toggle" @click="toggleResDetail(r.id)">{{ resExpanded[r.id] ? t('opportunity.detail.collapseDetail') : t('opportunity.detail.showBriefOutcome') }}</button>
                    <div v-if="resExpanded[r.id]" class="res-detail">
                      <div v-if="r.briefing" class="res-detail-item"><span class="res-detail-label">{{ t('opportunity.detail.briefing') }}</span>{{ r.briefing }}</div>
                      <div v-if="r.outcome" class="res-detail-item"><span class="res-detail-label">{{ t('opportunity.detail.outcome') }}</span>{{ r.outcome }}</div>
                    </div>
                  </div>
                </td>
                <td><span class="status-pill" :class="'pill-'+r.status">{{ resStatusLabel(r.status) }}</span></td>
                <td>
                  <button v-if="r.status === 'requested'" class="btn btn-outline btn-sm" style="margin-right:4px" @click="openAssignRes(r)">{{ t('opportunity.detail.assignResource') }}</button>
                  <button v-if="r.status === 'assigned'" class="btn btn-outline btn-sm" style="margin-right:4px" @click="openReleaseRes(r)">{{ t('opportunity.detail.releaseResource') }}</button>
                  <button class="btn-ghost btn-sm" @click="openResource(r)">✎</button> <button class="btn-ghost btn-sm" style="color:var(--danger)" @click="deleteResource(r.id)">✕</button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <EmptyState v-else :title="t('oppResource.noData')" />
      </template>
    </div>

    <!-- Tab: Requirements -->
    <div v-show="activeTab === 'requirements'" class="tab-panel">
      <LoadingSpinner v-if="reqLoading" :text="t('common.loading')" />
      <template v-else>
        <div style="margin-bottom:16px;display:flex;gap:8px;align-items:center;">
          <button class="btn btn-outline btn-sm" @click="openRequirement()">+ {{ t('oppRequirement.add') }}</button>
          <button v-if="requirements.length && requirements.some(r => r.status !== 'confirmed')" class="btn btn-primary btn-sm" @click="confirmBaseline">✓ {{ t('opportunity.detail.confirmBaselineBtn') }}</button>
          <button v-if="requirements.length && requirements.some(r => r.status !== 'confirmed')" class="btn btn-outline btn-sm" @click="requestBaselineSign">{{ t('opportunity.detail.eSignConfirm') }}</button>
          <button v-if="requirements.length" class="btn btn-ghost btn-sm" @click="openSignRecords">{{ t('opportunity.detail.signRecords') }}</button>
          <span v-if="requirements.length && requirements.every(r => r.status === 'confirmed')" class="status-pill" style="background:color-mix(in srgb, var(--success,#2e7d32) 14%, transparent);color:var(--success,#2e7d32);">{{ t('opportunity.detail.lockedBaseline') }}</span>
        </div>

        <!-- 电子签署记录弹窗（#129） -->
        <Teleport to="body">
          <div v-if="showSignModal" class="modal-overlay" @click.self="showSignModal = false">
            <div class="modal" style="max-width:560px;">
              <div class="modal-header"><h3>{{ t('opportunity.detail.eSignRecordTitle') }}</h3><button class="btn-ghost btn-icon" @click="showSignModal = false">✕</button></div>
              <div class="modal-body">
                <p class="text-dim" style="font-size:12px;">{{ t('opportunity.detail.eSignNote') }}</p>
                <p v-if="signRecords.length === 0" class="empty-cell">{{ t('opportunity.detail.noSignRecords') }}</p>
                <div v-for="sr in signRecords" :key="sr.id" style="border:1px solid var(--border);border-radius:8px;padding:10px 12px;margin-bottom:8px;">
                  <div style="font-size:13px;font-weight:600;">{{ sr.docTitle }}</div>
                  <div style="font-size:12px;color:var(--text-tertiary);margin-top:2px;">
                    {{ t('opportunity.detail.initiator') }} {{ sr.requestedBy || '—' }} · {{ sr.createdAt }}
                    <template v-if="sr.status === 'signed'"> · {{ t('opportunity.detail.signer') }} {{ sr.signerName }} · {{ sr.signedAt }} · {{ t('opportunity.detail.fingerprint') }} {{ sr.signHash }}</template>
                  </div>
                  <div style="margin-top:6px;">
                    <span v-if="sr.status === 'signed'" class="status-pill" style="background:color-mix(in srgb, var(--success,#2e7d32) 14%, transparent);color:var(--success,#2e7d32);">{{ t('opportunity.detail.signed') }}</span>
                    <button v-else class="btn btn-primary btn-sm" @click="completeSign(sr)">{{ t('opportunity.detail.simulateSign') }}</button>
                  </div>
                </div>
              </div>
            </div>
          </div>
        </Teleport>
        <div class="table-wrap" v-if="requirements.length">
          <table class="table">
            <thead><tr><th>{{ t('oppRequirement.name') }}</th><th>{{ t('oppRequirement.priority') }}</th><th>{{ t('oppRequirement.complexity') }}</th><th>{{ t('oppRequirement.status') }}</th><th></th></tr></thead>
            <tbody>
              <tr v-for="r in requirements" :key="r.id">
                <td><strong>{{ r.title }}</strong><div style="font-size:12px;color:var(--text-tertiary)">{{ r.description }}</div></td>
                <td><span class="prio-badge" :class="'prio-'+r.priority">{{ t('oppRequirement.priority_'+r.priority) }}</span></td>
                <td><span class="cx-badge" :class="'cx-'+r.complexity">{{ t('oppRequirement.complexity_'+r.complexity) }}</span></td>
                <td><span class="status-pill" :class="'pill-'+r.status">{{ t('oppRequirement.status_'+r.status) }}</span></td>
                <td>
                  <button class="btn-ghost btn-sm" @click="openRequirement(r)">✎</button>
                  <button class="btn-ghost btn-sm" style="color:var(--danger)" @click="deleteRequirement(r.id)">✕</button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <EmptyState v-else :title="t('oppRequirement.noData')" />
      </template>
    </div>

    <!-- Tab: Quotations -->
    <div v-show="activeTab === 'quotations'" class="tab-panel">
      <LoadingSpinner v-if="qtnLoading" :text="t('common.loading')" />
      <template v-else>
        <div style="margin-bottom:16px"><button class="btn btn-primary btn-sm" @click="createQuotation">+ {{ t('quotation.create') }}</button></div>
        <div class="table-wrap" v-if="quotations.length">
          <table class="table">
            <thead><tr><th>{{ t('opportunity.number') }}</th><th>{{ t('opportunity.name') }}</th><th>{{ t('opportunity.detail.version') }}</th><th>{{ t('opportunity.amount') }}</th><th>{{ t('opportunity.stage') }}</th><th>{{ t('opportunity.detail.validUntil') }}</th><th>{{ t('opportunity.detail.negotiationRecords') }}</th></tr></thead>
            <tbody>
              <tr v-for="q in quotations" :key="q.id" class="cursor-pointer" @click="$router.push(`/quotations/${q.id}`)">
                <td>{{ q.quotNumber || 'QTN-' + q.id }}</td>
                <td>{{ q.title || '—' }}</td>
                <td>v{{ q.version || 1 }}</td>
                <td>¥{{ (q.finalAmount || q.totalAmount || 0).toLocaleString() }}</td>
                <td><StatusBadge :status="q.status || 'draft'" :labels="quotationStatusLabels" /></td>
                <td>{{ q.validUntil || '—' }}</td>
                <td @click.stop="toggleNegotiations(q.id)"><button class="btn btn-outline btn-sm">{{ negotiations[q.id] ? t('opportunity.detail.hide') : t('opportunity.detail.view') }}</button></td>
              </tr>
            </tbody>
          </table>
        </div>
        <!-- Negotiations sub-section -->
        <template v-for="q in quotations" :key="'neg-' + q.id">
          <div v-if="negotiations[q.id]" class="card" style="margin-top:12px">
            <div class="card-header"><h3>{{ t('opportunity.detail.negotiationRecords') }} — {{ q.name || q.number }}</h3></div>
            <div class="card-body">
              <LoadingSpinner v-if="negLoading[q.id]" :inline="true" />
              <div v-else-if="negotiations[q.id] && negotiations[q.id].length" style="display:flex;flex-direction:column;gap:12px">
                <div v-for="neg in negotiations[q.id]" :key="neg.id" style="display:flex;gap:12px;padding:12px;background:var(--bg-secondary);border-radius:8px">
                  <div style="width:32px;height:32px;border-radius:50%;background:var(--accent);color:#fff;display:flex;align-items:center;justify-content:center;font-weight:700;flex-shrink:0">{{ neg.round || 1 }}</div>
                  <div style="flex:1">
                    <div style="display:flex;gap:12px;font-size:12px;color:var(--text-tertiary);margin-bottom:4px">
                      <span>{{ t('opportunity.detail.roundLabel', { n: neg.round || 1 }) }}</span><span>{{ neg.createdAt || neg.date }}</span><span v-if="neg.amount">¥{{ (neg.amount || 0).toLocaleString() }}</span>
                    </div>
                    <div v-if="neg.content" style="font-size:14px">{{ neg.content }}</div>
                    <div v-if="neg.result" style="margin-top:4px;font-size:13px;color:var(--primary);font-weight:500">{{ t('opportunity.detail.negotiationResult') }}: {{ neg.result }}</div>
                  </div>
                </div>
              </div>
              <EmptyState v-else icon="💬" :title="t('opportunity.detail.noNegotiationRecords')" />
            </div>
          </div>
        </template>
        <EmptyState v-if="!quotations.length" icon="📄" :title="t('quotation.noData')" />
      </template>
    </div>

    <!-- Tab: Prediction -->
    <div v-show="activeTab === 'prediction'" class="tab-panel">
      <LoadingSpinner v-if="predLoading" :text="t('common.loading')" />
      <template v-else>
        <div class="card" v-if="prediction">
          <div class="card-header"><h3>{{ t('prediction.title') }}</h3></div>
          <div class="card-body">
            <div class="info-grid">
              <div class="info-item"><span class="info-label">{{ t('prediction.amount') }}</span><span class="info-value" style="font-weight:700">¥{{ prediction.targetAmount?.toLocaleString() }}</span></div>
              <div class="info-item"><span class="info-label">{{ t('prediction.weightedAmount') }}</span><span class="info-value">¥{{ prediction.weightedAmount?.toLocaleString() }}</span></div>
              <div class="info-item"><span class="info-label">{{ t('prediction.confidence') }}</span><span class="info-value">{{ prediction.achievedRate || 0 }}%</span></div>
              <div class="info-item"><span class="info-label">{{ t('prediction.month') }}</span><span class="info-value">{{ prediction.period || '—' }}</span></div>
              <div class="info-item"><span class="info-label">{{ t('prediction.accuracy') }}</span><span class="info-value">{{ prediction.accuracyRate || '—' }}%</span></div>
            </div>
          </div>
        </div>
        <div class="card" style="margin-top:var(--sp-4)">
          <div class="card-header"><h3>{{ prediction ? t('common.edit') : t('common.create') }} {{ t('prediction.title') }}</h3></div>
          <div class="card-body">
            <div class="form-row-3">
              <div class="form-group"><label class="form-label">{{ t('prediction.month') }}</label><input class="form-input" v-model="predForm.period" /></div>
              <div class="form-group"><label class="form-label">{{ t('prediction.amount') }}</label><input class="form-input" type="number" v-model.number="predForm.targetAmount" /></div>
              <div class="form-group"><label class="form-label">{{ t('prediction.confidence') }} (%)</label><input class="form-input" type="number" min="0" max="100" v-model.number="predForm.achievedRate" /></div>
            </div>
            <button class="btn btn-primary btn-sm" style="margin-top:12px" @click="savePrediction" :disabled="predSaving">{{ predSaving ? t('common.saving') : t('common.save') }}</button>
          </div>
        </div>
        <EmptyState v-if="!prediction && !predSaving" :title="t('prediction.noData')" />
      </template>
    </div>

    <!-- Tab: Close -->
    <div v-show="activeTab === 'close'" class="tab-panel">
      <LoadingSpinner v-if="closeLoading" :text="t('common.loading')" />
      <template v-else>
        <div class="card" v-if="closeRecord">
          <div class="card-header"><h3>{{ t('oppClose.title') }}</h3></div>
          <div class="card-body">
            <div class="info-grid">
              <div class="info-item"><span class="info-label">{{ t('oppClose.type') }}</span><span class="info-value">{{ t('opportunity.close_type_'+closeRecord.closeType) }}</span></div>
              <div class="info-item"><span class="info-label">{{ t('oppClose.reason') }}</span><span class="info-value">{{ closeRecord.closeReason || '—' }}</span></div>
              <div class="info-item"><span class="info-label">{{ t('oppClose.competitor') }}</span><span class="info-value">{{ closeRecord.wonCompetitorName || '—' }}</span></div>
              <div class="info-item span-2"><span class="info-label">{{ closeRecord.closeType === 'won' ? t('oppClose.wonAnalysis') : t('oppClose.lostAnalysis') }}</span><span class="info-value">{{ closeRecord.gapAnalysis || '—' }}</span></div>
              <div class="info-item span-2"><span class="info-label">{{ t('oppClose.experience') }}</span><span class="info-value">{{ closeRecord.improvement || '—' }}</span></div>
              <div class="info-item span-2"><span class="info-label">{{ t('oppClose.lessons') }}</span><span class="info-value">{{ closeRecord.lessonsLearned || '—' }}</span></div>
            </div>
          </div>
        </div>
        <div class="card" style="margin-top:var(--sp-4)">
          <div class="card-header"><h3>{{ t('oppClose.record') }}</h3></div>
          <div class="card-body">
            <div class="form-group">
              <label class="form-label">{{ t('oppClose.type') }}</label>
              <select class="form-input" v-model="closeForm.closeType">
                <option value="won">{{ t('opportunity.close_type_won') }}</option>
                <option value="lost">{{ t('opportunity.close_type_lost') }}</option>
                <option value="invalid">{{ t('opportunity.close_type_invalid') }}</option>
              </select>
            </div>
            <div class="form-group">
              <label class="form-label">{{ t('oppClose.reason') }}</label>
              <input class="form-input" v-model="closeForm.closeReason" />
            </div>
            <div class="form-group">
              <label class="form-label">{{ t('oppClose.competitor') }}</label>
              <input class="form-input" v-model="closeForm.wonCompetitorName" :placeholder="t('opportunity.detail.winnerProductName')" />
            </div>
            <div class="form-group">
              <label class="form-label">{{ closeForm.closeType === 'won' ? t('oppClose.wonAnalysis') : t('oppClose.lostAnalysis') }}</label>
              <textarea class="form-input" v-model="closeForm.gapAnalysis" rows="3"></textarea>
            </div>
            <div class="form-group">
              <label class="form-label">{{ t('oppClose.experience') }}</label>
              <textarea class="form-input" v-model="closeForm.improvement" rows="2"></textarea>
            </div>
            <div class="form-group">
              <label class="form-label">{{ t('oppClose.lessons') }}</label>
              <textarea class="form-input" v-model="closeForm.lessonsLearned" rows="2"></textarea>
            </div>
            <button class="btn btn-primary btn-sm" @click="saveCloseRecord" :disabled="closeSaving">{{ closeSaving ? t('common.saving') : t('common.save') }}</button>
          </div>
        </div>
      </template>
    </div>

    <!-- Tab: Presales -->
    <div v-show="activeTab === 'presales'" class="tab-panel">
      <LoadingSpinner v-if="psLoading" :text="t('common.loading')" />
      <template v-else>
        <div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:16px">
          <h3 style="margin:0">{{ t('oppPresales.taskTitle') }}</h3>
          <button class="btn btn-primary btn-sm" @click="openPresalesTask()">{{ t('oppPresales.addTask') }}</button>
        </div>
        <div class="table-wrap" v-if="psTasks.length">
          <table class="table">
            <thead><tr><th>{{ t('oppPresales.taskType') }}</th><th>{{ t('oppPresales.taskTitle') }}</th><th>{{ t('oppPresales.assignee') }}</th><th>{{ t('common.status') }}</th><th>{{ t('oppPresales.dueDate') }}</th><th></th></tr></thead>
            <tbody>
              <tr v-for="task in psTasks" :key="task.id">
                <td><span class="tag tag-info">{{ taskTypeLabel(task.taskType) }}</span></td>
                <td><strong>{{ task.title }}</strong><div v-if="task.description" style="font-size:12px;color:var(--text-tertiary)">{{ task.description }}</div></td>
                <td>{{ task.assigneeName || '—' }}</td>
                <td><span class="status-pill" :class="'pill-'+task.status">{{ t('oppPresales.status_'+task.status) }}</span></td>
                <td>{{ task.dueDate || '—' }}</td>
                <td><button class="btn btn-outline btn-sm" @click="openPresalesTask(task)">{{ t('common.edit') }}</button> <button class="btn btn-ghost btn-sm" @click="deletePresalesTask(task.id)">{{ t('common.delete') }}</button></td>
              </tr>
            </tbody>
          </table>
        </div>
        <EmptyState v-else icon="📋" :title="t('oppPresales.noTasks')" />

        <h3 style="margin:24px 0 12px">{{ t('oppPresales.workHourTitle') }}</h3>
        <div style="margin-bottom:12px"><button class="btn btn-primary btn-sm" @click="openWorkHour()">{{ t('oppPresales.addWorkHour') }}</button></div>
        <div class="table-wrap" v-if="psHours.length">
          <table class="table">
            <thead><tr><th>{{ t('oppPresales.userName') }}</th><th>{{ t('oppPresales.workType') }}</th><th>{{ t('oppPresales.hours') }}</th><th>{{ t('oppPresales.workDate') }}</th><th>{{ t('common.status') }}</th><th></th></tr></thead>
            <tbody>
              <tr v-for="wh in psHours" :key="wh.id">
                <td>{{ wh.userName || '—' }}</td>
                <td>{{ workTypeLabel(wh.workType) }}</td>
                <td>{{ wh.hours }}h</td>
                <td>{{ wh.workDate || '—' }}</td>
                <td><span class="status-pill" :class="'pill-'+wh.status">{{ t('oppPresales.whStatus_'+wh.status) }}</span></td>
                <td><button class="btn btn-outline btn-sm" @click="openWorkHour(wh)">{{ t('common.edit') }}</button> <button class="btn btn-ghost btn-sm" @click="deleteWorkHour(wh.id)">{{ t('common.delete') }}</button></td>
              </tr>
            </tbody>
          </table>
        </div>
        <EmptyState v-else icon="⏰" :title="t('oppPresales.noWorkHours')" />
      </template>
    </div>

    <!-- Tab: Cost -->
    <div v-show="activeTab === 'cost'" class="tab-panel">
      <LoadingSpinner v-if="costLoading" :text="t('common.loading')" />
      <template v-else>
        <div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:16px">
          <h3 style="margin:0">{{ t('oppCost.title') }}</h3>
          <button class="btn btn-primary btn-sm" @click="openCost()">{{ t('oppCost.add') }}</button>
        </div>
        <div class="table-wrap" v-if="costs.length">
          <table class="table">
            <thead><tr><th>{{ t('oppCost.labor') }}</th><th>{{ t('oppCost.hardware') }}</th><th>{{ t('oppCost.software') }}</th><th>{{ t('oppCost.outsourcing') }}</th><th>{{ t('oppCost.travel') }}</th><th>{{ t('oppCost.total') }}</th><th>{{ t('oppCost.profitRate') }}</th><th></th></tr></thead>
            <tbody>
              <tr v-for="c in costs" :key="c.id">
                <td>¥{{ (c.laborCost||0).toLocaleString() }}</td>
                <td>¥{{ (c.hardwareCost||0).toLocaleString() }}</td>
                <td>¥{{ (c.softwareCost||0).toLocaleString() }}</td>
                <td>¥{{ (c.outsourcing||0).toLocaleString() }}</td>
                <td>¥{{ (c.travelCost||0).toLocaleString() }}</td>
                <td><strong>¥{{ (c.totalCost||0).toLocaleString() }}</strong></td>
                <td>{{ c.profitRate ? c.profitRate + '%' : '—' }}</td>
                <td><button class="btn btn-outline btn-sm" @click="openCost(c)">{{ t('common.edit') }}</button> <button class="btn btn-ghost btn-sm" @click="deleteCost(c.id)">{{ t('common.delete') }}</button></td>
              </tr>
            </tbody>
          </table>
        </div>
        <EmptyState v-else icon="💰" :title="t('oppCost.noData')" />
      </template>
    </div>

    <!-- Tab: Negotiation -->
    <div v-show="activeTab === 'negotiation'" class="tab-panel">
      <LoadingSpinner v-if="negAllLoading" :text="t('common.loading')" />
      <template v-else>
        <div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:16px">
          <h3 style="margin:0">{{ t('oppNegotiation.title') }}</h3>
          <button class="btn btn-primary btn-sm" @click="openNegotiation()">{{ t('oppNegotiation.add') }}</button>
        </div>
        <div v-if="negAll.length" style="display:flex;flex-direction:column;gap:12px">
          <div v-for="neg in negAll" :key="neg.id" class="card" style="padding:16px">
            <div style="display:flex;justify-content:space-between;align-items:start;margin-bottom:8px">
              <div style="display:flex;align-items:center;gap:8px">
                <div style="width:32px;height:32px;border-radius:50%;background:var(--accent);color:#fff;display:flex;align-items:center;justify-content:center;font-weight:700;flex-shrink:0">{{ neg.round || 1 }}</div>
                <strong>{{ t('oppNegotiation.round') }} {{ neg.round || 1 }}</strong>
                <span v-if="neg.topic" style="color:var(--text-tertiary);font-size:13px">— {{ neg.topic }}</span>
              </div>
              <div style="display:flex;gap:8px;align-items:center">
                <span class="status-pill" :class="'pill-'+(neg.status||'ongoing')">{{ t('oppNegotiation.status_'+(neg.status||'ongoing')) }}</span>
                <button class="btn btn-outline btn-sm" @click="openNegotiation(neg)">{{ t('common.edit') }}</button>
                <button class="btn btn-outline btn-sm" style="color:var(--danger,#e5484d)" @click="removeNegotiation(neg)">{{ t('common.delete') }}</button>
              </div>
            </div>
            <div v-if="neg.content" style="font-size:14px;margin-bottom:8px">{{ neg.content }}</div>
            <div style="display:grid;grid-template-columns:1fr 1fr;gap:8px;font-size:13px">
              <div v-if="neg.consensus"><span style="color:var(--text-tertiary)">{{ t('oppNegotiation.consensus') }}:</span> {{ neg.consensus }}</div>
              <div v-if="neg.disagreement"><span style="color:var(--text-tertiary)">{{ t('oppNegotiation.disagreement') }}:</span> {{ neg.disagreement }}</div>
              <div v-if="neg.concession"><span style="color:var(--text-tertiary)">{{ t('oppNegotiation.concession') }}:</span> ¥{{ (neg.concession||0).toLocaleString() }} <span v-if="neg.concessionType">({{ negTypeLabel(neg.concessionType) }})</span></div>
              <div v-if="neg.nextRoundTime"><span style="color:var(--text-tertiary)">{{ t('oppNegotiation.nextRound') }}:</span> {{ neg.nextRoundTime }}</div>
            </div>
            <div v-if="neg.participants" style="margin-top:8px;font-size:12px;color:var(--text-tertiary)">{{ t('oppNegotiation.participants') }}: {{ neg.participants }}</div>
          </div>
        </div>
        <EmptyState v-else icon="💬" :title="t('oppNegotiation.noData')" />
      </template>
    </div>

    <!-- Modals -->
    <Teleport to="body">
      <!-- Edit Modal -->
      <div v-if="showModal" class="modal-overlay" @click.self="showModal = false">
        <div class="modal">
          <div class="modal-header"><h3>{{ t('opportunity.edit') }}</h3><button class="btn-ghost btn-icon" @click="showModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-group"><label class="form-label form-required">{{ t('opportunity.name') }}</label><input class="form-input" v-model="form.name" /></div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ t('opportunity.customer') }}</label>
                <select class="form-input" v-model="form.customerId">
                  <option v-for="c in dataStore.customers" :key="c.id" :value="c.id">{{ c.name }}</option>
                </select>
              </div>
              <div class="form-group"><label class="form-label">{{ t('opportunity.amount') }}</label><input class="form-input" type="number" v-model.number="form.amount" /></div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ t('opportunity.probability') }} (%)</label><input class="form-input" type="number" min="0" max="100" v-model.number="form.probability" /></div>
              <div class="form-group"><label class="form-label">{{ t('opportunity.estimatedCloseDate') }}</label><input class="form-input" type="date" v-model="form.estimatedCloseDate" /></div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ t('opportunity.detail.customerBudget') }}</label><input class="form-input" type="number" min="0" v-model.number="form.customerBudget" /></div>
              <div class="form-group"><label class="form-label">{{ t('opportunity.detail.budgetSource') }}</label>
                <select class="form-input" v-model="form.budgetSource">
                  <option value="">—</option><option value="direct">{{ t('opportunity.detail.budgetDirect') }}</option><option value="bid_file">{{ t('opportunity.detail.budgetBidFile') }}</option>
                  <option value="history">{{ t('opportunity.detail.budgetHistory') }}</option><option value="industry">{{ t('opportunity.detail.budgetIndustry') }}</option><option value="indirect">{{ t('opportunity.detail.budgetIndirect') }}</option>
                </select>
              </div>
            </div>
            <div class="form-group"><label class="form-label">{{ t('opportunity.detail.priceSensitivity') }}</label>
              <select class="form-input" v-model="form.priceSensitivity">
                <option value="">—</option><option value="high">{{ t('opportunity.detail.sensitivityHigh') }}</option><option value="mid">{{ t('opportunity.detail.sensitivityMid') }}</option><option value="low">{{ t('opportunity.detail.sensitivityLow') }}</option>
              </select>
            </div>
            <div class="form-group"><label class="form-label">{{ t('opportunity.type') }}</label><input class="form-input" v-model="form.oppType" /></div>
            <div class="form-group"><label class="form-label">{{ t('opportunity.source') }}</label><input class="form-input" v-model="form.sourceChannel" /></div>
            <div class="form-group"><label class="form-label">{{ t('opportunity.needOverview') }}</label><textarea class="form-input" v-model="form.needOverview" rows="2"></textarea></div>
            <div class="form-group"><label class="form-label">{{ t('opportunity.productLines') }}</label><input class="form-input" v-model="productLinesStr" :placeholder="t('opportunity.detail.commaSeparated')" /></div>
            <div style="display:flex;gap:16px;margin-top:8px">
              <label style="display:flex;align-items:center;gap:4px;font-size:13px"><input type="checkbox" v-model="form.isKeyOpp" /> {{ t('opportunity.isKey') }}</label>
              <label style="display:flex;align-items:center;gap:4px;font-size:13px"><input type="checkbox" v-model="form.isSelectOpp" /> {{ t('opportunity.isSelect') }}</label>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showModal = false">{{ t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="handleSave" :disabled="!form.name || submitting">{{ submitting ? t('common.saving') : t('common.save') }}</button>
          </div>
        </div>
      </div>

      <!-- Competitor Modal -->
      <div v-if="showCompModal" class="modal-overlay" @click.self="showCompModal = false">
        <div class="modal">
          <div class="modal-header"><h3>{{ compEditing ? t('common.edit') : t('oppCompetitor.add') }}</h3><button class="btn-ghost btn-icon" @click="showCompModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-group"><label class="form-label">{{ t('oppCompetitor.name') }} *</label><input class="form-input" v-model="compForm.competitorName" /></div>
            <div class="form-group"><label class="form-label">{{ t('oppCompetitor.product') }}</label><input class="form-input" v-model="compForm.competitorProduct" /></div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ t('oppCompetitor.priceLevel') }}</label>
                <select class="form-input" v-model="compForm.priceLevel"><option value="low">{{ t('oppCompetitor.priceLow') }}</option><option value="mid">{{ t('oppCompetitor.priceMid') }}</option><option value="high">{{ t('oppCompetitor.priceHigh') }}</option></select>
              </div>
              <div class="form-group"><label class="form-label">{{ t('oppCompetitor.relationship') }}</label>
                <select class="form-input" v-model="compForm.ourStanding"><option value="strong">{{ t('oppCompetitor.relStrong') }}</option><option value="medium">{{ t('oppCompetitor.relMedium') }}</option><option value="weak">{{ t('oppCompetitor.relWeak') }}</option></select>
              </div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ t('oppCompetitor.winRate') }} (%)</label><input class="form-input" type="number" min="0" max="100" v-model.number="compForm.winRate" /></div>
              <div class="form-group"><label class="form-label">{{ t('oppCompetitor.status') }}</label>
                <select class="form-input" v-model="compForm.status"><option value="active">{{ t('oppCompetitor.status_active') }}</option><option value="out">{{ t('oppCompetitor.status_out') }}</option><option value="unknown">{{ t('oppCompetitor.status_unknown') }}</option></select>
              </div>
            </div>
            <div class="form-group"><label class="form-label">{{ t('oppCompetitor.advantage') }}</label><textarea class="form-input" v-model="compForm.ourAdvantage" rows="2"></textarea></div>
            <div class="form-group"><label class="form-label">{{ t('oppCompetitor.disadvantage') }}</label><textarea class="form-input" v-model="compForm.ourDisadvantage" rows="2"></textarea></div>
            <div class="form-group"><label class="form-label">{{ t('oppCompetitor.strategy') }}</label><textarea class="form-input" v-model="compForm.strategy" rows="2"></textarea></div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showCompModal = false">{{ t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="saveCompetitor" :disabled="!compForm.competitorName || compSaving">{{ compSaving ? t('common.saving') : t('common.save') }}</button>
          </div>
        </div>
      </div>

      <!-- FollowUp Modal -->
      <div v-if="showFuModal" class="modal-overlay" @click.self="showFuModal = false">
        <div class="modal">
          <div class="modal-header"><h3>{{ fuEditing ? t('common.edit') : t('oppFollowUp.add') }}</h3><button class="btn-ghost btn-icon" @click="showFuModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ t('oppFollowUp.type') }}</label>
                <select class="form-input" v-model="fuForm.followType"><option value="电话">{{ t('opportunity.detail.followTypePhone') }}</option><option value="邮件">{{ t('opportunity.detail.followTypeEmail') }}</option><option value="微信">{{ t('opportunity.detail.followTypeWechat') }}</option><option value="拜访">{{ t('opportunity.detail.followTypeVisit') }}</option></select>
              </div>
              <div class="form-group"><label class="form-label">{{ t('oppFollowUp.sentiment') }}</label>
                <select class="form-input" v-model="fuForm.sentiment"><option value="positive">{{ t('oppFollowUp.sentiment_positive') }}</option><option value="neutral">{{ t('oppFollowUp.sentiment_neutral') }}</option><option value="negative">{{ t('oppFollowUp.sentiment_negative') }}</option></select>
              </div>
            </div>
            <div class="form-group"><label class="form-label">{{ t('oppFollowUp.content') }}</label><textarea class="form-input" v-model="fuForm.content" rows="3"></textarea></div>
            <div class="form-group"><label class="form-label">{{ t('oppFollowUp.nextStep') }}</label><input class="form-input" v-model="fuForm.nextAction" /></div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showFuModal = false">{{ t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="saveFollowUp" :disabled="!fuForm.content || fuSaving">{{ fuSaving ? t('common.saving') : t('common.save') }}</button>
          </div>
        </div>
      </div>

      <!-- Resource Modal -->
      <div v-if="showResModal" class="modal-overlay" @click.self="showResModal = false">
        <div class="modal" style="max-width:420px">
          <div class="modal-header"><h3>{{ resEditing ? t('common.edit') : t('oppResource.add') }}</h3><button class="btn-ghost btn-icon" @click="showResModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-group"><label class="form-label">{{ t('oppResource.type') }} *</label>
              <select class="form-input" v-model="resForm.resourceType">
                <option value="" disabled>{{ t('opportunity.detail.selectResType') }}</option>
                <option v-if="resForm.resourceType && !resourceTypeOptions.some(o => o.value === resForm.resourceType)" :value="resForm.resourceType">{{ resForm.resourceType }}</option>
                <option v-for="rt in resourceTypeOptions" :key="rt.value" :value="rt.value">{{ rt.label }}</option>
              </select>
            </div>
            <div class="form-group"><label class="form-label">{{ t('oppResource.hours') }}</label><input class="form-input" type="number" v-model.number="resForm.hours" /></div>
            <div class="form-group"><label class="form-label">{{ t('oppResource.resourceDesc') }}</label><textarea class="form-input" v-model="resForm.resourceDesc" rows="2"></textarea></div>
            <div class="form-group" v-if="resEditing"><label class="form-label">{{ t('oppResource.status') }}</label>
              <select class="form-input" v-model="resForm.status">
                <option value="requested">{{ t('opportunity.detail.resStatusRequested') }}</option>
                <option value="assigned">{{ t('opportunity.detail.resStatusAssigned') }}</option>
                <option value="released">{{ t('opportunity.detail.resStatusReleased') }}</option>
                <option value="pending">{{ t('oppResource.status_pending') }}</option>
                <option value="approved">{{ t('oppResource.status_approved') }}</option>
                <option value="rejected">{{ t('oppResource.status_rejected') }}</option>
              </select>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showResModal = false">{{ t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="saveResource" :disabled="!resForm.resourceType || resSaving">{{ resSaving ? t('common.saving') : t('common.save') }}</button>
          </div>
        </div>
      </div>

      <!-- Requirement Modal -->
      <div v-if="showReqModal" class="modal-overlay" @click.self="showReqModal = false">
        <div class="modal">
          <div class="modal-header"><h3>{{ reqEditing ? t('common.edit') : t('oppRequirement.add') }}</h3><button class="btn-ghost btn-icon" @click="showReqModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-group"><label class="form-label">{{ t('oppRequirement.name') }} *</label><input class="form-input" v-model="reqForm.title" /></div>
            <div class="form-group"><label class="form-label">{{ t('oppRequirement.description') }}</label><textarea class="form-input" v-model="reqForm.description" rows="2"></textarea></div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ t('oppRequirement.priority') }}</label>
                <select class="form-input" v-model="reqForm.priority"><option value="must">{{ t('oppRequirement.priority_must') }}</option><option value="should">{{ t('oppRequirement.priority_should') }}</option><option value="could">{{ t('oppRequirement.priority_could') }}</option><option value="wont">{{ t('oppRequirement.priority_wont') }}</option></select>
              </div>
              <div class="form-group"><label class="form-label">{{ t('oppRequirement.complexity') }}</label>
                <select class="form-input" v-model="reqForm.complexity"><option value="high">{{ t('oppRequirement.complexity_high') }}</option><option value="medium">{{ t('oppRequirement.complexity_medium') }}</option><option value="low">{{ t('oppRequirement.complexity_low') }}</option></select>
              </div>
            </div>
            <div class="form-group"><label class="form-label">{{ t('oppRequirement.status') }}</label>
              <select class="form-input" v-model="reqForm.status"><option value="draft">{{ t('oppRequirement.status_draft') }}</option><option value="confirmed">{{ t('oppRequirement.status_confirmed') }}</option><option value="implementing">{{ t('oppRequirement.status_implementing') }}</option><option value="delivered">{{ t('oppRequirement.status_delivered') }}</option></select>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showReqModal = false">{{ t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="saveRequirement" :disabled="!reqForm.title || reqSaving">{{ reqSaving ? t('common.saving') : t('common.save') }}</button>
          </div>
        </div>
      </div>

      <!-- Add Collaborator Modal -->
      <div v-if="showAddCollab" class="modal-overlay" @click.self="showAddCollab = false">
        <div class="modal" style="max-width:420px">
          <div class="modal-header"><h3>{{ t('oppCollaboration.add') }}</h3><button class="btn-ghost btn-icon" @click="showAddCollab = false">✕</button></div>
          <div class="modal-body">
            <div class="form-group"><label class="form-label">{{ t('oppCollaboration.userId') }}</label><input class="form-input" v-model="collabForm.userId" :placeholder="t('oppCollaboration.userIdPlaceholder')" /></div>
            <div class="form-group"><label class="form-label">{{ t('oppCollaboration.userName') }}</label><input class="form-input" v-model="collabForm.userName" /></div>
            <div class="form-group"><label class="form-label">{{ t('oppCollaboration.role') }}</label>
              <select class="form-input" v-model="collabForm.role"><option value="sales">{{ t('oppCollaboration.role_sales') }}</option><option value="presales">{{ t('oppCollaboration.role_presales') }}</option><option value="tech">{{ t('oppCollaboration.role_tech') }}</option><option value="delivery">{{ t('oppCollaboration.role_delivery') }}</option><option value="cs">{{ t('oppCollaboration.role_cs') }}</option></select>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showAddCollab = false">{{ t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="addCollaborator" :disabled="!collabForm.userId || collabSaving">{{ collabSaving ? t('common.saving') : t('common.save') }}</button>
          </div>
        </div>
      </div>

      <!-- Presales Task Modal -->
      <div v-if="showPsTaskModal" class="modal-overlay" @click.self="showPsTaskModal = false">
        <div class="modal" style="max-width:420px">
          <div class="modal-header"><h3>{{ psTaskEditing ? t('common.edit') : t('oppPresales.addTask') }}</h3><button class="btn-ghost btn-icon" @click="showPsTaskModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-group"><label class="form-label">{{ t('oppPresales.taskType') }} *</label>
              <select class="form-input" v-model="psTaskForm.taskType"><option value="solution">{{ t('opportunity.detail.taskTypeSolution') }}</option><option value="demo">{{ t('opportunity.detail.taskTypeDemo') }}</option><option value="poc">{{ t('opportunity.detail.taskTypePoc') }}</option><option value="bid">{{ t('opportunity.detail.taskTypeBid') }}</option><option value="tech">{{ t('opportunity.detail.taskTypeTech') }}</option><option value="other">{{ t('opportunity.detail.taskTypeOther') }}</option></select>
            </div>
            <div class="form-group"><label class="form-label">{{ t('oppPresales.taskTitle') }} *</label><input class="form-input" v-model="psTaskForm.title" /></div>
            <div class="form-group"><label class="form-label">{{ t('oppPresales.description') }}</label><textarea class="form-input" v-model="psTaskForm.description" rows="2"></textarea></div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ t('oppPresales.assigneeName') }}</label><input class="form-input" v-model="psTaskForm.assigneeName" /></div>
              <div class="form-group"><label class="form-label">{{ t('oppPresales.dueDate') }}</label><input class="form-input" type="date" v-model="psTaskForm.dueDate" /></div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ t('common.status') }}</label>
                <select class="form-input" v-model="psTaskForm.status"><option value="pending">{{ t('oppPresales.status_pending') }}</option><option value="in_progress">{{ t('oppPresales.status_in_progress') }}</option><option value="completed">{{ t('oppPresales.status_completed') }}</option></select>
              </div>
              <div class="form-group"><label class="form-label">{{ t('oppPresales.priority') }}</label>
                <select class="form-input" v-model="psTaskForm.priority"><option value="low">{{ t('oppPresales.priority_low') }}</option><option value="normal">{{ t('oppPresales.priority_normal') }}</option><option value="high">{{ t('oppPresales.priority_high') }}</option></select>
              </div>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showPsTaskModal = false">{{ t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="savePresalesTask" :disabled="!psTaskForm.title || psTaskSaving">{{ psTaskSaving ? t('common.saving') : t('common.save') }}</button>
          </div>
        </div>
      </div>

      <!-- Work Hour Modal -->
      <div v-if="showWhModal" class="modal-overlay" @click.self="showWhModal = false">
        <div class="modal" style="max-width:420px">
          <div class="modal-header"><h3>{{ whEditing ? t('common.edit') : t('oppPresales.addWorkHour') }}</h3><button class="btn-ghost btn-icon" @click="showWhModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-group"><label class="form-label">{{ t('oppPresales.userName') }} *</label><input class="form-input" v-model="whForm.userName" /></div>
            <div class="form-group"><label class="form-label">{{ t('oppPresales.workType') }} *</label>
              <select class="form-input" v-model="whForm.workType"><option value="solution">{{ t('opportunity.detail.workTypeSolution') }}</option><option value="demo">{{ t('opportunity.detail.workTypeDemo') }}</option><option value="poc">{{ t('opportunity.detail.workTypePoc') }}</option><option value="bid">{{ t('opportunity.detail.workTypeBid') }}</option><option value="meeting">{{ t('opportunity.detail.workTypeMeeting') }}</option><option value="other">{{ t('opportunity.detail.workTypeOther') }}</option></select>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ t('oppPresales.hours') }}</label><input class="form-input" type="number" min="0" step="0.5" v-model.number="whForm.hours" /></div>
              <div class="form-group"><label class="form-label">{{ t('oppPresales.workDate') }}</label><input class="form-input" type="date" v-model="whForm.workDate" /></div>
            </div>
            <div class="form-group"><label class="form-label">{{ t('oppPresales.description') }}</label><textarea class="form-input" v-model="whForm.description" rows="2"></textarea></div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showWhModal = false">{{ t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="saveWorkHour" :disabled="!whForm.userName || whSaving">{{ whSaving ? t('common.saving') : t('common.save') }}</button>
          </div>
        </div>
      </div>

      <!-- Cost Modal -->
      <div v-if="showCostModal" class="modal-overlay" @click.self="showCostModal = false">
        <div class="modal">
          <div class="modal-header"><h3>{{ costEditing ? t('common.edit') : t('oppCost.add') }}</h3><button class="btn-ghost btn-icon" @click="showCostModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-row-3">
              <div class="form-group"><label class="form-label">{{ t('oppCost.labor') }}</label><input class="form-input" type="number" v-model.number="costForm.laborCost" /></div>
              <div class="form-group"><label class="form-label">{{ t('oppCost.hardware') }}</label><input class="form-input" type="number" v-model.number="costForm.hardwareCost" /></div>
              <div class="form-group"><label class="form-label">{{ t('oppCost.software') }}</label><input class="form-input" type="number" v-model.number="costForm.softwareCost" /></div>
            </div>
            <div class="form-row-3">
              <div class="form-group"><label class="form-label">{{ t('oppCost.outsourcing') }}</label><input class="form-input" type="number" v-model.number="costForm.outsourcing" /></div>
              <div class="form-group"><label class="form-label">{{ t('oppCost.travel') }}</label><input class="form-input" type="number" v-model.number="costForm.travelCost" /></div>
              <div class="form-group"><label class="form-label">{{ t('oppCost.management') }}</label><input class="form-input" type="number" v-model.number="costForm.managementCost" /></div>
            </div>
            <div class="form-row-3">
              <div class="form-group"><label class="form-label">{{ t('oppCost.riskReserve') }}</label><input class="form-input" type="number" v-model.number="costForm.riskReserve" /></div>
              <div class="form-group"><label class="form-label">{{ t('oppCost.profitRate') }} (%)</label><input class="form-input" type="number" v-model.number="costForm.profitRate" /></div>
              <div class="form-group"><label class="form-label">{{ t('oppCost.total') }}</label><div style="font-weight:700;font-size:16px;padding:8px 0">¥{{ costTotal.toLocaleString() }}</div></div>
            </div>
            <div class="form-group"><label class="form-label">{{ t('oppCost.note') }}</label><textarea class="form-input" v-model="costForm.note" rows="2"></textarea></div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showCostModal = false">{{ t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="saveCost" :disabled="costSaving">{{ costSaving ? t('common.saving') : t('common.save') }}</button>
          </div>
        </div>
      </div>

      <!-- Negotiation Modal -->
      <div v-if="showNegModal" class="modal-overlay" @click.self="showNegModal = false">
        <div class="modal">
          <div class="modal-header"><h3>{{ negEditing ? t('common.edit') : t('oppNegotiation.add') }}</h3><button class="btn-ghost btn-icon" @click="showNegModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ t('oppNegotiation.round') }}</label><input class="form-input" type="number" min="1" v-model.number="negForm.round" /></div>
              <div class="form-group"><label class="form-label">{{ t('oppNegotiation.topic') }}</label><input class="form-input" v-model="negForm.topic" /></div>
            </div>
            <div class="form-group"><label class="form-label">{{ t('oppNegotiation.content') }}</label><textarea class="form-input" v-model="negForm.content" rows="3"></textarea></div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ t('oppNegotiation.consensus') }}</label><textarea class="form-input" v-model="negForm.consensus" rows="2"></textarea></div>
              <div class="form-group"><label class="form-label">{{ t('oppNegotiation.disagreement') }}</label><textarea class="form-input" v-model="negForm.disagreement" rows="2"></textarea></div>
            </div>
            <div class="form-row-3">
              <div class="form-group"><label class="form-label">{{ t('oppNegotiation.concession') }}</label><input class="form-input" type="number" v-model.number="negForm.concession" /></div>
              <div class="form-group"><label class="form-label">{{ t('oppNegotiation.concessionType') }}</label>
                <select class="form-input" v-model="negForm.concessionType"><option value="price">{{ t('opportunity.detail.negTypePrice') }}</option><option value="term">{{ t('opportunity.detail.negTypeTerm') }}</option><option value="service">{{ t('opportunity.detail.negTypeService') }}</option><option value="other">{{ t('opportunity.detail.negTypeOther') }}</option></select>
              </div>
              <div class="form-group"><label class="form-label">{{ t('oppNegotiation.status') }}</label>
                <select class="form-input" v-model="negForm.status"><option value="ongoing">{{ t('oppNegotiation.status_ongoing') }}</option><option value="reached">{{ t('oppNegotiation.status_reached') }}</option><option value="broken">{{ t('oppNegotiation.status_broken') }}</option></select>
              </div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ t('oppNegotiation.participants') }}</label><input class="form-input" v-model="negForm.participants" /></div>
              <div class="form-group"><label class="form-label">{{ t('oppNegotiation.nextRound') }}</label><input class="form-input" type="datetime-local" v-model="negForm.nextRoundTime" /></div>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showNegModal = false">{{ t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="saveNegotiation" :disabled="negSaving">{{ negSaving ? t('common.saving') : t('common.save') }}</button>
          </div>
        </div>
      </div>

      <!-- Action Task Modal (#111) -->
      <div v-if="showTaskModal" class="modal-overlay" @click.self="showTaskModal = false">
        <div class="modal" style="max-width:480px">
          <div class="modal-header"><h3>{{ t('opportunity.detail.newTask') }}</h3><button class="btn-ghost btn-icon" @click="showTaskModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-group"><label class="form-label">{{ t('opportunity.detail.taskTitleLabel') }}</label><input class="form-input" v-model="taskForm.title" :placeholder="t('opportunity.detail.taskTitlePlaceholder')" /></div>
            <div class="form-group"><label class="form-label">{{ t('opportunity.detail.taskDesc') }}</label><textarea class="form-input" v-model="taskForm.description" rows="2" :placeholder="t('opportunity.detail.taskDescPlaceholder')"></textarea></div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ t('opportunity.detail.assignee') }}</label>
                <select class="form-input" v-model="taskForm.assigneeId">
                  <option value="">{{ t('opportunity.detail.selectAssignee') }}</option>
                  <option v-for="u in usersList" :key="u.id" :value="u.id">{{ u.name }}</option>
                </select>
              </div>
              <div class="form-group"><label class="form-label">{{ t('opportunity.detail.dueDate') }}</label><input class="form-input" type="date" v-model="taskForm.dueDate" /></div>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showTaskModal = false">{{ t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="saveTask" :disabled="!taskForm.title || taskSaving">{{ taskSaving ? t('common.saving') : t('common.save') }}</button>
          </div>
        </div>
      </div>

      <!-- Complete Task Modal (#111) -->
      <div v-if="showCompleteTaskModal" class="modal-overlay" @click.self="showCompleteTaskModal = false">
        <div class="modal" style="max-width:440px">
          <div class="modal-header"><h3>{{ t('opportunity.detail.completeTask') }}</h3><button class="btn-ghost btn-icon" @click="showCompleteTaskModal = false">✕</button></div>
          <div class="modal-body">
            <p class="ptask-complete-name">{{ completingTask?.title }}</p>
            <div class="form-group"><label class="form-label">{{ t('opportunity.detail.completeResult') }}</label><textarea class="form-input" v-model="completeResult" rows="3" :placeholder="t('opportunity.detail.completeResultPlaceholder')"></textarea></div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showCompleteTaskModal = false">{{ t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="submitCompleteTask" :disabled="completeSaving">{{ completeSaving ? '...' : t('opportunity.detail.confirmComplete') }}</button>
          </div>
        </div>
      </div>

      <!-- Assign Resource Modal (#117/#118) -->
      <div v-if="showAssignResModal" class="modal-overlay" @click.self="showAssignResModal = false">
        <div class="modal" style="max-width:440px">
          <div class="modal-header"><h3>{{ t('opportunity.detail.assignResource') }}</h3><button class="btn-ghost btn-icon" @click="showAssignResModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-group"><label class="form-label">{{ t('opportunity.detail.assigneeRequired') }}</label>
              <select class="form-input" v-model="assignResForm.assigneeId">
                <option value="">{{ t('opportunity.detail.selectAssignee') }}</option>
                <option v-for="u in usersList" :key="u.id" :value="u.id">{{ u.name }}</option>
              </select>
            </div>
            <div class="form-group"><label class="form-label">{{ t('opportunity.detail.briefing') }}</label><textarea class="form-input" v-model="assignResForm.briefing" rows="3" :placeholder="t('opportunity.detail.briefingPlaceholder')"></textarea></div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showAssignResModal = false">{{ t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="submitAssignRes" :disabled="!assignResForm.assigneeId || assignResSaving">{{ assignResSaving ? t('common.saving') : t('opportunity.detail.confirmAssign') }}</button>
          </div>
        </div>
      </div>

      <!-- Release Resource Modal (#117/#118) -->
      <div v-if="showReleaseResModal" class="modal-overlay" @click.self="showReleaseResModal = false">
        <div class="modal" style="max-width:440px">
          <div class="modal-header"><h3>{{ t('opportunity.detail.releaseResource') }}</h3><button class="btn-ghost btn-icon" @click="showReleaseResModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-group"><label class="form-label">{{ t('opportunity.detail.outcome') }}</label><textarea class="form-input" v-model="releaseOutcome" rows="3" :placeholder="t('opportunity.detail.outcomePlaceholder')"></textarea></div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showReleaseResModal = false">{{ t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="submitReleaseRes" :disabled="releaseResSaving">{{ releaseResSaving ? t('common.saving') : t('opportunity.detail.confirmRelease') }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- Delete Confirm Dialog -->
    <ConfirmDialog
      :visible="showDeleteConfirm"
      :title="t('common.delete')"
      :message="t('message.deleteConfirm') + ' 「' + (opp?.name || '') + '」?'"
      :confirm-text="t('common.confirm')"
      :cancel-text="t('common.cancel')"
      variant="danger"
      @confirm="confirmDelete"
      @cancel="showDeleteConfirm = false"
    />
  </div>

  <!-- P2：未找到态（原永久 LoadingSpinner） -->
  <div v-else class="page-view od-notfound" style="text-align:center;padding:80px">
    <template v-if="notFound">
      <h2 style="margin:0 0 8px;font-size:18px;color:var(--ink,#1c1f27)">{{ t('opportunity.detail.customerNotFound') }}</h2>
      <p style="margin:0 0 20px;font-size:13px;color:var(--text-2,#5c6270)">{{ t('opportunity.detail.customerDeletedMsg') }}</p>
      <button class="btn btn-primary" @click="router.push('/opportunities')">{{ t('opportunity.detail.backToOppList') }}</button>
    </template>
    <LoadingSpinner v-else :text="t('common.loading')" />
  </div>
</template>

<script setup>
import { ref, computed, reactive, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useDataStore } from '@/stores/data'
import { api } from '@/stores/app'
import { useToast } from '@/composables/useToast'
import { useOpportunityStages } from '@/composables/useOpportunityStages'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import EmptyState from '@/components/common/EmptyState.vue'
import StatusBadge from '@/components/common/StatusBadge.vue'
import ConfirmDialog from '@/components/common/ConfirmDialog.vue'
import PageHeader from '@/components/common/PageHeader.vue'

const { t } = useI18n()
const route = useRoute()
const router = useRouter()
const dataStore = useDataStore()
const toast = useToast()
const { stages: allStages, getStage, getStageLabel, getStageColor, isTerminalStage, canTransition } = useOpportunityStages()

// ── Active Stages (non-terminal for pipeline display) ──
const activeStages = computed(() => allStages.value.filter(s => !s.isTerminal))

// ── 阶段步进条:非终态阶段按 sort 排列 + 若已进入终态则附在末尾 ──
const stepperStages = computed(() => {
  const current = opp.value?.stage
  const list = [...activeStages.value].sort((a, b) => (a.sort || 0) - (b.sort || 0))
  if (current && isTerminalStage(current)) {
    const ts = getStage(current)
    if (ts && !list.some(s => s.key === current)) list.push(ts)
  }
  const currentIdx = list.findIndex(s => s.key === current)
  return list.map((s, i) => ({ ...s, done: currentIdx >= 0 && i < currentIdx }))
})

// ── Tabs ──
const tabs = computed(() => [
  { key: 'overview', label: t('opportunity.tabs.overview') },
  { key: 'bant', label: t('opportunity.tabs.bant') },
  { key: 'score', label: t('opportunity.tabs.score') },
  { key: 'value', label: t('opportunity.tabs.value') },
  { key: 'competitors', label: t('opportunity.tabs.competitors') },
  { key: 'battle', label: t('opportunity.tabs.battle') },
  { key: 'team', label: t('opportunity.tabs.team') },
  { key: 'history', label: t('opportunity.tabs.history') },
  { key: 'followups', label: t('opportunity.tabs.followups') },
  { key: 'tasks', label: t('opportunity.tabs.tasks') },
  { key: 'resources', label: t('opportunity.tabs.resources') },
  { key: 'requirements', label: t('opportunity.tabs.requirements') },
  { key: 'quotations', label: t('opportunity.tabs.quotations') },
  { key: 'presales', label: t('opportunity.tabs.presales') },
  { key: 'cost', label: t('opportunity.tabs.cost') },
  { key: 'negotiation', label: t('opportunity.tabs.negotiation') },
  { key: 'prediction', label: t('opportunity.tabs.prediction') },
  { key: 'close', label: t('opportunity.tabs.close') },
])

// 18 个 Tab 按业务语义分组,降低导航认知负担
const tabGroups = computed(() => [
  { title: t('opportunity.detail.tabGroupEval'), items: tabs.value.filter(x => ['overview', 'bant', 'score', 'value', 'competitors', 'battle'].includes(x.key)) },
  { title: t('opportunity.detail.tabGroupCollab'), items: tabs.value.filter(x => ['team', 'tasks', 'resources', 'requirements'].includes(x.key)) },
  { title: t('opportunity.detail.tabGroupProcess'), items: tabs.value.filter(x => ['history', 'followups'].includes(x.key)) },
  { title: t('opportunity.detail.tabGroupQuote'), items: tabs.value.filter(x => ['quotations', 'presales', 'cost', 'negotiation'].includes(x.key)) },
  { title: t('opportunity.detail.tabGroupForecast'), items: tabs.value.filter(x => ['prediction', 'close'].includes(x.key)) },
])

const activeTab = ref('overview')
const loadedTabs = ref(new Set(['overview']))
// P2：Tab 加载失败标记（原 10 处空 catch 静默吞错），由 switchTab 统一提示
const tabLoadFailed = ref(false)

// ── Core ──
const notFound = ref(false)
const opp = computed(() => dataStore.opportunities.find(o => o.id === route.params.id))
const oppId = computed(() => route.params.id)
const stageLabel = computed(() => getStageLabel(opp.value?.stage) || opp.value?.stage)
const stageColor = computed(() => getStageColor(opp.value?.stage) || '#6b7280')

// ── 阶段停留预警（#108） ──
const stallAlertLabel = computed(() => {
  const map = { yellow: t('opportunity.detail.stallYellow'), orange: t('opportunity.detail.stallOrange'), red: t('opportunity.detail.stallRed') }
  const level = opp.value?.stallAlertLevel
  return (level && level !== 'none' && map[level]) ? map[level] : ''
})
const stageIdx = computed(() => activeStages.value.findIndex(s => s.key === opp.value?.stage))
const weightedAmount = computed(() => (opp.value?.amount || 0) * ((opp.value?.winRateManual || opp.value?.winRateSys || opp.value?.probability || 0)) / 100)

// ── 赢率因子明细（阶段4赢率引擎） ──
const showWinFactors = ref(false)
const winFactors = ref([])
async function loadWinFactors() {
  showWinFactors.value = true
  winFactors.value = []
  try {
    const res = await api.get(`/opportunities/${oppId.value}/win-rate`)
    winFactors.value = res.data?.data?.factors || []
  } catch (e) { toast.error(t('opportunity.detail.loadWinFactorFailed')) }
}

const canAdvance = computed(() => {
  if (!opp.value) return false
  const idx = activeStages.value.findIndex(s => s.key === opp.value.stage)
  if (idx < 0 || idx >= activeStages.value.length - 1) return false
  const next = activeStages.value[idx + 1]
  return canTransition(opp.value.stage, next.key)
})

const relatedContracts = computed(() => dataStore.contracts.filter(c => c.customerId === opp.value?.customerId))
const relatedQuotations = computed(() => dataStore.quotations.filter(q => q.oppId === opp.value?.id || String(q.oppId) === String(opp.value?.id)))

function getCustomerName(id) { const c = dataStore.getCustomerById(id); return c ? c.name : '—' }

// ── Tab Switching ──
async function switchTab(key) {
  activeTab.value = key
  if (loadedTabs.value.has(key)) return
  loadedTabs.value.add(key)
  tabLoadFailed.value = false
  try {
    switch (key) {
      case 'bant': await loadBANT(); break
      case 'score': await loadScores(); break
      case 'value': prepareValueForm(); break
      case 'competitors': await loadCompetitors(); break
      case 'battle': await loadBattleMap(); break
      case 'team': await loadCollaborators(); break
      case 'history': await loadHistory(); break
      case 'followups': await loadFollowUps(); break
      case 'tasks': await loadActionTasks(); break
      case 'resources': await loadResources(); break
      case 'requirements': await loadRequirements(); break
      case 'quotations': await loadQuotations(); break
      case 'presales': await loadPresales(); break
      case 'cost': await loadCosts(); break
      case 'negotiation': await loadNegotiations(); break
      case 'prediction': await loadPrediction(); break
      case 'close': await loadClose(); break
    }
  } catch (e) {
    console.error(`Failed to load tab ${key}:`, e)
    toast.error(t('opportunity.detail.tabLoadFailed', { key }))
    return
  }
  // P2：加载器内部失败（已标记）统一提示，替代原静默吞错
  if (tabLoadFailed.value) {
    toast.error(t('opportunity.detail.tabLoadFailedGeneric'))
  }
}

// ── Tab Data ──
const bantLoading = ref(false), bantData = ref(null), bantForm = reactive({ budgetScore: 3, authorityScore: 3, needScore: 3, timelineScore: 3 }), bantSaving = ref(false)
const bantTotal = computed(() => bantData.value ? bantData.value.budgetScore + bantData.value.authorityScore + bantData.value.needScore + bantData.value.timelineScore : 0)

async function loadBANT() { bantLoading.value = true; try { bantData.value = await dataStore.fetchBANT(oppId.value); if (bantData.value) Object.assign(bantForm, { budgetScore: bantData.value.budgetScore, authorityScore: bantData.value.authorityScore, needScore: bantData.value.needScore, timelineScore: bantData.value.timelineScore }) } catch(e){ tabLoadFailed.value = true } finally { bantLoading.value = false } }
async function saveBANT() { bantSaving.value = true; try { bantData.value = await dataStore.createBANT(oppId.value, { ...bantForm }); toast.success(t('message.updateSuccess')) } catch(e){ toast.error(t('opportunity.detail.saveFailed')) } finally { bantSaving.value = false } }

const scoreLoading = ref(false), scoreData = ref(null), scoreSaving = ref(false)
const scoreDims = [{ key: 'customerValue', weight: 20 }, { key: 'amountScore', weight: 20 }, { key: 'competition', weight: 15 }, { key: 'solutionMatch', weight: 15 }, { key: 'feasibility', weight: 15 }, { key: 'paymentRisk', weight: 15 }]
const scoreForm = reactive({ customerValue: 5, amountScore: 5, competition: 5, solutionMatch: 5, feasibility: 5, paymentRisk: 5 })
const scoreTotal = computed(() => {
  if (!scoreData.value) return 0
  return scoreDims.reduce((sum, d) => sum + (scoreData.value[d.key] || 0) * d.weight / 10, 0).toFixed(0)
})
const scoreGrade = computed(() => {
  const s = parseInt(scoreTotal.value) || 0
  if (s >= 80) return 'a'; if (s >= 60) return 'b'; if (s >= 40) return 'c'; return 'd'
})

async function loadScores() { scoreLoading.value = true; try { scoreData.value = await dataStore.fetchScores(oppId.value); if (scoreData.value) Object.keys(scoreForm).forEach(k => scoreForm[k] = scoreData.value[k] || 5) } catch(e){ tabLoadFailed.value = true } finally { scoreLoading.value = false } }
async function saveScore() { scoreSaving.value = true; try { scoreData.value = await dataStore.createScore(oppId.value, { ...scoreForm }); toast.success(t('message.updateSuccess')) } catch(e){ toast.error(t('opportunity.detail.saveFailed')) } finally { scoreSaving.value = false } }

// ── 价值评估（#103） ──
const valSaving = ref(false)
const valForm = reactive({ estGrossMargin: 0, strategicValue: '', derivativeValue: '' })

function prepareValueForm() {
  const o = opp.value
  valForm.estGrossMargin = o?.estGrossMargin ?? 0
  valForm.strategicValue = o?.strategicValue || ''
  valForm.derivativeValue = o?.derivativeValue || ''
}
function valRatingLabel(r) { return { high: t('opportunity.detail.valHigh'), mid: t('opportunity.detail.valMid'), low: t('opportunity.detail.valLow') }[r] || t('opportunity.detail.valUnrated') }
async function saveValueAssessment() {
  valSaving.value = true
  try {
    // store 内部保存后会刷新 opportunities，本地 opp 随之更新
    await dataStore.saveOpportunityValueAssessment(oppId.value, {
      estGrossMargin: Number(valForm.estGrossMargin || 0),
      strategicValue: valForm.strategicValue,
      derivativeValue: valForm.derivativeValue
    })
    toast.success(t('message.updateSuccess'))
  } catch(e) { toast.error(t('opportunity.detail.saveFailed')) } finally { valSaving.value = false }
}

const compLoading = ref(false), competitors = ref([]), showCompModal = ref(false), compEditing = ref(null), compSaving = ref(false)
const compForm = reactive({ competitorName: '', competitorProduct: '', ourAdvantage: '', ourDisadvantage: '', priceLevel: 'mid', ourStanding: 'medium', winRate: 0, strategy: '', status: 'active' })

async function loadCompetitors() { compLoading.value = true; try { competitors.value = await dataStore.fetchCompetitors(oppId.value) || [] } catch(e){ tabLoadFailed.value = true } finally { compLoading.value = false } }
function openCompetitor(c) {
  if (c) { compEditing.value = c.id; Object.assign(compForm, { competitorName: c.competitorName, competitorProduct: c.competitorProduct||'', ourAdvantage: c.ourAdvantage||'', ourDisadvantage: c.ourDisadvantage||'', priceLevel: c.priceLevel||'mid', ourStanding: c.ourStanding||'medium', winRate: c.winRate||0, strategy: c.strategy||'', status: c.status||'active' }) }
  else { compEditing.value = null; Object.assign(compForm, { competitorName: '', competitorProduct: '', ourAdvantage: '', ourDisadvantage: '', priceLevel: 'mid', ourStanding: 'medium', winRate: 0, strategy: '', status: 'active' }) }
  showCompModal.value = true
}
async function saveCompetitor() {
  compSaving.value = true
  try {
    if (compEditing.value) { await dataStore.updateCompetitor(oppId.value, compEditing.value, { ...compForm }) }
    else { await dataStore.createCompetitor(oppId.value, { ...compForm }) }
    showCompModal.value = false; await loadCompetitors(); toast.success(t('message.updateSuccess'))
  } catch(e){ toast.error(t('opportunity.detail.saveFailed')) } finally { compSaving.value = false }
}
async function deleteCompetitor(id) {
  if (!confirm(t('message.deleteConfirm'))) return
  try { await dataStore.deleteCompetitor(oppId.value, id); await loadCompetitors(); toast.success(t('message.deleteSuccess')) } catch(e){ toast.error(t('opportunity.detail.deleteFailed')) }
}

// ── 作战地图（#121） ──
const battleLoading = ref(false), battleData = ref(null)
const battleStrategyForm = ref(''), battleStrategySaving = ref(false)
const battleContacts = computed(() => battleData.value?.contacts || [])

async function loadBattleMap() {
  battleLoading.value = true
  try {
    battleData.value = await dataStore.fetchBattleMap(oppId.value)
    battleStrategyForm.value = battleData.value?.battleStrategy || ''
  } catch(e) { console.error('Failed to load battle map:', e) }
  finally { battleLoading.value = false }
}
function blindRoleLabel(r) { return { EB: t('opportunity.detail.roleEB'), TB: t('opportunity.detail.roleTB'), UB: t('opportunity.detail.roleUB') }[r] || r }
function contactRoles(ct) { return (ct.roles && ct.roles.length) ? ct.roles : (ct.role ? [ct.role] : []) }
function battleRoleLabel(r) { return { EB: t('opportunity.detail.roleEB'), TB: t('opportunity.detail.roleTB'), UB: t('opportunity.detail.roleUB'), influencer: t('opportunity.detail.roleInfluencer'), gatekeeper: t('opportunity.detail.roleGatekeeper'), coach: t('opportunity.detail.roleCoach') }[r] || r }
function stanceLabel(s) { return { support: t('opportunity.detail.stanceSupport'), neutral: t('opportunity.detail.stanceNeutral'), oppose: t('opportunity.detail.stanceOppose'), unknown: t('opportunity.detail.stanceUnknown') }[s] || t('opportunity.detail.stanceUnknown') }
function relationTypeLabel(rt) { return { superior: t('opportunity.detail.relSuperior'), subordinate: t('opportunity.detail.relSubordinate'), colleague: t('opportunity.detail.relColleague'), opposed: t('opportunity.detail.relOpposed'), relative: t('opportunity.detail.relRelative') }[rt] || rt }
function standingLabel(s) { return { strong: t('opportunity.detail.standingStrong'), medium: t('opportunity.detail.standingMedium'), weak: t('opportunity.detail.standingWeak'), unknown: t('opportunity.detail.standingUnknown') }[s] || s || t('opportunity.detail.standingUnknown') }

// 关系深度修改 → 同步写回客户联系人（沿用 store 的 updateCustomer）
async function changeRelationDepth(contact, depth) {
  const cust = dataStore.customers.find(c => c.id === opp.value?.customerId)
  if (!cust) { toast.error(t('opportunity.detail.customerNotFoundForOpp')); return }
  try {
    const newContacts = (cust.contacts || []).map(c => c.id === contact.id ? { ...c, relationDepth: depth } : c)
    await dataStore.updateCustomer(cust.id, { contacts: newContacts })
    await loadBattleMap()
    toast.success(t('message.updateSuccess'))
  } catch(e) { toast.error(t('opportunity.detail.updateFailed')) }
}

// 竞品覆盖联系人编辑（prompt 输入逗号分隔名单）
async function editCoveredContacts(comp) {
  const input = prompt(t('opportunity.detail.coveredContactsPrompt'), (comp.coveredContacts || []).join('，'))
  if (input === null) return
  const names = input.split(/[,，、]/).map(s => s.trim()).filter(Boolean)
  try {
    await dataStore.updateCompetitor(oppId.value, comp.id, { coveredContacts: names })
    await loadBattleMap()
    toast.success(t('message.updateSuccess'))
  } catch(e) { toast.error(t('opportunity.detail.saveFailed')) }
}

async function saveBattleStrategy() {
  battleStrategySaving.value = true
  try {
    await dataStore.updateBattleMap(oppId.value, { battleStrategy: battleStrategyForm.value })
    toast.success(t('message.updateSuccess'))
  } catch(e) { toast.error(t('opportunity.detail.saveFailed')) }
  finally { battleStrategySaving.value = false }
}

const collabLoading = ref(false), collaborators = ref([]), showAddCollab = ref(false), collabSaving = ref(false)
const collabForm = reactive({ userId: '', userName: '', role: 'sales' })

async function loadCollaborators() { collabLoading.value = true; try { collaborators.value = await dataStore.fetchCollaborators(oppId.value) || [] } catch(e){ tabLoadFailed.value = true } finally { collabLoading.value = false } }
async function addCollaborator() {
  collabSaving.value = true
  try { await dataStore.addCollaborator(oppId.value, { ...collabForm }); showAddCollab.value = false; collabForm.userId = ''; collabForm.userName = ''; await loadCollaborators(); toast.success(t('message.createSuccess')) }
  catch(e){ toast.error(t('opportunity.detail.addFailed')) } finally { collabSaving.value = false }
}
async function removeCollaborator(id) {
  if (!confirm(t('message.deleteConfirm'))) return
  try { await dataStore.removeCollaborator(oppId.value, id); await loadCollaborators() } catch(e){ toast.error(t('opportunity.detail.removeFailed')) }
}

const histLoading = ref(false), history = ref([])
async function loadHistory() { histLoading.value = true; try { history.value = await dataStore.fetchStageHistory(oppId.value) || [] } catch(e){ tabLoadFailed.value = true } finally { histLoading.value = false } }

const fuLoading = ref(false), followUps = ref([]), showFuModal = ref(false), fuEditing = ref(null), fuSaving = ref(false)
const fuForm = reactive({ followType: '电话', content: '', nextAction: '', sentiment: 'neutral' })

// Keep persisted follow-up types unchanged; translate only their display labels.
function followTypeLabel(value) {
  return {
    '电话': t('opportunity.detail.followTypePhone'),
    '邮件': t('opportunity.detail.followTypeEmail'),
    '微信': t('opportunity.detail.followTypeWechat'),
    '拜访': t('opportunity.detail.followTypeVisit'),
  }[value] || value
}

async function loadFollowUps() { fuLoading.value = true; try { followUps.value = await dataStore.fetchOppFollowUps(oppId.value) || [] } catch(e){ tabLoadFailed.value = true } finally { fuLoading.value = false } }
function openFollowUp(fu) {
  if (fu) { fuEditing.value = fu.id; Object.assign(fuForm, { followType: fu.followType||'电话', content: fu.content||'', nextAction: fu.nextAction||'', sentiment: fu.sentiment||'neutral' }) }
  else { fuEditing.value = null; Object.assign(fuForm, { followType: '电话', content: '', nextAction: '', sentiment: 'neutral' }) }
  showFuModal.value = true
}
async function saveFollowUp() {
  fuSaving.value = true
  try {
    if (fuEditing.value) { await dataStore.updateOppFollowUp(oppId.value, fuEditing.value, { ...fuForm }) }
    else { await dataStore.createOppFollowUp(oppId.value, { ...fuForm }) }
    showFuModal.value = false; await loadFollowUps(); toast.success(t('message.updateSuccess'))
  } catch(e){ toast.error(t('opportunity.detail.saveFailed')) } finally { fuSaving.value = false }
}
async function deleteOppFollowUp(id) {
  if (!confirm(t('message.deleteConfirm'))) return
  try { await dataStore.deleteOppFollowUp(oppId.value, id); await loadFollowUps(); toast.success(t('message.deleteSuccess')) } catch(e){ toast.error(t('opportunity.detail.deleteFailed')) }
}

// ── 行动任务（#111） ──
const ptaskLoading = ref(false), actionTasks = ref([]), usersList = ref([])
const showTaskModal = ref(false), taskSaving = ref(false)
const taskForm = reactive({ title: '', description: '', assigneeId: '', dueDate: '' })
const showCompleteTaskModal = ref(false), completingTask = ref(null), completeResult = ref(''), completeSaving = ref(false)

async function ensureUsers() {
  if (!usersList.value.length) {
    try {
      usersList.value = await dataStore.fetchUsers() || []
    } catch (e) {
      console.warn(t('opportunity.detail.userNameLoadFailed'), e)
    }
  }
}
async function loadActionTasks() {
  ptaskLoading.value = true
  try {
    actionTasks.value = await dataStore.fetchActionTasks({ opportunityId: oppId.value }) || []
    await ensureUsers()
  } catch(e) { console.error('Failed to load action tasks:', e) }
  finally { ptaskLoading.value = false }
}
function ptaskStatusLabel(s) { return { open: t('opportunity.detail.taskStatusOpen'), in_progress: t('opportunity.detail.taskStatusInProgress'), done: t('opportunity.detail.taskStatusDone'), cancelled: t('opportunity.detail.taskStatusCancelled') }[s] || s }
function openTaskModal() {
  Object.assign(taskForm, { title: '', description: '', assigneeId: '', dueDate: '' })
  showTaskModal.value = true
}
async function saveTask() {
  if (!taskForm.title) return
  taskSaving.value = true
  try {
    const u = usersList.value.find(x => x.id === taskForm.assigneeId)
    await dataStore.createActionTask({
      title: taskForm.title,
      description: taskForm.description,
      opportunityId: oppId.value,
      customerId: opp.value?.customerId || '',
      assigneeId: taskForm.assigneeId || '',
      assigneeName: u?.name || '',
      dueDate: taskForm.dueDate || '',
      source: 'follow_up'
    })
    showTaskModal.value = false
    await loadActionTasks()
    toast.success(t('message.createSuccess'))
  } catch(e) { toast.error(t('opportunity.detail.saveFailed')) } finally { taskSaving.value = false }
}
function openCompleteTask(task) {
  completingTask.value = task
  completeResult.value = ''
  showCompleteTaskModal.value = true
}
async function submitCompleteTask() {
  if (!completingTask.value) return
  completeSaving.value = true
  try {
    await dataStore.completeActionTask(completingTask.value.id, completeResult.value)
    showCompleteTaskModal.value = false
    await loadActionTasks()
    toast.success(t('message.updateSuccess'))
  } catch(e) { toast.error(t('opportunity.detail.operationFailed')) } finally { completeSaving.value = false }
}
async function deleteTask(task) {
  if (!confirm(t('message.deleteConfirm'))) return
  try { await dataStore.deleteActionTask(task.id); await loadActionTasks(); toast.success(t('message.deleteSuccess')) } catch(e) { toast.error(t('opportunity.detail.deleteFailed')) }
}

const resLoading = ref(false), resources = ref([]), showResModal = ref(false), resEditing = ref(null), resSaving = ref(false)
const resForm = reactive({ resourceType: '', hours: 1, resourceDesc: '', status: 'requested' })

async function loadResources() { resLoading.value = true; try { resources.value = await dataStore.fetchResources(oppId.value) || [] } catch(e){ tabLoadFailed.value = true } finally { resLoading.value = false } }
function openResource(r) {
  if (r) { resEditing.value = r.id; Object.assign(resForm, { resourceType: r.resourceType||'', hours: r.hours||1, resourceDesc: r.resourceDesc||'', status: r.status||'requested' }) }
  else { resEditing.value = null; Object.assign(resForm, { resourceType: '', hours: 1, resourceDesc: '', status: 'requested' }) }
  showResModal.value = true
}
async function saveResource() {
  resSaving.value = true
  try {
    if (resEditing.value) { await dataStore.updateResource(oppId.value, resEditing.value, { ...resForm }) }
    else { await dataStore.createResource(oppId.value, { ...resForm }) }
    showResModal.value = false; await loadResources(); toast.success(t('message.updateSuccess'))
  }
  catch(e){ toast.error(t('opportunity.detail.saveFailed')) } finally { resSaving.value = false }
}
async function deleteResource(id) {
  if (!confirm(t('message.deleteConfirm'))) return
  try { await dataStore.deleteResource(oppId.value, id); await loadResources() } catch(e){ toast.error(t('opportunity.detail.deleteFailed')) }
}

// ── 资源类型 / 状态流（#117/#118） ──
const resourceTypeOptions = computed(() => [
  { value: 'presales', label: t('opportunity.detail.resTypePresales') },
  { value: 'delivery', label: t('opportunity.detail.resTypeDelivery') },
  { value: 'poc', label: t('opportunity.detail.resTypePoc') },
  { value: 'expert', label: t('opportunity.detail.resTypeExpert') },
  { value: 'architect', label: t('opportunity.detail.resTypeArchitect') },
  { value: 'dba', label: t('opportunity.detail.resTypeDba') },
  { value: 'security', label: t('opportunity.detail.resTypeSecurity') },
  { value: 'performance', label: t('opportunity.detail.resTypePerformance') },
  { value: 'exec_support', label: t('opportunity.detail.resTypeExecSupport') },
  { value: 'other', label: t('opportunity.detail.resTypeOther') }
])
function resTypeLabel(v) { return resourceTypeOptions.value.find(o => o.value === v)?.label || v || '—' }
function resStatusLabel(s) {
  return { requested: t('opportunity.detail.resStatusRequested'), assigned: t('opportunity.detail.resStatusAssigned'), released: t('opportunity.detail.resStatusReleased'), pending: t('opportunity.detail.resStatusPending'), approved: t('opportunity.detail.resStatusAssignedOpt'), rejected: t('opportunity.detail.resStatusReleasedOpt') }[s] || s
}

const resExpanded = reactive({})
function toggleResDetail(id) { resExpanded[id] = !resExpanded[id] }

const showAssignResModal = ref(false), assignResTarget = ref(null), assignResSaving = ref(false)
const assignResForm = reactive({ assigneeId: '', briefing: '' })
const showReleaseResModal = ref(false), releaseResTarget = ref(null), releaseResSaving = ref(false)
const releaseOutcome = ref('')

async function openAssignRes(r) {
  assignResTarget.value = r
  assignResForm.assigneeId = ''
  assignResForm.briefing = ''
  await ensureUsers()
  showAssignResModal.value = true
}
async function submitAssignRes() {
  if (!assignResForm.assigneeId || !assignResTarget.value) return
  assignResSaving.value = true
  try {
    const u = usersList.value.find(x => x.id === assignResForm.assigneeId)
    await dataStore.assignOppResource(oppId.value, assignResTarget.value.id, {
      assigneeId: assignResForm.assigneeId,
      assigneeName: u?.name || '',
      briefing: assignResForm.briefing
    })
    showAssignResModal.value = false
    await loadResources()
    toast.success(t('message.updateSuccess'))
  } catch(e) { toast.error(e.response?.data?.message || t('opportunity.detail.assignFailed')) }
  finally { assignResSaving.value = false }
}
function openReleaseRes(r) {
  releaseResTarget.value = r
  releaseOutcome.value = ''
  showReleaseResModal.value = true
}
async function submitReleaseRes() {
  if (!releaseResTarget.value) return
  releaseResSaving.value = true
  try {
    await dataStore.releaseOppResource(oppId.value, releaseResTarget.value.id, { outcome: releaseOutcome.value })
    showReleaseResModal.value = false
    await loadResources()
    toast.success(t('message.updateSuccess'))
  } catch(e) { toast.error(t('opportunity.detail.releaseFailed')) }
  finally { releaseResSaving.value = false }
}

const reqLoading = ref(false), requirements = ref([]), showReqModal = ref(false), reqEditing = ref(null), reqSaving = ref(false)
const reqForm = reactive({ title: '', description: '', priority: 'should', complexity: 'medium', status: 'draft' })

async function loadRequirements() { reqLoading.value = true; try { requirements.value = await dataStore.fetchRequirements(oppId.value) || [] } catch(e){ tabLoadFailed.value = true } finally { reqLoading.value = false } }
function openRequirement(r) {
  if (r) { reqEditing.value = r.id; Object.assign(reqForm, { title: r.title, description: r.description||'', priority: r.priority||'should', complexity: r.complexity||'medium', status: r.status||'draft' }) }
  else { reqEditing.value = null; Object.assign(reqForm, { title: '', description: '', priority: 'should', complexity: 'medium', status: 'draft' }) }
  showReqModal.value = true
}
async function saveRequirement() {
  reqSaving.value = true
  try {
    if (reqEditing.value) { await dataStore.updateRequirement(oppId.value, reqEditing.value, { ...reqForm }) }
    else { await dataStore.createRequirement(oppId.value, { ...reqForm }) }
    showReqModal.value = false; await loadRequirements(); toast.success(t('message.updateSuccess'))
  } catch(e){ toast.error(t('opportunity.detail.saveFailed')) } finally { reqSaving.value = false }
}
async function deleteRequirement(id) {
  if (!confirm(t('message.deleteConfirm'))) return
  try { await dataStore.deleteRequirement(oppId.value, id); await loadRequirements() } catch(e){ toast.error(t('opportunity.detail.deleteFailed')) }
}
async function confirmBaseline() {
  if (!confirm(t('opportunity.detail.confirmBaselineMsg'))) return
  try {
    const res = await dataStore.confirmRequirementsBaseline(oppId.value)
    toast.success(t('opportunity.detail.baselineConfirmed', { count: res?.confirmed ?? 0 }))
    await loadRequirements()
  } catch(e) { toast.error(t('opportunity.detail.baselineConfirmFailed')) }
}

// ── #129 需求基线电子签确认（模拟渠道） ──
const showSignModal = ref(false)
const signRecords = ref([])

async function loadSignRecords() {
  try {
    const res = await api.get('/sign-records', { params: { resourceType: 'requirement_baseline', resourceId: oppId.value } })
    signRecords.value = res.data?.data || []
  } catch(e) { signRecords.value = [] }
}

async function openSignRecords() {
  await loadSignRecords()
  showSignModal.value = true
}

async function requestBaselineSign() {
  try {
    await api.post(`/opportunities/${oppId.value}/baseline-sign`)
    toast.success(t('opportunity.detail.signRequestSent'))
    await openSignRecords()
  } catch(e) { toast.error(e.response?.data?.message || t('opportunity.detail.signFailed')) }
}

async function completeSign(sr) {
  try {
    const res = await api.post(`/sign-records/${sr.id}/complete`, { signerName: '客户方代表' })
    toast.success(t('opportunity.detail.signComplete', { count: res.data?.data?.baselineConfirmed ?? 0 }))
    await loadSignRecords()
    await loadRequirements()
  } catch(e) { toast.error(e.response?.data?.message || t('opportunity.detail.signCompleteFailed')) }
}

const predLoading = ref(false), prediction = ref(null), predSaving = ref(false)
const predForm = reactive({ period: '', targetAmount: 0, achievedRate: 50 })

// ── Quotations & Negotiations ──
const qtnLoading = ref(false), quotations = ref([])
const negotiations = reactive({}), negLoading = reactive({})
const quotationStatusLabels = computed(() => ({
  draft: t('opportunity.detail.quotaStatusDraft'), submitted: t('opportunity.detail.quotaStatusSubmitted'), approved: t('opportunity.detail.quotaStatusApproved'), rejected: t('opportunity.detail.quotaStatusRejected'), expired: t('opportunity.detail.quotaStatusExpired')
}))

async function loadQuotations() {
  qtnLoading.value = true
  try {
    quotations.value = await dataStore.fetchQuotations({ oppId: oppId.value }) || []
  } catch(e) { console.error('Failed to load quotations:', e) }
  finally { qtnLoading.value = false }
}
async function toggleNegotiations(qtnId) {
  if (negotiations[qtnId]) { negotiations[qtnId] = null; return }
  negLoading[qtnId] = true
  try {
    const all = await dataStore.fetchNegotiations(oppId.value) || []
    negotiations[qtnId] = all.filter(n => n.quotationId === qtnId)
  } catch(e) { console.error('Failed to load negotiations:', e); negotiations[qtnId] = [] }
  finally { negLoading[qtnId] = false }
}

async function loadPrediction() { predLoading.value = true; try { prediction.value = await dataStore.fetchPredictions(oppId.value); if (prediction.value) Object.assign(predForm, { period: prediction.value.period||'', targetAmount: prediction.value.targetAmount||0, achievedRate: prediction.value.achievedRate||50 }) } catch(e){ tabLoadFailed.value = true } finally { predLoading.value = false } }
async function savePrediction() {
  predSaving.value = true
  try { prediction.value = await dataStore.createPrediction(oppId.value, { ...predForm, weightedAmount: predForm.targetAmount * predForm.achievedRate / 100 }); toast.success(t('message.updateSuccess')) }
  catch(e){ toast.error(t('opportunity.detail.saveFailed')) } finally { predSaving.value = false }
}

const closeLoading = ref(false), closeRecord = ref(null), closeSaving = ref(false)
const closeForm = reactive({ closeType: 'won', closeReason: '', wonCompetitorName: '', gapAnalysis: '', improvement: '', lessonsLearned: '' })

async function loadClose() { closeLoading.value = true; try { closeRecord.value = await dataStore.fetchCloseRecords(oppId.value) } catch(e){ tabLoadFailed.value = true } finally { closeLoading.value = false } }
async function saveCloseRecord() {
  closeSaving.value = true
  try { closeRecord.value = await dataStore.createCloseRecord(oppId.value, { ...closeForm }); toast.success(t('message.updateSuccess')) }
  catch(e){ toast.error(t('opportunity.detail.saveFailed')) } finally { closeSaving.value = false }
}

// ── Edit Modal ──
const showModal = ref(false), submitting = ref(false)

// ── Presales Tasks & Work Hours ──
const psLoading = ref(false), psTasks = ref([]), psHours = ref([])
const showPsTaskModal = ref(false), psTaskEditing = ref(null), psTaskSaving = ref(false)
const psTaskForm = reactive({ taskType: 'solution', title: '', description: '', assigneeName: '', dueDate: '', status: 'pending', priority: 'normal' })
const showWhModal = ref(false), whEditing = ref(null), whSaving = ref(false)
const whForm = reactive({ userName: '', workType: 'solution', hours: 0, workDate: '', description: '' })

function taskTypeLabel(value) {
  return {
    solution: t('opportunity.detail.taskTypeSolution'),
    demo: t('opportunity.detail.taskTypeDemo'),
    poc: t('opportunity.detail.taskTypePoc'),
    bid: t('opportunity.detail.taskTypeBid'),
    tech: t('opportunity.detail.taskTypeTech'),
    other: t('opportunity.detail.taskTypeOther'),
  }[value] || value
}
function workTypeLabel(value) {
  return {
    solution: t('opportunity.detail.workTypeSolution'),
    demo: t('opportunity.detail.workTypeDemo'),
    poc: t('opportunity.detail.workTypePoc'),
    bid: t('opportunity.detail.workTypeBid'),
    meeting: t('opportunity.detail.workTypeMeeting'),
    other: t('opportunity.detail.workTypeOther'),
  }[value] || value
}

async function loadPresales() {
  psLoading.value = true
  try {
    const [tasks, hours] = await Promise.all([
      dataStore.fetchPresalesTasks(oppId.value),
      dataStore.fetchWorkHours(oppId.value)
    ])
    psTasks.value = tasks || []
    psHours.value = hours || []
  } catch(e) { console.error('Failed to load presales:', e) }
  finally { psLoading.value = false }
}
function openPresalesTask(task) {
  if (task) { psTaskEditing.value = task.id; Object.assign(psTaskForm, { taskType: task.taskType||'solution', title: task.title||'', description: task.description||'', assigneeName: task.assigneeName||'', dueDate: task.dueDate||'', status: task.status||'pending', priority: task.priority||'normal' }) }
  else { psTaskEditing.value = null; Object.assign(psTaskForm, { taskType: 'solution', title: '', description: '', assigneeName: '', dueDate: '', status: 'pending', priority: 'normal' }) }
  showPsTaskModal.value = true
}
async function savePresalesTask() {
  psTaskSaving.value = true
  try {
    if (psTaskEditing.value) { await dataStore.updatePresalesTask(oppId.value, psTaskEditing.value, { ...psTaskForm }) }
    else { await dataStore.createPresalesTask(oppId.value, { ...psTaskForm }) }
    showPsTaskModal.value = false; await loadPresales(); toast.success(t('message.updateSuccess'))
  } catch(e){ toast.error(t('opportunity.detail.saveFailed')) } finally { psTaskSaving.value = false }
}
async function deletePresalesTask(id) {
  if (!confirm(t('message.deleteConfirm'))) return
  try { await dataStore.deletePresalesTask(oppId.value, id); await loadPresales() } catch(e){ toast.error(t('opportunity.detail.deleteFailed')) }
}
function openWorkHour(wh) {
  if (wh) { whEditing.value = wh.id; Object.assign(whForm, { userName: wh.userName||'', workType: wh.workType||'solution', hours: wh.hours||0, workDate: wh.workDate||'', description: wh.description||'' }) }
  else { whEditing.value = null; Object.assign(whForm, { userName: '', workType: 'solution', hours: 0, workDate: '', description: '' }) }
  showWhModal.value = true
}
async function saveWorkHour() {
  whSaving.value = true
  try {
    if (whEditing.value) { await dataStore.updateWorkHour(oppId.value, whEditing.value, { ...whForm }) }
    else { await dataStore.createWorkHour(oppId.value, { ...whForm }) }
    showWhModal.value = false; await loadPresales(); toast.success(t('message.updateSuccess'))
  } catch(e){ toast.error(t('opportunity.detail.saveFailed')) } finally { whSaving.value = false }
}
async function deleteWorkHour(id) {
  if (!confirm(t('message.deleteConfirm'))) return
  try { await dataStore.deleteWorkHour(oppId.value, id); await loadPresales() } catch(e){ toast.error(t('opportunity.detail.deleteFailed')) }
}

// ── Cost Estimations ──
const costLoading = ref(false), costs = ref([])
const showCostModal = ref(false), costEditing = ref(null), costSaving = ref(false)
const costForm = reactive({ laborCost: 0, hardwareCost: 0, softwareCost: 0, outsourcing: 0, travelCost: 0, managementCost: 0, riskReserve: 0, profitRate: 0, note: '' })
const costTotal = computed(() => {
  return (costForm.laborCost||0) + (costForm.hardwareCost||0) + (costForm.softwareCost||0) + (costForm.outsourcing||0) + (costForm.travelCost||0) + (costForm.managementCost||0) + (costForm.riskReserve||0)
})

async function loadCosts() {
  costLoading.value = true
  try { costs.value = await dataStore.fetchCostEstimations(oppId.value) || [] }
  catch(e) { console.error('Failed to load costs:', e) }
  finally { costLoading.value = false }
}
function openCost(c) {
  if (c) { costEditing.value = c.id; Object.assign(costForm, { laborCost: c.laborCost||0, hardwareCost: c.hardwareCost||0, softwareCost: c.softwareCost||0, outsourcing: c.outsourcing||0, travelCost: c.travelCost||0, managementCost: c.managementCost||0, riskReserve: c.riskReserve||0, profitRate: c.profitRate||0, note: c.note||'' }) }
  else { costEditing.value = null; Object.assign(costForm, { laborCost: 0, hardwareCost: 0, softwareCost: 0, outsourcing: 0, travelCost: 0, managementCost: 0, riskReserve: 0, profitRate: 0, note: '' }) }
  showCostModal.value = true
}
async function saveCost() {
  costSaving.value = true
  try {
    const payload = { ...costForm, totalCost: costTotal.value }
    if (costEditing.value) { await dataStore.updateCostEstimation(oppId.value, costEditing.value, payload) }
    else { await dataStore.createCostEstimation(oppId.value, payload) }
    showCostModal.value = false; await loadCosts(); toast.success(t('message.updateSuccess'))
  } catch(e){ toast.error(t('opportunity.detail.saveFailed')) } finally { costSaving.value = false }
}
async function deleteCost(id) {
  if (!confirm(t('message.deleteConfirm'))) return
  try { await dataStore.deleteCostEstimation(oppId.value, id); await loadCosts() } catch(e){ toast.error(t('opportunity.detail.deleteFailed')) }
}

// ── Negotiation Records (dedicated tab) ──
const negAllLoading = ref(false), negAll = ref([])
const showNegModal = ref(false), negEditing = ref(null), negSaving = ref(false)
const negForm = reactive({ round: 1, topic: '', content: '', consensus: '', disagreement: '', concession: 0, concessionType: 'price', participants: '', nextRoundTime: '', status: 'ongoing' })

function negTypeLabel(value) {
  return {
    price: t('opportunity.detail.negTypePrice'),
    term: t('opportunity.detail.negTypeTerm'),
    service: t('opportunity.detail.negTypeService'),
    other: t('opportunity.detail.negTypeOther'),
  }[value] || value
}

async function loadNegotiations() {
  negAllLoading.value = true
  try { negAll.value = await dataStore.fetchNegotiations(oppId.value) || [] }
  catch(e) { console.error('Failed to load negotiations:', e) }
  finally { negAllLoading.value = false }
}
function openNegotiation(neg) {
  if (neg) { negEditing.value = neg.id; Object.assign(negForm, { round: neg.round||1, topic: neg.topic||'', content: neg.content||'', consensus: neg.consensus||'', disagreement: neg.disagreement||'', concession: neg.concession||0, concessionType: neg.concessionType||'price', participants: neg.participants||'', nextRoundTime: neg.nextRoundTime||'', status: neg.status||'ongoing' }) }
  else { negEditing.value = null; Object.assign(negForm, { round: (negAll.value.length + 1), topic: '', content: '', consensus: '', disagreement: '', concession: 0, concessionType: 'price', participants: '', nextRoundTime: '', status: 'ongoing' }) }
  showNegModal.value = true
}
async function saveNegotiation() {
  negSaving.value = true
  try {
    if (negEditing.value) { await dataStore.updateNegotiation(oppId.value, negEditing.value, { ...negForm }) }
    else { await dataStore.createNegotiation(oppId.value, { ...negForm }) }
    showNegModal.value = false; await loadNegotiations(); toast.success(t('message.updateSuccess'))
  } catch(e){ toast.error(t('opportunity.detail.saveFailed')) } finally { negSaving.value = false }
}
async function removeNegotiation(neg) {
  if (!confirm(t('opportunity.detail.confirmDeleteNeg'))) return
  try {
    await dataStore.deleteNegotiation(oppId.value, neg.id)
    await loadNegotiations(); toast.success(t('message.updateSuccess'))
  } catch(e){ toast.error(t('opportunity.detail.deleteFailed')) }
}

// ── Edit Modal (original) ──
const form = reactive({ name: '', customerId: '', amount: 0, probability: 20, oppType: '', sourceChannel: '', needOverview: '', estimatedCloseDate: '', isKeyOpp: false, isSelectOpp: false, customerBudget: null, budgetSource: '', priceSensitivity: '' })
const productLinesStr = ref('')

function openEditModal() {
  const o = opp.value; if (!o) return
  form.name = o.name||''; form.customerId = o.customerId||''
  form.amount = o.amount||0; form.probability = o.probability||20
  form.oppType = o.oppType||''; form.sourceChannel = o.sourceChannel||''
  form.needOverview = o.needOverview||''; form.estimatedCloseDate = o.estimatedCloseDate||''
  form.isKeyOpp = !!o.isKeyOpp; form.isSelectOpp = !!o.isSelectOpp
  form.customerBudget = o.customerBudget ?? null; form.budgetSource = o.budgetSource||''; form.priceSensitivity = o.priceSensitivity||''
  productLinesStr.value = (o.productLines || []).join('、')
  showModal.value = true
}

async function handleSave() {
  if (!form.name) return
  submitting.value = true
  try {
    const payload = {
      ...form,
      customerName: dataStore.getCustomerById(form.customerId)?.name || '',
      amount: Number(form.amount),
      productLines: productLinesStr.value ? productLinesStr.value.split(/[,，、]/).map(s => s.trim()).filter(Boolean) : []
    }
    await dataStore.updateOpportunity(oppId.value, payload)
    toast.success(t('message.updateSuccess'))
    showModal.value = false
  } catch(e) { toast.error(e.response?.data?.message || t('message.serverError')) }
  finally { submitting.value = false }
}

// ── Stage Advancement ──
async function doAdvanceStage() {
  const currentStage = getStage(opp.value.stage)
  if (!currentStage || isTerminalStage(opp.value.stage)) return
  const idx = activeStages.value.findIndex(s => s.key === opp.value.stage)
  if (idx < 0 || idx >= activeStages.value.length - 1) return
  const next = activeStages.value[idx + 1]
  if (!canTransition(opp.value.stage, next.key)) return
  try {
    await dataStore.moveOpportunityStage(oppId.value, next.key)
    await dataStore.fetchOpportunities()
    toast.success(t('opportunity.detail.stageAdvanced', { stage: getStageLabel(next.key) }))
  } catch(e) { toast.error(t('message.serverError')) }
}

// ── Delete ──
const showDeleteConfirm = ref(false)
function handleDelete() { showDeleteConfirm.value = true }
async function confirmDelete() {
  showDeleteConfirm.value = false
  try { await dataStore.deleteOpportunity(oppId.value); toast.success(t('message.deleteSuccess')); router.push('/opportunities') }
  catch(e) { toast.error(t('message.serverError')) }
}

// ── Create Quotation ──
function createQuotation() { router.push(`/quotations?oppId=${oppId.value}`) }

// ── Mount ──
onMounted(async () => {
  if (!dataStore.loaded) {
    try { await dataStore.ensure(['opportunities', 'customers', 'contracts']) } catch(e) { toast.error(t('message.networkError')) }
  }
  // P2：数据加载完成后仍找不到商机 → 未找到态（不再永久 loading）
  if (!opp.value) {
    notFound.value = true
  }
  // Pre-load quotations for overview tab
  try {
    await dataStore.fetchQuotations({ oppId: oppId.value })
  } catch (e) {
    console.warn(t('opportunity.detail.preloadQuotationFailed'), e)
  }
})
</script>

<style scoped>
.tab-nav { display:flex; gap:2px; border-bottom:2px solid var(--border); margin-bottom:var(--sp-5); overflow-x:auto; }
.tab-btn { padding:10px 16px; font-size:13px; font-weight:500; border:none; background:none; color:var(--text-secondary); cursor:pointer; border-bottom:2px solid transparent; margin-bottom:-2px; white-space:nowrap; }
.tab-btn:hover { color:var(--text-primary); }
.tab-btn.active { color:var(--primary); border-bottom-color:var(--primary); }
.tab-panel { min-height:200px; }

/* ── 阶段步进条 ── */
.od-stagebar {
  display: flex;
  align-items: center;
  gap: 0;
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius-md, 10px);
  padding: 10px 16px;
  margin-bottom: var(--sp-3);
  overflow-x: auto;
}
.od-stage {
  display: flex;
  align-items: center;
  gap: 8px;
  padding: 6px 12px;
  border: 1px solid transparent;
  border-radius: var(--radius-sm, 8px);
  white-space: nowrap;
  transition: all .16s;
}
.od-stage.current { box-shadow: 0 1px 6px rgba(28,31,39,.08); }
.od-stage-dot {
  width: 24px; height: 24px;
  border-radius: 50%;
  display: flex; align-items: center; justify-content: center;
  color: #fff;
  font-size: 10px;
  font-weight: 600;
  flex: none;
}
.od-stage.done .od-stage-dot { opacity: .85; }
.od-stage-name { font-size: 13px; font-weight: 600; color: var(--text-secondary); }
.od-stage.done .od-stage-name, .od-stage.current .od-stage-name { color: var(--ink); }
.od-stage-prob { font-size: 11px; color: var(--text-tertiary); font-variant-numeric: tabular-nums; }
.od-stage.current .od-stage-prob { color: var(--text-secondary); font-weight: 600; }
.od-stage-link {
  flex: 1;
  min-width: 16px;
  height: 2px;
  background: var(--border);
  border-radius: 1px;
}
.od-stage-link.done { background: var(--primary); opacity: .55; }

/* ── KPI 卡片化 ── */
.od-kpi {
  background: var(--surface);
  border: 1px solid var(--border);
  border-radius: var(--radius-md, 10px);
  padding: 10px 16px;
  flex: 1;
  min-width: 0;
}
.od-kpi-primary { border-color: rgba(14,124,102,.35); background: linear-gradient(150deg, #f2faf7, var(--surface)); }
.od-kpi .stat-value { font-size: 17px; }

/* ── 分组 Tab ── */
.od-tabs { display: flex; gap: 18px; flex-wrap: wrap; align-items: center; margin-bottom: var(--sp-4); }
.od-tab-group { display: flex; align-items: center; gap: 8px; }
.od-tab-title { font-size: 11px; letter-spacing: .05em; color: var(--text-tertiary); font-weight: 600; white-space: nowrap; }
.od-segment {
  display: inline-flex;
  background: var(--surface-2, #f1efe9);
  border: 1px solid var(--border);
  border-radius: 999px;
  padding: 3px;
  gap: 2px;
}
.od-segment button {
  border: none;
  background: transparent;
  padding: 5px 12px;
  border-radius: 999px;
  font-size: 12.5px;
  color: var(--text-secondary);
  cursor: pointer;
  transition: all .16s;
  white-space: nowrap;
}
.od-segment button:hover { color: var(--ink); }
.od-segment button.active {
  background: var(--surface);
  color: var(--primary);
  font-weight: 600;
  box-shadow: 0 1px 4px rgba(28,31,39,.12);
}

.stats-row { display:flex; gap:var(--sp-4); padding:0 0 var(--sp-3); margin-bottom:var(--sp-1); }
.stat-item { display:flex; flex-direction:column; gap:2px; }
.stat-label { font-size:11px; color:var(--text-tertiary); text-transform:uppercase; letter-spacing:0.5px; }
.stat-value { font-size:16px; font-weight:600; }
.stage-badge { padding:3px 10px; border-radius:12px; font-size:12px; font-weight:500; }
.stage-badge-sm { padding:2px 8px; border-radius:8px; font-size:11px; }
.tag { padding:2px 8px; border-radius:8px; font-size:11px; font-weight:500; }
.tag-accent { background:rgba(232,176,75,.15); color:var(--accent); }
.tag-info { background:rgba(14,124,102,.1); color:var(--primary); }
.grade-badge { font-weight:700; }
.grade-a { color:#10b981; }
.grade-b { color:#3b82f6; }
.grade-c { color:#f59e0b; }
.grade-d { color:#ef4444; }
.grade-badge-large { padding:4px 16px; border-radius:16px; font-size:18px; font-weight:700; margin-left:12px; }
.grade-badge-large.grade-a { background:#10b981; color:#fff; }
.grade-badge-large.grade-b { background:#3b82f6; color:#fff; }
.grade-badge-large.grade-c { background:#f59e0b; color:#fff; }
.grade-badge-large.grade-d { background:#ef4444; color:#fff; }
.link-card { padding:10px 12px; border:1px solid var(--border); border-radius:var(--radius-sm); cursor:pointer; transition:background .2s; }
.link-card:hover { background:var(--bg-secondary); }
.bant-grid { display:grid; grid-template-columns:1fr 1fr; gap:var(--sp-4); }
.bant-item { padding:var(--sp-3); border:1px solid var(--border); border-radius:var(--radius-sm); }
.bant-dim { font-weight:600; font-size:13px; margin-bottom:4px; }
.bant-score { font-size:20px; font-weight:700; margin-bottom:4px; }
.bant-bar { height:6px; background:var(--bg-secondary); border-radius:3px; overflow:hidden; }
.bant-fill { height:100%; background:var(--primary); border-radius:3px; transition:width .3s; }
.bant-hint { font-size:11px; color:var(--text-tertiary); margin-top:4px; }
.bant-total { display:flex; align-items:center; gap:12px; margin-top:var(--sp-4); padding-top:var(--sp-4); border-top:1px solid var(--border); }
.bant-pass { padding:2px 12px; border-radius:12px; font-size:13px; font-weight:600; }
.bant-pass.pass { background:rgba(16,185,129,.1); color:#10b981; }
.bant-pass.fail { background:rgba(239,68,68,.1); color:#ef4444; }
.bant-form { display:flex; flex-direction:column; gap:12px; max-width:400px; }
.slider { width:200px; }
.score-grid { display:flex; flex-direction:column; gap:12px; }
.score-item { display:flex; align-items:center; gap:12px; }
.score-dim { width:140px; font-size:13px; font-weight:500; }
.score-bar { flex:1; height:8px; background:var(--bg-secondary); border-radius:4px; overflow:hidden; }
.score-fill { height:100%; background:var(--primary); border-radius:4px; transition:width .3s; }
.score-val { font-size:13px; font-weight:600; width:40px; text-align:right; }
.score-total { display:flex; align-items:center; margin-top:var(--sp-4); padding-top:var(--sp-4); border-top:1px solid var(--border); }
.score-form { display:flex; flex-direction:column; gap:12px; max-width:400px; }
.competitor-grid { display:grid; grid-template-columns:repeat(auto-fill,minmax(320px,1fr)); gap:var(--sp-4); }
.comp-card { border:1px solid var(--border); border-radius:var(--radius-md); padding:var(--sp-4); }
.comp-header { display:flex; justify-content:space-between; align-items:center; margin-bottom:var(--sp-3); }
.comp-body { display:flex; flex-direction:column; gap:6px; font-size:13px; }
.comp-row { display:flex; }
.comp-label { color:var(--text-tertiary); width:80px; flex-shrink:0; }
.comp-footer { display:flex; justify-content:flex-end; gap:4px; margin-top:var(--sp-3); padding-top:var(--sp-3); border-top:1px solid var(--border); }
.status-pill { padding:2px 8px; border-radius:8px; font-size:11px; }
.pill-active,.pill-confirmed,.pill-approved,.pill-delivered { background:rgba(16,185,129,.1); color:#10b981; }
.pill-out,.pill-rejected { background:rgba(239,68,68,.1); color:#ef4444; }
.pill-unknown,.pill-draft,.pill-pending { background:rgba(107,114,128,.1); color:#6b7280; }
.pill-implementing { background:rgba(59,130,246,.1); color:#3b82f6; }
.team-grid { display:grid; grid-template-columns:repeat(auto-fill,minmax(240px,1fr)); gap:var(--sp-3); }
.team-card { display:flex; align-items:center; gap:var(--sp-3); padding:var(--sp-3); border:1px solid var(--border); border-radius:var(--radius-sm); }
.team-info { flex:1; display:flex; flex-direction:column; }
.team-name { font-weight:500; font-size:13px; }
.team-role { font-size:11px; color:var(--text-tertiary); }
.timeline { padding-left:var(--sp-4); border-left:2px solid var(--border); }
.timeline-item { position:relative; padding-left:var(--sp-5); padding-bottom:var(--sp-4); }
.timeline-dot { position:absolute; left:-7px; top:4px; width:12px; height:12px; border-radius:50%; background:var(--primary); border:2px solid var(--bg); }
.timeline-header { display:flex; align-items:center; gap:6px; margin-bottom:4px; }
.timeline-meta { font-size:12px; color:var(--text-tertiary); }
.timeline-comment { font-size:13px; margin-top:6px; padding:8px; background:var(--bg-secondary); border-radius:var(--radius-sm); }
.fu-list { display:flex; flex-direction:column; gap:var(--sp-3); }
.fu-card { padding:var(--sp-3); border:1px solid var(--border); border-radius:var(--radius-sm); }
.fu-header { display:flex; align-items:center; gap:8px; margin-bottom:6px; }
.fu-type { font-size:12px; padding:1px 8px; border-radius:6px; background:var(--bg-secondary); }
.fu-sentiment { font-size:11px; padding:1px 6px; border-radius:6px; }
.sent-positive { background:rgba(16,185,129,.1); color:#10b981; }
.sent-neutral { background:rgba(107,114,128,.1); color:#6b7280; }
.sent-negative { background:rgba(239,68,68,.1); color:#ef4444; }
.fu-date { font-size:11px; color:var(--text-tertiary); margin-left:auto; }
.fu-content { font-size:14px; line-height:1.5; margin-bottom:6px; }
.fu-next { font-size:12px; color:var(--primary); }
.fu-actions { display:flex; justify-content:flex-end; gap:4px; margin-top:8px; }
.prio-badge { padding:2px 8px; border-radius:6px; font-size:11px; font-weight:600; }
.prio-must { background:rgba(239,68,68,.1); color:#ef4444; }
.prio-should { background:rgba(245,158,11,.1); color:#d97706; }
.prio-could { background:rgba(59,130,246,.1); color:#2563eb; }
.prio-wont { background:rgba(107,114,128,.1); color:#6b7280; }
.cx-badge { padding:2px 8px; border-radius:6px; font-size:11px; }
.cx-high { background:rgba(239,68,68,.1); color:#ef4444; }
.cx-medium { background:rgba(245,158,11,.1); color:#d97706; }
.cx-low { background:rgba(16,185,129,.1); color:#10b981; }
.form-row-3 { display:grid; grid-template-columns:1fr 1fr 1fr; gap:12px; }
.info-grid { display:grid; grid-template-columns:1fr 1fr; gap:var(--sp-4); }
.info-grid .span-2 { grid-column:span 2; }
.avatar { width:32px; height:32px; border-radius:50%; background:var(--primary); color:#fff; display:flex; align-items:center; justify-content:center; font-weight:600; font-size:14px; }
.avatar-sm { width:28px; height:28px; font-size:12px; }
.modal-sm { width:400px; }
.table-wrap { overflow-x:auto; border:1px solid var(--border); border-radius:var(--radius-sm); }
.table { width:100%; border-collapse:collapse; }
.table th { padding:10px 14px; text-align:left; font-size:12px; font-weight:600; color:var(--text-tertiary); border-bottom:1px solid var(--border); background:var(--bg-secondary); white-space:nowrap; }
.table td { padding:10px 14px; font-size:13px; border-bottom:1px solid var(--border); }
.table tr:last-child td { border-bottom:none; }
.cursor-pointer { cursor:pointer; transition:background .15s; }
.cursor-pointer:hover { background:var(--bg-secondary); }

/* ── 阶段停留预警徽章（#108） ── */
.stall-badge { padding:3px 10px; border-radius:12px; font-size:12px; font-weight:600; white-space:nowrap; }
.stall-yellow { background:rgba(234,179,8,.15); color:#b45309; }
.stall-orange { background:rgba(249,115,22,.15); color:#c2410c; }
.stall-red { background:rgba(239,68,68,.15); color:#dc2626; }

/* ── 价值评估（#103） ── */
.val-rating-row { display:flex; align-items:center; gap:10px; flex-wrap:wrap; }
.val-rating-label { font-size:13px; color:var(--text-secondary); }
.val-rating-gap { margin-left:24px; }
.val-rating-badge { padding:3px 14px; border-radius:12px; font-size:13px; font-weight:600; }
.val-rating-high { background:rgba(16,185,129,.12); color:#10b981; }
.val-rating-mid { background:rgba(59,130,246,.12); color:#3b82f6; }
.val-rating-low { background:rgba(107,114,128,.12); color:#6b7280; }
.val-rating-none { background:rgba(107,114,128,.08); color:var(--text-tertiary); }
.val-form { max-width:560px; }

/* ── 行动任务（#111） ── */
.ptask-list { display:flex; flex-direction:column; gap:var(--sp-3); }
.ptask-card { padding:var(--sp-3) var(--sp-4); border:1px solid var(--border); border-radius:var(--radius-sm); }
.ptask-header { display:flex; align-items:center; justify-content:space-between; gap:8px; margin-bottom:6px; }
.ptask-title { font-size:14px; }
.ptask-status { padding:2px 10px; border-radius:10px; font-size:11px; font-weight:600; white-space:nowrap; }
.ptask-status-open { background:rgba(245,158,11,.12); color:#d97706; }
.ptask-status-in_progress { background:rgba(59,130,246,.12); color:#2563eb; }
.ptask-status-done { background:rgba(16,185,129,.12); color:#10b981; }
.ptask-status-cancelled { background:rgba(107,114,128,.12); color:#6b7280; }
.ptask-desc { font-size:13px; color:var(--text-secondary); margin-bottom:6px; }
.ptask-meta { display:flex; gap:16px; font-size:12px; color:var(--text-tertiary); flex-wrap:wrap; }
.ptask-result { margin-top:8px; padding:8px 10px; background:var(--bg-secondary); border-radius:var(--radius-sm); font-size:13px; color:var(--text-secondary); }
.ptask-actions { display:flex; justify-content:flex-end; gap:6px; margin-top:10px; }
.ptask-complete-name { margin:0 0 12px; font-weight:600; }

/* ── 作战地图（#121） ── */
.battle-blind { padding:10px 14px; background:rgba(239,68,68,.1); border:1px solid rgba(239,68,68,.3); border-radius:var(--radius-sm); color:#dc2626; font-size:13px; font-weight:600; margin-bottom:var(--sp-4); }
.battle-grid { display:grid; grid-template-columns:repeat(auto-fill,minmax(260px,1fr)); gap:var(--sp-3); }
.battle-contact { padding:var(--sp-3) var(--sp-4); border:1px solid var(--border); border-radius:var(--radius-sm); display:flex; flex-direction:column; gap:8px; }
.battle-contact-head { display:flex; align-items:center; justify-content:space-between; gap:8px; }
.battle-contact-title { font-size:12px; color:var(--text-tertiary); }
.battle-stance { padding:2px 10px; border-radius:10px; font-size:11px; font-weight:600; white-space:nowrap; }
.stance-support { background:rgba(16,185,129,.12); color:#10b981; }
.stance-neutral { background:rgba(107,114,128,.12); color:#6b7280; }
.stance-oppose { background:rgba(239,68,68,.12); color:#ef4444; }
.stance-unknown { background:rgba(107,114,128,.08); color:var(--text-tertiary); }
.battle-roles { display:flex; gap:6px; flex-wrap:wrap; }
.battle-role-chip { font-size:11px; padding:2px 8px; border-radius:6px; background:rgba(14,124,102,.1); color:var(--primary); }
.battle-role-empty { font-size:11px; color:var(--text-tertiary); }
.battle-reports { font-size:12px; color:var(--text-secondary); }
.battle-depth { display:flex; align-items:center; gap:8px; }
.battle-depth-label { font-size:12px; color:var(--text-tertiary); white-space:nowrap; }
.battle-depth-select { width:auto; min-width:90px; padding:4px 8px; font-size:12px; }
.battle-relations { display:flex; flex-direction:column; gap:8px; }
.battle-relation { display:flex; align-items:center; gap:8px; font-size:13px; flex-wrap:wrap; }
.battle-relation-name { font-weight:600; }
.battle-relation-arrow { color:var(--primary); font-size:12px; }
.battle-relation-note { font-size:12px; color:var(--text-tertiary); }
.battle-standing { padding:2px 10px; border-radius:10px; font-size:11px; font-weight:600; }
.standing-strong { background:rgba(16,185,129,.12); color:#10b981; }
.standing-medium { background:rgba(107,114,128,.12); color:#6b7280; }
.standing-weak { background:rgba(239,68,68,.12); color:#ef4444; }
.standing-unknown { background:rgba(107,114,128,.08); color:var(--text-tertiary); }
.battle-covered { display:flex; gap:6px; flex-wrap:wrap; }
.battle-covered-chip { font-size:11px; padding:2px 8px; border-radius:6px; background:var(--bg-secondary); color:var(--text-secondary); }

/* ── 资源状态流（#117/#118） ── */
.pill-requested { background:rgba(245,158,11,.1); color:#d97706; }
.pill-assigned { background:rgba(59,130,246,.1); color:#2563eb; }
.pill-released { background:rgba(16,185,129,.1); color:#10b981; }
.res-assignee { font-size:12px; color:var(--text-secondary); margin-top:4px; }
.res-extra { margin-top:6px; }
.res-toggle { font-size:12px; color:var(--primary); padding:2px 6px; }
.res-detail { margin-top:6px; padding:8px 10px; background:var(--bg-secondary); border-radius:var(--radius-sm); display:flex; flex-direction:column; gap:6px; }
.res-detail-item { font-size:13px; color:var(--text-secondary); }
.res-detail-label { display:inline-block; min-width:40px; font-weight:600; color:var(--text-tertiary); margin-right:6px; }
</style>
