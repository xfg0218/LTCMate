<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ $t('ticket.title') }}</h1>
        <p class="page-subtitle">SLA 计时 · 超时自动升级 · 投诉专流 · 满意度闭环</p>
      </div>
      <div class="page-actions">
        <button class="btn btn-ghost" @click="openSlaConfig">SLA 配置</button>
        <button v-perm="'ticket:create'" class="btn btn-primary" @click="openCreate">+ {{ $t('ticket.add') }}</button>
      </div>
    </div>

    <div class="tab-bar">
      <div class="tab-item" :class="{ active: activeTab === 'tickets' }" @click="switchTab('tickets')">工单管理</div>
      <div class="tab-item" :class="{ active: activeTab === 'handover' }" @click="switchTab('handover')">运维交接</div>
      <div class="tab-item" :class="{ active: activeTab === 'opslog' }" @click="switchTab('opslog')">日常运维</div>
      <div class="tab-item" :class="{ active: activeTab === 'change' }" @click="switchTab('change')">售后变更</div>
      <div class="tab-item" :class="{ active: activeTab === 'incident' }" @click="switchTab('incident')">事故复盘</div>
      <div class="tab-item" :class="{ active: activeTab === 'stats' }" @click="switchTab('stats')">工单统计</div>
      <div class="tab-item" :class="{ active: activeTab === 'survey' }" @click="switchTab('survey')">满意度调查</div>
    </div>

    <!-- ═══════ 工单管理 Tab ═══════ -->
    <template v-if="activeTab === 'tickets'">
      <div class="contract-summary">
        <div class="stat-card"><div class="stat-label">{{ $t('ticket.total') }}</div><div class="stat-value">{{ tickets.length }}</div></div>
        <div class="stat-card danger"><div class="stat-label">未解决</div><div class="stat-value">{{ stats.open || 0 }}</div></div>
        <div class="stat-card warning"><div class="stat-label">SLA 违约</div><div class="stat-value">{{ stats.breached || 0 }}</div></div>
        <div class="stat-card info"><div class="stat-label">SLA 达成率</div><div class="stat-value">{{ stats.slaCompliancePct || '100.0' }}%</div></div>
        <div class="stat-card accent"><div class="stat-label">投诉工单</div><div class="stat-value">{{ complaintCount }}</div></div>
      </div>

      <div class="customer-filters">
        <div class="search-box">
          <span class="search-icon">⌕</span>
          <input class="form-input" v-model="search" :placeholder="$t('ticket.searchPlaceholder')" />
        </div>
        <div class="filter-chip" :class="{ active: statusFilter === 'all' }" @click="statusFilter = 'all'">{{ $t('common.all') }}</div>
        <div class="filter-chip" :class="{ active: statusFilter === 'open' }" @click="statusFilter = 'open'">{{ $t('ticket.status_open') }}</div>
        <div class="filter-chip" :class="{ active: statusFilter === 'in_progress' }" @click="statusFilter = 'in_progress'">{{ $t('ticket.status_in_progress') }}</div>
        <div class="filter-chip" :class="{ active: statusFilter === 'resolved' }" @click="statusFilter = 'resolved'">{{ $t('ticket.status_resolved') }}</div>
        <div class="filter-chip" :class="{ active: statusFilter === 'closed' }" @click="statusFilter = 'closed'">{{ $t('ticket.status_closed') }}</div>
        <div class="filter-chip" :class="{ active: statusFilter === 'complaint' }" @click="statusFilter = 'complaint'">投诉专流</div>
      </div>

      <div v-if="loading" style="text-align:center;padding:40px;color:var(--text-tertiary)">{{ $t('common.loading') }}</div>

      <template v-else>
        <div class="table-wrap">
          <table class="table">
            <thead>
              <tr>
                <th>{{ $t('ticket.number') }}</th><th>{{ $t('ticket.title') }}</th><th>{{ $t('ticket.customer') }}</th><th>{{ $t('ticket.priority') }}</th>
                <th>{{ $t('ticket.type') }}</th><th>SLA 剩余</th><th>级别</th><th>{{ $t('ticket.status') }}</th><th>{{ $t('ticket.createdAt') }}</th><th></th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="t in filteredTickets" :key="t.id">
                <td><span style="font-family:var(--font-mono);font-size:12px">{{ t.ticketNumber }}</span></td>
                <td>
                  {{ t.title }}
                  <span v-if="t.ticketType === 'complaint' && t.complaintLevel" class="badge badge-danger" style="margin-left:6px">{{ complaintLevelLabel(t.complaintLevel) }}</span>
                </td>
                <td>{{ customerName(t.customerId) }}</td>
                <td><span class="badge" :class="priorityBadge(t.priority)">{{ t.priority }}</span></td>
                <td>{{ ticketTypeLabel(t.ticketType) }}</td>
                <td>
                  <span v-if="!t.slaDueAt">-</span>
                  <span v-else-if="isTerminal(t)">已终结</span>
                  <span v-else class="sla-cell" :class="slaClass(t)">
                    {{ slaCountdown(t) }}
                    <span v-if="t.slaBreached" class="badge badge-danger" style="margin-left:4px">违约</span>
                  </span>
                </td>
                <td><span class="badge" :class="t.escalationLevel >= 2 ? 'badge-danger' : t.escalationLevel === 1 ? 'badge-warning' : 'badge-default'">L{{ (t.escalationLevel || 0) + 1 }}</span></td>
                <td><span class="badge" :class="ticketStatusBadge(t.status)">{{ ticketStatusLabel(t.status) }}</span></td>
                <td style="font-size:12px">{{ t.createdAt?.slice(0, 16) }}</td>
                <td style="white-space:nowrap">
                  <button class="btn-ghost btn-sm btn-ai" title="AI 分类" @click="handleAIClassify(t)">🤖</button>
                  <button v-if="t.status === 'open'" v-perm="'ticket:assign'" class="btn-ghost btn-sm" title="受理响应" @click="handleRespond(t)">响应</button>
                  <button v-if="t.status === 'resolved'" class="btn-ghost btn-sm" title="客户验证" @click="openVerify(t)">验证</button>
                  <button class="btn-ghost btn-sm" @click="openEdit(t)">✎</button>
                  <button class="btn-ghost btn-sm" @click="handleDelete(t.id)">✕</button>
                </td>
              </tr>
              <tr v-if="!filteredTickets.length"><td colspan="10" style="text-align:center;color:var(--text-tertiary)">{{ $t('ticket.noData') }}</td></tr>
            </tbody>
          </table>
        </div>
      </template>
    </template>

    <!-- ═══════ 运维交接 Tab ═══════ -->
    <template v-if="activeTab === 'handover'">
      <div class="tab-toolbar">
        <select class="form-input" style="width:260px" v-model="handoverProjectId" @change="loadHandovers">
          <option value="">选择项目...</option>
          <option v-for="p in projects" :key="p.id" :value="p.id">{{ p.name }}</option>
        </select>
        <button class="btn btn-primary" :disabled="!handoverProjectId" @click="openHandoverModal">+ 新建交接</button>
      </div>
      <div class="table-wrap" v-if="handoverProjectId">
        <table class="table">
          <thead><tr><th>标题</th><th>交接经理</th><th>运维经理</th><th>交接日期</th><th>状态</th><th>创建时间</th><th></th></tr></thead>
          <tbody>
            <tr v-for="h in opsHandovers" :key="h.id" :class="{ 'row-selected': selectedHandover?.id === h.id }" style="cursor:pointer" @click="selectHandover(h)">
              <td>{{ h.title }}</td>
              <td>{{ h.handoverManager || '-' }}</td>
              <td>{{ h.opsManager || '-' }}</td>
              <td>{{ h.handoverDate || '-' }}</td>
              <td><span class="badge" :class="{ 'badge-default': h.status === 'draft', 'badge-warning': h.status === 'submitted', 'badge-success': h.status === 'accepted' }">{{ handoverStatusLabel(h.status) }}</span></td>
              <td style="font-size:12px">{{ h.createdAt?.slice(0, 16) }}</td>
              <td style="white-space:nowrap">
                <button v-if="h.status === 'submitted'" class="btn-ghost btn-sm" @click.stop="acceptHandover(h.id)">审批通过</button>
                <button v-if="h.status === 'draft'" class="btn-ghost btn-sm" @click.stop="submitHandover(h)">提交</button>
              </td>
            </tr>
            <tr v-if="!opsHandovers.length"><td colspan="7" style="text-align:center;color:var(--text-tertiary)">暂无交接记录</td></tr>
          </tbody>
        </table>
      </div>

      <div v-if="selectedHandover" style="margin-top:16px">
        <h3 style="margin-bottom:8px">交接检查清单 — {{ selectedHandover.title }}</h3>
        <div class="table-wrap">
          <table class="table">
            <thead><tr><th style="width:40px">✓</th><th>分类</th><th>检查项</th><th>备注</th></tr></thead>
            <tbody>
              <tr v-for="item in handoverItems" :key="item.id">
                <td><input type="checkbox" :checked="item.checkStatus === 'checked'" @change="toggleHandoverItem(item)" /></td>
                <td><span class="badge badge-info">{{ handoverCategoryLabel(item.category) }}</span></td>
                <td>{{ item.item }}</td>
                <td style="font-size:12px;color:var(--text-secondary)">{{ item.remark || '-' }}</td>
              </tr>
              <tr v-if="!handoverItems.length"><td colspan="4" style="text-align:center;color:var(--text-tertiary)">暂无检查项</td></tr>
            </tbody>
          </table>
        </div>
      </div>

      <div style="margin-top:20px">
        <h3>应急预案管理</h3>
        <div class="tab-toolbar" style="margin-top:8px">
          <select class="form-input" style="width:260px" v-model="emergencyCustomerId" @change="loadEmergencyPlans">
            <option value="">选择客户...</option>
            <option v-for="c in customers" :key="c.id" :value="c.id">{{ c.name }}</option>
          </select>
          <button class="btn btn-primary" :disabled="!emergencyCustomerId" @click="openEmergencyModal">+ 新建预案</button>
        </div>
        <div class="table-wrap" v-if="emergencyCustomerId">
          <table class="table">
            <thead><tr><th>场景</th><th>联系人</th><th>电话</th><th>预计时长</th><th></th></tr></thead>
            <tbody>
              <tr v-for="ep in emergencyPlans" :key="ep.id">
                <td>{{ ep.scenario }}</td>
                <td>{{ ep.contactPerson || '-' }}</td>
                <td>{{ ep.phone || '-' }}</td>
                <td>{{ ep.estimatedDuration ? ep.estimatedDuration + '分钟' : '-' }}</td>
                <td><button class="btn-ghost btn-sm" @click="deleteEmergency(ep.id)">✕</button></td>
              </tr>
              <tr v-if="!emergencyPlans.length"><td colspan="5" style="text-align:center;color:var(--text-tertiary)">暂无预案</td></tr>
            </tbody>
          </table>
        </div>
      </div>
    </template>

    <!-- ═══════ 日常运维 Tab ═══════ -->
    <template v-if="activeTab === 'opslog'">
      <div class="tab-toolbar">
        <select class="form-input" style="width:260px" v-model="opsProjectId" @change="loadOpsLogs">
          <option value="">选择项目...</option>
          <option v-for="p in projects" :key="p.id" :value="p.id">{{ p.name }}</option>
        </select>
        <select class="form-input" style="width:160px" v-model="opsTypeFilter" @change="loadOpsLogs">
          <option value="">全部类型</option>
          <option value="inspection">巡检</option>
          <option value="alert">告警</option>
          <option value="backup">备份</option>
          <option value="patch">补丁</option>
          <option value="capacity">容量</option>
          <option value="drill">演练</option>
        </select>
        <button class="btn btn-primary" :disabled="!opsProjectId" @click="openOpsLogModal">+ 新建运维日志</button>
      </div>
      <div class="contract-summary" v-if="opsProjectId" style="margin-top:12px">
        <div class="stat-card"><div class="stat-label">本月巡检</div><div class="stat-value">{{ opsStats.inspection || 0 }}</div></div>
        <div class="stat-card warning"><div class="stat-label">告警处理</div><div class="stat-value">{{ opsStats.alert || 0 }}</div></div>
        <div class="stat-card info"><div class="stat-label">备份成功率</div><div class="stat-value">{{ opsStats.backupRate || '100' }}%</div></div>
      </div>
      <div class="table-wrap" v-if="opsProjectId">
        <table class="table">
          <thead><tr><th>类型</th><th>标题</th><th>执行人</th><th>时间</th><th>结果</th><th></th></tr></thead>
          <tbody>
            <tr v-for="log in opsLogs" :key="log.id">
              <td><span class="badge badge-info">{{ opsTypeLabel(log.logType) }}</span></td>
              <td>{{ log.title }}</td>
              <td>{{ log.executor || '-' }}</td>
              <td style="font-size:12px">{{ log.executedAt?.slice(0, 16) || log.createdAt?.slice(0, 16) }}</td>
              <td>{{ log.result || '-' }}</td>
              <td style="white-space:nowrap">
                <button class="btn-ghost btn-sm" @click="deleteOpsLog(log.id)">✕</button>
              </td>
            </tr>
            <tr v-if="!opsLogs.length"><td colspan="6" style="text-align:center;color:var(--text-tertiary)">暂无运维日志</td></tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- ═══════ 售后变更 Tab ═══════ -->
    <template v-if="activeTab === 'change'">
      <div class="tab-toolbar">
        <select class="form-input" style="width:260px" v-model="changeCustomerId" @change="loadChangeRequests">
          <option value="">选择客户...</option>
          <option v-for="c in customers" :key="c.id" :value="c.id">{{ c.name }}</option>
        </select>
        <select class="form-input" style="width:160px" v-model="changeStatusFilter" @change="loadChangeRequests">
          <option value="">全部状态</option>
          <option value="draft">草稿</option>
          <option value="pending_ccb">待CCB审批</option>
          <option value="approved">已批准</option>
          <option value="rejected">已拒绝</option>
          <option value="implemented">已实施</option>
          <option value="closed">已关闭</option>
        </select>
        <button class="btn btn-primary" :disabled="!changeCustomerId" @click="openChangeModal">+ 新建变更请求</button>
      </div>
      <div class="table-wrap" v-if="changeCustomerId">
        <table class="table">
          <thead><tr><th>标题</th><th>变更类型</th><th>关联项目</th><th>状态</th><th>提交人</th><th>创建时间</th><th></th></tr></thead>
          <tbody>
            <tr v-for="cr in changeRequests" :key="cr.id">
              <td>{{ cr.title }}</td>
              <td><span class="badge">{{ changeTypeLabel(cr.changeType) }}</span></td>
              <td style="font-size:12px">{{ cr.projectId?.slice(0, 8) || '-' }}</td>
              <td><span class="badge" :class="changeStatusBadge(cr.status)">{{ changeStatusLabel(cr.status) }}</span></td>
              <td>{{ cr.requestedBy || '-' }}</td>
              <td style="font-size:12px">{{ cr.createdAt?.slice(0, 16) }}</td>
              <td style="white-space:nowrap">
                <button v-if="cr.status === 'draft'" class="btn-ghost btn-sm" @click="updateChangeStatus(cr, 'pending_ccb')">提交审批</button>
                <button v-if="cr.status === 'approved'" class="btn-ghost btn-sm" @click="updateChangeStatus(cr, 'implemented')">标记实施</button>
                <button class="btn-ghost btn-sm" @click="editChangeRequest(cr)">✎</button>
              </td>
            </tr>
            <tr v-if="!changeRequests.length"><td colspan="7" style="text-align:center;color:var(--text-tertiary)">暂无变更请求</td></tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- ═══════ 事故复盘 Tab ═══════ -->
    <template v-if="activeTab === 'incident'">
      <div class="tab-toolbar">
        <select class="form-input" style="width:260px" v-model="incidentProjectId" @change="loadIncidents">
          <option value="">选择项目...</option>
          <option v-for="p in projects" :key="p.id" :value="p.id">{{ p.name }}</option>
        </select>
        <select class="form-input" style="width:160px" v-model="incidentSeverityFilter" @change="loadIncidents">
          <option value="">全部严重级</option>
          <option value="critical">严重</option>
          <option value="major">较重</option>
          <option value="minor">轻微</option>
        </select>
        <button class="btn btn-primary" :disabled="!incidentProjectId" @click="openIncidentModal">+ 新建事故报告</button>
      </div>
      <div class="table-wrap" v-if="incidentProjectId">
        <table class="table">
          <thead><tr><th>标题</th><th>事故类型</th><th>严重级</th><th>状态</th><th>停机时长</th><th>影响用户</th><th>检测时间</th><th></th></tr></thead>
          <tbody>
            <tr v-for="inc in incidentReports" :key="inc.id">
              <td>{{ inc.title }}</td>
              <td>{{ incidentTypeLabel(inc.incidentType) }}</td>
              <td><span class="badge" :class="{ 'badge-danger': inc.severity === 'critical', 'badge-warning': inc.severity === 'major', 'badge-info': inc.severity === 'minor' }">{{ incidentSeverityLabel(inc.severity) }}</span></td>
              <td><span class="badge" :class="incidentStatusBadge(inc.status)">{{ incidentStatusLabel(inc.status) }}</span></td>
              <td>{{ inc.downtimeMinutes ? inc.downtimeMinutes + '分钟' : '-' }}</td>
              <td>{{ inc.affectedUsers || '-' }}</td>
              <td style="font-size:12px">{{ inc.detectedAt?.slice(0, 16) || '-' }}</td>
              <td style="white-space:nowrap">
                <button class="btn-ghost btn-sm" @click="editIncident(inc)">✎</button>
                <button class="btn-ghost btn-sm" @click="deleteIncident(inc.id)">✕</button>
              </td>
            </tr>
            <tr v-if="!incidentReports.length"><td colspan="8" style="text-align:center;color:var(--text-tertiary)">暂无事故报告</td></tr>
          </tbody>
        </table>
      </div>
      <div v-if="selectedIncident" style="margin-top:16px">
        <h3>5Why 分析 — {{ selectedIncident.title }}</h3>
        <div class="incident-detail">
          <div class="form-group"><label>根本原因</label><p>{{ selectedIncident.rootCause || '未填写' }}</p></div>
          <div class="form-group"><label>影响分析</label><p>{{ selectedIncident.impactAnalysis || '未填写' }}</p></div>
          <div class="form-group"><label>预防措施</label><p>{{ selectedIncident.preventiveActions || '未填写' }}</p></div>
        </div>
      </div>
    </template>

    <!-- ═══════ 工单统计 Tab ═══════ -->
    <template v-if="activeTab === 'stats'">
      <div class="contract-summary">
        <div class="stat-card"><div class="stat-label">总工单</div><div class="stat-value">{{ tickets.length }}</div></div>
        <div class="stat-card danger"><div class="stat-label">未解决</div><div class="stat-value">{{ stats.open || 0 }}</div></div>
        <div class="stat-card info"><div class="stat-label">SLA 达成率</div><div class="stat-value">{{ stats.slaCompliancePct || '100.0' }}%</div></div>
      </div>
      <div style="display:grid;grid-template-columns:1fr 1fr;gap:16px;margin-top:16px">
        <div class="stats-panel">
          <h3>按类型分布</h3>
          <div class="bar-chart">
            <div v-for="item in typeDistribution" :key="item.label" class="bar-row">
              <span class="bar-label">{{ item.label }}</span>
              <div class="bar-track"><div class="bar-fill" :style="{ width: item.pct + '%', background: item.color }"></div></div>
              <span class="bar-value">{{ item.count }}</span>
            </div>
          </div>
        </div>
        <div class="stats-panel">
          <h3>按优先级分布</h3>
          <div class="bar-chart">
            <div v-for="item in priorityDistribution" :key="item.label" class="bar-row">
              <span class="bar-label">{{ item.label }}</span>
              <div class="bar-track"><div class="bar-fill" :style="{ width: item.pct + '%', background: item.color }"></div></div>
              <span class="bar-value">{{ item.count }}</span>
            </div>
          </div>
        </div>
      </div>
      <div class="stats-panel" style="margin-top:16px">
        <h3>近 6 月趋势（创建 vs 解决）</h3>
        <div class="trend-chart">
          <div v-for="m in trendData" :key="m.month" class="trend-col">
            <div class="trend-bars">
              <div class="trend-bar created" :style="{ height: m.createdPx + 'px' }" :title="'创建: ' + m.created"></div>
              <div class="trend-bar resolved" :style="{ height: m.resolvedPx + 'px' }" :title="'解决: ' + m.resolved"></div>
            </div>
            <span class="trend-label">{{ m.month }}</span>
          </div>
        </div>
        <div style="display:flex;gap:16px;margin-top:8px;font-size:12px">
          <span><span style="display:inline-block;width:12px;height:12px;background:#3b82f6;border-radius:2px;vertical-align:middle"></span> 创建</span>
          <span><span style="display:inline-block;width:12px;height:12px;background:#10b981;border-radius:2px;vertical-align:middle"></span> 解决</span>
        </div>
      </div>
    </template>

    <!-- ═══════ 满意度调查 Tab ═══════ -->
    <template v-if="activeTab === 'survey'">
      <div class="tab-toolbar">
        <select class="form-input" style="width:260px" v-model="surveyCustomerId" @change="loadSurveys">
          <option value="">选择客户...</option>
          <option v-for="c in customers" :key="c.id" :value="c.id">{{ c.name }}</option>
        </select>
        <select class="form-input" style="width:160px" v-model="surveyTypeFilter" @change="loadSurveys">
          <option value="">全部类型</option>
          <option value="NPS">NPS</option>
          <option value="CSAT">CSAT</option>
          <option value="CES">CES</option>
          <option value="QBR">QBR</option>
        </select>
        <button class="btn btn-primary" :disabled="!surveyCustomerId" @click="openSurveyModal">+ 新建调查</button>
      </div>
      <div v-if="surveyCustomerId && surveys.length" class="contract-summary" style="margin-top:12px">
        <div class="stat-card"><div class="stat-label">NPS 得分</div><div class="stat-value">{{ npsScore }}</div></div>
        <div class="stat-card info"><div class="stat-label">推荐者</div><div class="stat-value">{{ npsBreakdown.promoters }}</div></div>
        <div class="stat-card warning"><div class="stat-label">被动者</div><div class="stat-value">{{ npsBreakdown.passives }}</div></div>
        <div class="stat-card danger"><div class="stat-label">贬损者</div><div class="stat-value">{{ npsBreakdown.detractors }}</div></div>
      </div>
      <div class="table-wrap" v-if="surveyCustomerId">
        <table class="table">
          <thead><tr><th>调查类型</th><th>评分</th><th>反馈</th><th>创建时间</th></tr></thead>
          <tbody>
            <tr v-for="s in filteredSurveys" :key="s.id">
              <td><span class="badge badge-info">{{ s.surveyType || s.type || '-' }}</span></td>
              <td>{{ s.score ?? s.npsScore ?? '-' }}</td>
              <td style="max-width:300px;overflow:hidden;text-overflow:ellipsis">{{ s.feedback || s.comment || '-' }}</td>
              <td style="font-size:12px">{{ s.createdAt?.slice(0, 16) }}</td>
            </tr>
            <tr v-if="!filteredSurveys.length"><td colspan="4" style="text-align:center;color:var(--text-tertiary)">暂无调查记录</td></tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- ═══════ 通用弹窗 ═══════ -->
    <div v-if="showGenericModal" class="modal-overlay" @click.self="showGenericModal = false">
      <div class="modal">
        <div class="modal-header"><h2>{{ genericModalTitle }}</h2><button class="btn-ghost" @click="showGenericModal = false">✕</button></div>
        <div class="modal-body">
          <div v-for="f in genericModalFields" :key="f.key" class="form-group">
            <label>{{ f.label }}{{ f.required ? ' *' : '' }}</label>
            <select v-if="f.type === 'select'" class="form-input" v-model="genericForm[f.key]">
              <option v-for="o in f.options" :key="o.value" :value="o.value">{{ o.label }}</option>
            </select>
            <textarea v-else-if="f.type === 'textarea'" class="form-input" v-model="genericForm[f.key]" rows="3"></textarea>
            <input v-else :type="f.type || 'text'" class="form-input" v-model="genericForm[f.key]" />
          </div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-ghost" @click="showGenericModal = false">{{ $t('common.cancel') }}</button>
          <button class="btn btn-primary" @click="handleGenericSave">{{ $t('common.save') }}</button>
        </div>
      </div>
    </div>

    <!-- 新建/编辑工单弹窗 -->
    <div v-if="showModal" class="modal-overlay" @click.self="showModal = false">
      <div class="modal">
        <div class="modal-header"><h2>{{ editing ? $t('ticket.edit') : $t('ticket.add') }}</h2><button class="btn-ghost" @click="showModal = false">✕</button></div>
        <div class="modal-body">
          <div class="form-group" v-if="!editing"><label>{{ $t('ticket.title') }} *</label><input class="form-input" v-model="form.title" /></div>
          <div class="form-group" v-else><label>{{ $t('ticket.title') }}</label><input class="form-input" v-model="form.title" disabled /></div>
          <div class="form-grid2">
            <div class="form-group"><label>{{ $t('ticket.status') }}</label>
              <select class="form-input" v-model="form.status">
                <option value="open">{{ $t('ticket.status_open') }}</option><option value="in_progress">{{ $t('ticket.status_in_progress') }}</option>
                <option value="waiting">{{ $t('ticket.status_waiting') }}</option><option value="resolved">{{ $t('ticket.status_resolved') }}</option><option value="closed">{{ $t('ticket.status_closed') }}</option>
              </select>
            </div>
            <div class="form-group"><label>{{ $t('ticket.priority') }}</label>
              <select class="form-input" v-model="form.priority">
                <option value="P0">P0 {{ $t('ticket.urgent') }}</option><option value="P1">P1 {{ $t('ticket.high') }}</option><option value="P2">P2 {{ $t('ticket.medium') }}</option><option value="P3">P3 {{ $t('ticket.low') }}</option>
              </select>
            </div>
            <div class="form-group"><label>{{ $t('ticket.assignee') }}</label><input class="form-input" v-model="form.assigneeId" /></div>
            <div class="form-group"><label>{{ $t('ticket.sla') }}（留空按 SLA 配置自动计算）</label><input class="form-input" type="datetime-local" v-model="form.slaDueAt" /></div>
          </div>
          <div class="form-group" v-if="!editing"><label>{{ $t('ticket.customer') }} *</label>
            <select class="form-input" v-model="form.customerId">
              <option value="" disabled>选择客户</option>
              <option v-for="c in customers" :key="c.id" :value="c.id">{{ c.name }}</option>
            </select>
          </div>
          <div class="form-group" v-if="!editing"><label>{{ $t('ticket.type') }}</label>
            <select class="form-input" v-model="form.ticketType">
              <option value="incident">{{ $t('ticket.type_incident') }}</option><option value="request">{{ $t('ticket.type_request') }}</option>
              <option value="complaint">{{ $t('ticket.type_complaint') }}</option><option value="consultation">{{ $t('ticket.type_consultation') }}</option>
            </select>
          </div>
          <div class="form-group" v-if="form.ticketType === 'complaint'"><label>投诉级别</label>
            <select class="form-input" v-model="form.complaintLevel">
              <option value="normal">一般投诉</option><option value="serious">严重投诉</option><option value="major">重大投诉（升级管理层）</option>
            </select>
          </div>
          <div class="form-group"><label>{{ $t('ticket.resolution') }}</label><textarea class="form-input" v-model="form.resolution" rows="3"></textarea></div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-ghost" @click="showModal = false">{{ $t('common.cancel') }}</button>
          <button class="btn btn-primary" @click="handleSave" :disabled="!editing && !form.title">{{ $t('common.save') }}</button>
        </div>
      </div>
    </div>

    <!-- 客户验证弹窗 -->
    <div v-if="showVerify" class="modal-overlay" @click.self="showVerify = false">
      <div class="modal">
        <div class="modal-header"><h2>客户验证 · {{ verifyForm.title }}</h2><button class="btn-ghost" @click="showVerify = false">✕</button></div>
        <div class="modal-body">
          <div class="form-group"><label>验证结果</label>
            <select class="form-input" v-model="verifyForm.result">
              <option value="pass">通过（关单并评价）</option>
              <option value="fail">不通过（重新打开）</option>
            </select>
          </div>
          <template v-if="verifyForm.result === 'pass'">
            <div class="form-group"><label>满意度评分（1-5）</label>
              <select class="form-input" v-model.number="verifyForm.satisfactionScore">
                <option v-for="n in 5" :key="n" :value="n">{{ n }} 分</option>
              </select>
            </div>
            <div class="form-group"><label>满意度意见</label><textarea class="form-input" v-model="verifyForm.satisfactionComment" rows="2"></textarea></div>
          </template>
        </div>
        <div class="modal-footer">
          <button class="btn btn-ghost" @click="showVerify = false">{{ $t('common.cancel') }}</button>
          <button class="btn btn-primary" @click="handleVerify">确认</button>
        </div>
      </div>
    </div>

    <!-- SLA 配置弹窗 -->
    <div v-if="showSla" class="modal-overlay" @click.self="showSla = false">
      <div class="modal" style="max-width:720px">
        <div class="modal-header"><h2>SLA 配置（响应/解决时限）</h2><button class="btn-ghost" @click="showSla = false">✕</button></div>
        <div class="modal-body">
          <div class="table-wrap">
            <table class="table">
              <thead><tr><th>名称</th><th>级别</th><th>响应(分钟)</th><th>解决(分钟)</th><th>支持时段</th><th></th></tr></thead>
              <tbody>
                <tr v-for="s in slaConfigs" :key="s.id">
                  <td>{{ s.name }}</td><td>{{ s.priority }}</td>
                  <td>{{ s.responseTimeMin }}</td><td>{{ s.resolutionTimeMin }}</td>
                  <td>{{ s.supportHours || '-' }}</td>
                  <td><button class="btn-ghost btn-sm" @click="editSla(s)">✎</button></td>
                </tr>
                <tr v-if="!slaConfigs.length"><td colspan="6" style="text-align:center;color:var(--text-tertiary)">暂无配置（创建工单时不计时）</td></tr>
              </tbody>
            </table>
          </div>
          <div class="form-grid2" style="margin-top:12px">
            <div class="form-group"><label>名称</label><input class="form-input" v-model="slaForm.name" /></div>
            <div class="form-group"><label>级别</label>
              <select class="form-input" v-model="slaForm.priority"><option>P0</option><option>P1</option><option>P2</option><option>P3</option></select>
            </div>
            <div class="form-group"><label>响应时限(分钟)</label><input class="form-input" type="number" v-model.number="slaForm.responseTimeMin" /></div>
            <div class="form-group"><label>解决时限(分钟)</label><input class="form-input" type="number" v-model.number="slaForm.resolutionTimeMin" /></div>
            <div class="form-group"><label>支持时段</label>
              <select class="form-input" v-model="slaForm.supportHours"><option value="5x8">5x8 工作日</option><option value="7x8">7x8</option><option value="7x24">7x24 全天候</option></select>
            </div>
          </div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-ghost" @click="showSla = false">{{ $t('common.cancel') }}</button>
          <button class="btn btn-primary" @click="saveSla" :disabled="!slaForm.name">保存配置</button>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useDataStore } from '@/stores/data'
