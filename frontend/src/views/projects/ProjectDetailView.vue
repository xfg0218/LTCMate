<template>
  <div class="page-view">
    <!-- Header -->
    <div class="page-header">
      <div>
        <button class="btn-ghost btn-sm" @click="$router.push('/projects')" style="margin-bottom:8px">← {{ $t('project.header.backToList') }}</button>
        <h1 class="page-title">{{ project?.name || $t('common.loading') }}</h1>
        <p class="page-subtitle">{{ project?.projectNumber }}</p>
      </div>
      <div class="page-actions">
        <span class="badge" :class="statusBadge(project?.status)">{{ statusLabel(project?.status) }}</span>
        <span class="health-dot" :class="'health-' + (project?.healthStatus || 'green')" style="margin-left:8px"></span>
        <button class="btn btn-ai btn-sm" style="margin-left:8px" :disabled="aiScheduleLoading" @click="handleAISchedule">{{ aiScheduleLoading ? '...' : '🤖' }} {{ aiScheduleLoading ? $t('common.loading') : $t('ai.aiSchedule') }}</button>
        <AIResultPanel v-if="aiScheduleResult" :generated-by="aiScheduleResult.generatedBy || 'ai'" @regenerate="handleAISchedule">{{ typeof aiScheduleResult === 'string' ? aiScheduleResult : JSON.stringify(aiScheduleResult, null, 2) }}</AIResultPanel>
      </div>
    </div>

    <div v-if="loading" class="loading">{{ $t('common.loading') }}</div>

    <template v-else-if="project">
      <!-- Category Tabs -->
      <div class="cat-tabs">
        <div v-for="cat in categories" :key="cat.key" class="cat-tab" :class="{ active: activeCat === cat.key }" @click="switchCat(cat.key)">
          {{ cat.label }}
        </div>
      </div>

      <!-- Tab Bar -->
      <div class="tab-bar">
        <div v-for="tab in currentTabs" :key="tab.key" class="tab-item" :class="{ active: activeTab === tab.key }" @click="switchTab(tab.key)">
          {{ tab.label }}
        </div>
      </div>

      <!-- ============================================================ -->
      <!-- CATEGORY: Overview -->
      <!-- ============================================================ -->
      <div v-if="activeCat === 'overview'" class="detail-section">
        <div class="detail-grid">
          <div class="detail-item"><span class="label">{{ $t('project.projectType') }}</span><span class="value">{{ typeLabel(project.projectType) }}</span></div>
          <div class="detail-item"><span class="label">{{ $t('project.projectManager') }}</span><span class="value">{{ project.projectManager || '-' }}</span></div>
          <div class="detail-item"><span class="label">{{ $t('project.startDate') }}</span><span class="value">{{ project.startDate || '-' }}</span></div>
          <div class="detail-item"><span class="label">{{ $t('project.plannedEndDate') }}</span><span class="value">{{ project.plannedEndDate || '-' }}</span></div>
          <div class="detail-item"><span class="label">{{ $t('project.overview.actualEndDate') }}</span><span class="value">{{ project.actualEndDate || '-' }}</span></div>
          <div class="detail-item"><span class="label">{{ $t('project.budget') }}</span><span class="value">¥{{ (project.budgetAmount || 0).toLocaleString() }}</span></div>
          <div class="detail-item"><span class="label">{{ $t('project.overview.actualCost') }}</span><span class="value">¥{{ (project.actualCost || 0).toLocaleString() }} <button class="btn-ghost btn-xs" v-perm="'project:edit'" @click="openCostEdit" :title="$t('project.overview.updateCost')">✎</button></span></div>
          <div class="detail-item"><span class="label">{{ $t('project.progress') }}</span><span class="value">{{ project.progressPct || 0 }}%</span></div>
          <div class="detail-item"><span class="label">{{ $t('project.priority') }}</span><span class="value">{{ { high: $t('project.priority_high'), medium: $t('project.priority_medium'), low: $t('project.priority_low') }[project.priority] || '-' }}</span></div>
          <div v-if="project.orderId" class="detail-item"><span class="label">{{ $t('project.overview.relatedOrder') }}</span><span class="value">{{ project.orderId }}</span></div>
        </div>
        <div v-if="project.deliveryScope" class="detail-remark"><strong>{{ $t('project.overview.deliveryScope') }}</strong>{{ project.deliveryScope }}</div>
        <div v-if="project.description" class="detail-remark"><strong>{{ $t('project.overview.descriptionLabel') }}</strong>{{ project.description }}</div>

        <!-- 项目空间状态 -->
        <div v-if="projectSpace" style="margin-top:12px;display:flex;align-items:center;gap:8px;">
          <span class="badge badge-success">{{ $t('project.overview.spaceProvisioned') }}</span>
          <span class="text-dim" style="font-size:12px;">{{ $t('project.overview.provisionedAt') }}{{ projectSpace.provisionedAt ? projectSpace.provisionedAt.slice(0, 10) : '-' }}</span>
        </div>

        <!-- Quick Stats -->
        <div class="quick-stats" style="margin-top:20px">
          <div class="stat-card" v-for="s in quickStats" :key="s.label">
            <div class="stat-value">{{ s.value }}</div>
            <div class="stat-label">{{ s.label }}</div>
          </div>
        </div>
      </div>

      <!-- ============================================================ -->
      <!-- CATEGORY: Planning (Milestones / Tasks / Deliverables / Documents) -->
      <!-- ============================================================ -->
      <div v-if="activeCat === 'planning'">
        <!-- Milestones -->
        <div v-if="activeTab === 'milestones'" class="detail-section">
          <div class="section-header">
            <button v-perm="'project:edit'" class="btn btn-primary btn-sm" @click="openModal('milestone')">+ {{ $t('project.milestone.add') }}</button>
            <button v-perm="'project:edit'" class="btn btn-sm" style="margin-left:8px" @click="openInstantiateTemplate" :title="$t('project.template.instantiateHint')">{{ $t('project.template.instantiate') }}</button>
          </div>
          <div v-for="m in milestones" :key="m.id" class="milestone-item">
            <div class="milestone-marker" :class="{ done: m.status === 'completed', active: m.status === 'in_progress' }"></div>
            <div class="milestone-content">
              <div class="milestone-title">{{ m.name }} <span class="badge" :class="m.status === 'completed' ? 'badge-success' : m.status === 'in_progress' ? 'badge-info' : 'badge-default'">{{ milestoneStatusLabel(m.status) }}</span></div>
              <div class="milestone-meta">{{ $t('project.milestone.planned') }}{{ m.plannedDate || '-' }} | {{ $t('project.milestone.actual') }}{{ m.actualDate || '-' }}</div>
              <div v-if="m.deliverable" class="milestone-deliverable">{{ $t('project.milestone.deliverable') }}{{ m.deliverable }}</div>
            </div>
          </div>
          <div v-if="!milestones.length" class="empty-state">{{ $t('project.milestone.empty') }}</div>
        </div>

        <!-- Tasks Kanban -->
        <div v-if="activeTab === 'tasks'" class="detail-section">
          <div class="section-header"><button class="btn btn-primary btn-sm" @click="openModal('task')">+ {{ $t('project.task.add') }}</button></div>
          <div class="kanban-board">
            <div v-for="col in taskColumns" :key="col.status" class="kanban-column">
              <div class="kanban-column-header">{{ col.label }} ({{ tasks.filter(t => t.status === col.status).length }})</div>
              <div class="kanban-cards">
                <div v-for="t in tasks.filter(t => t.status === col.status)" :key="t.id" class="kanban-card" @click="openEditTask(t)">
                  <div class="kanban-card-title">{{ t.title }}</div>
                  <div class="kanban-card-meta">
                    <span v-if="t.assigneeId">{{ t.assigneeId }}</span>
                    <span v-if="t.priority" class="badge" :class="priorityBadge(t.priority)">{{ priorityLabel(t.priority) }}</span>
                    <span v-if="t.dueDate" style="font-size:11px">{{ t.dueDate }}</span>
                  </div>
                </div>
                <div v-if="!tasks.filter(t => t.status === col.status).length" class="kanban-empty">{{ $t('project.task.empty') }}</div>
              </div>
            </div>
          </div>
        </div>

        <!-- WBS Tree -->
        <div v-if="activeTab === 'wbs'" class="detail-section">
          <div class="section-header"><button class="btn btn-primary btn-sm" @click="openWBSModal(null)">+ {{ $t('project.wbs.addRoot') }}</button></div>
          <div v-if="!wbsNodes.length" class="empty-state">{{ $t('project.wbs.empty') }}</div>
          <template v-else>
            <div v-for="node in wbsTree" :key="node.id" class="wbs-node" :style="{ marginLeft: (node.level * 24) + 'px' }">
              <div class="wbs-row" @click="toggleWBS(node.id)">
                <span v-if="node.children?.length" class="wbs-toggle">{{ wbsExpanded[node.id] ? '▼' : '▶' }}</span>
                <span v-else class="wbs-toggle" style="visibility:hidden">▶</span>
                <span class="wbs-code">{{ node.code }}</span>
                <span class="wbs-name">{{ node.name }}</span>
                <span class="badge" :class="wbsStatusBadge(node.status)">{{ wbsStatusLabel(node.status) }}</span>
                <span v-if="node.progressPct" class="wbs-progress">{{ node.progressPct }}%</span>
                <span v-if="node.owner" class="wbs-owner">{{ node.owner }}</span>
                <div class="wbs-actions" @click.stop>
                  <button class="btn-ghost btn-xs" @click="openWBSModal(node.id)" :title="$t('project.wbs.addChild')">+</button>
                  <button class="btn-ghost btn-xs" @click="editWBSNode(node)" :title="$t('common.edit')">✎</button>
                  <button class="btn-ghost btn-xs" @click="deleteWBS(node.id)" :title="$t('common.delete')">×</button>
                </div>
              </div>
            </div>
          </template>
        </div>

        <!-- Task Dependencies -->
        <div v-if="activeTab === 'taskdeps'" class="detail-section">
          <div class="section-header"><button class="btn btn-primary btn-sm" @click="openDepModal()">+ {{ $t('project.dep.add') }}</button></div>
          <div v-if="!taskDeps.length" class="empty-state">{{ $t('project.dep.empty') }}</div>
          <table v-else class="table">
            <thead><tr><th>{{ $t('project.dep.predecessor') }}</th><th>{{ $t('project.dep.successor') }}</th><th>{{ $t('project.common.type') }}</th><th>{{ $t('project.dep.lagDays') }}</th><th>{{ $t('project.dep.criticalPath') }}</th><th>{{ $t('common.actions') }}</th></tr></thead>
            <tbody>
              <tr v-for="d in taskDeps" :key="d.id">
                <td>{{ taskName(d.predecessorId) }}</td>
                <td>{{ taskName(d.successorId) }}</td>
                <td><span class="badge badge-info">{{ depTypeLabel(d.depType) }}</span></td>
                <td>{{ d.lagDays || 0 }}</td>
                <td><span v-if="d.isCritical" class="badge badge-danger">{{ $t('project.dep.critical') }}</span><span v-else>-</span></td>
                <td><button class="btn-ghost btn-xs" @click="deleteDep(d.id)">{{ $t('common.delete') }}</button></td>
              </tr>
            </tbody>
          </table>
        </div>

        <!-- 甘特图与关键路径 -->
        <div v-if="activeTab === 'gantt'" class="detail-section">
          <ProjectGanttPanel :projectId="projectId" />
        </div>

        <!-- Project Charter / Initiation -->
        <div v-if="activeTab === 'charter'" class="detail-section">
          <div v-if="charterLoading" class="loading">{{ $t('common.loading') }}</div>
          <template v-else>
            <div v-if="!charterData" class="empty-state">
              <p>{{ $t('project.charter.empty') }}</p>
              <button class="btn btn-primary" @click="openCharterForm()">{{ $t('project.charter.create') }}</button>
            </div>
            <template v-else>
              <div class="section-header" style="display:flex;gap:8px;align-items:center">
                <span class="badge" :class="charterStatusBadge(charterData.status)">{{ charterStatusLabel(charterData.status) }}</span>
                <div style="flex:1"></div>
                <button v-if="charterData.status === 'draft'" class="btn btn-primary btn-sm" @click="submitCharter">{{ $t('project.charter.submitApproval') }}</button>
                <button v-if="charterData.status === 'submitted'" class="btn btn-primary btn-sm" @click="approveCharter">{{ $t('project.charter.approve') }}</button>
                <button v-if="charterData.status === 'draft'" class="btn btn-ghost btn-sm" @click="openCharterForm(charterData)">{{ $t('common.edit') }}</button>
              </div>
              <div class="detail-grid" style="margin-top:12px">
                <div class="detail-item"><span class="label">{{ $t('project.charter.businessCase') }}</span><span class="value">{{ charterData.businessCase || '-' }}</span></div>
                <div class="detail-item"><span class="label">{{ $t('project.charter.scope') }}</span><span class="value">{{ charterData.scope || '-' }}</span></div>
                <div class="detail-item"><span class="label">{{ $t('project.charter.exclusions') }}</span><span class="value">{{ charterData.exclusions || '-' }}</span></div>
                <div class="detail-item"><span class="label">{{ $t('project.charter.constraints') }}</span><span class="value">{{ charterData.constraints || '-' }}</span></div>
                <div class="detail-item"><span class="label">{{ $t('project.charter.assumptions') }}</span><span class="value">{{ charterData.assumptions || '-' }}</span></div>
                <div class="detail-item"><span class="label">{{ $t('project.charter.budget') }}</span><span class="value">¥{{ (charterData.budget || 0).toLocaleString() }}</span></div>
                <div class="detail-item"><span class="label">{{ $t('project.charter.roi') }}</span><span class="value">{{ charterData.roi || '-' }}</span></div>
                <div class="detail-item"><span class="label">{{ $t('project.charter.submittedBy') }}</span><span class="value">{{ charterData.submittedBy || '-' }}</span></div>
                <div class="detail-item"><span class="label">{{ $t('project.charter.submittedAt') }}</span><span class="value">{{ charterData.submittedAt || '-' }}</span></div>
                <div class="detail-item"><span class="label">{{ $t('project.charter.approvedBy') }}</span><span class="value">{{ charterData.approvedBy || '-' }}</span></div>
                <div class="detail-item"><span class="label">{{ $t('project.charter.approvedAt') }}</span><span class="value">{{ charterData.approvedAt || '-' }}</span></div>
                <div class="detail-item"><span class="label">{{ $t('project.charter.approvalComment') }}</span><span class="value">{{ charterData.approvalComment || '-' }}</span></div>
              </div>
              <div v-if="charterData.objectives?.length" style="margin-top:16px">
                <h4 style="margin-bottom:8px">{{ $t('project.charter.objectives') }}</h4>
                <ul style="padding-left:20px"><li v-for="(o,i) in charterData.objectives" :key="i">{{ o }}</li></ul>
              </div>
              <div v-if="charterData.risks?.length" style="margin-top:16px">
                <h4 style="margin-bottom:8px">{{ $t('project.charter.knownRisks') }}</h4>
                <ul style="padding-left:20px"><li v-for="(r,i) in charterData.risks" :key="i">{{ r }}</li></ul>
              </div>
              <div v-if="charterData.stakeholders?.length" style="margin-top:16px">
                <h4 style="margin-bottom:8px">{{ $t('project.charter.stakeholders') }}</h4>
                <table class="table"><thead><tr><th>{{ $t('project.charter.name') }}</th><th>{{ $t('project.charter.role') }}</th><th>{{ $t('project.charter.influence') }}</th><th>{{ $t('project.charter.attitude') }}</th></tr></thead>
                  <tbody><tr v-for="(s,i) in charterData.stakeholders" :key="i"><td>{{ s.name }}</td><td>{{ s.role }}</td><td>{{ s.influence }}</td><td>{{ s.attitude }}</td></tr></tbody>
                </table>
              </div>
            </template>
          </template>
        </div>

        <!-- Deliverables -->
        <div v-if="activeTab === 'deliverables'" class="detail-section">
          <div class="section-header"><button class="btn btn-primary btn-sm" @click="openModal('deliverable')">+ {{ $t('project.deliverable.add') }}</button></div>
          <table class="table"><thead><tr><th>{{ $t('common.name') }}</th><th>{{ $t('project.common.type') }}</th><th>{{ $t('project.deliverable.plannedDate') }}</th><th>{{ $t('project.deliverable.actualDate') }}</th><th>{{ $t('common.status') }}</th><th>{{ $t('project.deliverable.acceptance') }}</th></tr></thead>
            <tbody><tr v-for="d in deliverables" :key="d.id">
              <td>{{ d.name }}</td><td>{{ d.deliverableType || '-' }}</td>
              <td>{{ d.plannedDate || '-' }}</td><td>{{ d.actualDate || '-' }}</td>
              <td><span class="badge" :class="delivStatusBadge(d.status)">{{ delivStatusLabel(d.status) }}</span></td>
              <td><span class="badge" :class="d.acceptanceStatus === 'accepted' ? 'badge-success' : 'badge-warning'">{{ d.acceptanceStatus === 'accepted' ? $t('project.deliverable.accepted') : $t('project.deliverable.pending') }}</span></td>
            </tr><tr v-if="!deliverables.length"><td colspan="6" class="empty-cell">{{ $t('project.deliverable.empty') }}</td></tr></tbody>
          </table>
        </div>

        <!-- Documents -->
        <div v-if="activeTab === 'documents'" class="detail-section">
          <div class="section-header"><button class="btn btn-primary btn-sm" @click="openModal('document')">+ {{ $t('project.doc.upload') }}</button></div>
          <table class="table"><thead><tr><th>{{ $t('project.doc.name') }}</th><th>{{ $t('project.common.type') }}</th><th>{{ $t('common.version') }}</th><th>{{ $t('project.doc.uploadDate') }}</th><th>{{ $t('common.actions') }}</th></tr></thead>
            <tbody><tr v-for="d in documents" :key="d.id">
              <td>{{ d.name }}</td><td>{{ d.docType || '-' }}</td><td>v{{ d.version || 1 }}</td>
              <td>{{ d.createdAt?.slice(0,10) || '-' }}</td>
              <td><button class="btn-ghost btn-xs" @click="handleDelete('document', d.id)">{{ $t('common.delete') }}</button></td>
            </tr><tr v-if="!documents.length"><td colspan="5" class="empty-cell">{{ $t('project.doc.empty') }}</td></tr></tbody>
          </table>
        </div>
      </div>

      <!-- ============================================================ -->
      <!-- CATEGORY: Risk & Change (Risks / Issues / Change-CCB) -->
      <!-- ============================================================ -->
      <div v-if="activeCat === 'riskchange'">
        <div v-if="activeTab === 'risks'" class="detail-section">
          <div class="section-header"><button class="btn btn-primary btn-sm" @click="openModal('risk')">+ {{ $t('project.risk.add') }}</button></div>
          <table class="table"><thead><tr><th>{{ $t('project.common.description') }}</th><th>{{ $t('project.risk.probability') }}</th><th>{{ $t('project.risk.impact') }}</th><th>{{ $t('project.risk.level') }}</th><th>{{ $t('project.risk.mitigation') }}</th><th>{{ $t('common.status') }}</th><th>{{ $t('common.actions') }}</th></tr></thead>
            <tbody><tr v-for="r in risks" :key="r.id">
              <td style="max-width:200px">{{ r.description }}</td>
              <td>{{ r.probability }}</td><td>{{ r.impact }}</td>
              <td><span class="badge" :class="riskBadge(r.riskLevel)">{{ riskLabel(r.riskLevel) }}</span></td>
              <td style="max-width:200px">{{ r.mitigation || '-' }}</td>
              <td><span class="badge" :class="r.status==='closed'?'badge-success':'badge-warning'">{{ r.status==='closed'?$t('project.risk.closed'):$t('project.risk.open') }}</span></td>
              <td>
                <button v-if="!r.escalatedIssueId" class="btn-ghost btn-xs" @click="handleEscalateRisk(r)">{{ $t('project.risk.escalate') }}</button>
                <span v-else class="text-muted" style="font-size:12px">{{ $t('project.risk.escalated') }}</span>
              </td>
            </tr><tr v-if="!risks.length"><td colspan="7" class="empty-cell">{{ $t('project.risk.empty') }}</td></tr></tbody>
          </table>
        </div>

        <div v-if="activeTab === 'issues'" class="detail-section">
          <div class="section-header"><button class="btn btn-primary btn-sm" @click="openModal('issue')">+ {{ $t('project.issue.add') }}</button></div>
          <table class="table"><thead><tr><th>{{ $t('project.common.title') }}</th><th>{{ $t('project.issue.severity') }}</th><th>{{ $t('project.common.assignee') }}</th><th>{{ $t('project.common.dueDate') }}</th><th>{{ $t('common.status') }}</th><th>{{ $t('common.actions') }}</th></tr></thead>
            <tbody><tr v-for="i in issues" :key="i.id">
              <td>
                {{ i.title }}
                <span v-if="i.sourceRiskId" class="text-muted" style="font-size:11px;margin-left:4px">({{ $t('project.issue.fromRisk') }})</span>
              </td>
              <td><span class="badge" :class="severityBadge(i.severity)">{{ severityLabel(i.severity) }}</span></td>
              <td>{{ i.assignee || '-' }}</td><td>{{ i.dueDate || '-' }}</td>
              <td><span class="badge" :class="i.status==='closed'?'badge-success':i.status==='in_progress'?'badge-info':'badge-warning'">{{ issueStatusLabel(i.status) }}</span></td>
              <td>
                <button class="btn-ghost btn-xs" @click="openIssueActionItemModal(i)" style="margin-right:4px">{{ $t('project.issue.addActionItem') }}</button>
                <button class="btn-ghost btn-xs" @click="handleDelete('issue', i.id)">{{ $t('common.delete') }}</button>
              </td>
            </tr><tr v-if="!issues.length"><td colspan="6" class="empty-cell">{{ $t('project.issue.empty') }}</td></tr></tbody>
          </table>
        </div>

        <div v-if="activeTab === 'changeccb'" class="detail-section">
          <div class="section-header"><button class="btn btn-primary btn-sm" @click="openModal('change')">+ {{ $t('project.change.add') }}</button></div>
          <div v-for="ch in changes" :key="ch.id" class="card-row" style="margin-bottom:16px">
            <div style="display:flex;justify-content:space-between;align-items:start">
              <div>
                <strong>{{ ch.title }}</strong>
                <div class="meta-text">{{ ch.description?.slice(0,100) || '-' }}</div>
                <div class="meta-text">{{ $t('project.change.category') }}：{{ ch.changeType || '-' }} | {{ $t('common.status') }}：<span class="badge" :class="changeStatusBadge(ch.status)">{{ changeStatusLabel(ch.status) }}</span></div>
              </div>
              <div style="display:flex;gap:4px">
                <button class="btn-ghost btn-xs" @click="loadCCB(ch.id)" v-if="ch.status==='pending_ccb'">{{ $t('project.change.ccbReview') }}</button>
                <button class="btn-ghost btn-xs" @click="loadImpact(ch.id)">{{ $t('project.change.impactAnalysis') }}</button>
                <button class="btn-ghost btn-xs" @click="handleDelete('change', ch.id)">{{ $t('common.delete') }}</button>
              </div>
            </div>
            <!-- CCB Records Inline -->
            <div v-if="ccbVisible === ch.id" class="sub-panel">
              <h4>{{ $t('project.ccb.title') }}</h4>
              <div v-for="r in ccbRecords" :key="r.id" class="sub-item">
                <span>{{ r.memberName }}</span>
                <span class="badge" :class="r.vote==='approve'?'badge-success':r.vote==='reject'?'badge-danger':'badge-warning'">{{ ccbVoteLabel(r.vote) }}</span>
                <span class="meta-text">{{ r.comment || '' }}</span>
              </div>
              <button class="btn btn-sm btn-ghost" @click="openModal('ccb', ch.id)">+ {{ $t('project.ccb.add') }}</button>
            </div>
            <!-- Impact Analysis Inline -->
            <div v-if="impactVisible === ch.id" class="sub-panel">
              <h4>{{ $t('project.change.impactAnalysis') }}</h4>
              <div v-if="impactData && impactData.changeId === ch.id">
                <div class="impact-grid">
                  <div class="impact-item"><span>{{ $t('project.impact.scope') }}</span><span class="badge" :class="impactBadge(impactData.scopeImpact)">{{ impactLabel(impactData.scopeImpact) }}</span></div>
                  <div class="impact-item"><span>{{ $t('project.impact.schedule') }}</span><span class="badge" :class="impactBadge(impactData.scheduleImpact)">{{ impactLabel(impactData.scheduleImpact) }}</span></div>
                  <div class="impact-item"><span>{{ $t('project.impact.cost') }}</span><span class="badge" :class="impactBadge(impactData.costImpact)">{{ impactLabel(impactData.costImpact) }}</span></div>
                  <div class="impact-item"><span>{{ $t('project.impact.quality') }}</span><span class="badge" :class="impactBadge(impactData.qualityImpact)">{{ impactLabel(impactData.qualityImpact) }}</span></div>
                  <div class="impact-item"><span>{{ $t('project.impact.risk') }}</span><span class="badge" :class="impactBadge(impactData.riskImpact)">{{ impactLabel(impactData.riskImpact) }}</span></div>
                </div>
              </div>
              <button class="btn btn-sm btn-ghost" @click="openModal('impact', ch.id)">{{ impactData?.changeId === ch.id ? $t('common.edit') : '+ ' + $t('project.change.addImpact') }}{{ $t('project.change.impactAnalysis') }}</button>
            </div>
          </div>
          <div v-if="!changes.length" class="empty-state">{{ $t('project.change.empty') }}</div>
        </div>
      </div>

      <!-- ============================================================ -->
      <!-- CATEGORY: Communication (Meetings / ActionItems / CommPlans / CommRecords) -->
      <!-- ============================================================ -->
      <div v-if="activeCat === 'communication'">
        <div v-if="activeTab === 'meetings'" class="detail-section">
          <div class="section-header"><button class="btn btn-primary btn-sm" @click="openModal('meeting')">+ {{ $t('project.meeting.add') }}</button></div>
          <table class="table"><thead><tr><th>{{ $t('project.meeting.subject') }}</th><th>{{ $t('project.common.type') }}</th><th>{{ $t('project.meeting.time') }}</th><th>{{ $t('project.meeting.location') }}</th><th>{{ $t('common.status') }}</th><th>{{ $t('common.actions') }}</th></tr></thead>
            <tbody><tr v-for="m in meetings" :key="m.id">
              <td>{{ m.subject }}</td><td>{{ meetingTypeLabel(m.meetingType) }}</td>
              <td>{{ m.startTime?.slice(0,16) || '-' }}</td><td>{{ m.location || '-' }}</td>
              <td><span class="badge" :class="m.status==='completed'?'badge-success':m.status==='in_progress'?'badge-info':'badge-default'">{{ meetingStatusLabel(m.status) }}</span></td>
              <td><button class="btn-ghost btn-xs" @click="handleDelete('meeting', m.id)">{{ $t('common.delete') }}</button></td>
            </tr><tr v-if="!meetings.length"><td colspan="6" class="empty-cell">{{ $t('project.meeting.empty') }}</td></tr></tbody>
          </table>
        </div>

        <div v-if="activeTab === 'actions'" class="detail-section">
          <div class="section-header">
            <button class="btn btn-primary btn-sm" @click="openModal('actionItem')">+ {{ $t('project.actionItem.add') }}</button>
            <span v-if="actionStats" class="action-stats" style="margin-left:12px;font-size:12px;color:var(--text-tertiary)">
              {{ $t('project.actionItem.pending') }}{{actionStats.pending||0}} | {{ $t('project.actionItem.inProgress') }}{{actionStats.in_progress||0}} | {{ $t('project.actionItem.completed') }}{{actionStats.completed||0}} | {{ $t('project.actionItem.overdue') }}{{actionStats.overdue||0}}
            </span>
          </div>
          <table class="table"><thead><tr><th>{{ $t('project.actionItem.content') }}</th><th>{{ $t('project.common.assignee') }}</th><th>{{ $t('project.common.dueDate') }}</th><th>{{ $t('project.priority') }}</th><th>{{ $t('common.status') }}</th><th>{{ $t('common.actions') }}</th></tr></thead>
            <tbody><tr v-for="a in actionItems" :key="a.id">
              <td>{{ a.content }}</td><td>{{ a.assignee || '-' }}</td><td>{{ a.dueDate || '-' }}</td>
              <td><span class="badge" :class="priorityBadge(a.priority)">{{ priorityLabel(a.priority) }}</span></td>
              <td><span class="badge" :class="a.status==='completed'?'badge-success':a.status==='in_progress'?'badge-info':'badge-warning'">{{ actionStatusLabel(a.status) }}</span></td>
              <td><button class="btn-ghost btn-xs" @click="handleDelete('actionItem', a.id)">{{ $t('common.delete') }}</button></td>
            </tr><tr v-if="!actionItems.length"><td colspan="6" class="empty-cell">{{ $t('project.actionItem.empty') }}</td></tr></tbody>
          </table>
        </div>

        <div v-if="activeTab === 'commplans'" class="detail-section">
          <div class="section-header"><button class="btn btn-primary btn-sm" @click="openModal('commPlan')">+ {{ $t('project.comm.addPlan') }}</button></div>
          <table class="table"><thead><tr><th>{{ $t('project.comm.stakeholder') }}</th><th>{{ $t('project.comm.frequency') }}</th><th>{{ $t('project.comm.method') }}</th><th>{{ $t('project.common.owner') }}</th><th>{{ $t('common.actions') }}</th></tr></thead>
            <tbody><tr v-for="p in commPlans" :key="p.id">
              <td>{{ p.stakeholder }}</td><td>{{ freqLabel(p.frequency) }}</td><td>{{ methodLabel(p.method) }}</td>
              <td>{{ p.owner || '-' }}</td>
              <td><button class="btn-ghost btn-xs" @click="handleDelete('commPlan', p.id)">{{ $t('common.delete') }}</button></td>
            </tr><tr v-if="!commPlans.length"><td colspan="5" class="empty-cell">{{ $t('project.comm.emptyPlan') }}</td></tr></tbody>
          </table>
        </div>

        <div v-if="activeTab === 'commrecords'" class="detail-section">
          <div class="section-header"><button class="btn btn-primary btn-sm" @click="openModal('commRecord')">+ {{ $t('project.comm.addRecord') }}</button></div>
          <table class="table"><thead><tr><th>{{ $t('project.comm.participant') }}</th><th>{{ $t('project.comm.method') }}</th><th>{{ $t('project.comm.commTime') }}</th><th>{{ $t('project.comm.summary') }}</th><th>{{ $t('common.actions') }}</th></tr></thead>
            <tbody><tr v-for="r in commRecords" :key="r.id">
              <td>{{ r.participantName || r.participant }}</td><td>{{ methodLabel(r.method) }}</td>
              <td>{{ r.commTime?.slice(0,16) || '-' }}</td><td style="max-width:200px">{{ (r.summary||'').slice(0,80) }}</td>
              <td><button class="btn-ghost btn-xs" @click="handleDelete('commRecord', r.id)">{{ $t('common.delete') }}</button></td>
            </tr><tr v-if="!commRecords.length"><td colspan="5" class="empty-cell">{{ $t('project.comm.emptyRecord') }}</td></tr></tbody>
          </table>
        </div>
      </div>

      <!-- ============================================================ -->
      <!-- CATEGORY: Reports (Weekly / Monthly / Lessons Learned) -->
      <!-- ============================================================ -->
      <div v-if="activeCat === 'reports'">
        <div v-if="activeTab === 'weekly'" class="detail-section">
          <div class="section-header">
            <button class="btn btn-primary btn-sm" @click="autoGenWeekly">🤖 {{ $t('project.report.autoGen') }}</button>
            <button class="btn btn-ghost btn-sm" @click="openModal('weeklyReport')">+ {{ $t('project.report.manualCreate') }}</button>
          </div>
          <table class="table"><thead><tr><th>{{ $t('project.report.reportPeriod') }}</th><th>{{ $t('project.report.summary') }}</th><th>{{ $t('project.report.tasksCompleted') }}</th><th>{{ $t('project.report.risksCount') }}</th><th>{{ $t('common.status') }}</th><th>{{ $t('common.actions') }}</th></tr></thead>
            <tbody><tr v-for="r in weeklyReports" :key="r.id">
              <td>{{ r.weekLabel || r.reportPeriod || '-' }}</td>
              <td style="max-width:200px">{{ (r.summary||'').slice(0,80) }}</td>
              <td>{{ r.tasksCompleted||0 }}/{{ (r.tasksCompleted||0)+(r.tasksInProgress||0)+(r.tasksPending||0) }}</td>
              <td>{{ r.risksCount || 0 }}</td>
              <td><span class="badge" :class="r.status==='submitted'?'badge-info':r.status==='approved'?'badge-success':'badge-default'">{{ reportStatusLabel(r.status) }}</span></td>
              <td>
                <button class="btn-ghost btn-xs" @click="handleAction('weeklyReport','submit',r.id)" v-if="r.status==='draft'">{{ $t('project.common.submit') }}</button>
                <button class="btn-ghost btn-xs" @click="handleDelete('weeklyReport', r.id)">{{ $t('common.delete') }}</button>
              </td>
            </tr><tr v-if="!weeklyReports.length"><td colspan="6" class="empty-cell">{{ $t('project.report.emptyWeekly') }}</td></tr></tbody>
          </table>
        </div>

        <div v-if="activeTab === 'monthly'" class="detail-section">
          <div class="section-header">
            <button class="btn btn-primary btn-sm" @click="autoGenMonthly">🤖 {{ $t('project.report.autoGen') }}</button>
            <button class="btn btn-ghost btn-sm" @click="openModal('monthlyReport')">+ {{ $t('project.report.manualCreate') }}</button>
          </div>
          <table class="table"><thead><tr><th>{{ $t('project.report.reportPeriod') }}</th><th>{{ $t('project.report.evm') }}</th><th>{{ $t('project.report.milestoneCol') }}</th><th>{{ $t('project.report.riskTrend') }}</th><th>{{ $t('common.status') }}</th><th>{{ $t('common.actions') }}</th></tr></thead>
            <tbody><tr v-for="r in monthlyReports" :key="r.id">
              <td>{{ r.reportPeriod || '-' }}</td>
              <td>
                <span class="evm-badge" :class="evmIndexClass(r.cpi)">CPI:{{ fmtEvmIndex(r.cpi) }}</span>
                <span class="evm-badge" :class="evmIndexClass(r.spi)">SPI:{{ fmtEvmIndex(r.spi) }}</span>
              </td>
              <td>{{ $t('project.report.countUnit', { n: (r.milestonesReached||[]).length }) }}</td>
              <td>{{ formatRiskTrend(r.riskTrend) }}</td>
              <td><span class="badge" :class="r.status==='submitted'?'badge-info':r.status==='approved'?'badge-success':'badge-default'">{{ reportStatusLabel(r.status) }}</span></td>
              <td>
                <button class="btn-ghost btn-xs" @click="handleAction('monthlyReport','submit',r.id)" v-if="r.status==='draft'">{{ $t('project.common.submit') }}</button>
                <button class="btn-ghost btn-xs" @click="handleDelete('monthlyReport', r.id)">{{ $t('common.delete') }}</button>
              </td>
            </tr><tr v-if="!monthlyReports.length"><td colspan="6" class="empty-cell">{{ $t('project.report.emptyMonthly') }}</td></tr></tbody>
          </table>
        </div>

        <div v-if="activeTab === 'lessons'" class="detail-section">
          <div class="section-header"><button class="btn btn-primary btn-sm" @click="openModal('lesson')">+ {{ $t('project.report.recordLesson') }}</button></div>
          <table class="table"><thead><tr><th>{{ $t('project.common.title') }}</th><th>{{ $t('project.report.category') }}</th><th>{{ $t('project.report.impactCol') }}</th><th>{{ $t('project.report.phase') }}</th><th>{{ $t('common.actions') }}</th></tr></thead>
            <tbody><tr v-for="l in lessons" :key="l.id">
              <td>{{ l.title }}</td><td>{{ l.category || '-' }}</td>
              <td><span class="badge" :class="l.impact==='positive'?'badge-success':'badge-warning'">{{ l.impact==='positive'?$t('project.report.positive'):$t('project.report.negative') }}</span></td>
              <td>{{ l.phase || '-' }}</td>
              <td><button class="btn-ghost btn-xs" @click="handleDelete('lesson', l.id)">{{ $t('common.delete') }}</button></td>
            </tr><tr v-if="!lessons.length"><td colspan="5" class="empty-cell">{{ $t('project.report.emptyLesson') }}</td></tr></tbody>
          </table>
        </div>
      </div>

      <!-- ============================================================ -->
      <!-- CATEGORY: Finance (EVM) — 成本录入端点已下线，仅保留 EVM 挣值分析 -->
      <!-- ============================================================ -->
      <div v-if="activeCat === 'finance'">
        <div v-if="activeTab === 'evm'" class="detail-section">
          <div class="section-header"><button class="btn btn-ghost btn-sm" @click="loadEVM">🔄 {{ $t('project.evm.refresh') }}</button></div>
          <div v-if="evmData" class="evm-dashboard">
            <div class="evm-cards">
              <div class="evm-card"><div class="evm-big">{{ fmtEvmAmount(evmData.pv) }}</div><div class="evm-label">{{ $t('project.evm.pv') }}</div></div>
              <div class="evm-card"><div class="evm-big">{{ fmtEvmAmount(evmData.ev) }}</div><div class="evm-label">{{ $t('project.evm.ev') }}</div></div>
              <div class="evm-card"><div class="evm-big">{{ fmtEvmAmount(evmData.ac) }}</div><div class="evm-label">{{ $t('project.evm.ac') }}</div></div>
              <div class="evm-card"><div class="evm-big" :class="evmRatioClass(evmData.cpi)">{{ fmtEvmRatio(evmData.cpi) }}</div><div class="evm-label">{{ $t('project.evm.cpi') }}</div></div>
              <div class="evm-card"><div class="evm-big" :class="evmRatioClass(evmData.spi)">{{ fmtEvmRatio(evmData.spi) }}</div><div class="evm-label">{{ $t('project.evm.spi') }}</div></div>
              <div class="evm-card"><div class="evm-big">{{ fmtEvmAmount(evmData.eac) }}</div><div class="evm-label">{{ $t('project.evm.eac') }}</div></div>
              <div class="evm-card"><div class="evm-big">{{ fmtEvmAmount(evmData.bac) }}</div><div class="evm-label">{{ $t('project.evm.bac') }}</div></div>
              <div class="evm-card"><div class="evm-big">{{ fmtEvmAmount(evmData.etc) }}</div><div class="evm-label">{{ $t('project.evm.etc') }}</div></div>
              <div class="evm-card"><div class="evm-big" :class="evmData.vac == null ? '' : (evmData.vac >= 0 ? 'text-success' : 'text-danger')">{{ fmtEvmAmount(evmData.vac) }}</div><div class="evm-label">{{ $t('project.evm.vac') }}</div></div>
              <div class="evm-card"><div class="evm-big" :class="evmRatioClass(evmData.tcpi)">{{ fmtEvmRatio(evmData.tcpi) }}</div><div class="evm-label">{{ $t('project.evm.tcpi') }}</div></div>
            </div>
          </div>
          <div v-else class="empty-state">{{ $t('project.evm.hint') }}</div>
        </div>
      </div>

      <!-- ============================================================ -->
      <!-- CATEGORY: Quality (Stage Gates / Metrics) -->
      <!-- ============================================================ -->
      <div v-if="activeCat === 'quality'">
        <div v-if="activeTab === 'stagegates'" class="detail-section">
          <div class="section-header"><button class="btn btn-primary btn-sm" @click="openModal('stageGate')">+ {{ $t('project.quality.gateCheck') }}</button></div>
          <table class="table"><thead><tr><th>{{ $t('project.quality.gate') }}</th><th>{{ $t('project.common.type') }}</th><th>{{ $t('project.quality.qaApproval') }}</th><th>{{ $t('project.quality.pmApproval') }}</th><th>{{ $t('common.status') }}</th><th>{{ $t('common.actions') }}</th></tr></thead>
            <tbody><tr v-for="s in stageGates" :key="s.id">
              <td>{{ s.gateName || '-' }}</td><td>{{ gateTypeLabel(s.gateType) }}</td>
              <td><span class="badge" :class="s.qaApproved?'badge-success':'badge-default'">{{ s.qaApproved?$t('project.quality.approved'):$t('project.quality.pendingApproval') }}</span></td>
              <td><span class="badge" :class="s.pmApproved?'badge-success':'badge-default'">{{ s.pmApproved?$t('project.quality.approved'):$t('project.quality.pendingApproval') }}</span></td>
              <td><span class="badge" :class="s.status==='passed'?'badge-success':s.status==='failed'?'badge-danger':'badge-warning'">{{ gateStatusLabel(s.status) }}</span></td>
              <td>
                <button class="btn-ghost btn-xs" @click="handleAction('stageGate','qa',s.id)" v-if="!s.qaApproved">{{ $t('project.quality.qaPass') }}</button>
                <button class="btn-ghost btn-xs" @click="handleAction('stageGate','pm',s.id)" v-if="s.qaApproved&&!s.pmApproved">{{ $t('project.quality.pmPass') }}</button>
                <button class="btn-ghost btn-xs" @click="handleDelete('stageGate', s.id)">{{ $t('common.delete') }}</button>
              </td>
            </tr><tr v-if="!stageGates.length"><td colspan="6" class="empty-cell">{{ $t('project.quality.emptyGate') }}</td></tr></tbody>
          </table>
        </div>

        <div v-if="activeTab === 'qmetrics'" class="detail-section">
          <div class="section-header"><button class="btn btn-primary btn-sm" @click="openModal('qMetric')">+ {{ $t('project.quality.addMetric') }}</button></div>
          <table class="table"><thead><tr><th>{{ $t('project.quality.metricName') }}</th><th>{{ $t('project.quality.targetValue') }}</th><th>{{ $t('project.quality.actualValue') }}</th><th>{{ $t('project.quality.deviation') }}</th><th>{{ $t('common.date') }}</th><th>{{ $t('common.actions') }}</th></tr></thead>
            <tbody><tr v-for="m in qMetrics" :key="m.id">
              <td>{{ m.metricName }}</td><td>{{ m.targetValue }}</td><td>{{ m.actualValue }}</td>
              <td :class="(m.actualValue-m.targetValue)<0?'text-danger':''">{{ ((m.actualValue||0)-(m.targetValue||0)).toFixed(2) }}</td>
              <td>{{ m.recordDate || '-' }}</td>
              <td><button class="btn-ghost btn-xs" @click="handleDelete('qMetric', m.id)">{{ $t('common.delete') }}</button></td>
            </tr><tr v-if="!qMetrics.length"><td colspan="6" class="empty-cell">{{ $t('project.quality.emptyMetric') }}</td></tr></tbody>
          </table>
        </div>
      </div>

      <!-- ============================================================ -->
      <!-- CATEGORY: Delivery & Acceptance（增量4） -->
      <!-- ============================================================ -->
      <div v-if="activeCat === 'delivery'">
        <!-- 项目团队 -->
        <div v-if="activeTab === 'members'" class="detail-section">
          <div class="section-header"><button class="btn btn-primary btn-sm" @click="openModal('member')">+ {{ $t('project.member.add') }}</button></div>
          <table class="table"><thead><tr><th>{{ $t('project.tabs.members') }}</th><th>{{ $t('project.member.role') }}</th><th>{{ $t('project.member.responsibility') }}</th><th>{{ $t('project.member.allocation') }}</th><th>{{ $t('project.member.join') }}</th><th>{{ $t('project.member.leave') }}</th><th>{{ $t('common.actions') }}</th></tr></thead>
            <tbody><tr v-for="m in members" :key="m.id">
              <td>{{ m.userName || m.userId }}</td><td>{{ m.role || '-' }}</td><td>{{ m.responsibility || '-' }}</td>
              <td>{{ m.allocationPct != null ? m.allocationPct + '%' : '-' }}</td>
              <td>{{ m.joinDate || '-' }}</td><td>{{ m.leaveDate || '-' }}</td>
              <td><button class="btn-ghost btn-xs" @click="handleDelete('member', m.id)">{{ $t('project.member.remove') }}</button></td>
            </tr><tr v-if="!members.length"><td colspan="7" class="empty-cell">{{ $t('project.member.empty') }}</td></tr></tbody>
          </table>
        </div>

        <!-- 测试用例 -->
        <div v-if="activeTab === 'testcases'" class="detail-section">
          <div class="section-header"><button class="btn btn-primary btn-sm" @click="openModal('testCase')">+ {{ $t('project.testcase.add') }}</button></div>
          <table class="table"><thead><tr><th>{{ $t('project.testcase.case') }}</th><th>{{ $t('project.testcase.module') }}</th><th>{{ $t('project.priority') }}</th><th>{{ $t('project.common.type') }}</th><th>{{ $t('project.common.result') }}</th><th>{{ $t('common.actions') }}</th></tr></thead>
            <tbody><tr v-for="t in testCases" :key="t.id">
              <td>{{ t.title }}</td><td>{{ t.module || '-' }}</td>
              <td><span class="badge" :class="L.priorityBadge(t.priority)">{{ L.priority(t.priority) }}</span></td>
              <td>{{ { functional: $t('project.testcase.typeFunctional'), interface: $t('project.testcase.typeInterface'), performance: $t('project.testcase.typePerformance'), security: $t('project.testcase.typeSecurity'), compatibility: $t('project.testcase.typeCompatibility'), regression: $t('project.testcase.typeRegression') }[t.testType] || t.testType || '-' }}</td>
              <td><span class="badge" :class="{ passed: 'badge-success', failed: 'badge-danger', blocked: 'badge-warning' }[t.result] || 'badge-default'">{{ { passed: $t('project.testcase.resultPassed'), failed: $t('project.testcase.resultFailed'), blocked: $t('project.testcase.resultBlocked') }[t.result] || $t('project.testcase.resultNotExecuted') }}</span></td>
              <td>
                <button v-if="t.result !== 'passed'" class="btn-ghost btn-xs" @click="execTestCase(t, 'passed')">{{ $t('project.common.pass') }}</button>
                <button v-if="t.result !== 'failed'" class="btn-ghost btn-xs" @click="execTestCase(t, 'failed')">{{ $t('project.testcase.resultFailed') }}</button>
                <button class="btn-ghost btn-xs" @click="handleDelete('testCase', t.id)">{{ $t('common.delete') }}</button>
              </td>
            </tr><tr v-if="!testCases.length"><td colspan="6" class="empty-cell">{{ $t('project.testcase.empty') }}</td></tr></tbody>
          </table>
        </div>

        <!-- 缺陷管理 -->
        <div v-if="activeTab === 'bugs'" class="detail-section">
          <div class="section-header">
            <span style="font-size:12px;color:var(--text-tertiary);margin-right:auto">{{ $t('project.bug.notify') }}</span>
            <button class="btn btn-primary btn-sm" @click="openModal('bug')">+ {{ $t('project.bug.add') }}</button>
          </div>
          <table class="table"><thead><tr><th>{{ $t('project.common.title') }}</th><th>{{ $t('project.bug.severityLevel') }}</th><th>{{ $t('common.status') }}</th><th>{{ $t('project.bug.reporter') }}</th><th>{{ $t('project.bug.handler') }}</th><th>{{ $t('common.actions') }}</th></tr></thead>
            <tbody><tr v-for="b in bugs" :key="b.id">
              <td>{{ b.title }}</td>
              <td><span class="badge" :class="{ fatal: 'badge-danger', critical: 'badge-danger', major: 'badge-warning', minor: 'badge-default' }[b.severity] || 'badge-default'">{{ { fatal: $t('project.bug.sevFatal'), critical: $t('project.bug.sevCritical'), major: $t('project.bug.sevMajor'), minor: $t('project.bug.sevMinor') }[b.severity] || b.severity }}</span></td>
              <td><span class="badge" :class="{ open: 'badge-danger', fixing: 'badge-warning', fixed: 'badge-info', verified: 'badge-success', closed: 'badge-success' }[b.status] || 'badge-default'">{{ bugStatusLabel(b.status) }}</span></td>
              <td>{{ b.reporterName || '-' }}</td><td>{{ b.assigneeName || '-' }}</td>
              <td>
                <button v-if="b.status === 'open'" class="btn-ghost btn-xs" @click="updateBugStatus(b, 'fixing')">{{ $t('project.bug.startFix') }}</button>
                <button v-if="b.status === 'fixing'" class="btn-ghost btn-xs" @click="updateBugStatus(b, 'fixed')">{{ $t('project.bug.fixed') }}</button>
                <button v-if="b.status === 'fixed'" class="btn-ghost btn-xs" @click="updateBugStatus(b, 'verified')">{{ $t('project.bug.verifyPass') }}</button>
                <button v-if="b.status === 'verified'" class="btn-ghost btn-xs" @click="updateBugStatus(b, 'closed')">{{ $t('project.bug.close') }}</button>
                <button class="btn-ghost btn-xs" @click="handleDelete('bug', b.id)">{{ $t('common.delete') }}</button>
              </td>
            </tr><tr v-if="!bugs.length"><td colspan="6" class="empty-cell">{{ $t('project.bug.empty') }}</td></tr></tbody>
          </table>
        </div>

        <!-- 部署发布 -->
        <div v-if="activeTab === 'deployments'" class="detail-section">
          <div class="section-header"><button class="btn btn-primary btn-sm" @click="openModal('deployment')">+ {{ $t('project.deployment.add') }}</button></div>
          <table class="table"><thead><tr><th>{{ $t('common.version') }}</th><th>{{ $t('project.common.environment') }}</th><th>{{ $t('common.date') }}</th><th>{{ $t('project.deployment.executor') }}</th><th>{{ $t('common.status') }}</th><th>{{ $t('project.common.result') }}</th><th>{{ $t('common.actions') }}</th></tr></thead>
            <tbody><tr v-for="d in deployments" :key="d.id">
              <td>{{ d.version }}</td>
              <td>{{ { development: $t('project.deployment.envDevelopment'), testing: $t('project.deployment.envTesting'), staging: $t('project.deployment.envStaging'), production: $t('project.deployment.envProduction') }[d.environment] || d.environment || '-' }}</td>
              <td>{{ d.deploymentDate || '-' }}</td><td>{{ d.deployedBy || '-' }}</td>
              <td><span class="badge" :class="{ planned: 'badge-default', deploying: 'badge-info', completed: 'badge-success', failed: 'badge-danger', rolled_back: 'badge-warning' }[d.status] || 'badge-default'">{{ { planned: $t('project.deployment.statusPlanned'), deploying: $t('project.deployment.statusDeploying'), completed: $t('project.deployment.statusCompleted'), failed: $t('project.deployment.statusFailed'), rolled_back: $t('project.deployment.statusRolledBack') }[d.status] || d.status }}</span></td>
              <td>{{ d.result || '-' }}</td>
              <td><button class="btn-ghost btn-xs" @click="handleDelete('deployment', d.id)">{{ $t('common.delete') }}</button></td>
            </tr><tr v-if="!deployments.length"><td colspan="7" class="empty-cell">{{ $t('project.deployment.empty') }}</td></tr></tbody>
          </table>
        </div>

        <!-- 培训记录 -->
        <div v-if="activeTab === 'training'" class="detail-section">
          <div class="section-header"><button class="btn btn-primary btn-sm" @click="openModal('training')">+ {{ $t('project.training.add') }}</button></div>
          <table class="table"><thead><tr><th>{{ $t('project.meeting.subject') }}</th><th>{{ $t('project.common.type') }}</th><th>{{ $t('common.date') }}</th><th>{{ $t('project.training.instructor') }}</th><th>{{ $t('project.training.headcount') }}</th><th>{{ $t('project.training.passRateCol') }}</th><th>{{ $t('common.actions') }}</th></tr></thead>
            <tbody><tr v-for="t in trainings" :key="t.id">
              <td>{{ t.title }}</td>
              <td>{{ { admin: $t('project.training.typeAdmin'), business: $t('project.training.typeBusiness'), operation: $t('project.training.typeOperation'), other: $t('common.other') }[t.trainingType] || t.trainingType || '-' }}</td>
              <td>{{ t.trainingDate || '-' }}</td><td>{{ t.trainer || '-' }}</td>
              <td>{{ t.participantCount != null ? t.participantCount : '-' }}</td>
              <td>{{ t.passRate != null ? t.passRate + '%' : '-' }}</td>
              <td><button class="btn-ghost btn-xs" @click="handleDelete('training', t.id)">{{ $t('common.delete') }}</button></td>
            </tr><tr v-if="!trainings.length"><td colspan="7" class="empty-cell">{{ $t('project.training.empty') }}</td></tr></tbody>
          </table>
        </div>

        <!-- 验收交付 -->
        <div v-if="activeTab === 'acceptances'" class="detail-section">
          <div class="section-header">
            <span style="font-size:12px;color:var(--text-tertiary);margin-right:auto">{{ $t('project.acceptance.notify') }}</span>
            <button v-perm="'project:accept'" class="btn btn-primary btn-sm" @click="openModal('acceptance')">+ {{ $t('project.acceptance.add') }}</button>
          </div>
          <table class="table"><thead><tr><th>{{ $t('common.name') }}</th><th>{{ $t('project.common.type') }}</th><th>{{ $t('project.acceptance.plannedDateCol') }}</th><th>{{ $t('project.acceptance.actualDateCol') }}</th><th>{{ $t('common.status') }}</th><th>{{ $t('project.common.conclusion') }}</th><th>{{ $t('common.actions') }}</th></tr></thead>
            <tbody><tr v-for="a in acceptances" :key="a.id">
              <td>{{ a.name }}</td>
              <td>{{ { preliminary: $t('project.acceptance.typePreliminary'), final: $t('project.acceptance.typeFinal'), phase: $t('project.acceptance.typePhase'), trial: $t('project.acceptance.typeTrial') }[a.acceptanceType] || a.acceptanceType || '-' }}</td>
              <td>{{ a.plannedDate || '-' }}</td><td>{{ a.actualDate || '-' }}</td>
              <td><span class="badge" :class="{ pending: 'badge-default', in_progress: 'badge-info', passed: 'badge-success', failed: 'badge-danger', conditional_pass: 'badge-warning' }[a.status] || 'badge-default'">{{ { pending: $t('project.acceptance.statusPending'), in_progress: $t('project.acceptance.statusInProgress'), passed: $t('project.acceptance.statusPassed'), failed: $t('project.acceptance.statusFailed'), conditional_pass: $t('project.acceptance.statusConditional') }[a.status] || a.status }}</span></td>
              <td>{{ a.conclusion || '-' }}</td>
              <td>
                <button v-if="a.status === 'pending' || a.status === 'in_progress'" class="btn-ghost btn-xs" @click="updateAcceptanceStatus(a, 'passed')">{{ $t('project.common.pass') }}</button>
                <button v-if="a.status === 'pending' || a.status === 'in_progress'" class="btn-ghost btn-xs" @click="openConditionalPassModal(a)">{{ $t('project.acceptance.conditionalPass') }}</button>
                <button v-if="a.status === 'pending' || a.status === 'in_progress'" class="btn-ghost btn-xs" @click="updateAcceptanceStatus(a, 'failed')">{{ $t('project.common.fail') }}</button>
                <button class="btn-ghost btn-xs" @click="handleDelete('acceptance', a.id)">{{ $t('common.delete') }}</button>
              </td>
            </tr><tr v-if="!acceptances.length"><td colspan="7" class="empty-cell">{{ $t('project.acceptance.empty') }}</td></tr></tbody>
          </table>
        </div>

        <!-- 交付物移交 -->
        <div v-if="activeTab === 'transfer'" class="detail-section">
          <div class="section-header">
            <button class="btn btn-primary btn-sm" @click="openModal('deliverableTransfer')">+ {{ $t('project.transfer.add') }}</button>
          </div>
          <table class="table"><thead><tr><th>{{ $t('project.common.title') }}</th><th>{{ $t('project.common.type') }}</th><th>{{ $t('project.transfer.fromParty') }}</th><th>{{ $t('project.transfer.toParty') }}</th><th>{{ $t('common.status') }}</th><th>{{ $t('project.transfer.transferDate') }}</th><th>{{ $t('common.actions') }}</th></tr></thead>
            <tbody><tr v-for="t in deliverableTransfers" :key="t.id">
              <td>{{ t.title }}</td>
              <td>{{ { internal: $t('project.transfer.typeInternal'), external: $t('project.transfer.typeExternal') }[t.transferType] || t.transferType }}</td>
              <td>{{ t.fromParty || '-' }}</td>
              <td>{{ t.toParty || '-' }}</td>
              <td><span class="badge" :class="{ draft: 'badge-default', submitted: 'badge-info', accepted: 'badge-success', rejected: 'badge-danger' }[t.status] || 'badge-default'">{{ { draft: $t('project.transfer.statusDraft'), submitted: $t('project.transfer.statusSubmitted'), accepted: $t('project.transfer.statusAccepted'), rejected: $t('project.transfer.statusRejected') }[t.status] || t.status }}</span></td>
              <td>{{ t.transferDate ? t.transferDate.slice(0, 10) : '-' }}</td>
              <td>
                <button v-if="t.status === 'draft'" class="btn-ghost btn-xs" @click="submitTransfer(t.id)">{{ $t('project.common.submit') }}</button>
                <button v-if="t.status === 'submitted'" class="btn-ghost btn-xs" @click="acceptTransfer(t.id)">{{ $t('project.transfer.statusAccepted') }}</button>
                <button v-if="t.status === 'submitted'" class="btn-ghost btn-xs" @click="rejectTransfer(t.id)">{{ $t('common.reject') }}</button>
                <button class="btn-ghost btn-xs" @click="viewTransferItems(t.id)">{{ $t('project.transfer.checkItems') }}</button>
              </td>
            </tr><tr v-if="!deliverableTransfers.length"><td colspan="7" class="empty-cell">{{ $t('project.transfer.empty') }}</td></tr></tbody>
          </table>
        </div>

        <!-- 需求管理 -->
        <div v-if="activeTab === 'requirements'" class="detail-section">
          <div class="section-header">
            <button class="btn btn-primary btn-sm" @click="openModal('projectRequirement')">+ {{ $t('project.requirement.add') }}</button>
            <button class="btn btn-sm" style="margin-left:8px" @click="baselineReqs">{{ $t('project.requirement.lockBaseline') }}</button>
            <button class="btn btn-sm" style="margin-left:8px" @click="refreshTab('traceMatrix')">{{ $t('project.requirement.traceMatrix') }}</button>
          </div>
          <table class="table"><thead><tr><th>{{ $t('project.common.title') }}</th><th>{{ $t('project.common.type') }}</th><th>{{ $t('project.priority') }}</th><th>{{ $t('common.status') }}</th><th>{{ $t('common.version') }}</th><th>{{ $t('project.requirement.source') }}</th><th>{{ $t('common.actions') }}</th></tr></thead>
            <tbody><tr v-for="r in projectRequirements" :key="r.id">
              <td>{{ r.title }}</td>
              <td>{{ { feature: $t('project.requirement.typeFeature'), nonfunc: $t('project.requirement.typeNonfunc'), constraint: $t('project.requirement.typeConstraint') }[r.type] || r.type || '-' }}</td>
              <td><span class="badge" :class="L.priorityBadge(r.priority)">{{ L.priority(r.priority) }}</span></td>
              <td><span class="badge" :class="{ draft: 'badge-default', in_review: 'badge-warning', baselined: 'badge-info', changed: 'badge-danger' }[r.status] || 'badge-default'">{{ { draft: $t('project.requirement.statusDraft'), in_review: $t('project.requirement.statusInReview'), baselined: $t('project.requirement.statusBaselined'), changed: $t('project.requirement.statusChanged') }[r.status] || r.status }}</span></td>
              <td>{{ r.version || '-' }}</td>
              <td>{{ r.source || '-' }}</td>
              <td>
                <button v-if="r.status === 'draft'" class="btn-ghost btn-xs" @click="reviewReq(r)">{{ $t('project.requirement.submitReview') }}</button>
                <button class="btn-ghost btn-xs" @click="handleDelete('projectRequirement', r.id)">{{ $t('common.delete') }}</button>
              </td>
            </tr><tr v-if="!projectRequirements.length"><td colspan="7" class="empty-cell">{{ $t('project.requirement.empty') }}</td></tr></tbody>
          </table>
          <div v-if="reqBaselines.length" style="margin-top:16px">
            <h4 style="font-size:13px;margin-bottom:8px">{{ $t('project.requirement.baselineVersion') }}</h4>
            <table class="table"><thead><tr><th>{{ $t('common.version') }}</th><th>{{ $t('project.requirement.lockTime') }}</th><th>{{ $t('project.requirement.lockBy') }}</th></tr></thead>
              <tbody><tr v-for="b in reqBaselines" :key="b.id">
                <td>{{ b.version }}</td><td>{{ b.lockedAt }}</td><td>{{ b.lockedBy || '-' }}</td>
              </tr></tbody>
            </table>
          </div>
          <div v-if="traceMatrix.value?.links?.length" style="margin-top:16px">
            <h4 style="font-size:13px;margin-bottom:8px">{{ $t('project.requirement.traceRelation') }}</h4>
            <table class="table"><thead><tr><th>{{ $t('project.requirement.sourceReq') }}</th><th>{{ $t('project.requirement.targetReq') }}</th><th>{{ $t('project.requirement.relation') }}</th></tr></thead>
              <tbody><tr v-for="l in traceMatrix.links" :key="l.id">
                <td>{{ traceMatrix.requirements.find(r => r.id === l.sourceId)?.title || l.sourceId }}</td>
                <td>{{ traceMatrix.requirements.find(r => r.id === l.targetId)?.title || l.targetId }}</td>
                <td>{{ { derive: $t('project.requirement.relDerive'), depend: $t('project.requirement.relDepend'), conflict: $t('project.requirement.relConflict'), test: $t('project.requirement.relTest') }[l.type] || l.type }}</td>
              </tr></tbody>
            </table>
          </div>
        </div>

        <!-- 测试计划 -->
        <div v-if="activeTab === 'testplans'" class="detail-section">
          <div class="section-header"><button class="btn btn-primary btn-sm" @click="openModal('testPlan')">+ {{ $t('project.testplan.add') }}</button></div>
          <table class="table"><thead><tr><th>{{ $t('common.name') }}</th><th>{{ $t('project.testplan.scope') }}</th><th>{{ $t('project.common.environment') }}</th><th>{{ $t('project.common.start') }}</th><th>{{ $t('project.common.end') }}</th><th>{{ $t('common.status') }}</th><th>{{ $t('common.actions') }}</th></tr></thead>
            <tbody><tr v-for="tp in testPlans" :key="tp.id">
              <td>{{ tp.name }}</td><td>{{ tp.scope || '-' }}</td><td>{{ tp.environment || '-' }}</td>
              <td>{{ tp.startDate || '-' }}</td><td>{{ tp.endDate || '-' }}</td>
              <td><span class="badge" :class="{ draft: 'badge-default', active: 'badge-info', completed: 'badge-success' }[tp.status] || 'badge-default'">{{ { draft: $t('project.testplan.statusDraft'), active: $t('project.testplan.statusActive'), completed: $t('project.testplan.statusCompleted') }[tp.status] || tp.status }}</span></td>
              <td><button class="btn-ghost btn-xs" @click="handleDelete('testPlan', tp.id)">{{ $t('common.delete') }}</button></td>
            </tr><tr v-if="!testPlans.length"><td colspan="7" class="empty-cell">{{ $t('project.testplan.empty') }}</td></tr></tbody>
          </table>
        </div>

        <!-- 测试环境 -->
        <div v-if="activeTab === 'testenvs'" class="detail-section">
          <div class="section-header"><button class="btn btn-primary btn-sm" @click="openModal('testEnv')">+ {{ $t('project.testenv.add') }}</button></div>
          <table class="table"><thead><tr><th>{{ $t('common.name') }}</th><th>{{ $t('project.common.type') }}</th><th>{{ $t('project.testenv.url') }}</th><th>{{ $t('common.status') }}</th><th>{{ $t('common.actions') }}</th></tr></thead>
            <tbody><tr v-for="te in testEnvironments" :key="te.id">
              <td>{{ te.name }}</td>
              <td>{{ { dev: $t('project.testenv.envDev'), test: $t('project.testenv.envTest'), staging: $t('project.testenv.envStaging'), prod: $t('project.testenv.envProd') }[te.envType] || te.envType || '-' }}</td>
              <td>{{ te.url || '-' }}</td>
              <td><span class="badge" :class="{ active: 'badge-success', inactive: 'badge-default' }[te.status] || 'badge-default'">{{ te.status === 'active' ? $t('common.enable') : $t('common.disable') }}</span></td>
              <td><button class="btn-ghost btn-xs" @click="handleDelete('testEnv', te.id)">{{ $t('common.delete') }}</button></td>
            </tr><tr v-if="!testEnvironments.length"><td colspan="5" class="empty-cell">{{ $t('project.testenv.empty') }}</td></tr></tbody>
          </table>
        </div>

        <!-- 测试报告 -->
        <div v-if="activeTab === 'testreports'" class="detail-section">
          <div class="section-header"><button class="btn btn-primary btn-sm" @click="genTestReport">{{ $t('project.testreport.generate') }}</button></div>
          <table class="table"><thead><tr><th>{{ $t('project.report.summary') }}</th><th>{{ $t('project.testreport.totalCases') }}</th><th>{{ $t('project.testreport.passed') }}</th><th>{{ $t('project.testreport.failed') }}</th><th>{{ $t('project.testreport.blocked') }}</th><th>{{ $t('project.testreport.skipped') }}</th><th>{{ $t('project.testreport.passRate') }}</th><th>{{ $t('project.testreport.generatedAt') }}</th></tr></thead>
            <tbody><tr v-for="r in testReports" :key="r.id">
              <td>{{ r.summary || '-' }}</td><td>{{ r.totalCases }}</td><td style="color:var(--success-color)">{{ r.passed }}</td>
              <td style="color:var(--danger-color)">{{ r.failed }}</td><td style="color:var(--warning-color)">{{ r.blocked }}</td>
              <td>{{ r.skipped }}</td><td>{{ r.passRate?.toFixed(1) }}%</td><td>{{ r.generatedAt }}</td>
            </tr><tr v-if="!testReports.length"><td colspan="8" class="empty-cell">{{ $t('project.testreport.empty') }}</td></tr></tbody>
          </table>
        </div>

        <!-- 上线检查清单 -->
        <div v-if="activeTab === 'deploychecklists'" class="detail-section">
          <div class="section-header"><button class="btn btn-primary btn-sm" @click="openModal('deployChecklist')">+ {{ $t('project.deploychecklist.add') }}</button></div>
          <table class="table"><thead><tr><th>{{ $t('project.deploychecklist.checkItem') }}</th><th>{{ $t('common.status') }}</th><th>{{ $t('project.deploychecklist.checker') }}</th><th>{{ $t('project.deploychecklist.checkTime') }}</th><th>{{ $t('common.actions') }}</th></tr></thead>
            <tbody><tr v-for="cl in deployChecklists" :key="cl.id">
              <td>{{ cl.item }}</td>
              <td><span class="badge" :class="{ checked: 'badge-success', unchecked: 'badge-default' }[cl.checkStatus] || 'badge-default'">{{ cl.checkStatus === 'checked' ? $t('project.deploychecklist.checked') : $t('project.deploychecklist.unchecked') }}</span></td>
              <td>{{ cl.checkedBy || '-' }}</td><td>{{ cl.checkedAt || '-' }}</td>
              <td>
                <button v-if="cl.checkStatus !== 'checked'" class="btn-ghost btn-xs" @click="toggleChecklist(cl)">{{ $t('project.deploychecklist.tick') }}</button>
                <button class="btn-ghost btn-xs" @click="handleDelete('deployChecklist', cl.id)">{{ $t('common.delete') }}</button>
              </td>
            </tr><tr v-if="!deployChecklists.length"><td colspan="5" class="empty-cell">{{ $t('project.deploychecklist.empty') }}</td></tr></tbody>
          </table>
        </div>

        <!-- 回滚方案 -->
        <div v-if="activeTab === 'rollbackplans'" class="detail-section">
          <div class="section-header"><button class="btn btn-primary btn-sm" @click="openModal('rollbackPlan')">+ {{ $t('project.rollback.add') }}</button></div>
          <table class="table"><thead><tr><th>{{ $t('project.rollback.relatedDeployment') }}</th><th>{{ $t('project.rollback.triggerCondition') }}</th><th>{{ $t('project.rollback.estimatedDuration') }}</th><th>{{ $t('project.common.responsible') }}</th></tr></thead>
            <tbody><tr v-for="rp in rollbackPlansData" :key="rp.id">
              <td>{{ rp.deploymentId || '-' }}</td><td>{{ rp.triggerCondition || '-' }}</td>
              <td>{{ rp.estimatedDuration || '-' }}</td><td>{{ rp.responsibleId || '-' }}</td>
            </tr><tr v-if="!rollbackPlansData.length"><td colspan="4" class="empty-cell">{{ $t('project.rollback.empty') }}</td></tr></tbody>
          </table>
        </div>
      </div>
    </template>

    <!-- 结项与采购 -->
    <template v-if="activeCat === 'closure'">
        <!-- 采购管理 -->
        <div v-if="activeTab === 'procurements'" class="detail-section">
          <div class="section-header"><button class="btn btn-primary btn-sm" @click="openModal('procurement')">+ {{ $t('project.procurement.add') }}</button></div>
          <table class="table"><thead><tr><th>{{ $t('project.procurement.item') }}</th><th>{{ $t('project.procurement.quantity') }}</th><th>{{ $t('project.procurement.unitPrice') }}</th><th>{{ $t('project.procurement.totalAmount') }}</th><th>{{ $t('project.procurement.vendor') }}</th><th>{{ $t('common.status') }}</th><th>{{ $t('common.actions') }}</th></tr></thead>
            <tbody><tr v-for="p in procurements" :key="p.id">
              <td>{{ p.item }}</td><td>{{ p.quantity }}</td><td>{{ p.unitPrice?.toFixed(2) }}</td>
              <td>{{ p.totalAmount?.toFixed(2) }}</td><td>{{ p.vendor || '-' }}</td>
              <td><span class="badge" :class="{ planned: 'badge-default', ordered: 'badge-info', received: 'badge-success' }[p.status] || 'badge-default'">{{ { planned: $t('project.procurement.statusPlanned'), ordered: $t('project.procurement.statusOrdered'), received: $t('project.procurement.statusReceived') }[p.status] || p.status }}</span></td>
              <td>
                <button v-if="p.status === 'planned'" class="btn-ghost btn-xs" @click="updateProcStatus(p, 'ordered')">{{ $t('project.procurement.placeOrder') }}</button>
                <button v-if="p.status === 'ordered'" class="btn-ghost btn-xs" @click="updateProcStatus(p, 'received')">{{ $t('project.procurement.receive') }}</button>
                <button class="btn-ghost btn-xs" @click="handleDelete('procurement', p.id)">{{ $t('common.delete') }}</button>
              </td>
            </tr><tr v-if="!procurements.length"><td colspan="7" class="empty-cell">{{ $t('project.procurement.empty') }}</td></tr></tbody>
          </table>
        </div>

        <!-- 结项管理 -->
        <div v-if="activeTab === 'projectclosure'" class="detail-section">
          <div class="section-header"><button v-perm="'project:close'" class="btn btn-primary btn-sm" @click="openModal('closure')">+ {{ $t('project.closure.add') }}</button></div>
          <table class="table"><thead><tr><th>{{ $t('common.status') }}</th><th>{{ $t('project.closure.applicant') }}</th><th>{{ $t('project.closure.applyTime') }}</th><th>{{ $t('project.closure.approver') }}</th><th>{{ $t('project.closure.approveTime') }}</th><th>{{ $t('project.closure.summaryCol') }}</th><th>{{ $t('common.actions') }}</th></tr></thead>
            <tbody><tr v-for="cl in closures" :key="cl.id">
              <td><span class="badge" :class="{ draft: 'badge-default', submitted: 'badge-warning', approved: 'badge-success' }[cl.status] || 'badge-default'">{{ { draft: $t('project.closure.statusDraft'), submitted: $t('project.closure.statusSubmitted'), approved: $t('project.closure.statusApproved') }[cl.status] || cl.status }}</span></td>
              <td>{{ cl.requestedBy || '-' }}</td><td>{{ cl.requestedAt || '-' }}</td>
              <td>{{ cl.approvedBy || '-' }}</td><td>{{ cl.approvedAt || '-' }}</td>
              <td>{{ cl.summaryReport?.slice(0, 30) || '-' }}{{ cl.summaryReport?.length > 30 ? '...' : '' }}</td>
              <td>
                <button v-if="cl.status === 'submitted'" class="btn-ghost btn-xs" @click="approveClosure(cl)">{{ $t('project.closure.approvePass') }}</button>
              </td>
            </tr><tr v-if="!closures.length"><td colspan="7" class="empty-cell">{{ $t('project.closure.empty') }}</td></tr></tbody>
          </table>
        </div>
    </template>

    <!-- ============================================================ -->
    <!-- GENERIC MODAL -->
    <!-- ============================================================ -->
    <div v-if="showModal" class="modal-overlay" @click.self="showModal = false">
      <div class="modal">
        <div class="modal-header"><h2>{{ modalTitle }}</h2><button class="btn-ghost" @click="showModal = false">✕</button></div>
        <div class="modal-body">
          <!-- PL2: 验收有条件通过 - 条件录入 -->
          <template v-if="conditionalPassAcceptance">
            <div v-for="(c, idx) in conditionalPassConditions" :key="idx" style="border:1px solid var(--border-primary);padding:12px;margin-bottom:8px;border-radius:6px;">
              <div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:8px;">
                <span style="font-weight:500;">{{ $t('project.acceptance.conditionIndex', { index: idx + 1 }) }}</span>
                <button v-if="conditionalPassConditions.length > 1" class="btn-ghost btn-xs" style="color:var(--danger);" @click="removeConditionalCondition(idx)">✕</button>
              </div>
              <div class="form-group">
                <label>{{ $t('project.common.description') }} *</label>
                <textarea class="form-input" v-model="c.description" rows="2"></textarea>
              </div>
              <div style="display:grid;grid-template-columns:1fr 1fr;gap:8px;">
                <div class="form-group">
                  <label>{{ $t('project.common.assignee') }} *</label>
                  <input class="form-input" type="text" v-model="c.ownerId" />
                </div>
                <div class="form-group">
                  <label>{{ $t('project.common.dueDate') }}</label>
                  <input class="form-input" type="date" v-model="c.dueDate" />
                </div>
              </div>
            </div>
            <button class="btn-ghost btn-sm" @click="addConditionalCondition" style="margin-top:8px;">+ {{ $t('project.acceptance.addCondition') }}</button>
          </template>
          <div class="form-group" v-else v-for="f in modalFields" :key="f.key">
            <label>{{ f.label }}{{ f.required ? ' *' : '' }}</label>
            <input v-if="f.type==='text'||f.type==='number'||f.type==='date'||f.type==='datetime-local'" class="form-input" :type="f.type" v-model="modalForm[f.key]" />
            <textarea v-else-if="f.type==='textarea'" class="form-input" v-model="modalForm[f.key]" rows="3"></textarea>
            <select v-else-if="f.type==='select'" class="form-input" v-model="modalForm[f.key]">
              <option value="">-- {{ $t('common.pleaseSelect') }} --</option>
              <option v-for="o in f.options" :key="o.value" :value="o.value">{{ o.label }}</option>
            </select>
          </div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-ghost" @click="showModal = false">{{ $t('common.cancel') }}</button>
          <button v-if="conditionalPassAcceptance" class="btn btn-primary" @click="submitConditionalPass">{{ $t('common.confirm') }}</button>
          <button v-else class="btn btn-primary" @click="handleModalSave">{{ $t('common.save') }}</button>
        </div>
      </div>
    </div>

    <!-- #20 累计实际成本手工维护 -->
    <div v-if="showCostModal" class="modal-overlay" @click.self="showCostModal = false">
      <div class="modal" style="max-width:420px">
        <div class="modal-header"><h2>{{ $t('project.overview.costModalTitle') }}</h2><button class="btn-ghost" @click="showCostModal = false">✕</button></div>
        <div class="modal-body">
          <div class="form-group">
            <label>{{ $t('project.overview.actualCost') }} (¥)</label>
            <input class="form-input" type="number" min="0" step="0.01" v-model="costInput" />
            <p class="text-dim" style="font-size:12px;margin-top:6px">{{ $t('project.overview.costHint') }}</p>
          </div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-ghost" @click="showCostModal = false">{{ $t('common.cancel') }}</button>
          <button class="btn btn-primary" @click="saveCost">{{ $t('common.save') }}</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useDataStore } from '@/stores/data'
