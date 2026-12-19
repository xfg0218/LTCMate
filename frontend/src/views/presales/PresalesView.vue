<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ $t('presales.title') }}</h1>
        <p class="page-subtitle">{{ $t('presales.subtitle', { from: 122, to: 176 }) }}</p>
      </div>
      <div class="page-actions">
        <select class="form-input" v-model="oppFilter" style="min-width:260px;">
          <option value="">{{ $t('presales.allOpp') }}</option>
          <option v-for="opp in dataStore.opportunities" :key="opp.id" :value="opp.id">
            {{ opp.customerName || '—' }} — {{ opp.name }}
          </option>
        </select>
        <button class="btn btn-outline btn-sm" :disabled="!oppFilter" :title="oppFilter ? $t('presales.maskedTip') : $t('presales.selectOppFirst')" @click="openMaskedPreview">{{ $t('presales.maskedPreview') }}</button>
      </div>
    </div>

    <div class="presales-tabs">
      <button v-for="tab in tabs" :key="tab.key" class="presales-tab" :class="{ active: activeTab === tab.key }" @click="switchTab(tab.key)">
        {{ tab.label }}
        <span class="tab-count">{{ tabCount(tab.key) }}</span>
      </button>
    </div>

    <LoadingSpinner v-if="loading" :text="$t('common.loading')" />

    <!-- ══ 调研任务 + 调研记录 ══ -->
    <template v-else-if="activeTab === 'research'">
      <div class="section-head">
        <h3 class="section-title">{{ $t('presales.research.taskSection') }}</h3>
        <button class="btn btn-primary btn-sm" @click="openResearchTaskModal()">{{ $t('presales.research.addTask') }}</button>
      </div>
      <div class="table-wrap">
        <table class="table">
          <thead><tr><th>{{ $t('presales.label.title') }}</th><th>{{ $t('presales.label.opp') }}</th><th>{{ $t('presales.research.method') }}</th><th>{{ $t('presales.research.plannedTime') }}</th><th>{{ $t('presales.label.assignee') }}</th><th>{{ $t('presales.label.status') }}</th><th></th></tr></thead>
          <tbody>
            <tr v-if="researchTasks.length === 0"><td colspan="7" class="empty-cell">{{ $t('presales.research.noTasks') }}</td></tr>
            <tr v-for="rt in researchTasks" :key="rt.id">
              <td><span class="table-link" @click="openResearchTaskModal(rt)">{{ rt.title }}</span></td>
              <td>{{ oppName(rt.opportunityId) }}</td>
              <td>{{ researchTypeLabel(rt.researchType) }}</td>
              <td>{{ rt.plannedAt || '—' }}</td>
              <td>{{ rt.assigneeName || '—' }}</td>
              <td><span class="status-pill" :class="'st-' + rt.status">{{ researchTaskStatusLabel(rt.status) }}</span></td>
              <td class="row-actions" @click.stop>
                <button class="btn-ghost btn-sm" @click="openResearchTaskModal(rt)">✎</button>
                <button class="btn-ghost btn-sm" @click="removeResearchTask(rt)">✕</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <div class="section-head" style="margin-top:28px;">
        <h3 class="section-title">{{ $t('presales.research.recordSection') }}</h3>
        <button class="btn btn-primary btn-sm" @click="openResearchRecordModal()">{{ $t('presales.research.addRecord') }}</button>
      </div>
      <div class="table-wrap">
        <table class="table">
          <thead><tr><th>{{ $t('presales.label.title') }}</th><th>{{ $t('presales.label.opp') }}</th><th>{{ $t('presales.label.type') }}</th><th>{{ $t('presales.research.targetLevel') }}</th><th>{{ $t('presales.research.keyReq') }}</th><th>{{ $t('presales.research.researchTime') }}</th><th></th></tr></thead>
          <tbody>
            <tr v-if="researchRecords.length === 0"><td colspan="7" class="empty-cell">{{ $t('presales.research.noRecords') }}</td></tr>
            <tr v-for="rr in researchRecords" :key="rr.id">
              <td><span class="table-link" @click="openResearchRecordModal(rr)">{{ rr.title || $t('presales.unnamed') }}</span></td>
              <td>{{ oppName(rr.opportunityId) }}</td>
              <td>{{ researchTypeLabel(rr.recordType) }}</td>
              <td>{{ roleLabel(rr.intervieweeRole) }}</td>
              <td><span class="tag" v-for="(k, i) in (rr.keyRequirements || []).slice(0, 2)" :key="i">{{ k }}</span><span v-if="(rr.keyRequirements || []).length > 2" class="tag">+{{ rr.keyRequirements.length - 2 }}</span></td>
              <td>{{ rr.researchedAt || '—' }}</td>
              <td class="row-actions" @click.stop>
                <button v-if="rr.recordingFile && rr.transcribeStatus !== 'done'" class="btn-ghost btn-sm" @click="transcribeRecord(rr)">{{ $t('presales.research.transcribe') }}</button>
                <button v-if="rr.transcript" class="btn-ghost btn-sm" @click="viewTranscript(rr)">{{ $t('presales.research.transcript') }}</button>
                <button class="btn-ghost btn-sm" @click="openResearchRecordModal(rr)">✎</button>
                <button class="btn-ghost btn-sm" @click="removeResearchRecord(rr)">✕</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- ══ 问卷分发（#125） ══ -->
    <template v-else-if="activeTab === 'surveys'">
      <SurveyPanel :opportunity-id="oppFilter" />
    </template>

    <!-- ══ 方案库 ══ -->
    <template v-else-if="activeTab === 'solutions'">
      <div class="section-head">
        <h3 class="section-title">{{ $t('presales.solutions.section') }}</h3>
        <button class="btn btn-primary btn-sm" @click="openSolutionModal()">{{ $t('presales.solutions.add') }}</button>
      </div>
      <div class="table-wrap">
        <table class="table">
          <thead><tr><th>{{ $t('presales.solutions.solTitle') }}</th><th>{{ $t('presales.label.opp') }}</th><th>{{ $t('presales.label.type') }}</th><th>{{ $t('presales.label.version') }}</th><th>{{ $t('presales.label.review') }}</th><th>{{ $t('presales.label.status') }}</th><th></th></tr></thead>
          <tbody>
            <tr v-if="solutions.length === 0"><td colspan="7" class="empty-cell">{{ $t('presales.solutions.noData') }}</td></tr>
            <tr v-for="s in solutions" :key="s.id">
              <td><span class="table-link" @click="openSolutionModal(s)">{{ s.title }}</span></td>
              <td>{{ oppName(s.opportunityId) }}</td>
              <td>{{ solutionTypeLabel(s.solutionType) }}</td>
              <td>{{ s.version }}</td>
              <td>
                <span v-if="(s.reviews || []).length === 0" class="text-dim">{{ $t('presales.opt.notReviewed') }}</span>
                <span v-else class="tag">{{ $t('presales.opt.reviewTimes', { count: (s.reviews || []).length }) }}</span>
              </td>
              <td><span class="status-pill" :class="'st-' + s.status">{{ solutionStatusLabel(s.status) }}</span></td>
              <td class="row-actions" @click.stop>
                <button class="btn-ghost btn-sm" @click="openReviewModal(s)">{{ $t('presales.label.review') }}</button>
                <button class="btn-ghost btn-sm" @click="generatePPT(s)">PPT</button>
                <button v-if="s.status === 'approved'" class="btn-ghost btn-sm" @click="sendSolution(s)">{{ $t('presales.solutions.sendCustomer') }}</button>
                <button class="btn-ghost btn-sm" @click="openSolutionModal(s)">✎</button>
                <button class="btn-ghost btn-sm" @click="removeSolution(s)">✕</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- ══ 产品演示 ══ -->
    <template v-else-if="activeTab === 'demos'">
      <div class="section-head">
        <h3 class="section-title">{{ $t('presales.demos.section') }}</h3>
        <button class="btn btn-primary btn-sm" @click="openDemoModal()">{{ $t('presales.demos.add') }}</button>
      </div>
      <div class="table-wrap">
        <table class="table">
          <thead><tr><th>{{ $t('presales.demos.demoTitle') }}</th><th>{{ $t('presales.label.opp') }}</th><th>{{ $t('presales.label.type') }}</th><th>{{ $t('presales.demos.demoTime') }}</th><th>{{ $t('presales.demos.rehearsal') }}</th><th>{{ $t('presales.label.environment') }}</th><th>{{ $t('presales.label.feedback') }}</th><th>{{ $t('presales.label.status') }}</th><th></th></tr></thead>
          <tbody>
            <tr v-if="demos.length === 0"><td colspan="9" class="empty-cell">{{ $t('presales.demos.noData') }}</td></tr>
            <tr v-for="d in demos" :key="d.id">
              <td><span class="table-link" @click="openDemoModal(d)">{{ d.title }}</span></td>
              <td>{{ oppName(d.opportunityId) }}</td>
              <td>{{ d.demoType === 'second' ? $t('presales.opt.secondDemo') : $t('presales.opt.firstDemo') }}</td>
              <td>{{ d.scheduledAt || '—' }}</td>
              <td>{{ d.rehearsed ? $t('presales.opt.rehearsed') : $t('presales.opt.notRehearsed') }}</td>
              <td>
                <span v-if="d.envStatus === 'running'" class="status-pill st-in_progress" :title="$t('presales.env.expireAt', { date: d.envExpireAt || '—' })">{{ $t('presales.opt.running') }}</span>
                <span v-else-if="d.envStatus === 'recycled'" class="status-pill st-cancelled">{{ $t('presales.opt.recycled') }}</span>
                <span v-else class="text-dim">{{ $t('presales.opt.notDeployed') }}</span>
              </td>
              <td><span v-if="(d.feedbacks || []).length" class="tag">{{ $t('presales.opt.items', { count: d.feedbacks.length }) }}</span><span v-else class="text-dim">—</span></td>
              <td><span class="status-pill" :class="'st-' + d.status">{{ demoStatusLabel(d.status) }}</span></td>
              <td class="row-actions" @click.stop>
                <button v-if="d.envStatus !== 'running'" class="btn-ghost btn-sm" @click="deployEnv('demo', d)">{{ $t('presales.env.deploy') }}</button>
                <button v-else class="btn-ghost btn-sm" @click="recycleEnv('demo', d)">{{ $t('presales.env.recycle') }}</button>
                <button class="btn-ghost btn-sm" @click="openDemoModal(d)">✎</button>
                <button class="btn-ghost btn-sm" @click="removeDemo(d)">✕</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- ══ POC 验证 ══ -->
    <template v-else-if="activeTab === 'poc'">
      <div class="section-head">
        <h3 class="section-title">{{ $t('presales.poc.section') }}</h3>
        <button class="btn btn-primary btn-sm" @click="openPocModal()">{{ $t('presales.poc.add') }}</button>
      </div>
      <div class="table-wrap">
        <table class="table">
          <thead><tr><th>{{ $t('presales.poc.pocName') }}</th><th>{{ $t('presales.label.opp') }}</th><th>{{ $t('presales.label.period') }}</th><th>{{ $t('presales.poc.successCriteria') }}</th><th>{{ $t('presales.label.cost') }}</th><th>{{ $t('presales.label.environment') }}</th><th>{{ $t('presales.poc.customerConfirm') }}</th><th>{{ $t('presales.label.status') }}</th><th></th></tr></thead>
          <tbody>
            <tr v-if="pocs.length === 0"><td colspan="9" class="empty-cell">{{ $t('presales.poc.noData') }}</td></tr>
            <tr v-for="p in pocs" :key="p.id">
              <td><span class="table-link" @click="openPocModal(p)">{{ p.name }}</span></td>
              <td>{{ oppName(p.opportunityId) }}</td>
              <td style="font-size:12px;">{{ p.startDate || '?' }} ~ {{ p.endDate || '?' }}</td>
              <td>
                <span v-if="(p.successCriteria || []).length" class="tag">{{ $t('presales.poc.criteriaProgress', { passed: criteriaPassed(p), total: p.successCriteria.length }) }}</span>
                <span v-else class="text-dim">{{ $t('presales.opt.undefined') }}</span>
              </td>
              <td style="text-align:right;">¥{{ Number(p.totalCost || 0).toLocaleString() }}</td>
              <td>
                <span v-if="p.envStatus === 'running'" class="status-pill st-in_progress" :title="$t('presales.env.expireAt', { date: p.envExpireAt || '—' })">{{ $t('presales.opt.running') }}</span>
                <span v-else-if="p.envStatus === 'recycled'" class="status-pill st-cancelled">{{ $t('presales.opt.recycled') }}</span>
                <span v-else class="text-dim">{{ $t('presales.opt.notDeployed') }}</span>
              </td>
              <td>{{ confirmLabel(p.customerConfirm) }}</td>
              <td><span class="status-pill" :class="'st-' + p.status">{{ pocStatusLabel(p.status) }}</span></td>
              <td class="row-actions" @click.stop>
                <button v-if="p.envStatus !== 'running'" class="btn-ghost btn-sm" @click="deployEnv('poc', p)">{{ $t('presales.env.deploy') }}</button>
                <button v-else class="btn-ghost btn-sm" @click="recycleEnv('poc', p)">{{ $t('presales.env.recycle') }}</button>
                <button class="btn-ghost btn-sm" @click="openPocDetail(p)">{{ $t('presales.poc.detailIssues') }}</button>
                <button v-if="p.status === 'completed' || p.status === 'in_progress'" class="btn-ghost btn-sm" @click="openConfirmModal(p)">{{ $t('presales.poc.customerConfirm') }}</button>
                <button class="btn-ghost btn-sm" @click="openPocModal(p)">✎</button>
                <button class="btn-ghost btn-sm" @click="removePoc(p)">✕</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>

      <!-- POC 问题面板 -->
      <template v-if="pocDetail">
        <div class="section-head" style="margin-top:28px;">
          <h3 class="section-title">{{ $t('presales.poc.issueSection', { name: pocDetail.name }) }}</h3>
          <button class="btn btn-primary btn-sm" @click="openIssueModal()">{{ $t('presales.poc.addIssue') }}</button>
        </div>
        <div class="table-wrap">
          <table class="table">
            <thead><tr><th>{{ $t('presales.poc.issue') }}</th><th>{{ $t('presales.label.severity') }}</th><th>{{ $t('presales.label.handler') }}</th><th>{{ $t('presales.label.status') }}</th><th></th></tr></thead>
            <tbody>
              <tr v-if="pocIssues.length === 0"><td colspan="5" class="empty-cell">{{ $t('presales.poc.noIssues') }}</td></tr>
              <tr v-for="iss in pocIssues" :key="iss.id">
                <td><span class="table-link" @click="openIssueModal(iss)">{{ iss.title }}</span></td>
                <td><span class="status-pill" :class="'sev-' + iss.severity">{{ severityLabel(iss.severity) }}</span></td>
                <td>{{ iss.assigneeName || '—' }}</td>
                <td>{{ issueStatusLabel(iss.status) }}</td>
                <td class="row-actions" @click.stop>
                  <button v-if="iss.status !== 'resolved' && iss.status !== 'closed'" class="btn-ghost btn-sm" @click="resolveIssue(iss)">{{ $t('presales.poc.markResolved') }}</button>
                  <button class="btn-ghost btn-sm" @click="openIssueModal(iss)">✎</button>
                  <button class="btn-ghost btn-sm" @click="removeIssue(iss)">✕</button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </template>
    </template>

    <!-- ══ 技术交流 ══ -->
    <template v-else-if="activeTab === 'exchange'">
      <div class="section-head">
        <h3 class="section-title">{{ $t('presales.exchange.section') }}</h3>
        <button class="btn btn-primary btn-sm" @click="openExchangeModal()">{{ $t('presales.exchange.add') }}</button>
      </div>
      <div class="table-wrap">
        <table class="table">
          <thead><tr><th>{{ $t('presales.label.topic') }}</th><th>{{ $t('presales.label.opp') }}</th><th>{{ $t('presales.label.type') }}</th><th>{{ $t('presales.label.conclusion') }}</th><th>{{ $t('presales.label.action') }}</th><th>{{ $t('presales.label.time') }}</th><th></th></tr></thead>
          <tbody>
            <tr v-if="exchanges.length === 0"><td colspan="7" class="empty-cell">{{ $t('presales.exchange.noData') }}</td></tr>
            <tr v-for="ex in exchanges" :key="ex.id">
              <td><span class="table-link" @click="openExchangeModal(ex)">{{ ex.topic }}</span></td>
              <td>{{ oppName(ex.opportunityId) }}</td>
              <td>{{ exchangeTypeLabel(ex.exchangeType) }}</td>
              <td class="cell-ellipsis">{{ ex.conclusions || '—' }}</td>
              <td><span v-if="(ex.actionItems || []).length" class="tag">{{ $t('presales.opt.items', { count: ex.actionItems.length }) }}</span><span v-else class="text-dim">—</span></td>
              <td>{{ ex.exchangedAt || '—' }}</td>
              <td class="row-actions" @click.stop>
                <button class="btn-ghost btn-sm" @click="openExchangeModal(ex)">✎</button>
                <button class="btn-ghost btn-sm" @click="removeExchange(ex)">✕</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- ══ 技术答疑 ══ -->
    <template v-else-if="activeTab === 'questions'">
      <div class="section-head">
        <h3 class="section-title">{{ $t('presales.questions.section') }}</h3>
        <button class="btn btn-primary btn-sm" @click="openQuestionModal()">{{ $t('presales.questions.add') }}</button>
      </div>
      <div class="table-wrap">
        <table class="table">
          <thead><tr><th>{{ $t('presales.label.question') }}</th><th>{{ $t('presales.label.type') }}</th><th>{{ $t('presales.label.opp') }}</th><th>{{ $t('presales.label.assignee') }}</th><th>{{ $t('presales.questions.due') }}</th><th>{{ $t('presales.label.status') }}</th><th></th></tr></thead>
          <tbody>
            <tr v-if="questions.length === 0"><td colspan="7" class="empty-cell">{{ $t('presales.questions.noData') }}</td></tr>
            <tr v-for="q in questions" :key="q.id">
              <td><span class="table-link" @click="openQuestionModal(q)">{{ q.question }}</span></td>
              <td>{{ questionTypeLabel(q.questionType) }}</td>
              <td>{{ q.opportunityId ? oppName(q.opportunityId) : $t('presales.opt.general') }}</td>
              <td>{{ q.assigneeName || '—' }}</td>
              <td>{{ q.dueDate || '—' }}</td>
              <td><span class="status-pill" :class="'st-' + q.status">{{ questionStatusLabel(q.status) }}</span></td>
              <td class="row-actions" @click.stop>
                <button v-if="q.status === 'open'" class="btn-ghost btn-sm" @click="openQuestionModal(q)">{{ $t('presales.questions.answer') }}</button>
                <button class="btn-ghost btn-sm" @click="removeQuestion(q)">✕</button>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- ══ 排期甘特（#138/#173） ══ -->
    <template v-else-if="activeTab === 'gantt'">
      <GanttPanel :opportunity-id="oppFilter" />
    </template>

    <!-- ══ 工作量与成本 ══ -->
    <template v-else-if="activeTab === 'cost'">
      <div class="section-head">
        <h3 class="section-title">{{ $t('presales.cost.section') }}</h3>
        <div style="display:flex;gap:8px;align-items:center;">
          <label class="form-label" style="margin:0;">{{ $t('presales.cost.hourlyRate') }}</label>
          <input class="form-input" type="number" v-model.number="hourlyRate" style="width:100px;" />
          <button class="btn btn-outline btn-sm" @click="loadCost">{{ $t('presales.cost.refresh') }}</button>
        </div>
      </div>
      <div class="table-wrap">
        <table class="table">
          <thead><tr><th>{{ $t('presales.label.opp') }}</th><th>{{ $t('presales.cost.taskCount') }}</th><th>{{ $t('presales.cost.workEntries') }}</th><th>{{ $t('presales.cost.totalHours') }}</th><th>{{ $t('presales.cost.laborCost') }}</th><th>{{ $t('presales.cost.pocCost') }}</th><th>{{ $t('presales.cost.totalInvest') }}</th></tr></thead>
          <tbody>
            <tr v-if="costItems.length === 0"><td colspan="7" class="empty-cell">{{ $t('presales.cost.noData') }}</td></tr>
            <tr v-for="ci in costItems" :key="ci.opportunityId">
              <td>{{ ci.opportunityName || ci.opportunityId }}</td>
              <td>{{ ci.taskCount }}</td>
              <td>{{ ci.workHourEntries }}</td>
              <td>{{ ci.totalHours }}</td>
              <td style="text-align:right;">¥{{ Number(ci.estimatedCost || 0).toLocaleString() }}</td>
              <td style="text-align:right;">¥{{ Number(ci.pocCost || 0).toLocaleString() }}</td>
              <td style="text-align:right;font-weight:700;color:var(--primary);">¥{{ Number(ci.totalPresalesCost || 0).toLocaleString() }}</td>
            </tr>
          </tbody>
        </table>
      </div>
      <p class="text-dim" style="margin-top:8px;font-size:12px;">{{ $t('presales.cost.formula') }}</p>
    </template>

    <!-- ═══════════ 弹窗们 ═══════════ -->
    <Teleport to="body">
      <!-- 调研任务 -->
      <div v-if="showRtModal" class="modal-overlay" @click.self="showRtModal = false">
        <div class="modal">
          <div class="modal-header"><h3>{{ rtForm.id ? $t('presales.modal.rtEdit') : $t('presales.modal.rtAdd') }}</h3><button class="btn-ghost btn-icon" @click="showRtModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-group"><label class="form-label">{{ $t('presales.modal.titleReq') }}</label><input class="form-input" v-model="rtForm.title" /></div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('presales.modal.linkedOppReq') }}</label>
                <select class="form-input" v-model="rtForm.opportunityId"><option value="">{{ $t('presales.label.selectOpp') }}</option><option v-for="o in dataStore.opportunities" :key="o.id" :value="o.id">{{ o.name }}</option></select>
              </div>
              <div class="form-group"><label class="form-label">{{ $t('presales.research.method') }}</label>
                <select class="form-input" v-model="rtForm.researchType"><option value="interview">{{ $t('presales.researchType.interview') }}</option><option value="onsite">{{ $t('presales.researchType.onsite') }}</option><option value="questionnaire">{{ $t('presales.researchType.questionnaire') }}</option><option value="remote">{{ $t('presales.researchType.remote') }}</option></select>
              </div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('presales.modal.planTime') }}</label><input class="form-input" type="date" v-model="rtForm.plannedAt" /></div>
              <div class="form-group"><label class="form-label">{{ $t('presales.modal.location') }}</label><input class="form-input" v-model="rtForm.location" /></div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('presales.modal.assignee') }}</label><input class="form-input" v-model="rtForm.assigneeName" /></div>
              <div class="form-group"><label class="form-label">{{ $t('presales.label.status') }}</label>
                <select class="form-input" v-model="rtForm.status"><option value="pending">{{ $t('presales.opt.pending') }}</option><option value="in_progress">{{ $t('presales.opt.inProgress') }}</option><option value="completed">{{ $t('presales.opt.completed') }}</option><option value="cancelled">{{ $t('presales.opt.cancelled') }}</option></select>
              </div>
            </div>
            <div class="form-group"><label class="form-label">{{ $t('presales.modal.background') }}</label><textarea class="form-input" rows="2" v-model="rtForm.background"></textarea></div>
            <div class="form-group"><label class="form-label">{{ $t('presales.modal.outline') }}</label><textarea class="form-input" rows="3" v-model="rtForm.outline"></textarea></div>
            <div class="form-group"><label class="form-label">{{ $t('presales.modal.participantsSplit') }}</label><input class="form-input" v-model="rtForm.participantsText" :placeholder="$t('presales.modal.participantsPh')" /></div>
          </div>
          <div class="modal-footer"><button class="btn btn-outline" @click="showRtModal = false">{{ $t('common.cancel') }}</button><button class="btn btn-primary" :disabled="!rtForm.title || !rtForm.opportunityId || saving" @click="saveResearchTask">{{ saving ? $t('common.saving') : $t('common.save') }}</button></div>
        </div>
      </div>

      <!-- 调研记录 -->
      <div v-if="showRrModal" class="modal-overlay" @click.self="showRrModal = false">
        <div class="modal">
          <div class="modal-header"><h3>{{ rrForm.id ? $t('presales.modal.rrEdit') : $t('presales.modal.rrAdd') }}</h3><button class="btn-ghost btn-icon" @click="showRrModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-group"><label class="form-label">{{ $t('presales.label.title') }}</label><input class="form-input" v-model="rrForm.title" /></div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('presales.modal.linkedOppReq') }}</label>
                <select class="form-input" v-model="rrForm.opportunityId"><option value="">{{ $t('presales.label.selectOpp') }}</option><option v-for="o in dataStore.opportunities" :key="o.id" :value="o.id">{{ o.name }}</option></select>
              </div>
              <div class="form-group"><label class="form-label">{{ $t('presales.modal.recordType') }}</label>
                <select class="form-input" v-model="rrForm.recordType"><option value="interview">{{ $t('presales.researchType.interview') }}</option><option value="onsite">{{ $t('presales.researchType.onsite') }}</option><option value="questionnaire">{{ $t('presales.researchType.questionnaire') }}</option><option value="remote">{{ $t('presales.researchType.remote') }}</option><option value="other">{{ $t('presales.researchType.other') }}</option></select>
              </div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('presales.modal.intervieweeRole') }}</label>
                <select class="form-input" v-model="rrForm.intervieweeRole"><option value="">—</option><option value="management">{{ $t('presales.opt.management') }}</option><option value="business">{{ $t('presales.opt.business') }}</option><option value="technical">{{ $t('presales.opt.technical') }}</option></select>
              </div>
              <div class="form-group"><label class="form-label">{{ $t('presales.modal.interviewee') }}</label><input class="form-input" v-model="rrForm.interviewee" /></div>
            </div>
            <div class="form-group"><label class="form-label">{{ $t('presales.modal.rrContent') }}</label><textarea class="form-input" rows="4" v-model="rrForm.content"></textarea></div>
            <div class="form-group"><label class="form-label">{{ $t('presales.modal.keyReqLines') }}</label><textarea class="form-input" rows="3" v-model="rrForm.keyRequirementsText"></textarea></div>
            <div class="form-group"><label class="form-label">{{ $t('presales.modal.issueLines') }}</label><textarea class="form-input" rows="2" v-model="rrForm.issuesText"></textarea></div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('presales.research.researchTime') }}</label><input class="form-input" type="date" v-model="rrForm.researchedAt" /></div>
              <div class="form-group"><label class="form-label">{{ $t('presales.modal.nextAction') }}</label><input class="form-input" v-model="rrForm.nextAction" /></div>
            </div>
            <div class="form-group"><label class="form-label">{{ $t('presales.modal.recordingFile') }}</label><input class="form-input" v-model="rrForm.recordingFile" :placeholder="$t('presales.modal.recordingPh')" /></div>
          </div>
          <div class="modal-footer"><button class="btn btn-outline" @click="showRrModal = false">{{ $t('common.cancel') }}</button><button class="btn btn-primary" :disabled="!rrForm.opportunityId || saving" @click="saveResearchRecord">{{ saving ? $t('common.saving') : $t('common.save') }}</button></div>
        </div>
      </div>

      <!-- 方案 -->
      <div v-if="showSolModal" class="modal-overlay" @click.self="showSolModal = false">
        <div class="modal modal-wide">
          <div class="modal-header"><h3>{{ solForm.id ? $t('presales.modal.solEdit') : $t('presales.modal.solAdd') }}</h3><button class="btn-ghost btn-icon" @click="showSolModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('presales.modal.solTitleReq') }}</label><input class="form-input" v-model="solForm.title" /></div>
              <div class="form-group"><label class="form-label">{{ $t('presales.modal.linkedOppReq') }}</label>
                <select class="form-input" v-model="solForm.opportunityId"><option value="">{{ $t('presales.label.selectOpp') }}</option><option v-for="o in dataStore.opportunities" :key="o.id" :value="o.id">{{ o.name }}</option></select>
              </div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('presales.modal.solType') }}</label>
                <select class="form-input" v-model="solForm.solutionType">
                  <option value="overall">{{ $t('presales.solutionType.overall') }}</option><option value="architecture">{{ $t('presales.solutionType.architecture') }}</option><option value="functional">{{ $t('presales.solutionType.functional') }}</option><option value="integration">{{ $t('presales.solutionType.integration') }}</option><option value="data">{{ $t('presales.solutionType.data') }}</option><option value="security">{{ $t('presales.solutionType.security') }}</option><option value="performance">{{ $t('presales.solutionType.performance') }}</option><option value="implementation">{{ $t('presales.solutionType.implementation') }}</option><option value="training">{{ $t('presales.solutionType.training') }}</option><option value="operations">{{ $t('presales.solutionType.operations') }}</option>
                </select>
              </div>
              <div class="form-group"><label class="form-label">{{ $t('presales.modal.versionLabel') }}</label><input class="form-input" v-model="solForm.version" placeholder="V1.0" /></div>
            </div>
            <div class="form-group"><label class="form-label">{{ $t('presales.modal.solContent') }}</label><textarea class="form-input" rows="8" v-model="solForm.content"></textarea></div>
            <div class="form-group"><label class="form-label">{{ $t('presales.modal.coverageNote') }}</label><input class="form-input" v-model="solForm.coverageNote" :placeholder="$t('presales.modal.coveragePh')" /></div>
            <div v-if="solForm.id" class="form-group">
              <label class="form-label">{{ $t('presales.modal.changeLog') }}</label>
              <div class="form-row">
                <input class="form-input" v-model="solForm.changeText" :placeholder="$t('presales.modal.changeText')" />
                <input class="form-input" v-model="solForm.changeReason" :placeholder="$t('presales.modal.changeReason')" />
              </div>
            </div>
          </div>
          <div class="modal-footer"><button class="btn btn-outline" @click="showSolModal = false">{{ $t('common.cancel') }}</button><button class="btn btn-primary" :disabled="!solForm.title || !solForm.opportunityId || saving" @click="saveSolution">{{ saving ? $t('common.saving') : $t('common.save') }}</button></div>
        </div>
      </div>

      <!-- 方案评审 -->
      <div v-if="showReviewModal" class="modal-overlay" @click.self="showReviewModal = false">
        <div class="modal">
          <div class="modal-header"><h3>{{ $t('presales.modal.reviewTitle', { title: reviewTarget?.title }) }}</h3><button class="btn-ghost btn-icon" @click="showReviewModal = false">✕</button></div>
          <div class="modal-body">
            <div v-if="(reviewTarget?.reviews || []).length" style="margin-bottom:12px;">
              <div v-for="(r, i) in reviewTarget.reviews" :key="i" class="review-item">
                <span class="status-pill" :class="r.conclusion === 'passed' ? 'st-approved' : r.conclusion === 'rejected' ? 'st-rejected' : 'st-reviewing'">{{ reviewConclusionLabel(r.conclusion) }}</span>
                <span style="font-weight:600;">{{ r.reviewer }}</span>
                <span class="text-dim">{{ r.reviewedAt }}</span>
                <div class="text-dim" style="width:100%;">{{ r.comments }}</div>
              </div>
            </div>
            <div class="form-group"><label class="form-label">{{ $t('presales.modal.reviewConclusionReq') }}</label>
              <select class="form-input" v-model="reviewForm.conclusion"><option value="passed">{{ $t('presales.opt.passed') }}</option><option value="conditional">{{ $t('presales.opt.conditional') }}</option><option value="rejected">{{ $t('presales.opt.failed') }}</option></select>
            </div>
            <div class="form-group"><label class="form-label">{{ $t('presales.modal.reviewComments') }}</label><textarea class="form-input" rows="3" v-model="reviewForm.comments"></textarea></div>
          </div>
          <div class="modal-footer"><button class="btn btn-outline" @click="showReviewModal = false">{{ $t('common.cancel') }}</button><button class="btn btn-primary" :disabled="saving" @click="submitReview">{{ saving ? $t('common.saving') : $t('presales.modal.submitReview') }}</button></div>
        </div>
      </div>

      <!-- 演示 -->
      <div v-if="showDemoModal" class="modal-overlay" @click.self="showDemoModal = false">
        <div class="modal modal-wide">
          <div class="modal-header"><h3>{{ demoForm.id ? $t('presales.modal.demoEdit') : $t('presales.modal.demoAdd') }}</h3><button class="btn-ghost btn-icon" @click="showDemoModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('presales.modal.demoTitleReq') }}</label><input class="form-input" v-model="demoForm.title" /></div>
              <div class="form-group"><label class="form-label">{{ $t('presales.modal.linkedOppReq') }}</label>
                <select class="form-input" v-model="demoForm.opportunityId"><option value="">{{ $t('presales.label.selectOpp') }}</option><option v-for="o in dataStore.opportunities" :key="o.id" :value="o.id">{{ o.name }}</option></select>
              </div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('presales.modal.demoType') }}</label>
                <select class="form-input" v-model="demoForm.demoType"><option value="first">{{ $t('presales.opt.firstDemo') }}</option><option value="second">{{ $t('presales.opt.secondDemo') }}</option></select>
              </div>
              <div class="form-group"><label class="form-label">{{ $t('presales.demos.demoTime') }}</label><input class="form-input" type="date" v-model="demoForm.scheduledAt" /></div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('presales.modal.demoEnv') }}</label><input class="form-input" v-model="demoForm.environment" :placeholder="$t('presales.modal.demoEnvPh')" /></div>
              <div class="form-group"><label class="form-label">{{ $t('presales.label.status') }}</label>
                <select class="form-input" v-model="demoForm.status"><option value="planned">{{ $t('presales.opt.planned') }}</option><option value="rehearsing">{{ $t('presales.opt.inProgress') }}</option><option value="completed">{{ $t('presales.opt.completed') }}</option><option value="cancelled">{{ $t('presales.opt.cancelled') }}</option></select>
              </div>
            </div>
            <div class="form-group"><label class="form-label">{{ $t('presales.modal.scriptOutline') }}</label><textarea class="form-input" rows="3" v-model="demoForm.scriptOutline" :placeholder="$t('presales.modal.scriptPh')"></textarea></div>
            <div class="form-row">
              <div class="form-group"><label class="form-label" style="display:flex;gap:6px;align-items:center;"><input type="checkbox" v-model="demoForm.rehearsed" /> {{ $t('presales.modal.rehearsedChk') }}</label>
                <textarea class="form-input" rows="2" v-model="demoForm.rehearsalNote" :placeholder="$t('presales.modal.rehearsalPh')"></textarea>
              </div>
              <div class="form-group"><label class="form-label">{{ $t('presales.modal.effectRating') }}</label>
                <select class="form-input" v-model="demoForm.effectRating"><option value="">—</option><option value="high">{{ $t('presales.opt.high') }}</option><option value="medium">{{ $t('presales.opt.medium') }}</option><option value="low">{{ $t('presales.opt.low') }}</option></select>
              </div>
            </div>
            <div class="form-group">
              <label class="form-label">{{ $t('presales.modal.feedbacksLabel') }}</label>
              <textarea class="form-input" rows="3" v-model="demoForm.feedbacksText" :placeholder="$t('presales.modal.feedbacksPh')"></textarea>
            </div>
            <div class="form-group"><label class="form-label">{{ $t('presales.modal.followUpLabel') }}</label><input class="form-input" v-model="demoForm.followUp" /></div>
          </div>
          <div class="modal-footer"><button class="btn btn-outline" @click="showDemoModal = false">{{ $t('common.cancel') }}</button><button class="btn btn-primary" :disabled="!demoForm.title || !demoForm.opportunityId || saving" @click="saveDemo">{{ saving ? $t('common.saving') : $t('common.save') }}</button></div>
        </div>
      </div>

      <!-- POC -->
      <div v-if="showPocModal" class="modal-overlay" @click.self="showPocModal = false">
        <div class="modal modal-wide">
          <div class="modal-header"><h3>{{ pocForm.id ? $t('presales.modal.pocEdit') : $t('presales.modal.pocAdd') }}</h3><button class="btn-ghost btn-icon" @click="showPocModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('presales.modal.pocNameReq') }}</label><input class="form-input" v-model="pocForm.name" /></div>
              <div class="form-group"><label class="form-label">{{ $t('presales.modal.linkedOppReq') }}</label>
                <select class="form-input" v-model="pocForm.opportunityId"><option value="">{{ $t('presales.label.selectOpp') }}</option><option v-for="o in dataStore.opportunities" :key="o.id" :value="o.id">{{ o.name }}</option></select>
              </div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('presales.modal.startDate') }}</label><input class="form-input" type="date" v-model="pocForm.startDate" /></div>
              <div class="form-group"><label class="form-label">{{ $t('presales.modal.endDate') }}</label><input class="form-input" type="date" v-model="pocForm.endDate" /></div>
            </div>
            <div class="form-group"><label class="form-label">{{ $t('presales.modal.pocObjective') }}</label><textarea class="form-input" rows="2" v-model="pocForm.objective"></textarea></div>
            <div class="form-group"><label class="form-label">{{ $t('presales.modal.pocScope') }}</label><textarea class="form-input" rows="2" v-model="pocForm.scope"></textarea></div>
            <div class="form-group">
              <label class="form-label">{{ $t('presales.modal.criteriaLabel') }}</label>
              <textarea class="form-input" rows="3" v-model="pocForm.criteriaText" :placeholder="$t('presales.modal.criteriaPh')"></textarea>
            </div>
            <div class="form-group"><label class="form-label">{{ $t('presales.modal.pocPlan') }}</label><textarea class="form-input" rows="3" v-model="pocForm.planContent"></textarea></div>
            <div class="form-group"><label class="form-label">{{ $t('presales.modal.pocReport') }}</label><textarea class="form-input" rows="3" v-model="pocForm.reportContent"></textarea></div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('presales.label.status') }}</label>
                <select class="form-input" v-model="pocForm.status"><option value="planned">{{ $t('presales.opt.planned') }}</option><option value="in_progress">{{ $t('presales.opt.inProgress') }}</option><option value="completed">{{ $t('presales.opt.completed') }}</option><option value="closed">{{ $t('presales.opt.closed') }}</option></select>
              </div>
              <div class="form-group"><label class="form-label">{{ $t('presales.label.assignee') }}</label><input class="form-input" v-model="pocForm.ownerName" /></div>
            </div>
            <div class="form-row" style="grid-template-columns:repeat(4,1fr);">
              <div class="form-group"><label class="form-label">{{ $t('presales.modal.laborCost') }}</label><input class="form-input" type="number" v-model.number="pocForm.laborCost" /></div>
              <div class="form-group"><label class="form-label">{{ $t('presales.modal.envCost') }}</label><input class="form-input" type="number" v-model.number="pocForm.envCost" /></div>
              <div class="form-group"><label class="form-label">{{ $t('presales.modal.licenseCost') }}</label><input class="form-input" type="number" v-model.number="pocForm.licenseCost" /></div>
              <div class="form-group"><label class="form-label">{{ $t('presales.modal.travelCost') }}</label><input class="form-input" type="number" v-model.number="pocForm.travelCost" /></div>
            </div>
          </div>
          <div class="modal-footer"><button class="btn btn-outline" @click="showPocModal = false">{{ $t('common.cancel') }}</button><button class="btn btn-primary" :disabled="!pocForm.name || !pocForm.opportunityId || saving" @click="savePoc">{{ saving ? $t('common.saving') : $t('common.save') }}</button></div>
        </div>
      </div>

      <!-- POC 客户确认 -->
      <div v-if="showConfirmModal" class="modal-overlay" @click.self="showConfirmModal = false">
        <div class="modal">
          <div class="modal-header"><h3>{{ $t('presales.modal.confirmTitle', { name: confirmTarget?.name }) }}</h3><button class="btn-ghost btn-icon" @click="showConfirmModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-group"><label class="form-label">{{ $t('presales.modal.confirmResultReq') }}</label>
              <select class="form-input" v-model="confirmForm.confirm"><option value="passed">{{ $t('presales.modal.confirmPassedOpt') }}</option><option value="failed">{{ $t('presales.modal.confirmFailedOpt') }}</option></select>
            </div>
            <div class="form-group"><label class="form-label">{{ $t('presales.modal.nextIntent') }}</label>
              <select class="form-input" v-model="confirmForm.nextIntent"><option value="">—</option><option value="sign">{{ $t('presales.modal.intentSign') }}</option><option value="expand">{{ $t('presales.modal.intentExpand') }}</option><option value="terminate">{{ $t('presales.modal.intentTerminate') }}</option></select>
            </div>
            <div class="form-group"><label class="form-label">{{ $t('presales.modal.confirmNote') }}</label><textarea class="form-input" rows="2" v-model="confirmForm.note"></textarea></div>
            <p class="text-dim" style="font-size:12px;">{{ $t('presales.modal.confirmHint') }}</p>
          </div>
          <div class="modal-footer"><button class="btn btn-outline" @click="showConfirmModal = false">{{ $t('common.cancel') }}</button><button class="btn btn-primary" :disabled="saving" @click="submitConfirm">{{ saving ? $t('common.saving') : $t('common.confirm') }}</button></div>
        </div>
      </div>

      <!-- POC 问题 -->
      <div v-if="showIssueModal" class="modal-overlay" @click.self="showIssueModal = false">
        <div class="modal">
          <div class="modal-header"><h3>{{ issueForm.id ? $t('presales.modal.issueEdit') : $t('presales.modal.issueAdd') }}</h3><button class="btn-ghost btn-icon" @click="showIssueModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-group"><label class="form-label">{{ $t('presales.modal.issueTitleReq') }}</label><input class="form-input" v-model="issueForm.title" /></div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('presales.label.severity') }}</label>
                <select class="form-input" v-model="issueForm.severity"><option value="blocking">{{ $t('presales.opt.blocking') }}</option><option value="serious">{{ $t('presales.opt.serious') }}</option><option value="normal">{{ $t('presales.opt.normal') }}</option><option value="suggestion">{{ $t('presales.opt.suggestion') }}</option></select>
              </div>
              <div class="form-group"><label class="form-label">{{ $t('presales.label.handler') }}</label><input class="form-input" v-model="issueForm.assigneeName" /></div>
            </div>
            <div class="form-group"><label class="form-label">{{ $t('presales.modal.issueDesc') }}</label><textarea class="form-input" rows="3" v-model="issueForm.description"></textarea></div>
            <div class="form-group"><label class="form-label">{{ $t('presales.modal.workaround') }}</label><input class="form-input" v-model="issueForm.workaround" /></div>
            <div class="form-group"><label class="form-label">{{ $t('presales.modal.resolution') }}</label><input class="form-input" v-model="issueForm.resolution" /></div>
          </div>
          <div class="modal-footer"><button class="btn btn-outline" @click="showIssueModal = false">{{ $t('common.cancel') }}</button><button class="btn btn-primary" :disabled="!issueForm.title || saving" @click="saveIssue">{{ saving ? $t('common.saving') : $t('common.save') }}</button></div>
        </div>
      </div>

      <!-- 技术交流 -->
      <div v-if="showExModal" class="modal-overlay" @click.self="showExModal = false">
        <div class="modal modal-wide">
          <div class="modal-header"><h3>{{ exForm.id ? $t('presales.modal.exEdit') : $t('presales.modal.exAdd') }}</h3><button class="btn-ghost btn-icon" @click="showExModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('presales.modal.exTopicReq') }}</label><input class="form-input" v-model="exForm.topic" /></div>
              <div class="form-group"><label class="form-label">{{ $t('presales.modal.linkedOppReq') }}</label>
                <select class="form-input" v-model="exForm.opportunityId"><option value="">{{ $t('presales.label.selectOpp') }}</option><option v-for="o in dataStore.opportunities" :key="o.id" :value="o.id">{{ o.name }}</option></select>
              </div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('presales.modal.exType') }}</label>
                <select class="form-input" v-model="exForm.exchangeType"><option value="meeting">{{ $t('presales.exchangeType.meeting') }}</option><option value="preparation">{{ $t('presales.exchangeType.preparation') }}</option><option value="qa">{{ $t('presales.exchangeType.qa') }}</option><option value="minutes">{{ $t('presales.exchangeType.minutes') }}</option><option value="benchmark">{{ $t('presales.exchangeType.benchmark') }}</option></select>
              </div>
              <div class="form-group"><label class="form-label">{{ $t('presales.modal.exTime') }}</label><input class="form-input" type="date" v-model="exForm.exchangedAt" /></div>
            </div>
            <div class="form-group"><label class="form-label">{{ $t('presales.modal.exParticipants') }}</label><input class="form-input" v-model="exForm.participants" /></div>
            <div class="form-group"><label class="form-label">{{ $t('presales.modal.exContent') }}</label><textarea class="form-input" rows="3" v-model="exForm.content"></textarea></div>
            <div class="form-group"><label class="form-label">{{ $t('presales.modal.exConclusions') }}</label><textarea class="form-input" rows="2" v-model="exForm.conclusions"></textarea></div>
            <div class="form-group"><label class="form-label">{{ $t('presales.modal.exConcerns') }}</label><textarea class="form-input" rows="2" v-model="exForm.concerns"></textarea></div>
            <div class="form-group"><label class="form-label">{{ $t('presales.modal.actionItemsLabel') }}</label><textarea class="form-input" rows="2" v-model="exForm.actionItemsText" :placeholder="$t('presales.modal.actionItemsPh')"></textarea></div>
          </div>
          <div class="modal-footer"><button class="btn btn-outline" @click="showExModal = false">{{ $t('common.cancel') }}</button><button class="btn btn-primary" :disabled="!exForm.topic || !exForm.opportunityId || saving" @click="saveExchange">{{ saving ? $t('common.saving') : $t('common.save') }}</button></div>
        </div>
      </div>

      <!-- 技术答疑 -->
      <div v-if="showQModal" class="modal-overlay" @click.self="showQModal = false">
        <div class="modal">
          <div class="modal-header"><h3>{{ qForm.id ? (qForm.status === 'open' ? $t('presales.modal.qAnswer') : $t('presales.modal.qEdit')) : $t('presales.modal.qAdd') }}</h3><button class="btn-ghost btn-icon" @click="showQModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-group"><label class="form-label">{{ $t('presales.modal.qDescReq') }}</label><textarea class="form-input" rows="2" v-model="qForm.question"></textarea></div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('presales.modal.qType') }}</label>
                <select class="form-input" v-model="qForm.questionType"><option value="technical">{{ $t('presales.questionType.technical') }}</option><option value="price">{{ $t('presales.questionType.price') }}</option><option value="service">{{ $t('presales.questionType.service') }}</option><option value="company">{{ $t('presales.questionType.company') }}</option><option value="other">{{ $t('presales.questionType.other') }}</option></select>
              </div>
              <div class="form-group"><label class="form-label">{{ $t('presales.modal.qSource') }}</label>
                <select class="form-input" v-model="qForm.source"><option value="exchange">{{ $t('presales.questionSource.exchange') }}</option><option value="demo">{{ $t('presales.questionSource.demo') }}</option><option value="quotation">{{ $t('presales.questionSource.quotation') }}</option><option value="other">{{ $t('presales.questionSource.other') }}</option></select>
              </div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('presales.modal.qOpp') }}</label>
                <select class="form-input" v-model="qForm.opportunityId"><option value="">{{ $t('presales.opt.notLinked') }}</option><option v-for="o in dataStore.opportunities" :key="o.id" :value="o.id">{{ o.name }}</option></select>
              </div>
              <div class="form-group"><label class="form-label">{{ $t('presales.modal.qDueDate') }}</label><input class="form-input" type="date" v-model="qForm.dueDate" /></div>
            </div>
            <div class="form-group"><label class="form-label">{{ $t('presales.modal.qAssignee') }}</label><input class="form-input" v-model="qForm.assigneeName" /></div>
            <div class="form-group"><label class="form-label">{{ $t('presales.modal.qAnswerContent') }}</label><textarea class="form-input" rows="3" v-model="qForm.answer"></textarea></div>
            <div class="form-group"><label class="form-label">{{ $t('presales.modal.qReference') }}</label><input class="form-input" v-model="qForm.reference" /></div>
          </div>
          <div class="modal-footer"><button class="btn btn-outline" @click="showQModal = false">{{ $t('common.cancel') }}</button><button class="btn btn-primary" :disabled="!qForm.question || saving" @click="saveQuestion">{{ saving ? $t('common.saving') : $t('common.save') }}</button></div>
        </div>
      </div>

      <!-- 转写稿（#123） -->
      <div v-if="showTranscriptModal" class="modal-overlay" @click.self="showTranscriptModal = false">
        <div class="modal" style="max-width:600px;">
          <div class="modal-header"><h3>{{ $t('presales.modal.transcriptTitle') }}</h3><button class="btn-ghost btn-icon" @click="showTranscriptModal = false">✕</button></div>
          <div class="modal-body"><pre class="transcript-pre">{{ transcriptText }}</pre></div>
        </div>
      </div>

      <!-- 数据脱敏预览（#157） -->
      <div v-if="showMaskedModal" class="modal-overlay" @click.self="showMaskedModal = false">
        <div class="modal" style="max-width:640px;">
          <div class="modal-header"><h3>{{ $t('presales.modal.maskedTitle') }}</h3><button class="btn-ghost btn-icon" @click="showMaskedModal = false">✕</button></div>
          <div class="modal-body">
            <p class="text-dim" style="font-size:12px;">{{ $t('presales.modal.maskedRules') }}{{ (maskedData.rules || []).join('；') }}</p>
            <div v-if="maskedData.customer" class="form-group">
              <label class="form-label">{{ $t('presales.modal.customer') }}</label>
              <div style="font-size:13px;">{{ maskedData.customer.name }} · {{ $t('presales.label.phone') }} {{ maskedData.customer.phone || '—' }}</div>
            </div>
            <div class="form-group">
              <label class="form-label">{{ $t('presales.modal.contactsMasked') }}</label>
              <div class="table-wrap">
                <table class="table">
                  <thead><tr><th>{{ $t('presales.modal.contactName') }}</th><th>{{ $t('presales.modal.contactTitle') }}</th><th>{{ $t('presales.label.phone') }}</th><th>{{ $t('presales.label.email') }}</th></tr></thead>
                  <tbody>
                    <tr v-if="!(maskedData.contacts || []).length"><td colspan="4" class="empty-cell">{{ $t('presales.modal.noContacts') }}</td></tr>
                    <tr v-for="(ct, i) in maskedData.contacts || []" :key="i"><td>{{ ct.name }}</td><td>{{ ct.title || '—' }}</td><td>{{ ct.phone || '—' }}</td><td>{{ ct.email || '—' }}</td></tr>
                  </tbody>
                </table>
              </div>
            </div>
            <div class="form-group">
              <label class="form-label">{{ $t('presales.modal.reqListMasked') }}</label>
              <div style="font-size:13px;" v-if="(maskedData.requirements || []).length">
                <div v-for="(r, i) in maskedData.requirements" :key="i">· {{ r.title }} <span class="text-dim">（{{ $t('presales.modal.reqSource') }}{{ r.source || '—' }}）</span></div>
              </div>
              <p v-else class="empty-cell">{{ $t('presales.modal.noRequirements') }}</p>
            </div>
          </div>
        </div>
      </div>

      <!-- 方案 PPT 大纲（#161） -->
      <div v-if="showPptModal" class="modal-overlay" @click.self="showPptModal = false">
        <div class="modal" style="max-width:640px;">
          <div class="modal-header"><h3>{{ $t('presales.modal.pptTitle') }}</h3><button class="btn-ghost btn-icon" @click="showPptModal = false">✕</button></div>
          <div class="modal-body">
            <div v-for="(sl, i) in pptSlides" :key="i" class="ppt-slide">
              <div class="ppt-slide-no">{{ $t('presales.modal.page', { n: i + 1 }) }}</div>
              <div class="ppt-slide-title">{{ sl.title }}</div>
              <ul><li v-for="(b, j) in sl.bullets" :key="j">{{ b }}</li></ul>
            </div>
          </div>
          <div class="modal-footer"><button class="btn btn-outline" @click="copyPptOutline">{{ $t('presales.modal.copyOutline') }}</button><button class="btn btn-primary" @click="showPptModal = false">{{ $t('presales.modal.close') }}</button></div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted, watch } from 'vue'
