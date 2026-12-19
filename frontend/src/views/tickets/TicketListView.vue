<template>
  <div class="page-view">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ $t('ticket.title') }}</h1>
        <p class="page-subtitle">{{ $t('ticket.ui.subtitle') }}</p>
      </div>
      <div class="page-actions">
        <button class="btn btn-ghost" @click="openSlaConfig">{{ $t('ticket.ui.slaConfig') }}</button>
        <button v-perm="'ticket:create'" class="btn btn-primary" @click="openCreate">+ {{ $t('ticket.add') }}</button>
      </div>
    </div>

    <div class="tab-bar">
      <div class="tab-item" :class="{ active: activeTab === 'tickets' }" @click="switchTab('tickets')">{{ $t('ticket.ui.management') }}</div>
      <div class="tab-item" :class="{ active: activeTab === 'handover' }" @click="switchTab('handover')">{{ $t('ticket.ui.handover') }}</div>
      <div class="tab-item" :class="{ active: activeTab === 'opslog' }" @click="switchTab('opslog')">{{ $t('ticket.ui.operations') }}</div>
      <div class="tab-item" :class="{ active: activeTab === 'change' }" @click="switchTab('change')">{{ $t('ticket.ui.changes') }}</div>
      <div class="tab-item" :class="{ active: activeTab === 'incident' }" @click="switchTab('incident')">{{ $t('ticket.ui.incidents') }}</div>
      <div class="tab-item" :class="{ active: activeTab === 'stats' }" @click="switchTab('stats')">{{ $t('ticket.ui.statistics') }}</div>
      <div class="tab-item" :class="{ active: activeTab === 'survey' }" @click="switchTab('survey')">{{ $t('ticket.ui.surveys') }}</div>
    </div>

    <!-- ═══════ 工单管理 Tab ═══════ -->
    <template v-if="activeTab === 'tickets'">
      <div class="contract-summary">
        <div class="stat-card"><div class="stat-label">{{ $t('ticket.total') }}</div><div class="stat-value">{{ tickets.length }}</div></div>
        <div class="stat-card danger"><div class="stat-label">{{ $t('ticket.ui.unresolved') }}</div><div class="stat-value">{{ stats.open || 0 }}</div></div>
        <div class="stat-card warning"><div class="stat-label">{{ $t('ticket.ui.slaBreach') }}</div><div class="stat-value">{{ stats.breached || 0 }}</div></div>
        <div class="stat-card info"><div class="stat-label">{{ $t('ticket.ui.slaCompliance') }}</div><div class="stat-value">{{ stats.slaCompliancePct || '100.0' }}%</div></div>
        <div class="stat-card accent"><div class="stat-label">{{ $t('ticket.ui.complaints') }}</div><div class="stat-value">{{ complaintCount }}</div></div>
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
        <div class="filter-chip" :class="{ active: statusFilter === 'complaint' }" @click="statusFilter = 'complaint'">{{ $t('ticket.ui.complaintFlow') }}</div>
      </div>

      <div v-if="loading" style="text-align:center;padding:40px;color:var(--text-tertiary)">{{ $t('common.loading') }}</div>

      <template v-else>
        <div class="table-wrap">
          <table class="table">
            <thead>
              <tr>
                <th>{{ $t('ticket.number') }}</th><th>{{ $t('ticket.title') }}</th><th>{{ $t('ticket.customer') }}</th><th>{{ $t('ticket.priority') }}</th>
                <th>{{ $t('ticket.type') }}</th><th>{{ $t('ticket.ui.slaRemaining') }}</th><th>{{ $t('ticket.ui.level') }}</th><th>{{ $t('ticket.status') }}</th><th>{{ $t('ticket.createdAt') }}</th><th></th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="ticket in filteredTickets" :key="ticket.id">
                <td><span style="font-family:var(--font-mono);font-size:12px">{{ ticket.ticketNumber }}</span></td>
                <td>
                  {{ ticket.title }}
                  <span v-if="ticket.ticketType === 'complaint' && ticket.complaintLevel" class="badge badge-danger" style="margin-left:6px">{{ complaintLevelLabel(ticket.complaintLevel) }}</span>
                </td>
                <td>{{ customerName(ticket.customerId) }}</td>
                <td><span class="badge" :class="priorityBadge(ticket.priority)">{{ ticket.priority }}</span></td>
                <td>{{ ticketTypeLabel(ticket.ticketType) }}</td>
                <td>
                  <span v-if="!ticket.slaDueAt">-</span>
                  <span v-else-if="isTerminal(ticket)">{{ $t('ticket.ui.terminal') }}</span>
                  <span v-else class="sla-cell" :class="slaClass(ticket)">
                    {{ slaCountdownLabel(ticket) }}
                    <span v-if="ticket.slaBreached" class="badge badge-danger" style="margin-left:4px">{{ $t('ticket.ui.breached') }}</span>
                  </span>
                </td>
                <td><span class="badge" :class="ticket.escalationLevel >= 2 ? 'badge-danger' : ticket.escalationLevel === 1 ? 'badge-warning' : 'badge-default'">L{{ (ticket.escalationLevel || 0) + 1 }}</span></td>
                <td><span class="badge" :class="ticketStatusBadge(ticket.status)">{{ ticketStatusLabel(ticket.status) }}</span></td>
                <td style="font-size:12px">{{ ticket.createdAt?.slice(0, 16) }}</td>
                <td style="white-space:nowrap">
                  <button class="btn-ghost btn-sm btn-ai" :title="$t('ticket.ui.aiClassify')" @click="handleAIClassify(ticket)">🤖</button>
                  <button v-if="ticket.status === 'open'" v-perm="'ticket:assign'" class="btn-ghost btn-sm" :title="$t('ticket.ui.respondTitle')" @click="handleRespond(ticket)">{{ $t('ticket.ui.respond') }}</button>
                  <button v-if="ticket.status === 'resolved'" class="btn-ghost btn-sm" :title="$t('ticket.ui.customerVerify')" @click="openVerify(ticket)">{{ $t('ticket.ui.verify') }}</button>
                  <button class="btn-ghost btn-sm" @click="openEdit(ticket)">✎</button>
                  <button class="btn-ghost btn-sm" @click="handleDelete(ticket.id)">✕</button>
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
          <option value="">{{ $t('ticket.ui.selectProject') }}</option>
          <option v-for="p in projects" :key="p.id" :value="p.id">{{ p.name }}</option>
        </select>
        <button class="btn btn-primary" :disabled="!handoverProjectId" @click="openHandoverModal">+ {{ $t('ticket.ui.newHandover') }}</button>
      </div>
      <div class="table-wrap" v-if="handoverProjectId">
        <table class="table">
          <thead><tr><th>{{ $t('ticket.ui.title') }}</th><th>{{ $t('ticket.ui.handoverManager') }}</th><th>{{ $t('ticket.ui.opsManager') }}</th><th>{{ $t('ticket.ui.handoverDate') }}</th><th>{{ $t('common.status') }}</th><th>{{ $t('ticket.createdAt') }}</th><th></th></tr></thead>
          <tbody>
            <tr v-for="h in opsHandovers" :key="h.id" :class="{ 'row-selected': selectedHandover?.id === h.id }" style="cursor:pointer" @click="selectHandover(h)">
              <td>{{ h.title }}</td>
              <td>{{ h.handoverManager || '-' }}</td>
              <td>{{ h.opsManager || '-' }}</td>
              <td>{{ h.handoverDate || '-' }}</td>
              <td><span class="badge" :class="{ 'badge-default': h.status === 'draft', 'badge-warning': h.status === 'submitted', 'badge-success': h.status === 'accepted' }">{{ handoverStatusLabel(h.status) }}</span></td>
              <td style="font-size:12px">{{ h.createdAt?.slice(0, 16) }}</td>
              <td style="white-space:nowrap">
                <button v-if="h.status === 'submitted'" class="btn-ghost btn-sm" @click.stop="acceptHandover(h.id)">{{ $t('ticket.ui.approved') }}</button>
                <button v-if="h.status === 'draft'" class="btn-ghost btn-sm" @click.stop="submitHandover(h)">{{ $t('ticket.ui.submit') }}</button>
              </td>
            </tr>
            <tr v-if="!opsHandovers.length"><td colspan="7" style="text-align:center;color:var(--text-tertiary)">{{ $t('ticket.ui.noHandovers') }}</td></tr>
          </tbody>
        </table>
      </div>

      <div v-if="selectedHandover" style="margin-top:16px">
        <h3 style="margin-bottom:8px">{{ $t('ticket.ui.handoverChecklist') }} — {{ selectedHandover.title }}</h3>
        <div class="table-wrap">
          <table class="table">
            <thead><tr><th style="width:40px">✓</th><th>{{ $t('ticket.ui.category') }}</th><th>{{ $t('ticket.ui.checklistItem') }}</th><th>{{ $t('ticket.ui.remark') }}</th></tr></thead>
            <tbody>
              <tr v-for="item in handoverItems" :key="item.id">
                <td><input type="checkbox" :checked="item.checkStatus === 'checked'" @change="toggleHandoverItem(item)" /></td>
                <td><span class="badge badge-info">{{ handoverCategoryLabel(item.category) }}</span></td>
                <td>{{ item.item }}</td>
                <td style="font-size:12px;color:var(--text-secondary)">{{ item.remark || '-' }}</td>
              </tr>
              <tr v-if="!handoverItems.length"><td colspan="4" style="text-align:center;color:var(--text-tertiary)">{{ $t('ticket.ui.noChecklist') }}</td></tr>
            </tbody>
          </table>
        </div>
      </div>

      <div style="margin-top:20px">
        <h3>{{ $t('ticket.ui.emergencyPlans') }}</h3>
        <div class="tab-toolbar" style="margin-top:8px">
          <select class="form-input" style="width:260px" v-model="emergencyCustomerId" @change="loadEmergencyPlans">
            <option value="">{{ $t('ticket.ui.selectCustomerHint') }}</option>
            <option v-for="c in customers" :key="c.id" :value="c.id">{{ c.name }}</option>
          </select>
          <button class="btn btn-primary" :disabled="!emergencyCustomerId" @click="openEmergencyModal">+ {{ $t('ticket.ui.newPlan') }}</button>
        </div>
        <div class="table-wrap" v-if="emergencyCustomerId">
          <table class="table">
            <thead><tr><th>{{ $t('ticket.ui.scenario') }}</th><th>{{ $t('ticket.ui.contact') }}</th><th>{{ $t('ticket.ui.phone') }}</th><th>{{ $t('ticket.ui.duration') }}</th><th></th></tr></thead>
            <tbody>
              <tr v-for="ep in emergencyPlans" :key="ep.id">
                <td>{{ ep.scenario }}</td>
                <td>{{ ep.contactPerson || '-' }}</td>
                <td>{{ ep.phone || '-' }}</td>
                <td>{{ ep.estimatedDuration ? $t('ticket.ui.minutes', { count: ep.estimatedDuration }) : '-' }}</td>
                <td><button class="btn-ghost btn-sm" @click="deleteEmergency(ep.id)">✕</button></td>
              </tr>
              <tr v-if="!emergencyPlans.length"><td colspan="5" style="text-align:center;color:var(--text-tertiary)">{{ $t('ticket.ui.noPlans') }}</td></tr>
            </tbody>
          </table>
        </div>
      </div>
    </template>

    <!-- ═══════ 日常运维 Tab ═══════ -->
    <template v-if="activeTab === 'opslog'">
      <div class="tab-toolbar">
        <select class="form-input" style="width:260px" v-model="opsProjectId" @change="loadOpsLogs">
          <option value="">{{ $t('ticket.ui.selectProject') }}</option>
          <option v-for="p in projects" :key="p.id" :value="p.id">{{ p.name }}</option>
        </select>
        <select class="form-input" style="width:160px" v-model="opsTypeFilter" @change="loadOpsLogs">
          <option value="">{{ $t('ticket.ui.allTypes') }}</option>
          <option value="inspection">{{ $t('ticket.ui.inspection') }}</option>
          <option value="alert">{{ $t('ticket.ui.alert') }}</option>
          <option value="backup">{{ $t('ticket.ui.backup') }}</option>
          <option value="patch">{{ $t('ticket.ui.patch') }}</option>
          <option value="capacity">{{ $t('ticket.ui.capacity') }}</option>
          <option value="drill">{{ $t('ticket.ui.drill') }}</option>
        </select>
        <button class="btn btn-primary" :disabled="!opsProjectId" @click="openOpsLogModal">+ {{ $t('ticket.ui.newOpsLog') }}</button>
      </div>
      <div class="contract-summary" v-if="opsProjectId" style="margin-top:12px">
        <div class="stat-card"><div class="stat-label">{{ $t('ticket.ui.monthlyInspections') }}</div><div class="stat-value">{{ opsStats.inspection || 0 }}</div></div>
        <div class="stat-card warning"><div class="stat-label">{{ $t('ticket.ui.alertsHandled') }}</div><div class="stat-value">{{ opsStats.alert || 0 }}</div></div>
        <div class="stat-card info"><div class="stat-label">{{ $t('ticket.ui.backupRate') }}</div><div class="stat-value">{{ opsStats.backupRate || '100' }}%</div></div>
      </div>
      <div class="table-wrap" v-if="opsProjectId">
        <table class="table">
          <thead><tr><th>{{ $t('ticket.type') }}</th><th>{{ $t('ticket.ui.title') }}</th><th>{{ $t('ticket.ui.executor') }}</th><th>{{ $t('ticket.ui.time') }}</th><th>{{ $t('ticket.ui.result') }}</th><th></th></tr></thead>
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
            <tr v-if="!opsLogs.length"><td colspan="6" style="text-align:center;color:var(--text-tertiary)">{{ $t('ticket.ui.noOpsLogs') }}</td></tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- ═══════ 售后变更 Tab ═══════ -->
    <template v-if="activeTab === 'change'">
      <div class="tab-toolbar">
        <select class="form-input" style="width:260px" v-model="changeCustomerId" @change="loadChangeRequests">
          <option value="">{{ $t('ticket.ui.selectCustomerHint') }}</option>
          <option v-for="c in customers" :key="c.id" :value="c.id">{{ c.name }}</option>
        </select>
        <select class="form-input" style="width:160px" v-model="changeStatusFilter" @change="loadChangeRequests">
          <option value="">{{ $t('ticket.ui.allStatuses') }}</option>
          <option value="draft">{{ $t('ticket.ui.draft') }}</option>
          <option value="pending_ccb">{{ $t('ticket.ui.pendingCcb') }}</option>
          <option value="approved">{{ $t('ticket.ui.changeApproved') }}</option>
          <option value="rejected">{{ $t('ticket.ui.rejected') }}</option>
          <option value="implemented">{{ $t('ticket.ui.implemented') }}</option>
          <option value="closed">{{ $t('ticket.status_closed') }}</option>
        </select>
        <button class="btn btn-primary" :disabled="!changeCustomerId" @click="openChangeModal">+ {{ $t('ticket.ui.newChange') }}</button>
      </div>
      <div class="table-wrap" v-if="changeCustomerId">
        <table class="table">
          <thead><tr><th>{{ $t('ticket.ui.title') }}</th><th>{{ $t('ticket.ui.changeType') }}</th><th>{{ $t('ticket.ui.project') }}</th><th>{{ $t('common.status') }}</th><th>{{ $t('ticket.ui.requestedBy') }}</th><th>{{ $t('ticket.createdAt') }}</th><th></th></tr></thead>
          <tbody>
            <tr v-for="cr in changeRequests" :key="cr.id">
              <td>{{ cr.title }}</td>
              <td><span class="badge">{{ changeTypeLabel(cr.changeType) }}</span></td>
              <td style="font-size:12px">{{ cr.projectId?.slice(0, 8) || '-' }}</td>
              <td><span class="badge" :class="changeStatusBadge(cr.status)">{{ changeStatusLabel(cr.status) }}</span></td>
              <td>{{ cr.requestedBy || '-' }}</td>
              <td style="font-size:12px">{{ cr.createdAt?.slice(0, 16) }}</td>
              <td style="white-space:nowrap">
                <button v-if="cr.status === 'draft'" class="btn-ghost btn-sm" @click="updateChangeStatus(cr, 'pending_ccb')">{{ $t('ticket.ui.submitApproval') }}</button>
                <button v-if="cr.status === 'approved'" class="btn-ghost btn-sm" @click="updateChangeStatus(cr, 'implemented')">{{ $t('ticket.ui.markImplemented') }}</button>
                <button class="btn-ghost btn-sm" @click="editChangeRequest(cr)">✎</button>
              </td>
            </tr>
            <tr v-if="!changeRequests.length"><td colspan="7" style="text-align:center;color:var(--text-tertiary)">{{ $t('ticket.ui.noChanges') }}</td></tr>
          </tbody>
        </table>
      </div>
    </template>

    <!-- ═══════ 事故复盘 Tab ═══════ -->
    <template v-if="activeTab === 'incident'">
      <div class="tab-toolbar">
        <select class="form-input" style="width:260px" v-model="incidentProjectId" @change="loadIncidents">
          <option value="">{{ $t('ticket.ui.selectProject') }}</option>
          <option v-for="p in projects" :key="p.id" :value="p.id">{{ p.name }}</option>
        </select>
        <select class="form-input" style="width:160px" v-model="incidentSeverityFilter" @change="loadIncidents">
          <option value="">{{ $t('ticket.ui.allSeverities') }}</option>
          <option value="critical">{{ $t('ticket.ui.critical') }}</option>
          <option value="major">{{ $t('ticket.ui.major') }}</option>
          <option value="minor">{{ $t('ticket.ui.minor') }}</option>
        </select>
        <button class="btn btn-primary" :disabled="!incidentProjectId" @click="openIncidentModal">+ {{ $t('ticket.ui.newIncident') }}</button>
      </div>
      <div class="table-wrap" v-if="incidentProjectId">
        <table class="table">
          <thead><tr><th>{{ $t('ticket.ui.title') }}</th><th>{{ $t('ticket.ui.incidentType') }}</th><th>{{ $t('ticket.ui.severity') }}</th><th>{{ $t('common.status') }}</th><th>{{ $t('ticket.ui.downtime') }}</th><th>{{ $t('ticket.ui.affectedUsers') }}</th><th>{{ $t('ticket.ui.detectedAt') }}</th><th></th></tr></thead>
          <tbody>
            <tr v-for="inc in incidentReports" :key="inc.id">
              <td>{{ inc.title }}</td>
              <td>{{ incidentTypeLabel(inc.incidentType) }}</td>
              <td><span class="badge" :class="{ 'badge-danger': inc.severity === 'critical', 'badge-warning': inc.severity === 'major', 'badge-info': inc.severity === 'minor' }">{{ incidentSeverityLabel(inc.severity) }}</span></td>
              <td><span class="badge" :class="incidentStatusBadge(inc.status)">{{ incidentStatusLabel(inc.status) }}</span></td>
              <td>{{ inc.downtimeMinutes ? $t('ticket.ui.minutes', { count: inc.downtimeMinutes }) : '-' }}</td>
              <td>{{ inc.affectedUsers || '-' }}</td>
              <td style="font-size:12px">{{ inc.detectedAt?.slice(0, 16) || '-' }}</td>
              <td style="white-space:nowrap">
                <button class="btn-ghost btn-sm" @click="editIncident(inc)">✎</button>
                <button class="btn-ghost btn-sm" @click="deleteIncident(inc.id)">✕</button>
              </td>
            </tr>
            <tr v-if="!incidentReports.length"><td colspan="8" style="text-align:center;color:var(--text-tertiary)">{{ $t('ticket.ui.noIncidents') }}</td></tr>
          </tbody>
        </table>
      </div>
      <div v-if="selectedIncident" style="margin-top:16px">
        <h3>{{ $t('ticket.ui.fiveWhy') }} — {{ selectedIncident.title }}</h3>
        <div class="incident-detail">
          <div class="form-group"><label>{{ $t('ticket.ui.rootCause') }}</label><p>{{ selectedIncident.rootCause || $t('ticket.ui.notFilled') }}</p></div>
          <div class="form-group"><label>{{ $t('ticket.ui.impact') }}</label><p>{{ selectedIncident.impactAnalysis || $t('ticket.ui.notFilled') }}</p></div>
          <div class="form-group"><label>{{ $t('ticket.ui.prevention') }}</label><p>{{ selectedIncident.preventiveActions || $t('ticket.ui.notFilled') }}</p></div>
        </div>
      </div>
    </template>

    <!-- ═══════ 工单统计 Tab ═══════ -->
    <template v-if="activeTab === 'stats'">
      <div class="contract-summary">
        <div class="stat-card"><div class="stat-label">{{ $t('ticket.ui.total') }}</div><div class="stat-value">{{ tickets.length }}</div></div>
        <div class="stat-card danger"><div class="stat-label">{{ $t('ticket.ui.unresolved') }}</div><div class="stat-value">{{ stats.open || 0 }}</div></div>
        <div class="stat-card info"><div class="stat-label">{{ $t('ticket.ui.slaCompliance') }}</div><div class="stat-value">{{ stats.slaCompliancePct || '100.0' }}%</div></div>
      </div>
      <div style="display:grid;grid-template-columns:1fr 1fr;gap:16px;margin-top:16px">
        <div class="stats-panel">
          <h3>{{ $t('ticket.ui.typeDistribution') }}</h3>
          <div class="bar-chart">
            <div v-for="item in typeDistribution" :key="item.label" class="bar-row">
              <span class="bar-label">{{ item.label }}</span>
              <div class="bar-track"><div class="bar-fill" :style="{ width: item.pct + '%', background: item.color }"></div></div>
              <span class="bar-value">{{ item.count }}</span>
            </div>
          </div>
        </div>
        <div class="stats-panel">
          <h3>{{ $t('ticket.ui.priorityDistribution') }}</h3>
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
        <h3>{{ $t('ticket.ui.trend') }}</h3>
        <div class="trend-chart">
          <div v-for="m in trendData" :key="m.month" class="trend-col">
            <div class="trend-bars">
              <div class="trend-bar created" :style="{ height: m.createdPx + 'px' }" :title="$t('ticket.ui.created') + ': ' + m.created"></div>
              <div class="trend-bar resolved" :style="{ height: m.resolvedPx + 'px' }" :title="$t('ticket.ui.resolved') + ': ' + m.resolved"></div>
            </div>
            <span class="trend-label">{{ m.month }}</span>
          </div>
        </div>
        <div style="display:flex;gap:16px;margin-top:8px;font-size:12px">
          <span><span style="display:inline-block;width:12px;height:12px;background:#3b82f6;border-radius:2px;vertical-align:middle"></span> {{ $t('ticket.ui.created') }}</span>
          <span><span style="display:inline-block;width:12px;height:12px;background:#10b981;border-radius:2px;vertical-align:middle"></span> {{ $t('ticket.ui.resolved') }}</span>
        </div>
      </div>
    </template>

    <!-- ═══════ 满意度调查 Tab ═══════ -->
    <template v-if="activeTab === 'survey'">
      <div class="tab-toolbar">
        <select class="form-input" style="width:260px" v-model="surveyCustomerId" @change="loadSurveys">
          <option value="">{{ $t('ticket.ui.selectCustomerHint') }}</option>
          <option v-for="c in customers" :key="c.id" :value="c.id">{{ c.name }}</option>
        </select>
        <select class="form-input" style="width:160px" v-model="surveyTypeFilter" @change="loadSurveys">
          <option value="">{{ $t('ticket.ui.allTypes') }}</option>
          <option value="NPS">NPS</option>
          <option value="CSAT">CSAT</option>
          <option value="CES">CES</option>
          <option value="QBR">QBR</option>
        </select>
        <button class="btn btn-primary" :disabled="!surveyCustomerId" @click="openSurveyModal">+ {{ $t('ticket.ui.newSurvey') }}</button>
      </div>
      <div v-if="surveyCustomerId && surveys.length" class="contract-summary" style="margin-top:12px">
        <div class="stat-card"><div class="stat-label">{{ $t('ticket.ui.npsScore') }}</div><div class="stat-value">{{ npsScore }}</div></div>
        <div class="stat-card info"><div class="stat-label">{{ $t('ticket.ui.promoters') }}</div><div class="stat-value">{{ npsBreakdown.promoters }}</div></div>
        <div class="stat-card warning"><div class="stat-label">{{ $t('ticket.ui.passives') }}</div><div class="stat-value">{{ npsBreakdown.passives }}</div></div>
        <div class="stat-card danger"><div class="stat-label">{{ $t('ticket.ui.detractors') }}</div><div class="stat-value">{{ npsBreakdown.detractors }}</div></div>
      </div>
      <div class="table-wrap" v-if="surveyCustomerId">
        <table class="table">
          <thead><tr><th>{{ $t('ticket.ui.surveyType') }}</th><th>{{ $t('ticket.ui.score') }}</th><th>{{ $t('ticket.ui.feedback') }}</th><th>{{ $t('ticket.createdAt') }}</th></tr></thead>
          <tbody>
            <tr v-for="s in filteredSurveys" :key="s.id">
              <td><span class="badge badge-info">{{ s.surveyType || s.type || '-' }}</span></td>
              <td>{{ s.score ?? s.npsScore ?? '-' }}</td>
              <td style="max-width:300px;overflow:hidden;text-overflow:ellipsis">{{ s.feedback || s.comment || '-' }}</td>
              <td style="font-size:12px">{{ s.createdAt?.slice(0, 16) }}</td>
            </tr>
            <tr v-if="!filteredSurveys.length"><td colspan="4" style="text-align:center;color:var(--text-tertiary)">{{ $t('ticket.ui.noSurveys') }}</td></tr>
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
                <option v-for="status in ticketStatusOptions(form.originalStatus, editing)" :key="status" :value="status">{{ ticketStatusLabel(status) }}</option>
              </select>
            </div>
            <div class="form-group"><label>{{ $t('ticket.priority') }}</label>
              <select class="form-input" v-model="form.priority">
                <option value="P0">P0 {{ $t('ticket.urgent') }}</option><option value="P1">P1 {{ $t('ticket.high') }}</option><option value="P2">P2 {{ $t('ticket.medium') }}</option><option value="P3">P3 {{ $t('ticket.low') }}</option>
              </select>
            </div>
            <div class="form-group"><label>{{ $t('ticket.assignee') }}</label><input class="form-input" v-model="form.assigneeId" /></div>
            <div class="form-group" v-if="!editing"><label>{{ $t('ticket.sla') }}{{ $t('ticket.ui.slaAutoHint') }}</label><input class="form-input" type="datetime-local" v-model="form.slaDueAt" /></div>
            <div class="form-group" v-else><label>{{ $t('ticket.sla') }}</label><span>{{ $t('ticket.ui.slaPauseHint') }}</span></div>
          </div>
          <div class="form-group" v-if="!editing"><label>{{ $t('ticket.customer') }} *</label>
            <select class="form-input" v-model="form.customerId" @change="form.contractId = ''; form.projectId = ''">
              <option value="" disabled>{{ $t('ticket.ui.selectCustomer') }}</option>
              <option v-for="c in customers" :key="c.id" :value="c.id">{{ c.name }}</option>
            </select>
          </div>
          <div class="form-grid2" v-if="!editing">
            <div class="form-group"><label>{{ $t('ticket.ui.contract') }}</label>
              <select class="form-input" v-model="form.contractId" :disabled="!form.customerId">
                <option value="">{{ $t('ticket.ui.selectContract') }}</option>
                <option v-for="ct in customerContracts" :key="ct.id" :value="ct.id">{{ ct.name }}</option>
              </select>
            </div>
            <div class="form-group"><label>{{ $t('ticket.ui.project') }}</label>
              <select class="form-input" v-model="form.projectId" :disabled="!form.customerId">
                <option value="">{{ $t('ticket.ui.selectProject') }}</option>
                <option v-for="p in customerProjects" :key="p.id" :value="p.id">{{ p.name }}</option>
              </select>
            </div>
          </div>
          <div class="form-group" v-if="!editing"><label>{{ $t('ticket.type') }}</label>
            <select class="form-input" v-model="form.ticketType">
              <option value="incident">{{ $t('ticket.type_incident') }}</option><option value="request">{{ $t('ticket.type_request') }}</option>
              <option value="complaint">{{ $t('ticket.type_complaint') }}</option><option value="consultation">{{ $t('ticket.type_consultation') }}</option>
            </select>
          </div>
          <div class="form-group" v-if="form.ticketType === 'complaint'"><label>{{ $t('ticket.ui.complaintLevel') }}</label>
            <select class="form-input" v-model="form.complaintLevel">
              <option value="normal">{{ $t('ticket.ui.normalComplaint') }}</option><option value="serious">{{ $t('ticket.ui.seriousComplaint') }}</option><option value="major">{{ $t('ticket.ui.majorComplaint') }}</option>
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
        <div class="modal-header"><h2>{{ $t('ticket.ui.customerVerify') }} · {{ verifyForm.title }}</h2><button class="btn-ghost" @click="showVerify = false">✕</button></div>
        <div class="modal-body">
          <div class="form-group"><label>{{ $t('ticket.ui.verifyResult') }}</label>
            <select class="form-input" v-model="verifyForm.result">
              <option value="pass">{{ $t('ticket.ui.verifyPass') }}</option>
              <option value="fail">{{ $t('ticket.ui.verifyFail') }}</option>
            </select>
          </div>
          <template v-if="verifyForm.result === 'pass'">
            <div class="form-group"><label>{{ $t('ticket.ui.satisfactionScore') }}</label>
              <select class="form-input" v-model.number="verifyForm.satisfactionScore">
                <option :value="0">{{ $t('ticket.ui.notRated') }}</option>
                <option v-for="n in 5" :key="n" :value="n">{{ $t('ticket.ui.points', { count: n }) }}</option>
              </select>
            </div>
            <div class="form-group"><label>{{ $t('ticket.ui.satisfactionComment') }}</label><textarea class="form-input" v-model="verifyForm.satisfactionComment" rows="2"></textarea></div>
          </template>
        </div>
        <div class="modal-footer">
          <button class="btn btn-ghost" @click="showVerify = false">{{ $t('common.cancel') }}</button>
          <button class="btn btn-primary" @click="handleVerify">{{ $t('common.confirm') }}</button>
        </div>
      </div>
    </div>

    <!-- SLA 配置弹窗 -->
    <div v-if="showSla" class="modal-overlay" @click.self="showSla = false">
      <div class="modal" style="max-width:720px">
        <div class="modal-header"><h2>{{ $t('ticket.ui.slaConfigTitle') }}</h2><button class="btn-ghost" @click="showSla = false">✕</button></div>
        <div class="modal-body">
          <div class="table-wrap">
            <table class="table">
              <thead><tr><th>{{ $t('common.name') }}</th><th>{{ $t('ticket.ui.level') }}</th><th>{{ $t('ticket.ui.responseMinutes') }}</th><th>{{ $t('ticket.ui.resolutionMinutes') }}</th><th>{{ $t('ticket.ui.supportHours') }}</th><th></th></tr></thead>
              <tbody>
                <tr v-for="s in slaConfigs" :key="s.id">
                  <td>{{ s.name }}</td><td>{{ s.priority }}</td>
                  <td>{{ s.responseTimeMin }}</td><td>{{ s.resolutionTimeMin }}</td>
                  <td>{{ s.supportHours || '-' }}</td>
                  <td><button class="btn-ghost btn-sm" @click="editSla(s)">✎</button></td>
                </tr>
                <tr v-if="!slaConfigs.length"><td colspan="6" style="text-align:center;color:var(--text-tertiary)">{{ $t('ticket.ui.noSlaConfig') }}</td></tr>
              </tbody>
            </table>
          </div>
          <div class="form-grid2" style="margin-top:12px">
            <div class="form-group"><label>{{ $t('common.name') }}</label><input class="form-input" v-model="slaForm.name" /></div>
            <div class="form-group"><label>{{ $t('ticket.ui.level') }}</label>
              <select class="form-input" v-model="slaForm.priority"><option>P0</option><option>P1</option><option>P2</option><option>P3</option></select>
            </div>
            <div class="form-group"><label>{{ $t('ticket.ui.responseLimit') }}</label><input class="form-input" type="number" v-model.number="slaForm.responseTimeMin" /></div>
            <div class="form-group"><label>{{ $t('ticket.ui.resolutionLimit') }}</label><input class="form-input" type="number" v-model.number="slaForm.resolutionTimeMin" /></div>
            <div class="form-group"><label>{{ $t('ticket.ui.supportHours') }}</label>
              <select class="form-input" v-model="slaForm.supportHours"><option value="5x8">{{ $t('ticket.ui.weekdays') }}</option><option value="7x8">7x8</option><option value="7x24">{{ $t('ticket.ui.allDay') }}</option></select>
            </div>
          </div>
        </div>
        <div class="modal-footer">
          <button class="btn btn-ghost" @click="showSla = false">{{ $t('common.cancel') }}</button>
          <button class="btn btn-primary" @click="saveSla" :disabled="!slaForm.name">{{ $t('ticket.ui.saveConfig') }}</button>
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
import { useToast } from '@/composables/useToast'
import { contractsOfCustomer, projectsOfCustomer } from '@/utils/ownership'
import { isTerminal, isOverdue, slaCountdown, slaClass, ticketStatusOptions, ticketEditPayload } from './ticketSla'