import { api } from '@/stores/app'
import ProjectGanttPanel from './ProjectGanttPanel.vue'
import AIResultPanel from '@/components/common/AIResultPanel.vue'
import { useToast } from '@/composables/useToast'
import { normalizeEVM, evmRatioClass, fmtEvmIndex, evmIndexClass, parseCostInput } from '@/utils/evm'
import { taskUpdatePayload } from '@/utils/tasks'

const route = useRoute()
const { t } = useI18n()
const store = useDataStore()
const toast = useToast()
const loading = ref(false)
const project = ref(null)

// ── Category & Tab State ──
const activeCat = ref('overview')
const activeTab = ref('overview')

const categories = computed(() => [
  { key: 'overview', label: t('project.cat.overview') },
  { key: 'planning', label: t('project.cat.planning') },
  { key: 'riskchange', label: t('project.cat.riskchange') },
  { key: 'communication', label: t('project.cat.communication') },
  { key: 'reports', label: t('project.cat.reports') },
  { key: 'finance', label: t('project.cat.finance') },
  { key: 'quality', label: t('project.cat.quality') },
  { key: 'delivery', label: t('project.cat.delivery') },
  { key: 'closure', label: t('project.cat.closure') },
])

const tabMap = computed(() => ({
  overview: [{ key: 'overview', label: t('project.tabs.overview') }],
  planning: [
    { key: 'milestones', label: t('project.tabs.milestones') },
    { key: 'tasks', label: t('project.tabs.tasks') },
    { key: 'wbs', label: t('project.tabs.wbs') },
    { key: 'taskdeps', label: t('project.tabs.taskdeps') },
    { key: 'gantt', label: t('project.tabs.gantt') },
    { key: 'charter', label: t('project.tabs.charter') },
    { key: 'deliverables', label: t('project.tabs.deliverables') },
    { key: 'documents', label: t('project.tabs.documents') },
  ],
  riskchange: [
    { key: 'risks', label: t('project.tabs.risks') },
    { key: 'issues', label: t('project.tabs.issues') },
    { key: 'changeccb', label: t('project.tabs.changeccb') },
  ],
  communication: [
    { key: 'meetings', label: t('project.tabs.meetings') },
    { key: 'actions', label: t('project.tabs.actions') },
    { key: 'commplans', label: t('project.tabs.commplans') },
    { key: 'commrecords', label: t('project.tabs.commrecords') },
  ],
  reports: [
    { key: 'weekly', label: t('project.tabs.weekly') },
    { key: 'monthly', label: t('project.tabs.monthly') },
    { key: 'lessons', label: t('project.tabs.lessons') },
  ],
  finance: [
    { key: 'evm', label: t('project.tabs.evm') },
  ],
  quality: [
    { key: 'stagegates', label: t('project.tabs.stagegates') },
    { key: 'qmetrics', label: t('project.tabs.qmetrics') },
  ],
  delivery: [
    { key: 'members', label: t('project.tabs.members') },
    { key: 'requirements', label: t('project.tabs.requirements') },
    { key: 'testcases', label: t('project.tabs.testcases') },
    { key: 'testplans', label: t('project.tabs.testplans') },
    { key: 'testenvs', label: t('project.tabs.testenvs') },
    { key: 'testreports', label: t('project.tabs.testreports') },
    { key: 'bugs', label: t('project.tabs.bugs') },
    { key: 'deployments', label: t('project.tabs.deployments') },
    { key: 'deploychecklists', label: t('project.tabs.deploychecklists') },
    { key: 'rollbackplans', label: t('project.tabs.rollbackplans') },
    { key: 'training', label: t('project.tabs.training') },
    { key: 'acceptances', label: t('project.tabs.acceptances') },
    { key: 'transfer', label: t('project.tabs.transfer') },
  ],
  closure: [
    { key: 'procurements', label: t('project.tabs.procurements') },
    { key: 'projectclosure', label: t('project.tabs.projectclosure') },
  ],
}))