import { useI18n } from 'vue-i18n'
import { useDataStore } from '@/stores/data'
import { api } from '@/stores/app'
import { useToast } from '@/composables/useToast'
import LoadingSpinner from '@/components/common/LoadingSpinner.vue'
import SurveyPanel from './SurveyPanel.vue'
import GanttPanel from './GanttPanel.vue'

const { t } = useI18n()
const dataStore = useDataStore()
const toast = useToast()

const tabs = computed(() => [
  { key: 'research', label: t('presales.tab.research') },
  { key: 'surveys', label: t('presales.tab.surveys') },
  { key: 'solutions', label: t('presales.tab.solutions') },
  { key: 'demos', label: t('presales.tab.demos') },
  { key: 'poc', label: t('presales.tab.poc') },
  { key: 'exchange', label: t('presales.tab.exchange') },
  { key: 'questions', label: t('presales.tab.questions') },
  { key: 'gantt', label: t('presales.tab.gantt') },
  { key: 'cost', label: t('presales.tab.cost') },
])
const activeTab = ref('research')
const oppFilter = ref('')
const loading = ref(true)
const saving = ref(false)

const researchTasks = ref([])
const researchRecords = ref([])
const solutions = ref([])
const demos = ref([])
const pocs = ref([])
const exchanges = ref([])
const questions = ref([])
const costItems = ref([])
const hourlyRate = ref(800)
const pocDetail = ref(null)
const pocIssues = ref([])