const { t } = useI18n()
const store = useDataStore()
const toast = useToast()

// Keep the shared SLA clock calculations unchanged; localize only their display output.
function slaCountdownLabel(ticket) {
  return slaCountdown(ticket)
    .replace(/^已关闭$/, () => t('ticket.status_closed'))
    .replace(/^已解决$/, () => t('ticket.status_resolved'))
    .replace(/^已暂停（历史起点未记录）$/, () => t('ticket.ui.pausedLegacy'))
    .replace(/^已暂停$/, () => t('ticket.ui.paused'))
    .replace(/^已暂停 · 暂停前已超时 (.+)$/, (_, duration) => t('ticket.ui.pausedOverdue', { duration }))
    .replace(/^已超时 (.+)$/, (_, duration) => t('ticket.ui.overdue', { duration }))
    .replace(/^已暂停 · 剩余 (.+)$/, (_, duration) => t('ticket.ui.pausedRemaining', { duration }))
}

// ── 公共状态 ──
const loading = ref(false)
const activeTab = ref('tickets')
const customers = ref([])
const customerMap = ref({})
const projects = ref([])
const contracts = ref([])
const customerContracts = computed(() => contractsOfCustomer(contracts.value, form.value.customerId))
const customerProjects = computed(() => projectsOfCustomer(projects.value, form.value.customerId))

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
const genericModalTitleFactory = ref(() => '')
const genericModalFieldsFactory = ref(() => [])
const genericModalTitle = computed(() => genericModalTitleFactory.value())
const genericModalFields = computed(() => genericModalFieldsFactory.value())
const genericModalSave = ref(null)
const genericForm = ref({})