import { api } from '@/stores/app'
import { useI18n } from 'vue-i18n'

const { t } = useI18n()
const store = useDataStore()

// ── 公共状态 ──
const loading = ref(false)
const activeTab = ref('tickets')
const customers = ref([])
const customerMap = ref({})
const projects = ref([])

// ── 工单 Tab ──
const search = ref('')
const statusFilter = ref('all')
const showModal = ref(false)
const editing = ref(false)
const form = ref({})
const tickets = ref([])
const stats = ref({})
const showVerify = ref(false)
const verifyForm = ref({})
const showSla = ref(false)
const slaConfigs = ref([])
const slaForm = ref({})

// ── 运维交接 Tab ──
const handoverProjectId = ref('')
const opsHandovers = ref([])
const selectedHandover = ref(null)
const handoverItems = ref([])
const emergencyCustomerId = ref('')
const emergencyPlans = ref([])

// ── 日常运维 Tab ──
const opsProjectId = ref('')
const opsLogs = ref([])
const opsTypeFilter = ref('')
const opsStats = ref({})

// ── 售后变更 Tab ──
const changeCustomerId = ref('')
const changeRequests = ref([])
const changeStatusFilter = ref('')

// ── 事故复盘 Tab ──
const incidentProjectId = ref('')
const incidentReports = ref([])
const incidentSeverityFilter = ref('')
const selectedIncident = ref(null)