function oppName(id) {
  const o = dataStore.opportunities.find(x => x.id === id)
  return o ? o.name : (id || '—')
}

// ── label maps (reactive via t()) ──
const researchTypeLabel = v => t(`presales.researchType.${v}`) || v || '—'
const researchTaskStatusLabel = v => t(`presales.opt.${v}`) || v
const roleLabel = v => v ? t(`presales.opt.${v}`) || v : '—'
const solutionTypeLabel = v => t(`presales.solutionType.${v}`) || v
const solutionStatusLabel = v => t(`presales.opt.${v}`) || v
const reviewConclusionLabel = v => t(`presales.opt.${v}`) || v
const demoStatusLabel = v => t(`presales.opt.${v}`) || v
const pocStatusLabel = v => {
  if (v === 'confirmed') return t('presales.opt.confirmPassed')
  if (v === 'rejected') return t('presales.opt.confirmFailed')
  return t(`presales.opt.${v}`) || v
}
const confirmLabel = v => {
  if (v === 'pending') return t('presales.opt.confirmPending')
  if (v === 'passed') return t('presales.opt.confirmPassed')
  if (v === 'failed') return t('presales.opt.confirmFailed')
  return v || '—'
}
const severityLabel = v => t(`presales.opt.${v}`) || v
const issueStatusLabel = v => t(`presales.opt.${v}`) || v
const exchangeTypeLabel = v => t(`presales.exchangeType.${v}`) || v
const questionTypeLabel = v => t(`presales.questionType.${v}`) || v
const questionStatusLabel = v => {
  if (v === 'open') return t('presales.questions.qOpen')
  if (v === 'answered') return t('presales.questions.qAnswered')
  if (v === 'closed') return t('presales.questions.qClosed')
  return v || ''
}

