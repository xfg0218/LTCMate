<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <button class="btn-ghost btn-sm" @click="$router.push('/bids')" style="margin-bottom:8px">← {{ $t('common.back') }}</button>
        <h1 class="page-title">{{ bid?.title || $t('common.loading') }}</h1>
        <p class="page-subtitle">{{ bid?.bidNumber }}</p>
      </div>
      <div class="page-actions" v-if="bid">
        <button class="btn btn-ai btn-sm" @click="handleAIInterpret" :disabled="aiLoading">🤖 {{ aiLoading ? $t('ai.aiProcessing') : $t('ai.aiInterpret') }}</button>
        <span class="badge" :class="bidStatusBadge(bid.status)" style="margin-right:8px">{{ $t(`bid.${bid.status}`) || bid.status }}</span>
        <button v-if="bid.status === 'draft'" class="btn btn-outline btn-sm" @click="advance('decision')">{{ $t('bid.toDecision') }}</button>
        <button v-if="bid.status === 'decision'" class="btn btn-primary btn-sm" @click="handleSubmitDecision">{{ $t('bid.submitDecision') }}</button>
        <button v-if="bid.status === 'decision'" class="btn btn-outline btn-sm" @click="advance('preparing')">{{ $t('bid.toPreparing') }}</button>
        <button v-if="bid.status === 'preparing'" class="btn btn-outline btn-sm" @click="advance('reviewing')">{{ $t('bid.toReviewing') }}</button>
        <button v-if="bid.status === 'reviewing'" class="btn btn-primary btn-sm" @click="openSubmitModal">{{ $t('bid.toSubmitted') }}</button>
        <button v-if="bid.status === 'submitted'" class="btn btn-outline btn-sm" @click="advance('opened')">{{ $t('bid.toOpened') }}</button>
        <button v-if="bid.status === 'opened'" class="btn btn-primary btn-sm" @click="showWinModal = true">{{ $t('bid.toWon') }}</button>
        <button v-if="bid.status === 'opened'" class="btn btn-danger btn-sm" @click="showLostModal = true">{{ $t('bid.toLost') }}</button>
        <button v-if="bid.status === 'won' || bid.status === 'lost'" class="btn btn-outline btn-sm" @click="advance('archived')">{{ $t('bid.toArchived') }}</button>
        <button v-if="!['archived', 'canceled'].includes(bid.status)" class="btn-ghost btn-sm" @click="handleCancel">{{ $t('bid.toCanceled') }}</button>
      </div>
    </div>

    <div v-if="loading" style="text-align:center;padding:60px;color:var(--text-tertiary)">{{ $t('common.loading') }}</div>

    <AIResultPanel v-if="aiInterpretResult" :generated-by="aiInterpretResult.generatedBy || 'ai'" @regenerate="handleAIInterpret">
      {{ typeof aiInterpretResult === 'string' ? aiInterpretResult : JSON.stringify(aiInterpretResult, null, 2) }}
    </AIResultPanel>

    <template v-else-if="bid">
      <div class="tab-bar">
        <div v-for="t in tabs" :key="t.key" class="tab-item" :class="{ active: activeTab === t.key }" @click="activeTab = t.key">{{ $t(t.label) }}</div>
      </div>

      <!-- 基本信息 -->
      <div v-if="activeTab === 'info'" class="detail-section">
        <div class="detail-grid">
          <div class="detail-item"><span class="label">{{ $t('bid.tenderType') }}</span><span class="value">{{ bid.tenderType ? $t(`bid.${bid.tenderType}`) : '-' }}</span></div>
          <div class="detail-item"><span class="label">{{ $t('bid.tenderAgency') }}</span><span class="value">{{ bid.tenderAgency || '-' }}</span></div>
          <div class="detail-item"><span class="label">{{ $t('bid.budgetAmount') }}</span><span class="value">¥{{ (bid.budgetAmount || 0).toLocaleString() }}</span></div>
          <div class="detail-item"><span class="label">{{ $t('bid.depositAmount') }}</span><span class="value">¥{{ (bid.depositAmount || 0).toLocaleString() }}</span></div>
          <div class="detail-item"><span class="label">{{ $t('bid.bidDeadline') }}</span><span class="value">{{ (bid.bidDeadline || '-').slice(0, 10) }}</span></div>
          <div class="detail-item"><span class="label">{{ $t('bid.openBidTime') }}</span><span class="value">{{ (bid.openBidTime || '-').slice(0, 10) }}</span></div>
          <div class="detail-item"><span class="label">{{ $t('bid.bidLocation') }}</span><span class="value">{{ bid.bidLocation || '-' }}</span></div>
          <div class="detail-item"><span class="label">{{ $t('bid.bidAmount') }}</span><span class="value">¥{{ (bid.bidAmount || 0).toLocaleString() }}</span></div>
          <div class="detail-item"><span class="label">{{ $t('bid.decision') }}</span><span class="value">{{ bid.decision ? $t(`bid.decision_${bid.decision}`) : '-' }}</span></div>
          <div class="detail-item" v-if="bid.winAmount"><span class="label">{{ $t('bid.winAmount') }}</span><span class="value">¥{{ bid.winAmount.toLocaleString() }}</span></div>
          <div class="detail-item" v-if="bid.winNoticeNo"><span class="label">{{ $t('bid.winNoticeNo') }}</span><span class="value">{{ bid.winNoticeNo }}</span></div>
          <div class="detail-item" v-if="bid.lostReason"><span class="label">{{ $t('bid.lostReason') }}</span><span class="value">{{ bid.lostReason }}</span></div>
        </div>
        <div v-if="bid.remark" class="detail-remark"><strong>{{ $t('bid.remark') }}：</strong>{{ bid.remark }}</div>

        <!-- 递交信息 -->
        <h3 class="sub-title">{{ $t('bid.submitInfo') }}</h3>
        <div class="detail-grid">
          <div class="detail-item"><span class="label">{{ $t('bid.submitMethod') }}</span><span class="value">{{ bid.submitMethod ? $t(`bid.submitMethod_${bid.submitMethod}`) : '-' }}</span></div>
          <div class="detail-item"><span class="label">{{ $t('bid.submittedAt') }}</span><span class="value">{{ bid.submittedAt || '-' }}</span></div>
          <div class="detail-item"><span class="label">{{ $t('bid.receiptNo') }}</span><span class="value">{{ bid.receiptNo || '-' }}</span></div>
        </div>

        <!-- 招标文件解读 -->
        <h3 class="sub-title">{{ $t('bid.interpretation') }}</h3>
        <div class="form-grid">
          <div class="form-group full"><label>{{ $t('bid.interpretationKeyPoints') }}</label><textarea class="form-input" rows="2" v-model="interpForm.keyPoints"></textarea></div>
          <div class="form-group full"><label>{{ $t('bid.interpretationQualification') }}</label><textarea class="form-input" rows="2" v-model="interpForm.qualification"></textarea></div>
          <div class="form-group full"><label>{{ $t('bid.interpretationRisks') }}</label><textarea class="form-input" rows="2" v-model="interpForm.risks"></textarea></div>
        </div>
        <button class="btn btn-outline btn-sm" @click="saveInterpretation">{{ $t('common.save') }}</button>

        <!-- 投标复盘 -->
        <h3 class="sub-title">{{ $t('bid.retrospective') }}</h3>
        <textarea class="form-input" rows="3" v-model="retroText" :placeholder="$t('bid.retrospectivePlaceholder')"></textarea>
        <button class="btn btn-outline btn-sm" style="margin-top:8px" @click="saveRetrospective">{{ $t('common.save') }}</button>
      </div>

      <!-- 编制分工 -->
      <div v-if="activeTab === 'tasks'" class="detail-section">
        <div style="margin-bottom:12px"><button class="btn btn-primary btn-sm" @click="openTaskModal">+ {{ $t('bid.addTask') }}</button></div>
        <table class="table">
          <thead><tr><th>{{ $t('bid.taskTitle') }}</th><th>{{ $t('bid.chapter') }}</th><th>{{ $t('bid.assigneeName') }}</th><th>{{ $t('bid.dueDate') }}</th><th>{{ $t('common.status') }}</th><th></th></tr></thead>
          <tbody>
            <tr v-for="t in tasks" :key="t.id">
              <td>{{ t.title }}</td>
              <td>{{ t.chapter || '-' }}</td>
              <td>{{ t.assigneeName || '-' }}</td>
              <td>{{ (t.dueDate || '-').slice(0, 10) }}</td>
              <td><span class="badge" :class="taskBadge(t.status)" style="cursor:pointer" @click="cycleTaskStatus(t)">{{ $t(`bid.taskStatus_${t.status}`) || t.status }}</span></td>
              <td><button class="btn-ghost btn-sm" @click="handleDeleteTask(t)">✕</button></td>
            </tr>
            <tr v-if="!tasks.length"><td colspan="6" style="text-align:center;color:var(--text-tertiary)">{{ $t('bid.noTasks') }}</td></tr>
          </tbody>
        </table>
      </div>

      <!-- 应标矩阵 -->
      <div v-if="activeTab === 'response'" class="detail-section">
        <div style="margin-bottom:12px"><button class="btn btn-primary btn-sm" @click="openRespModal">+ {{ $t('bid.addResponseItem') }}</button></div>
        <table class="table">
          <thead><tr><th>{{ $t('bid.seqNo') }}</th><th>{{ $t('bid.requirement') }}</th><th>{{ $t('bid.reqType') }}</th><th>{{ $t('bid.responseType') }}</th><th>{{ $t('bid.chapter') }}</th><th>{{ $t('common.status') }}</th><th></th></tr></thead>
          <tbody>
            <tr v-for="it in responseItems" :key="it.id">
              <td>{{ it.seqNo }}</td>
              <td style="max-width:320px">
                <div>{{ it.requirement }}</div>
                <div v-if="it.responseContent" style="font-size:12px;color:var(--text-secondary)">↳ {{ it.responseContent.slice(0, 60) }}</div>
                <div v-if="it.deviationNote" style="font-size:12px;color:var(--danger)">⚠ {{ it.deviationNote.slice(0, 60) }}</div>
              </td>
              <td><span class="badge" :class="it.reqType === 'mandatory' ? 'badge-danger' : it.reqType === 'bonus' ? 'badge-info' : 'badge-default'">{{ $t(`bid.reqType_${it.reqType}`) }}</span></td>
              <td>{{ $t(`bid.responseType_${it.responseType}`) }}</td>
              <td>{{ it.chapter || '-' }}</td>
              <td><span class="badge" :class="respBadge(it.status)">{{ $t(`bid.respStatus_${it.status}`) || it.status }}</span></td>
              <td>
                <button class="btn-ghost btn-sm" @click="openRespModal(it)">✎</button>
                <button class="btn-ghost btn-sm" @click="handleDeleteResp(it)">✕</button>
              </td>
            </tr>
            <tr v-if="!responseItems.length"><td colspan="7" style="text-align:center;color:var(--text-tertiary)">{{ $t('bid.noResponseItems') }}</td></tr>
          </tbody>
        </table>
      </div>

      <!-- 答疑澄清 -->
      <div v-if="activeTab === 'questions'" class="detail-section">
        <div style="margin-bottom:12px"><button class="btn btn-primary btn-sm" @click="showQuestionModal = true; questionForm = { category: 'technical' }">+ {{ $t('bid.addQuestion') }}</button></div>
        <div v-for="q in questions" :key="q.id" class="timeline-item">
          <div class="timeline-header">
            <span class="badge badge-info">{{ $t(`bid.category_${q.category}`) || q.category }}</span>
            <span class="badge" :class="q.status === 'answered' ? 'badge-success' : q.status === 'closed' ? 'badge-default' : 'badge-warning'">{{ $t(`bid.questionStatus_${q.status}`) || q.status }}</span>
            <span style="flex:1;font-size:13px;font-weight:600">{{ q.question }}</span>
            <button class="btn-ghost btn-sm" @click="openAnswerModal(q)">✎</button>
            <button class="btn-ghost btn-sm" @click="handleDeleteQuestion(q)">✕</button>
          </div>
          <div v-if="q.answer" style="margin-top:4px;font-size:13px;color:var(--text-secondary)">↳ {{ q.answer }}<span v-if="q.answerSource">（{{ q.answerSource }}）</span></div>
        </div>
        <div v-if="!questions.length" style="text-align:center;color:var(--text-tertiary);padding:20px">{{ $t('bid.noQuestions') }}</div>
      </div>

      <!-- 标书文档 -->
      <div v-if="activeTab === 'documents'" class="detail-section">
        <div style="margin-bottom:12px"><button class="btn btn-primary btn-sm" @click="showDocModal = true; docForm = { docType: 'technical' }">+ {{ $t('bid.addDocument') }}</button></div>
        <table class="table">
          <thead><tr><th>{{ $t('bid.docType') }}</th><th>{{ $t('common.name') }}</th><th>{{ $t('bid.contentSummary') }}</th><th></th></tr></thead>
          <tbody>
            <tr v-for="d in documents" :key="d.id">
              <td>{{ $t(`bid.${d.docType}`) || d.docType }}</td>
              <td>{{ d.title }}</td>
              <td style="max-width:300px;overflow:hidden;text-overflow:ellipsis">{{ d.contentSummary || '-' }}</td>
              <td><button class="btn-ghost btn-sm" @click="handleDeleteDoc(d)">✕</button></td>
            </tr>
            <tr v-if="!documents.length"><td colspan="4" style="text-align:center;color:var(--text-tertiary)">{{ $t('bid.noDocuments') }}</td></tr>
          </tbody>
        </table>
      </div>

      <!-- 评审记录 -->
      <div v-if="activeTab === 'reviews'" class="detail-section">
        <div style="margin-bottom:12px"><button class="btn btn-primary btn-sm" @click="showReviewModal = true; reviewForm = { reviewType: 'technical' }">+ {{ $t('bid.addReview') }}</button></div>
        <div v-for="r in reviews" :key="r.id" class="timeline-item">
          <div class="timeline-header">
            <span class="badge badge-info">{{ $t(`bid.${r.reviewType}`) || r.reviewType }}</span>
            <span class="badge" :class="r.reviewResult === 'pass' ? 'badge-success' : r.reviewResult === 'fail' ? 'badge-danger' : 'badge-warning'">{{ $t(`bid.${r.reviewResult}`) || r.reviewResult }}</span>
            <span style="font-size:12px;color:var(--text-tertiary)">{{ (r.reviewedAt || '').slice(0, 10) }}</span>
          </div>
          <div v-if="r.reviewNotes" style="margin-top:4px;font-size:13px">{{ r.reviewNotes }}</div>
        </div>
        <div v-if="!reviews.length" style="text-align:center;color:var(--text-tertiary);padding:20px">{{ $t('bid.noReviews') }}</div>
      </div>

      <!-- 保证金 -->
      <div v-if="activeTab === 'guarantees'" class="detail-section">
        <div style="margin-bottom:12px"><button class="btn btn-primary btn-sm" @click="showGuaranteeModal = true; guaranteeForm = { paymentType: 'transfer' }">+ {{ $t('bid.addGuarantee') }}</button></div>
        <table class="table">
          <thead><tr><th>{{ $t('bid.amount') }}</th><th>{{ $t('bid.paymentType') }}</th><th>{{ $t('bid.paymentDate') }}</th><th>{{ $t('bid.receiptNo') }}</th><th>{{ $t('bid.refundStatus') }}</th><th></th></tr></thead>
          <tbody>
            <tr v-for="g in guarantees" :key="g.id">
              <td style="font-weight:600">¥{{ (g.amount || 0).toLocaleString() }}</td>
              <td>{{ $t(`bid.paymentType_${g.paymentType}`) || g.paymentType }}</td>
              <td>{{ g.paymentDate || '-' }}</td>
              <td>{{ g.receiptNo || '-' }}</td>
              <td>
                <span class="badge" :class="g.refundStatus === 'refunded' ? 'badge-success' : g.refundStatus === 'forfeited' ? 'badge-danger' : 'badge-warning'">{{ $t(`bid.refundStatus_${g.refundStatus}`) || g.refundStatus }}</span>
                <button v-if="g.refundStatus === 'pending'" class="btn-ghost btn-sm" @click="markRefunded(g)">{{ $t('bid.refundStatus_refunded') }}</button>
              </td>
              <td></td>
            </tr>
            <tr v-if="!guarantees.length"><td colspan="6" style="text-align:center;color:var(--text-tertiary)">{{ $t('bid.noGuarantees') }}</td></tr>
          </tbody>
        </table>
      </div>

      <!-- 开标记录 -->
      <div v-if="activeTab === 'opening'" class="detail-section">
        <div style="margin-bottom:12px"><button class="btn btn-primary btn-sm" @click="showOpeningModal = true; openingForm = {}">+ {{ $t('bid.addOpening') }}</button></div>
        <div v-for="o in openings" :key="o.id" class="timeline-item">
          <div class="timeline-header">
            <span class="badge badge-info">{{ (o.openingTime || '').slice(0, 16) }}</span>
            <span style="font-size:13px">{{ o.openingLocation }}</span>
            <span v-if="o.ourRanking" class="badge badge-warning">{{ $t('bid.ourRanking') }}: {{ o.ourRanking }}</span>
            <span v-if="o.ourScore" class="badge badge-success">{{ $t('bid.ourScore') }}: {{ o.ourScore }}</span>
          </div>
          <div v-if="o.remark" style="margin-top:4px;font-size:13px">{{ o.remark }}</div>
        </div>
        <div v-if="!openings.length" style="text-align:center;color:var(--text-tertiary);padding:20px">{{ $t('bid.noOpening') }}</div>
      </div>

      <!-- 竞争对手 -->
      <div v-if="activeTab === 'competitors'" class="detail-section">
        <div style="margin-bottom:12px"><button class="btn btn-primary btn-sm" @click="showCompModal = true; compForm = {}">+ {{ $t('bid.addCompetitor') }}</button></div>
        <table class="table">
          <thead><tr><th>{{ $t('bid.competitorName') }}</th><th>{{ $t('bid.quoteAmount') }}</th><th>{{ $t('bid.ranking') }}</th><th>{{ $t('bid.isWinner') }}</th><th>{{ $t('bid.advantages') }}</th><th>{{ $t('bid.disadvantages') }}</th></tr></thead>
          <tbody>
            <tr v-for="c in competitors" :key="c.id">
              <td>{{ c.competitorName }}</td>
              <td>¥{{ (c.bidAmount || 0).toLocaleString() }}</td>
              <td>{{ c.ranking || '-' }}</td>
              <td><span v-if="c.isWinner" class="badge badge-success">✓</span><span v-else>-</span></td>
              <td style="max-width:180px">{{ c.advantage || '-' }}</td>
              <td style="max-width:180px">{{ c.disadvantage || '-' }}</td>
            </tr>
            <tr v-if="!competitors.length"><td colspan="6" style="text-align:center;color:var(--text-tertiary)">{{ $t('bid.noCompetitors') }}</td></tr>
          </tbody>
        </table>
      </div>

      <!-- 选配人员 -->
      <div v-if="activeTab === 'personnel'" class="detail-section">
        <div style="margin-bottom:12px;display:flex;gap:8px">
          <button class="btn btn-primary btn-sm" @click="showPersonnelModal = true; personnelForm = { role: 'tech_lead' }">+ {{ $t('bid.addPersonnelAssign') }}</button>
        </div>
        <table class="table">
          <thead><tr><th>{{ $t('common.name') }}</th><th>{{ $t('bid.role') }}</th><th>{{ $t('bid.responsibility') }}</th><th></th></tr></thead>
          <tbody>
            <tr v-for="pa in personnelList" :key="pa.id">
              <td>{{ pa.personnelName || pa.personnelId }}</td>
              <td>{{ $t(`bid.role_${pa.role}`) || pa.role }}</td>
              <td>{{ pa.responsibility || '-' }}</td>
              <td><button class="btn-ghost btn-sm" @click="removePersonnel(pa)">✕</button></td>
            </tr>
            <tr v-if="!personnelList.length"><td colspan="4" style="text-align:center;color:var(--text-tertiary)">{{ $t('bid.noPersonnelAssign') }}</td></tr>
          </tbody>
        </table>
      </div>

      <!-- 联合体 -->
      <div v-if="activeTab === 'consortium'" class="detail-section">
        <div style="margin-bottom:12px;display:flex;gap:12px;align-items:center">
          <label style="display:flex;align-items:center;gap:4px"><input type="checkbox" v-model="bid.isConsortium" @change="saveConsortiumFlag" /> {{ $t('bid.isConsortium') }}</label>
          <select v-if="bid.isConsortium" class="form-input" style="width:140px" v-model="bid.consortiumRole" @change="saveConsortiumFlag">
            <option value="lead">{{ $t('bid.role_lead') }}</option>
            <option value="participant">{{ $t('bid.role_participant') }}</option>
          </select>
          <button class="btn btn-primary btn-sm" style="margin-left:auto" @click="showConsortiumModal = true; consForm = { role: 'participant' }">+ {{ $t('bid.addConsortium') }}</button>
        </div>
        <table class="table">
          <thead><tr><th>{{ $t('bid.partnerName') }}</th><th>{{ $t('bid.role') }}</th><th>{{ $t('bid.scope') }}</th><th>{{ $t('bid.agreementDate') }}</th><th>{{ $t('common.status') }}</th><th></th></tr></thead>
          <tbody>
            <tr v-for="cs in consortia" :key="cs.id">
              <td>{{ cs.partnerName }}</td>
              <td>{{ $t(`bid.role_${cs.role}`) || cs.role }}</td>
              <td style="max-width:200px">{{ cs.scope || '-' }}</td>
              <td>{{ (cs.agreementDate || '-').slice(0, 10) }}</td>
              <td><span class="badge" :class="cs.status === 'active' ? 'badge-success' : 'badge-default'">{{ cs.status }}</span></td>
              <td><button class="btn-ghost btn-sm" @click="handleDeleteConsortium(cs)">✕</button></td>
            </tr>
            <tr v-if="!consortia.length"><td colspan="6" style="text-align:center;color:var(--text-tertiary)">{{ $t('bid.noConsortium') }}</td></tr>
          </tbody>
        </table>
      </div>

      <!-- 合规纪律 -->
      <div v-if="activeTab === 'compliance'" class="detail-section">
        <h3 class="sub-title">{{ $t('bid.complianceChecklist') }}</h3>
        <div v-if="!complianceList.length" style="margin-bottom:12px">
          <button class="btn btn-primary btn-sm" @click="initChecklist">+ {{ $t('bid.initChecklist') }}</button>
        </div>
        <div v-for="item in complianceList" :key="item.id" style="display:flex;align-items:center;gap:8px;padding:6px 0;border-bottom:1px solid var(--border-color)">
          <input type="checkbox" :checked="item.passed" @change="toggleCheck(item)" />
          <span :style="{ textDecoration: item.passed ? 'line-through' : 'none', color: item.passed ? 'var(--text-tertiary)' : 'inherit' }">{{ item.checkItem }}</span>
          <span class="badge badge-info" style="font-size:11px">{{ $t(`bid.checkCat_${item.checkCategory}`) || item.checkCategory }}</span>
        </div>

        <h3 class="sub-title">{{ $t('bid.disciplineRecords') }}</h3>
        <div style="margin-bottom:12px"><button class="btn btn-primary btn-sm" @click="showDiscModal = true; discForm = { type: 'violation' }">+ {{ $t('bid.addDiscipline') }}</button></div>
        <div v-for="d in disciplineList" :key="d.id" class="timeline-item">
          <div class="timeline-header">
            <span class="badge" :class="d.type === 'violation' ? 'badge-danger' : d.type === 'warning' ? 'badge-warning' : 'badge-success'">{{ $t(`bid.disc_${d.type}`) || d.type }}</span>
            <span style="font-weight:600">{{ d.title }}</span>
            <span class="badge" :class="d.status === 'resolved' ? 'badge-success' : 'badge-default'">{{ d.status }}</span>
          </div>
          <div v-if="d.description" style="margin-top:4px;font-size:13px;color:var(--text-secondary)">{{ d.description }}</div>
        </div>
        <div v-if="!disciplineList.length" style="text-align:center;color:var(--text-tertiary);padding:20px">{{ $t('bid.noDiscipline') }}</div>
      </div>

      <!-- 评分 -->
      <div v-if="activeTab === 'scoring'" class="detail-section">
        <h3 class="sub-title">{{ $t('bid.scoringCriteria') || '评分标准' }}</h3>
        <div style="margin-bottom:12px;display:flex;gap:8px;align-items:flex-end;flex-wrap:wrap">
          <div class="form-group" style="margin:0"><label>{{ $t('common.name') }}</label><input class="form-input" v-model="criteriaForm.name" style="width:160px" /></div>
          <div class="form-group" style="margin:0"><label>{{ $t('bid.weight') || '权重' }}</label><input class="form-input" type="number" v-model.number="criteriaForm.weight" style="width:80px" /></div>
          <div class="form-group" style="margin:0"><label>{{ $t('bid.maxScore') || '满分' }}</label><input class="form-input" type="number" v-model.number="criteriaForm.maxScore" style="width:80px" /></div>
          <button class="btn btn-primary btn-sm" @click="handleAddCriteria">+ {{ $t('common.add') || '添加' }}</button>
        </div>
        <table class="table" v-if="scoringCriteria.length">
          <thead><tr><th>{{ $t('common.name') }}</th><th>{{ $t('bid.weight') || '权重' }}</th><th>{{ $t('bid.maxScore') || '满分' }}</th><th>{{ $t('bid.myScore') || '我的评分' }}</th><th>{{ $t('bid.comment') || '备注' }}</th><th></th></tr></thead>
          <tbody>
            <tr v-for="crit in scoringCriteria" :key="crit.id">
              <td>{{ crit.name }}</td>
              <td>{{ crit.weight }}</td>
              <td>{{ crit.maxScore }}</td>
              <td><input class="form-input" type="number" :value="getMyScore(crit.id)" @input="setMyScore(crit.id, $event.target.value)" style="width:80px" :max="crit.maxScore" min="0" /></td>
              <td><input class="form-input" :value="getMyComment(crit.id)" @input="setMyComment(crit.id, $event.target.value)" style="width:200px" /></td>
              <td><button class="btn btn-outline btn-sm" @click="handleSubmitScore(crit.id)">{{ $t('common.save') || '保存' }}</button></td>
            </tr>
          </tbody>
        </table>
        <div v-else style="text-align:center;color:var(--text-tertiary);padding:20px">{{ $t('bid.noScoringCriteria') || '暂无评分标准，请先添加' }}</div>

        <h3 class="sub-title">{{ $t('bid.scoreSummary') || '评分汇总' }}</h3>
        <div v-if="scoreSummary.evaluatorSummaries?.length">
          <table class="table">
            <thead><tr><th>{{ $t('bid.evaluator') || '评审人' }}</th><th>{{ $t('bid.weightedScore') || '加权总分' }}</th></tr></thead>
            <tbody>
              <tr v-for="s in sortedSummaries" :key="s.evaluatorId">
                <td>{{ s.evaluatorId }}</td>
                <td><strong>{{ s.weightedScore.toFixed(1) }}</strong></td>
              </tr>
            </tbody>
          </table>
        </div>
        <div v-else style="text-align:center;color:var(--text-tertiary);padding:20px">{{ $t('bid.noScores') || '暂无评分数据' }}</div>
      </div>
    </template>

    <!-- 递交 Modal -->
    <div v-if="showSubmitModal" class="modal-overlay" @click.self="showSubmitModal = false">
      <div class="modal">
        <div class="modal-header"><h2>{{ $t('bid.toSubmitted') }}</h2><button class="btn-ghost" @click="showSubmitModal = false">✕</button></div>
        <div class="modal-body">
          <div class="form-group"><label>{{ $t('bid.submitMethod') }}</label>
            <select class="form-input" v-model="submitForm.submit_method">
              <option value="onsite">{{ $t('bid.submitMethod_onsite') }}</option>
              <option value="mail">{{ $t('bid.submitMethod_mail') }}</option>
              <option value="electronic">{{ $t('bid.submitMethod_electronic') }}</option>
            </select>
          </div>
          <div class="form-group"><label>{{ $t('bid.submittedAt') }}</label><input class="form-input" type="date" v-model="submitForm.submitted_at" /></div>
          <div class="form-group"><label>{{ $t('bid.receiptNo') }}</label><input class="form-input" v-model="submitForm.receipt_no" /></div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-ghost" @click="showSubmitModal = false">{{ $t('common.cancel') }}</button>
          <button class="btn btn-primary" @click="handleSubmit">{{ $t('common.save') }}</button>
        </div>
      </div>
    </div>

    <!-- 中标 Modal -->
    <div v-if="showWinModal" class="modal-overlay" @click.self="showWinModal = false">
      <div class="modal">
        <div class="modal-header"><h2>{{ $t('bid.toWon') }}</h2><button class="btn-ghost" @click="showWinModal = false">✕</button></div>
        <div class="modal-body">
          <div class="form-group"><label>{{ $t('bid.winAmount') }}</label><input class="form-input" type="number" v-model.number="winForm.winAmount" /></div>
          <div class="form-group"><label>{{ $t('bid.winNoticeNo') }}</label><input class="form-input" v-model="winForm.winNoticeNo" /></div>
          <div class="form-group"><label>{{ $t('bid.winDate') }}</label><input class="form-input" type="date" v-model="winForm.winDate" /></div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-ghost" @click="showWinModal = false">{{ $t('common.cancel') }}</button>
          <button class="btn btn-primary" @click="handleWin">{{ $t('common.save') }}</button>
        </div>
      </div>
    </div>

    <!-- 丢标 Modal -->
    <div v-if="showLostModal" class="modal-overlay" @click.self="showLostModal = false">
      <div class="modal">
        <div class="modal-header"><h2>{{ $t('bid.toLost') }}</h2><button class="btn-ghost" @click="showLostModal = false">✕</button></div>
        <div class="modal-body">
          <div class="form-group"><label>{{ $t('bid.lostReason') }}</label><textarea class="form-input" rows="3" v-model="lostForm.lostReason"></textarea></div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-ghost" @click="showLostModal = false">{{ $t('common.cancel') }}</button>
          <button class="btn btn-primary" @click="handleLost">{{ $t('common.save') }}</button>
        </div>
      </div>
    </div>

    <!-- 分工 Modal -->
    <div v-if="showTaskModal" class="modal-overlay" @click.self="showTaskModal = false">
      <div class="modal">
        <div class="modal-header"><h2>{{ $t('bid.addTask') }}</h2><button class="btn-ghost" @click="showTaskModal = false">✕</button></div>
        <div class="modal-body">
          <div class="form-group"><label>{{ $t('bid.taskTitle') }} *</label><input class="form-input" v-model="taskForm.title" /></div>
          <div class="form-group"><label>{{ $t('bid.chapter') }}</label><input class="form-input" v-model="taskForm.chapter" /></div>
          <div class="form-group"><label>{{ $t('bid.assigneeName') }}</label><input class="form-input" v-model="taskForm.assigneeName" /></div>
          <div class="form-group"><label>{{ $t('bid.dueDate') }}</label><input class="form-input" type="date" v-model="taskForm.dueDate" /></div>
          <div class="form-group"><label>{{ $t('bid.remark') }}</label><textarea class="form-input" rows="2" v-model="taskForm.note"></textarea></div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-ghost" @click="showTaskModal = false">{{ $t('common.cancel') }}</button>
          <button class="btn btn-primary" @click="handleSaveTask">{{ $t('common.save') }}</button>
        </div>
      </div>
    </div>

    <!-- 应标条目 Modal -->
    <div v-if="showRespModal" class="modal-overlay" @click.self="showRespModal = false">
      <div class="modal" style="max-width:640px">
        <div class="modal-header"><h2>{{ respForm.id ? $t('common.edit') : $t('bid.addResponseItem') }}</h2><button class="btn-ghost" @click="showRespModal = false">✕</button></div>
        <div class="modal-body">
          <div class="form-group"><label>{{ $t('bid.requirement') }} *</label><textarea class="form-input" rows="2" v-model="respForm.requirement"></textarea></div>
          <div class="form-row">
            <div class="form-group"><label>{{ $t('bid.seqNo') }}</label><input class="form-input" type="number" v-model.number="respForm.seqNo" /></div>
            <div class="form-group"><label>{{ $t('bid.reqType') }}</label>
              <select class="form-input" v-model="respForm.reqType">
                <option value="mandatory">{{ $t('bid.reqType_mandatory') }}</option>
                <option value="bonus">{{ $t('bid.reqType_bonus') }}</option>
                <option value="normal">{{ $t('bid.reqType_normal') }}</option>
              </select>
            </div>
          </div>
          <div class="form-row">
            <div class="form-group"><label>{{ $t('bid.responseType') }}</label>
              <select class="form-input" v-model="respForm.responseType">
                <option value="full">{{ $t('bid.responseType_full') }}</option>
                <option value="exceed">{{ $t('bid.responseType_exceed') }}</option>
                <option value="deviate">{{ $t('bid.responseType_deviate') }}</option>
              </select>
            </div>
            <div class="form-group"><label>{{ $t('bid.chapter') }}</label><input class="form-input" v-model="respForm.chapter" /></div>
          </div>
          <div class="form-group"><label>{{ $t('bid.responseContent') }}</label><textarea class="form-input" rows="2" v-model="respForm.responseContent"></textarea></div>
          <div class="form-group"><label>{{ $t('bid.deviationNote') }}</label><textarea class="form-input" rows="2" v-model="respForm.deviationNote"></textarea></div>
          <div class="form-row">
            <div class="form-group"><label>{{ $t('bid.ownerName') }}</label><input class="form-input" v-model="respForm.ownerName" /></div>
            <div class="form-group"><label>{{ $t('common.status') }}</label>
              <select class="form-input" v-model="respForm.status">
                <option value="pending">{{ $t('bid.respStatus_pending') }}</option>
                <option value="responded">{{ $t('bid.respStatus_responded') }}</option>
                <option value="confirmed">{{ $t('bid.respStatus_confirmed') }}</option>
              </select>
            </div>
          </div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-ghost" @click="showRespModal = false">{{ $t('common.cancel') }}</button>
          <button class="btn btn-primary" @click="handleSaveResp">{{ $t('common.save') }}</button>
        </div>
      </div>
    </div>

    <!-- 答疑 Modal -->
    <div v-if="showQuestionModal" class="modal-overlay" @click.self="showQuestionModal = false">
      <div class="modal">
        <div class="modal-header"><h2>{{ $t('bid.addQuestion') }}</h2><button class="btn-ghost" @click="showQuestionModal = false">✕</button></div>
        <div class="modal-body">
          <div class="form-group"><label>{{ $t('bid.question') }} *</label><textarea class="form-input" rows="2" v-model="questionForm.question"></textarea></div>
          <div class="form-group"><label>{{ $t('bid.category') }}</label>
            <select class="form-input" v-model="questionForm.category">
              <option value="technical">{{ $t('bid.category_technical') }}</option>
              <option value="commercial">{{ $t('bid.category_commercial') }}</option>
              <option value="qualification">{{ $t('bid.category_qualification') }}</option>
              <option value="format">{{ $t('bid.category_format') }}</option>
              <option value="other">{{ $t('bid.category_other') }}</option>
            </select>
          </div>
          <div class="form-group"><label>{{ $t('bid.dueDate') }}</label><input class="form-input" type="date" v-model="questionForm.dueDate" /></div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-ghost" @click="showQuestionModal = false">{{ $t('common.cancel') }}</button>
          <button class="btn btn-primary" @click="handleSaveQuestion">{{ $t('common.save') }}</button>
        </div>
      </div>
    </div>

    <!-- 答复 Modal -->
    <div v-if="showAnswerModal" class="modal-overlay" @click.self="showAnswerModal = false">
      <div class="modal">
        <div class="modal-header"><h2>{{ $t('bid.answer') }}</h2><button class="btn-ghost" @click="showAnswerModal = false">✕</button></div>
        <div class="modal-body">
          <div class="form-group"><label>{{ $t('bid.answer') }}</label><textarea class="form-input" rows="3" v-model="answerForm.answer"></textarea></div>
          <div class="form-group"><label>{{ $t('bid.answerSource') }}</label><input class="form-input" v-model="answerForm.answerSource" /></div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-ghost" @click="showAnswerModal = false">{{ $t('common.cancel') }}</button>
          <button class="btn btn-primary" @click="handleSaveAnswer">{{ $t('common.save') }}</button>
        </div>
      </div>
    </div>

    <!-- 文档 Modal -->
    <div v-if="showDocModal" class="modal-overlay" @click.self="showDocModal = false">
      <div class="modal">
        <div class="modal-header"><h2>{{ $t('bid.addDocument') }}</h2><button class="btn-ghost" @click="showDocModal = false">✕</button></div>
        <div class="modal-body">
          <div class="form-group"><label>{{ $t('bid.docType') }}</label>
            <select class="form-input" v-model="docForm.docType">
              <option value="commercial">{{ $t('bid.commercial') }}</option>
              <option value="technical">{{ $t('bid.technical') }}</option>
              <option value="qualification">{{ $t('bid.qualification') }}</option>
              <option value="proposal">{{ $t('bid.proposal') }}</option>
            </select>
          </div>
          <div class="form-group"><label>{{ $t('common.name') }} *</label><input class="form-input" v-model="docForm.title" /></div>
          <div class="form-group"><label>{{ $t('bid.contentSummary') }}</label><textarea class="form-input" v-model="docForm.contentSummary" rows="2"></textarea></div>
          <div class="form-group"><label>{{ $t('bid.fileUrl') }}</label><input class="form-input" v-model="docForm.fileUrl" /></div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-ghost" @click="showDocModal = false">{{ $t('common.cancel') }}</button>
          <button class="btn btn-primary" @click="handleSaveDoc">{{ $t('common.save') }}</button>
        </div>
      </div>
    </div>

    <!-- 评审 Modal -->
    <div v-if="showReviewModal" class="modal-overlay" @click.self="showReviewModal = false">
      <div class="modal">
        <div class="modal-header"><h2>{{ $t('bid.addReview') }}</h2><button class="btn-ghost" @click="showReviewModal = false">✕</button></div>
        <div class="modal-body">
          <div class="form-group"><label>{{ $t('bid.reviewType') }}</label>
            <select class="form-input" v-model="reviewForm.reviewType">
              <option value="technical">{{ $t('bid.technicalReview') }}</option>
              <option value="commercial">{{ $t('bid.commercialReview') }}</option>
              <option value="qualification">{{ $t('bid.qualification') }}</option>
              <option value="format">{{ $t('bid.format') }}</option>
              <option value="compliance">{{ $t('bid.compliance') }}</option>
              <option value="final">{{ $t('bid.finalReview') }}</option>
            </select>
          </div>
          <div class="form-group"><label>{{ $t('bid.reviewResult') }}</label>
            <select class="form-input" v-model="reviewForm.reviewResult">
              <option value="pass">{{ $t('bid.pass') }}</option>
              <option value="conditional">{{ $t('bid.conditional') }}</option>
              <option value="fail">{{ $t('bid.fail') }}</option>
            </select>
          </div>
          <div class="form-group"><label>{{ $t('bid.comments') }}</label><textarea class="form-input" v-model="reviewForm.reviewNotes" rows="3"></textarea></div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-ghost" @click="showReviewModal = false">{{ $t('common.cancel') }}</button>
          <button class="btn btn-primary" @click="handleSaveReview">{{ $t('common.save') }}</button>
        </div>
      </div>
    </div>

    <!-- 保证金 Modal -->
    <div v-if="showGuaranteeModal" class="modal-overlay" @click.self="showGuaranteeModal = false">
      <div class="modal">
        <div class="modal-header"><h2>{{ $t('bid.addGuarantee') }}</h2><button class="btn-ghost" @click="showGuaranteeModal = false">✕</button></div>
        <div class="modal-body">
          <div class="form-group"><label>{{ $t('bid.depositAmount') }} *</label><input class="form-input" type="number" v-model.number="guaranteeForm.amount" /></div>
          <div class="form-group"><label>{{ $t('bid.paymentType') }}</label>
            <select class="form-input" v-model="guaranteeForm.paymentType">
              <option value="transfer">{{ $t('bid.paymentType_transfer') }}</option>
              <option value="bank_guarantee">{{ $t('bid.paymentType_bank_guarantee') }}</option>
              <option value="insurance">{{ $t('bid.paymentType_insurance') }}</option>
            </select>
          </div>
          <div class="form-group"><label>{{ $t('bid.paymentDate') }}</label><input class="form-input" type="date" v-model="guaranteeForm.paymentDate" /></div>
          <div class="form-group"><label>{{ $t('bid.receiptNo') }}</label><input class="form-input" v-model="guaranteeForm.receiptNo" /></div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-ghost" @click="showGuaranteeModal = false">{{ $t('common.cancel') }}</button>
          <button class="btn btn-primary" @click="handleSaveGuarantee">{{ $t('common.save') }}</button>
        </div>
      </div>
    </div>

    <!-- 开标 Modal -->
    <div v-if="showOpeningModal" class="modal-overlay" @click.self="showOpeningModal = false">
      <div class="modal">
        <div class="modal-header"><h2>{{ $t('bid.addOpening') }}</h2><button class="btn-ghost" @click="showOpeningModal = false">✕</button></div>
        <div class="modal-body">
          <div class="form-row">
            <div class="form-group"><label>{{ $t('bid.openingTime') }}</label><input class="form-input" type="date" v-model="openingForm.openingTime" /></div>
            <div class="form-group"><label>{{ $t('bid.openingLocation') }}</label><input class="form-input" v-model="openingForm.openingLocation" /></div>
          </div>
          <div class="form-row">
            <div class="form-group"><label>{{ $t('bid.ourRanking') }}</label><input class="form-input" type="number" v-model.number="openingForm.ourRanking" /></div>
            <div class="form-group"><label>{{ $t('bid.ourScore') }}</label><input class="form-input" type="number" v-model.number="openingForm.ourScore" /></div>
          </div>
          <div class="form-group"><label>{{ $t('bid.remark') }}</label><textarea class="form-input" rows="2" v-model="openingForm.remark"></textarea></div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-ghost" @click="showOpeningModal = false">{{ $t('common.cancel') }}</button>
          <button class="btn btn-primary" @click="handleSaveOpening">{{ $t('common.save') }}</button>
        </div>
      </div>
    </div>

    <!-- 竞争对手 Modal -->
    <div v-if="showCompModal" class="modal-overlay" @click.self="showCompModal = false">
      <div class="modal">
        <div class="modal-header"><h2>{{ $t('bid.addCompetitor') }}</h2><button class="btn-ghost" @click="showCompModal = false">✕</button></div>
        <div class="modal-body">
          <div class="form-group"><label>{{ $t('bid.competitorName') }} *</label><input class="form-input" v-model="compForm.competitorName" /></div>
          <div class="form-row">
            <div class="form-group"><label>{{ $t('bid.quoteAmount') }}</label><input class="form-input" type="number" v-model.number="compForm.bidAmount" /></div>
            <div class="form-group"><label>{{ $t('bid.ranking') }}</label><input class="form-input" type="number" v-model.number="compForm.ranking" /></div>
          </div>
          <div class="form-group"><label>{{ $t('bid.advantages') }}</label><textarea class="form-input" v-model="compForm.advantage" rows="2"></textarea></div>
          <div class="form-group"><label>{{ $t('bid.disadvantages') }}</label><textarea class="form-input" v-model="compForm.disadvantage" rows="2"></textarea></div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-ghost" @click="showCompModal = false">{{ $t('common.cancel') }}</button>
          <button class="btn btn-primary" @click="handleSaveComp">{{ $t('common.save') }}</button>
        </div>
      </div>
    </div>

    <!-- 选配人员 Modal -->
    <div v-if="showPersonnelModal" class="modal-overlay" @click.self="showPersonnelModal = false">
      <div class="modal">
        <div class="modal-header"><h2>{{ $t('bid.addPersonnelAssign') }}</h2><button class="btn-ghost" @click="showPersonnelModal = false">✕</button></div>
        <div class="modal-body">
          <div class="form-group"><label>{{ $t('bid.personnelSelect') }}</label>
            <select class="form-input" v-model="personnelForm.personnelId">
              <option value="">{{ $t('common.pleaseSelect') }}</option>
              <option v-for="p in allPersonnel" :key="p.id" :value="p.id">{{ p.name }}（{{ p.title || '-' }}）</option>
            </select>
          </div>
          <div class="form-group"><label>{{ $t('bid.role') }}</label>
            <select class="form-input" v-model="personnelForm.role">
              <option value="project_manager">{{ $t('bid.role_project_manager') }}</option>
              <option value="tech_lead">{{ $t('bid.role_tech_lead') }}</option>
              <option value="architect">{{ $t('bid.role_architect') }}</option>
              <option value="developer">{{ $t('bid.role_developer') }}</option>
              <option value="qa">{{ $t('bid.role_qa') }}</option>
              <option value="other">{{ $t('bid.role_other') }}</option>
            </select>
          </div>
          <div class="form-group"><label>{{ $t('bid.responsibility') }}</label><textarea class="form-input" rows="2" v-model="personnelForm.responsibility"></textarea></div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-ghost" @click="showPersonnelModal = false">{{ $t('common.cancel') }}</button>
          <button class="btn btn-primary" @click="handleSavePersonnel">{{ $t('common.save') }}</button>
        </div>
      </div>
    </div>

    <!-- 联合体 Modal -->
    <div v-if="showConsortiumModal" class="modal-overlay" @click.self="showConsortiumModal = false">
      <div class="modal">
        <div class="modal-header"><h2>{{ $t('bid.addConsortium') }}</h2><button class="btn-ghost" @click="showConsortiumModal = false">✕</button></div>
        <div class="modal-body">
          <div class="form-group"><label>{{ $t('bid.partnerName') }} *</label><input class="form-input" v-model="consForm.partnerName" /></div>
          <div class="form-group"><label>{{ $t('bid.role') }}</label>
            <select class="form-input" v-model="consForm.role">
              <option value="lead">{{ $t('bid.role_lead') }}</option>
              <option value="participant">{{ $t('bid.role_participant') }}</option>
            </select>
          </div>
          <div class="form-group"><label>{{ $t('bid.scope') }}</label><textarea class="form-input" rows="2" v-model="consForm.scope"></textarea></div>
          <div class="form-row">
            <div class="form-group"><label>{{ $t('bid.contactName') }}</label><input class="form-input" v-model="consForm.contactName" /></div>
            <div class="form-group"><label>{{ $t('bid.contactPhone') }}</label><input class="form-input" v-model="consForm.contactPhone" /></div>
          </div>
          <div class="form-group"><label>{{ $t('bid.agreementDate') }}</label><input class="form-input" type="date" v-model="consForm.agreementDate" /></div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-ghost" @click="showConsortiumModal = false">{{ $t('common.cancel') }}</button>
          <button class="btn btn-primary" @click="handleSaveConsortium">{{ $t('common.save') }}</button>
        </div>
      </div>
    </div>

    <!-- 纪律记录 Modal -->
    <div v-if="showDiscModal" class="modal-overlay" @click.self="showDiscModal = false">
      <div class="modal">
        <div class="modal-header"><h2>{{ $t('bid.addDiscipline') }}</h2><button class="btn-ghost" @click="showDiscModal = false">✕</button></div>
        <div class="modal-body">
          <div class="form-group"><label>{{ $t('bid.discType') }}</label>
            <select class="form-input" v-model="discForm.type">
              <option value="violation">{{ $t('bid.disc_violation') }}</option>
              <option value="warning">{{ $t('bid.disc_warning') }}</option>
              <option value="commendation">{{ $t('bid.disc_commendation') }}</option>
            </select>
          </div>
          <div class="form-group"><label>{{ $t('bid.disciplineTitle') }} *</label><input class="form-input" v-model="discForm.title" /></div>
          <div class="form-group"><label>{{ $t('bid.description') }}</label><textarea class="form-input" rows="3" v-model="discForm.description"></textarea></div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-ghost" @click="showDiscModal = false">{{ $t('common.cancel') }}</button>
          <button class="btn btn-primary" @click="handleSaveDiscipline">{{ $t('common.save') }}</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted, computed } from 'vue'
