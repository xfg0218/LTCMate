<template>
  <div class="page-view">
    <!-- Header -->
    <div class="page-header">
      <div>
        <button class="btn-ghost btn-sm" @click="$router.push('/projects')" style="margin-bottom:8px">← 返回列表</button>
        <h1 class="page-title">{{ project?.name || '加载中...' }}</h1>
        <p class="page-subtitle">{{ project?.projectNumber }}</p>
      </div>
      <div class="page-actions">
        <span class="badge" :class="statusBadge(project?.status)">{{ statusLabel(project?.status) }}</span>
        <span class="health-dot" :class="'health-' + (project?.healthStatus || 'green')" style="margin-left:8px"></span>
        <button class="btn btn-ai btn-sm" style="margin-left:8px" :disabled="aiScheduleLoading" @click="handleAISchedule">{{ aiScheduleLoading ? '...' : '🤖' }} {{ aiScheduleLoading ? '加载中...' : $t('ai.aiSchedule') }}</button>
        <AIResultPanel v-if="aiScheduleResult" :generated-by="aiScheduleResult.generatedBy || 'ai'" @regenerate="handleAISchedule">{{ typeof aiScheduleResult === 'string' ? aiScheduleResult : JSON.stringify(aiScheduleResult, null, 2) }}</AIResultPanel>
      </div>
    </div>

    <div v-if="loading" class="loading">加载中...</div>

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
          <div class="detail-item"><span class="label">项目类型</span><span class="value">{{ typeLabel(project.projectType) }}</span></div>
          <div class="detail-item"><span class="label">项目经理</span><span class="value">{{ project.projectManager || '-' }}</span></div>
          <div class="detail-item"><span class="label">开始日期</span><span class="value">{{ project.startDate || '-' }}</span></div>
          <div class="detail-item"><span class="label">计划完工</span><span class="value">{{ project.plannedEndDate || '-' }}</span></div>
          <div class="detail-item"><span class="label">实际完工</span><span class="value">{{ project.actualEndDate || '-' }}</span></div>
          <div class="detail-item"><span class="label">预算</span><span class="value">¥{{ (project.budgetAmount || 0).toLocaleString() }}</span></div>
          <div class="detail-item"><span class="label">实际成本</span><span class="value">¥{{ (project.actualCost || 0).toLocaleString() }}</span></div>
          <div class="detail-item"><span class="label">进度</span><span class="value">{{ project.progressPct || 0 }}%</span></div>
          <div class="detail-item"><span class="label">优先级</span><span class="value">{{ { high: '高', medium: '中', low: '低' }[project.priority] || '-' }}</span></div>
        </div>
        <div v-if="project.description" class="detail-remark"><strong>描述：</strong>{{ project.description }}</div>

        <!-- 项目空间状态 -->
        <div v-if="projectSpace" style="margin-top:12px;display:flex;align-items:center;gap:8px;">
          <span class="badge badge-success">项目空间已开通</span>
          <span class="text-dim" style="font-size:12px;">开通时间：{{ projectSpace.provisionedAt ? projectSpace.provisionedAt.slice(0, 10) : '-' }}</span>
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
            <button v-perm="'project:edit'" class="btn btn-primary btn-sm" @click="openModal('milestone')">+ 添加里程碑</button>
          </div>
          <div v-for="m in milestones" :key="m.id" class="milestone-item">
            <div class="milestone-marker" :class="{ done: m.status === 'completed', active: m.status === 'in_progress' }"></div>
            <div class="milestone-content">
              <div class="milestone-title">{{ m.name }} <span class="badge" :class="m.status === 'completed' ? 'badge-success' : m.status === 'in_progress' ? 'badge-info' : 'badge-default'">{{ milestoneStatusLabel(m.status) }}</span></div>
              <div class="milestone-meta">计划：{{ m.plannedDate || '-' }} | 实际：{{ m.actualDate || '-' }}</div>
              <div v-if="m.deliverable" class="milestone-deliverable">交付物：{{ m.deliverable }}</div>
            </div>
          </div>
          <div v-if="!milestones.length" class="empty-state">暂无里程碑</div>
        </div>

        <!-- Tasks Kanban -->
        <div v-if="activeTab === 'tasks'" class="detail-section">
          <div class="section-header"><button class="btn btn-primary btn-sm" @click="openModal('task')">+ 新建任务</button></div>
          <div class="kanban-board">
            <div v-for="col in taskColumns" :key="col.status" class="kanban-column">
              <div class="kanban-column-header">{{ col.label }} ({{ tasks.filter(t => t.status === col.status).length }})</div>
              <div class="kanban-cards">
                <div v-for="t in tasks.filter(t => t.status === col.status)" :key="t.id" class="kanban-card" @click="openEditTask(t)">
                  <div class="kanban-card-title">{{ t.name }}</div>
                  <div class="kanban-card-meta">
                    <span v-if="t.assignee">{{ t.assignee }}</span>
                    <span v-if="t.priority" class="badge" :class="priorityBadge(t.priority)">{{ priorityLabel(t.priority) }}</span>
                    <span v-if="t.dueDate" style="font-size:11px">{{ t.dueDate }}</span>
                  </div>
                </div>
                <div v-if="!tasks.filter(t => t.status === col.status).length" class="kanban-empty">无任务</div>
              </div>
            </div>
          </div>
        </div>

        <!-- WBS Tree -->
        <div v-if="activeTab === 'wbs'" class="detail-section">
          <div class="section-header"><button class="btn btn-primary btn-sm" @click="openWBSModal(null)">+ 添加根节点</button></div>
          <div v-if="!wbsNodes.length" class="empty-state">暂无WBS节点</div>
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
                  <button class="btn-ghost btn-xs" @click="openWBSModal(node.id)" title="添加子节点">+</button>
                  <button class="btn-ghost btn-xs" @click="editWBSNode(node)" title="编辑">✎</button>
                  <button class="btn-ghost btn-xs" @click="deleteWBS(node.id)" title="删除">×</button>
                </div>
              </div>
            </div>
          </template>
        </div>

        <!-- Task Dependencies -->
        <div v-if="activeTab === 'taskdeps'" class="detail-section">
          <div class="section-header"><button class="btn btn-primary btn-sm" @click="openDepModal()">+ 添加依赖</button></div>
          <div v-if="!taskDeps.length" class="empty-state">暂无任务依赖关系</div>
          <table v-else class="table">
            <thead><tr><th>前置任务</th><th>后置任务</th><th>类型</th><th>滞后(天)</th><th>关键路径</th><th>操作</th></tr></thead>
            <tbody>
              <tr v-for="d in taskDeps" :key="d.id">
                <td>{{ taskName(d.predecessorId) }}</td>
                <td>{{ taskName(d.successorId) }}</td>
                <td><span class="badge badge-info">{{ depTypeLabel(d.depType) }}</span></td>
                <td>{{ d.lagDays || 0 }}</td>
                <td><span v-if="d.isCritical" class="badge badge-danger">关键</span><span v-else>-</span></td>
                <td><button class="btn-ghost btn-xs" @click="deleteDep(d.id)">删除</button></td>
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
          <div v-if="charterLoading" class="loading">加载中...</div>
          <template v-else>
            <div v-if="!charterData" class="empty-state">
              <p>尚未创建项目立项/章程</p>
              <button class="btn btn-primary" @click="openCharterForm()">创建立项</button>
            </div>
            <template v-else>
              <div class="section-header" style="display:flex;gap:8px;align-items:center">
                <span class="badge" :class="charterStatusBadge(charterData.status)">{{ charterStatusLabel(charterData.status) }}</span>
                <div style="flex:1"></div>
                <button v-if="charterData.status === 'draft'" class="btn btn-primary btn-sm" @click="submitCharter">提交审批</button>
                <button v-if="charterData.status === 'submitted'" class="btn btn-primary btn-sm" @click="approveCharter">审批通过</button>
                <button v-if="charterData.status === 'draft'" class="btn btn-ghost btn-sm" @click="openCharterForm(charterData)">编辑</button>
              </div>
              <div class="detail-grid" style="margin-top:12px">
                <div class="detail-item"><span class="label">商业论证</span><span class="value">{{ charterData.businessCase || '-' }}</span></div>
                <div class="detail-item"><span class="label">项目范围</span><span class="value">{{ charterData.scope || '-' }}</span></div>
                <div class="detail-item"><span class="label">除外范围</span><span class="value">{{ charterData.exclusions || '-' }}</span></div>
                <div class="detail-item"><span class="label">约束条件</span><span class="value">{{ charterData.constraints || '-' }}</span></div>
                <div class="detail-item"><span class="label">假设条件</span><span class="value">{{ charterData.assumptions || '-' }}</span></div>
                <div class="detail-item"><span class="label">批准预算</span><span class="value">¥{{ (charterData.budget || 0).toLocaleString() }}</span></div>
                <div class="detail-item"><span class="label">ROI分析</span><span class="value">{{ charterData.roi || '-' }}</span></div>
                <div class="detail-item"><span class="label">提交人</span><span class="value">{{ charterData.submittedBy || '-' }}</span></div>
                <div class="detail-item"><span class="label">提交时间</span><span class="value">{{ charterData.submittedAt || '-' }}</span></div>
                <div class="detail-item"><span class="label">审批人</span><span class="value">{{ charterData.approvedBy || '-' }}</span></div>
                <div class="detail-item"><span class="label">审批时间</span><span class="value">{{ charterData.approvedAt || '-' }}</span></div>
                <div class="detail-item"><span class="label">审批意见</span><span class="value">{{ charterData.approvalComment || '-' }}</span></div>
              </div>
              <div v-if="charterData.objectives?.length" style="margin-top:16px">
                <h4 style="margin-bottom:8px">项目目标</h4>
                <ul style="padding-left:20px"><li v-for="(o,i) in charterData.objectives" :key="i">{{ o }}</li></ul>
              </div>
              <div v-if="charterData.risks?.length" style="margin-top:16px">
                <h4 style="margin-bottom:8px">已知风险</h4>
                <ul style="padding-left:20px"><li v-for="(r,i) in charterData.risks" :key="i">{{ r }}</li></ul>
              </div>
              <div v-if="charterData.stakeholders?.length" style="margin-top:16px">
                <h4 style="margin-bottom:8px">干系人</h4>
                <table class="table"><thead><tr><th>姓名</th><th>角色</th><th>影响力</th><th>态度</th></tr></thead>
                  <tbody><tr v-for="(s,i) in charterData.stakeholders" :key="i"><td>{{ s.name }}</td><td>{{ s.role }}</td><td>{{ s.influence }}</td><td>{{ s.attitude }}</td></tr></tbody>
                </table>
              </div>
            </template>
          </template>
        </div>

        <!-- Deliverables -->
        <div v-if="activeTab === 'deliverables'" class="detail-section">
          <div class="section-header"><button class="btn btn-primary btn-sm" @click="openModal('deliverable')">+ 添加交付物</button></div>
          <table class="table"><thead><tr><th>名称</th><th>类型</th><th>计划交付</th><th>实际交付</th><th>状态</th><th>验收</th></tr></thead>
            <tbody><tr v-for="d in deliverables" :key="d.id">
              <td>{{ d.name }}</td><td>{{ d.deliverableType || '-' }}</td>
              <td>{{ d.plannedDate || '-' }}</td><td>{{ d.actualDate || '-' }}</td>
              <td><span class="badge" :class="delivStatusBadge(d.status)">{{ delivStatusLabel(d.status) }}</span></td>
              <td><span class="badge" :class="d.acceptanceStatus === 'accepted' ? 'badge-success' : 'badge-warning'">{{ d.acceptanceStatus === 'accepted' ? '已验收' : '待验收' }}</span></td>
            </tr><tr v-if="!deliverables.length"><td colspan="6" class="empty-cell">暂无交付物</td></tr></tbody>
          </table>
        </div>

        <!-- Documents -->
        <div v-if="activeTab === 'documents'" class="detail-section">
          <div class="section-header"><button class="btn btn-primary btn-sm" @click="openModal('document')">+ 上传文档</button></div>
          <table class="table"><thead><tr><th>文档名称</th><th>类型</th><th>版本</th><th>上传日期</th><th>操作</th></tr></thead>
            <tbody><tr v-for="d in documents" :key="d.id">
              <td>{{ d.name }}</td><td>{{ d.docType || '-' }}</td><td>v{{ d.version || 1 }}</td>
              <td>{{ d.createdAt?.slice(0,10) || '-' }}</td>
              <td><button class="btn-ghost btn-xs" @click="handleDelete('document', d.id)">删除</button></td>
            </tr><tr v-if="!documents.length"><td colspan="5" class="empty-cell">暂无文档</td></tr></tbody>
          </table>
        </div>
      </div>

      <!-- ============================================================ -->
      <!-- CATEGORY: Risk & Change (Risks / Issues / Change-CCB) -->
      <!-- ============================================================ -->
      <div v-if="activeCat === 'riskchange'">
        <div v-if="activeTab === 'risks'" class="detail-section">
          <div class="section-header"><button class="btn btn-primary btn-sm" @click="openModal('risk')">+ 登记风险</button></div>
          <table class="table"><thead><tr><th>描述</th><th>概率</th><th>影响</th><th>等级</th><th>应对策略</th><th>状态</th></tr></thead>
            <tbody><tr v-for="r in risks" :key="r.id">
              <td style="max-width:200px">{{ r.description }}</td>
              <td>{{ r.probability }}</td><td>{{ r.impact }}</td>
              <td><span class="badge" :class="riskBadge(r.riskLevel)">{{ riskLabel(r.riskLevel) }}</span></td>
              <td style="max-width:200px">{{ r.mitigation || '-' }}</td>
              <td><span class="badge" :class="r.status==='closed'?'badge-success':'badge-warning'">{{ r.status==='closed'?'已关闭':'开放中' }}</span></td>
            </tr><tr v-if="!risks.length"><td colspan="6" class="empty-cell">暂无风险登记</td></tr></tbody>
          </table>
        </div>

        <div v-if="activeTab === 'issues'" class="detail-section">
          <div class="section-header"><button class="btn btn-primary btn-sm" @click="openModal('issue')">+ 登记问题</button></div>
          <table class="table"><thead><tr><th>标题</th><th>严重度</th><th>负责人</th><th>截止日期</th><th>状态</th><th>操作</th></tr></thead>
            <tbody><tr v-for="i in issues" :key="i.id">
              <td>{{ i.title }}</td><td><span class="badge" :class="severityBadge(i.severity)">{{ severityLabel(i.severity) }}</span></td>
              <td>{{ i.assignee || '-' }}</td><td>{{ i.dueDate || '-' }}</td>
              <td><span class="badge" :class="i.status==='closed'?'badge-success':i.status==='in_progress'?'badge-info':'badge-warning'">{{ issueStatusLabel(i.status) }}</span></td>
              <td><button class="btn-ghost btn-xs" @click="handleDelete('issue', i.id)">删除</button></td>
            </tr><tr v-if="!issues.length"><td colspan="6" class="empty-cell">暂无问题</td></tr></tbody>
          </table>
        </div>

        <div v-if="activeTab === 'changeccb'" class="detail-section">
          <div class="section-header"><button class="btn btn-primary btn-sm" @click="openModal('change')">+ 发起变更</button></div>
          <div v-for="ch in changes" :key="ch.id" class="card-row" style="margin-bottom:16px">
            <div style="display:flex;justify-content:space-between;align-items:start">
              <div>
                <strong>{{ ch.title }}</strong>
                <div class="meta-text">{{ ch.description?.slice(0,100) || '-' }}</div>
                <div class="meta-text">分类：{{ ch.changeType || '-' }} | 状态：<span class="badge" :class="changeStatusBadge(ch.status)">{{ changeStatusLabel(ch.status) }}</span></div>
              </div>
              <div style="display:flex;gap:4px">
                <button class="btn-ghost btn-xs" @click="loadCCB(ch.id)" v-if="ch.status==='pending_ccb'">CCB评审</button>
                <button class="btn-ghost btn-xs" @click="loadImpact(ch.id)">影响分析</button>
                <button class="btn-ghost btn-xs" @click="handleDelete('change', ch.id)">删除</button>
              </div>
            </div>
            <!-- CCB Records Inline -->
            <div v-if="ccbVisible === ch.id" class="sub-panel">
              <h4>CCB 评审记录</h4>
              <div v-for="r in ccbRecords" :key="r.id" class="sub-item">
                <span>{{ r.memberName }}</span>
                <span class="badge" :class="r.vote==='approve'?'badge-success':r.vote==='reject'?'badge-danger':'badge-warning'">{{ ccbVoteLabel(r.vote) }}</span>
                <span class="meta-text">{{ r.comment || '' }}</span>
              </div>
              <button class="btn btn-sm btn-ghost" @click="openModal('ccb', ch.id)">+ 添加评审</button>
            </div>
            <!-- Impact Analysis Inline -->
            <div v-if="impactVisible === ch.id" class="sub-panel">
              <h4>影响分析</h4>
              <div v-if="impactData && impactData.changeId === ch.id">
                <div class="impact-grid">
                  <div class="impact-item"><span>范围</span><span class="badge" :class="impactBadge(impactData.scopeImpact)">{{ impactLabel(impactData.scopeImpact) }}</span></div>
                  <div class="impact-item"><span>进度</span><span class="badge" :class="impactBadge(impactData.scheduleImpact)">{{ impactLabel(impactData.scheduleImpact) }}</span></div>
                  <div class="impact-item"><span>成本</span><span class="badge" :class="impactBadge(impactData.costImpact)">{{ impactLabel(impactData.costImpact) }}</span></div>
                  <div class="impact-item"><span>质量</span><span class="badge" :class="impactBadge(impactData.qualityImpact)">{{ impactLabel(impactData.qualityImpact) }}</span></div>
                  <div class="impact-item"><span>风险</span><span class="badge" :class="impactBadge(impactData.riskImpact)">{{ impactLabel(impactData.riskImpact) }}</span></div>
                </div>
              </div>
              <button class="btn btn-sm btn-ghost" @click="openModal('impact', ch.id)">{{ impactData?.changeId === ch.id ? '编辑' : '+ 添加' }}影响分析</button>
            </div>
          </div>
          <div v-if="!changes.length" class="empty-state">暂无变更记录</div>
        </div>
      </div>

      <!-- ============================================================ -->
      <!-- CATEGORY: Communication (Meetings / ActionItems / CommPlans / CommRecords) -->
      <!-- ============================================================ -->
      <div v-if="activeCat === 'communication'">
        <div v-if="activeTab === 'meetings'" class="detail-section">
          <div class="section-header"><button class="btn btn-primary btn-sm" @click="openModal('meeting')">+ 安排会议</button></div>
          <table class="table"><thead><tr><th>主题</th><th>类型</th><th>时间</th><th>地点</th><th>状态</th><th>操作</th></tr></thead>
            <tbody><tr v-for="m in meetings" :key="m.id">
              <td>{{ m.subject }}</td><td>{{ meetingTypeLabel(m.meetingType) }}</td>
              <td>{{ m.startTime?.slice(0,16) || '-' }}</td><td>{{ m.location || '-' }}</td>
              <td><span class="badge" :class="m.status==='completed'?'badge-success':m.status==='in_progress'?'badge-info':'badge-default'">{{ meetingStatusLabel(m.status) }}</span></td>
              <td><button class="btn-ghost btn-xs" @click="handleDelete('meeting', m.id)">删除</button></td>
            </tr><tr v-if="!meetings.length"><td colspan="6" class="empty-cell">暂无会议</td></tr></tbody>
          </table>
        </div>

        <div v-if="activeTab === 'actions'" class="detail-section">
          <div class="section-header">
            <button class="btn btn-primary btn-sm" @click="openModal('actionItem')">+ 添加行动项</button>
            <span v-if="actionStats" class="action-stats" style="margin-left:12px;font-size:12px;color:var(--text-tertiary)">
              待办{{actionStats.pending||0}} | 进行中{{actionStats.in_progress||0}} | 已完成{{actionStats.completed||0}} | 逾期{{actionStats.overdue||0}}
            </span>
          </div>
          <table class="table"><thead><tr><th>内容</th><th>负责人</th><th>截止日</th><th>优先级</th><th>状态</th><th>操作</th></tr></thead>
            <tbody><tr v-for="a in actionItems" :key="a.id">
              <td>{{ a.content }}</td><td>{{ a.assignee || '-' }}</td><td>{{ a.dueDate || '-' }}</td>
              <td><span class="badge" :class="priorityBadge(a.priority)">{{ priorityLabel(a.priority) }}</span></td>
              <td><span class="badge" :class="a.status==='completed'?'badge-success':a.status==='in_progress'?'badge-info':'badge-warning'">{{ actionStatusLabel(a.status) }}</span></td>
              <td><button class="btn-ghost btn-xs" @click="handleDelete('actionItem', a.id)">删除</button></td>
            </tr><tr v-if="!actionItems.length"><td colspan="6" class="empty-cell">暂无行动项</td></tr></tbody>
          </table>
        </div>

        <div v-if="activeTab === 'commplans'" class="detail-section">
          <div class="section-header"><button class="btn btn-primary btn-sm" @click="openModal('commPlan')">+ 新建沟通计划</button></div>
          <table class="table"><thead><tr><th>干系人</th><th>频率</th><th>方式</th><th>负责人</th><th>操作</th></tr></thead>
            <tbody><tr v-for="p in commPlans" :key="p.id">
              <td>{{ p.stakeholder }}</td><td>{{ freqLabel(p.frequency) }}</td><td>{{ methodLabel(p.method) }}</td>
              <td>{{ p.owner || '-' }}</td>
              <td><button class="btn-ghost btn-xs" @click="handleDelete('commPlan', p.id)">删除</button></td>
            </tr><tr v-if="!commPlans.length"><td colspan="5" class="empty-cell">暂无沟通计划</td></tr></tbody>
          </table>
        </div>

        <div v-if="activeTab === 'commrecords'" class="detail-section">
          <div class="section-header"><button class="btn btn-primary btn-sm" @click="openModal('commRecord')">+ 记录沟通</button></div>
          <table class="table"><thead><tr><th>对象</th><th>方式</th><th>时间</th><th>摘要</th><th>操作</th></tr></thead>
            <tbody><tr v-for="r in commRecords" :key="r.id">
              <td>{{ r.participantName || r.participant }}</td><td>{{ methodLabel(r.method) }}</td>
              <td>{{ r.commTime?.slice(0,16) || '-' }}</td><td style="max-width:200px">{{ (r.summary||'').slice(0,80) }}</td>
              <td><button class="btn-ghost btn-xs" @click="handleDelete('commRecord', r.id)">删除</button></td>
            </tr><tr v-if="!commRecords.length"><td colspan="5" class="empty-cell">暂无沟通记录</td></tr></tbody>
          </table>
        </div>
      </div>

      <!-- ============================================================ -->
      <!-- CATEGORY: Reports (Weekly / Monthly / Lessons Learned) -->
      <!-- ============================================================ -->
      <div v-if="activeCat === 'reports'">
        <div v-if="activeTab === 'weekly'" class="detail-section">
          <div class="section-header">
            <button class="btn btn-primary btn-sm" @click="autoGenWeekly">🤖 自动生成</button>
            <button class="btn btn-ghost btn-sm" @click="openModal('weeklyReport')">+ 手动创建</button>
          </div>
          <table class="table"><thead><tr><th>报告期</th><th>摘要</th><th>任务完成</th><th>风险数</th><th>状态</th><th>操作</th></tr></thead>
            <tbody><tr v-for="r in weeklyReports" :key="r.id">
              <td>{{ r.weekLabel || r.reportPeriod || '-' }}</td>
              <td style="max-width:200px">{{ (r.summary||'').slice(0,80) }}</td>
              <td>{{ r.tasksCompleted||0 }}/{{ (r.tasksCompleted||0)+(r.tasksInProgress||0)+(r.tasksPending||0) }}</td>
              <td>{{ r.risksCount || 0 }}</td>
              <td><span class="badge" :class="r.status==='submitted'?'badge-info':r.status==='approved'?'badge-success':'badge-default'">{{ reportStatusLabel(r.status) }}</span></td>
              <td>
                <button class="btn-ghost btn-xs" @click="handleAction('weeklyReport','submit',r.id)" v-if="r.status==='draft'">提交</button>
                <button class="btn-ghost btn-xs" @click="handleDelete('weeklyReport', r.id)">删除</button>
              </td>
            </tr><tr v-if="!weeklyReports.length"><td colspan="6" class="empty-cell">暂无周报</td></tr></tbody>
          </table>
        </div>

        <div v-if="activeTab === 'monthly'" class="detail-section">
          <div class="section-header">
            <button class="btn btn-primary btn-sm" @click="autoGenMonthly">🤖 自动生成</button>
            <button class="btn btn-ghost btn-sm" @click="openModal('monthlyReport')">+ 手动创建</button>
          </div>
          <table class="table"><thead><tr><th>报告期</th><th>EVM</th><th>里程碑</th><th>风险趋势</th><th>状态</th><th>操作</th></tr></thead>
            <tbody><tr v-for="r in monthlyReports" :key="r.id">
              <td>{{ r.reportPeriod || '-' }}</td>
              <td>
                <span class="evm-badge" :class="(r.cpi||1)>=1?'evm-good':'evm-bad'">CPI:{{ (r.cpi||1).toFixed(2) }}</span>
                <span class="evm-badge" :class="(r.spi||1)>=1?'evm-good':'evm-bad'">SPI:{{ (r.spi||1).toFixed(2) }}</span>
              </td>
              <td>{{ (r.milestonesReached||[]).length }}个</td>
              <td>{{ formatRiskTrend(r.riskTrend) }}</td>
              <td><span class="badge" :class="r.status==='submitted'?'badge-info':r.status==='approved'?'badge-success':'badge-default'">{{ reportStatusLabel(r.status) }}</span></td>
              <td>
                <button class="btn-ghost btn-xs" @click="handleAction('monthlyReport','submit',r.id)" v-if="r.status==='draft'">提交</button>
                <button class="btn-ghost btn-xs" @click="handleDelete('monthlyReport', r.id)">删除</button>
              </td>
            </tr><tr v-if="!monthlyReports.length"><td colspan="6" class="empty-cell">暂无月报</td></tr></tbody>
          </table>
        </div>

        <div v-if="activeTab === 'lessons'" class="detail-section">
          <div class="section-header"><button class="btn btn-primary btn-sm" @click="openModal('lesson')">+ 记录经验教训</button></div>
          <table class="table"><thead><tr><th>标题</th><th>分类</th><th>影响</th><th>阶段</th><th>操作</th></tr></thead>
            <tbody><tr v-for="l in lessons" :key="l.id">
              <td>{{ l.title }}</td><td>{{ l.category || '-' }}</td>
              <td><span class="badge" :class="l.impact==='positive'?'badge-success':'badge-warning'">{{ l.impact==='positive'?'正面':'负面' }}</span></td>
              <td>{{ l.phase || '-' }}</td>
              <td><button class="btn-ghost btn-xs" @click="handleDelete('lesson', l.id)">删除</button></td>
            </tr><tr v-if="!lessons.length"><td colspan="5" class="empty-cell">暂无记录</td></tr></tbody>
          </table>
        </div>
      </div>

      <!-- ============================================================ -->
      <!-- CATEGORY: Finance (Cost Budgets / Cost Entries / EVM) -->
      <!-- ============================================================ -->
      <div v-if="activeCat === 'finance'">
        <div v-if="activeTab === 'costbudgets'" class="detail-section">
          <div class="section-header"><button class="btn btn-primary btn-sm" @click="openModal('costBudget')">+ 新建预算</button></div>
          <table class="table"><thead><tr><th>类别</th><th>预算金额</th><th>已支出</th><th>剩余</th><th>周期</th><th>操作</th></tr></thead>
            <tbody><tr v-for="b in costBudgets" :key="b.id">
              <td>{{ b.category || '-' }}</td><td>¥{{ (b.budgetAmount||0).toLocaleString() }}</td>
              <td>¥{{ (b.spentAmount||0).toLocaleString() }}</td>
              <td :class="(b.budgetAmount-b.spentAmount)<0?'text-danger':''">¥{{ ((b.budgetAmount||0)-(b.spentAmount||0)).toLocaleString() }}</td>
              <td>{{ b.period || '-' }}</td>
              <td><button class="btn-ghost btn-xs" @click="handleDelete('costBudget', b.id)">删除</button></td>
            </tr><tr v-if="!costBudgets.length"><td colspan="6" class="empty-cell">暂无预算</td></tr></tbody>
          </table>
        </div>

        <div v-if="activeTab === 'costentries'" class="detail-section">
          <div class="section-header"><button class="btn btn-primary btn-sm" @click="openModal('costEntry')">+ 记录支出</button></div>
          <table class="table"><thead><tr><th>类别</th><th>金额</th><th>类型</th><th>日期</th><th>操作</th></tr></thead>
            <tbody><tr v-for="e in costEntries" :key="e.id">
              <td>{{ e.category || '-' }}</td><td>¥{{ (e.amount||0).toLocaleString() }}</td>
              <td><span class="badge" :class="e.entryType==='actual'?'badge-info':'badge-default'">{{ e.entryType==='actual'?'实际':'计划' }}</span></td>
              <td>{{ e.entryDate || '-' }}</td>
              <td><button class="btn-ghost btn-xs" @click="handleDelete('costEntry', e.id)">删除</button></td>
            </tr><tr v-if="!costEntries.length"><td colspan="5" class="empty-cell">暂无支出</td></tr></tbody>
          </table>
        </div>

        <div v-if="activeTab === 'evm'" class="detail-section">
          <div class="section-header"><button class="btn btn-ghost btn-sm" @click="loadEVM">🔄 刷新EVM</button></div>
          <div v-if="evmData" class="evm-dashboard">
            <div class="evm-cards">
              <div class="evm-card"><div class="evm-big">{{ (evmData.pv||0).toLocaleString() }}</div><div class="evm-label">PV 计划价值</div></div>
              <div class="evm-card"><div class="evm-big">{{ (evmData.ev||0).toLocaleString() }}</div><div class="evm-label">EV 挣值</div></div>
              <div class="evm-card"><div class="evm-big">{{ (evmData.ac||0).toLocaleString() }}</div><div class="evm-label">AC 实际成本</div></div>
              <div class="evm-card"><div class="evm-big" :class="(evmData.cpi||1)>=1?'text-success':'text-danger'">{{ (evmData.cpi||1).toFixed(2) }}</div><div class="evm-label">CPI 成本绩效</div></div>
              <div class="evm-card"><div class="evm-big" :class="(evmData.spi||1)>=1?'text-success':'text-danger'">{{ (evmData.spi||1).toFixed(2) }}</div><div class="evm-label">SPI 进度绩效</div></div>
              <div class="evm-card"><div class="evm-big">{{ (evmData.eac||0).toLocaleString() }}</div><div class="evm-label">EAC 完工估算</div></div>
              <div class="evm-card"><div class="evm-big">{{ (evmData.bac||0).toLocaleString() }}</div><div class="evm-label">BAC 预算总额</div></div>
              <div class="evm-card"><div class="evm-big">{{ (evmData.etc||0).toLocaleString() }}</div><div class="evm-label">ETC 完工尚需</div></div>
              <div class="evm-card"><div class="evm-big" :class="(evmData.vac||0)>=0?'text-success':'text-danger'">{{ (evmData.vac||0).toLocaleString() }}</div><div class="evm-label">VAC 完工偏差</div></div>
              <div class="evm-card"><div class="evm-big" :class="(evmData.tcpi||0)>=1?'text-success':'text-danger'">{{ (evmData.tcpi||0).toFixed(2) }}</div><div class="evm-label">TCPI 完工绩效</div></div>
            </div>
          </div>
          <div v-else class="empty-state">点击刷新加载EVM数据</div>
        </div>
      </div>

      <!-- ============================================================ -->
      <!-- CATEGORY: Quality (Checklists / Stage Gates / Metrics) -->
      <!-- ============================================================ -->
      <div v-if="activeCat === 'quality'">
        <div v-if="activeTab === 'qchecklists'" class="detail-section">
          <div class="section-header"><button class="btn btn-primary btn-sm" @click="openModal('qChecklist')">+ 新建清单</button></div>
          <table class="table"><thead><tr><th>里程碑节点</th><th>检查项数</th><th>通过率</th><th>状态</th><th>操作</th></tr></thead>
            <tbody><tr v-for="q in qChecklists" :key="q.id">
              <td>{{ q.milestoneName || q.milestoneId }}</td>
              <td>{{ (q.items||[]).length }}</td>
              <td>{{ q.passRate || 0 }}%</td>
              <td><span class="badge" :class="q.status==='passed'?'badge-success':q.status==='failed'?'badge-danger':'badge-warning'">{{ qCheckStatusLabel(q.status) }}</span></td>
              <td><button class="btn-ghost btn-xs" @click="handleDelete('qChecklist', q.id)">删除</button></td>
            </tr><tr v-if="!qChecklists.length"><td colspan="5" class="empty-cell">暂无清单</td></tr></tbody>
          </table>
        </div>

        <div v-if="activeTab === 'stagegates'" class="detail-section">
          <div class="section-header"><button class="btn btn-primary btn-sm" @click="openModal('stageGate')">+ 阶段门检查</button></div>
          <table class="table"><thead><tr><th>阶段门</th><th>类型</th><th>QA审批</th><th>PM审批</th><th>状态</th><th>操作</th></tr></thead>
            <tbody><tr v-for="s in stageGates" :key="s.id">
              <td>{{ s.gateName || '-' }}</td><td>{{ gateTypeLabel(s.gateType) }}</td>
              <td><span class="badge" :class="s.qaApproved?'badge-success':'badge-default'">{{ s.qaApproved?'已通过':'待审批' }}</span></td>
              <td><span class="badge" :class="s.pmApproved?'badge-success':'badge-default'">{{ s.pmApproved?'已通过':'待审批' }}</span></td>
              <td><span class="badge" :class="s.status==='passed'?'badge-success':s.status==='failed'?'badge-danger':'badge-warning'">{{ gateStatusLabel(s.status) }}</span></td>
              <td>
                <button class="btn-ghost btn-xs" @click="handleAction('stageGate','qa',s.id)" v-if="!s.qaApproved">QA通过</button>
                <button class="btn-ghost btn-xs" @click="handleAction('stageGate','pm',s.id)" v-if="s.qaApproved&&!s.pmApproved">PM通过</button>
                <button class="btn-ghost btn-xs" @click="handleDelete('stageGate', s.id)">删除</button>
              </td>
            </tr><tr v-if="!stageGates.length"><td colspan="6" class="empty-cell">暂无检查</td></tr></tbody>
          </table>
        </div>

        <div v-if="activeTab === 'qmetrics'" class="detail-section">
          <div class="section-header"><button class="btn btn-primary btn-sm" @click="openModal('qMetric')">+ 记录指标</button></div>
          <table class="table"><thead><tr><th>指标名</th><th>目标值</th><th>实际值</th><th>偏差</th><th>日期</th><th>操作</th></tr></thead>
            <tbody><tr v-for="m in qMetrics" :key="m.id">
              <td>{{ m.metricName }}</td><td>{{ m.targetValue }}</td><td>{{ m.actualValue }}</td>
              <td :class="(m.actualValue-m.targetValue)<0?'text-danger':''">{{ ((m.actualValue||0)-(m.targetValue||0)).toFixed(2) }}</td>
              <td>{{ m.recordDate || '-' }}</td>
              <td><button class="btn-ghost btn-xs" @click="handleDelete('qMetric', m.id)">删除</button></td>
            </tr><tr v-if="!qMetrics.length"><td colspan="6" class="empty-cell">暂无指标</td></tr></tbody>
          </table>
        </div>
      </div>

      <!-- ============================================================ -->
      <!-- CATEGORY: Resources (Resource Allocations / Performance) -->
      <!-- ============================================================ -->
      <div v-if="activeCat === 'resources'">
        <div v-if="activeTab === 'resources'" class="detail-section">
          <div class="section-header"><button class="btn btn-primary btn-sm" @click="openModal('resource')">+ 分配资源</button></div>
          <table class="table"><thead><tr><th>人员</th><th>角色</th><th>分配率</th><th>开始</th><th>结束</th><th>操作</th></tr></thead>
            <tbody><tr v-for="r in resources" :key="r.id">
              <td>{{ r.userName || r.userId }}</td><td>{{ r.role || '-' }}</td>
              <td>
                <div class="util-bar"><div class="util-fill" :style="{width: (r.allocationPct||0)+'%', background: (r.allocationPct||0)>90?'#ef4444':(r.allocationPct||0)>70?'#f59e0b':'#22c55e'}"></div></div>
                <span style="font-size:11px">{{ r.allocationPct || 0 }}%</span>
              </td>
              <td>{{ r.startDate || '-' }}</td><td>{{ r.endDate || '-' }}</td>
              <td><button class="btn-ghost btn-xs" @click="handleDelete('resource', r.id)">删除</button></td>
            </tr><tr v-if="!resources.length"><td colspan="6" class="empty-cell">暂无分配</td></tr></tbody>
          </table>
        </div>

        <div v-if="activeTab === 'perf'" class="detail-section">
          <div class="section-header"><button class="btn btn-primary btn-sm" @click="openModal('perfReview')">+ 新建评估</button></div>
          <table class="table"><thead><tr><th>评估对象</th><th>周期</th><th>总分</th><th>状态</th><th>操作</th></tr></thead>
            <tbody><tr v-for="p in perfReviews" :key="p.id">
              <td>{{ p.reviewTarget || p.revieweeId }}</td><td>{{ perfPeriodLabel(p.period) }}</td>
              <td>{{ p.totalScore || '-' }}</td>
              <td><span class="badge" :class="p.status==='confirmed'?'badge-success':'badge-warning'">{{ p.status==='confirmed'?'已确认':'草稿' }}</span></td>
              <td><button class="btn-ghost btn-xs" @click="handleDelete('perfReview', p.id)">删除</button></td>
            </tr><tr v-if="!perfReviews.length"><td colspan="5" class="empty-cell">暂无评估</td></tr></tbody>
          </table>
        </div>
      </div>

      <!-- ============================================================ -->
      <!-- CATEGORY: Delivery & Acceptance（增量4） -->
      <!-- ============================================================ -->
      <div v-if="activeCat === 'delivery'">
        <!-- 项目团队 -->
        <div v-if="activeTab === 'members'" class="detail-section">
          <div class="section-header"><button class="btn btn-primary btn-sm" @click="openModal('member')">+ 添加成员</button></div>
          <table class="table"><thead><tr><th>成员</th><th>角色</th><th>职责</th><th>分配率</th><th>进场</th><th>退场</th><th>操作</th></tr></thead>
            <tbody><tr v-for="m in members" :key="m.id">
              <td>{{ m.userName || m.userId }}</td><td>{{ m.role || '-' }}</td><td>{{ m.responsibility || '-' }}</td>
              <td>{{ m.allocationPct != null ? m.allocationPct + '%' : '-' }}</td>
              <td>{{ m.joinDate || '-' }}</td><td>{{ m.leaveDate || '-' }}</td>
              <td><button class="btn-ghost btn-xs" @click="handleDelete('member', m.id)">移除</button></td>
            </tr><tr v-if="!members.length"><td colspan="7" class="empty-cell">暂无团队成员</td></tr></tbody>
          </table>
        </div>

        <!-- 测试用例 -->
        <div v-if="activeTab === 'testcases'" class="detail-section">
          <div class="section-header"><button class="btn btn-primary btn-sm" @click="openModal('testCase')">+ 新建用例</button></div>
          <table class="table"><thead><tr><th>用例</th><th>模块</th><th>优先级</th><th>类型</th><th>结果</th><th>操作</th></tr></thead>
            <tbody><tr v-for="t in testCases" :key="t.id">
              <td>{{ t.title }}</td><td>{{ t.module || '-' }}</td>
              <td><span class="badge" :class="L.priorityBadge(t.priority)">{{ L.priority(t.priority) }}</span></td>
              <td>{{ { functional: '功能', interface: '接口', performance: '性能', security: '安全', compatibility: '兼容性', regression: '回归' }[t.testType] || t.testType || '-' }}</td>
              <td><span class="badge" :class="{ passed: 'badge-success', failed: 'badge-danger', blocked: 'badge-warning' }[t.result] || 'badge-default'">{{ { passed: '通过', failed: '失败', blocked: '阻塞' }[t.result] || '未执行' }}</span></td>
              <td>
                <button v-if="t.result !== 'passed'" class="btn-ghost btn-xs" @click="execTestCase(t, 'passed')">通过</button>
                <button v-if="t.result !== 'failed'" class="btn-ghost btn-xs" @click="execTestCase(t, 'failed')">失败</button>
                <button class="btn-ghost btn-xs" @click="handleDelete('testCase', t.id)">删除</button>
              </td>
            </tr><tr v-if="!testCases.length"><td colspan="6" class="empty-cell">暂无测试用例</td></tr></tbody>
          </table>
        </div>

        <!-- 缺陷管理 -->
        <div v-if="activeTab === 'bugs'" class="detail-section">
          <div class="section-header">
            <span style="font-size:12px;color:var(--text-tertiary);margin-right:auto">致命/严重缺陷创建时即时通知 PM 与管理层（A10-06）</span>
            <button class="btn btn-primary btn-sm" @click="openModal('bug')">+ 登记缺陷</button>
          </div>
          <table class="table"><thead><tr><th>标题</th><th>严重级</th><th>状态</th><th>报告人</th><th>处理人</th><th>操作</th></tr></thead>
            <tbody><tr v-for="b in bugs" :key="b.id">
              <td>{{ b.title }}</td>
              <td><span class="badge" :class="{ fatal: 'badge-danger', critical: 'badge-danger', major: 'badge-warning', minor: 'badge-default' }[b.severity] || 'badge-default'">{{ { fatal: '致命', critical: '严重', major: '较重', minor: '轻微' }[b.severity] || b.severity }}</span></td>
              <td><span class="badge" :class="{ open: 'badge-danger', fixing: 'badge-warning', fixed: 'badge-info', verified: 'badge-success', closed: 'badge-success' }[b.status] || 'badge-default'">{{ bugStatusLabel(b.status) }}</span></td>
              <td>{{ b.reporterName || '-' }}</td><td>{{ b.assigneeName || '-' }}</td>
              <td>
                <button v-if="b.status === 'open'" class="btn-ghost btn-xs" @click="updateBugStatus(b, 'fixing')">开始修复</button>
                <button v-if="b.status === 'fixing'" class="btn-ghost btn-xs" @click="updateBugStatus(b, 'fixed')">已修复</button>
                <button v-if="b.status === 'fixed'" class="btn-ghost btn-xs" @click="updateBugStatus(b, 'verified')">验证通过</button>
                <button v-if="b.status === 'verified'" class="btn-ghost btn-xs" @click="updateBugStatus(b, 'closed')">关闭</button>
                <button class="btn-ghost btn-xs" @click="handleDelete('bug', b.id)">删除</button>
              </td>
            </tr><tr v-if="!bugs.length"><td colspan="6" class="empty-cell">暂无缺陷</td></tr></tbody>
          </table>
        </div>

        <!-- 部署发布 -->
        <div v-if="activeTab === 'deployments'" class="detail-section">
          <div class="section-header"><button class="btn btn-primary btn-sm" @click="openModal('deployment')">+ 登记部署</button></div>
          <table class="table"><thead><tr><th>版本</th><th>环境</th><th>日期</th><th>执行人</th><th>状态</th><th>结果</th><th>操作</th></tr></thead>
            <tbody><tr v-for="d in deployments" :key="d.id">
              <td>{{ d.version }}</td>
              <td>{{ { development: '开发', testing: '测试', staging: '预发', production: '生产' }[d.environment] || d.environment || '-' }}</td>
              <td>{{ d.deploymentDate || '-' }}</td><td>{{ d.deployedBy || '-' }}</td>
              <td><span class="badge" :class="{ planned: 'badge-default', deploying: 'badge-info', completed: 'badge-success', failed: 'badge-danger', rolled_back: 'badge-warning' }[d.status] || 'badge-default'">{{ { planned: '已计划', deploying: '部署中', completed: '已完成', failed: '失败', rolled_back: '已回滚' }[d.status] || d.status }}</span></td>
              <td>{{ d.result || '-' }}</td>
              <td><button class="btn-ghost btn-xs" @click="handleDelete('deployment', d.id)">删除</button></td>
            </tr><tr v-if="!deployments.length"><td colspan="7" class="empty-cell">暂无部署记录</td></tr></tbody>
          </table>
        </div>

        <!-- 培训记录 -->
        <div v-if="activeTab === 'training'" class="detail-section">
          <div class="section-header"><button class="btn btn-primary btn-sm" @click="openModal('training')">+ 登记培训</button></div>
          <table class="table"><thead><tr><th>主题</th><th>类型</th><th>日期</th><th>讲师</th><th>人数</th><th>考核通过率</th><th>操作</th></tr></thead>
            <tbody><tr v-for="t in trainings" :key="t.id">
              <td>{{ t.title }}</td>
              <td>{{ { admin: '管理员培训', business: '业务用户培训', operation: '运维培训', other: '其他' }[t.trainingType] || t.trainingType || '-' }}</td>
              <td>{{ t.trainingDate || '-' }}</td><td>{{ t.trainer || '-' }}</td>
              <td>{{ t.participantCount != null ? t.participantCount : '-' }}</td>
              <td>{{ t.passRate != null ? t.passRate + '%' : '-' }}</td>
              <td><button class="btn-ghost btn-xs" @click="handleDelete('training', t.id)">删除</button></td>
            </tr><tr v-if="!trainings.length"><td colspan="7" class="empty-cell">暂无培训记录</td></tr></tbody>
          </table>
        </div>

        <!-- 验收交付 -->
        <div v-if="activeTab === 'acceptances'" class="detail-section">
          <div class="section-header">
            <span style="font-size:12px;color:var(--text-tertiary);margin-right:auto">验收通过后自动创建开票申请并通知（付款条件达成）</span>
            <button v-perm="'project:accept'" class="btn btn-primary btn-sm" @click="openModal('acceptance')">+ 发起验收</button>
          </div>
          <table class="table"><thead><tr><th>名称</th><th>类型</th><th>计划日期</th><th>实际日期</th><th>状态</th><th>结论</th><th>操作</th></tr></thead>
            <tbody><tr v-for="a in acceptances" :key="a.id">
              <td>{{ a.name }}</td>
              <td>{{ { preliminary: '初验', final: '终验', phase: '阶段验收', trial: '试运行验收' }[a.acceptanceType] || a.acceptanceType || '-' }}</td>
              <td>{{ a.plannedDate || '-' }}</td><td>{{ a.actualDate || '-' }}</td>
              <td><span class="badge" :class="{ pending: 'badge-default', in_progress: 'badge-info', passed: 'badge-success', failed: 'badge-danger', conditional: 'badge-warning' }[a.status] || 'badge-default'">{{ { pending: '待验收', in_progress: '验收中', passed: '已通过', failed: '未通过', conditional: '有条件通过' }[a.status] || a.status }}</span></td>
              <td>{{ a.conclusion || '-' }}</td>
              <td>
                <button v-if="a.status === 'pending' || a.status === 'in_progress'" class="btn-ghost btn-xs" @click="updateAcceptanceStatus(a, 'passed')">通过</button>
                <button v-if="a.status === 'pending' || a.status === 'in_progress'" class="btn-ghost btn-xs" @click="updateAcceptanceStatus(a, 'failed')">不通过</button>
                <button class="btn-ghost btn-xs" @click="handleDelete('acceptance', a.id)">删除</button>
              </td>
            </tr><tr v-if="!acceptances.length"><td colspan="7" class="empty-cell">暂无验收记录</td></tr></tbody>
          </table>
        </div>

        <!-- 交付物移交 -->
        <div v-if="activeTab === 'transfer'" class="detail-section">
          <div class="section-header">
            <button class="btn btn-primary btn-sm" @click="openModal('deliverableTransfer')">+ 新建移交单</button>
          </div>
          <table class="table"><thead><tr><th>标题</th><th>类型</th><th>移交方</th><th>接收方</th><th>状态</th><th>移交日期</th><th>操作</th></tr></thead>
            <tbody><tr v-for="t in deliverableTransfers" :key="t.id">
              <td>{{ t.title }}</td>
              <td>{{ { internal: '内部', external: '外部' }[t.transferType] || t.transferType }}</td>
              <td>{{ t.fromParty || '-' }}</td>
              <td>{{ t.toParty || '-' }}</td>
              <td><span class="badge" :class="{ draft: 'badge-default', submitted: 'badge-info', accepted: 'badge-success', rejected: 'badge-danger' }[t.status] || 'badge-default'">{{ { draft: '草稿', submitted: '已提交', accepted: '已接收', rejected: '已拒绝' }[t.status] || t.status }}</span></td>
              <td>{{ t.transferDate ? t.transferDate.slice(0, 10) : '-' }}</td>
              <td>
                <button v-if="t.status === 'draft'" class="btn-ghost btn-xs" @click="submitTransfer(t.id)">提交</button>
                <button v-if="t.status === 'submitted'" class="btn-ghost btn-xs" @click="acceptTransfer(t.id)">接收</button>
                <button v-if="t.status === 'submitted'" class="btn-ghost btn-xs" @click="rejectTransfer(t.id)">拒绝</button>
                <button class="btn-ghost btn-xs" @click="viewTransferItems(t.id)">检查项</button>
              </td>
            </tr><tr v-if="!deliverableTransfers.length"><td colspan="7" class="empty-cell">暂无移交单</td></tr></tbody>
          </table>
        </div>

        <!-- 需求管理 -->
        <div v-if="activeTab === 'requirements'" class="detail-section">
          <div class="section-header">
            <button class="btn btn-primary btn-sm" @click="openModal('projectRequirement')">+ 新建需求</button>
            <button class="btn btn-sm" style="margin-left:8px" @click="baselineReqs">锁定基线</button>
            <button class="btn btn-sm" style="margin-left:8px" @click="refreshTab('traceMatrix')">追踪矩阵</button>
          </div>
          <table class="table"><thead><tr><th>标题</th><th>类型</th><th>优先级</th><th>状态</th><th>版本</th><th>来源</th><th>操作</th></tr></thead>
            <tbody><tr v-for="r in projectRequirements" :key="r.id">
              <td>{{ r.title }}</td>
              <td>{{ { feature: '功能', nonfunc: '非功能', constraint: '约束' }[r.type] || r.type || '-' }}</td>
              <td><span class="badge" :class="L.priorityBadge(r.priority)">{{ L.priority(r.priority) }}</span></td>
              <td><span class="badge" :class="{ draft: 'badge-default', in_review: 'badge-warning', baselined: 'badge-info', changed: 'badge-danger' }[r.status] || 'badge-default'">{{ { draft: '草稿', in_review: '评审中', baselined: '已基线', changed: '已变更' }[r.status] || r.status }}</span></td>
              <td>{{ r.version || '-' }}</td>
              <td>{{ r.source || '-' }}</td>
              <td>
                <button v-if="r.status === 'draft'" class="btn-ghost btn-xs" @click="reviewReq(r)">提交评审</button>
                <button class="btn-ghost btn-xs" @click="handleDelete('projectRequirement', r.id)">删除</button>
              </td>
            </tr><tr v-if="!projectRequirements.length"><td colspan="7" class="empty-cell">暂无需求</td></tr></tbody>
          </table>
          <div v-if="reqBaselines.length" style="margin-top:16px">
            <h4 style="font-size:13px;margin-bottom:8px">基线版本</h4>
            <table class="table"><thead><tr><th>版本</th><th>锁定时间</th><th>锁定人</th></tr></thead>
              <tbody><tr v-for="b in reqBaselines" :key="b.id">
                <td>{{ b.version }}</td><td>{{ b.lockedAt }}</td><td>{{ b.lockedBy || '-' }}</td>
              </tr></tbody>
            </table>
          </div>
          <div v-if="traceMatrix.value?.links?.length" style="margin-top:16px">
            <h4 style="font-size:13px;margin-bottom:8px">追踪关系</h4>
            <table class="table"><thead><tr><th>源需求</th><th>目标需求</th><th>关系</th></tr></thead>
              <tbody><tr v-for="l in traceMatrix.links" :key="l.id">
                <td>{{ traceMatrix.requirements.find(r => r.id === l.sourceId)?.title || l.sourceId }}</td>
                <td>{{ traceMatrix.requirements.find(r => r.id === l.targetId)?.title || l.targetId }}</td>
                <td>{{ { derive: '派生', depend: '依赖', conflict: '冲突', test: '测试' }[l.type] || l.type }}</td>
              </tr></tbody>
            </table>
          </div>
        </div>

        <!-- 测试计划 -->
        <div v-if="activeTab === 'testplans'" class="detail-section">
          <div class="section-header"><button class="btn btn-primary btn-sm" @click="openModal('testPlan')">+ 新建测试计划</button></div>
          <table class="table"><thead><tr><th>名称</th><th>范围</th><th>环境</th><th>开始</th><th>结束</th><th>状态</th><th>操作</th></tr></thead>
            <tbody><tr v-for="tp in testPlans" :key="tp.id">
              <td>{{ tp.name }}</td><td>{{ tp.scope || '-' }}</td><td>{{ tp.environment || '-' }}</td>
              <td>{{ tp.startDate || '-' }}</td><td>{{ tp.endDate || '-' }}</td>
              <td><span class="badge" :class="{ draft: 'badge-default', active: 'badge-info', completed: 'badge-success' }[tp.status] || 'badge-default'">{{ { draft: '草稿', active: '执行中', completed: '已完成' }[tp.status] || tp.status }}</span></td>
              <td><button class="btn-ghost btn-xs" @click="handleDelete('testPlan', tp.id)">删除</button></td>
            </tr><tr v-if="!testPlans.length"><td colspan="7" class="empty-cell">暂无测试计划</td></tr></tbody>
          </table>
        </div>

        <!-- 测试环境 -->
        <div v-if="activeTab === 'testenvs'" class="detail-section">
          <div class="section-header"><button class="btn btn-primary btn-sm" @click="openModal('testEnv')">+ 新建测试环境</button></div>
          <table class="table"><thead><tr><th>名称</th><th>类型</th><th>URL</th><th>状态</th><th>操作</th></tr></thead>
            <tbody><tr v-for="te in testEnvironments" :key="te.id">
              <td>{{ te.name }}</td>
              <td>{{ { dev: '开发', test: '测试', staging: '预发', prod: '生产' }[te.envType] || te.envType || '-' }}</td>
              <td>{{ te.url || '-' }}</td>
              <td><span class="badge" :class="{ active: 'badge-success', inactive: 'badge-default' }[te.status] || 'badge-default'">{{ te.status === 'active' ? '启用' : '停用' }}</span></td>
              <td><button class="btn-ghost btn-xs" @click="handleDelete('testEnv', te.id)">删除</button></td>
            </tr><tr v-if="!testEnvironments.length"><td colspan="5" class="empty-cell">暂无测试环境</td></tr></tbody>
          </table>
        </div>

        <!-- 测试报告 -->
        <div v-if="activeTab === 'testreports'" class="detail-section">
          <div class="section-header"><button class="btn btn-primary btn-sm" @click="genTestReport">生成测试报告</button></div>
          <table class="table"><thead><tr><th>摘要</th><th>总用例</th><th>通过</th><th>失败</th><th>阻塞</th><th>跳过</th><th>通过率</th><th>生成时间</th></tr></thead>
            <tbody><tr v-for="r in testReports" :key="r.id">
              <td>{{ r.summary || '-' }}</td><td>{{ r.totalCases }}</td><td style="color:var(--success-color)">{{ r.passed }}</td>
              <td style="color:var(--danger-color)">{{ r.failed }}</td><td style="color:var(--warning-color)">{{ r.blocked }}</td>
              <td>{{ r.skipped }}</td><td>{{ r.passRate?.toFixed(1) }}%</td><td>{{ r.generatedAt }}</td>
            </tr><tr v-if="!testReports.length"><td colspan="8" class="empty-cell">暂无测试报告</td></tr></tbody>
          </table>
        </div>

        <!-- 上线检查清单 -->
        <div v-if="activeTab === 'deploychecklists'" class="detail-section">
          <div class="section-header"><button class="btn btn-primary btn-sm" @click="openModal('deployChecklist')">+ 添加检查项</button></div>
          <table class="table"><thead><tr><th>检查项</th><th>状态</th><th>检查人</th><th>检查时间</th><th>操作</th></tr></thead>
            <tbody><tr v-for="cl in deployChecklists" :key="cl.id">
              <td>{{ cl.item }}</td>
              <td><span class="badge" :class="{ checked: 'badge-success', unchecked: 'badge-default' }[cl.checkStatus] || 'badge-default'">{{ cl.checkStatus === 'checked' ? '已检查' : '未检查' }}</span></td>
              <td>{{ cl.checkedBy || '-' }}</td><td>{{ cl.checkedAt || '-' }}</td>
              <td>
                <button v-if="cl.checkStatus !== 'checked'" class="btn-ghost btn-xs" @click="toggleChecklist(cl)">勾选</button>
                <button class="btn-ghost btn-xs" @click="handleDelete('deployChecklist', cl.id)">删除</button>
              </td>
            </tr><tr v-if="!deployChecklists.length"><td colspan="5" class="empty-cell">暂无检查项</td></tr></tbody>
          </table>
        </div>

        <!-- 回滚方案 -->
        <div v-if="activeTab === 'rollbackplans'" class="detail-section">
          <div class="section-header"><button class="btn btn-primary btn-sm" @click="openModal('rollbackPlan')">+ 新建回滚方案</button></div>
          <table class="table"><thead><tr><th>关联部署</th><th>触发条件</th><th>预计耗时</th><th>负责人</th></tr></thead>
            <tbody><tr v-for="rp in rollbackPlansData" :key="rp.id">
              <td>{{ rp.deploymentId || '-' }}</td><td>{{ rp.triggerCondition || '-' }}</td>
              <td>{{ rp.estimatedDuration || '-' }}</td><td>{{ rp.responsibleId || '-' }}</td>
            </tr><tr v-if="!rollbackPlansData.length"><td colspan="4" class="empty-cell">暂无回滚方案</td></tr></tbody>
          </table>
        </div>
      </div>
    </template>

    <!-- 结项与工时 -->
    <template v-if="activeCat === 'closure'">
        <!-- 项目工时 -->
        <div v-if="activeTab === 'timesheet'" class="detail-section">
          <div class="section-header">
            <button class="btn btn-primary btn-sm" @click="openModal('timeEntry')">+ 填报工时</button>
          </div>
          <div v-if="timeSummary" style="display:flex;gap:16px;margin-bottom:12px">
            <div class="stat-card" style="padding:8px 16px"><span style="font-size:12px;color:var(--text-tertiary)">总工时</span><strong>{{ timeSummary.total?.toFixed(1) }}h</strong></div>
          </div>
          <table class="table"><thead><tr><th>日期</th><th>人员</th><th>工时</th><th>描述</th><th>状态</th><th>操作</th></tr></thead>
            <tbody><tr v-for="te in timeEntries" :key="te.id">
              <td>{{ te.date }}</td><td>{{ te.userName || te.userId }}</td>
              <td>{{ te.hours }}h</td><td>{{ te.description || '-' }}</td>
              <td><span class="badge" :class="{ pending: 'badge-default', approved: 'badge-success', rejected: 'badge-danger' }[te.status] || 'badge-default'">{{ { pending: '待审批', approved: '已通过', rejected: '已驳回' }[te.status] || te.status }}</span></td>
              <td>
                <button v-if="te.status === 'pending'" class="btn-ghost btn-xs" @click="approveTE(te, 'approved')">通过</button>
                <button v-if="te.status === 'pending'" class="btn-ghost btn-xs" @click="approveTE(te, 'rejected')">驳回</button>
                <button class="btn-ghost btn-xs" @click="handleDelete('timeEntry', te.id)">删除</button>
              </td>
            </tr><tr v-if="!timeEntries.length"><td colspan="6" class="empty-cell">暂无工时记录</td></tr></tbody>
          </table>
        </div>

        <!-- 采购管理 -->
        <div v-if="activeTab === 'procurements'" class="detail-section">
          <div class="section-header"><button class="btn btn-primary btn-sm" @click="openModal('procurement')">+ 新建采购</button></div>
          <table class="table"><thead><tr><th>采购项</th><th>数量</th><th>单价</th><th>总额</th><th>供应商</th><th>状态</th><th>操作</th></tr></thead>
            <tbody><tr v-for="p in procurements" :key="p.id">
              <td>{{ p.item }}</td><td>{{ p.quantity }}</td><td>{{ p.unitPrice?.toFixed(2) }}</td>
              <td>{{ p.totalAmount?.toFixed(2) }}</td><td>{{ p.vendor || '-' }}</td>
              <td><span class="badge" :class="{ planned: 'badge-default', ordered: 'badge-info', received: 'badge-success' }[p.status] || 'badge-default'">{{ { planned: '计划', ordered: '已下单', received: '已到货' }[p.status] || p.status }}</span></td>
              <td>
                <button v-if="p.status === 'planned'" class="btn-ghost btn-xs" @click="updateProcStatus(p, 'ordered')">下单</button>
                <button v-if="p.status === 'ordered'" class="btn-ghost btn-xs" @click="updateProcStatus(p, 'received')">到货</button>
                <button class="btn-ghost btn-xs" @click="handleDelete('procurement', p.id)">删除</button>
              </td>
            </tr><tr v-if="!procurements.length"><td colspan="7" class="empty-cell">暂无采购记录</td></tr></tbody>
          </table>
        </div>

        <!-- 结项管理 -->
        <div v-if="activeTab === 'projectclosure'" class="detail-section">
          <div class="section-header"><button v-perm="'project:close'" class="btn btn-primary btn-sm" @click="openModal('closure')">+ 申请结项</button></div>
          <table class="table"><thead><tr><th>状态</th><th>申请人</th><th>申请时间</th><th>审批人</th><th>审批时间</th><th>摘要</th><th>操作</th></tr></thead>
            <tbody><tr v-for="cl in closures" :key="cl.id">
              <td><span class="badge" :class="{ draft: 'badge-default', submitted: 'badge-warning', approved: 'badge-success' }[cl.status] || 'badge-default'">{{ { draft: '草稿', submitted: '已提交', approved: '已批准' }[cl.status] || cl.status }}</span></td>
              <td>{{ cl.requestedBy || '-' }}</td><td>{{ cl.requestedAt || '-' }}</td>
              <td>{{ cl.approvedBy || '-' }}</td><td>{{ cl.approvedAt || '-' }}</td>
              <td>{{ cl.summaryReport?.slice(0, 30) || '-' }}{{ cl.summaryReport?.length > 30 ? '...' : '' }}</td>
              <td>
                <button v-if="cl.status === 'submitted'" class="btn-ghost btn-xs" @click="approveClosure(cl)">审批通过</button>
              </td>
            </tr><tr v-if="!closures.length"><td colspan="7" class="empty-cell">暂无结项申请</td></tr></tbody>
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
          <div class="form-group" v-for="f in modalFields" :key="f.key">
            <label>{{ f.label }}{{ f.required ? ' *' : '' }}</label>
            <input v-if="f.type==='text'||f.type==='number'||f.type==='date'||f.type==='datetime-local'" class="form-input" :type="f.type" v-model="modalForm[f.key]" />
            <textarea v-else-if="f.type==='textarea'" class="form-input" v-model="modalForm[f.key]" rows="3"></textarea>
            <select v-else-if="f.type==='select'" class="form-input" v-model="modalForm[f.key]">
              <option value="">-- 请选择 --</option>
              <option v-for="o in f.options" :key="o.value" :value="o.value">{{ o.label }}</option>
            </select>
          </div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-ghost" @click="showModal = false">取消</button>
          <button class="btn btn-primary" @click="handleModalSave">保存</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, watch } from 'vue'