function criteriaPassed(p) {
  return (p.successCriteria || []).filter(c => c.passed).length
}

function tabCount(key) {
  switch (key) {
    case 'research': return researchTasks.value.length + researchRecords.value.length
    case 'solutions': return solutions.value.length
    case 'demos': return demos.value.length
    case 'poc': return pocs.value.length
    case 'exchange': return exchanges.value.length
    case 'questions': return questions.value.length
    case 'cost': return costItems.value.length
  }
  return 0
}

async function loadTab() {
  if (activeTab.value === 'surveys' || activeTab.value === 'gantt') {
    loading.value = false
    return
  }
  loading.value = true
  try {
    const opp = oppFilter.value
    switch (activeTab.value) {
      case 'research':
        researchTasks.value = await dataStore.fetchResearchTasks(opp) || []
        researchRecords.value = await dataStore.fetchResearchRecords(opp) || []
        break
      case 'solutions':
        solutions.value = await dataStore.fetchSolutions(opp) || []
        break
      case 'demos':
        demos.value = await dataStore.fetchDemos(opp) || []
        break
      case 'poc':
        pocs.value = await dataStore.fetchPocProjects(opp) || []
        break
      case 'exchange':
        exchanges.value = await dataStore.fetchTechExchanges(opp) || []
        break
      case 'questions':
        questions.value = await dataStore.fetchTechQuestions(opp) || []
        break
      case 'cost':
        await loadCost()
        break
    }
  } catch (e) {
    toast.error(t('presales.toast.loadFailed'))
  } finally {
    loading.value = false
  }
}