import { useRoute } from 'vue-router'
import { useDataStore } from '@/stores/data'
import { useToast } from '@/composables/useToast'
import { api } from '@/stores/app'
import AIResultPanel from '@/components/common/AIResultPanel.vue'
import { useI18n } from 'vue-i18n'

const { t } = useI18n()
const route = useRoute()
const store = useDataStore()
const toast = useToast()
const bidId = route.params.id

const loading = ref(false)
const bid = ref(null)
const activeTab = ref('info')
const documents = ref([])
const competitors = ref([])
const reviews = ref([])
const guarantees = ref([])
const openings = ref([])
const tasks = ref([])
const questions = ref([])
const responseItems = ref([])

const tabs = [
  { key: 'info', label: 'bid.basicInfo' },
  { key: 'tasks', label: 'bid.tasks' },
  { key: 'response', label: 'bid.responseItems' },
  { key: 'questions', label: 'bid.questions' },
  { key: 'documents', label: 'bid.documents' },
  { key: 'reviews', label: 'bid.reviews' },
  { key: 'guarantees', label: 'bid.guarantees' },
  { key: 'opening', label: 'bid.opening' },
  { key: 'competitors', label: 'bid.competitors' },
  { key: 'personnel', label: 'bid.personnelTab' },
  { key: 'consortium', label: 'bid.consortiumTab' },
  { key: 'compliance', label: 'bid.complianceTab' },
  { key: 'scoring', label: 'bid.scoring' },
]