const currentTabs = computed(() => tabMap.value[activeCat.value] || [])

// ── Data Arrays ──
const milestones = ref([])
const tasks = ref([])
const risks = ref([])
const issues = ref([])
const deliverables = ref([])
const documents = ref([])
const changes = ref([])
const meetings = ref([])
const actionItems = ref([])
const actionStats = ref(null)
const commPlans = ref([])
const commRecords = ref([])
const weeklyReports = ref([])
const monthlyReports = ref([])
const lessons = ref([])
const evmData = ref(null)
const stageGates = ref([])
const qMetrics = ref([])
const ccbRecords = ref([])
const impactData = ref(null)
const ccbVisible = ref(null)
const impactVisible = ref(null)
const wbsNodes = ref([])
const taskDeps = ref([])
const charterData = ref(null)
const charterLoading = ref(false)
const wbsExpanded = ref({})
// 增量4：交付与验收
const members = ref([])
const testCases = ref([])
const bugs = ref([])
const deployments = ref([])
const trainings = ref([])
const acceptances = ref([])
// 增量5：需求管理/测试增强/部署深化/结项/工时/采购
const projectRequirements = ref([])
const reqBaselines = ref([])
const traceMatrix = ref({ requirements: [], links: [] })
const testPlans = ref([])
const testEnvironments = ref([])
const testReports = ref([])
const deployChecklists = ref([])
const rollbackPlansData = ref([])
const procurements = ref([])
const closures = ref([])
// 增量6：项目空间/交付物移交/关键路径
const deliverableTransfers = ref([])
const projectSpace = ref(null)