import { useRoute } from 'vue-router'
import { useDataStore } from '@/stores/data'
import { api } from '@/stores/app'
import ProjectGanttPanel from './ProjectGanttPanel.vue'
import AIResultPanel from '@/components/common/AIResultPanel.vue'
import { useToast } from '@/composables/useToast'

const route = useRoute()
const store = useDataStore()
const toast = useToast()
const loading = ref(false)
const project = ref(null)

// ── Category & Tab State ──
const activeCat = ref('overview')
const activeTab = ref('overview')

const categories = [
  { key: 'overview', label: '概览' },
  { key: 'planning', label: '计划' },
  { key: 'riskchange', label: '风险与变更' },
  { key: 'communication', label: '沟通' },
  { key: 'reports', label: '报告' },
  { key: 'finance', label: '财务' },
  { key: 'quality', label: '质量' },
  { key: 'delivery', label: '交付与验收' },
  { key: 'resources', label: '资源' },
  { key: 'closure', label: '结项与工时' },
]

const tabMap = {
  overview: [{ key: 'overview', label: '项目概览' }],
  planning: [
    { key: 'milestones', label: '里程碑' },
    { key: 'tasks', label: '任务看板' },
    { key: 'wbs', label: 'WBS' },
    { key: 'taskdeps', label: '任务依赖' },
    { key: 'gantt', label: '甘特图' },
    { key: 'charter', label: '项目立项' },
    { key: 'deliverables', label: '交付物' },
    { key: 'documents', label: '项目文档' },
  ],
  riskchange: [
    { key: 'risks', label: '风险管理' },
    { key: 'issues', label: '问题跟踪' },
    { key: 'changeccb', label: '变更与CCB' },
  ],
  communication: [
    { key: 'meetings', label: '会议管理' },
    { key: 'actions', label: '行动项' },
    { key: 'commplans', label: '沟通计划' },
    { key: 'commrecords', label: '沟通记录' },
  ],
  reports: [
    { key: 'weekly', label: '项目周报' },
    { key: 'monthly', label: '项目月报' },
    { key: 'lessons', label: '经验教训' },
  ],
  finance: [
    { key: 'costbudgets', label: '成本预算' },
    { key: 'costentries', label: '成本支出' },
    { key: 'evm', label: 'EVM挣值' },
  ],
  quality: [
    { key: 'qchecklists', label: '质量清单' },
    { key: 'stagegates', label: '阶段门' },
    { key: 'qmetrics', label: '质量指标' },
  ],
  delivery: [
    { key: 'members', label: '项目团队' },
    { key: 'requirements', label: '需求管理' },
    { key: 'testcases', label: '测试用例' },
    { key: 'testplans', label: '测试计划' },
    { key: 'testenvs', label: '测试环境' },
    { key: 'testreports', label: '测试报告' },
    { key: 'bugs', label: '缺陷管理' },
    { key: 'deployments', label: '部署发布' },
    { key: 'deploychecklists', label: '上线清单' },
    { key: 'rollbackplans', label: '回滚方案' },
    { key: 'training', label: '培训记录' },
    { key: 'acceptances', label: '验收交付' },
    { key: 'transfer', label: '交付物移交' },
  ],
  resources: [
    { key: 'resources', label: '资源分配' },
    { key: 'perf', label: '绩效评估' },
  ],
  closure: [
    { key: 'timesheet', label: '项目工时' },
    { key: 'procurements', label: '采购管理' },
    { key: 'projectclosure', label: '结项管理' },
  ],
}