const showSubmitModal = ref(false); const submitForm = ref({})
const showWinModal = ref(false); const winForm = ref({})
const showLostModal = ref(false); const lostForm = ref({})
const showTaskModal = ref(false); const taskForm = ref({})
const showRespModal = ref(false); const respForm = ref({})
const showQuestionModal = ref(false); const questionForm = ref({})
const showAnswerModal = ref(false); const answerForm = ref({})
const showDocModal = ref(false); const docForm = ref({})
const showReviewModal = ref(false); const reviewForm = ref({})
const showGuaranteeModal = ref(false); const guaranteeForm = ref({})
const showOpeningModal = ref(false); const openingForm = ref({})
const showCompModal = ref(false); const compForm = ref({})
const showPersonnelModal = ref(false); const personnelForm = ref({})
const showConsortiumModal = ref(false); const consForm = ref({})
const showDiscModal = ref(false); const discForm = ref({})
const personnelList = ref([])
const allPersonnel = ref([])
const consortia = ref([])
const complianceList = ref([])
const disciplineList = ref([])
const interpForm = ref({ keyPoints: '', qualification: '', risks: '' })
const retroText = ref('')
const scoringCriteria = ref([])
const scoreSummary = ref({ criteria: [], scores: [], evaluatorSummaries: [] })
const criteriaForm = ref({ name: '', weight: 10, maxScore: 100 })
const myScores = ref({}) // { criteriaId: { score, comment } }