const taskColumns = computed(() => [
  { status: 'todo', label: t('project.task.colTodo') },
  { status: 'in_progress', label: t('project.task.colInProgress') },
  { status: 'completed', label: t('project.task.colDone') },
])

// ── Quick Stats ──
const quickStats = computed(() => [
  { label: t('project.overview.statMilestones'), value: milestones.value.length },
  { label: t('project.overview.statTasks'), value: tasks.value.length },
  { label: t('project.overview.statRisks'), value: risks.value.filter(r => r.status !== 'closed').length },
  { label: t('project.overview.statIssues'), value: issues.value.filter(i => i.status !== 'closed').length },
  { label: t('project.overview.statDeliverables'), value: deliverables.value.length },
  { label: t('project.overview.statChanges'), value: changes.value.filter(c => c.status !== 'closed').length },
])

// ── Label helpers ──
const L = {
  status: s => ({ draft: t('project.status_draft'), pending_initiation: t('project.status_pending_initiation'), initiation_rejected: t('project.status_initiation_rejected'), initiated: t('project.status_initiated'), planning: t('project.status_planning'), in_progress: t('project.status_in_progress'), accepting: t('project.status_accepting'), closing: t('project.status_closing'), closed: t('project.status_closed'), on_hold: t('project.status_on_hold'), canceled: t('project.status_canceled'), completed: t('project.status_completed'), suspended: t('project.status_suspended'), cancelled: t('project.status_cancelled') }[s] || s),
  statusBadge: s => ({ draft: 'badge-default', pending_initiation: 'badge-warning', initiation_rejected: 'badge-danger', initiated: 'badge-default', planning: 'badge-info', in_progress: 'badge-info', accepting: 'badge-warning', closing: 'badge-warning', closed: 'badge-success', on_hold: 'badge-warning', canceled: 'badge-danger', completed: 'badge-success', suspended: 'badge-warning', cancelled: 'badge-danger' }[s] || 'badge-default'),
  type: ty => ({ software: t('project.type_software'), implementation: t('project.type_implementation'), consulting: t('project.type_consulting'), integration: t('project.type_integration'), outsourcing: t('project.type_outsourcing') }[ty] || ty || '-'),
  milestoneStatus: s => ({ pending: t('project.milestone.statusPending'), in_progress: t('project.milestone.statusInProgress'), completed: t('project.milestone.statusCompleted'), delayed: t('project.milestone.statusDelayed') }[s] || s),
  priority: p => ({ high: t('project.priority_high'), medium: t('project.priority_medium'), low: t('project.priority_low') }[p] || p),
  priorityBadge: p => ({ high: 'badge-danger', medium: 'badge-warning', low: 'badge-default' }[p] || 'badge-default'),
  risk: r => ({ high: t('project.risk.high'), medium: t('project.risk.medium'), low: t('project.risk.low') }[r] || r),
  riskBadge: r => ({ high: 'badge-danger', medium: 'badge-warning', low: 'badge-success' }[r] || 'badge-default'),
  delivStatus: s => ({ pending: t('project.deliverable.statusPending'), in_progress: t('project.deliverable.statusInProgress'), delivered: t('project.deliverable.statusDelivered'), accepted: t('project.deliverable.statusAccepted') }[s] || s),
  delivStatusBadge: s => ({ pending: 'badge-default', in_progress: 'badge-info', delivered: 'badge-warning', accepted: 'badge-success' }[s] || 'badge-default'),
  severity: s => ({ critical: t('project.issue.sevCritical'), major: t('project.issue.sevMajor'), minor: t('project.issue.sevMinor') }[s] || s),
  severityBadge: s => ({ critical: 'badge-danger', major: 'badge-warning', minor: 'badge-default' }[s] || 'badge-default'),
  issueStatus: s => ({ open: t('project.issue.statusOpen'), in_progress: t('project.issue.statusInProgress'), closed: t('project.issue.statusClosed') }[s] || s),
  changeStatus: s => ({ draft: t('project.change.statusDraft'), pending_ccb: t('project.change.statusPendingCcb'), approved: t('project.change.statusApproved'), rejected: t('project.change.statusRejected'), implemented: t('project.change.statusImplemented'), closed: t('project.change.statusClosed') }[s] || s),
  changeStatusBadge: s => ({ draft: 'badge-default', pending_ccb: 'badge-warning', approved: 'badge-info', rejected: 'badge-danger', implemented: 'badge-success', closed: 'badge-default' }[s] || 'badge-default'),
  meetingType: mt => ({ daily_standup: t('project.meeting.typeDailyStandup'), weekly_review: t('project.meeting.typeWeeklyReview'), monthly_review: t('project.meeting.typeMonthlyReview'), milestone_review: t('project.meeting.typeMilestoneReview'), req_review: t('project.meeting.typeReqReview'), design_review: t('project.meeting.typeDesignReview'), ccb: t('project.meeting.typeCcb'), risk_review: t('project.meeting.typeRiskReview'), retrospective: t('project.meeting.typeRetrospective'), client_comm: t('project.meeting.typeClientComm') }[mt] || mt),
  meetingStatus: s => ({ scheduled: t('project.meeting.statusScheduled'), in_progress: t('project.meeting.statusInProgress'), completed: t('project.meeting.statusCompleted'), cancelled: t('project.meeting.statusCancelled') }[s] || s),
  actionStatus: s => ({ pending: t('project.actionItem.pending'), in_progress: t('project.actionItem.inProgress'), completed: t('project.actionItem.completed'), cancelled: t('project.actionItem.cancelled') }[s] || s),
  freq: f => ({ daily: t('project.comm.freqDaily'), weekly: t('project.comm.freqWeekly'), biweekly: t('project.comm.freqBiweekly'), monthly: t('project.comm.freqMonthly'), quarterly: t('project.comm.freqQuarterly'), as_needed: t('project.comm.freqAsNeeded') }[f] || f),
  method: m => ({ email: t('project.comm.methodEmail'), meeting: t('project.comm.methodMeeting'), phone: t('project.comm.methodPhone'), wechat: t('project.comm.methodWechat'), report: t('project.comm.methodReport'), portal: t('project.comm.methodPortal') }[m] || m),
  reportStatus: s => ({ draft: t('project.report.statusDraft'), submitted: t('project.report.statusSubmitted'), approved: t('project.report.statusApproved'), rejected: t('project.report.statusRejected') }[s] || s),
  ccbVote: v => ({ approve: t('project.ccb.voteApprove'), reject: t('project.ccb.voteReject'), abstain: t('project.ccb.voteAbstain') }[v] || v),
  impact: i => ({ none: t('project.impact.none'), low: t('project.impact.low'), medium: t('project.impact.medium'), high: t('project.impact.high'), critical: t('project.impact.critical') }[i] || i),
  impactBadge: i => ({ none:'badge-default',low:'badge-success',medium:'badge-warning',high:'badge-danger',critical:'badge-danger' }[i]||'badge-default'),
  gateType: gt => ({ init_gate: t('project.quality.gateTypeInit'), design_gate: t('project.quality.gateTypeDesign'), dev_gate: t('project.quality.gateTypeDev'), test_gate: t('project.quality.gateTypeTest'), deploy_gate: t('project.quality.gateTypeDeploy'), close_gate: t('project.quality.gateTypeClose') }[gt] || gt),
  gateStatus: s => ({ pending: t('project.quality.gateStatusPending'), qa_review: t('project.quality.gateStatusQaReview'), pm_review: t('project.quality.gateStatusPmReview'), passed: t('project.quality.gateStatusPassed'), failed: t('project.quality.gateStatusFailed') }[s] || s),
}

