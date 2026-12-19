<template>
  <div class="page-view" v-if="lead">
    <div class="page-header">
      <div>
        <router-link to="/leads" class="back-link">{{ $t('lead.backToLeads') }}</router-link>
        <h1 class="page-title" style="margin-top:4px;">{{ lead.companyName }}</h1>
        <p class="page-subtitle">{{ lead.contactName }} · {{ lead.phone }}</p>
      </div>
      <div class="page-actions" v-if="lead.status !== 'converted' && lead.status !== 'closed'">
        <button class="btn btn-outline" @click="showScoreEdit = !showScoreEdit">{{ $t('lead.score') }}</button>
        <button class="btn btn-outline" v-perm="'lead:edit'" :disabled="aiScoring" @click="runAIScore">{{ aiScoring ? $t('lead.aiScoring') : $t('lead.aiScore') }}</button>
        <button v-if="lead.status === 'new'" class="btn btn-primary" @click="showAssign = true">{{ $t('lead.assignAction') }}</button>
        <button v-else class="btn btn-outline" @click="handleReclaim">{{ $t('lead.reclaimAction') }}</button>
        <button class="btn btn-primary" @click="showConvert = true">{{ $t('lead.convert') }}</button>
      </div>
      <div class="page-actions" v-if="lead.status === 'converted'">
        <button v-if="lead.convertedCustId" class="btn btn-primary" @click="$router.push(`/customers/${lead.convertedCustId}`)">{{ $t('lead.viewCustomer') }}</button>
      </div>
    </div>

    <div class="detail-grid">
      <!-- Left Column -->
      <div class="detail-main">
        <!-- Status + Score Bar -->
        <div class="card" style="margin-bottom:16px;">
          <div class="status-score-row">
            <div>
              <span class="badge" :class="statusBadgeCls">{{ statusLabel }}</span>
              <span v-if="lead.grade" class="grade-badge" :class="'grade-' + lead.grade" style="margin-left:8px;">{{ gradeLabel }}</span>
            </div>
            <div class="score-display-lg">
              <span style="font-size:12px;color:var(--text-tertiary);">{{ $t('lead.score') }}</span>
              <div style="display:flex;align-items:center;gap:8px;">
                <div class="score-bar-lg">
                  <div class="score-fill-lg" :style="{ width: lead.score + '%', background: scoreColor }"></div>
                </div>
                <span style="font-weight:700;font-size:18px;">{{ lead.score }}</span>
              </div>
            </div>
          </div>
          <!-- Quick score edit -->
          <div v-if="showScoreEdit" style="margin-top:12px;display:flex;gap:8px;align-items:center;">
            <input type="range" min="0" max="100" v-model.number="scoreValue" style="flex:1;" />
            <span style="font-weight:600;min-width:36px;">{{ scoreValue }}</span>
            <button class="btn btn-sm btn-primary" @click="updateScore">{{ $t('lead.update') }}</button>
          </div>
          <!-- AI 评分结果 -->
          <div v-if="lead.aiScore" class="ai-score-box">
            <div style="display:flex;align-items:center;gap:8px;">
              <span class="badge badge-info">{{ $t('lead.aiScoreResult', { score: lead.aiScore }) }}</span>
              <span v-if="lead.aiScoredAt" style="font-size:11px;color:var(--text-tertiary);">{{ lead.aiScoredAt.replace('T', ' ').slice(0, 16) }}</span>
            </div>
            <div v-if="lead.aiScoreReason" style="font-size:13px;color:var(--text-secondary);margin-top:6px;">{{ lead.aiScoreReason }}</div>
          </div>
        </div>

        <!-- Basic Info -->
        <div class="card" style="margin-bottom:16px;">
          <h3 class="card-title">{{ $t('lead.basicInfo') }}</h3>
          <div class="info-grid">
            <div class="info-item"><span class="info-label">{{ $t('lead.companyName') }}</span><span class="info-value">{{ lead.companyName }}</span></div>
            <div class="info-item"><span class="info-label">{{ $t('lead.contactName') }}</span><span class="info-value">{{ lead.contactName }}</span></div>
            <div class="info-item"><span class="info-label">{{ $t('lead.phone') }}</span><span class="info-value">{{ lead.phone }} <span v-if="lead.validated" style="color:#10b981;font-size:12px;">✓ {{ $t('lead.validated') }}</span></span></div>
            <div class="info-item"><span class="info-label">{{ $t('lead.email') }}</span><span class="info-value">{{ lead.email || '—' }}</span></div>
            <div class="info-item"><span class="info-label">{{ $t('lead.industry') }}</span><span class="info-value">{{ lead.industry || '—' }}</span></div>
            <div class="info-item"><span class="info-label">{{ $t('lead.scale') }}</span><span class="info-value">{{ scaleLabel(lead.scale) }}</span></div>
            <div class="info-item"><span class="info-label">{{ $t('lead.region') }}</span><span class="info-value">{{ lead.region || '—' }}</span></div>
            <div class="info-item"><span class="info-label">{{ $t('lead.demand') }}</span><span class="info-value">{{ lead.demand || '—' }}</span></div>
            <div class="info-item"><span class="info-label">{{ $t('lead.owner') }}</span><span class="info-value">{{ lead.owner || $t('lead.unassigned') }}</span></div>
            <div class="info-item"><span class="info-label">{{ $t('lead.nextFollowUp') }}</span><span class="info-value">{{ lead.nextFollowUp || '—' }}</span></div>
            <div class="info-item" v-if="lead.closeReason"><span class="info-label">{{ $t('lead.closeReason') }}</span><span class="info-value" style="color:#ef4444;">{{ lead.closeReason }}</span></div>
          </div>
        </div>

        <!-- Source Info -->
        <div class="card" style="margin-bottom:16px;">
          <h3 class="card-title">{{ $t('lead.sourceInfo') }}</h3>
          <div class="info-grid">
            <div class="info-item"><span class="info-label">{{ $t('lead.sourcePrimary') }}</span><span class="info-value">{{ sourceCategoryLabel(lead.sourcePrimary) }}</span></div>
            <div class="info-item"><span class="info-label">{{ $t('lead.sourceSecondary') }}</span><span class="info-value">{{ sourceOptionLabel(lead.sourcePrimary, lead.sourceSecondary) }}</span></div>
            <div class="info-item"><span class="info-label">{{ $t('lead.sourceActivity') }}</span><span class="info-value">{{ lead.sourceActivity || '—' }}</span></div>
            <div class="info-item" v-if="lead.utmSource"><span class="info-label">UTM Source</span><span class="info-value">{{ lead.utmSource }}</span></div>
            <div class="info-item" v-if="lead.utmMedium"><span class="info-label">UTM Medium</span><span class="info-value">{{ lead.utmMedium }}</span></div>
            <div class="info-item" v-if="lead.utmCampaign"><span class="info-label">UTM Campaign</span><span class="info-value">{{ lead.utmCampaign }}</span></div>
          </div>
        </div>

        <!-- 资格判定与交接（增量4 获客线 #40-44） -->
        <div class="card" style="margin-bottom:16px;">
          <h3 class="card-title">{{ $t('lead.qualHandoff') }}</h3>
          <div style="display:flex;gap:8px;margin-bottom:12px;flex-wrap:wrap;">
            <span v-if="lead.mqlStatus === 'mql'" class="badge badge-info">{{ $t('lead.mqlBadge', { time: lead.mqlAt }) }}</span>
            <span v-else class="badge badge-default">{{ $t('lead.notMql') }}</span>
            <span v-if="lead.sqlStatus === 'sql'" class="badge badge-success">{{ $t('lead.sqlBadge', { time: lead.sqlAt }) }}</span>
            <span v-else class="badge badge-default">{{ $t('lead.notSql') }}</span>
          </div>
          <div v-if="lead.mqlStatus !== 'mql'" style="margin-bottom:12px;">
            <button class="btn btn-sm btn-outline" v-perm="'lead:edit'" @click="confirmMQL">{{ $t('lead.confirmMql') }}</button>
            <span style="font-size:12px;color:var(--text-tertiary);margin-left:8px;">{{ $t('lead.mqlAutoHint') }}</span>
          </div>
          <div style="border-top:1px solid var(--border-color);padding-top:12px;">
            <div style="font-weight:600;margin-bottom:8px;">{{ $t('lead.bantTitle') }}</div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">{{ $t('lead.bantBudget') }}</label>
                <select class="form-input" v-model="bant.budget">
                  <option value="">{{ $t('common.select') }}</option><option value="有">{{ $t('lead.bantYes') }}</option><option value="无">{{ $t('lead.bantNo') }}</option><option value="待确认">{{ $t('lead.bantPending') }}</option>
                </select>
              </div>
              <div class="form-group">
                <label class="form-label">{{ $t('lead.bantAuthority') }}</label>
                <select class="form-input" v-model="bant.authority">
                  <option value="">{{ $t('common.select') }}</option><option value="决策者">{{ $t('lead.bantDecisionMaker') }}</option><option value="影响者">{{ $t('lead.bantInfluencer') }}</option><option value="使用者">{{ $t('lead.bantUser') }}</option>
                </select>
              </div>
              <div class="form-group">
                <label class="form-label">{{ $t('lead.bantNeed') }}</label>
                <select class="form-input" v-model="bant.need">
                  <option value="">{{ $t('common.select') }}</option><option value="明确">{{ $t('lead.bantClear') }}</option><option value="模糊">{{ $t('lead.bantVague') }}</option><option value="无">{{ $t('lead.bantNo') }}</option>
                </select>
              </div>
              <div class="form-group">
                <label class="form-label">{{ $t('lead.bantTimeline') }}</label>
                <select class="form-input" v-model="bant.timeline">
                  <option value="">{{ $t('common.select') }}</option><option value="3月内">{{ $t('lead.bantWithin3') }}</option><option value="6月内">{{ $t('lead.bantWithin6') }}</option><option value="1年内">{{ $t('lead.bantWithin1y') }}</option><option value="无">{{ $t('lead.bantNo') }}</option>
                </select>
              </div>
            </div>
            <div style="display:flex;gap:8px;align-items:center;flex-wrap:wrap;">
              <button class="btn btn-sm btn-primary" v-perm="'lead:edit'" @click="submitBant">{{ $t('lead.submitBant') }}</button>
              <button v-if="lead.mqlStatus === 'mql' && !pendingHandoff" class="btn btn-sm btn-outline" v-perm="'lead:edit'" @click="showHandoff = true">{{ $t('lead.startHandoff') }}</button>
              <template v-if="pendingHandoff">
                <span class="badge badge-warning">{{ $t('lead.handoffPending', { name: pendingHandoff.toUserName }) }}</span>
                <button class="btn btn-sm btn-primary" v-if="pendingHandoff.toUserId === currentUserId" @click="acceptHandoff">{{ $t('lead.handoffAccept') }}</button>
                <button class="btn btn-sm btn-outline" v-if="pendingHandoff.toUserId === currentUserId" @click="returnHandoff">{{ $t('lead.handoffReturn') }}</button>
                <template v-if="pendingHandoff.status === 'returned'">
                  <button class="btn btn-sm btn-outline" v-perm="'lead:edit'" @click="resolveHandoff('renurture')">{{ $t('lead.handoffResolveRenurture') }}</button>
                  <button class="btn btn-sm btn-outline" v-perm="'lead:edit'" @click="resolveHandoff('close')">{{ $t('lead.handoffResolveClose') }}</button>
                </template>
              </template>
            </div>
          </div>
        </div>

        <!-- 行为时间线（#38） -->
        <div class="card" style="margin-bottom:16px;">
          <h3 class="card-title">{{ $t('lead.behaviorTimeline') }}</h3>
          <div style="display:flex;gap:8px;margin-bottom:8px;flex-wrap:wrap;" v-perm="'lead:edit'">
            <select class="form-input" style="width:160px;" v-model="behaviorType">
              <option value="page_view">{{ $t('lead.behaviorPageView') }}</option>
              <option value="pricing_view">{{ $t('lead.behaviorPricingView') }}</option>
              <option value="download">{{ $t('lead.behaviorDownload') }}</option>
              <option value="event_attend">{{ $t('lead.behaviorEventAttend') }}</option>
              <option value="inquiry">{{ $t('lead.behaviorInquiry') }}</option>
              <option value="email_open">{{ $t('lead.behaviorEmailOpen') }}</option>
              <option value="email_click">{{ $t('lead.behaviorEmailClick') }}</option>
            </select>
            <input class="form-input" style="flex:1;min-width:160px;" v-model="behaviorDetail" :placeholder="$t('lead.behaviorDetailPlaceholder')" />
            <button class="btn btn-sm btn-primary" @click="addBehavior">{{ $t('lead.addBehavior') }}</button>
          </div>
          <div v-if="!behaviors.length" style="color:var(--text-tertiary);font-size:13px;padding:8px 0;">{{ $t('lead.noBehaviors') }}</div>
          <div v-for="b in behaviors" :key="b.id" class="timeline-item">
            <span class="badge badge-info" style="font-size:11px;">{{ behaviorLabel(b.type) }}</span>
            <span style="flex:1;font-size:13px;">{{ b.detail || '—' }}</span>
            <span v-if="b.points" style="color:#10b981;font-size:13px;font-weight:600;">+{{ b.points }}</span>
            <span style="color:var(--text-tertiary);font-size:12px;">{{ b.createdAt }}</span>
          </div>
        </div>

        <!-- 评分历史（#47） -->
        <div class="card" style="margin-bottom:16px;">
          <h3 class="card-title">{{ $t('lead.scoreHistory') }}</h3>
          <div v-if="!scoreHistory.length" style="color:var(--text-tertiary);font-size:13px;">{{ $t('lead.noScoreHistory') }}</div>
          <div v-for="h in scoreHistory" :key="h.id" class="timeline-item">
            <span style="font-weight:600;min-width:80px;">{{ h.oldScore }} → {{ h.newScore }}</span>
            <span style="flex:1;font-size:13px;color:var(--text-secondary);">{{ h.reason }}</span>
            <span style="color:var(--text-tertiary);font-size:12px;">{{ h.createdAt }}</span>
          </div>
        </div>

        <!-- Tags -->
        <div class="card" style="margin-bottom:16px;" v-if="lead.tags && lead.tags.length">
          <h3 class="card-title">{{ $t('lead.tags') }}</h3>
          <div class="tags-row">
            <span v-for="tag in lead.tags" :key="tag" class="tag-badge">{{ tag }}</span>
            <button class="add-tag-btn" @click="showTagInput = !showTagInput">{{ $t('lead.addTagAction') }}</button>
          </div>
          <div v-if="showTagInput" style="margin-top:8px;display:flex;gap:8px;">
            <input class="form-input" v-model="newTag" :placeholder="$t('lead.tagPlaceholder')" @keyup.enter="addTag" style="flex:1;" />
            <button class="btn btn-sm btn-primary" @click="addTag">{{ $t('common.add') }}</button>
          </div>
        </div>
      </div>

      <!-- Right Column -->
      <div class="detail-side">
        <!-- Conversion Info -->
        <div class="card" style="margin-bottom:16px;" v-if="lead.status === 'converted'">
          <h3 class="card-title">{{ $t('lead.conversionInfo') }}</h3>
          <div class="info-grid">
            <div class="info-item"><span class="info-label">{{ $t('lead.convertedCust') }}</span>
              <router-link v-if="lead.convertedCustId" :to="`/customers/${lead.convertedCustId}`" class="table-link">
                {{ lead.convertedCustId }}
              </router-link>
            </div>
            <div class="info-item"><span class="info-label">{{ $t('lead.convertedAt') }}</span><span class="info-value">{{ lead.convertedAt || '—' }}</span></div>
          </div>
        </div>

        <!-- Pool Info -->
        <div class="card" style="margin-bottom:16px;" v-if="lead.pooledAt || lead.claimedAt">
          <h3 class="card-title">{{ $t('lead.poolInfo') }}</h3>
          <div class="info-grid">
            <div class="info-item" v-if="lead.pooledAt"><span class="info-label">{{ $t('lead.pooledAt') }}</span><span class="info-value">{{ lead.pooledAt }}</span></div>
            <div class="info-item" v-if="lead.claimedAt"><span class="info-label">{{ $t('lead.claimedAt') }}</span><span class="info-value">{{ lead.claimedAt }}</span></div>
            <div class="info-item"><span class="info-label">{{ $t('lead.claimedCount') }}</span><span class="info-value">{{ lead.claimedCount || 0 }}</span></div>
          </div>
        </div>

        <!-- Verify / Clean / SLA -->
        <div class="card" style="margin-bottom:16px;">
          <h3 class="card-title">{{ $t('lead.verifyAndSla') }}</h3>
          <div class="info-grid">
            <div class="info-item">
              <span class="info-label">{{ $t('lead.verifyState') }}</span>
              <span class="info-value">
                <span v-if="lead.validated" style="color:#059669;">{{ $t('lead.verifiedDetail', { method: verifyMethodLabel(lead.verifyMethod), time: lead.verifiedAt }) }}</span>
                <span v-else style="color:#d97706;">{{ $t('lead.notVerifiedWarn') }}</span>
                <button v-if="!lead.validated" class="btn btn-sm btn-outline" style="margin-left:8px;" @click="handleVerify">{{ $t('lead.verify') }}</button>
              </span>
            </div>
            <div class="info-item" v-if="lead.cleaningStatus && lead.cleaningStatus !== 'clean'">
              <span class="info-label">{{ $t('lead.cleaningStatus') }}</span>
              <span class="info-value">
                <span class="cleaning-badge" :class="'cleaning-' + lead.cleaningStatus">{{ cleaningLabel(lead.cleaningStatus) }}</span>
                <span v-if="lead.cleaningNotes" style="font-size:12px;color:var(--text-tertiary);margin-left:4px;">{{ lead.cleaningNotes }}</span>
              </span>
            </div>
            <div class="info-item">
              <span class="info-label">{{ $t('lead.autoComplete') }}</span>
              <span class="info-value">
                <span v-if="lead.autoCompleted" style="color:#6366f1;">{{ $t('lead.autoCompleteDone', { fields: lead.completedFields?.join('、') }) }}</span>
                <button v-else class="btn btn-sm btn-outline" @click="handleAutoComplete">{{ $t('lead.autoCompleteBtn') }}</button>
              </span>
            </div>
            <div class="info-item" v-if="lead.assignedAt">
              <span class="info-label">{{ $t('lead.assignedAt') }}</span><span class="info-value">{{ lead.assignedAt }}</span>
            </div>
            <div class="info-item" v-if="lead.firstResponseAt">
              <span class="info-label">{{ $t('lead.firstResponseAt') }}</span><span class="info-value">{{ lead.firstResponseAt }}</span>
            </div>
            <div class="info-item" v-if="lead.responseMinutes > 0">
              <span class="info-label">{{ $t('lead.responseMinutes') }}</span>
              <span class="info-value">
                <span :class="{ 'sla-over': lead.responseMinutes > 5 }">{{ lead.responseMinutes }} {{ $t('lead.responseMinutesUnit') }}</span>
                <span v-if="lead.responseMinutes <= 5" style="color:#059669;font-size:12px;margin-left:4px;">✓ {{ $t('lead.slaMet') }}</span>
                <span v-else style="color:#dc2626;font-size:12px;margin-left:4px;">⚠ {{ $t('lead.slaMissed') }}</span>
              </span>
            </div>
          </div>
        </div>

        <!-- Timeline -->
        <div class="card">
          <h3 class="card-title">{{ $t('lead.followUps') }}</h3>
          <button class="btn btn-sm btn-outline" style="margin-bottom:12px;" @click="showFuForm = !showFuForm">{{ $t('lead.addFollowUp') }}</button>

          <!-- Add follow-up form -->
          <div v-if="showFuForm" class="fu-form">
            <div class="form-group">
              <label class="form-label">{{ $t('lead.followUpType') }}</label>
              <select class="form-input" v-model="fuForm.type">
                <option value="call">{{ $t('lead.type_call') }}</option>
                <option value="email">{{ $t('lead.type_email') }}</option>
                <option value="wechat">{{ $t('lead.type_wechat') }}</option>
                <option value="visit">{{ $t('lead.type_visit') }}</option>
                <option value="message">{{ $t('lead.type_message') }}</option>
              </select>
            </div>
            <div class="form-group">
              <label class="form-label">{{ $t('lead.followUpContent') }}{{ $t('lead.requiredMark') }}</label>
              <textarea class="form-input" v-model="fuForm.content" rows="2" :placeholder="$t('lead.followUpContentPlaceholder')"></textarea>
            </div>
            <div class="form-group">
              <label class="form-label">{{ $t('lead.followUpFeedback') }}</label>
              <input class="form-input" v-model="fuForm.feedback" :placeholder="$t('lead.followUpFeedbackPlaceholder')" />
            </div>
            <div class="form-group">
              <label class="form-label">{{ $t('lead.followUpNextStep') }}</label>
              <input class="form-input" v-model="fuForm.nextStep" :placeholder="$t('lead.followUpNextStepPlaceholder')" />
            </div>
            <div style="display:flex;gap:8px;justify-content:flex-end;">
              <button class="btn btn-outline btn-sm" @click="showFuForm = false">{{ $t('common.cancel') }}</button>
              <button class="btn btn-primary btn-sm" @click="addFollowUp" :disabled="!fuForm.content">{{ $t('lead.submit') }}</button>
            </div>
          </div>

          <!-- Follow-up timeline -->
          <div v-if="lead.followUps && lead.followUps.length > 0" class="fu-timeline">
            <div v-for="fu in lead.followUps" :key="fu.id" class="fu-item">
              <div class="fu-marker" :class="'fu-' + fu.type"></div>
              <div class="fu-body">
                <div class="fu-header">
                  <span class="fu-type">{{ fuTypeLabel(fu.type) }}</span>
                  <span class="fu-date">{{ fu.date }}</span>
                </div>
                <div class="fu-content">{{ fu.content }}</div>
                <div v-if="fu.feedback" class="fu-feedback">💬 {{ fu.feedback }}</div>
                <div v-if="fu.nextStep" class="fu-next">→ {{ fu.nextStep }}</div>
              </div>
            </div>
          </div>
          <div v-else style="text-align:center;padding:20px;color:var(--text-tertiary);">{{ $t('lead.noFollowUps') }}</div>
        </div>
      </div>
    </div>

    <!-- Assign Modal -->
    <Teleport to="body">
      <div v-if="showAssign" class="modal-overlay" @click.self="showAssign = false">
        <div class="modal" style="width:400px;">
          <div class="modal-header">
            <h3>{{ $t('lead.assign') }}</h3>
            <button class="btn-ghost btn-icon" @click="showAssign = false">✕</button>
          </div>
          <div class="modal-body">
            <p style="margin-bottom:16px;color:var(--text-secondary);">{{ $t('lead.assignDesc', { name: lead.companyName }) }}</p>
            <div class="form-group">
              <select class="form-input" v-model="assignUserId">
                <option value="">{{ $t('lead.selectOwner') }}</option>
                <option v-for="u in salesUsers" :key="u.id" :value="u.id">{{ u.name }}</option>
              </select>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showAssign = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="handleAssign" :disabled="!assignUserId">{{ $t('common.confirm') }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- Convert Modal -->
    <Teleport to="body">
      <div v-if="showConvert" class="modal-overlay" @click.self="showConvert = false">
        <div class="modal" style="width:480px;">
          <div class="modal-header">
            <h3>{{ $t('lead.convert') }}</h3>
            <button class="btn-ghost btn-icon" @click="showConvert = false">✕</button>
          </div>
          <div class="modal-body">
            <p style="margin-bottom:16px;color:var(--text-secondary);">{{ $t('lead.convertDesc', { name: lead.companyName }) }}</p>
            <div class="form-group">
              <label class="form-label">{{ $t('lead.customerName') }}{{ $t('lead.requiredMark') }}</label>
              <input class="form-input" v-model="convertForm.name" />
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">{{ $t('lead.type') }}</label>
                <select class="form-input" v-model="convertForm.type">
                  <option value="enterprise">{{ $t('lead.typeEnterprise') }}</option>
                  <option value="partner">{{ $t('lead.typePartner') }}</option>
                </select>
              </div>
              <div class="form-group">
                <label class="form-label">{{ $t('lead.level') }}</label>
                <select class="form-input" v-model="convertForm.level">
                  <option value="A">A</option>
                  <option value="B">B</option>
                  <option value="C">C</option>
                </select>
              </div>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showConvert = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="handleConvert" :disabled="!convertForm.name">{{ $t('lead.confirmConvertBtn') }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- Handoff Modal（MQL→SQL 交接） -->
    <Teleport to="body">
      <div v-if="showHandoff" class="modal-overlay" @click.self="showHandoff = false">
        <div class="modal" style="width:420px;">
          <div class="modal-header">
            <h3>{{ $t('lead.handoffModalTitle') }}</h3>
            <button class="btn-ghost btn-icon" @click="showHandoff = false">✕</button>
          </div>
          <div class="modal-body">
            <p style="margin-bottom:12px;color:var(--text-secondary);">{{ $t('lead.handoffModalDesc', { name: lead.companyName }) }}</p>
            <div class="form-group">
              <label class="form-label">{{ $t('lead.handoffReceiver') }}{{ $t('lead.requiredMark') }}</label>
              <select class="form-input" v-model="handoffUserId">
                <option value="">{{ $t('common.select') }}</option>
                <option v-for="u in salesUsers" :key="u.id" :value="u.id">{{ u.name }}（{{ u.username }}）</option>
              </select>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showHandoff = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="createHandoff" :disabled="!handoffUserId">{{ $t('lead.confirmHandoff') }}</button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>

  <div v-else-if="dataStore.loaded" style="text-align:center;padding:60px;">
    <p style="color:var(--text-tertiary);margin-bottom:12px;">{{ $t('lead.notFound') }}</p>
    <router-link to="/leads" class="btn btn-outline">{{ $t('lead.backToLeads') }}</router-link>
  </div>

  <div v-else style="text-align:center;padding:60px;color:var(--text-tertiary);">{{ $t('common.loading') }}</div>
</template>

<script setup>
import { ref, computed, onMounted, reactive } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useDataStore } from '@/stores/data'
import { api, useAppStore } from '@/stores/app'
import { useToast } from '@/composables/useToast'

const route = useRoute()
const router = useRouter()
const { t } = useI18n()
const dataStore = useDataStore()
const appStore = useAppStore()
const toast = useToast()

const currentUserId = computed(() => appStore.user?.id || '')

const showScoreEdit = ref(false)
const showFuForm = ref(false)
const showTagInput = ref(false)
const showAssign = ref(false)
const showConvert = ref(false)
const showHandoff = ref(false)
const scoreValue = ref(0)
const aiScoring = ref(false)
const newTag = ref('')
const assignUserId = ref('')
const handoffUserId = ref('')
const salesUsers = ref([])

// 增量4 获客线：资格判定 / 行为 / 评分历史 / 交接
const bant = reactive({ budget: '', authority: '', need: '', timeline: '' })
const behaviors = ref([])
const scoreHistory = ref([])
const handoffs = ref([])
const behaviorType = ref('page_view')
const behaviorDetail = ref('')
const pendingHandoff = computed(() =>
  handoffs.value.find((h) => h.status === 'pending' || h.status === 'returned') || null)

function behaviorLabel(t2) {
  const map = {
    page_view: 'lead.behaviorPageView', pricing_view: 'lead.behaviorPricingView', download: 'lead.behaviorDownload',
    event_attend: 'lead.behaviorEventAttend', inquiry: 'lead.behaviorInquiry', email_open: 'lead.behaviorEmailOpen', email_click: 'lead.behaviorEmailClick'
  }
  return map[t2] ? t(map[t2]) : t2
}

async function loadMarketingData() {
  const id = route.params.id
  const [b, s, h] = await Promise.all([
    api.get(`/leads/${id}/behaviors`).catch(() => null),
    api.get(`/leads/${id}/score-history`).catch(() => null),
    api.get(`/lead-handoffs?leadId=${id}`).catch(() => null)
  ])
  behaviors.value = b?.data?.data || []
  scoreHistory.value = s?.data?.data || []
  handoffs.value = h?.data?.data || []
  if (lead.value?.bant) Object.assign(bant, lead.value.bant)
}

async function confirmMQL() {
  try {
    await api.post(`/leads/${lead.value.id}/mql/confirm`)
    toast.success(t('lead.mqlConfirmed'))
    await dataStore.fetchLeads()
    await loadMarketingData()
  } catch (e) {
    toast.error(e.response?.data?.message || t('lead.toastOperationFailed'))
  }
}

async function submitBant() {
  try {
    const res = await api.post(`/leads/${lead.value.id}/bant`, { ...bant })
    const qualified = res.data?.data?.qualified
    toast.success(qualified ? t('lead.bantQualified') : t('lead.bantRecorded'))
    await dataStore.fetchLeads()
    await loadMarketingData()
  } catch (e) {
    toast.error(e.response?.data?.message || t('lead.submitFailed'))
  }
}

async function addBehavior() {
  try {
    await api.post(`/leads/${lead.value.id}/behaviors`, { type: behaviorType.value, detail: behaviorDetail.value })
    behaviorDetail.value = ''
    toast.success(t('lead.behaviorRecorded'))
    await dataStore.fetchLeads()
    await loadMarketingData()
  } catch (e) {
    toast.error(e.response?.data?.message || t('lead.behaviorRecordFailed'))
  }
}

async function createHandoff() {
  try {
    await api.post(`/leads/${lead.value.id}/handoff`, { toUserId: handoffUserId.value })
    toast.success(t('lead.handoffCreated'))
    showHandoff.value = false
    await loadMarketingData()
  } catch (e) {
    toast.error(e.response?.data?.message || t('lead.handoffCreateFailed'))
  }
}

async function acceptHandoff() {
  await api.post(`/lead-handoffs/${pendingHandoff.value.id}/accept`)
  toast.success(t('lead.handoffAccepted'))
  await dataStore.fetchLeads()
  await loadMarketingData()
}

async function returnHandoff() {
  const reason = prompt(t('lead.handoffReturnPrompt'))
  if (!reason) return
  try {
    await api.post(`/lead-handoffs/${pendingHandoff.value.id}/return`, { reason })
    toast.success(t('lead.handoffReturned'))
    await loadMarketingData()
  } catch (e) {
    toast.error(e.response?.data?.message || t('lead.handoffReturnFailed'))
  }
}

async function resolveHandoff(action) {
  try {
    await api.post(`/lead-handoffs/${pendingHandoff.value.id}/resolve`, { action })
    toast.success(action === 'renurture' ? t('lead.handoffRenurtured') : t('lead.handoffClosed'))
    await dataStore.fetchLeads()
    await loadMarketingData()
  } catch (e) {
    toast.error(e.response?.data?.message || t('lead.handoffResolveFailed'))
  }
}

const fuForm = reactive({
  type: 'call', content: '', feedback: '', nextStep: ''
})
const convertForm = reactive({
  name: '', type: 'enterprise', level: 'A', industry: ''
})

const lead = computed(() => {
  const id = route.params.id
  return dataStore.leads.find(l => l.id === id) || null
})

onMounted(async () => {
  if (!dataStore.loaded) {
    try { await dataStore.ensure(['leads', 'leadSources']) } catch (e) { toast.error(t('lead.toastLoadFailed')) }
  } else {
    await dataStore.fetchLeads()
  }
  try {
    const res = await api.get('/users/lookup')
    salesUsers.value = res.data?.data || []
  } catch (e) { /* non-critical */ }
  scoreValue.value = lead.value?.score || 0
  if (lead.value) {
    convertForm.name = lead.value.companyName
    convertForm.industry = lead.value.industry || ''
  }
  try { await loadMarketingData() } catch (e) { /* non-critical */ }
})

const statusLabel = computed(() => {
  const map = { new: 'lead.status_new', assigned: 'lead.status_assigned', following: 'lead.status_following', converted: 'lead.status_converted', closed: 'lead.status_closed' }
  const k = map[lead.value?.status]
  return k ? t(k) : lead.value?.status
})

const statusBadgeCls = computed(() => {
  const map = { new: 'badge-info', assigned: 'badge-neutral', following: 'badge-warning', converted: 'badge-success', closed: 'badge-danger' }
  return map[lead.value?.status] || ''
})

const gradeLabel = computed(() => {
  const map = { hot: 'lead.grade_hot', warm: 'lead.grade_warm', cold: 'lead.grade_cold' }
  const k = map[lead.value?.grade]
  return k ? t(k) : lead.value?.grade
})

const scoreColor = computed(() => {
  const s = lead.value?.score || 0
  if (s >= 80) return '#10b981'
  if (s >= 50) return '#f59e0b'
  return '#ef4444'
})

function scaleLabel(s) {
  const map = { large: 'lead.scale_large', medium: 'lead.scale_medium', small: 'lead.scale_small' }
  return map[s] ? t(map[s]) : (s || '—')
}

function sourceCategoryLabel(key) {
  const cat = dataStore.leadSources.find(s => s.key === key)
  return cat ? cat.label : key || '—'
}

function sourceOptionLabel(primary, secondary) {
  const cat = dataStore.leadSources.find(s => s.key === primary)
  if (!cat) return secondary || '—'
  const opt = cat.children.find(c => c.key === secondary)
  return opt ? opt.label : secondary || '—'
}

function fuTypeLabel(type) {
  const map = { call: 'lead.type_call', email: 'lead.type_email', wechat: 'lead.type_wechat', visit: 'lead.type_visit', message: 'lead.type_message' }
  return map[type] ? t(map[type]) : type
}

async function updateScore() {
  try {
    await dataStore.scoreLead(lead.value.id, scoreValue.value)
    toast.success(t('lead.scoreUpdated'))
    showScoreEdit.value = false
  } catch (e) {
    toast.error(t('lead.updateFailed'))
  }
}

async function runAIScore() {
  aiScoring.value = true
  try {
    const res = await api.post(`/leads/${lead.value.id}/ai-score`)
    const d = res.data?.data || {}
    toast.success(t('lead.aiScoreDone', { score: d.aiScore ?? '-' }))
    await dataStore.fetchLeads()
  } catch (e) {
    toast.error(e.response?.data?.message || t('lead.aiScoreFailed'))
  } finally {
    aiScoring.value = false
  }
}

async function addTag() {
  if (!newTag.value.trim()) return
  const tags = [...(lead.value.tags || []), newTag.value.trim()]
  try {
    await dataStore.updateLead(lead.value.id, { tags })
    newTag.value = ''
    showTagInput.value = false
    toast.success(t('lead.tagAdded'))
  } catch (e) {
    toast.error(t('lead.addFailed'))
  }
}

async function addFollowUp() {
  if (!fuForm.content) return
  try {
    await dataStore.createLeadFollowUp(lead.value.id, { ...fuForm })
    fuForm.content = ''; fuForm.feedback = ''; fuForm.nextStep = ''
    showFuForm.value = false
    toast.success(t('lead.followUpAdded'))
  } catch (e) {
    toast.error(t('lead.addFailed'))
  }
}

async function handleAssign() {
  const user = salesUsers.value.find(u => u.id === assignUserId.value)
  if (!user) return
  try {
    await dataStore.assignLead(lead.value.id, user.id, user.name)
    toast.success(t('lead.assignSuccess'))
    showAssign.value = false
  } catch (e) {
    toast.error(t('lead.toastAssignFailed'))
  }
}

async function handleReclaim() {
  if (!confirm(t('lead.confirmReclaim'))) return
  try {
    await dataStore.reclaimLead(lead.value.id)
    toast.success(t('lead.toastReclaimSuccess'))
  } catch (e) {
    toast.error(t('lead.toastReclaimFailed'))
  }
}

async function handleConvert() {
  if (!convertForm.name) return
  try {
    const result = await dataStore.convertLead(lead.value.id, { ...convertForm })
    toast.success(t('lead.convertSuccess'))
    showConvert.value = false
    if (result.customer?.id) {
      router.push(`/customers/${result.customer.id}`)
    }
  } catch (e) {
    toast.error(t('lead.convertFailedShort'))
  }
}

// ── Verify / Clean / Autocomplete ──
async function handleVerify() {
  try {
    await dataStore.verifyLead(lead.value.id, 'phone')
    toast.success(t('lead.verifySuccess'))
  } catch (e) { toast.error(t('lead.toastVerifyFailed')) }
}

async function handleAutoComplete() {
  try {
    const res = await dataStore.autoCompleteLead(lead.value.id)
    toast.success(t('lead.toastAutoCompleteSuccess', { fields: res.completedFields?.join('、') }))
  } catch (e) { toast.error(t('lead.toastAutoCompleteFailed')) }
}

function cleaningLabel(status) {
  const m = { needs_cleaning: 'lead.cleaningNeedsClean', invalid_phone: 'lead.cleaningInvalidPhone', wrong_industry: 'lead.cleaningWrongIndustry', no_demand: 'lead.cleaningNoDemand', duplicate: 'lead.cleaningDuplicate' }
  return m[status] ? t(m[status]) : status
}
function verifyMethodLabel(method) {
  const m = { phone: 'lead.verifyMethodPhone', sms: 'lead.verifyMethodSms', email: 'lead.verifyMethodEmail' }
  return m[method] ? t(m[method]) : method
}
</script>

<style scoped>
.detail-grid {
  display: grid; grid-template-columns: 1fr 360px; gap: 16px; align-items: start;
}
@media (max-width: 900px) {
  .detail-grid { grid-template-columns: 1fr; }
}

.card {
  background: var(--bg-card, #fff); border-radius: 10px;
  padding: 20px; border: 1px solid var(--border-color, #e5e7eb);
}
.card-title {
  font-size: 14px; font-weight: 600; margin: 0 0 12px;
  color: var(--text-primary);
}

.status-score-row {
  display: flex; justify-content: space-between; align-items: center;
  flex-wrap: wrap; gap: 12px;
}
.score-display-lg { display: flex; flex-direction: column; align-items: flex-end; gap: 4px; }
.score-bar-lg { width: 120px; height: 6px; border-radius: 3px; background: var(--bg-secondary); overflow: hidden; }
.score-fill-lg { height: 100%; border-radius: 3px; transition: width .3s; }

.info-grid {
  display: grid; grid-template-columns: 1fr 1fr; gap: 8px 24px;
}
.info-item {
  display: flex; flex-direction: column; gap: 2px;
  padding: 6px 0; border-bottom: 1px solid var(--border-color, #f3f4f6);
}
.info-label {
  font-size: 12px; color: var(--text-tertiary); text-transform: uppercase; letter-spacing: .5px;
}
.info-value { font-size: 14px; color: var(--text-primary); word-break: break-all; }

.tags-row { display: flex; flex-wrap: wrap; gap: 6px; align-items: center; }
.tag-badge {
  font-size: 12px; padding: 3px 10px; border-radius: 12px;
  background: #ede9fe; color: #7c3aed;
}
.add-tag-btn {
  font-size: 12px; padding: 3px 10px;
  background: none; border: 1px dashed var(--border-color); border-radius: 12px;
  cursor: pointer; color: var(--text-tertiary);
}

.fu-form {
  background: var(--bg-secondary, #f9fafb); border-radius: 8px;
  padding: 12px; margin-bottom: 12px;
}
.fu-timeline { position: relative; padding-left: 24px; }
.fu-timeline::before {
  content: ''; position: absolute; left: 7px; top: 0; bottom: 0;
  width: 2px; background: var(--border-color);
}
.fu-item { position: relative; margin-bottom: 16px; }
.fu-marker {
  position: absolute; left: -24px; top: 4px;
  width: 16px; height: 16px; border-radius: 50%;
  border: 2px solid var(--bg-card); z-index: 1;
}
.fu-call { background: #3b82f6; }
.fu-email { background: #8b5cf6; }
.fu-wechat { background: #10b981; }
.fu-visit { background: #f59e0b; }
.fu-message { background: #06b6d4; }
.fu-body { padding-left: 8px; }
.fu-header { display: flex; justify-content: space-between; margin-bottom: 4px; }
.fu-type { font-size: 12px; font-weight: 600; color: #3b82f6; }
.fu-date { font-size: 12px; color: var(--text-tertiary); }
.fu-content { font-size: 14px; color: var(--text-primary); line-height: 1.5; }
.fu-feedback { font-size: 13px; color: var(--text-secondary); margin-top: 4px; font-style: italic; }
.fu-next { font-size: 12px; color: #3b82f6; margin-top: 4px; }

.grade-badge {
  font-size: 12px; padding: 2px 8px; border-radius: 4px;
}
.grade-hot { background: #fef2f2; color: #dc2626; }
.grade-warm { background: #fffbeb; color: #d97706; }
.grade-cold { background: #f3f4f6; color: #6b7280; }
.ai-score-box { margin-top: 12px; padding: 10px 12px; border-radius: 8px; background: var(--bg-secondary); }

.back-link { font-size: 13px; color: #3b82f6; text-decoration: none; }

/* Modals */
.modal-overlay {
  position: fixed; inset: 0; z-index: 1000;
  background: rgba(0,0,0,.45); backdrop-filter: blur(4px);
  display: grid; place-items: center;
}
.modal-card {
  background: var(--bg-card, #fff); border-radius: 12px;
  max-width: 92vw; max-height: 90vh; overflow-y: auto;
  box-shadow: 0 20px 60px rgba(0,0,0,.2);
}
.modal-header {
  display: flex; justify-content: space-between; align-items: center;
  padding: 20px 24px 0;
}
.modal-header h3 { font-size: 16px; font-weight: 600; margin: 0; }
.modal-body { padding: 20px 24px; }
.modal-footer {
  display: flex; justify-content: flex-end; gap: 8px;
  padding: 0 24px 20px;
}
.form-row { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; }

.cleaning-badge {
  display: inline-block; padding: 2px 8px; border-radius: 10px; font-size: 11px; font-weight: 500;
}
.cleaning-needs_cleaning { background: #fef3c7; color: #92400e; }
.cleaning-invalid_phone { background: #fee2e2; color: #991b1b; }
.cleaning-wrong_industry { background: #fef3c7; color: #92400e; }
.cleaning-no_demand { background: #e5e7eb; color: #374151; }
.cleaning-duplicate { background: #fee2e2; color: #991b1b; }
.sla-over { color: #dc2626; font-weight: 500; }

.timeline-item {
  display: flex; align-items: center; gap: 10px;
  padding: 8px 0; border-bottom: 1px dashed var(--border-color);
}
.timeline-item:last-child { border-bottom: none; }
</style>