const sortedSummaries = computed(() => {
  return [...(scoreSummary.value.evaluatorSummaries || [])].sort((a, b) => b.weightedScore - a.weightedScore)
})
function getMyScore(criteriaId) { return myScores.value[criteriaId]?.score ?? '' }
function setMyScore(criteriaId, val) {
  if (!myScores.value[criteriaId]) myScores.value[criteriaId] = { score: '', comment: '' }
  myScores.value[criteriaId].score = val
}
function getMyComment(criteriaId) { return myScores.value[criteriaId]?.comment ?? '' }
function setMyComment(criteriaId, val) {
  if (!myScores.value[criteriaId]) myScores.value[criteriaId] = { score: '', comment: '' }
  myScores.value[criteriaId].comment = val
}

function bidStatusBadge(s) {
  return { draft: 'badge-default', decision: 'badge-warning', preparing: 'badge-info', reviewing: 'badge-info', submitted: 'badge-warning', opened: 'badge-info', won: 'badge-success', lost: 'badge-danger', canceled: 'badge-default', archived: 'badge-default' }[s] || 'badge-default'
}
function taskBadge(s) { return { pending: 'badge-default', in_progress: 'badge-info', completed: 'badge-success', overdue: 'badge-danger' }[s] || 'badge-default' }
function respBadge(s) { return { pending: 'badge-default', responded: 'badge-info', confirmed: 'badge-success' }[s] || 'badge-default' }