// 卡死缺陷修复：模板以裸函数名调用 badge/label 助手，但上方仅定义在 L 对象内，
// 渲染时抛 "xxx is not a function" 导致整页空白。统一暴露为顶层绑定（script setup 自动注册到模板）。
const statusLabel = L.status
const statusBadge = L.statusBadge
const typeLabel = L.type
const milestoneStatusLabel = L.milestoneStatus
const priorityLabel = L.priority
const priorityBadge = L.priorityBadge
const riskLabel = L.risk
const riskBadge = L.riskBadge
const delivStatusLabel = L.delivStatus
const delivStatusBadge = L.delivStatusBadge
const severityLabel = L.severity
const severityBadge = L.severityBadge
const issueStatusLabel = L.issueStatus
const changeStatusLabel = L.changeStatus
const changeStatusBadge = L.changeStatusBadge
const meetingTypeLabel = L.meetingType
const meetingStatusLabel = L.meetingStatus
const actionStatusLabel = L.actionStatus
const freqLabel = L.freq
const methodLabel = L.method
const reportStatusLabel = L.reportStatus
const ccbVoteLabel = L.ccbVote
const impactLabel = L.impact
const impactBadge = L.impactBadge
const gateTypeLabel = L.gateType
const gateStatusLabel = L.gateStatus

// ── Generic Modal ──
const showModal = ref(false)
const modalTitle = ref('')
const modalFields = ref([])
const modalForm = ref({})
const modalType = ref('')
const modalParentId = ref(null)
const modalSaveAction = ref(null)