// ── 满意度调查 Tab ──
const surveyCustomerId = ref('')
const surveys = ref([])
const surveyTypeFilter = ref('')

// ── 通用弹窗 ──
const showGenericModal = ref(false)
const genericModalTitle = ref('')
const genericModalFields = ref([])
const genericModalSave = ref(null)
const genericForm = ref({})

// ── Computed ──
const filteredTickets = computed(() => {
  let list = tickets.value
  if (search.value) {
    const s = search.value.toLowerCase()
    list = list.filter(t => t.title?.toLowerCase().includes(s) || t.ticketNumber?.toLowerCase().includes(s))
  }
  if (statusFilter.value === 'complaint') list = list.filter(t => t.ticketType === 'complaint')
  else if (statusFilter.value !== 'all') list = list.filter(t => t.status === statusFilter.value)
  return list
})
const complaintCount = computed(() => tickets.value.filter(t => t.ticketType === 'complaint').length)

const typeDistribution = computed(() => {
  const map = {}
  tickets.value.forEach(t => { const k = t.ticketType || 'other'; map[k] = (map[k] || 0) + 1 })
  const max = Math.max(...Object.values(map), 1)
  const colors = { incident: '#ef4444', request: '#3b82f6', complaint: '#f59e0b', consultation: '#10b981', other: '#6b7280' }
  return Object.entries(map).map(([k, v]) => ({ label: ticketTypeLabel(k), count: v, pct: Math.round(v / max * 100), color: colors[k] || '#6b7280' }))
})