async function loadBid() {
  const res = await api.get(`/bid-projects/${bidId}`)
  bid.value = res.data?.data || res.data
  const it = bid.value.interpretation || {}
  interpForm.value = { keyPoints: it.keyPoints || '', qualification: it.qualification || '', risks: it.risks || '' }
  retroText.value = bid.value.retrospective || ''
}
async function loadDocuments() { documents.value = await store.fetchBidDocuments(bidId) }
async function loadCompetitors() { competitors.value = await store.fetchBidCompetitors(bidId) }
async function loadReviews() { reviews.value = await store.fetchBidReviews(bidId) }
async function loadGuarantees() { guarantees.value = await store.fetchBidGuarantees(bidId) }
async function loadOpenings() { openings.value = await store.fetchBidOpeningRecords(bidId) }
async function loadTasks() { tasks.value = await store.fetchBidTasks(bidId) }
async function loadQuestions() { questions.value = await store.fetchBidQuestions(bidId) }
async function loadResponseItems() { responseItems.value = await store.fetchBidResponseItems(bidId) }

async function loadPersonnel() {
  const res = await api.get(`/bid-projects/${bidId}/personnel`)
  personnelList.value = res.data?.data || res.data || []
}
async function loadAllPersonnel() {
  const res = await api.get('/personnel-profiles')
  allPersonnel.value = res.data?.data || res.data || []
}
async function loadConsortia() {
  const res = await api.get(`/bid-projects/${bidId}/consortium`)
  consortia.value = res.data?.data || res.data || []
}
async function loadCompliance() {
  const res = await api.get(`/bid-projects/${bidId}/compliance-checklist`)
  complianceList.value = res.data?.data || res.data || []
}
async function loadDiscipline() {
  const res = await api.get(`/bid-discipline?bidProjectId=${bidId}`)
  disciplineList.value = res.data?.data || res.data || []
}