async function loadCost() {
  const data = await dataStore.fetchPresalesCost({ opportunityId: oppFilter.value || undefined, hourlyRate: hourlyRate.value })
  costItems.value = data?.items || []
}

function switchTab(key) {
  activeTab.value = key
  pocDetail.value = null
  loadTab()
}

watch(oppFilter, () => loadTab())

onMounted(async () => {
  try {
    await dataStore.fetchOpportunities()
  } catch (e) { /* ignore */ }
  await loadTab()
})

// ── 调研任务 ──
const showRtModal = ref(false)
const rtForm = reactive({ id: '', opportunityId: '', title: '', researchType: 'interview', background: '', outline: '', plannedAt: '', location: '', participantsText: '', status: 'pending', assigneeName: '' })

function openResearchTaskModal(rt) {
  Object.assign(rtForm, {
    id: rt?.id || '', opportunityId: rt?.opportunityId || oppFilter.value || '', title: rt?.title || '',
    researchType: rt?.researchType || 'interview', background: rt?.background || '', outline: rt?.outline || '',
    plannedAt: rt?.plannedAt || '', location: rt?.location || '', participantsText: (rt?.participants || []).join('，'),
    status: rt?.status || 'pending', assigneeName: rt?.assigneeName || ''
  })
  showRtModal.value = true
}