const priorityDistribution = computed(() => {
  const map = {}
  tickets.value.forEach(t => { const k = t.priority || 'P2'; map[k] = (map[k] || 0) + 1 })
  const max = Math.max(...Object.values(map), 1)
  const colors = { P0: '#ef4444', P1: '#f59e0b', P2: '#3b82f6', P3: '#6b7280' }
  return Object.entries(map).sort().map(([k, v]) => ({ label: k, count: v, pct: Math.round(v / max * 100), color: colors[k] || '#6b7280' }))
})

const trendData = computed(() => {
  const months = []
  const now = new Date()
  for (let i = 5; i >= 0; i--) {
    const d = new Date(now.getFullYear(), now.getMonth() - i, 1)
    const key = d.getFullYear() + '-' + String(d.getMonth() + 1).padStart(2, '0')
    months.push({ month: key.slice(2), created: 0, resolved: 0, createdPx: 0, resolvedPx: 0 })
  }
  tickets.value.forEach(t => {
    const cm = t.createdAt?.slice(0, 7)
    const rm = t.resolvedAt?.slice(0, 7)
    const ci = months.findIndex(m => m.month === cm?.slice(2))
    if (ci >= 0) months[ci].created++
    const ri = months.findIndex(m => m.month === rm?.slice(2))
    if (ri >= 0) months[ri].resolved++
  })
  const max = Math.max(...months.map(m => Math.max(m.created, m.resolved)), 1)
  months.forEach(m => { m.createdPx = Math.round(m.created / max * 80); m.resolvedPx = Math.round(m.resolved / max * 80) })
  return months
})