// ── 状态流转 ──
async function advance(status) {
  try {
    await store.advanceBid(bidId, { status })
    toast.success(t('bid.statusUpdated'))
    await loadBid()
  } catch (e) { toast.error(e.response?.data?.message || t('bid.invalidTransition')) }
}
function openSubmitModal() {
  submitForm.value = { submit_method: 'onsite', submitted_at: new Date().toISOString().slice(0, 10) }
  showSubmitModal.value = true
}
async function handleSubmit() {
  try {
    await store.updateBidProject(bidId, { ...submitForm.value })
    await store.advanceBid(bidId, { status: 'submitted' })
    showSubmitModal.value = false
    toast.success(t('bid.submissionConfirmed'))
    await loadBid()
  } catch (e) { toast.error(e.response?.data?.message || t('bid.operationFailed')) }
}
async function handleWin() {
  try {
    await store.advanceBid(bidId, { status: 'won', ...winForm.value })
    showWinModal.value = false
    toast.success(t('bid.markedWon'))
    await loadBid()
  } catch (e) { toast.error(e.response?.data?.message || t('bid.operationFailed')) }
}
async function handleLost() {
  try {
    await store.advanceBid(bidId, { status: 'lost', ...lostForm.value })
    showLostModal.value = false
    toast.success(t('bid.markedLost'))
    await loadBid()
  } catch (e) { toast.error(e.response?.data?.message || t('bid.operationFailed')) }
}
function handleCancel() {
  if (!confirm(t('bid.cancelBidConfirm'))) return
  advance('canceled')
}
async function handleSubmitDecision() {
  try {
    await store.submitBidDecision(bidId)
    toast.success(t('bid.decisionSubmitted'))
    await loadBid()
  } catch (e) { toast.error(e.response?.data?.message || t('bid.submitFailed')) }
}