const currentTabs = computed(() => tabMap[activeCat.value] || [])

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
const costBudgets = ref([])
const costEntries = ref([])
const evmData = ref(null)
const qChecklists = ref([])
const stageGates = ref([])
const qMetrics = ref([])
const resources = ref([])
const perfReviews = ref([])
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
const timeEntries = ref([])
const timeSummary = ref(null)
const procurements = ref([])
const closures = ref([])
// 增量6：项目空间/交付物移交/关键路径
const deliverableTransfers = ref([])
const projectSpace = ref(null)

const taskColumns = [
  { status: 'todo', label: '待办' },
  { status: 'in_progress', label: '进行中' },
  { status: 'done', label: '已完成' },
]

// ── Quick Stats ──
const quickStats = computed(() => [
  { label: '里程碑', value: milestones.value.length },
  { label: '任务', value: tasks.value.length },
  { label: '风险', value: risks.value.filter(r => r.status !== 'closed').length },
  { label: '问题', value: issues.value.filter(i => i.status !== 'closed').length },
  { label: '交付物', value: deliverables.value.length },
  { label: '变更', value: changes.value.filter(c => c.status !== 'closed').length },
])

// ── Label helpers ──
const L = {
  status: s => ({ draft: '待立项', pending_initiation: '立项审批中', initiation_rejected: '立项驳回', initiated: '已立项', in_progress: '进行中', completed: '已完工', suspended: '暂停', cancelled: '已取消' }[s] || s),
  statusBadge: s => ({ draft: 'badge-default', pending_initiation: 'badge-warning', initiation_rejected: 'badge-danger', initiated: 'badge-default', in_progress: 'badge-info', completed: 'badge-success', suspended: 'badge-warning' }[s] || 'badge-default'),
  type: t => ({ software: '软件开发', implementation: '系统实施', consulting: '咨询服务', integration: '系统集成', outsourcing: '运维外包' }[t] || t || '-'),
  milestoneStatus: s => ({ pending: '待开始', in_progress: '进行中', completed: '已完成', delayed: '延期' }[s] || s),
  priority: p => ({ high: '高', medium: '中', low: '低' }[p] || p),
  priorityBadge: p => ({ high: 'badge-danger', medium: 'badge-warning', low: 'badge-default' }[p] || 'badge-default'),
  risk: r => ({ high: '高', medium: '中', low: '低' }[r] || r),
  riskBadge: r => ({ high: 'badge-danger', medium: 'badge-warning', low: 'badge-success' }[r] || 'badge-default'),
  delivStatus: s => ({ pending: '待交付', in_progress: '制作中', delivered: '已交付', accepted: '已验收' }[s] || s),
  delivStatusBadge: s => ({ pending: 'badge-default', in_progress: 'badge-info', delivered: 'badge-warning', accepted: 'badge-success' }[s] || 'badge-default'),
  severity: s => ({ critical: '严重', major: '较重', minor: '轻微' }[s] || s),
  severityBadge: s => ({ critical: 'badge-danger', major: 'badge-warning', minor: 'badge-default' }[s] || 'badge-default'),
  issueStatus: s => ({ open: '待处理', in_progress: '处理中', closed: '已关闭' }[s] || s),
  changeStatus: s => ({ draft: '草稿', pending_ccb: '待评审', approved: '已批准', rejected: '已拒绝', implemented: '已实施', closed: '已关闭' }[s] || s),
  changeStatusBadge: s => ({ draft: 'badge-default', pending_ccb: 'badge-warning', approved: 'badge-info', rejected: 'badge-danger', implemented: 'badge-success', closed: 'badge-default' }[s] || 'badge-default'),
  meetingType: t => ({ daily_standup:'日站会',weekly_review:'周例会',monthly_review:'月度评审',milestone_review:'里程碑评审',req_review:'需求评审',design_review:'设计评审',ccb:'CCB会议',risk_review:'风险评审',retrospective:'复盘会',client_comm:'客户沟通' }[t]||t),
  meetingStatus: s => ({ scheduled:'已安排',in_progress:'进行中',completed:'已完成',cancelled:'已取消' }[s]||s),
  actionStatus: s => ({ pending:'待办',in_progress:'进行中',completed:'已完成',cancelled:'已取消' }[s]||s),
  freq: f => ({ daily:'每日',weekly:'每周',biweekly:'双周',monthly:'每月',quarterly:'每季',as_needed:'按需' }[f]||f),
  method: m => ({ email:'邮件',meeting:'会议',phone:'电话',wechat:'微信',report:'报告',portal:'门户' }[m]||m),
  reportStatus: s => ({ draft:'草稿',submitted:'已提交',approved:'已审批',rejected:'已驳回' }[s]||s),
  ccbVote: v => ({ approve:'同意',reject:'反对',abstain:'弃权' }[v]||v),
  impact: i => ({ none:'无',low:'低',medium:'中',high:'高',critical:'严重' }[i]||i),
  impactBadge: i => ({ none:'badge-default',low:'badge-success',medium:'badge-warning',high:'badge-danger',critical:'badge-danger' }[i]||'badge-default'),
  qCheckStatus: s => ({ pending:'待检查',in_progress:'检查中',passed:'已通过',failed:'未通过' }[s]||s),
  gateType: t => ({ init_gate:'启动门',design_gate:'设计门',dev_gate:'开发门',test_gate:'测试门',deploy_gate:'部署门',close_gate:'结项门' }[t]||t),
  gateStatus: s => ({ pending:'待检查',qa_review:'QA评审',pm_review:'PM评审',passed:'已通过',failed:'未通过' }[s]||s),
  perfPeriod: p => ({ monthly:'月度',quarterly:'季度',semi_annual:'半年',annual:'年度' }[p]||p),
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
const qCheckStatusLabel = L.qCheckStatus
const gateTypeLabel = L.gateType
const gateStatusLabel = L.gateStatus
const perfPeriodLabel = L.perfPeriod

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
    milestone: { title: '添加里程碑', fields: [
      { key: 'name', label: '名称', type: 'text', required: true },
      { key: 'plannedDate', label: '计划日期', type: 'date' },
      { key: 'actualDate', label: '实际日期', type: 'date' },
      { key: 'deliverable', label: '交付物', type: 'text' },
    ], save: () => api.post(`/projects/${pid()}/milestones`, modalForm.value) },
    task: { title: '新建任务', fields: [
      { key: 'name', label: '任务名称', type: 'text', required: true },
      { key: 'status', label: '状态', type: 'select', options: [{v:'todo',l:'待办'},{v:'in_progress',l:'进行中'},{v:'done',l:'已完成'}] },
      { key: 'priority', label: '优先级', type: 'select', options: [{v:'high',l:'高'},{v:'medium',l:'中'},{v:'low',l:'低'}] },
      { key: 'assignee', label: '负责人', type: 'text' },
      { key: 'dueDate', label: '截止日期', type: 'date' },
      { key: 'description', label: '描述', type: 'textarea' },
    ], save: () => store.createProjectTask(pid(), modalForm.value) },
    risk: { title: '登记风险', fields: [
      { key: 'title', label: '风险标题', type: 'text', required: true },
      { key: 'description', label: '风险描述', type: 'textarea' },
      { key: 'probability', label: '概率', type: 'select', options: [{v:'low',l:'低'},{v:'medium',l:'中'},{v:'high',l:'高'}] },
      { key: 'impact', label: '影响', type: 'select', options: [{v:'low',l:'低'},{v:'medium',l:'中'},{v:'high',l:'高'}] },
      { key: 'responsePlan', label: '应对策略', type: 'textarea' },
    ], save: () => store.createProjectRisk(pid(), modalForm.value) },
    issue: { title: '登记问题', fields: [
      { key: 'title', label: '标题', type: 'text', required: true },
      { key: 'severity', label: '严重度', type: 'select', options: [{v:'minor',l:'轻微'},{v:'major',l:'较重'},{v:'critical',l:'严重'}] },
      { key: 'assignee', label: '负责人', type: 'text' },
      { key: 'dueDate', label: '截止日期', type: 'date' },
      { key: 'description', label: '描述', type: 'textarea' },
    ], save: () => api.post(`/projects/${pid()}/issues`, modalForm.value) },
    deliverable: { title: '添加交付物', fields: [
      { key: 'name', label: '名称', type: 'text', required: true },
      { key: 'deliverableType', label: '类型', type: 'text' },
      { key: 'plannedDate', label: '计划交付', type: 'date' },
    ], save: () => api.post(`/projects/${pid()}/deliverables`, modalForm.value) },
    document: { title: '上传文档', fields: [
      { key: 'name', label: '文档名称', type: 'text', required: true },
      { key: 'docType', label: '类型', type: 'text' },
      { key: 'version', label: '版本', type: 'number' },
    ], save: () => api.post(`/projects/${pid()}/documents`, modalForm.value) },
    change: { title: '发起变更', fields: [
      { key: 'title', label: '变更标题', type: 'text', required: true },
      { key: 'changeType', label: '分类', type: 'select', options: [{v:'standard',l:'标准'},{v:'normal',l:'普通'},{v:'emergency',l:'紧急'}] },
      { key: 'description', label: '描述', type: 'textarea' },
    ], save: () => api.post(`/projects/${pid()}/changes`, modalForm.value) },
    meeting: { title: '安排会议', fields: [
      { key: 'subject', label: '会议主题', type: 'text', required: true },
      { key: 'meetingType', label: '类型', type: 'select', options: [{v:'daily_standup',l:'日站会'},{v:'weekly_review',l:'周例会'},{v:'monthly_review',l:'月度评审'},{v:'milestone_review',l:'里程碑评审'},{v:'req_review',l:'需求评审'},{v:'design_review',l:'设计评审'},{v:'ccb',l:'CCB'},{v:'risk_review',l:'风险评审'},{v:'retrospective',l:'复盘'},{v:'client_comm',l:'客户沟通'}] },
      { key: 'startTime', label: '开始时间', type: 'datetime-local' },
      { key: 'location', label: '地点', type: 'text' },
      { key: 'agenda', label: '议程', type: 'textarea' },
    ], save: () => store.createMeeting(pid(), modalForm.value) },
    actionItem: { title: '添加行动项', fields: [
      { key: 'content', label: '内容', type: 'text', required: true },
      { key: 'assignee', label: '负责人', type: 'text' },
      { key: 'dueDate', label: '截止日期', type: 'date' },
      { key: 'priority', label: '优先级', type: 'select', options: [{v:'high',l:'高'},{v:'medium',l:'中'},{v:'low',l:'低'}] },
    ], save: () => store.createActionItem(parentId || '0', modalForm.value) },
    commPlan: { title: '新建沟通计划', fields: [
      { key: 'stakeholder', label: '干系人', type: 'text', required: true },
      { key: 'frequency', label: '频率', type: 'select', options: [{v:'daily',l:'每日'},{v:'weekly',l:'每周'},{v:'biweekly',l:'双周'},{v:'monthly',l:'每月'},{v:'quarterly',l:'每季'},{v:'as_needed',l:'按需'}] },
      { key: 'method', label: '方式', type: 'select', options: [{v:'email',l:'邮件'},{v:'meeting',l:'会议'},{v:'phone',l:'电话'},{v:'wechat',l:'微信'},{v:'report',l:'报告'},{v:'portal',l:'门户'}] },
      { key: 'owner', label: '负责人', type: 'text' },
    ], save: () => store.createCommunicationPlan(pid(), modalForm.value) },
    commRecord: { title: '记录沟通', fields: [
      { key: 'participant', label: '参与人', type: 'text', required: true },
      { key: 'method', label: '方式', type: 'select', options: [{v:'email',l:'邮件'},{v:'meeting',l:'会议'},{v:'phone',l:'电话'},{v:'wechat',l:'微信'}] },
      { key: 'commTime', label: '时间', type: 'datetime-local' },
      { key: 'summary', label: '摘要', type: 'textarea' },
    ], save: () => store.createCommunicationRecord(pid(), modalForm.value) },
    weeklyReport: { title: '创建周报', fields: [
      { key: 'reportPeriod', label: '报告期(YYYY-Www)', type: 'text', required: true },
      { key: 'summary', label: '本周摘要', type: 'textarea' },
      { key: 'nextWeekPlan', label: '下周计划', type: 'textarea' },
    ], save: () => store.createWeeklyReport(pid(), modalForm.value) },
    monthlyReport: { title: '创建月报', fields: [
      { key: 'reportPeriod', label: '报告期(YYYY-MM)', type: 'text', required: true },
      { key: 'executiveSummary', label: '月度摘要', type: 'textarea' },
      { key: 'nextMonthPlan', label: '下月计划', type: 'textarea' },
    ], save: () => store.createMonthlyReport(pid(), modalForm.value) },
    lesson: { title: '记录经验教训', fields: [
      { key: 'title', label: '标题', type: 'text', required: true },
      { key: 'category', label: '分类', type: 'text' },
      { key: 'impact', label: '影响', type: 'select', options: [{v:'positive',l:'正面'},{v:'negative',l:'负面'}] },
      { key: 'description', label: '详细描述', type: 'textarea' },
    ], save: () => store.createLessonsLearned(pid(), modalForm.value) },
    costBudget: { title: '新建预算', fields: [
      { key: 'category', label: '类别', type: 'text', required: true },
      { key: 'budgetAmount', label: '预算金额', type: 'number' },
      { key: 'period', label: '预算周期', type: 'text' },
    ], save: () => store.createCostBudget(pid(), modalForm.value) },
    costEntry: { title: '记录支出', fields: [
      { key: 'category', label: '类别', type: 'text', required: true },
      { key: 'amount', label: '金额', type: 'number' },
      { key: 'entryType', label: '类型', type: 'select', options: [{v:'planned',l:'计划'},{v:'actual',l:'实际'}] },
      { key: 'entryDate', label: '日期', type: 'date' },
      { key: 'description', label: '说明', type: 'text' },
    ], save: () => store.createCostEntry(pid(), modalForm.value) },
    qChecklist: { title: '新建质量清单', fields: [
      { key: 'milestoneName', label: '里程碑节点', type: 'text', required: true },
      { key: 'checklistType', label: '类型', type: 'select', options: [{v:'req',l:'需求'},{v:'design',l:'设计'},{v:'code',l:'代码'},{v:'test',l:'测试'},{v:'deploy',l:'部署'},{v:'doc',l:'文档'}] },
    ], save: () => store.createQualityChecklist(pid(), modalForm.value) },
    stageGate: { title: '阶段门检查', fields: [
      { key: 'gateName', label: '阶段门名称', type: 'text', required: true },
      { key: 'gateType', label: '类型', type: 'select', options: [{v:'init_gate',l:'启动门'},{v:'design_gate',l:'设计门'},{v:'dev_gate',l:'开发门'},{v:'test_gate',l:'测试门'},{v:'deploy_gate',l:'部署门'},{v:'close_gate',l:'结项门'}] },
    ], save: () => store.createStageGateCheck(pid(), modalForm.value) },
    qMetric: { title: '记录质量指标', fields: [
      { key: 'metricName', label: '指标名称', type: 'text', required: true },
      { key: 'targetValue', label: '目标值', type: 'number' },
      { key: 'actualValue', label: '实际值', type: 'number' },
      { key: 'recordDate', label: '记录日期', type: 'date' },
    ], save: () => store.createQualityMetric(pid(), modalForm.value) },
    resource: { title: '分配资源', fields: [
      { key: 'userName', label: '人员姓名', type: 'text', required: true },
      { key: 'role', label: '角色', type: 'text' },
      { key: 'allocationPct', label: '分配率(%)', type: 'number' },
      { key: 'startDate', label: '开始日期', type: 'date' },
      { key: 'endDate', label: '结束日期', type: 'date' },
    ], save: () => store.createResourceAllocation(pid(), modalForm.value) },
    perfReview: { title: '新建绩效评估', fields: [
      { key: 'reviewTarget', label: '评估对象', type: 'text', required: true },
      { key: 'period', label: '周期', type: 'select', options: [{v:'monthly',l:'月度'},{v:'quarterly',l:'季度'},{v:'semi_annual',l:'半年'},{v:'annual',l:'年度'}] },
    ], save: () => store.createPerformanceReview(pid(), modalForm.value) },
    ccb: { title: 'CCB评审', fields: [
      { key: 'memberName', label: '评审人', type: 'text', required: true },
      { key: 'vote', label: '表决', type: 'select', options: [{v:'approve',l:'同意'},{v:'reject',l:'反对'},{v:'abstain',l:'弃权'}] },
      { key: 'comment', label: '意见', type: 'textarea' },
    ], save: () => store.createCCBRecord(parentId, modalForm.value) },
    impact: { title: '影响分析', fields: [
      { key: 'scopeImpact', label: '范围影响', type: 'select', options: [{v:'none',l:'无'},{v:'low',l:'低'},{v:'medium',l:'中'},{v:'high',l:'高'},{v:'critical',l:'严重'}] },
      { key: 'scheduleImpact', label: '进度影响', type: 'select', options: [{v:'none',l:'无'},{v:'low',l:'低'},{v:'medium',l:'中'},{v:'high',l:'高'},{v:'critical',l:'严重'}] },
      { key: 'costImpact', label: '成本影响', type: 'select', options: [{v:'none',l:'无'},{v:'low',l:'低'},{v:'medium',l:'中'},{v:'high',l:'高'},{v:'critical',l:'严重'}] },
      { key: 'qualityImpact', label: '质量影响', type: 'select', options: [{v:'none',l:'无'},{v:'low',l:'低'},{v:'medium',l:'中'},{v:'high',l:'高'},{v:'critical',l:'严重'}] },
      { key: 'riskImpact', label: '风险影响', type: 'select', options: [{v:'none',l:'无'},{v:'low',l:'低'},{v:'medium',l:'中'},{v:'high',l:'高'},{v:'critical',l:'严重'}] },
    ], save: () => {
      if (impactData.value?.changeId === parentId) return store.updateChangeImpactAnalysis(impactData.value.id, modalForm.value)
      return store.createChangeImpactAnalysis(parentId, modalForm.value)
    }},
    // ── 增量4：交付与验收 ──
    member: { title: '添加项目成员', fields: [
      { key: 'userId', label: '成员ID', type: 'text', required: true },
      { key: 'userName', label: '姓名', type: 'text' },
      { key: 'role', label: '角色', type: 'text' },
      { key: 'responsibility', label: '职责', type: 'text' },
      { key: 'allocationPct', label: '分配率(%)', type: 'number' },
      { key: 'joinDate', label: '进场日期', type: 'date' },
    ], save: () => api.post(`/projects/${pid()}/members`, modalForm.value) },
    testCase: { title: '新建测试用例', fields: [
      { key: 'title', label: '用例标题', type: 'text', required: true },
      { key: 'module', label: '所属模块', type: 'text' },
      { key: 'testType', label: '类型', type: 'select', options: [{v:'functional',l:'功能'},{v:'interface',l:'接口'},{v:'performance',l:'性能'},{v:'security',l:'安全'},{v:'compatibility',l:'兼容性'},{v:'regression',l:'回归'}] },
      { key: 'priority', label: '优先级', type: 'select', options: [{v:'high',l:'高'},{v:'medium',l:'中'},{v:'low',l:'低'}] },
      { key: 'preconditions', label: '前置条件', type: 'textarea' },
      { key: 'steps', label: '测试步骤', type: 'textarea' },
      { key: 'expectedResult', label: '预期结果', type: 'textarea' },
    ], save: () => api.post(`/projects/${pid()}/test-cases`, modalForm.value) },
    bug: { title: '登记缺陷', fields: [
      { key: 'title', label: '缺陷标题', type: 'text', required: true },
      { key: 'severity', label: '严重级', type: 'select', options: [{v:'fatal',l:'致命'},{v:'critical',l:'严重'},{v:'major',l:'较重'},{v:'minor',l:'轻微'}] },
      { key: 'bugType', label: '类型', type: 'select', options: [{v:'functional',l:'功能'},{v:'performance',l:'性能'},{v:'security',l:'安全'},{v:'interface',l:'接口'},{v:'data',l:'数据'},{v:'ui',l:'界面'},{v:'other',l:'其他'}] },
      { key: 'stepsToReproduce', label: '复现步骤', type: 'textarea' },
      { key: 'assigneeName', label: '处理人', type: 'text' },
    ], save: () => api.post(`/projects/${pid()}/bugs`, modalForm.value) },
    deployment: { title: '登记部署', fields: [
      { key: 'version', label: '版本号', type: 'text', required: true },
      { key: 'environment', label: '环境', type: 'select', options: [{v:'development',l:'开发'},{v:'testing',l:'测试'},{v:'staging',l:'预发'},{v:'production',l:'生产'}] },
      { key: 'deploymentDate', label: '部署日期', type: 'date' },
      { key: 'deployedBy', label: '执行人', type: 'text' },
      { key: 'status', label: '状态', type: 'select', options: [{v:'planned',l:'已计划'},{v:'deploying',l:'部署中'},{v:'completed',l:'已完成'},{v:'failed',l:'失败'},{v:'rolled_back',l:'已回滚'}] },
      { key: 'result', label: '结果说明', type: 'textarea' },
    ], save: () => api.post(`/projects/${pid()}/deployments`, modalForm.value) },
    training: { title: '登记培训', fields: [
      { key: 'title', label: '培训主题', type: 'text', required: true },
      { key: 'trainingType', label: '类型', type: 'select', options: [{v:'admin',l:'管理员培训'},{v:'business',l:'业务用户培训'},{v:'operation',l:'运维培训'},{v:'other',l:'其他'}] },
      { key: 'trainingDate', label: '培训日期', type: 'date' },
      { key: 'trainer', label: '讲师', type: 'text' },
      { key: 'participantCount', label: '参加人数', type: 'number' },
      { key: 'passRate', label: '考核通过率(%)', type: 'number' },
    ], save: () => api.post(`/projects/${pid()}/training`, modalForm.value) },
    acceptance: { title: '发起验收', fields: [
      { key: 'name', label: '验收名称', type: 'text', required: true },
      { key: 'acceptanceType', label: '类型', type: 'select', options: [{v:'preliminary',l:'初验'},{v:'final',l:'终验'},{v:'phase',l:'阶段验收'},{v:'trial',l:'试运行验收'}] },
      { key: 'plannedDate', label: '计划验收日期', type: 'date' },
      { key: 'criteria', label: '验收标准', type: 'textarea' },
    ], save: () => api.post(`/projects/${pid()}/acceptances`, modalForm.value) },
    // ── 增量5：需求/测试/部署/结项/工时/采购 ──
    projectRequirement: { title: '新建需求', fields: [
      { key: 'title', label: '需求标题', type: 'text', required: true },
      { key: 'type', label: '类型', type: 'select', options: [{v:'feature',l:'功能需求'},{v:'nonfunc',l:'非功能需求'},{v:'constraint',l:'约束条件'}] },
      { key: 'priority', label: '优先级', type: 'select', options: [{v:'high',l:'高'},{v:'medium',l:'中'},{v:'low',l:'低'}] },
      { key: 'source', label: '来源', type: 'text' },
      { key: 'description', label: '描述', type: 'textarea' },
      { key: 'acceptanceCriteria', label: '验收标准', type: 'textarea' },
    ], save: () => store.createProjectRequirement(pid(), modalForm.value) },
    testPlan: { title: '新建测试计划', fields: [
      { key: 'name', label: '计划名称', type: 'text', required: true },
      { key: 'scope', label: '测试范围', type: 'textarea' },
      { key: 'strategy', label: '测试策略', type: 'textarea' },
      { key: 'environment', label: '环境', type: 'text' },
      { key: 'startDate', label: '开始日期', type: 'date' },
      { key: 'endDate', label: '结束日期', type: 'date' },
    ], save: () => store.createTestPlan(pid(), modalForm.value) },
    testEnv: { title: '新建测试环境', fields: [
      { key: 'name', label: '环境名称', type: 'text', required: true },
      { key: 'envType', label: '类型', type: 'select', options: [{v:'dev',l:'开发'},{v:'test',l:'测试'},{v:'staging',l:'预发'},{v:'prod',l:'生产'}] },
      { key: 'url', label: 'URL', type: 'text' },
      { key: 'status', label: '状态', type: 'select', options: [{v:'active',l:'启用'},{v:'inactive',l:'停用'}] },
    ], save: () => store.createTestEnvironment(pid(), modalForm.value) },
    deployChecklist: { title: '添加检查项', fields: [
      { key: 'item', label: '检查项', type: 'text', required: true },
      { key: 'deploymentId', label: '关联部署ID', type: 'text' },
    ], save: () => store.createDeployChecklist(pid(), modalForm.value) },
    rollbackPlan: { title: '新建回滚方案', fields: [
      { key: 'deploymentId', label: '关联部署ID', type: 'text' },
      { key: 'triggerCondition', label: '触发条件', type: 'textarea' },
      { key: 'estimatedDuration', label: '预计耗时', type: 'text' },
      { key: 'responsibleId', label: '负责人ID', type: 'text' },
    ], save: () => store.createRollbackPlan(pid(), modalForm.value) },
    timeEntry: { title: '填报工时', fields: [
      { key: 'date', label: '日期', type: 'date', required: true },
      { key: 'hours', label: '工时(小时)', type: 'number', required: true },
      { key: 'taskId', label: '任务ID', type: 'text' },
      { key: 'description', label: '工作内容', type: 'textarea' },
    ], save: () => store.createTimeEntry(pid(), modalForm.value) },
    procurement: { title: '新建采购', fields: [
      { key: 'item', label: '采购项', type: 'text', required: true },
      { key: 'description', label: '描述', type: 'textarea' },
      { key: 'quantity', label: '数量', type: 'number' },
      { key: 'unitPrice', label: '单价', type: 'number' },
      { key: 'vendor', label: '供应商', type: 'text' },
      { key: 'status', label: '状态', type: 'select', options: [{v:'planned',l:'计划'},{v:'ordered',l:'已下单'},{v:'received',l:'已到货'}] },
    ], save: () => store.createProcurement(pid(), modalForm.value) },
    closure: { title: '申请结项', fields: [
      { key: 'summaryReport', label: '结项报告摘要', type: 'textarea', required: true },
      { key: 'lessonsLearnedSummary', label: '经验教训总结', type: 'textarea' },
      { key: 'resourceReleasePlan', label: '资源释放计划', type: 'textarea' },
    ], save: () => store.createProjectClosure(pid(), modalForm.value) },
    // ── 增量6：交付物移交 ──
    deliverableTransfer: { title: '新建移交单', fields: [
      { key: 'title', label: '移交标题', type: 'text', required: true },
      { key: 'transferType', label: '类型', type: 'select', options: [{v:'internal',l:'内部移交'},{v:'external',l:'外部移交'}] },
      { key: 'fromParty', label: '移交方', type: 'text' },
      { key: 'toParty', label: '接收方', type: 'text' },
      { key: 'remark', label: '备注', type: 'textarea' },
    ], save: () => store.createDeliverableTransfer(pid(), modalForm.value) },
  }
  const cfg = configs[type]
  if (!cfg) return
  modalTitle.value = cfg.title
  modalFields.value = cfg.fields.map(f => ({ ...f, options: (f.options||[]).map(o => ({ value: o.v, label: o.l })) }))
  modalSaveAction.value = cfg.save
  showModal.value = true
}