function openModal(type, parentId = null) {
  modalType.value = type
  modalParentId.value = parentId
  modalForm.value = {}
  const configs = {
    milestone: { title: t('project.milestone.add'), fields: [
      { key: 'name', label: t('common.name'), type: 'text', required: true },
      { key: 'plannedDate', label: t('project.common.plannedDate'), type: 'date' },
      { key: 'actualDate', label: t('project.common.actualDate'), type: 'date' },
      { key: 'deliverable', label: t('project.milestone.deliverableField'), type: 'text' },
    ], save: () => api.post(`/projects/${pid()}/milestones`, modalForm.value) },
    task: { title: t('project.task.add'), fields: [
      { key: 'title', label: t('project.task.name'), type: 'text', required: true },
      { key: 'status', label: t('common.status'), type: 'select', options: [{v:'todo',l:t('project.task.colTodo')},{v:'in_progress',l:t('project.task.colInProgress')},{v:'completed',l:t('project.task.colDone')}] },
      { key: 'priority', label: t('project.priority'), type: 'select', options: [{v:'high',l:t('project.priority_high')},{v:'medium',l:t('project.priority_medium')},{v:'low',l:t('project.priority_low')}] },
      { key: 'assigneeId', label: t('project.common.assignee'), type: 'text' },
      { key: 'startDate', label: t('project.startDate'), type: 'date' },
      { key: 'dueDate', label: t('project.common.dueDate'), type: 'date' },
      { key: 'plannedHours', label: t('project.task.plannedHours'), type: 'number' },
      { key: 'actualHours', label: t('project.task.actualHours'), type: 'number' },
      { key: 'description', label: t('project.common.description'), type: 'textarea' },
    ], save: () => store.createProjectTask(pid(), modalForm.value) },
    risk: { title: t('project.risk.add'), fields: [
      { key: 'title', label: t('project.risk.titleField'), type: 'text', required: true },
      { key: 'description', label: t('project.risk.descField'), type: 'textarea' },
      { key: 'probability', label: t('project.risk.probability'), type: 'select', options: [{v:'low',l:t('project.risk.low')},{v:'medium',l:t('project.risk.medium')},{v:'high',l:t('project.risk.high')}] },
      { key: 'impact', label: t('project.risk.impact'), type: 'select', options: [{v:'low',l:t('project.risk.low')},{v:'medium',l:t('project.risk.medium')},{v:'high',l:t('project.risk.high')}] },
      { key: 'responsePlan', label: t('project.risk.mitigation'), type: 'textarea' },
    ], save: () => store.createProjectRisk(pid(), modalForm.value) },
    issue: { title: t('project.issue.add'), fields: [
      { key: 'title', label: t('project.common.title'), type: 'text', required: true },
      { key: 'severity', label: t('project.issue.severity'), type: 'select', options: [{v:'minor',l:t('project.issue.sevMinor')},{v:'major',l:t('project.issue.sevMajor')},{v:'critical',l:t('project.issue.sevCritical')}] },
      { key: 'assignee', label: t('project.common.assignee'), type: 'text' },
      { key: 'dueDate', label: t('project.common.dueDate'), type: 'date' },
      { key: 'description', label: t('project.common.description'), type: 'textarea' },
    ], save: () => api.post(`/projects/${pid()}/issues`, modalForm.value) },
    deliverable: { title: t('project.deliverable.add'), fields: [
      { key: 'name', label: t('common.name'), type: 'text', required: true },
      { key: 'deliverableType', label: t('project.common.type'), type: 'text' },
      { key: 'plannedDate', label: t('project.deliverable.plannedDate'), type: 'date' },
    ], save: () => api.post(`/projects/${pid()}/deliverables`, modalForm.value) },
    document: { title: t('project.doc.upload'), fields: [
      { key: 'name', label: t('project.doc.name'), type: 'text', required: true },
      { key: 'docType', label: t('project.common.type'), type: 'text' },
      { key: 'version', label: t('common.version'), type: 'number' },
    ], save: () => api.post(`/projects/${pid()}/documents`, modalForm.value) },
    change: { title: t('project.change.add'), fields: [
      { key: 'title', label: t('project.change.titleField'), type: 'text', required: true },
      { key: 'changeType', label: t('project.change.category'), type: 'select', options: [{v:'standard',l:t('project.change.typeStandard')},{v:'normal',l:t('project.change.typeNormal')},{v:'emergency',l:t('project.change.typeEmergency')}] },
      { key: 'description', label: t('project.common.description'), type: 'textarea' },
    ], save: () => api.post(`/projects/${pid()}/changes`, modalForm.value) },
    meeting: { title: t('project.meeting.add'), fields: [
      { key: 'subject', label: t('project.meeting.subjectField'), type: 'text', required: true },
      { key: 'meetingType', label: t('project.common.type'), type: 'select', options: [{v:'daily_standup',l:t('project.meeting.typeDailyStandup')},{v:'weekly_review',l:t('project.meeting.typeWeeklyReview')},{v:'monthly_review',l:t('project.meeting.typeMonthlyReview')},{v:'milestone_review',l:t('project.meeting.typeMilestoneReview')},{v:'req_review',l:t('project.meeting.typeReqReview')},{v:'design_review',l:t('project.meeting.typeDesignReview')},{v:'ccb',l:t('project.meeting.typeCcb')},{v:'risk_review',l:t('project.meeting.typeRiskReview')},{v:'retrospective',l:t('project.meeting.typeRetrospective')},{v:'client_comm',l:t('project.meeting.typeClientComm')}] },
      { key: 'startTime', label: t('project.meeting.startTime'), type: 'datetime-local' },
      { key: 'location', label: t('project.meeting.locationField'), type: 'text' },
      { key: 'agenda', label: t('project.meeting.agenda'), type: 'textarea' },
    ], save: () => store.createMeeting(pid(), modalForm.value) },
    actionItem: { title: t('project.actionItem.add'), fields: [
      { key: 'content', label: t('project.actionItem.contentField'), type: 'text', required: true },
      { key: 'assignee', label: t('project.common.assignee'), type: 'text' },
      { key: 'dueDate', label: t('project.common.dueDate'), type: 'date' },
      { key: 'priority', label: t('project.priority'), type: 'select', options: [{v:'high',l:t('project.priority_high')},{v:'medium',l:t('project.priority_medium')},{v:'low',l:t('project.priority_low')}] },
    ], save: () => store.createActionItem(parentId || '0', modalForm.value) },
    commPlan: { title: t('project.comm.addPlan'), fields: [
      { key: 'stakeholder', label: t('project.comm.stakeholder'), type: 'text', required: true },
      { key: 'frequency', label: t('project.comm.frequency'), type: 'select', options: [{v:'daily',l:t('project.comm.freqDaily')},{v:'weekly',l:t('project.comm.freqWeekly')},{v:'biweekly',l:t('project.comm.freqBiweekly')},{v:'monthly',l:t('project.comm.freqMonthly')},{v:'quarterly',l:t('project.comm.freqQuarterly')},{v:'as_needed',l:t('project.comm.freqAsNeeded')}] },
      { key: 'method', label: t('project.comm.method'), type: 'select', options: [{v:'email',l:t('project.comm.methodEmail')},{v:'meeting',l:t('project.comm.methodMeeting')},{v:'phone',l:t('project.comm.methodPhone')},{v:'wechat',l:t('project.comm.methodWechat')},{v:'report',l:t('project.comm.methodReport')},{v:'portal',l:t('project.comm.methodPortal')}] },
      { key: 'owner', label: t('project.common.owner'), type: 'text' },
    ], save: () => store.createCommunicationPlan(pid(), modalForm.value) },
    commRecord: { title: t('project.comm.addRecord'), fields: [
      { key: 'participant', label: t('project.comm.participantField'), type: 'text', required: true },
      { key: 'method', label: t('project.comm.method'), type: 'select', options: [{v:'email',l:t('project.comm.methodEmail')},{v:'meeting',l:t('project.comm.methodMeeting')},{v:'phone',l:t('project.comm.methodPhone')},{v:'wechat',l:t('project.comm.methodWechat')}] },
      { key: 'commTime', label: t('project.comm.commTime'), type: 'datetime-local' },
      { key: 'summary', label: t('project.comm.summary'), type: 'textarea' },
    ], save: () => store.createCommunicationRecord(pid(), modalForm.value) },
    weeklyReport: { title: t('project.report.createWeekly'), fields: [
      { key: 'reportPeriod', label: t('project.report.periodWeekly'), type: 'text', required: true },
      { key: 'summary', label: t('project.report.weeklySummary'), type: 'textarea' },
      { key: 'nextWeekPlan', label: t('project.report.nextWeekPlan'), type: 'textarea' },
    ], save: () => store.createWeeklyReport(pid(), modalForm.value) },
    monthlyReport: { title: t('project.report.createMonthly'), fields: [
      { key: 'reportPeriod', label: t('project.report.periodMonthly'), type: 'text', required: true },
      { key: 'executiveSummary', label: t('project.report.monthlySummary'), type: 'textarea' },
      { key: 'nextMonthPlan', label: t('project.report.nextMonthPlan'), type: 'textarea' },
    ], save: () => store.createMonthlyReport(pid(), modalForm.value) },
    lesson: { title: t('project.report.recordLesson'), fields: [
      { key: 'title', label: t('project.report.lessonTitle'), type: 'text', required: true },
      { key: 'category', label: t('project.report.lessonCategory'), type: 'text' },
      { key: 'impact', label: t('project.report.lessonImpact'), type: 'select', options: [{v:'positive',l:t('project.report.positive')},{v:'negative',l:t('project.report.negative')}] },
      { key: 'description', label: t('project.report.lessonDesc'), type: 'textarea' },
    ], save: () => store.createLessonsLearned(pid(), modalForm.value) },
    stageGate: { title: t('project.quality.gateCheck'), fields: [
      { key: 'gateName', label: t('project.quality.gateName'), type: 'text', required: true },
      { key: 'gateType', label: t('project.quality.gateType'), type: 'select', options: [{v:'init_gate',l:t('project.quality.gateTypeInit')},{v:'design_gate',l:t('project.quality.gateTypeDesign')},{v:'dev_gate',l:t('project.quality.gateTypeDev')},{v:'test_gate',l:t('project.quality.gateTypeTest')},{v:'deploy_gate',l:t('project.quality.gateTypeDeploy')},{v:'close_gate',l:t('project.quality.gateTypeClose')}] },
    ], save: () => store.createStageGateCheck(pid(), modalForm.value) },
    qMetric: { title: t('project.quality.metricModalTitle'), fields: [
      { key: 'metricName', label: t('project.quality.metricNameField'), type: 'text', required: true },
      { key: 'targetValue', label: t('project.quality.targetValue'), type: 'number' },
      { key: 'actualValue', label: t('project.quality.actualValue'), type: 'number' },
      { key: 'recordDate', label: t('project.quality.recordDate'), type: 'date' },
    ], save: () => store.createQualityMetric(pid(), modalForm.value) },
    ccb: { title: t('project.ccb.review'), fields: [
      { key: 'memberName', label: t('project.ccb.member'), type: 'text', required: true },
      { key: 'vote', label: t('project.ccb.vote'), type: 'select', options: [{v:'approve',l:t('project.ccb.voteApprove')},{v:'reject',l:t('project.ccb.voteReject')},{v:'abstain',l:t('project.ccb.voteAbstain')}] },
      { key: 'comment', label: t('project.ccb.comment'), type: 'textarea' },
    ], save: () => store.createCCBRecord(parentId, modalForm.value) },
    impact: { title: t('project.change.impactAnalysis'), fields: [
      { key: 'scopeImpact', label: t('project.impact.scopeImpact'), type: 'select', options: [{v:'none',l:t('project.impact.none')},{v:'low',l:t('project.impact.low')},{v:'medium',l:t('project.impact.medium')},{v:'high',l:t('project.impact.high')},{v:'critical',l:t('project.impact.critical')}] },
      { key: 'scheduleImpact', label: t('project.impact.scheduleImpact'), type: 'select', options: [{v:'none',l:t('project.impact.none')},{v:'low',l:t('project.impact.low')},{v:'medium',l:t('project.impact.medium')},{v:'high',l:t('project.impact.high')},{v:'critical',l:t('project.impact.critical')}] },
      { key: 'costImpact', label: t('project.impact.costImpact'), type: 'select', options: [{v:'none',l:t('project.impact.none')},{v:'low',l:t('project.impact.low')},{v:'medium',l:t('project.impact.medium')},{v:'high',l:t('project.impact.high')},{v:'critical',l:t('project.impact.critical')}] },
      { key: 'qualityImpact', label: t('project.impact.qualityImpact'), type: 'select', options: [{v:'none',l:t('project.impact.none')},{v:'low',l:t('project.impact.low')},{v:'medium',l:t('project.impact.medium')},{v:'high',l:t('project.impact.high')},{v:'critical',l:t('project.impact.critical')}] },
      { key: 'riskImpact', label: t('project.impact.riskImpact'), type: 'select', options: [{v:'none',l:t('project.impact.none')},{v:'low',l:t('project.impact.low')},{v:'medium',l:t('project.impact.medium')},{v:'high',l:t('project.impact.high')},{v:'critical',l:t('project.impact.critical')}] },
    ], save: () => {
      if (impactData.value?.changeId === parentId) return store.updateChangeImpactAnalysis(impactData.value.id, modalForm.value)
      return store.createChangeImpactAnalysis(parentId, modalForm.value)
    }},
    // ── 增量4：交付与验收 ──
    member: { title: t('project.member.modalTitle'), fields: [
      { key: 'userId', label: t('project.member.memberId'), type: 'text', required: true },
      { key: 'userName', label: t('project.member.name'), type: 'text' },
      { key: 'role', label: t('project.member.roleField'), type: 'text' },
      { key: 'responsibility', label: t('project.member.responsibilityField'), type: 'text' },
      { key: 'allocationPct', label: t('project.member.allocationPct'), type: 'number' },
      { key: 'joinDate', label: t('project.member.joinDate'), type: 'date' },
    ], save: () => api.post(`/projects/${pid()}/members`, modalForm.value) },
    testCase: { title: t('project.testcase.modalTitle'), fields: [
      { key: 'title', label: t('project.testcase.titleField'), type: 'text', required: true },
      { key: 'module', label: t('project.testcase.moduleField'), type: 'text' },
      { key: 'testType', label: t('project.testcase.testType'), type: 'select', options: [{v:'functional',l:t('project.testcase.typeFunctional')},{v:'interface',l:t('project.testcase.typeInterface')},{v:'performance',l:t('project.testcase.typePerformance')},{v:'security',l:t('project.testcase.typeSecurity')},{v:'compatibility',l:t('project.testcase.typeCompatibility')},{v:'regression',l:t('project.testcase.typeRegression')}] },
      { key: 'priority', label: t('project.priority'), type: 'select', options: [{v:'high',l:t('project.priority_high')},{v:'medium',l:t('project.priority_medium')},{v:'low',l:t('project.priority_low')}] },
      { key: 'preconditions', label: t('project.testcase.preconditions'), type: 'textarea' },
      { key: 'steps', label: t('project.testcase.steps'), type: 'textarea' },
      { key: 'expectedResult', label: t('project.testcase.expectedResult'), type: 'textarea' },
    ], save: () => api.post(`/projects/${pid()}/test-cases`, modalForm.value) },
    bug: { title: t('project.bug.add'), fields: [
      { key: 'title', label: t('project.bug.titleField'), type: 'text', required: true },
      { key: 'severity', label: t('project.bug.severityField'), type: 'select', options: [{v:'fatal',l:t('project.bug.sevFatal')},{v:'critical',l:t('project.bug.sevCritical')},{v:'major',l:t('project.bug.sevMajor')},{v:'minor',l:t('project.bug.sevMinor')}] },
      { key: 'bugType', label: t('project.bug.bugType'), type: 'select', options: [{v:'functional',l:t('project.bug.bugTypeFunctional')},{v:'performance',l:t('project.bug.bugTypePerformance')},{v:'security',l:t('project.bug.bugTypeSecurity')},{v:'interface',l:t('project.bug.bugTypeInterface')},{v:'data',l:t('project.bug.bugTypeData')},{v:'ui',l:t('project.bug.bugTypeUi')},{v:'other',l:t('project.bug.bugTypeOther')}] },
      { key: 'stepsToReproduce', label: t('project.bug.stepsToReproduce'), type: 'textarea' },
      { key: 'assigneeName', label: t('project.bug.assigneeName'), type: 'text' },
    ], save: () => api.post(`/projects/${pid()}/bugs`, modalForm.value) },
    deployment: { title: t('project.deployment.add'), fields: [
      { key: 'version', label: t('project.deployment.versionField'), type: 'text', required: true },
      { key: 'environment', label: t('project.common.environment'), type: 'select', options: [{v:'development',l:t('project.deployment.envDevelopment')},{v:'testing',l:t('project.deployment.envTesting')},{v:'staging',l:t('project.deployment.envStaging')},{v:'production',l:t('project.deployment.envProduction')}] },
      { key: 'deploymentDate', label: t('project.deployment.deploymentDate'), type: 'date' },
      { key: 'deployedBy', label: t('project.deployment.deployedBy'), type: 'text' },
      { key: 'status', label: t('project.deployment.statusField'), type: 'select', options: [{v:'planned',l:t('project.deployment.statusPlanned')},{v:'deploying',l:t('project.deployment.statusDeploying')},{v:'completed',l:t('project.deployment.statusCompleted')},{v:'failed',l:t('project.deployment.statusFailed')},{v:'rolled_back',l:t('project.deployment.statusRolledBack')}] },
      { key: 'result', label: t('project.deployment.resultDesc'), type: 'textarea' },
    ], save: () => api.post(`/projects/${pid()}/deployments`, modalForm.value) },
    training: { title: t('project.training.add'), fields: [
      { key: 'title', label: t('project.training.titleField'), type: 'text', required: true },
      { key: 'trainingType', label: t('project.training.trainingType'), type: 'select', options: [{v:'admin',l:t('project.training.typeAdmin')},{v:'business',l:t('project.training.typeBusiness')},{v:'operation',l:t('project.training.typeOperation')},{v:'other',l:t('project.training.typeOther')}] },
      { key: 'trainingDate', label: t('project.training.trainingDate'), type: 'date' },
      { key: 'trainer', label: t('project.training.trainer'), type: 'text' },
      { key: 'participantCount', label: t('project.training.participantCount'), type: 'number' },
      { key: 'passRate', label: t('project.training.passRateField'), type: 'number' },
    ], save: () => api.post(`/projects/${pid()}/training`, modalForm.value) },
    acceptance: { title: t('project.acceptance.add'), fields: [
      { key: 'name', label: t('project.acceptance.nameField'), type: 'text', required: true },
      { key: 'acceptanceType', label: t('project.acceptance.acceptanceType'), type: 'select', options: [{v:'preliminary',l:t('project.acceptance.typePreliminary')},{v:'final',l:t('project.acceptance.typeFinal')},{v:'phase',l:t('project.acceptance.typePhase')},{v:'trial',l:t('project.acceptance.typeTrial')}] },
      { key: 'plannedDate', label: t('project.acceptance.plannedDate'), type: 'date' },
      { key: 'criteria', label: t('project.acceptance.criteria'), type: 'textarea' },
    ], save: () => api.post(`/projects/${pid()}/acceptances`, modalForm.value) },
    // ── 增量5：需求/测试/部署/结项/工时/采购 ──
    projectRequirement: { title: t('project.requirement.add'), fields: [
      { key: 'title', label: t('project.requirement.titleField'), type: 'text', required: true },
      { key: 'type', label: t('project.requirement.typeField'), type: 'select', options: [{v:'feature',l:t('project.requirement.optFeature')},{v:'nonfunc',l:t('project.requirement.optNonfunc')},{v:'constraint',l:t('project.requirement.optConstraint')}] },
      { key: 'priority', label: t('project.priority'), type: 'select', options: [{v:'high',l:t('project.priority_high')},{v:'medium',l:t('project.priority_medium')},{v:'low',l:t('project.priority_low')}] },
      { key: 'source', label: t('project.requirement.sourceField'), type: 'text' },
      { key: 'description', label: t('project.requirement.descriptionField'), type: 'textarea' },
      { key: 'acceptanceCriteria', label: t('project.requirement.acceptanceCriteria'), type: 'textarea' },
    ], save: () => store.createProjectRequirement(pid(), modalForm.value) },
    testPlan: { title: t('project.testplan.add'), fields: [
      { key: 'name', label: t('project.testplan.nameField'), type: 'text', required: true },
      { key: 'scope', label: t('project.testplan.testScope'), type: 'textarea' },
      { key: 'strategy', label: t('project.testplan.testStrategy'), type: 'textarea' },
      { key: 'environment', label: t('project.testplan.environmentField'), type: 'text' },
      { key: 'startDate', label: t('project.startDate'), type: 'date' },
      { key: 'endDate', label: t('project.endDate'), type: 'date' },
    ], save: () => store.createTestPlan(pid(), modalForm.value) },
    testEnv: { title: t('project.testenv.add'), fields: [
      { key: 'name', label: t('project.testenv.nameField'), type: 'text', required: true },
      { key: 'envType', label: t('project.testenv.envType'), type: 'select', options: [{v:'dev',l:t('project.testenv.envDev')},{v:'test',l:t('project.testenv.envTest')},{v:'staging',l:t('project.testenv.envStaging')},{v:'prod',l:t('project.testenv.envProd')}] },
      { key: 'url', label: t('project.testenv.urlField'), type: 'text' },
      { key: 'status', label: t('project.testenv.statusField'), type: 'select', options: [{v:'active',l:t('project.testenv.statusActive')},{v:'inactive',l:t('project.testenv.statusInactive')}] },
    ], save: () => store.createTestEnvironment(pid(), modalForm.value) },
    deployChecklist: { title: t('project.deploychecklist.add'), fields: [
      { key: 'item', label: t('project.deploychecklist.itemField'), type: 'text', required: true },
      { key: 'deploymentId', label: t('project.deploychecklist.deploymentId'), type: 'text' },
    ], save: () => store.createDeployChecklist(pid(), modalForm.value) },
    rollbackPlan: { title: t('project.rollback.add'), fields: [
      { key: 'deploymentId', label: t('project.deploychecklist.deploymentId'), type: 'text' },
      { key: 'triggerCondition', label: t('project.rollback.triggerCondition'), type: 'textarea' },
      { key: 'estimatedDuration', label: t('project.rollback.estimatedDuration'), type: 'text' },
      { key: 'responsibleId', label: t('project.rollback.responsibleId'), type: 'text' },
    ], save: () => store.createRollbackPlan(pid(), modalForm.value) },
    procurement: { title: t('project.procurement.add'), fields: [
      { key: 'item', label: t('project.procurement.itemField'), type: 'text', required: true },
      { key: 'description', label: t('project.common.description'), type: 'textarea' },
      { key: 'quantity', label: t('project.procurement.quantity'), type: 'number' },
      { key: 'unitPrice', label: t('project.procurement.unitPrice'), type: 'number' },
      { key: 'vendor', label: t('project.procurement.vendor'), type: 'text' },
      { key: 'status', label: t('common.status'), type: 'select', options: [{v:'planned',l:t('project.procurement.statusPlanned')},{v:'ordered',l:t('project.procurement.statusOrdered')},{v:'received',l:t('project.procurement.statusReceived')}] },
    ], save: () => store.createProcurement(pid(), modalForm.value) },
    closure: { title: t('project.closure.add'), fields: [
      { key: 'summaryReport', label: t('project.closure.summaryReport'), type: 'textarea', required: true },
      { key: 'lessonsLearnedSummary', label: t('project.closure.lessonsSummary'), type: 'textarea' },
      { key: 'resourceReleasePlan', label: t('project.closure.resourceRelease'), type: 'textarea' },
    ], save: () => store.createProjectClosure(pid(), modalForm.value) },
    // ── 增量6：交付物移交 ──
    deliverableTransfer: { title: t('project.transfer.add'), fields: [
      { key: 'title', label: t('project.transfer.titleField'), type: 'text', required: true },
      { key: 'transferType', label: t('project.transfer.transferType'), type: 'select', options: [{v:'internal',l:t('project.transfer.optInternal')},{v:'external',l:t('project.transfer.optExternal')}] },
      { key: 'fromParty', label: t('project.transfer.fromParty'), type: 'text' },
      { key: 'toParty', label: t('project.transfer.toParty'), type: 'text' },
      { key: 'remark', label: t('project.transfer.remarkField'), type: 'textarea' },
    ], save: () => store.createDeliverableTransfer(pid(), modalForm.value) },
    issueActionItem: { title: t('project.issue.addActionItem'), fields: [
      { key: 'title', label: t('project.common.title'), type: 'text', required: true },
      { key: 'assignedTo', label: t('project.common.assignee'), type: 'text' },
      { key: 'dueDate', label: t('project.common.dueDate'), type: 'date' },
      { key: 'priority', label: t('project.priority'), type: 'select', options: [{v:'high',l:t('project.priority_high')},{v:'medium',l:t('project.priority_medium')},{v:'low',l:t('project.priority_low')}] },
      { key: 'description', label: t('project.common.description'), type: 'textarea' },
    ], save: () => store.createProjectActionItem(pid(), modalForm.value) },
  }
  const cfg = configs[type]
  if (!cfg) return
  modalTitle.value = cfg.title
  modalFields.value = cfg.fields.map(f => ({ ...f, options: (f.options||[]).map(o => ({ value: o.v, label: o.l })) }))
  modalSaveAction.value = cfg.save
  showModal.value = true
}