async function saveResearchTask() {
  saving.value = true
  try {
    const payload = {
      opportunityId: rtForm.opportunityId, title: rtForm.title, researchType: rtForm.researchType,
      background: rtForm.background, outline: rtForm.outline, plannedAt: rtForm.plannedAt, location: rtForm.location,
      participants: rtForm.participantsText.split(/[,，]/).map(s => s.trim()).filter(Boolean),
      status: rtForm.status, assigneeName: rtForm.assigneeName
    }
    if (rtForm.id) await dataStore.updateResearchTask(rtForm.id, payload)
    else await dataStore.createResearchTask(payload)
    toast.success(t('presales.toast.saved'))
    showRtModal.value = false
    await loadTab()
  } catch (e) {
    toast.error(e.response?.data?.message || t('presales.toast.saveFailed'))
  } finally { saving.value = false }
}

async function removeResearchTask(rt) {
  if (!confirm(t('presales.confirm.deleteTask', { title: rt.title }))) return
  try { await dataStore.deleteResearchTask(rt.id); await loadTab() } catch (e) { toast.error(t('presales.toast.deleteFailed')) }
}

// ── 调研记录 ──
const showRrModal = ref(false)
const rrForm = reactive({ id: '', opportunityId: '', researchTaskId: '', recordType: 'interview', title: '', intervieweeRole: '', interviewee: '', content: '', keyRequirementsText: '', issuesText: '', nextAction: '', researchedAt: '', recordingFile: '' })

function openResearchRecordModal(rr) {
  Object.assign(rrForm, {
    id: rr?.id || '', opportunityId: rr?.opportunityId || oppFilter.value || '', researchTaskId: rr?.researchTaskId || '',
    recordType: rr?.recordType || 'interview', title: rr?.title || '', intervieweeRole: rr?.intervieweeRole || '',
    interviewee: rr?.interviewee || '', content: rr?.content || '',
    keyRequirementsText: (rr?.keyRequirements || []).join('\n'), issuesText: (rr?.issues || []).join('\n'),
    nextAction: rr?.nextAction || '', researchedAt: rr?.researchedAt || '', recordingFile: rr?.recordingFile || ''
  })
  showRrModal.value = true
}

async function saveResearchRecord() {
  saving.value = true
  try {
    const payload = {
      opportunityId: rrForm.opportunityId, researchTaskId: rrForm.researchTaskId || undefined,
      recordType: rrForm.recordType, title: rrForm.title, intervieweeRole: rrForm.intervieweeRole,
      interviewee: rrForm.interviewee, content: rrForm.content,
      keyRequirements: rrForm.keyRequirementsText.split('\n').map(s => s.trim()).filter(Boolean),
      issues: rrForm.issuesText.split('\n').map(s => s.trim()).filter(Boolean),
      nextAction: rrForm.nextAction, researchedAt: rrForm.researchedAt, recordingFile: rrForm.recordingFile
    }
    if (rrForm.id) await dataStore.updateResearchRecord(rrForm.id, payload)
    else await dataStore.createResearchRecord(payload)
    toast.success(t('presales.toast.saved'))
    showRrModal.value = false
    await loadTab()
  } catch (e) {
    toast.error(e.response?.data?.message || t('presales.toast.saveFailed'))
  } finally { saving.value = false }
}

async function removeResearchRecord(rr) {
  if (!confirm(t('presales.confirm.deleteRecord'))) return
  try { await dataStore.deleteResearchRecord(rr.id); await loadTab() } catch (e) { toast.error(t('presales.toast.deleteFailed')) }
}

// ── #123 录音转写（模拟） ──
const showTranscriptModal = ref(false)
const transcriptText = ref('')

async function transcribeRecord(rr) {
  try {
    const res = await api.post(`/presales-research-records/${rr.id}/transcribe`)
    toast.success(t('presales.toast.transcribeDone'))
    transcriptText.value = res.data?.data?.transcript || ''
    showTranscriptModal.value = true
    await loadTab()
  } catch (e) {
    toast.error(e.response?.data?.message || t('presales.toast.transcribeFailed'))
  }
}

function viewTranscript(rr) {
  transcriptText.value = rr.transcript || ''
  showTranscriptModal.value = true
}

// ── #146/#156/#163 环境一键部署与回收（模拟） ──
async function deployEnv(kind, item) {
  try {
    const url = kind === 'demo' ? `/demos/${item.id}/deploy-env` : `/poc-projects/${item.id}/deploy-env`
    const res = await api.post(url)
    const env = res.data?.data || {}
    toast.success(t('presales.toast.envDeployed', { url: env.envUrl || '', expire: env.envExpireAt || '—' }))
    await loadTab()
  } catch (e) {
    toast.error(e.response?.data?.message || t('presales.toast.deployFailed'))
  }
}

async function recycleEnv(kind, item) {
  if (!confirm(t('presales.env.confirmRecycle'))) return
  try {
    const url = kind === 'demo' ? `/demos/${item.id}/recycle-env` : `/poc-projects/${item.id}/recycle-env`
    await api.post(url)
    toast.success(t('presales.toast.envRecycled'))
    await loadTab()
  } catch (e) {
    toast.error(e.response?.data?.message || t('presales.toast.recycleFailed'))
  }
}