function pid() { return route.params.id }
const projectId = computed(() => route.params.id)

async function handleModalSave() {
  if (modalSaveAction.value) {
    await modalSaveAction.value()
    await refreshTab(modalType.value)
  }
  showModal.value = false
}

function openEditTask(t) {
  modalForm.value = { ...t }
  modalTitle.value = '编辑任务'
  modalFields.value = [
    { key: 'name', label: '任务名称', type: 'text', required: true },
    { key: 'status', label: '状态', type: 'select', options: [{v:'todo',l:'待办'},{v:'in_progress',l:'进行中'},{v:'done',l:'已完成'}] },
    { key: 'priority', label: '优先级', type: 'select', options: [{v:'high',l:'高'},{v:'medium',l:'中'},{v:'low',l:'低'}] },
    { key: 'assignee', label: '负责人', type: 'text' },
    { key: 'dueDate', label: '截止日期', type: 'date' },
  ]
  modalSaveAction.value = async () => { await store.updateProjectTask(pid(), t.id, modalForm.value); await refreshTab('task') }
  showModal.value = true
}

async function autoGenWeekly() { const r = await store.autoGenerateWeeklyReport(pid()); weeklyReports.value = await store.fetchWeeklyReports(pid()); alert(r ? '周报自动生成成功！' : '生成失败') }
async function autoGenMonthly() { const r = await store.autoGenerateMonthlyReport(pid()); monthlyReports.value = await store.fetchMonthlyReports(pid()); alert(r ? '月报自动生成成功！' : '生成失败') }
async function loadEVM() { evmData.value = await store.fetchEVM(pid()) }
async function loadCCB(changeId) { ccbVisible.value = ccbVisible.value === changeId ? null : changeId; if (ccbVisible.value) ccbRecords.value = await store.fetchCCBRecords(changeId) }
async function loadImpact(changeId) { impactVisible.value = impactVisible.value === changeId ? null : changeId; if (impactVisible.value) impactData.value = await store.fetchChangeImpactAnalysis(changeId) }
function formatRiskTrend(t) { if (!t) return '-'; if (t === 'up') return '⬆️上升'; if (t === 'down') return '⬇️下降'; return '➡️稳定' }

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
function wbsStatusLabel(s) { return { not_started: '未开始', in_progress: '进行中', completed: '已完成', on_hold: '暂停' }[s] || s }
function wbsStatusBadge(s) { return { not_started: 'badge-default', in_progress: 'badge-info', completed: 'badge-success', on_hold: 'badge-warning' }[s] || 'badge-default' }