function pid() { return route.params.id }

// ── #20 累计实际成本手工维护（周增量由后端按快照推导） ──
const showCostModal = ref(false)
const costInput = ref('')
function openCostEdit() { costInput.value = String(project.value?.actualCost ?? 0); showCostModal.value = true }
async function saveCost() {
  const n = parseCostInput(costInput.value)
  if (n == null) { toast.error(t('project.overview.costInvalid')); return }
  try {
    await store.updateProject(pid(), { actual_cost: n })
    project.value.actualCost = n
    showCostModal.value = false
    toast.success(t('common.saveSuccess'))
  } catch (e) {
    toast.error(e.response?.data?.message || e.message || t('common.saveFailed'))
  }
}
const projectId = computed(() => route.params.id)

async function handleModalSave() {
  if (modalSaveAction.value) {
    await modalSaveAction.value()
    await refreshTab(modalType.value)
  }
  showModal.value = false
}

function openEditTask(task) {
  modalForm.value = { ...task }
  modalTitle.value = t('project.task.editTitle')
  modalFields.value = [
    { key: 'title', label: t('project.task.name'), type: 'text', required: true },
    { key: 'status', label: t('common.status'), type: 'select', options: [{v:'todo',l:t('project.task.colTodo')},{v:'in_progress',l:t('project.task.colInProgress')},{v:'completed',l:t('project.task.colDone')}] },
    { key: 'priority', label: t('project.priority'), type: 'select', options: [{v:'high',l:t('project.priority_high')},{v:'medium',l:t('project.priority_medium')},{v:'low',l:t('project.priority_low')}] },
    { key: 'assigneeId', label: t('project.common.assignee'), type: 'text' },
    { key: 'startDate', label: t('project.startDate'), type: 'date' },
    { key: 'dueDate', label: t('project.common.dueDate'), type: 'date' },
    { key: 'plannedHours', label: t('project.task.plannedHours'), type: 'number' },
    { key: 'actualHours', label: t('project.task.actualHours'), type: 'number' },
  ]
  modalSaveAction.value = async () => { await store.updateProjectTask(pid(), task.id, taskUpdatePayload(modalForm.value)); await refreshTab('task') }
  showModal.value = true
}

async function autoGenWeekly() { const r = await store.autoGenerateWeeklyReport(pid()); weeklyReports.value = await store.fetchWeeklyReports(pid()); alert(r ? t('project.report.weeklyGenSuccess') : t('project.report.genFailed')) }
async function autoGenMonthly() { const r = await store.autoGenerateMonthlyReport(pid()); monthlyReports.value = await store.fetchMonthlyReports(pid()); alert(r ? t('project.report.monthlyGenSuccess') : t('project.report.genFailed')) }

// 从项目模板一键生成里程碑/任务/风险检查项（PL2 §5.2 #2）。
// 优先按项目类型匹配模板，无匹配则回退全部模板；仅新增，不覆盖已有对象。
async function openInstantiateTemplate() {
  let templates = []
  const ptype = project.value?.projectType || ''
  try {
    if (ptype) templates = (await api.get('/project-templates', { params: { projectType: ptype } })).data?.data || []
    if (!templates.length) templates = (await api.get('/project-templates')).data?.data || []
  } catch (e) { templates = [] }
  if (!templates.length) { toast.error(t('project.template.noneAvailable')); return }
  modalType.value = 'instantiateTemplate'
  modalForm.value = {
    templateId: templates[0].id,
    startDate: project.value?.startDate || new Date().toISOString().slice(0, 10),
  }
  modalTitle.value = t('project.template.instantiateTitle')
  modalFields.value = [
    { key: 'templateId', label: t('project.template.select'), type: 'select', options: templates.map(tp => ({ value: tp.id, label: tp.name })) },
    { key: 'startDate', label: t('project.template.startDate'), type: 'date' },
  ]
  modalSaveAction.value = async () => {
    const r = await api.post(`/projects/${pid()}/instantiate-template`, modalForm.value)
    const g = r.data?.data?.generated || {}
    toast.success(t('project.template.instantiateDone', { ms: g.milestones || 0, task: g.tasks || 0, risk: g.risks || 0 }))
    await refreshTab('milestone'); await refreshTab('task'); await refreshTab('risk')
  }
  showModal.value = true
}
async function loadEVM() { evmData.value = normalizeEVM(await store.fetchEVM(pid())) }
// #17：缺失指标显式"-"，不再用 ||0/||1 兜底伪装健康
function fmtEvmAmount(v) { return v == null ? '-' : v.toLocaleString() }
function fmtEvmRatio(v) { return v == null ? '-' : v.toFixed(2) }
async function loadCCB(changeId) { ccbVisible.value = ccbVisible.value === changeId ? null : changeId; if (ccbVisible.value) ccbRecords.value = await store.fetchCCBRecords(changeId) }
async function loadImpact(changeId) { impactVisible.value = impactVisible.value === changeId ? null : changeId; if (impactVisible.value) impactData.value = await store.fetchChangeImpactAnalysis(changeId) }
function formatRiskTrend(tr) { if (!tr) return '-'; if (tr === 'up') return '⬆️' + t('project.report.trendUp'); if (tr === 'down') return '⬇️' + t('project.report.trendDown'); return '➡️' + t('project.report.trendStable') }

// ── WBS Tree ──
const wbsTree = computed(() => {
  if (!wbsNodes.value.length) return []
  const map = {}; const roots = []
  wbsNodes.value.forEach(n => { map[n.id] = { ...n, children: [] } })
  wbsNodes.value.forEach(n => {
    // 卡死防护：自引用节点按根节点处理；环引用节点在 walk 中经 visited 去重，
    // 避免脏数据（parentId 指向自身/成环）导致无限递归冻结页面
    if (n.parentId && n.parentId !== n.id && map[n.parentId]) map[n.parentId].children.push(map[n.id])
    else roots.push(map[n.id])
  })
  // Flatten with level info
  const flat = []
  const visited = new Set()
  function walk(nodes, level) {
    nodes.sort((a, b) => (a.sortOrder || 0) - (b.sortOrder || 0))
    nodes.forEach(n => {
      if (visited.has(n.id)) return
      visited.add(n.id)
      flat.push({ ...n, level })
      if (wbsExpanded.value[n.id] !== false) walk(n.children, level + 1)
    })
  }
  walk(roots, 0)
  return flat
})

function toggleWBS(id) { wbsExpanded.value = { ...wbsExpanded.value, [id]: !wbsExpanded.value[id] } }
function wbsStatusLabel(s) { return { not_started: t('project.wbs.statusNotStarted'), in_progress: t('project.wbs.statusInProgress'), completed: t('project.wbs.statusCompleted'), on_hold: t('project.wbs.statusOnHold') }[s] || s }
function wbsStatusBadge(s) { return { not_started: 'badge-default', in_progress: 'badge-info', completed: 'badge-success', on_hold: 'badge-warning' }[s] || 'badge-default' }

function openWBSModal(parentId) {
  const parents = wbsNodes.value.filter(n => !parentId || n.id !== parentId)
  modalForm.value = { parentId: parentId || '', nodeType: 'work_package', status: 'not_started', progressPct: 0, effortDays: 0 }
  modalTitle.value = parentId ? t('project.wbs.addChild') : t('project.wbs.addRoot')
  modalFields.value = [
    { key: 'name', label: t('common.name'), type: 'text', required: true },
    { key: 'code', label: t('project.wbs.code'), type: 'text' },
    { key: 'nodeType', label: t('project.common.type'), type: 'select', options: [{v:'phase',l:t('project.wbs.typePhase')},{v:'deliverable',l:t('project.wbs.typeDeliverable')},{v:'work_package',l:t('project.wbs.typeWorkPackage')}] },
    { key: 'description', label: t('project.common.description'), type: 'textarea' },
    { key: 'owner', label: t('project.common.owner'), type: 'text' },
    { key: 'plannedStart', label: t('project.wbs.plannedStart'), type: 'date' },
    { key: 'plannedEnd', label: t('project.wbs.plannedEnd'), type: 'date' },
    { key: 'effortDays', label: t('project.wbs.effortDays'), type: 'text' },
    { key: 'status', label: t('common.status'), type: 'select', options: [{v:'not_started',l:t('project.wbs.statusNotStarted')},{v:'in_progress',l:t('project.wbs.statusInProgress')},{v:'completed',l:t('project.wbs.statusCompleted')},{v:'on_hold',l:t('project.wbs.statusOnHold')}] },
  ]
  modalSaveAction.value = async () => {
    const payload = { ...modalForm.value, effortDays: parseInt(modalForm.value.effortDays) || 0 }
    if (parentId) payload.parentId = parentId
    await store.createWBSNode(pid(), payload)
    await refreshTab('wbs')
  }
  modalType.value = 'wbs'
  showModal.value = true
}

function editWBSNode(node) {
  modalForm.value = { ...node }
  modalTitle.value = t('project.wbs.editTitle')
  modalFields.value = [
    { key: 'name', label: t('common.name'), type: 'text', required: true },
    { key: 'code', label: t('project.wbs.code'), type: 'text' },
    { key: 'nodeType', label: t('project.common.type'), type: 'select', options: [{v:'phase',l:t('project.wbs.typePhase')},{v:'deliverable',l:t('project.wbs.typeDeliverable')},{v:'work_package',l:t('project.wbs.typeWorkPackage')}] },
    { key: 'description', label: t('project.common.description'), type: 'textarea' },
    { key: 'owner', label: t('project.common.owner'), type: 'text' },
    { key: 'plannedStart', label: t('project.wbs.plannedStart'), type: 'date' },
    { key: 'plannedEnd', label: t('project.wbs.plannedEnd'), type: 'date' },
    { key: 'effortDays', label: t('project.wbs.effortDays'), type: 'text' },
    { key: 'progressPct', label: t('project.wbs.progressPct'), type: 'text' },
    { key: 'status', label: t('common.status'), type: 'select', options: [{v:'not_started',l:t('project.wbs.statusNotStarted')},{v:'in_progress',l:t('project.wbs.statusInProgress')},{v:'completed',l:t('project.wbs.statusCompleted')},{v:'on_hold',l:t('project.wbs.statusOnHold')}] },
  ]
  modalSaveAction.value = async () => {
    const payload = { ...modalForm.value, effortDays: parseInt(modalForm.value.effortDays) || 0, progressPct: parseInt(modalForm.value.progressPct) || 0 }
    await store.updateWBSNode(node.id, payload)
    await refreshTab('wbs')
  }
  modalType.value = 'wbs'
  showModal.value = true
}

async function deleteWBS(id) {
  if (!confirm(t('project.wbs.deleteConfirm'))) return
  await store.deleteWBSNode(id)
  await refreshTab('wbs')
}

// ── Task Dependencies ──
function taskName(id) { const tk = tasks.value.find(x => x.id === id); return tk ? (tk.title || tk.name) : id?.slice(0, 8) || '-' }
function depTypeLabel(dt) { return { FS: t('project.dep.typeFS'), FF: t('project.dep.typeFF'), SS: t('project.dep.typeSS'), SF: t('project.dep.typeSF') }[dt] || dt }

function openDepModal() {
  modalForm.value = { depType: 'FS', lagDays: 0, isCritical: false }
  modalTitle.value = t('project.dep.addModal')
  modalFields.value = [
    { key: 'predecessorId', label: t('project.dep.predecessor'), type: 'select', options: tasks.value.map(x => ({ v: x.id, l: x.title || x.name })) },
    { key: 'successorId', label: t('project.dep.successor'), type: 'select', options: tasks.value.map(x => ({ v: x.id, l: x.title || x.name })) },
    { key: 'depType', label: t('project.dep.typeField'), type: 'select', options: [{v:'FS',l:t('project.dep.optFS')},{v:'FF',l:t('project.dep.optFF')},{v:'SS',l:t('project.dep.optSS')},{v:'SF',l:t('project.dep.optSF')}] },
    { key: 'lagDays', label: t('project.dep.lagDaysField'), type: 'text' },
  ]
  modalSaveAction.value = async () => {
    await store.createTaskDependency(pid(), { ...modalForm.value, lagDays: parseInt(modalForm.value.lagDays) || 0 })
    await refreshTab('taskDep')
  }
  modalType.value = 'taskDep'
  showModal.value = true
}

async function deleteDep(id) {
  if (!confirm(t('project.dep.deleteConfirm'))) return
  await store.deleteTaskDependency(id)
  await refreshTab('taskDep')
}

// ── Charter / Initiation ──
function charterStatusLabel(s) { return { draft: t('project.charter.statusDraft'), submitted: t('project.charter.statusSubmitted'), approved: t('project.charter.statusApproved'), rejected: t('project.charter.statusRejected') }[s] || s }
function charterStatusBadge(s) { return { draft: 'badge-default', submitted: 'badge-warning', approved: 'badge-success', rejected: 'badge-danger' }[s] || 'badge-default' }

function openCharterForm(existing) {
  const objectives = (existing?.objectives || []).join('\n')
  const risks = (existing?.risks || []).join('\n')
  modalForm.value = existing
    ? { ...existing, objectives, risks }
    : { businessCase: '', scope: '', exclusions: '', constraints: '', assumptions: '', budget: 0, roi: '', objectives: '', risks: '' }
  modalTitle.value = existing ? t('project.charter.editTitle') : t('project.charter.createTitle')
  modalFields.value = [
    { key: 'businessCase', label: t('project.charter.businessCase'), type: 'textarea', required: true },
    { key: 'scope', label: t('project.charter.scope'), type: 'textarea' },
    { key: 'exclusions', label: t('project.charter.exclusions'), type: 'textarea' },
    { key: 'constraints', label: t('project.charter.constraints'), type: 'textarea' },
    { key: 'assumptions', label: t('project.charter.assumptions'), type: 'textarea' },
    { key: 'budget', label: t('project.charter.budget'), type: 'text' },
    { key: 'roi', label: t('project.charter.roi'), type: 'textarea' },
    { key: 'objectives', label: t('project.charter.objectivesField'), type: 'textarea' },
    { key: 'risks', label: t('project.charter.risksField'), type: 'textarea' },
  ]
  modalSaveAction.value = async () => {
    const payload = { ...modalForm.value, budget: parseFloat(modalForm.value.budget) || 0 }
    payload.objectives = (payload.objectives || '').split('\n').filter(Boolean)
    payload.risks = (payload.risks || '').split('\n').filter(Boolean)
    if (existing) {
      await store.updateProjectInitiation(pid(), payload)
    } else {
      await store.createProjectInitiation(pid(), payload)
    }
    await refreshTab('charter')
  }
  modalType.value = 'charter'
  showModal.value = true
}

async function submitCharter() {
  if (!confirm(t('project.charter.submitConfirm'))) return
  await store.submitProjectInitiation(pid())
  await refreshTab('charter')
}

async function approveCharter() {
  const comment = prompt(t('project.charter.approveCommentPrompt'))
  if (comment === null) return
  await store.approveProjectInitiation(pid(), comment)
  await refreshTab('charter')
}

async function handleAction(type, action, id) {
  if (type === 'weeklyReport' && action === 'submit') { await store.submitWeeklyReport(id); weeklyReports.value = await store.fetchWeeklyReports(pid()) }
  if (type === 'monthlyReport' && action === 'submit') { await store.submitMonthlyReport(id); monthlyReports.value = await store.fetchMonthlyReports(pid()) }
  if (type === 'stageGate' && action === 'qa') { await store.approveStageGateQA(id); stageGates.value = await store.fetchStageGateChecks(pid()) }
  if (type === 'stageGate' && action === 'pm') { await store.approveStageGatePM(id); stageGates.value = await store.fetchStageGateChecks(pid()) }
}

async function handleDelete(type, id) {
  if (!confirm(t('common.confirmDelete'))) return
  const deletes = {
    document: () => api.delete(`/projects/${pid()}/documents/${id}`),
    issue: () => api.delete(`/projects/${pid()}/issues/${id}`),
    change: () => api.delete(`/projects/${pid()}/changes/${id}`),
    meeting: () => store.deleteMeeting(id),
    actionItem: () => store.deleteActionItem(id),
    commPlan: () => store.deleteCommunicationPlan(id),
    commRecord: () => store.deleteCommunicationRecord(id),
    weeklyReport: () => store.deleteWeeklyReport(id),
    monthlyReport: () => store.deleteMonthlyReport(id),
    lesson: () => store.deleteLessonsLearned(id),
    stageGate: () => store.deleteStageGateCheck(id),
    qMetric: () => store.deleteQualityMetric(id),
    // 增量4：交付与验收
    member: () => api.delete(`/projects/${pid()}/members/${id}`),
    testCase: () => api.delete(`/test-cases/${id}`),
    bug: () => api.delete(`/bugs/${id}`),
    deployment: () => api.delete(`/deployments/${id}`),
    training: () => api.delete(`/training/${id}`),
    acceptance: () => api.delete(`/projects/${pid()}/acceptances/${id}`),
    // 增量5
    projectRequirement: () => store.deleteProjectRequirement(id),
    testPlan: () => store.deleteTestPlan(id),
    testEnv: () => store.deleteTestEnvironment(id),
    deployChecklist: () => store.deleteDeployChecklist(id),
    procurement: () => store.deleteProcurement(id),
  }
  if (deletes[type]) { await deletes[type](); await refreshTab(type) }
}

// ── PL2: 风险升级为问题 ──
async function handleEscalateRisk(r) {
  if (!confirm(t('project.risk.escalateConfirm'))) return
  try {
    await store.escalateRiskToIssue(pid(), r.id, { title: r.title || r.description })
    await refreshTab('risk')
    await refreshTab('issue')
  } catch (e) {
    alert(e?.response?.data?.message || t('project.common.operationFailed'))
  }
}