// ── Computed ──
const filteredTickets = computed(() => {
  let list = tickets.value
  if (search.value) {
    const s = search.value.toLowerCase()
    list = list.filter(ticket => ticket.title?.toLowerCase().includes(s) || ticket.ticketNumber?.toLowerCase().includes(s))
  }
  if (statusFilter.value === 'complaint') list = list.filter(ticket => ticket.ticketType === 'complaint')
  else if (statusFilter.value !== 'all') list = list.filter(ticket => ticket.status === statusFilter.value)
  return list
})
const complaintCount = computed(() => tickets.value.filter(ticket => ticket.ticketType === 'complaint').length)

const typeDistribution = computed(() => {
  const map = {}
  tickets.value.forEach(ticket => { const k = ticket.ticketType || 'other'; map[k] = (map[k] || 0) + 1 })
  const max = Math.max(...Object.values(map), 1)
  const colors = { incident: '#ef4444', request: '#3b82f6', complaint: '#f59e0b', consultation: '#10b981', other: '#6b7280' }
  return Object.entries(map).map(([k, v]) => ({ label: ticketTypeLabel(k), count: v, pct: Math.round(v / max * 100), color: colors[k] || '#6b7280' }))
})

const priorityDistribution = computed(() => {
  const map = {}
  tickets.value.forEach(ticket => { const k = ticket.priority || 'P2'; map[k] = (map[k] || 0) + 1 })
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
  tickets.value.forEach(ticket => {
    const cm = ticket.createdAt?.slice(0, 7)
    const rm = ticket.resolvedAt?.slice(0, 7)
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
function ticketTypeLabel(v) { return { incident: t('ticket.type_incident'), request: t('ticket.type_request'), complaint: t('ticket.type_complaint'), consultation: t('ticket.type_consultation'), change: t('ticket.type_change') }[v] || v }
function ticketStatusLabel(s) { return { open: t('ticket.status_open'), in_progress: t('ticket.status_in_progress'), waiting: t('ticket.status_waiting'), resolved: t('ticket.status_resolved'), closed: t('ticket.status_closed'), escalated: t('ticket.ui.escalated'), verified: t('ticket.ui.verified'), reopened: t('ticket.ui.reopened'), assigned: t('ticket.ui.assigned') }[s] || s }
function ticketStatusBadge(s) { return { open: 'badge-danger', in_progress: 'badge-warning', waiting: 'badge-info', resolved: 'badge-success', closed: 'badge-default', escalated: 'badge-danger', verified: 'badge-success', reopened: 'badge-warning', assigned: 'badge-info' }[s] || 'badge-default' }
function priorityBadge(p) { return { P0: 'badge-danger', P1: 'badge-warning', P2: 'badge-info', P3: 'badge-default', urgent: 'badge-danger', high: 'badge-warning', medium: 'badge-info', low: 'badge-default' }[p] || 'badge-default' }
function complaintLevelLabel(l) { return { normal: t('ticket.ui.normal'), serious: t('ticket.ui.critical'), major: t('ticket.ui.majorComplaintLevel') }[l] || l }

function openEdit(ticket) { editing.value = true; form.value = { ...ticket, originalStatus: ticket.status }; showModal.value = true }
function openCreate() { editing.value = false; form.value = { status: 'open', priority: 'P2', ticketType: 'incident', complaintLevel: 'normal' }; showModal.value = true }
async function handleSave() {
  const payload = editing.value ? ticketEditPayload(form.value) : { ...form.value }
  if (payload.slaDueAt && payload.slaDueAt.includes('T')) payload.slaDueAt = new Date(payload.slaDueAt).toISOString()
  try {
    if (editing.value) {
      await store.updateSupportTicket(form.value.id, payload)
    } else {
      // #30 建单前相似工单预检：提示可能重复的未关闭工单，由用户决定是否继续
      try {
        const sim = await api.get(`/customers/${payload.customerId}/support-tickets/similar`, { params: { title: payload.title } })
        const similar = sim.data?.data || []
        if (similar.length > 0) {
          const lines = similar.map(x => `${x.ticketNumber || x.id} ${x.title}`).join('\n')
          if (!window.confirm(t('ticket.ui.similarHint', { count: similar.length }) + '\n' + lines)) return
        }
      } catch { /* 预检失败不阻断建单 */ }
      await api.post(`/customers/${payload.customerId}/support-tickets`, payload)
    }
    showModal.value = false
    await loadData()
  } catch (e) {
    toast.error(e.response?.data?.message || e.message || t('common.saveFailed'))
  }
}
async function handleDelete(id) {
  if (!confirm(t('common.confirmDelete'))) return
  await api.delete(`/support-tickets/${id}`)
  await loadData()
}
async function handleRespond(ticket) {
  await api.post(`/support-tickets/${ticket.id}/respond`, {})
  await loadData()
}
function openVerify(ticket) { verifyForm.value = { id: ticket.id, title: ticket.title, result: 'pass', satisfactionScore: 0, satisfactionComment: '' }; showVerify.value = true }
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
    const [tkRes, stRes, custRes, projRes, ctRes] = await Promise.all([
      api.get('/all/support-tickets'),
      api.get('/support-tickets/stats'),
      api.get('/customers'),
      api.get('/projects'),
      api.get('/contracts'),
    ])
    tickets.value = tkRes.data?.data || []
    stats.value = stRes.data?.data || {}
    customers.value = custRes.data?.data || []
    customerMap.value = Object.fromEntries(customers.value.map(c => [c.id, c.name]))
    projects.value = projRes.data?.data || []
    contracts.value = ctRes.data?.data || []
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
function handoverStatusLabel(s) { return { draft: t('ticket.ui.draft'), submitted: t('ticket.ui.submitted'), accepted: t('ticket.ui.accepted') }[s] || s }
function handoverCategoryLabel(c) { return { document: t('ticket.ui.document'), config: t('ticket.ui.config'), access: t('ticket.ui.access'), credential: t('ticket.ui.credential'), training: t('ticket.ui.training'), monitoring: t('ticket.ui.monitoring') }[c] || c }

function openHandoverModal() {
  genericModalTitleFactory.value = () => t('ticket.ui.newOpsHandover')
  genericModalFieldsFactory.value = () => [
    { key: 'title', label: t('ticket.ui.handoverTitle'), type: 'text', required: true },
    { key: 'handoverManager', label: t('ticket.ui.handoverManager'), type: 'text' },
    { key: 'opsManager', label: t('ticket.ui.opsManager'), type: 'text' },
    { key: 'handoverDate', label: t('ticket.ui.handoverDate'), type: 'date' },
    { key: 'remark', label: t('ticket.ui.remark'), type: 'textarea' },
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
  genericModalTitleFactory.value = () => t('ticket.ui.newEmergencyPlan')
  genericModalFieldsFactory.value = () => [
    { key: 'scenario', label: t('ticket.ui.scenario'), type: 'text', required: true },
    { key: 'contactPerson', label: t('ticket.ui.contact'), type: 'text' },
    { key: 'phone', label: t('ticket.ui.phone'), type: 'text' },
    { key: 'estimatedDuration', label: t('ticket.ui.durationMinutes'), type: 'number' },
  ]
  genericForm.value = {}
  genericModalSave.value = async () => {
    await store.createEmergencyPlan(emergencyCustomerId.value, genericForm.value)
    await loadEmergencyPlans()
  }
  showGenericModal.value = true
}
async function deleteEmergency(id) {
  if (!confirm(t('ticket.ui.deletePlan'))) return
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
function opsTypeLabel(v) { return { inspection: t('ticket.ui.inspection'), alert: t('ticket.ui.alert'), backup: t('ticket.ui.backup'), patch: t('ticket.ui.patch'), capacity: t('ticket.ui.capacity'), drill: t('ticket.ui.drill') }[v] || v }
function openOpsLogModal() {
  genericModalTitleFactory.value = () => t('ticket.ui.newOpsLog')
  genericModalFieldsFactory.value = () => [
    { key: 'logType', label: t('ticket.type'), type: 'select', required: true, options: [
      { value: 'inspection', label: t('ticket.ui.inspection') }, { value: 'alert', label: t('ticket.ui.alert') },
      { value: 'backup', label: t('ticket.ui.backup') }, { value: 'patch', label: t('ticket.ui.patch') },
      { value: 'capacity', label: t('ticket.ui.capacity') }, { value: 'drill', label: t('ticket.ui.drill') },
    ]},
    { key: 'title', label: t('ticket.ui.title'), type: 'text', required: true },
    { key: 'executor', label: t('ticket.ui.executor'), type: 'text' },
    { key: 'executedAt', label: t('ticket.ui.executedAt'), type: 'date' },
    { key: 'result', label: t('ticket.ui.result'), type: 'textarea' },
  ]
  genericForm.value = {}
  genericModalSave.value = async () => {
    await store.createOperationLog(opsProjectId.value, genericForm.value)
    await loadOpsLogs()
  }
  showGenericModal.value = true
}
async function deleteOpsLog(id) {
  if (!confirm(t('common.confirmDelete'))) return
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
function changeTypeLabel(v) { return { config: t('ticket.ui.configChange'), feature: t('ticket.ui.featureChange'), infra: t('ticket.ui.infrastructure'), access: t('ticket.ui.accessChange'), other: t('common.other') }[v] || v || '-' }
function changeStatusLabel(s) { return { draft: t('ticket.ui.draft'), pending_ccb: t('ticket.ui.pendingCcb'), approved: t('ticket.ui.changeApproved'), rejected: t('ticket.ui.rejected'), implemented: t('ticket.ui.implemented'), closed: t('ticket.status_closed') }[s] || s }
function changeStatusBadge(s) { return { draft: 'badge-default', pending_ccb: 'badge-warning', approved: 'badge-success', rejected: 'badge-danger', implemented: 'badge-info', closed: 'badge-default' }[s] || 'badge-default' }
function openChangeModal() {
  genericModalTitleFactory.value = () => t('ticket.ui.newChange')
  genericModalFieldsFactory.value = () => [
    { key: 'title', label: t('ticket.ui.title'), type: 'text', required: true },
    { key: 'changeType', label: t('ticket.ui.changeType'), type: 'select', options: [
      { value: 'config', label: t('ticket.ui.configChange') }, { value: 'feature', label: t('ticket.ui.featureChange') },
      { value: 'infra', label: t('ticket.ui.infrastructure') }, { value: 'access', label: t('ticket.ui.accessChange') }, { value: 'other', label: t('common.other') },
    ]},
    { key: 'reason', label: t('ticket.ui.changeReason'), type: 'textarea' },
    { key: 'requestedBy', label: t('ticket.ui.requestedBy'), type: 'text' },
  ]
  genericForm.value = { customerId: changeCustomerId.value }
  genericModalSave.value = async () => {
    await store.createChangeRequest(genericForm.value)
    await loadChangeRequests()
  }
  showGenericModal.value = true
}
function editChangeRequest(cr) {
  genericModalTitleFactory.value = () => t('ticket.ui.editChange')
  genericModalFieldsFactory.value = () => [
    { key: 'title', label: t('ticket.ui.title'), type: 'text', required: true },
    { key: 'changeType', label: t('ticket.ui.changeType'), type: 'select', options: [
      { value: 'config', label: t('ticket.ui.configChange') }, { value: 'feature', label: t('ticket.ui.featureChange') },
      { value: 'infra', label: t('ticket.ui.infrastructure') }, { value: 'access', label: t('ticket.ui.accessChange') }, { value: 'other', label: t('common.other') },
    ]},
    { key: 'reason', label: t('ticket.ui.changeReason'), type: 'textarea' },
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
function incidentTypeLabel(v) { return { outage: t('ticket.ui.outage'), performance: t('ticket.ui.performance'), data_loss: t('ticket.ui.dataLoss'), security: t('ticket.ui.security'), config_error: t('ticket.ui.configError'), other: t('common.other') }[v] || v || '-' }
function incidentSeverityLabel(s) { return { critical: t('ticket.ui.critical'), major: t('ticket.ui.major'), minor: t('ticket.ui.minor') }[s] || s }
function incidentStatusLabel(s) { return { open: t('ticket.status_open'), investigating: t('ticket.ui.investigating'), resolved: t('ticket.resolved'), postmortem_done: t('ticket.ui.postmortemDone') }[s] || s }
function incidentStatusBadge(s) { return { open: 'badge-danger', investigating: 'badge-warning', resolved: 'badge-success', postmortem_done: 'badge-info' }[s] || 'badge-default' }
function openIncidentModal() {
  genericModalTitleFactory.value = () => t('ticket.ui.newIncident')
  genericModalFieldsFactory.value = () => [
    { key: 'title', label: t('ticket.ui.title'), type: 'text', required: true },
    { key: 'incidentType', label: t('ticket.ui.incidentType'), type: 'select', options: [
      { value: 'outage', label: t('ticket.ui.outage') }, { value: 'performance', label: t('ticket.ui.performance') },
      { value: 'data_loss', label: t('ticket.ui.dataLoss') }, { value: 'security', label: t('ticket.ui.security') },
      { value: 'config_error', label: t('ticket.ui.configError') }, { value: 'other', label: t('common.other') },
    ]},
    { key: 'severity', label: t('ticket.ui.severity'), type: 'select', options: [
      { value: 'critical', label: t('ticket.ui.critical') }, { value: 'major', label: t('ticket.ui.major') }, { value: 'minor', label: t('ticket.ui.minor') },
    ]},
    { key: 'detectedAt', label: t('ticket.ui.detectedAt'), type: 'date' },
    { key: 'resolvedAt', label: t('ticket.ui.resolvedAt'), type: 'date' },
    { key: 'downtimeMinutes', label: t('ticket.ui.downtimeMinutes'), type: 'number' },
    { key: 'affectedUsers', label: t('ticket.ui.affectedUserCount'), type: 'number' },
    { key: 'rootCause', label: t('ticket.ui.rootCauseWhy'), type: 'textarea' },
    { key: 'impactAnalysis', label: t('ticket.ui.impact'), type: 'textarea' },
    { key: 'preventiveActions', label: t('ticket.ui.prevention'), type: 'textarea' },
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
  if (!confirm(t('common.confirmDelete'))) return
  await store.deleteIncidentReport(id)
  await loadIncidents()
}

// ── 满意度调查 ──
async function loadSurveys() {
  if (!surveyCustomerId.value) return
  surveys.value = await store.fetchCustomerSurveys(surveyCustomerId.value)
}
function openSurveyModal() {
  genericModalTitleFactory.value = () => t('ticket.ui.newSatisfactionSurvey')
  genericModalFieldsFactory.value = () => [
    { key: 'surveyType', label: t('ticket.ui.surveyType'), type: 'select', required: true, options: [
      { value: 'NPS', label: 'NPS' }, { value: 'CSAT', label: 'CSAT' },
      { value: 'CES', label: 'CES' }, { value: 'QBR', label: 'QBR' },
    ]},
    { key: 'score', label: t('ticket.ui.scoreRange'), type: 'number' },
    { key: 'feedback', label: t('ticket.ui.feedback'), type: 'textarea' },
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
    alert(t('ticket.ui.aiClassified'))
  } catch (e) { alert(t('ticket.ui.aiClassifyFailed')) }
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