// ── 解读与复盘 ──
async function saveInterpretation() {
  await store.updateBidProject(bidId, { interpretation: { ...interpForm.value } })
  toast.success(t('bid.interpretationSaved'))
  await loadBid()
}
async function saveRetrospective() {
  await store.updateBidProject(bidId, { retrospective: retroText.value })
  toast.success(t('bid.retrospectiveSaved'))
}

// ── 分工 ──
function openTaskModal() { taskForm.value = {}; showTaskModal.value = true }
async function handleSaveTask() {
  if (!taskForm.value.title) return
  await store.createBidTask(bidId, taskForm.value)
  showTaskModal.value = false
  await loadTasks()
}
async function cycleTaskStatus(t) {
  const next = { pending: 'in_progress', in_progress: 'completed', completed: 'pending', overdue: 'in_progress' }[t.status] || 'pending'
  await store.updateBidTask(t.id, { status: next })
  await loadTasks()
}
async function handleDeleteTask(task) {
  if (!confirm(t('bid.deleteTaskConfirm', { name: task.title }))) return
  await store.deleteBidTask(task.id)
  await loadTasks()
}

// ── 应标矩阵 ──
function openRespModal(it) {
  respForm.value = it ? { ...it } : { reqType: 'normal', responseType: 'full', status: 'pending', seqNo: responseItems.value.length + 1 }
  showRespModal.value = true
}
async function handleSaveResp() {
  if (!respForm.value.requirement) return
  if (respForm.value.id) {
    const { id, createdAt, updatedAt, bidProjectId, ...updates } = respForm.value
    await store.updateBidResponseItem(id, updates)
  } else {
    await store.createBidResponseItem(bidId, respForm.value)
  }
  showRespModal.value = false
  await loadResponseItems()
}
async function handleDeleteResp(it) {
  if (!confirm(t('bid.deleteResponseConfirm'))) return
  await store.deleteBidResponseItem(it.id)
  await loadResponseItems()
}

// ── 答疑 ──
async function handleSaveQuestion() {
  if (!questionForm.value.question) return
  await store.createBidQuestion(bidId, questionForm.value)
  showQuestionModal.value = false
  await loadQuestions()
}
function openAnswerModal(q) {
  answerForm.value = { id: q.id, answer: q.answer || '', answerSource: q.answerSource || '' }
  showAnswerModal.value = true
}
async function handleSaveAnswer() {
  await store.updateBidQuestion(answerForm.value.id, { answer: answerForm.value.answer, answerSource: answerForm.value.answerSource })
  showAnswerModal.value = false
  await loadQuestions()
}
async function handleDeleteQuestion(q) {
  if (!confirm(t('bid.deleteQuestionConfirm'))) return
  await store.deleteBidQuestion(q.id)
  await loadQuestions()
}