// ── #157 数据脱敏预览 ──
const showMaskedModal = ref(false)
const maskedData = ref({})

async function openMaskedPreview() {
  if (!oppFilter.value) return
  try {
    const res = await api.get(`/opportunities/${oppFilter.value}/masked-preview`)
    maskedData.value = res.data?.data || {}
    showMaskedModal.value = true
  } catch (e) {
    toast.error(t('presales.toast.maskedFailed'))
  }
}

// ── #161 方案 PPT 大纲 ──
const showPptModal = ref(false)
const pptSlides = ref([])

async function generatePPT(s) {
  try {
    const res = await api.post(`/solutions/${s.id}/ppt-outline`)
    pptSlides.value = res.data?.data?.slides || []
    showPptModal.value = true
  } catch (e) {
    toast.error(e.response?.data?.message || t('presales.toast.pptFailed'))
  }
}

async function copyPptOutline() {
  const text = pptSlides.value.map((sl, i) => `${t('presales.modal.page', { n: i + 1 })}：${sl.title}\n${sl.bullets.map(b => '  - ' + b).join('\n')}`).join('\n\n')
  try {
    await navigator.clipboard.writeText(text)
    toast.success(t('presales.toast.outlineCopied'))
  } catch (e) {
    toast.error(t('presales.toast.copyFailed'))
  }
}

// ── 方案 ──
const showSolModal = ref(false)
const solForm = reactive({ id: '', opportunityId: '', title: '', solutionType: 'overall', content: '', version: 'V1.0', coverageNote: '', changeText: '', changeReason: '', changeLog: [] })

function openSolutionModal(s) {
  Object.assign(solForm, {
    id: s?.id || '', opportunityId: s?.opportunityId || oppFilter.value || '', title: s?.title || '',
    solutionType: s?.solutionType || 'overall', content: s?.content || '', version: s?.version || 'V1.0',
    coverageNote: s?.coverageNote || '', changeText: '', changeReason: '', changeLog: s?.changeLog || []
  })
  showSolModal.value = true
}

async function saveSolution() {
  saving.value = true
  try {
    const payload = {
      opportunityId: solForm.opportunityId, title: solForm.title, solutionType: solForm.solutionType,
      content: solForm.content, version: solForm.version, coverageNote: solForm.coverageNote
    }
    if (solForm.id) {
      if (solForm.changeText) {
        payload.changeLog = [...solForm.changeLog, { version: solForm.version, change: solForm.changeText, reason: solForm.changeReason, changedAt: new Date().toISOString().slice(0, 10) }]
      }
      await dataStore.updateSolution(solForm.id, payload)
    } else {
      await dataStore.createSolution(payload)
    }
    toast.success(t('presales.toast.saved'))
    showSolModal.value = false
    await loadTab()
  } catch (e) {
    toast.error(e.response?.data?.message || t('presales.toast.saveFailed'))
  } finally { saving.value = false }
}

async function removeSolution(s) {
  if (!confirm(t('presales.confirm.deleteSolution', { title: s.title }))) return
  try { await dataStore.deleteSolution(s.id); await loadTab() } catch (e) { toast.error(t('presales.toast.deleteFailed')) }
}

async function sendSolution(s) {
  try {
    await dataStore.updateSolutionStatus(s.id, 'sent')
    toast.success(t('presales.toast.sentToCustomer'))
    await loadTab()
  } catch (e) { toast.error(t('presales.toast.opFailed')) }
}

const showReviewModal = ref(false)
const reviewTarget = ref(null)
const reviewForm = reactive({ conclusion: 'passed', comments: '' })

function openReviewModal(s) {
  reviewTarget.value = s
  reviewForm.conclusion = 'passed'
  reviewForm.comments = ''
  showReviewModal.value = true
}

async function submitReview() {
  saving.value = true
  try {
    await dataStore.reviewSolution(reviewTarget.value.id, { conclusion: reviewForm.conclusion, comments: reviewForm.comments })
    toast.success(t('presales.toast.reviewRecorded'))
    showReviewModal.value = false
    await loadTab()
  } catch (e) {
    toast.error(e.response?.data?.message || t('presales.toast.reviewFailed'))
  } finally { saving.value = false }
}

// ── 演示 ──
const showDemoModal = ref(false)
const demoForm = reactive({ id: '', opportunityId: '', title: '', demoType: 'first', environment: '', scriptOutline: '', rehearsed: false, rehearsalNote: '', scheduledAt: '', status: 'planned', effectRating: '', feedbacksText: '', followUp: '' })

function openDemoModal(d) {
  Object.assign(demoForm, {
    id: d?.id || '', opportunityId: d?.opportunityId || oppFilter.value || '', title: d?.title || '',
    demoType: d?.demoType || 'first', environment: d?.environment || '', scriptOutline: d?.scriptOutline || '',
    rehearsed: !!d?.rehearsed, rehearsalNote: d?.rehearsalNote || '', scheduledAt: d?.scheduledAt || '',
    status: d?.status || 'planned', effectRating: d?.effectRating || '',
    feedbacksText: (d?.feedbacks || []).map(f => `${f.dimension}|${f.score}|${f.comment || ''}`).join('\n'),
    followUp: d?.followUp || ''
  })
  showDemoModal.value = true
}

async function saveDemo() {
  saving.value = true
  try {
    const feedbacks = demoForm.feedbacksText.split('\n').map(line => {
      const [dimension, score, comment] = line.split('|').map(s => (s || '').trim())
      return dimension ? { dimension, score: Number(score) || 0, comment: comment || '' } : null
    }).filter(Boolean)
    const payload = {
      opportunityId: demoForm.opportunityId, title: demoForm.title, demoType: demoForm.demoType,
      environment: demoForm.environment, scriptOutline: demoForm.scriptOutline, rehearsed: demoForm.rehearsed,
      rehearsalNote: demoForm.rehearsalNote, scheduledAt: demoForm.scheduledAt, status: demoForm.status,
      effectRating: demoForm.effectRating, feedbacks, followUp: demoForm.followUp
    }
    if (demoForm.id) await dataStore.updateDemo(demoForm.id, payload)
    else await dataStore.createDemo(payload)
    toast.success(t('presales.toast.saved'))
    showDemoModal.value = false
    await loadTab()
  } catch (e) {
    toast.error(e.response?.data?.message || t('presales.toast.saveFailed'))
  } finally { saving.value = false }
}

async function removeDemo(d) {
  if (!confirm(t('presales.confirm.deleteDemo', { title: d.title }))) return
  try { await dataStore.deleteDemo(d.id); await loadTab() } catch (e) { toast.error(t('presales.toast.deleteFailed')) }
}

// ── POC ──
const showPocModal = ref(false)
const pocForm = reactive({ id: '', opportunityId: '', name: '', objective: '', scope: '', criteriaText: '', startDate: '', endDate: '', status: 'planned', planContent: '', reportContent: '', ownerName: '', laborCost: 0, envCost: 0, licenseCost: 0, travelCost: 0 })

function openPocModal(p) {
  Object.assign(pocForm, {
    id: p?.id || '', opportunityId: p?.opportunityId || oppFilter.value || '', name: p?.name || '',
    objective: p?.objective || '', scope: p?.scope || '',
    criteriaText: (p?.successCriteria || []).map(c => `${c.name}|${c.criterionType || ''}|${c.target || ''}|${c.actual || ''}|${c.passed}`).join('\n'),
    startDate: p?.startDate || '', endDate: p?.endDate || '', status: p?.status || 'planned',
    planContent: p?.planContent || '', reportContent: p?.reportContent || '', ownerName: p?.ownerName || '',
    laborCost: p?.laborCost || 0, envCost: p?.envCost || 0, licenseCost: p?.licenseCost || 0, travelCost: p?.travelCost || 0
  })
  showPocModal.value = true
}

function parseCriteria(text) {
  return text.split('\n').map(line => {
    const [name, criterionType, target, actual, passed] = line.split('|').map(s => (s || '').trim())
    return name ? { name, criterionType: criterionType || 'function', target: target || '', actual: actual || '', passed: passed === 'true' || passed === '1' } : null
  }).filter(Boolean)
}

async function savePoc() {
  saving.value = true
  try {
    const payload = {
      opportunityId: pocForm.opportunityId, name: pocForm.name, objective: pocForm.objective, scope: pocForm.scope,
      successCriteria: parseCriteria(pocForm.criteriaText), startDate: pocForm.startDate, endDate: pocForm.endDate,
      status: pocForm.status, planContent: pocForm.planContent, reportContent: pocForm.reportContent,
      ownerName: pocForm.ownerName, laborCost: Number(pocForm.laborCost) || 0, envCost: Number(pocForm.envCost) || 0,
      licenseCost: Number(pocForm.licenseCost) || 0, travelCost: Number(pocForm.travelCost) || 0
    }
    if (pocForm.id) await dataStore.updatePocProject(pocForm.id, payload)
    else await dataStore.createPocProject(payload)
    toast.success(t('presales.toast.saved'))
    showPocModal.value = false
    await loadTab()
  } catch (e) {
    toast.error(e.response?.data?.message || t('presales.toast.saveFailed'))
  } finally { saving.value = false }
}

async function removePoc(p) {
  if (!confirm(t('presales.confirm.deletePoc', { name: p.name }))) return
  try { await dataStore.deletePocProject(p.id); if (pocDetail.value?.id === p.id) pocDetail.value = null; await loadTab() } catch (e) { toast.error(t('presales.toast.deleteFailed')) }
}

async function openPocDetail(p) {
  pocDetail.value = p
  try { pocIssues.value = await dataStore.fetchPocIssues(p.id) || [] } catch (e) { pocIssues.value = [] }
}

const showConfirmModal = ref(false)
const confirmTarget = ref(null)
const confirmForm = reactive({ confirm: 'passed', nextIntent: '', note: '' })

function openConfirmModal(p) {
  confirmTarget.value = p
  Object.assign(confirmForm, { confirm: 'passed', nextIntent: '', note: '' })
  showConfirmModal.value = true
}

async function submitConfirm() {
  saving.value = true
  try {
    await dataStore.confirmPocProject(confirmTarget.value.id, { confirm: confirmForm.confirm, nextIntent: confirmForm.nextIntent, note: confirmForm.note })
    toast.success(confirmForm.confirm === 'passed' ? t('presales.toast.confirmPassed') : t('presales.toast.confirmFailedRecord'))
    showConfirmModal.value = false
    await loadTab()
  } catch (e) {
    toast.error(e.response?.data?.message || t('presales.toast.confirmFailed'))
  } finally { saving.value = false }
}