const filteredSurveys = computed(() => {
  if (!surveyTypeFilter.value) return surveys.value
  return surveys.value.filter(s => (s.surveyType || s.type) === surveyTypeFilter.value)
})

const npsBreakdown = computed(() => {
  let promoters = 0, passives = 0, detractors = 0
  surveys.value.forEach(s => {
    const score = s.score ?? s.npsScore
    if (score == null) return
    if (score >= 9) promoters++
    else if (score >= 7) passives++
    else detractors++
  })
  return { promoters, passives, detractors }
})

const npsScore = computed(() => {
  const total = npsBreakdown.value.promoters + npsBreakdown.value.passives + npsBreakdown.value.detractors
  if (!total) return '-'
  return Math.round((npsBreakdown.value.promoters - npsBreakdown.value.detractors) / total * 100)
})

// ── Tab 切换 ──
function switchTab(tab) {
  activeTab.value = tab
  if (tab === 'tickets') loadData()
  if (tab === 'handover' && handoverProjectId.value) loadHandovers()
  if (tab === 'opslog' && opsProjectId.value) loadOpsLogs()
  if (tab === 'change' && changeCustomerId.value) loadChangeRequests()
  if (tab === 'incident' && incidentProjectId.value) loadIncidents()
  if (tab === 'survey' && surveyCustomerId.value) loadSurveys()
}