// ── PL2: 从问题创建行动项 ──
function openIssueActionItemModal(issue) {
  openModal('issueActionItem')
  Object.assign(modalForm.value, {
    title: '', assignedTo: '', dueDate: '', priority: 'medium',
    issueId: issue.id,
    description: t('project.issue.actionItemFor', { title: issue.title }),
  })
}

// ── 增量4：交付与验收操作 ──
function bugStatusLabel(s) { return { open: t('project.bug.statusOpen'), fixing: t('project.bug.statusFixing'), fixed: t('project.bug.statusFixed'), verified: t('project.bug.statusVerified'), closed: t('project.bug.statusClosed') }[s] || s }
async function execTestCase(tc, result) {
  try { await api.put(`/test-cases/${tc.id}`, { result, executedAt: new Date().toISOString() }); await refreshTab('testcase') } catch (e) { alert(e?.response?.data?.message || t('project.common.operationFailed')) }
}
async function updateBugStatus(b, status) {
  try { await api.put(`/bugs/${b.id}`, { status }); await refreshTab('bug') } catch (e) { alert(e?.response?.data?.message || t('project.common.operationFailed')) }
}
async function updateAcceptanceStatus(a, status) {
  const tip = status === 'passed' ? t('project.acceptance.passConfirm') : t('project.acceptance.failConfirm')
  if (!confirm(tip)) return
  const payload = { status }
  if (status === 'passed') payload.actualDate = new Date().toISOString().slice(0, 10)
  try { await api.put(`/projects/${pid()}/acceptances/${a.id}`, payload); await refreshTab('acceptance') } catch (e) { alert(e?.response?.data?.message || t('project.common.operationFailed')) }
}

// PL2：验收有条件通过 → 弹出条件录入框
const conditionalPassAcceptance = ref(null)
const conditionalPassConditions = ref([{ description: '', ownerId: '', dueDate: '' }])
function openConditionalPassModal(a) {
  conditionalPassAcceptance.value = a
  conditionalPassConditions.value = [{ description: '', ownerId: '', dueDate: '' }]
  showModal.value = true
  modalTitle.value = t('project.acceptance.conditionalPassTitle', { name: a.name })
  modalFields.value = []
  modalSaveAction.value = submitConditionalPass
}
function addConditionalCondition() {
  conditionalPassConditions.value.push({ description: '', ownerId: '', dueDate: '' })
}
function removeConditionalCondition(idx) {
  conditionalPassConditions.value.splice(idx, 1)
}
async function submitConditionalPass() {
  const a = conditionalPassAcceptance.value
  if (!a) return
  const conditions = conditionalPassConditions.value.filter(c => c.description && c.ownerId)
  if (conditions.length === 0) {
    alert(t('project.acceptance.conditionRequired'))
    return
  }
  const payload = {
    status: 'conditional_pass',
    actualDate: new Date().toISOString().slice(0, 10),
    conditions: conditions
  }
  try {
    await api.put(`/projects/${pid()}/acceptances/${a.id}`, payload)
    showModal.value = false
    await refreshTab('acceptance')
  } catch (e) {
    alert(e?.response?.data?.message || t('project.common.operationFailed'))
  }
}

// ── 增量5：需求/测试/部署/结项/工时/采购操作 ──
async function baselineReqs() {
  const version = prompt(t('project.requirement.baselinePrompt'))
  if (!version) return
  try { await store.baselineProjectRequirements(pid(), { version }); await refreshTab('projectRequirement'); await refreshTab('reqBaseline') } catch (e) { alert(e?.response?.data?.message || t('project.common.operationFailed')) }
}
async function reviewReq(r) {
  try { await store.reviewProjectRequirement(r.id, { decision: 'approved', reviewerName: t('project.requirement.currentUser') }); await refreshTab('projectRequirement') } catch (e) { alert(e?.response?.data?.message || t('project.common.operationFailed')) }
}
async function genTestReport() {
  try { await store.generateTestReport(pid(), { summary: t('project.testreport.autoSummary') }); await refreshTab('testReport') } catch (e) { alert(e?.response?.data?.message || t('project.common.operationFailed')) }
}
async function toggleChecklist(cl) {
  try { await store.updateDeployChecklist(cl.id, { checkStatus: 'checked' }); await refreshTab('deployChecklist') } catch (e) { alert(e?.response?.data?.message || t('project.common.operationFailed')) }
}
async function updateProcStatus(p, status) {
  try { await store.updateProcurement(p.id, { status }); await refreshTab('procurement') } catch (e) { alert(e?.response?.data?.message || t('project.common.operationFailed')) }
}
async function approveClosure(cl) {
  if (!confirm(t('project.closure.approveConfirm'))) return
  try { await store.approveProjectClosure(cl.id); await refreshTab('closure') } catch (e) { alert(e?.response?.data?.message || t('project.common.operationFailed')) }
}

// ── 增量6：交付物移交操作 ──
async function submitTransfer(id) {
  try { await store.submitDeliverableTransfer(id); await refreshTab('transfer') } catch (e) { alert(e?.response?.data?.message || t('project.common.operationFailed')) }
}
async function acceptTransfer(id) {
  try { await store.acceptDeliverableTransfer(id); await refreshTab('transfer') } catch (e) { alert(e?.response?.data?.message || t('project.common.operationFailed')) }
}
async function rejectTransfer(id) {
  const remark = prompt(t('project.transfer.rejectPrompt'))
  if (remark === null) return
  try { await store.rejectDeliverableTransfer(id, remark); await refreshTab('transfer') } catch (e) { alert(e?.response?.data?.message || t('project.common.operationFailed')) }
}
async function viewTransferItems(transferId) {
  const items = await store.fetchDeliverableTransferItems(transferId) || []
  if (items.length === 0) { alert(t('project.transfer.itemsEmpty')); return }
  const lines = items.map(i => `[${i.checkStatus === 'checked' ? '✓' : '○'}] ${i.remark || i.deliverableId || i.id}`)
  alert(t('project.transfer.itemsTitle') + '\n\n' + lines.join('\n'))
}

async function refreshTab(type) {
  const p = pid()
  const m = {
    milestone: async () => { milestones.value = await store.fetchProjectMilestones(p) },
    task: async () => { tasks.value = await store.fetchProjectTasks(p) },
    deliverable: async () => { deliverables.value = await store.fetchProjectDeliverables(p) },
    document: async () => { documents.value = await store.fetchProjectDocuments(p) },
    risk: async () => { risks.value = await store.fetchProjectRisks(p) },
    issue: async () => { issues.value = await store.fetchProjectIssues(p) },
    change: async () => { changes.value = await store.fetchProjectChanges ? (await api.get(`/projects/${p}/changes`)).data?.data || [] : [] },
    meeting: async () => { meetings.value = await store.fetchMeetings(p) },
    actionItem: async () => { actionItems.value = await store.fetchActionItems(p); actionStats.value = await store.fetchActionItemStats(p) },
    commPlan: async () => { commPlans.value = await store.fetchCommunicationPlans(p) },
    commRecord: async () => { commRecords.value = await store.fetchCommunicationRecords(p) },
    weeklyReport: async () => { weeklyReports.value = await store.fetchWeeklyReports(p) },
    monthlyReport: async () => { monthlyReports.value = await store.fetchMonthlyReports(p) },
    lesson: async () => { lessons.value = await store.fetchLessonsLearned(p) },
    stageGate: async () => { stageGates.value = await store.fetchStageGateChecks(p) },
    qMetric: async () => { qMetrics.value = await store.fetchQualityMetrics(p) },
    wbs: async () => { wbsNodes.value = await store.fetchProjectWBS(p) || [] },
    taskDep: async () => { taskDeps.value = await store.fetchTaskDependencies(p) || [] },
    charter: async () => { charterData.value = await store.fetchProjectInitiation(p) },
    // 增量4：交付与验收
    members: async () => { members.value = (await api.get(`/projects/${p}/members`)).data?.data || [] },
    testcase: async () => { testCases.value = (await api.get(`/projects/${p}/test-cases`)).data?.data || [] },
    bug: async () => { bugs.value = (await api.get(`/projects/${p}/bugs`)).data?.data || [] },
    deployment: async () => { deployments.value = (await api.get(`/projects/${p}/deployments`)).data?.data || [] },
    training: async () => { trainings.value = (await api.get(`/projects/${p}/training`)).data?.data || [] },
    acceptance: async () => { acceptances.value = (await api.get(`/projects/${p}/acceptances`)).data?.data || [] },
    // 增量5
    projectRequirement: async () => { projectRequirements.value = await store.fetchProjectRequirements(p) || [] },
    reqBaseline: async () => { reqBaselines.value = await store.fetchProjectRequirementBaselines(p) || [] },
    traceMatrix: async () => { traceMatrix.value = await store.fetchTraceMatrix(p) || { requirements: [], links: [] } },
    testPlan: async () => { testPlans.value = await store.fetchTestPlans(p) || [] },
    testEnv: async () => { testEnvironments.value = await store.fetchTestEnvironments(p) || [] },
    testReport: async () => { testReports.value = await store.fetchTestReports(p) || [] },
    deployChecklist: async () => { deployChecklists.value = await store.fetchDeployChecklists(p) || [] },
    rollbackPlan: async () => { rollbackPlansData.value = await store.fetchRollbackPlans(p) || [] },
    procurement: async () => { procurements.value = await store.fetchProcurements(p) || [] },
    closure: async () => { closures.value = await store.fetchProjectClosures(p) || [] },
    // 增量6
    transfer: async () => { deliverableTransfers.value = await store.fetchDeliverableTransfers(p) || [] },
    projectSpace: async () => { try { projectSpace.value = await store.fetchProjectSpace(p) } catch { projectSpace.value = null } },
    issueActionItem: async () => { actionItems.value = await store.fetchActionItems(p); actionStats.value = await store.fetchActionItemStats(p) },
  }
  if (m[type]) await m[type]()
}

const catFirstTab = { overview: 'overview', planning: 'milestones', riskchange: 'risks', communication: 'meetings', reports: 'weekly', finance: 'evm', quality: 'stagegates', delivery: 'members', closure: 'procurements' }

function switchCat(cat) {
  activeCat.value = cat
  const first = catFirstTab[cat]
  if (first && !currentTabs.value.some(tb => tb.key === activeTab.value)) {
    switchTab(first)
  }
}

async function switchTab(tab) {
  activeTab.value = tab
  const tabTypeMap = { wbs: 'wbs', taskdeps: 'taskDep', gantt: 'task', charter: 'charter', testcases: 'testcase', bugs: 'bug', deployments: 'deployment', training: 'training', acceptances: 'acceptance', transfer: 'transfer', members: 'members', requirements: 'projectRequirement', testplans: 'testPlan', testenvs: 'testEnv', testreports: 'testReport', deploychecklists: 'deployChecklist', rollbackplans: 'rollbackPlan', procurements: 'procurement', projectclosure: 'closure' }
  await refreshTab(tabTypeMap[tab] || tab)
}

onMounted(async () => {
  loading.value = true
  const res = await api.get(`/projects/${route.params.id}`)
  project.value = res.data?.data || res.data
  // Preload overview data
  await Promise.all([
    refreshTab('milestone'), refreshTab('task'), refreshTab('risk'),
    refreshTab('issue'), refreshTab('deliverable'), refreshTab('document'),
    refreshTab('projectSpace'),
  ])
  loading.value = false
})

// ── Sprint12 AI 智能排程 ──
const aiScheduleResult = ref(null)
const aiScheduleLoading = ref(false)
async function handleAISchedule() {
  aiScheduleLoading.value = true
  try {
    aiScheduleResult.value = await store.aiAutoSchedule(route.params.id)
    toast.success(t('project.ai.scheduleDone'))
  } catch (e) { toast.error(t('project.ai.scheduleFailed')) }
  finally { aiScheduleLoading.value = false }
}
</script>

<style scoped>
/* Category Tabs */
.cat-tabs { display: flex; gap: 2px; margin-bottom: 12px; background: var(--bg-secondary); border-radius: 10px; padding: 4px; overflow-x: auto; }
.cat-tab { padding: 6px 16px; border-radius: 8px; cursor: pointer; font-size: 13px; color: var(--text-secondary); white-space: nowrap; transition: all 0.2s; }
.cat-tab.active { background: var(--bg-card); color: var(--primary-color); font-weight: 600; box-shadow: 0 1px 3px rgba(0,0,0,0.08); }

/* Tab Bar */
.tab-bar { display: flex; gap: 4px; margin-bottom: 16px; border-bottom: 1px solid var(--border-color); overflow-x: auto; }
.tab-item { padding: 8px 16px; cursor: pointer; font-size: 14px; color: var(--text-secondary); border-bottom: 2px solid transparent; white-space: nowrap; }
.tab-item.active { color: var(--primary-color); border-bottom-color: var(--primary-color); font-weight: 600; }

/* Sections */
.detail-section { animation: fadeIn 0.2s ease; }
.detail-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(200px, 1fr)); gap: 16px; }
.detail-item { display: flex; flex-direction: column; gap: 4px; }
.detail-item .label { font-size: 12px; color: var(--text-tertiary); }
.detail-item .value { font-size: 14px; font-weight: 500; }
.detail-remark { margin-top: 16px; padding: 12px; background: var(--bg-secondary); border-radius: 8px; font-size: 13px; }
.section-header { margin-bottom: 12px; display: flex; align-items: center; }
.empty-state, .empty-cell { text-align: center; color: var(--text-tertiary); padding: 24px; }
.empty-cell { padding: 16px; }
.loading { text-align: center; padding: 60px; color: var(--text-tertiary); }

/* Quick Stats */
.quick-stats { display: grid; grid-template-columns: repeat(auto-fill, minmax(140px, 1fr)); gap: 12px; }
.stat-card { padding: 16px; background: var(--bg-secondary); border-radius: 10px; text-align: center; }
.stat-value { font-size: 24px; font-weight: 700; color: var(--primary-color); }
.stat-label { font-size: 12px; color: var(--text-tertiary); margin-top: 4px; }

/* Milestones */
.milestone-item { display: flex; gap: 12px; padding: 12px 0; border-bottom: 1px solid var(--border-color); }
.milestone-marker { width: 12px; height: 12px; border-radius: 50%; border: 2px solid var(--text-tertiary); margin-top: 4px; flex-shrink: 0; }
.milestone-marker.done { background: #22c55e; border-color: #22c55e; }
.milestone-marker.active { background: var(--primary-color); border-color: var(--primary-color); }
.milestone-title { font-weight: 600; font-size: 14px; }
.milestone-meta { font-size: 12px; color: var(--text-tertiary); margin-top: 2px; }
.milestone-deliverable { font-size: 12px; color: var(--text-secondary); margin-top: 2px; }

/* Kanban */
.kanban-board { display: flex; gap: 12px; overflow-x: auto; }
.kanban-column { min-width: 220px; flex: 1; }
.kanban-column-header { font-size: 13px; font-weight: 600; padding: 8px 12px; background: var(--bg-secondary); border-radius: 8px 8px 0 0; }
.kanban-cards { padding: 4px; }
.kanban-card { background: var(--bg-card); border: 1px solid var(--border-color); border-radius: 8px; padding: 10px; margin-bottom: 8px; cursor: pointer; transition: box-shadow 0.2s; }
.kanban-card:hover { box-shadow: 0 2px 8px rgba(0,0,0,0.08); }
.kanban-card-title { font-size: 13px; font-weight: 500; margin-bottom: 6px; }
.kanban-card-meta { display: flex; gap: 6px; align-items: center; font-size: 11px; color: var(--text-tertiary); }
.kanban-empty { text-align: center; color: var(--text-tertiary); padding: 12px; font-size: 12px; }

/* Tables */
.table { width: 100%; border-collapse: collapse; font-size: 13px; }
.table th { text-align: left; padding: 8px 12px; border-bottom: 1px solid var(--border-color); font-weight: 600; color: var(--text-secondary); font-size: 12px; }
.table td { padding: 8px 12px; border-bottom: 1px solid var(--border-color); }

/* Card Row */
.card-row { padding: 12px; background: var(--bg-card); border-radius: 8px; border: 1px solid var(--border-color); }
.meta-text { font-size: 12px; color: var(--text-tertiary); margin-top: 4px; }

/* Sub Panel */
.sub-panel { margin-top: 12px; padding: 12px; background: var(--bg-secondary); border-radius: 8px; }
.sub-panel h4 { font-size: 13px; margin-bottom: 8px; }

/* WBS Tree */
.wbs-node { padding: 0; }
.wbs-row { display: flex; align-items: center; gap: 8px; padding: 8px 12px; border-bottom: 1px solid var(--border-color); cursor: pointer; transition: background 0.15s; }
.wbs-row:hover { background: var(--bg-secondary); }
.wbs-toggle { width: 16px; text-align: center; font-size: 10px; color: var(--text-tertiary); flex-shrink: 0; }
.wbs-code { font-family: monospace; font-size: 12px; color: var(--text-tertiary); min-width: 50px; }
.wbs-name { font-size: 13px; font-weight: 500; flex: 1; }
.wbs-progress { font-size: 12px; color: var(--primary-color); font-weight: 600; }
.wbs-owner { font-size: 12px; color: var(--text-secondary); }
.wbs-actions { display: flex; gap: 4px; opacity: 0; transition: opacity 0.15s; }
.wbs-row:hover .wbs-actions { opacity: 1; }
.btn-xs { padding: 2px 6px; font-size: 12px; line-height: 1; }
.sub-item { display: flex; gap: 8px; align-items: center; padding: 4px 0; font-size: 13px; }

/* Impact Grid */
.impact-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(120px, 1fr)); gap: 8px; margin-bottom: 8px; }
.impact-item { display: flex; justify-content: space-between; align-items: center; padding: 6px 10px; background: var(--bg-card); border-radius: 6px; font-size: 12px; }

/* EVM Dashboard */
.evm-dashboard { padding: 16px 0; }
.evm-cards { display: grid; grid-template-columns: repeat(auto-fill, minmax(150px, 1fr)); gap: 12px; }
.evm-card { padding: 16px; background: var(--bg-secondary); border-radius: 10px; text-align: center; }
.evm-big { font-size: 22px; font-weight: 700; }
.evm-label { font-size: 12px; color: var(--text-tertiary); margin-top: 4px; }
.evm-badge { display: inline-block; padding: 1px 6px; border-radius: 4px; font-size: 11px; font-weight: 600; margin-right: 4px; }
.evm-good { background: #dcfce7; color: #166534; }
.evm-bad { background: #fef3c7; color: #92400e; }

/* Utilization Bar */
.util-bar { width: 60px; height: 6px; background: var(--border-color); border-radius: 3px; display: inline-block; margin-right: 6px; vertical-align: middle; }
.util-fill { height: 100%; border-radius: 3px; transition: width 0.3s; }

/* Modal */
.form-grid2 { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; }

.text-success { color: #22c55e; }
.text-danger { color: #ef4444; }

.health-dot { display: inline-block; width: 10px; height: 10px; border-radius: 50%; }
.health-green { background: #22c55e; }
.health-yellow { background: #f59e0b; }
.health-red { background: #ef4444; }

@keyframes fadeIn { from { opacity: 0; } to { opacity: 1; } }
</style>