const showIssueModal = ref(false)
const issueForm = reactive({ id: '', title: '', description: '', severity: 'normal', impactScope: '', workaround: '', assigneeName: '', resolution: '' })

function openIssueModal(iss) {
  Object.assign(issueForm, {
    id: iss?.id || '', title: iss?.title || '', description: iss?.description || '',
    severity: iss?.severity || 'normal', impactScope: iss?.impactScope || '', workaround: iss?.workaround || '',
    assigneeName: iss?.assigneeName || '', resolution: iss?.resolution || ''
  })
  showIssueModal.value = true
}

async function saveIssue() {
  if (!pocDetail.value) return
  saving.value = true
  try {
    const payload = {
      title: issueForm.title, description: issueForm.description, severity: issueForm.severity,
      impactScope: issueForm.impactScope, workaround: issueForm.workaround,
      assigneeName: issueForm.assigneeName, resolution: issueForm.resolution
    }
    if (issueForm.id) await dataStore.updatePocIssue(pocDetail.value.id, issueForm.id, payload)
    else await dataStore.createPocIssue(pocDetail.value.id, payload)
    toast.success(t('presales.toast.saved'))
    showIssueModal.value = false
    pocIssues.value = await dataStore.fetchPocIssues(pocDetail.value.id) || []
  } catch (e) {
    toast.error(e.response?.data?.message || t('presales.toast.saveFailed'))
  } finally { saving.value = false }
}

async function resolveIssue(iss) {
  try {
    await dataStore.updatePocIssue(pocDetail.value.id, iss.id, { status: 'resolved' })
    pocIssues.value = await dataStore.fetchPocIssues(pocDetail.value.id) || []
  } catch (e) { toast.error(t('presales.toast.opFailed')) }
}

async function removeIssue(iss) {
  if (!confirm(t('presales.confirm.deleteIssue'))) return
  try {
    await dataStore.deletePocIssue(pocDetail.value.id, iss.id)
    pocIssues.value = await dataStore.fetchPocIssues(pocDetail.value.id) || []
  } catch (e) { toast.error(t('presales.toast.deleteFailed')) }
}

// ── 技术交流 ──
const showExModal = ref(false)
const exForm = reactive({ id: '', opportunityId: '', exchangeType: 'meeting', topic: '', content: '', conclusions: '', concerns: '', actionItemsText: '', participants: '', exchangedAt: '' })

function openExchangeModal(ex) {
  Object.assign(exForm, {
    id: ex?.id || '', opportunityId: ex?.opportunityId || oppFilter.value || '', exchangeType: ex?.exchangeType || 'meeting',
    topic: ex?.topic || '', content: ex?.content || '', conclusions: ex?.conclusions || '', concerns: ex?.concerns || '',
    actionItemsText: (ex?.actionItems || []).map(a => `${a.action}|${a.owner || ''}|${a.due || ''}`).join('\n'),
    participants: ex?.participants || '', exchangedAt: ex?.exchangedAt || ''
  })
  showExModal.value = true
}

async function saveExchange() {
  saving.value = true
  try {
    const actionItems = exForm.actionItemsText.split('\n').map(line => {
      const [action, owner, due] = line.split('|').map(s => (s || '').trim())
      return action ? { action, owner: owner || '', due: due || '' } : null
    }).filter(Boolean)
    const payload = {
      opportunityId: exForm.opportunityId, exchangeType: exForm.exchangeType, topic: exForm.topic,
      content: exForm.content, conclusions: exForm.conclusions, concerns: exForm.concerns,
      actionItems, participants: exForm.participants, exchangedAt: exForm.exchangedAt
    }
    if (exForm.id) await dataStore.updateTechExchange(exForm.id, payload)
    else await dataStore.createTechExchange(payload)
    toast.success(t('presales.toast.saved'))
    showExModal.value = false
    await loadTab()
  } catch (e) {
    toast.error(e.response?.data?.message || t('presales.toast.saveFailed'))
  } finally { saving.value = false }
}

async function removeExchange(ex) {
  if (!confirm(t('presales.confirm.deleteExchange'))) return
  try { await dataStore.deleteTechExchange(ex.id); await loadTab() } catch (e) { toast.error(t('presales.toast.deleteFailed')) }
}

// ── 技术答疑 ──
const showQModal = ref(false)
const qForm = reactive({ id: '', opportunityId: '', questionType: 'technical', question: '', answer: '', reference: '', source: 'exchange', assigneeName: '', dueDate: '', status: 'open' })

function openQuestionModal(q) {
  Object.assign(qForm, {
    id: q?.id || '', opportunityId: q?.opportunityId || oppFilter.value || '', questionType: q?.questionType || 'technical',
    question: q?.question || '', answer: q?.answer || '', reference: q?.reference || '',
    source: q?.source || 'exchange', assigneeName: q?.assigneeName || '', dueDate: q?.dueDate || '', status: q?.status || 'open'
  })
  showQModal.value = true
}

async function saveQuestion() {
  saving.value = true
  try {
    const payload = {
      opportunityId: qForm.opportunityId || undefined, questionType: qForm.questionType, question: qForm.question,
      answer: qForm.answer, reference: qForm.reference, source: qForm.source,
      assigneeName: qForm.assigneeName, dueDate: qForm.dueDate
    }
    if (qForm.id) await dataStore.updateTechQuestion(qForm.id, payload)
    else await dataStore.createTechQuestion(payload)
    toast.success(t('presales.toast.saved'))
    showQModal.value = false
    await loadTab()
  } catch (e) {
    toast.error(e.response?.data?.message || t('presales.toast.saveFailed'))
  } finally { saving.value = false }
}

async function removeQuestion(q) {
  if (!confirm(t('presales.confirm.deleteQuestion'))) return
  try { await dataStore.deleteTechQuestion(q.id); await loadTab() } catch (e) { toast.error(t('presales.toast.deleteFailed')) }
}
</script>

<style scoped>
.presales-tabs {
  display: flex;
  gap: 4px;
  border-bottom: 1px solid var(--border-light);
  margin-bottom: 20px;
  flex-wrap: wrap;
}
.presales-tab {
  padding: 10px 16px;
  border: none;
  background: transparent;
  font-size: 14px;
  color: var(--text-secondary);
  cursor: pointer;
  border-bottom: 2px solid transparent;
  display: flex;
  align-items: center;
  gap: 6px;
}
.presales-tab.active {
  color: var(--primary);
  border-bottom-color: var(--primary);
  font-weight: 600;
}
.tab-count {
  font-size: 11px;
  background: var(--surface, #f1f3f5);
  border-radius: 8px;
  padding: 1px 7px;
  color: var(--text-tertiary);
}
.presales-tab.active .tab-count {
  background: color-mix(in srgb, var(--primary) 12%, transparent);
  color: var(--primary);
}
.section-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12px;
}
.section-title {
  font-size: 15px;
  font-weight: 600;
  margin: 0;
}
.empty-cell {
  text-align: center;
  color: var(--text-tertiary);
  padding: 28px 0 !important;
}
.row-actions {
  white-space: nowrap;
  display: flex;
  gap: 2px;
}
.status-pill {
  display: inline-block;
  padding: 2px 10px;
  border-radius: 10px;
  font-size: 12px;
  background: var(--surface, #f1f3f5);
  color: var(--text-secondary);
}
.status-pill.st-completed, .status-pill.st-approved, .status-pill.st-passed, .status-pill.st-confirmed, .status-pill.st-resolved, .status-pill.st-answered, .status-pill.st-closed {
  background: color-mix(in srgb, var(--success, #2e7d32) 14%, transparent);
  color: var(--success, #2e7d32);
}
.status-pill.st-in_progress, .status-pill.st-reviewing, .status-pill.st-rehearsing, .status-pill.st-answered {
  background: color-mix(in srgb, var(--warning, #ed6c02) 14%, transparent);
  color: var(--warning, #ed6c02);
}
.status-pill.st-rejected, .status-pill.st-cancelled, .status-pill.st-expired {
  background: color-mix(in srgb, var(--danger, #d32f2f) 12%, transparent);
  color: var(--danger, #d32f2f);
}
.status-pill.st-sent, .status-pill.st-confirmed {
  background: color-mix(in srgb, var(--info, #0288d1) 14%, transparent);
  color: var(--info, #0288d1);
}
.status-pill.sev-blocking {
  background: color-mix(in srgb, var(--danger, #d32f2f) 16%, transparent);
  color: var(--danger, #d32f2f);
  font-weight: 600;
}
.status-pill.sev-serious {
  background: color-mix(in srgb, var(--warning, #ed6c02) 16%, transparent);
  color: var(--warning, #ed6c02);
}
.tag {
  display: inline-block;
  padding: 1px 8px;
  border-radius: 8px;
  font-size: 11px;
  background: var(--surface, #f1f3f5);
  color: var(--text-secondary);
  margin-right: 4px;
}
.text-dim {
  color: var(--text-tertiary);
  font-size: 12px;
}
.cell-ellipsis {
  max-width: 260px;
  overflow: hidden;
  text-overflow: ellipsis;
  white-space: nowrap;
}
.btn-sm {
  padding: 4px 10px;
  font-size: 12px;
}
.modal-overlay {
  position: fixed;
  inset: 0;
  z-index: 1000;
  background: rgba(0, 0, 0, 0.45);
  backdrop-filter: blur(4px);
  display: grid;
  place-items: center;
}
.modal {
  background: var(--bg-card, #fff);
  border-radius: 12px;
  width: 520px;
  max-width: 94vw;
  max-height: 90vh;
  overflow-y: auto;
  box-shadow: 0 20px 60px rgba(0, 0, 0, 0.2);
}
.modal-wide {
  width: 680px;
}
.modal-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 18px 22px 0;
}
.modal-header h3 {
  font-size: 16px;
  font-weight: 600;
  margin: 0;
}
.modal-body {
  padding: 16px 22px;
}
.modal-footer {
  display: flex;
  justify-content: flex-end;
  gap: 8px;
  padding: 0 22px 18px;
}
.form-row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 12px;
}
.form-group {
  margin-bottom: 12px;
}
.review-item {
  display: flex;
  gap: 8px;
  align-items: center;
  flex-wrap: wrap;
  padding: 8px 10px;
  border: 1px solid var(--border-light);
  border-radius: 8px;
  margin-bottom: 6px;
  font-size: 13px;
}
.transcript-pre {
  white-space: pre-wrap;
  font-size: 13px;
  line-height: 1.7;
  background: var(--bg-subtle, #f8fafc);
  border-radius: 8px;
  padding: 12px;
  max-height: 420px;
  overflow-y: auto;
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