// ── 文档/评审/保证金/开标/对手 ──
async function handleSaveDoc() {
  if (!docForm.value.title) return
  await store.createBidDocument(bidId, docForm.value)
  showDocModal.value = false
  await loadDocuments()
}
async function handleDeleteDoc(d) {
  if (!confirm(t('bid.deleteDocumentConfirm', { name: d.title }))) return
  await store.deleteBidDocument(bidId, d.id)
  await loadDocuments()
}
async function handleSaveReview() {
  await store.createBidReview(bidId, reviewForm.value)
  showReviewModal.value = false
  await loadReviews()
}
async function handleSaveGuarantee() {
  if (!guaranteeForm.value.amount) return
  await store.createBidGuarantee(bidId, guaranteeForm.value)
  showGuaranteeModal.value = false
  await loadGuarantees()
}
async function markRefunded(g) {
  await store.updateBidGuarantee(bidId, g.id, { refund_status: 'refunded', refund_date: new Date().toISOString().slice(0, 10) })
  await loadGuarantees()
}
async function handleSaveOpening() {
  await store.createBidOpeningRecord(bidId, openingForm.value)
  showOpeningModal.value = false
  await loadOpenings()
}
async function handleSaveComp() {
  if (!compForm.value.competitorName) return
  await store.createBidCompetitor(bidId, compForm.value)
  showCompModal.value = false
  await loadCompetitors()
}

// ── 选配人员 ──
function openPersonnelModal() { personnelForm.value = { role: 'developer' }; showPersonnelModal.value = true }
async function handleSavePersonnel() {
  if (!personnelForm.value.personnelId) return
  await api.post(`/bid-projects/${bidId}/personnel`, {
    bidProjectId: bidId,
    personnelId: personnelForm.value.personnelId,
    role: personnelForm.value.role,
    responsibility: personnelForm.value.responsibility || '',
  })
  showPersonnelModal.value = false
  await loadPersonnel()
}
async function removePersonnel(p) {
  if (!confirm(t('bid.removePersonnelConfirm'))) return
  const current = personnelList.value.filter(x => x.id !== p.id)
  await api.post(`/bid-projects/${bidId}/personnel`, {
    bidProjectId: bidId,
    assignments: current.map(x => ({ personnelId: x.personnelId, role: x.role, responsibility: x.responsibility || '', sortOrder: 0 })),
  })
  await loadPersonnel()
}

// ── 联合体 ──
async function saveConsortiumFlag() {
  await store.updateBidProject(bidId, { isConsortium: bid.value.isConsortium, consortiumRole: bid.value.consortiumRole })
  toast.success(t('bid.consortiumSaved'))
}
function openConsortiumModal() { consForm.value = { role: 'participant' }; showConsortiumModal.value = true }
async function handleSaveConsortium() {
  if (!consForm.value.partnerName) return
  await api.post(`/bid-projects/${bidId}/consortium`, {
    bidProjectId: bidId,
    partnerName: consForm.value.partnerName,
    role: consForm.value.role,
    scope: consForm.value.scope || '',
    contactName: consForm.value.contactName || '',
    contactPhone: consForm.value.contactPhone || '',
    agreementDate: consForm.value.agreementDate || '',
    remark: consForm.value.remark || '',
  })
  showConsortiumModal.value = false
  await loadConsortia()
}
async function handleDeleteConsortium(c) {
  if (!confirm(t('bid.removeConsortiumConfirm'))) return
  await api.delete(`/bid-consortium/${c.id}`)
  await loadConsortia()
}

// ── 合规清单 ──
async function initChecklist() {
  await api.post(`/bid-projects/${bidId}/compliance-checklist`)
  toast.success(t('bid.checklistInitialized'))
  await loadCompliance()
}
async function toggleCheck(item) {
  await api.put(`/bid-projects/${bidId}/compliance-checklist/${item.id}`, { passed: !item.passed })
  await loadCompliance()
}

// ── 纪律记录 ──
function openDiscModal() { discForm.value = { type: 'violation', severity: 'medium' }; showDiscModal.value = true }
async function handleSaveDiscipline() {
  if (!discForm.value.title) return
  await api.post('/bid-discipline', {
    bidProjectId: bidId,
    type: discForm.value.type,
    severity: discForm.value.severity || 'medium',
    title: discForm.value.title,
    description: discForm.value.description || '',
    status: discForm.value.status || 'reported',
  })
  showDiscModal.value = false
  await loadDiscipline()
}
async function handleDeleteDiscipline(d) {
  if (!confirm(t('bid.deleteDisciplineConfirm'))) return
  await api.delete(`/bid-discipline/${d.id}`)
  await loadDiscipline()
}

// ── 评分 ──
async function loadScoringCriteria() {
  const res = await api.get(`/bid-projects/${bidId}/scoring-criteria`)
  scoringCriteria.value = res.data?.data || res.data || []
}
async function loadScoreSummary() {
  const res = await api.get(`/bid-projects/${bidId}/score-summary`)
  const data = res.data?.data || res.data || {}
  scoreSummary.value = data
  // 初始化当前用户评分
  const uid = String(res.data?.evaluatorId || '')
  for (const s of (data.scores || [])) {
    myScores.value[s.criteriaId] = { score: s.score, comment: s.comment }
  }
}
async function handleAddCriteria() {
  if (!criteriaForm.value.name) return
  await api.post(`/bid-projects/${bidId}/scoring-criteria`, criteriaForm.value)
  criteriaForm.value = { name: '', weight: 10, maxScore: 100 }
  await loadScoringCriteria()
}
async function handleSubmitScore(criteriaId) {
  const ms = myScores.value[criteriaId] || { score: 0, comment: '' }
  await api.post(`/bid-projects/${bidId}/scores`, {
    criteriaId,
    score: Number(ms.score) || 0,
    comment: ms.comment || '',
  })
  toast.success(t('bid.scoreSaved'))
  await loadScoreSummary()
}

onMounted(async () => {
  loading.value = true
  await Promise.all([
    loadBid(), loadDocuments(), loadCompetitors(), loadReviews(), loadGuarantees(),
    loadOpenings(), loadTasks(), loadQuestions(), loadResponseItems(),
    loadPersonnel(), loadAllPersonnel(), loadConsortia(), loadCompliance(), loadDiscipline(),
    loadScoringCriteria(), loadScoreSummary(),
  ])
  loading.value = false
})

// ── Sprint12 AI 标书解读 ──
const aiInterpretResult = ref(null)
const aiLoading = ref(false)
async function handleAIInterpret() {
  aiLoading.value = true
  try {
    aiInterpretResult.value = await store.aiKnowledgeQA(`解读标书：${bid.value?.title}`)
    toast.success(t('bid.aiInterpretDone'))
  } catch (e) { toast.error(t('bid.aiInterpretFailed')) }
  finally { aiLoading.value = false }
}
</script>

<style scoped>
.tab-bar { display: flex; gap: 4px; margin-bottom: 16px; border-bottom: 1px solid var(--border-color); overflow-x: auto; }
.tab-item { padding: 8px 14px; cursor: pointer; font-size: 14px; color: var(--text-secondary); border-bottom: 2px solid transparent; white-space: nowrap; transition: all .2s; }
.tab-item.active { color: var(--primary-color); border-bottom-color: var(--primary-color); font-weight: 600; }
.tab-item:hover { color: var(--primary-color); }
.detail-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(220px, 1fr)); gap: 16px; }
.detail-item { display: flex; flex-direction: column; gap: 4px; }
.detail-item .label { font-size: 12px; color: var(--text-tertiary); }
.detail-item .value { font-size: 14px; font-weight: 500; }
.detail-remark { margin-top: 16px; padding: 12px; background: var(--bg-secondary); border-radius: 8px; font-size: 13px; }
.sub-title { margin: 24px 0 12px; font-size: 15px; font-weight: 600; }
.form-grid { display: grid; grid-template-columns: 1fr; gap: 12px; margin-bottom: 8px; }
.form-group.full { grid-column: 1 / -1; }
.form-row { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; }
.timeline-item { padding: 12px 0; border-bottom: 1px solid var(--border-color); }
.timeline-header { display: flex; align-items: center; gap: 8px; }
.btn-danger { background: var(--danger, #e5484d); color: #fff; border: none; }
</style>