function openWBSModal(parentId) {
  const parents = wbsNodes.value.filter(n => !parentId || n.id !== parentId)
  modalForm.value = { parentId: parentId || '', nodeType: 'work_package', status: 'not_started', progressPct: 0, effortDays: 0 }
  modalTitle.value = parentId ? '添加子节点' : '添加根节点'
  modalFields.value = [
    { key: 'name', label: '名称', type: 'text', required: true },
    { key: 'code', label: 'WBS编号', type: 'text' },
    { key: 'nodeType', label: '类型', type: 'select', options: [{v:'phase',l:'阶段'},{v:'deliverable',l:'交付物'},{v:'work_package',l:'工作包'}] },
    { key: 'description', label: '描述', type: 'textarea' },
    { key: 'owner', label: '负责人', type: 'text' },
    { key: 'plannedStart', label: '计划开始', type: 'date' },
    { key: 'plannedEnd', label: '计划结束', type: 'date' },
    { key: 'effortDays', label: '预估人天', type: 'text' },
    { key: 'status', label: '状态', type: 'select', options: [{v:'not_started',l:'未开始'},{v:'in_progress',l:'进行中'},{v:'completed',l:'已完成'},{v:'on_hold',l:'暂停'}] },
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
  modalTitle.value = '编辑WBS节点'
  modalFields.value = [
    { key: 'name', label: '名称', type: 'text', required: true },
    { key: 'code', label: 'WBS编号', type: 'text' },
    { key: 'nodeType', label: '类型', type: 'select', options: [{v:'phase',l:'阶段'},{v:'deliverable',l:'交付物'},{v:'work_package',l:'工作包'}] },
    { key: 'description', label: '描述', type: 'textarea' },
    { key: 'owner', label: '负责人', type: 'text' },
    { key: 'plannedStart', label: '计划开始', type: 'date' },
    { key: 'plannedEnd', label: '计划结束', type: 'date' },
    { key: 'effortDays', label: '预估人天', type: 'text' },
    { key: 'progressPct', label: '进度%', type: 'text' },
    { key: 'status', label: '状态', type: 'select', options: [{v:'not_started',l:'未开始'},{v:'in_progress',l:'进行中'},{v:'completed',l:'已完成'},{v:'on_hold',l:'暂停'}] },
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
  if (!confirm('确认删除该WBS节点？子节点也会被删除。')) return
  await store.deleteWBSNode(id)
  await refreshTab('wbs')
}

// ── Task Dependencies ──
function taskName(id) { const t = tasks.value.find(t => t.id === id); return t ? t.name : id?.slice(0, 8) || '-' }
function depTypeLabel(t) { return { FS: '完成→开始', FF: '完成→完成', SS: '开始→开始', SF: '开始→完成' }[t] || t }

function openDepModal() {
  modalForm.value = { depType: 'FS', lagDays: 0, isCritical: false }
  modalTitle.value = '添加任务依赖'
  modalFields.value = [
    { key: 'predecessorId', label: '前置任务', type: 'select', options: tasks.value.map(t => ({ v: t.id, l: t.name })) },
    { key: 'successorId', label: '后置任务', type: 'select', options: tasks.value.map(t => ({ v: t.id, l: t.name })) },
    { key: 'depType', label: '依赖类型', type: 'select', options: [{v:'FS',l:'完成→开始(FS)'},{v:'FF',l:'完成→完成(FF)'},{v:'SS',l:'开始→开始(SS)'},{v:'SF',l:'开始→完成(SF)'}] },
    { key: 'lagDays', label: '滞后天数', type: 'text' },
  ]
  modalSaveAction.value = async () => {
    await store.createTaskDependency(pid(), { ...modalForm.value, lagDays: parseInt(modalForm.value.lagDays) || 0 })
    await refreshTab('taskDep')
  }
  modalType.value = 'taskDep'
  showModal.value = true
}

async function deleteDep(id) {
  if (!confirm('确认删除该依赖关系？')) return
  await store.deleteTaskDependency(id)
  await refreshTab('taskDep')
}

// ── Charter / Initiation ──
function charterStatusLabel(s) { return { draft: '草稿', submitted: '待审批', approved: '已批准', rejected: '已驳回' }[s] || s }
function charterStatusBadge(s) { return { draft: 'badge-default', submitted: 'badge-warning', approved: 'badge-success', rejected: 'badge-danger' }[s] || 'badge-default' }

function openCharterForm(existing) {
  const objectives = (existing?.objectives || []).join('\n')
  const risks = (existing?.risks || []).join('\n')
  modalForm.value = existing
    ? { ...existing, objectives, risks }
    : { businessCase: '', scope: '', exclusions: '', constraints: '', assumptions: '', budget: 0, roi: '', objectives: '', risks: '' }
  modalTitle.value = existing ? '编辑项目章程' : '创建项目立项'
  modalFields.value = [
    { key: 'businessCase', label: '商业论证', type: 'textarea', required: true },
    { key: 'scope', label: '项目范围', type: 'textarea' },
    { key: 'exclusions', label: '除外范围', type: 'textarea' },
    { key: 'constraints', label: '约束条件', type: 'textarea' },
    { key: 'assumptions', label: '假设条件', type: 'textarea' },
    { key: 'budget', label: '批准预算', type: 'text' },
    { key: 'roi', label: 'ROI分析', type: 'textarea' },
    { key: 'objectives', label: '项目目标(每行一条)', type: 'textarea' },
    { key: 'risks', label: '已知风险(每行一条)', type: 'textarea' },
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
  if (!confirm('确认提交项目章程审批？')) return
  await store.submitProjectInitiation(pid())
  await refreshTab('charter')
}

async function approveCharter() {
  const comment = prompt('审批意见：')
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
  if (!confirm('确认删除？')) return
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
    costBudget: () => store.deleteCostBudget(id),
    costEntry: () => store.deleteCostEntry(id),
    qChecklist: () => store.deleteQualityChecklist(id),
    stageGate: () => store.deleteStageGateCheck(id),
    qMetric: () => store.deleteQualityMetric(id),
    resource: () => store.deleteResourceAllocation(id),
    perfReview: () => store.deletePerformanceReview(id),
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
    timeEntry: () => store.deleteTimeEntry(id),
    procurement: () => store.deleteProcurement(id),
  }
  if (deletes[type]) { await deletes[type](); await refreshTab(type) }
}

// ── 增量4：交付与验收操作 ──
function bugStatusLabel(s) { return { open: '待处理', fixing: '修复中', fixed: '已修复', verified: '已验证', closed: '已关闭' }[s] || s }
async function execTestCase(t, result) {
  try { await api.put(`/test-cases/${t.id}`, { result, executedAt: new Date().toISOString() }); await refreshTab('testcase') } catch (e) { alert(e?.response?.data?.message || '操作失败') }
}
async function updateBugStatus(b, status) {
  try { await api.put(`/bugs/${b.id}`, { status }); await refreshTab('bug') } catch (e) { alert(e?.response?.data?.message || '操作失败') }
}
async function updateAcceptanceStatus(a, status) {
  const tip = status === 'passed' ? '确认验收通过？通过后将自动创建开票申请并通知回款' : '确认验收不通过？'
  if (!confirm(tip)) return
  const payload = { status }
  if (status === 'passed') payload.actualDate = new Date().toISOString().slice(0, 10)
  try { await api.put(`/projects/${pid()}/acceptances/${a.id}`, payload); await refreshTab('acceptance') } catch (e) { alert(e?.response?.data?.message || '操作失败') }
}

// ── 增量5：需求/测试/部署/结项/工时/采购操作 ──
async function baselineReqs() {
  const version = prompt('输入基线版本号（如 v1.0）：')
  if (!version) return
  try { await store.baselineProjectRequirements(pid(), { version }); await refreshTab('projectRequirement'); await refreshTab('reqBaseline') } catch (e) { alert(e?.response?.data?.message || '操作失败') }
}
async function reviewReq(r) {
  try { await store.reviewProjectRequirement(r.id, { decision: 'approved', reviewerName: '当前用户' }); await refreshTab('projectRequirement') } catch (e) { alert(e?.response?.data?.message || '操作失败') }
}
async function genTestReport() {
  try { await store.generateTestReport(pid(), { summary: '自动汇总生成' }); await refreshTab('testReport') } catch (e) { alert(e?.response?.data?.message || '操作失败') }
}
async function toggleChecklist(cl) {
  try { await store.updateDeployChecklist(cl.id, { checkStatus: 'checked' }); await refreshTab('deployChecklist') } catch (e) { alert(e?.response?.data?.message || '操作失败') }
}
async function approveTE(te, status) {
  try { await store.approveTimeEntry(te.id, status); await refreshTab('timeEntry') } catch (e) { alert(e?.response?.data?.message || '操作失败') }
}
async function updateProcStatus(p, status) {
  try { await store.updateProcurement(p.id, { status }); await refreshTab('procurement') } catch (e) { alert(e?.response?.data?.message || '操作失败') }
}
async function approveClosure(cl) {
  if (!confirm('确认审批通过结项申请？通过后将自动释放项目资源并关闭项目。')) return
  try { await store.approveProjectClosure(cl.id); await refreshTab('closure') } catch (e) { alert(e?.response?.data?.message || '操作失败') }
}

// ── 增量6：交付物移交操作 ──
async function submitTransfer(id) {
  try { await store.submitDeliverableTransfer(id); await refreshTab('transfer') } catch (e) { alert(e?.response?.data?.message || '操作失败') }
}
async function acceptTransfer(id) {
  try { await store.acceptDeliverableTransfer(id); await refreshTab('transfer') } catch (e) { alert(e?.response?.data?.message || '操作失败') }
}
async function rejectTransfer(id) {
  const remark = prompt('请输入拒绝原因：')
  if (remark === null) return
  try { await store.rejectDeliverableTransfer(id, remark); await refreshTab('transfer') } catch (e) { alert(e?.response?.data?.message || '操作失败') }
}
async function viewTransferItems(transferId) {
  const items = await store.fetchDeliverableTransferItems(transferId) || []
  if (items.length === 0) { alert('暂无检查项'); return }
  const lines = items.map(i => `[${i.checkStatus === 'checked' ? '✓' : '○'}] ${i.remark || i.deliverableId || i.id}`)
  alert('移交检查项：\n\n' + lines.join('\n'))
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
    costBudget: async () => { costBudgets.value = await store.fetchCostBudgets(p) },
    costEntry: async () => { costEntries.value = await store.fetchCostEntries(p) },
    qChecklist: async () => { qChecklists.value = await store.fetchQualityChecklists(p) },
    stageGate: async () => { stageGates.value = await store.fetchStageGateChecks(p) },
    qMetric: async () => { qMetrics.value = await store.fetchQualityMetrics(p) },
    resource: async () => { resources.value = await store.fetchResourceAllocations(p) },
    perfReview: async () => { perfReviews.value = await store.fetchPerformanceReviews(p) },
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
    timeEntry: async () => { timeEntries.value = await store.fetchTimeEntries(p) || [] },
    timeSummaryData: async () => { timeSummary.value = await store.fetchTimeSummary(p) },
    procurement: async () => { procurements.value = await store.fetchProcurements(p) || [] },
    closure: async () => { closures.value = await store.fetchProjectClosures(p) || [] },
    // 增量6
    transfer: async () => { deliverableTransfers.value = await store.fetchDeliverableTransfers(p) || [] },
    projectSpace: async () => { try { projectSpace.value = await store.fetchProjectSpace(p) } catch { projectSpace.value = null } },
  }
  if (m[type]) await m[type]()
}

const catFirstTab = { overview: 'overview', planning: 'milestones', riskchange: 'risks', communication: 'meetings', reports: 'weekly', finance: 'costbudgets', quality: 'qchecklists', delivery: 'members', resources: 'resources', closure: 'timesheet' }

function switchCat(cat) {
  activeCat.value = cat
  const first = catFirstTab[cat]
  if (first && !currentTabs.value.some(t => t.key === activeTab.value)) {
    switchTab(first)
  }
}

async function switchTab(tab) {
  activeTab.value = tab
  const tabTypeMap = { wbs: 'wbs', taskdeps: 'taskDep', gantt: 'task', charter: 'charter', testcases: 'testcase', bugs: 'bug', deployments: 'deployment', training: 'training', acceptances: 'acceptance', transfer: 'transfer', members: 'members', requirements: 'projectRequirement', testplans: 'testPlan', testenvs: 'testEnv', testreports: 'testReport', deploychecklists: 'deployChecklist', rollbackplans: 'rollbackPlan', timesheet: 'timeEntry', procurements: 'procurement', projectclosure: 'closure' }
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
    toast.success('AI 排程完成')
  } catch (e) { toast.error('AI 排程失败') }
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