// ── 工单 CRUD ──
function customerName(id) { return customerMap.value[id] || (id ? id.slice(0, 8) : '-') }
function isTerminal(t) { return ['resolved', 'verified', 'closed'].includes(t.status) }
function isOverdue(t) { return t.slaDueAt && new Date(t.slaDueAt) < new Date() && !isTerminal(t) }
function slaCountdown(t) {
  if (!t.slaDueAt) return '-'
  const ms = new Date(t.slaDueAt) - new Date()
  if (ms <= 0) return '已超时 ' + Math.round(-ms / 3600000) + 'h'
  const h = ms / 3600000
  return h >= 24 ? Math.round(h / 24) + 'd' : h.toFixed(1) + 'h'
}
function slaClass(t) {
  if (isOverdue(t) || t.slaBreached) return 'sla-overdue'
  if (t.slaWarnStage === '80') return 'sla-warn80'
  if (t.slaWarnStage === '50') return 'sla-warn50'
  return ''
}
function ticketTypeLabel(v) { return { incident: t('ticket.type_incident'), request: t('ticket.type_request'), complaint: t('ticket.type_complaint'), consultation: t('ticket.type_consultation'), change: t('ticket.type_change') }[v] || v }
function ticketStatusLabel(s) { return { open: t('ticket.status_open'), in_progress: t('ticket.status_in_progress'), waiting: t('ticket.status_waiting'), resolved: t('ticket.status_resolved'), closed: t('ticket.status_closed'), escalated: '已升级', verified: '已验证', reopened: '重新打开', assigned: '已分配' }[s] || s }
function ticketStatusBadge(s) { return { open: 'badge-danger', in_progress: 'badge-warning', waiting: 'badge-info', resolved: 'badge-success', closed: 'badge-default', escalated: 'badge-danger', verified: 'badge-success', reopened: 'badge-warning', assigned: 'badge-info' }[s] || 'badge-default' }
function priorityBadge(p) { return { P0: 'badge-danger', P1: 'badge-warning', P2: 'badge-info', P3: 'badge-default', urgent: 'badge-danger', high: 'badge-warning', medium: 'badge-info', low: 'badge-default' }[p] || 'badge-default' }
function complaintLevelLabel(l) { return { normal: '一般', serious: '严重', major: '重大' }[l] || l }

function openEdit(t) { editing.value = true; form.value = { ...t }; showModal.value = true }
function openCreate() { editing.value = false; form.value = { status: 'open', priority: 'P2', ticketType: 'incident', complaintLevel: 'normal' }; showModal.value = true }
async function handleSave() {
  const payload = { ...form.value }
  if (payload.slaDueAt && payload.slaDueAt.includes('T')) payload.slaDueAt = new Date(payload.slaDueAt).toISOString()
  if (editing.value) {
    await store.updateSupportTicket(payload.id, payload)
  } else {
    await api.post(`/customers/${payload.customerId}/support-tickets`, payload)
  }
  showModal.value = false
  await loadData()
}
async function handleDelete(id) {
  if (!confirm(t('common.confirmDelete'))) return
  await api.delete(`/support-tickets/${id}`)
  await loadData()
}
async function handleRespond(t) {
  await api.post(`/support-tickets/${t.id}/respond`, {})
  await loadData()
}
function openVerify(t) { verifyForm.value = { id: t.id, title: t.title, result: 'pass', satisfactionScore: 5, satisfactionComment: '' }; showVerify.value = true }
async function handleVerify() {
  await api.post(`/support-tickets/${verifyForm.value.id}/verify`, {
    result: verifyForm.value.result,
    satisfactionScore: verifyForm.value.satisfactionScore,
    satisfactionComment: verifyForm.value.satisfactionComment,
  })
  showVerify.value = false
  await loadData()
}

async function openSlaConfig() {
  const res = await api.get('/sla-configs')
  slaConfigs.value = res.data?.data || []
  slaForm.value = { priority: 'P2', supportHours: '5x8' }
  showSla.value = true
}
function editSla(s) { slaForm.value = { ...s } }
async function saveSla() {
  if (slaForm.value.id) await api.put(`/sla-configs/${slaForm.value.id}`, slaForm.value)
  else await api.post('/sla-configs', slaForm.value)
  await openSlaConfig()
}

async function loadData() {
  loading.value = true
  try {
    const [tkRes, stRes, custRes, projRes] = await Promise.all([
      api.get('/all/support-tickets'),
      api.get('/support-tickets/stats'),
      api.get('/customers'),
      api.get('/projects'),
    ])
    tickets.value = tkRes.data?.data || []
    stats.value = stRes.data?.data || {}
    customers.value = custRes.data?.data || []
    customerMap.value = Object.fromEntries(customers.value.map(c => [c.id, c.name]))
    projects.value = projRes.data?.data || []
  } catch (e) { /* 保持空态 */ }
  loading.value = false
}

// ── 运维交接 ──
async function loadHandovers() {
  if (!handoverProjectId.value) return
  opsHandovers.value = await store.fetchOpsHandovers(handoverProjectId.value)
  selectedHandover.value = null
  handoverItems.value = []
}
async function selectHandover(h) {
  selectedHandover.value = h
  handoverItems.value = await store.fetchOpsHandoverItems(h.id)
}
async function acceptHandover(id) {
  await store.acceptOpsHandover(id)
  await loadHandovers()
}
async function submitHandover(h) {
  await store.updateOpsHandover(h.id, { status: 'submitted' })
  await loadHandovers()
}
function toggleHandoverItem(item) {
  const newStatus = item.checkStatus === 'checked' ? 'unchecked' : 'checked'
  store.updateOpsHandoverItem(item.id, { checkStatus: newStatus })
  item.checkStatus = newStatus
}
function handoverStatusLabel(s) { return { draft: '草稿', submitted: '已提交', accepted: '已接收' }[s] || s }
function handoverCategoryLabel(c) { return { document: '文档', config: '配置', access: '权限', credential: '凭据', training: '培训', monitoring: '监控' }[c] || c }

function openHandoverModal() {
  genericModalTitle.value = '新建运维交接'
  genericModalFields.value = [
    { key: 'title', label: '交接标题', type: 'text', required: true },
    { key: 'handoverManager', label: '交接经理', type: 'text' },
    { key: 'opsManager', label: '运维经理', type: 'text' },
    { key: 'handoverDate', label: '交接日期', type: 'date' },
    { key: 'remark', label: '备注', type: 'textarea' },
  ]
  genericForm.value = {}
  genericModalSave.value = async () => {
    await store.createOpsHandover(handoverProjectId.value, genericForm.value)
    await loadHandovers()
  }
  showGenericModal.value = true
}

async function loadEmergencyPlans() {
  if (!emergencyCustomerId.value) return
  emergencyPlans.value = await store.fetchEmergencyPlans(emergencyCustomerId.value)
}
function openEmergencyModal() {
  genericModalTitle.value = '新建应急预案'
  genericModalFields.value = [
    { key: 'scenario', label: '场景', type: 'text', required: true },
    { key: 'contactPerson', label: '联系人', type: 'text' },
    { key: 'phone', label: '电话', type: 'text' },
    { key: 'estimatedDuration', label: '预计时长(分钟)', type: 'number' },
  ]
  genericForm.value = {}
  genericModalSave.value = async () => {
    await store.createEmergencyPlan(emergencyCustomerId.value, genericForm.value)
    await loadEmergencyPlans()
  }
  showGenericModal.value = true
}
async function deleteEmergency(id) {
  if (!confirm('确认删除此预案？')) return
  await store.deleteEmergencyPlan(id)
  await loadEmergencyPlans()
}

// ── 日常运维 ──
async function loadOpsLogs() {
  if (!opsProjectId.value) return
  let logs = await store.fetchOperationLogs(opsProjectId.value)
  if (opsTypeFilter.value) logs = logs.filter(l => l.logType === opsTypeFilter.value)
  opsLogs.value = logs
  const now = new Date()
  const thisMonth = now.getFullYear() + '-' + String(now.getMonth() + 1).padStart(2, '0')
  const monthLogs = logs.filter(l => l.executedAt?.startsWith(thisMonth) || l.createdAt?.startsWith(thisMonth))
  opsStats.value = {
    inspection: monthLogs.filter(l => l.logType === 'inspection').length,
    alert: monthLogs.filter(l => l.logType === 'alert').length,
    backupRate: (() => {
      const backups = monthLogs.filter(l => l.logType === 'backup')
      if (!backups.length) return '100'
      const success = backups.filter(l => l.result === 'success' || l.status === 'success').length
      return Math.round(success / backups.length * 100).toString()
    })(),
  }
}
function opsTypeLabel(v) { return { inspection: '巡检', alert: '告警', backup: '备份', patch: '补丁', capacity: '容量', drill: '演练' }[v] || v }
function openOpsLogModal() {
  genericModalTitle.value = '新建运维日志'
  genericModalFields.value = [
    { key: 'logType', label: '类型', type: 'select', required: true, options: [
      { value: 'inspection', label: '巡检' }, { value: 'alert', label: '告警' },
      { value: 'backup', label: '备份' }, { value: 'patch', label: '补丁' },
      { value: 'capacity', label: '容量' }, { value: 'drill', label: '演练' },
    ]},
    { key: 'title', label: '标题', type: 'text', required: true },
    { key: 'executor', label: '执行人', type: 'text' },
    { key: 'executedAt', label: '执行时间', type: 'date' },
    { key: 'result', label: '结果', type: 'textarea' },
  ]
  genericForm.value = {}
  genericModalSave.value = async () => {
    await store.createOperationLog(opsProjectId.value, genericForm.value)
    await loadOpsLogs()
  }
  showGenericModal.value = true
}
async function deleteOpsLog(id) {
  if (!confirm('确认删除？')) return
  await store.deleteOperationLog(id)
  await loadOpsLogs()
}

// ── 售后变更 ──
async function loadChangeRequests() {
  if (!changeCustomerId.value) return
  let crs = await store.fetchChangeRequests(changeCustomerId.value)
  if (changeStatusFilter.value) crs = crs.filter(c => c.status === changeStatusFilter.value)
  changeRequests.value = crs
}
function changeTypeLabel(v) { return { config: '配置变更', feature: '功能变更', infra: '基础设施', access: '权限变更', other: '其他' }[v] || v || '-' }
function changeStatusLabel(s) { return { draft: '草稿', pending_ccb: '待CCB审批', approved: '已批准', rejected: '已拒绝', implemented: '已实施', closed: '已关闭' }[s] || s }
function changeStatusBadge(s) { return { draft: 'badge-default', pending_ccb: 'badge-warning', approved: 'badge-success', rejected: 'badge-danger', implemented: 'badge-info', closed: 'badge-default' }[s] || 'badge-default' }
function openChangeModal() {
  genericModalTitle.value = '新建变更请求'
  genericModalFields.value = [
    { key: 'title', label: '标题', type: 'text', required: true },
    { key: 'changeType', label: '变更类型', type: 'select', options: [
      { value: 'config', label: '配置变更' }, { value: 'feature', label: '功能变更' },
      { value: 'infra', label: '基础设施' }, { value: 'access', label: '权限变更' }, { value: 'other', label: '其他' },
    ]},
    { key: 'reason', label: '变更原因', type: 'textarea' },
    { key: 'requestedBy', label: '提交人', type: 'text' },
  ]
  genericForm.value = { customerId: changeCustomerId.value }
  genericModalSave.value = async () => {
    await store.createChangeRequest(genericForm.value)
    await loadChangeRequests()
  }
  showGenericModal.value = true
}
function editChangeRequest(cr) {
  genericModalTitle.value = '编辑变更请求'
  genericModalFields.value = [
    { key: 'title', label: '标题', type: 'text', required: true },
    { key: 'changeType', label: '变更类型', type: 'select', options: [
      { value: 'config', label: '配置变更' }, { value: 'feature', label: '功能变更' },
      { value: 'infra', label: '基础设施' }, { value: 'access', label: '权限变更' }, { value: 'other', label: '其他' },
    ]},
    { key: 'reason', label: '变更原因', type: 'textarea' },
  ]
  genericForm.value = { ...cr }
  genericModalSave.value = async () => {
    await store.updateChangeRequest(cr.id, genericForm.value)
    await loadChangeRequests()
  }
  showGenericModal.value = true
}
async function updateChangeStatus(cr, newStatus) {
  await store.updateChangeRequest(cr.id, { status: newStatus })
  await loadChangeRequests()
}

// ── 事故复盘 ──
async function loadIncidents() {
  if (!incidentProjectId.value) return
  let incs = await store.fetchIncidentReports(incidentProjectId.value)
  if (incidentSeverityFilter.value) incs = incs.filter(i => i.severity === incidentSeverityFilter.value)
  incidentReports.value = incs
  selectedIncident.value = null
}
function incidentTypeLabel(v) { return { outage: '宕机', performance: '性能劣化', data_loss: '数据丢失', security: '安全事件', config_error: '配置错误', other: '其他' }[v] || v || '-' }
function incidentSeverityLabel(s) { return { critical: '严重', major: '较重', minor: '轻微' }[s] || s }
function incidentStatusLabel(s) { return { open: '待处理', investigating: '调查中', resolved: '已解决', postmortem_done: '复盘完成' }[s] || s }
function incidentStatusBadge(s) { return { open: 'badge-danger', investigating: 'badge-warning', resolved: 'badge-success', postmortem_done: 'badge-info' }[s] || 'badge-default' }
function openIncidentModal() {
  genericModalTitle.value = '新建事故报告'
  genericModalFields.value = [
    { key: 'title', label: '标题', type: 'text', required: true },
    { key: 'incidentType', label: '事故类型', type: 'select', options: [
      { value: 'outage', label: '宕机' }, { value: 'performance', label: '性能劣化' },
      { value: 'data_loss', label: '数据丢失' }, { value: 'security', label: '安全事件' },
      { value: 'config_error', label: '配置错误' }, { value: 'other', label: '其他' },
    ]},
    { key: 'severity', label: '严重级', type: 'select', options: [
      { value: 'critical', label: '严重' }, { value: 'major', label: '较重' }, { value: 'minor', label: '轻微' },
    ]},
    { key: 'detectedAt', label: '检测时间', type: 'date' },
    { key: 'resolvedAt', label: '解决时间', type: 'date' },
    { key: 'downtimeMinutes', label: '停机时长(分钟)', type: 'number' },
    { key: 'affectedUsers', label: '影响用户数', type: 'number' },
    { key: 'rootCause', label: '根本原因（5Why）', type: 'textarea' },
    { key: 'impactAnalysis', label: '影响分析', type: 'textarea' },
    { key: 'preventiveActions', label: '预防措施', type: 'textarea' },
  ]
  genericForm.value = { projectId: incidentProjectId.value }
  genericModalSave.value = async () => {
    await store.createIncidentReport(genericForm.value)
    await loadIncidents()
  }
  showGenericModal.value = true
}
function editIncident(inc) {
  selectedIncident.value = inc
}
async function deleteIncident(id) {
  if (!confirm('确认删除？')) return
  await store.deleteIncidentReport(id)
  await loadIncidents()
}

// ── 满意度调查 ──
async function loadSurveys() {
  if (!surveyCustomerId.value) return
  surveys.value = await store.fetchCustomerSurveys(surveyCustomerId.value)
}
function openSurveyModal() {
  genericModalTitle.value = '新建满意度调查'
  genericModalFields.value = [
    { key: 'surveyType', label: '调查类型', type: 'select', required: true, options: [
      { value: 'NPS', label: 'NPS' }, { value: 'CSAT', label: 'CSAT' },
      { value: 'CES', label: 'CES' }, { value: 'QBR', label: 'QBR' },
    ]},
    { key: 'score', label: '评分（0-10）', type: 'number' },
    { key: 'feedback', label: '反馈', type: 'textarea' },
  ]
  genericForm.value = {}
  genericModalSave.value = async () => {
    await store.createCustomerSurvey(surveyCustomerId.value, genericForm.value)
    await loadSurveys()
  }
  showGenericModal.value = true
}

// ── 通用弹窗保存 ──
async function handleGenericSave() {
  if (genericModalSave.value) await genericModalSave.value()
  showGenericModal.value = false
}

onMounted(loadData)

// ── Sprint12 AI 工单分类 ──
async function handleAIClassify(ticket) {
  try {
    const result = await store.aiClassifyTicket(ticket.id)
    if (result) {
      ticket.ticketType = result.type || ticket.ticketType
      ticket.priority = result.priority || ticket.priority
    }
    alert('AI 分类完成')
  } catch (e) { alert('AI 分类失败') }
}
</script>

<style scoped>
.form-grid2 { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; }
.sla-overdue { color: #ef4444; font-weight: 600; }
.sla-warn80 { color: #f59e0b; font-weight: 600; }
.sla-warn50 { color: #eab308; }
.sla-cell { font-size: 12px; white-space: nowrap; }

.tab-bar { display: flex; gap: 0; border-bottom: 2px solid var(--border-primary, #e5e7eb); margin-bottom: 16px; overflow-x: auto; }
.tab-item { padding: 8px 16px; cursor: pointer; font-size: 13px; color: var(--text-secondary, #6b7280); border-bottom: 2px solid transparent; margin-bottom: -2px; white-space: nowrap; transition: all 0.15s; }
.tab-item:hover { color: var(--text-primary, #111827); }
.tab-item.active { color: var(--color-primary, #3b82f6); border-bottom-color: var(--color-primary, #3b82f6); font-weight: 600; }

.tab-toolbar { display: flex; gap: 8px; align-items: center; margin-bottom: 12px; }
.row-selected { background: var(--bg-secondary, #f9fafb); }

.stats-panel { background: var(--bg-primary, #fff); border: 1px solid var(--border-primary, #e5e7eb); border-radius: 8px; padding: 16px; }
.stats-panel h3 { font-size: 14px; margin-bottom: 12px; color: var(--text-primary, #111827); }

.bar-chart { display: flex; flex-direction: column; gap: 8px; }
.bar-row { display: flex; align-items: center; gap: 8px; }
.bar-label { width: 60px; font-size: 12px; text-align: right; color: var(--text-secondary, #6b7280); }
.bar-track { flex: 1; height: 20px; background: var(--bg-secondary, #f3f4f6); border-radius: 4px; overflow: hidden; }
.bar-fill { height: 100%; border-radius: 4px; transition: width 0.3s; }
.bar-value { width: 30px; font-size: 12px; font-weight: 600; }

.trend-chart { display: flex; gap: 12px; align-items: flex-end; height: 100px; padding-top: 10px; }
.trend-col { flex: 1; display: flex; flex-direction: column; align-items: center; }
.trend-bars { display: flex; gap: 3px; align-items: flex-end; height: 80px; }
.trend-bar { width: 14px; border-radius: 2px 2px 0 0; min-height: 2px; }
.trend-bar.created { background: #3b82f6; }
.trend-bar.resolved { background: #10b981; }
.trend-label { font-size: 11px; color: var(--text-secondary, #6b7280); margin-top: 4px; }

.incident-detail { display: grid; grid-template-columns: 1fr; gap: 12px; background: var(--bg-secondary, #f9fafb); padding: 16px; border-radius: 8px; }
.incident-detail .form-group { margin-bottom: 0; }
.incident-detail label { font-weight: 600; font-size: 13px; }
.incident-detail p { margin: 4px 0 0; font-size: 13px; color: var(--text-secondary, #374151); }
</style>
