<template>
  <div class="page-view" v-if="customer">
    <div class="detail-header">
      <div class="detail-title-group">
        <div style="display:flex;align-items:center;gap:var(--sp-3)">
          <button class="btn-ghost btn-icon" @click="$router.back()">←</button>
          <h1 class="detail-title">{{ customer.name }}</h1>
          <span class="badge" :class="levelBadge">{{ customer.level }}</span>
          <span v-if="customer.tier" class="badge" :class="tierBadge">{{ tierLabel(customer.tier) }}</span>
          <span v-if="customer.lifecycleStage" class="badge" :class="lifecycleBadge(customer.lifecycleStage)">{{ lifecycleLabel(customer.lifecycleStage) }}</span>
        </div>
        <p class="detail-subtitle">
          {{ customer.industry }}<template v-if="customer.industrySub"> · {{ customer.industrySub }}</template> · {{ customer.region }} · {{ typeLabel(customer.type) }}
          <template v-if="customer.source"><span class="source-chip">📌 {{ customer.source }}</span></template>
        </p>
      </div>
      <div class="detail-actions">
        <button class="btn btn-ai btn-sm" :disabled="aiChurnLoading" @click="handleAIPredictChurn">{{ aiChurnLoading ? '...' : '🤖' }} {{ aiChurnLoading ? $t('common.loading') : $t('ai.aiPredictChurn') }}</button>
        <AIResultPanel v-if="aiChurnResult" :generated-by="aiChurnResult.generatedBy || 'ai'" @regenerate="handleAIPredictChurn">{{ typeof aiChurnResult === 'string' ? aiChurnResult : JSON.stringify(aiChurnResult, null, 2) }}</AIResultPanel>
        <button class="btn btn-ai btn-sm" :disabled="aiClvLoading" @click="handleAIPredictCLV">{{ aiClvLoading ? '...' : '🤖' }} {{ aiClvLoading ? $t('common.loading') : $t('ai.aiPredictCLV') }}</button>
        <AIResultPanel v-if="aiClvResult" :generated-by="aiClvResult.generatedBy || 'ai'" @regenerate="handleAIPredictCLV">{{ typeof aiClvResult === 'string' ? aiClvResult : JSON.stringify(aiClvResult, null, 2) }}</AIResultPanel>
        <button class="btn btn-outline btn-sm" :disabled="completing" @click="handleCompleteRegistration">🏛 {{ completing ? '...' : $t('regComplete.btn') }}</button>
        <button class="btn btn-outline btn-sm" @click="handleCheckDedup(customer.name)">⊞ {{ $t('customer.checkDuplicate') }}</button>
        <button class="btn btn-outline" @click="openEditCustomer">{{ $t('common.edit') }}</button>
        <button class="btn btn-primary" @click="$router.push('/opportunities')">+ {{ $t('opportunity.create') }}</button>
      </div>
    </div>

    <!-- Duplicate Results -->
    <div v-if="dedupResults.length" class="card" style="margin-bottom:var(--sp-5);border-color:var(--warning)">
      <div class="card-header"><h3 style="color:var(--warning)">⚠ {{ $t('customer.dupFound', { count: dedupResults.length }) }}</h3></div>
      <div class="card-body">
        <div v-for="d in dedupResults" :key="d.id" class="dup-row">
          <div>
            <strong>{{ d.name }}</strong>
            <span style="color:var(--text-secondary);margin-left:8px">{{ d.industry }} · {{ d.region }}</span>
          </div>
          <button class="btn btn-outline btn-sm" @click="handleMerge(d.id)">{{ $t('customer.ui.mergeHere') }}</button>
        </div>
      </div>
    </div>

    <div class="detail-grid">
      <div>
        <!-- Basic Info -->
        <div class="card" style="margin-bottom:var(--sp-5)">
          <div class="card-header"><h3>{{ $t('customer.basicInfo') }}</h3></div>
          <div class="card-body">
            <div class="info-grid">
              <div class="info-item">
                <span class="info-label">{{ $t('customer.website') }}</span>
                <span class="info-value">{{ customer.website || '-' }}</span>
              </div>
              <div class="info-item">
                <span class="info-label">{{ $t('customer.phone') }}</span>
                <span class="info-value">
                  {{ customer.phone || '-' }}
                  <button v-if="isMasked(customer.phone)" class="reveal-link" :disabled="revealing" @click="revealSensitive('phone')">{{ $t('customer.reveal') }}</button>
                </span>
              </div>
              <div class="info-item">
                <span class="info-label">{{ $t('regComplete.creditCode') }}</span>
                <span class="info-value">{{ customer.creditCode || '-' }}</span>
              </div>
              <div class="info-item">
                <span class="info-label">{{ $t('regComplete.legalPerson') }}</span>
                <span class="info-value">{{ customer.legalPerson || '-' }}</span>
              </div>
              <div class="info-item">
                <span class="info-label">{{ $t('regComplete.registeredCapital') }}</span>
                <span class="info-value">{{ customer.registeredCapital || '-' }}</span>
              </div>
              <div class="info-item">
                <span class="info-label">{{ $t('regComplete.establishDate') }}</span>
                <span class="info-value">{{ customer.establishDate || '-' }}<template v-if="customer.regStatus"> · {{ customer.regStatus }}</template></span>
              </div>
              <div class="info-item">
                <span class="info-label">{{ $t('customer.owner') }}</span>
                <span class="info-value">{{ customer.owner || '-' }}</span>
              </div>
              <div class="info-item">
                <span class="info-label">{{ $t('customer.created') }}</span>
                <span class="info-value">{{ customer.createdAt }}</span>
              </div>
              <div class="info-item">
                <span class="info-label">{{ $t('customer.completeness') }}</span>
                <span class="info-value">
                  <div class="completeness-inline">
                    <div class="progress-bar-inline">
                      <div class="progress-fill-inline" :style="{ width: (customer.completeness || 0) + '%' }" :class="completenessColor(customer.completeness)"></div>
                    </div>
                    <span>{{ customer.completeness || 0 }}%</span>
                    <button class="reveal-link" @click="loadCompleteness">{{ $t('customer.ui.details') }}</button>
                  </div>
                </span>
              </div>
            </div>
            <!-- Tags -->
            <div v-if="customer.tags?.length" style="margin-top:var(--sp-4);display:flex;align-items:center;gap:var(--sp-2);flex-wrap:wrap">
              <span style="font:var(--text-xs);color:var(--text-secondary);margin-right:4px">{{ $t('customer.tags') }}：</span>
              <span v-for="tag in customer.tags" :key="tag" class="tag tag-secondary">{{ tag }}</span>
            </div>
          </div>
        </div>

        <!-- Tabs: Contacts / Follow-ups / Visits / Opportunities / Team / Chain / Org / Insight -->
        <div class="tabs">
          <button class="tab-item" :class="{ active: tab === 'contacts' }" @click="tab = 'contacts'">{{ $t('customer.contacts') }}</button>
          <button class="tab-item" :class="{ active: tab === 'follows' }" @click="tab = 'follows'">{{ $t('customer.followUps') }}</button>
          <button class="tab-item" :class="{ active: tab === 'visits' }" @click="switchToVisits()">{{ $t('customer.visits') }}</button>
          <button class="tab-item" :class="{ active: tab === 'opps' }" @click="tab = 'opps'">{{ $t('customer.opportunities') }}</button>
          <button class="tab-item" :class="{ active: tab === 'team' }" @click="switchToTeam()">{{ $t('customer.ui.team') }}</button>
          <button class="tab-item" :class="{ active: tab === 'chain' }" @click="tab = 'chain'">{{ $t('customer.ui.decisionGraph') }}</button>
          <button class="tab-item" :class="{ active: tab === 'org' }" @click="tab = 'org'">{{ $t('customer.ui.organization') }}</button>
          <button class="tab-item" :class="{ active: tab === 'insight' }" @click="tab = 'insight'">{{ $t('customer.ui.insight') }}</button>
          <button class="tab-item" :class="{ active: tab === 'attachments' }" @click="tab = 'attachments'; loadAttachments()">{{ $t('customer.ui.attachments') }}</button>
          <button class="tab-item" :class="{ active: tab === 'keycontacts' }" @click="tab = 'keycontacts'; loadKeyContacts()">{{ $t('customer.ui.keyPeople') }}</button>
          <button class="tab-item" :class="{ active: tab === 'changelogs' }" @click="tab = 'changelogs'; loadChangeLogs()">{{ $t('customer.ui.changeLogs') }}</button>
          <button class="tab-item" :class="{ active: tab === 'execvisits' }" @click="tab = 'execvisits'; loadExecVisits()">{{ $t('customer.ui.visitsInvites') }}</button>
          <button class="tab-item" :class="{ active: tab === 'renewal' }" @click="switchToRenewal()">{{ $t('renewal.tabRenewals') }}</button>
          <button class="tab-item" :class="{ active: tab === 'expansion' }" @click="switchToExpansion()">{{ $t('customer.ui.expansion') }}</button>
          <button class="tab-item" :class="{ active: tab === 'retention' }" @click="switchToRetention()">{{ $t('customer.ui.retention') }}</button>
        </div>

        <!-- Contacts Tab -->
        <div v-if="tab === 'contacts'">
          <div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:var(--sp-3)">
            <!-- Role Coverage -->
            <div class="coverage-bar">
              <span class="coverage-label">{{ $t('contact.coverage') }}：</span>
              <span v-for="r in roleCoverage" :key="r.key"
                :class="['coverage-role', { filled: coveredRoles.includes(r.key) }]"
                :title="r.label">{{ r.key }}</span>
            </div>
            <button class="btn btn-outline btn-sm" @click="openContactModal()">+ {{ $t('customer.addContact') }}</button>
          </div>
          <div class="contact-list">
            <div v-for="ct in customer.contacts" :key="ct.id" class="contact-card">
              <div class="avatar" :class="{ 'avatar-key': ct.isKeyContact }">{{ ct.name.charAt(0) }}</div>
              <div class="contact-info">
                <div class="contact-name">
                  {{ ct.name }}
                  <span v-if="ct.isKeyContact" class="key-badge">🔑 {{ $t('customer.ui.keyPeople') }}</span>
                  <span v-if="ct.isPrimary" class="chain-primary-star" :title="$t('customer.ui.primaryContact')">★</span>
                  <span v-for="r in contactRolesOf(ct)" :key="r" :class="['role-badge', 'role-' + r]">{{ contactRoleLabel(r) }}</span>
                </div>
                <div class="contact-role">{{ ct.title }}<template v-if="ct.department"> · {{ ct.department }}</template> · {{ ct.phone }}
                  <button v-if="isMasked(ct.phone)" class="reveal-link" :disabled="revealing" @click="revealSensitive('phone')">{{ $t('customer.reveal') }}</button>
                </div>
                <div v-if="ct.email || ct.wechat" class="contact-role">
                  <template v-if="ct.email">{{ ct.email }}
                    <button v-if="isMasked(ct.email)" class="reveal-link" :disabled="revealing" @click="revealSensitive('email')">{{ $t('customer.reveal') }}</button>
                  </template>
                  <template v-if="ct.wechat"> · {{ $t('customer.ui.wechat') }}: {{ ct.wechat }}</template>
                </div>
                <div v-if="ct.preferences" class="pref-bars">
                  <span v-for="p in parsePrefs(ct.preferences)" :key="p.k" class="pref-tag" :title="p.v">{{ p.k }}: {{ p.v }}</span>
                </div>
                <div v-if="ct.interactions?.length" class="contact-interact-count">
                  💬 {{ ct.interactions.length }} {{ $t('contact.interactions') }}
                </div>
                <div v-if="ct.status === 'left'" class="contact-status-left">{{ $t('customer.ui.left') }}</div>
              </div>
              <div style="display:flex;gap:4px;margin-left:auto">
                <button class="btn-ghost btn-sm" @click="openContactModal(ct)">✎</button>
                <button class="btn-ghost btn-sm" style="color:var(--danger)" @click="handleDeleteContact(ct)">✕</button>
              </div>
            </div>
            <div v-if="!customer.contacts?.length" style="padding:24px;text-align:center;color:var(--text-tertiary)">{{ $t('customer.ui.noContacts') }}</div>
          </div>
        </div>

        <!-- Follow-ups Tab -->
        <div v-if="tab === 'follows'">
          <div style="display:flex;justify-content:flex-end;margin-bottom:var(--sp-3)">
            <button class="btn btn-outline btn-sm" @click="openFollowUpModal()">+ {{ $t('customer.addFollowUp') }}</button>
          </div>
          <div class="timeline">
            <div v-for="f in customer.followUps" :key="f.id" class="timeline-item">
              <div class="timeline-dot" :class="{ muted: f.type !== 'meeting' }"></div>
              <div style="display:flex;justify-content:space-between;align-items:center">
                <div class="timeline-time">{{ f.date }} · {{ followUpTypeLabel(f.type) }}</div>
                <div style="display:flex;gap:4px">
                  <button class="btn-ghost btn-sm" @click="openFollowUpModal(f)">✎</button>
                  <button class="btn-ghost btn-sm" style="color:var(--danger)" @click="handleDeleteFollowUp(f)">✕</button>
                </div>
              </div>
              <div class="timeline-content">{{ f.content }}</div>
            </div>
            <div v-if="!customer.followUps?.length" style="padding:24px;text-align:center;color:var(--text-tertiary)">{{ $t('customer.ui.noFollowUps') }}</div>
          </div>
        </div>

        <!-- Visits Tab -->
        <div v-if="tab === 'visits'">
          <div style="display:flex;justify-content:flex-end;margin-bottom:var(--sp-3)">
            <button class="btn btn-outline btn-sm" @click="openVisitModal()">+ {{ $t('customer.addVisit') }}</button>
          </div>
          <div class="timeline">
            <div v-for="v in visits" :key="v.id" class="timeline-item">
              <div class="timeline-dot visit-dot"></div>
              <div style="display:flex;justify-content:space-between;align-items:flex-start">
                <div>
                  <div class="timeline-time">{{ v.date }} · {{ visitTypeLabel(v.type) }} · {{ v.location || '-' }}</div>
                  <div class="timeline-content" v-if="v.purpose"><strong>{{ v.purpose }}</strong></div>
                  <div class="timeline-content">{{ v.content }}</div>
                  <div v-if="v.feedback" class="timeline-meta">{{ $t('customer.ui.feedback') }}: {{ v.feedback }}</div>
                  <div v-if="v.nextStep" class="timeline-meta">{{ $t('common.next') }}: {{ v.nextStep }}<template v-if="v.nextDate"> ({{ v.nextDate }})</template></div>
                  <div v-if="v.participants" class="timeline-meta">{{ $t('customer.ui.participants') }}: {{ v.participants }}</div>
                </div>
                <div style="display:flex;gap:4px;flex-shrink:0">
                  <button class="btn-ghost btn-sm" @click="openVisitModal(v)">✎</button>
                  <button class="btn-ghost btn-sm" style="color:var(--danger)" @click="handleDeleteVisit(v)">✕</button>
                </div>
              </div>
            </div>
            <div v-if="!visits.length" style="padding:24px;text-align:center;color:var(--text-tertiary)">{{ $t('customer.ui.noVisits') }}</div>
          </div>
        </div>

        <!-- Opportunities Tab -->
        <div v-if="tab === 'opps'">
          <div class="table-wrap">
            <table class="table">
              <thead>
                <tr>
                  <th>{{ $t('opportunity.name') }}</th>
                  <th>{{ $t('opportunity.amount') }}</th>
                  <th>{{ $t('opportunity.stage') }}</th>
                  <th>{{ $t('opportunity.probability') }}</th>
                </tr>
              </thead>
              <tbody>
                <tr v-for="opp in customerOpps" :key="opp.id">
                  <td><router-link :to="`/opportunities/${opp.id}`" class="table-link">{{ opp.name }}</router-link></td>
                  <td>¥{{ opp.amount.toLocaleString() }}</td>
                  <td><span class="badge badge-info">{{ stageLabel(opp.stage) }}</span></td>
                  <td>{{ opp.probability }}%</td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>

        <!-- Team Tab 客户团队 -->
        <div v-if="tab === 'team'">
          <div style="display:flex;justify-content:flex-end;margin-bottom:var(--sp-3)">
            <button class="btn btn-outline btn-sm" @click="openTeamModal">+ {{ $t('customer.ui.addMember') }}</button>
          </div>
          <div v-if="teamLoading" style="padding:24px;text-align:center;color:var(--text-tertiary)">{{ $t('common.loading') }}</div>
          <template v-else>
            <div class="table-wrap" v-if="teamMembers.length">
              <table class="table">
                <thead>
                  <tr><th>{{ $t('customer.ui.personName') }}</th><th>{{ $t('customer.ui.role') }}</th><th>{{ $t('customer.ui.joinedAt') }}</th><th></th></tr>
                </thead>
                <tbody>
                  <tr v-for="m in teamMembers" :key="m.id">
                    <td>{{ m.userName || m.userId }}</td>
                    <td><span class="team-role-tag">{{ teamRoleLabel(m.role) }}</span></td>
                    <td>{{ m.joinedAt || m.createdAt || '-' }}</td>
                    <td style="text-align:right">
                      <button class="btn-ghost btn-sm" style="color:var(--danger)" @click="handleRemoveTeamMember(m)">{{ $t('customer.ui.remove') }}</button>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
            <div v-else style="padding:24px;text-align:center;color:var(--text-tertiary)">{{ $t('customer.ui.noTeam') }}</div>
          </template>
        </div>

        <!-- Chain Tab 决策链/关系图 -->
        <div v-if="tab === 'chain'">
          <!-- 联系人决策信息卡片 -->
          <div class="chain-section-title">{{ $t('customer.ui.decisionInfo') }}</div>
          <div class="contact-list">
            <div v-for="ct in customer.contacts" :key="ct.id" class="contact-card">
              <div class="avatar">{{ ct.name.charAt(0) }}</div>
              <div class="contact-info">
                <div class="contact-name">
                  {{ ct.name }}
                  <span v-if="ct.isPrimary" class="chain-primary-star" :title="$t('customer.ui.primaryContact')">★</span>
                  <span v-for="r in contactRolesOf(ct)" :key="r" :class="['role-badge', 'role-' + r]">{{ contactRoleLabel(r) }}</span>
                  <span :class="['chain-stance', 'chain-stance-' + (ct.stance || 'unknown')]">{{ stanceLabel(ct.stance) }}</span>
                </div>
                <div class="contact-role">
                  {{ ct.title || '-' }}<template v-if="ct.department"> · {{ ct.department }}</template>
                  · {{ $t('customer.ui.relationDepth') }}: {{ depthLabel(ct.relationDepth) }}
                  <template v-if="ct.reportsTo"> · → {{ $t('customer.ui.reportsToPrefix') }} {{ ct.reportsTo }}</template>
                  <template v-if="ct.successor"> · {{ $t('customer.ui.successor') }}: {{ ct.successor }}</template>
                  <template v-if="ct.birthday"> · 🎂 {{ ct.birthday }}</template>
                </div>
                <div v-if="ct.status === 'left'" class="contact-status-left">{{ $t('customer.ui.left') }}</div>
                <div v-else-if="ct.status === 'transferred'" class="contact-status-left">{{ $t('customer.ui.transferred') }}</div>
              </div>
              <div style="margin-left:auto">
                <button class="btn-ghost btn-sm" @click="openContactModal(ct)">✎</button>
              </div>
            </div>
            <div v-if="!customer.contacts?.length" style="padding:24px;text-align:center;color:var(--text-tertiary)">{{ $t('customer.ui.noContacts') }}</div>
          </div>

          <!-- 决策链层级 -->
          <div class="chain-section-title">{{ $t('customer.ui.decisionChain') }}</div>
          <div class="chain-tree" v-if="chainRows.length">
            <div v-for="row in chainRows" :key="row.key" class="chain-row" :style="{ paddingLeft: row.depth * 20 + 12 + 'px' }">
              <span v-if="row.depth > 0" class="chain-arrow">↑</span>
              <span class="chain-name">{{ row.name }}</span>
              <span v-if="row.title" class="chain-title">{{ row.title }}</span>
              <span v-for="r in row.roles" :key="r" :class="['role-badge', 'role-' + r]">{{ contactRoleLabel(r) }}</span>
            </div>
          </div>
          <div v-else style="padding:16px;text-align:center;color:var(--text-tertiary)">{{ $t('customer.ui.noChain') }}</div>

          <!-- 关系图 -->
          <div class="chain-section-title">{{ $t('customer.ui.relationGraph') }}</div>
          <div class="chain-relations">
            <div v-for="(rel, idx) in (customer.contactRelations || [])" :key="idx" class="chain-relation-row">
              <span class="chain-relation-text">
                <strong>{{ rel.from }}</strong>
                <span class="chain-relation-type">—{{ relationTypeLabel(rel.type) }}→</span>
                <strong>{{ rel.to }}</strong>
                <span v-if="rel.note" class="chain-relation-note">{{ rel.note }}</span>
              </span>
              <button class="btn-ghost btn-sm" style="color:var(--danger)" @click="handleRemoveRelation(idx)">✕</button>
            </div>
            <div v-if="!customer.contactRelations?.length" style="padding:12px 0;color:var(--text-tertiary);font-size:13px">{{ $t('customer.ui.noRelations') }}</div>
          </div>
          <div class="chain-relation-add">
            <select class="form-input" v-model="relationForm.from">
              <option value="">{{ $t('customer.ui.selectContact') }}</option>
              <option v-for="ct in customer.contacts" :key="ct.id" :value="ct.name">{{ ct.name }}</option>
            </select>
            <select class="form-input" v-model="relationForm.type">
              <option value="superior">{{ $t('customer.ui.superior') }}</option>
              <option value="colleague">{{ $t('customer.ui.colleague') }}</option>
              <option value="opposed">{{ $t('customer.ui.opposed') }}</option>
              <option value="relative">{{ $t('customer.ui.relative') }}</option>
              <option value="subordinate">{{ $t('customer.ui.reporting') }}</option>
            </select>
            <select class="form-input" v-model="relationForm.to">
              <option value="">{{ $t('customer.ui.selectContact') }}</option>
              <option v-for="ct in customer.contacts" :key="ct.id" :value="ct.name">{{ ct.name }}</option>
            </select>
            <input class="form-input" v-model="relationForm.note" :placeholder="$t('renewal.remark')" style="flex:1" />
            <button class="btn btn-outline btn-sm" :disabled="!relationForm.from || !relationForm.to || savingRelations" @click="handleAddRelation">
              {{ savingRelations ? '...' : "+ " + $t('customer.ui.addRelation') }}
            </button>
          </div>
        </div>

        <!-- Org Tab 组织架构 -->
        <div v-if="tab === 'org'">
          <div style="display:flex;justify-content:flex-end;margin-bottom:var(--sp-3)">
            <button class="btn btn-outline btn-sm" @click="openDeptModal">+ {{ $t('customer.ui.addDepartment') }}</button>
          </div>
          <div class="org-tree" v-if="orgRows.length">
            <div v-for="row in orgRows" :key="row.dept.id" class="org-row" :style="{ paddingLeft: row.depth * 20 + 12 + 'px' }">
              <span class="org-name">{{ row.dept.name }}</span>
              <span v-for="kc in (row.dept.keyContacts || [])" :key="kc" class="org-kc-chip">{{ kc }}</span>
              <button class="btn-ghost btn-sm" style="color:var(--danger);margin-left:auto" @click="handleDeleteDept(row.dept)">✕</button>
            </div>
          </div>
          <div v-else style="padding:24px;text-align:center;color:var(--text-tertiary)">{{ $t('customer.ui.noOrganization') }}</div>
        </div>

        <!-- Insight Tab 业务洞察 -->
        <div v-if="tab === 'insight'">
          <template v-if="!insightEditing">
            <div style="display:flex;justify-content:flex-end;margin-bottom:var(--sp-3)">
              <button class="btn btn-outline btn-sm" @click="openInsightEdit">✎ {{ $t('common.edit') }}</button>
            </div>
            <template v-if="hasInsight">
              <div class="insight-block">
                <div class="insight-label">{{ $t('customer.ui.businessModel') }}</div>
                <div class="insight-text">{{ insight.businessModel || '-' }}</div>
              </div>
              <div class="insight-block">
                <div class="insight-label">{{ $t('customer.ui.painPoints') }}</div>
                <div class="insight-text">{{ insight.painPoints || '-' }}</div>
              </div>
              <div class="insight-block">
                <div class="insight-label">{{ $t('customer.ui.goals') }}</div>
                <div class="insight-text">{{ insight.goals || '-' }}</div>
              </div>
              <div class="insight-block">
                <div class="insight-label">{{ $t('customer.ui.matchScore') }}: {{ insight.matchScore || 0 }}%</div>
                <div class="insight-bar"><div class="insight-bar-fill" :style="{ width: (insight.matchScore || 0) + '%' }"></div></div>
              </div>
              <div class="insight-block" v-if="insight.note">
                <div class="insight-label">{{ $t('renewal.remark') }}</div>
                <div class="insight-text">{{ insight.note }}</div>
              </div>
            </template>
            <div v-else style="padding:24px;text-align:center;color:var(--text-tertiary)">{{ $t('customer.ui.noInsight') }}</div>
          </template>
          <template v-else>
            <div class="form-group">
              <label class="form-label">{{ $t('customer.ui.businessModel') }}</label>
              <textarea class="form-input" v-model="insightForm.businessModel" rows="3" :placeholder="$t('customer.ui.businessModelPlaceholder')"></textarea>
            </div>
            <div class="form-group">
              <label class="form-label">{{ $t('customer.ui.painPoints') }}</label>
              <textarea class="form-input" v-model="insightForm.painPoints" rows="3" :placeholder="$t('customer.ui.painPointsPlaceholder')"></textarea>
            </div>
            <div class="form-group">
              <label class="form-label">{{ $t('customer.ui.goals') }}</label>
              <textarea class="form-input" v-model="insightForm.goals" rows="3" :placeholder="$t('customer.ui.goalsPlaceholder')"></textarea>
            </div>
            <div class="form-group">
              <label class="form-label">{{ $t('customer.ui.matchScoreRange') }}</label>
              <div class="insight-match-row">
                <input class="form-input" type="number" min="0" max="100" v-model.number="insightForm.matchScore" style="width:100px" />
                <div class="insight-bar" style="flex:1"><div class="insight-bar-fill" :style="{ width: (insightForm.matchScore || 0) + '%' }"></div></div>
                <span style="font-size:12px;color:var(--text-secondary);min-width:36px">{{ insightForm.matchScore || 0 }}%</span>
              </div>
            </div>
            <div class="form-group">
              <label class="form-label">{{ $t('renewal.remark') }}</label>
              <textarea class="form-input" v-model="insightForm.note" rows="2" :placeholder="$t('customer.ui.otherNotes')"></textarea>
            </div>
            <div style="display:flex;justify-content:flex-end;gap:8px">
              <button class="btn btn-outline" @click="insightEditing = false">{{ $t('common.cancel') }}</button>
              <button class="btn btn-primary" @click="handleSaveInsight" :disabled="savingInsight">{{ savingInsight ? '...' : $t('common.save') }}</button>
            </div>
          </template>
        </div>

        <!-- Attachments Tab（#35） -->
        <div v-if="tab === 'attachments'">
          <div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:var(--sp-3)">
            <h3 style="margin:0">{{ $t('customer.ui.attachments') }} ({{ attachments.length }})</h3>
            <label class="btn btn-primary btn-sm" v-perm="'customer:edit'" style="cursor:pointer">
              + {{ $t('customer.ui.uploadAttachment') }}
              <input type="file" style="display:none" @change="uploadAttachment" :disabled="uploading" />
            </label>
          </div>
          <div v-if="uploading" style="padding:12px;color:var(--text-secondary)">{{ $t('customer.ui.uploading') }}</div>
          <div class="table-wrap">
            <table class="table">
              <thead><tr><th>{{ $t('customer.ui.fileName') }}</th><th>{{ $t('customer.ui.category') }}</th><th>{{ $t('customer.ui.size') }}</th><th>{{ $t('customer.ui.uploadedBy') }}</th><th>{{ $t('customer.ui.time') }}</th><th></th></tr></thead>
              <tbody>
                <tr v-if="attachments.length === 0"><td colspan="6" style="text-align:center;padding:24px;color:var(--text-tertiary)">{{ $t('customer.ui.noAttachments') }}</td></tr>
                <tr v-for="a in attachments" :key="a.id">
                  <td>{{ a.fileName }}</td>
                  <td><span class="badge badge-default">{{ { contract: $t('renewal.contract'), qualification: $t('customer.ui.qualification'), screenshot: $t('customer.ui.screenshot'), other: $t('common.other') }[a.category] || a.category }}</span></td>
                  <td style="font-size:12px;">{{ fmtSize(a.fileSize) }}</td>
                  <td>{{ a.uploadedByName || '—' }}</td>
                  <td style="font-size:12px;">{{ (a.createdAt || '').replace('T', ' ').slice(0, 16) }}</td>
                  <td style="white-space:nowrap;">
                    <a class="table-link" :href="`/api/attachments/${a.id}/download`" target="_blank">{{ $t('customer.ui.download') }}</a>
                    <button class="btn-ghost btn-sm" v-perm="'customer:edit'" @click="deleteAttachment(a)">✕</button>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>

        <!-- Key Contacts Tab（#64 EB/TB/UB 覆盖） -->
        <div v-if="tab === 'keycontacts'">
          <div v-if="keyCoverage" class="card" style="margin-bottom:var(--sp-4)">
            <div class="card-body">
              <div style="display:flex;align-items:center;gap:16px;margin-bottom:12px;">
                <div style="font-size:28px;font-weight:700;">{{ keyCoverage.coveragePercent }}%</div>
                <div>
                  <div style="font-weight:600;">{{ $t('customer.ui.decisionCoverage') }}</div>
                  <div style="font-size:12px;color:var(--text-secondary)">{{ $t('customer.ui.coverageSummary', { covered: keyCoverage.coveredCount, total: keyCoverage.totalRoles, count: keyCoverage.keyContactCount }) }}</div>
                </div>
                <span v-if="keyCoverage.fullCoverage" class="badge badge-success" style="margin-left:auto">{{ $t('customer.ui.fullCoverage') }}</span>
              </div>
              <div v-for="(info, role) in keyCoverage.roles" :key="role" style="margin-bottom:10px;">
                <div style="display:flex;align-items:center;gap:8px;">
                  <span class="badge" :class="info.covered ? 'badge-success' : 'badge-danger'">{{ role }}</span>
                  <span style="font-size:13px;">{{ { EB: $t('customer.ui.economicBuyer'), TB: $t('customer.ui.technicalBuyer'), UB: $t('customer.ui.userBuyer') }[role] }}</span>
                  <span v-if="!info.covered" style="font-size:12px;color:var(--danger,#ef4444)">{{ $t('customer.ui.notCovered') }}</span>
                </div>
                <div v-for="ct in info.contacts" :key="ct.id" style="font-size:13px;color:var(--text-secondary);margin-left:20px;">
                  {{ ct.name }}{{ ct.title ? ' · ' + ct.title : '' }}
                  <template v-if="ct.stance"> · {{ $t('customer.ui.stance') }}: {{ stanceLabel(ct.stance) }}</template>
                </div>
              </div>
              <div v-if="keyCoverage.suggestions?.length" style="border-top:1px solid var(--border);padding-top:10px;">
                <div v-for="(s, i) in keyCoverage.suggestions" :key="i" style="font-size:12px;color:var(--warning,#f59e0b)">💡 {{ s }}</div>
              </div>
            </div>
          </div>
          <div class="table-wrap">
            <table class="table">
              <thead><tr><th>{{ $t('customer.contacts') }}</th><th>{{ $t('customer.ui.roleTags') }}</th><th>{{ $t('common.status') }}</th><th></th></tr></thead>
              <tbody>
                <tr v-for="ct in customer.contacts || []" :key="ct.id">
                  <td>{{ ct.name }}<div style="font-size:12px;color:var(--text-tertiary)">{{ ct.title }}</div></td>
                  <td>
                    <span v-for="r in ['EB', 'TB', 'UB']" :key="r" class="badge"
                      :class="(ct.roles || []).includes(r) ? 'badge-info' : 'badge-default'"
                      style="margin-right:4px;cursor:pointer" v-perm="'customer:edit'"
                      @click="toggleRole(ct, r)">{{ r }}</span>
                    <span v-for="r in (ct.roles || []).filter(x => !['EB','TB','UB'].includes(x))" :key="r" class="badge badge-default" style="margin-right:4px">{{ r }}</span>
                  </td>
                  <td><span class="badge" :class="ct.status === 'left' ? 'badge-danger' : ct.status === 'transferred' ? 'badge-warning' : 'badge-success'">{{ { active: $t('customer.ui.active'), left: $t('customer.ui.departed'), transferred: $t('customer.ui.transfer') }[ct.status || 'active'] }}</span></td>
                  <td style="font-size:12px;color:var(--text-secondary)">{{ ct.successor ? $t('customer.ui.successor') + ": " + ct.successor : '' }}</td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>

        <!-- Change Logs Tab（#67-69） -->
        <div v-if="tab === 'changelogs'">
          <div class="table-wrap">
            <table class="table">
              <thead><tr><th>{{ $t('customer.ui.time') }}</th><th>{{ $t('customer.contacts') }}</th><th>{{ $t('customer.ui.changeType') }}</th><th>{{ $t('customer.ui.field') }}</th><th>{{ $t('customer.ui.newValue') }}</th><th>{{ $t('customer.ui.operator') }}</th></tr></thead>
              <tbody>
                <tr v-if="changeLogs.length === 0"><td colspan="6" style="text-align:center;padding:24px;color:var(--text-tertiary)">{{ $t('customer.ui.noChanges') }}</td></tr>
                <tr v-for="l in changeLogs" :key="l.id">
                  <td style="font-size:12px;white-space:nowrap;">{{ (l.createdAt || '').replace('T', ' ').slice(0, 16) }}</td>
                  <td>{{ l.contactName || '—' }}</td>
                  <td><span class="badge" :class="changeTypeBadge(l.changeType)">{{ changeTypeLabel(l.changeType) }}</span></td>
                  <td style="font-size:13px;">{{ l.fieldName || '—' }}</td>
                  <td style="font-size:13px;max-width:220px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;" :title="l.newValue">{{ l.newValue || '—' }}</td>
                  <td>{{ l.operatorName }}</td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>

        <!-- Executive Visits & Invitations Tab（#74/#75） -->
        <div v-if="tab === 'execvisits'">
          <div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:var(--sp-3)">
            <h3 style="margin:0">{{ $t('customer.ui.executiveVisits') }}</h3>
            <button class="btn btn-primary btn-sm" v-perm="'customer:edit'" @click="openExecVisitEdit">+ {{ $t('customer.ui.registerVisit') }}</button>
          </div>
          <div class="table-wrap" style="margin-bottom:var(--sp-5)">
            <table class="table">
              <thead><tr><th>{{ $t('common.date') }}</th><th>{{ $t('customer.ui.ourExecutive') }}</th><th>{{ $t('customer.ui.theirExecutive') }}</th><th>{{ $t('customer.ui.visitFormat') }}</th><th>{{ $t('customer.ui.purpose') }}</th><th>{{ $t('common.status') }}</th><th></th></tr></thead>
              <tbody>
                <tr v-if="execVisits.length === 0"><td colspan="7" style="text-align:center;padding:24px;color:var(--text-tertiary)">{{ $t('customer.ui.noExecutiveVisits') }}</td></tr>
                <tr v-for="v in execVisits" :key="v.id">
                  <td style="white-space:nowrap;">{{ v.visitDate }}</td>
                  <td>{{ v.ourExecutive }}<div style="font-size:12px;color:var(--text-tertiary)">{{ v.ourExecutiveTitle }}</div></td>
                  <td>{{ v.theirExecutive }}<div style="font-size:12px;color:var(--text-tertiary)">{{ v.theirExecutiveTitle }}</div></td>
                  <td>{{ { visit: $t('customer.ui.visit'), reception: $t('customer.ui.reception'), meal: $t('customer.ui.meal'), conference: $t('customer.ui.meeting') }[v.visitType] || v.visitType }}</td>
                  <td style="max-width:200px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;" :title="v.purpose">{{ v.purpose || '—' }}</td>
                  <td><span class="badge" :class="v.status === 'done' ? 'badge-success' : v.status === 'cancelled' ? 'badge-default' : 'badge-info'">{{ { planned: $t('customer.ui.planned'), done: $t('customer.ui.done'), cancelled: $t('customer.ui.cancelled') }[v.status] }}</span></td>
                  <td>
                    <button v-if="v.status === 'planned'" class="btn-ghost btn-sm" v-perm="'customer:edit'" @click="completeVisit(v)">{{ $t('customer.ui.complete') }}</button>
                    <button class="btn-ghost btn-sm" v-perm="'customer:edit'" @click="deleteVisit(v)">✕</button>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
          <div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:var(--sp-3)">
            <h3 style="margin:0">{{ $t('customer.ui.invitations') }}</h3>
            <button class="btn btn-primary btn-sm" v-perm="'customer:edit'" @click="openInviteEdit">+ {{ $t('customer.ui.invite') }}</button>
          </div>
          <div class="table-wrap">
            <table class="table">
              <thead><tr><th>{{ $t('customer.ui.event') }}</th><th>{{ $t('common.date') }}</th><th>{{ $t('customer.contacts') }}</th><th>{{ $t('customer.type') }}</th><th>{{ $t('common.status') }}</th><th></th></tr></thead>
              <tbody>
                <tr v-if="invitations.length === 0"><td colspan="6" style="text-align:center;padding:24px;color:var(--text-tertiary)">{{ $t('customer.ui.noInvitations') }}</td></tr>
                <tr v-for="inv in invitations" :key="inv.id">
                  <td>{{ inv.eventName }}<div style="font-size:12px;color:var(--text-tertiary)">{{ inv.location }}</div></td>
                  <td style="white-space:nowrap;">{{ inv.eventDate }}</td>
                  <td>{{ inv.contactName || '—' }}</td>
                  <td>{{ { salon: $t('customer.ui.salon'), conference: $t('customer.ui.conference'), exhibition: $t('customer.ui.exhibition'), dinner: $t('customer.ui.dinner'), online: $t('customer.ui.online') }[inv.eventType] || inv.eventType }}</td>
                  <td><span class="badge" :class="inviteBadge(inv.status)">{{ inviteLabel(inv.status) }}</span></td>
                  <td style="white-space:nowrap;">
                    <button v-if="inv.status === 'invited'" class="btn-ghost btn-sm" v-perm="'customer:edit'" @click="updateInvite(inv, 'confirmed')">{{ $t('common.confirm') }}</button>
                    <button v-if="inv.status === 'confirmed'" class="btn-ghost btn-sm" v-perm="'customer:edit'" @click="updateInvite(inv, 'attended')">{{ $t('customer.ui.attended') }}</button>
                    <button v-if="inv.status === 'invited' || inv.status === 'confirmed'" class="btn-ghost btn-sm" v-perm="'customer:edit'" @click="updateInvite(inv, 'declined')">{{ $t('customer.ui.declined') }}</button>
                    <button class="btn-ghost btn-sm" v-perm="'customer:edit'" @click="deleteInvite(inv)">✕</button>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>
      </div>

      <!-- Renewal Tab -->
      <div v-if="tab === 'renewal'">
        <div class="card">
          <div class="card-header"><h3>{{ $t('renewal.tabRenewals') }}</h3></div>
          <div class="card-body">
            <div class="table-wrap">
              <table class="table">
                <thead><tr><th>{{ $t('renewal.number') }}</th><th>{{ $t('customer.ui.title') }}</th><th>{{ $t('customer.ui.expiryDate') }}</th><th>{{ $t('customer.ui.amount') }}</th><th>{{ $t('customer.ui.winRate') }}</th><th>{{ $t('common.status') }}</th></tr></thead>
                <tbody>
                  <tr v-for="r in customerRenewals" :key="r.id">
                    <td style="font-family:var(--font-mono);font-size:12px">{{ r.renewalNumber }}</td>
                    <td>{{ r.title }}</td>
                    <td>{{ r.expiryDate || '-' }}</td>
                    <td style="font-weight:600">¥{{ (r.proposedAmount || r.currentAmount || 0).toLocaleString() }}</td>
                    <td><span class="badge" :class="(r.winProbability||0) >= 70 ? 'badge-success' : (r.winProbability||0) >= 40 ? 'badge-warning' : 'badge-danger'">{{ r.winProbability || 0 }}%</span></td>
                    <td><span class="badge" :class="{ identified: 'badge-default', contacted: 'badge-info', quoted: 'badge-warning', negotiating: 'badge-warning', won: 'badge-success', lost: 'badge-danger' }[r.status] || 'badge-default'">{{ { identified: $t('renewal.status_identified'), contacted: $t('renewal.status_in_contact'), quoted: $t('renewal.status_quoted'), negotiating: $t('customer.ui.negotiating'), won: $t('customer.wonOpps'), lost: $t('customer.ui.lost') }[r.status] || r.status }}</span></td>
                  </tr>
                  <tr v-if="!customerRenewals.length"><td colspan="6" style="text-align:center;color:var(--text-tertiary)">{{ $t('renewal.noData') }}</td></tr>
                </tbody>
              </table>
            </div>
          </div>
        </div>
      </div>

      <!-- Expansion Tab -->
      <div v-if="tab === 'expansion'">
        <div class="card">
          <div class="card-header"><h3>{{ $t('customer.ui.expansionTitle') }}</h3></div>
          <div class="card-body">
            <div class="table-wrap">
              <table class="table">
                <thead><tr><th>{{ $t('customer.type') }}</th><th>{{ $t('customer.ui.titleProduct') }}</th><th>{{ $t('renewal.estimatedAmount') }}</th><th>{{ $t('customer.ui.winRate') }}</th><th>{{ $t('common.status') }}</th></tr></thead>
                <tbody>
                  <tr v-for="u in customerUpsells" :key="u.id">
                    <td><span class="badge badge-info">{{ $t('customer.ui.upsell') }}</span></td>
                    <td>{{ u.title || '-' }}</td>
                    <td style="font-weight:600">¥{{ (u.estimatedAmount || 0).toLocaleString() }}</td>
                    <td>{{ u.probability || 0 }}%</td>
                    <td><span class="badge" :class="{ identified: 'badge-default', contacted: 'badge-info', won: 'badge-success', lost: 'badge-danger' }[u.status] || 'badge-default'">{{ { identified: $t('renewal.status_identified'), contacted: $t('renewal.status_in_contact'), won: $t('customer.wonOpps'), lost: $t('customer.ui.lost') }[u.status] || u.status }}</span></td>
                  </tr>
                  <tr v-for="c in customerCrossSells" :key="c.id">
                    <td><span class="badge badge-warning">{{ $t('customer.ui.crossSell') }}</span></td>
                    <td>{{ c.title || c.productLine || '-' }}</td>
                    <td style="font-weight:600">¥{{ (c.estimatedAmount || 0).toLocaleString() }}</td>
                    <td>{{ c.probability || 0 }}%</td>
                    <td><span class="badge" :class="{ identified: 'badge-default', contacted: 'badge-info', won: 'badge-success', lost: 'badge-danger' }[c.status] || 'badge-default'">{{ { identified: $t('renewal.status_identified'), contacted: $t('renewal.status_in_contact'), won: $t('customer.wonOpps'), lost: $t('customer.ui.lost') }[c.status] || c.status }}</span></td>
                  </tr>
                  <tr v-for="e in customerExpansions" :key="e.id">
                    <td><span class="badge">{{ { upsell: $t('customer.ui.upsell'), cross_sell: $t('customer.ui.crossSell'), expansion: $t('customer.ui.expand'), upgrade: $t('customer.ui.upgrade'), new_unit: $t('customer.ui.newUnit') }[e.expansionType] || e.expansionType }}</span></td>
                    <td>{{ e.targetEntity || e.description || '-' }}</td>
                    <td style="font-weight:600">¥{{ (e.estimatedValue || 0).toLocaleString() }}</td>
                    <td>-</td>
                    <td><span class="badge" :class="{ identified: 'badge-default', contacted: 'badge-info', won: 'badge-success', lost: 'badge-danger' }[e.status] || 'badge-default'">{{ expansionStatusLabel(e.status) }}</span></td>
                  </tr>
                  <tr v-if="!customerUpsells.length && !customerCrossSells.length && !customerExpansions.length"><td colspan="5" style="text-align:center;color:var(--text-tertiary)">{{ $t('customer.ui.noExpansions') }}</td></tr>
                </tbody>
              </table>
            </div>
          </div>
        </div>
      </div>

      <!-- Retention Tab -->
      <div v-if="tab === 'retention'">
        <div class="card">
          <div class="card-header"><h3>{{ $t('customer.ui.retention') }}</h3></div>
          <div class="card-body">
            <div class="table-wrap">
              <table class="table">
                <thead><tr><th>{{ $t('customer.ui.planName') }}</th><th>{{ $t('customer.ui.churnSignal') }}</th><th>{{ $t('common.status') }}</th><th>{{ $t('customer.ui.startDate') }}</th><th>{{ $t('customer.ui.effect') }}</th></tr></thead>
                <tbody>
                  <tr v-for="rp in customerRetentionPlans" :key="rp.id">
                    <td>{{ rp.planName }}</td>
                    <td style="font-size:12px;max-width:200px;overflow:hidden;text-overflow:ellipsis">{{ rp.churnSignal || '-' }}</td>
                    <td><span class="badge" :class="{ open: 'badge-info', in_progress: 'badge-warning', won_back: 'badge-success', cancelled: 'badge-default' }[rp.status] || 'badge-default'">{{ { open: $t('customer.ui.ongoing'), in_progress: $t('customer.ui.executing'), won_back: $t('customer.ui.wonBack'), cancelled: $t('customer.ui.cancelled') }[rp.status] || rp.status }}</span></td>
                    <td>{{ rp.startDate || '-' }}</td>
                    <td style="font-size:12px">{{ rp.effect || '-' }}</td>
                  </tr>
                  <tr v-if="!customerRetentionPlans.length"><td colspan="5" style="text-align:center;color:var(--text-tertiary)">{{ $t('customer.ui.noRetention') }}</td></tr>
                </tbody>
              </table>
            </div>
          </div>
        </div>
      </div>

      <!-- Right Sidebar -->
      <div>
        <div class="card" style="margin-bottom:var(--sp-4)">
          <div class="card-header"><h3>{{ $t('customer.portrait') }}</h3></div>
          <div class="card-body">
            <div style="display:flex;flex-direction:column;gap:var(--sp-4)">
              <div>
                <div style="display:flex;justify-content:space-between;margin-bottom:4px">
                  <span style="font:var(--text-xs);color:var(--text-secondary)">{{ $t('customer.healthScore') }}</span>
                  <span style="font:var(--text-xs);font-weight:600">{{ customer.healthScore || 75 }}/100</span>
                </div>
                <div class="progress-bar"><div class="progress-fill" :style="{ width: (customer.healthScore || 75) + '%' }"></div></div>
              </div>
              <div>
                <div style="display:flex;justify-content:space-between;margin-bottom:4px">
                  <span style="font:var(--text-xs);color:var(--text-secondary)">{{ $t('customer.completeness') }}</span>
                  <span style="font:var(--text-xs);font-weight:600">{{ customer.completeness || 0 }}/100</span>
                </div>
                <div class="progress-bar">
                  <div class="progress-fill" :style="{ width: (customer.completeness || 0) + '%' }" :class="completenessBarColor(customer.completeness)"></div>
                </div>
              </div>
            </div>
          </div>
        </div>

        <div class="card">
          <div class="card-header"><h3>{{ $t('customer.lifecycle') }}</h3></div>
          <div class="card-body">
            <div class="lifecycle-timeline">
              <div class="lifecycle-step" :class="{ active: !customer.lifecycleStage || customer.lifecycleStage === 'new' }">
                <div class="lc-dot"></div>
                <span>{{ $t('customer.lifecycle_new') }}</span>
              </div>
              <div class="lifecycle-step" :class="{ active: customer.lifecycleStage === 'growth' }">
                <div class="lc-dot"></div>
                <span>{{ $t('customer.lifecycle_growth') }}</span>
              </div>
              <div class="lifecycle-step" :class="{ active: customer.lifecycleStage === 'mature' }">
                <div class="lc-dot"></div>
                <span>{{ $t('customer.lifecycle_mature') }}</span>
              </div>
              <div class="lifecycle-step" :class="{ active: customer.lifecycleStage === 'decline' }">
                <div class="lc-dot"></div>
                <span>{{ $t('customer.lifecycle_decline') }}</span>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>

    <!-- Contact Modal -->
    <Teleport to="body">
      <div v-if="showContactModal" class="modal-overlay" @click.self="showContactModal = false">
        <div class="modal" style="width:560px">
          <div class="modal-header">
            <h3>{{ editingContact ? $t('customer.ui.editContact') : $t('customer.addContact') }}</h3>
            <button class="btn-ghost btn-icon" @click="showContactModal = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="form-row">
              <div class="form-group">
                <label class="form-label form-required">{{ $t('customer.ui.personName') }}</label>
                <input class="form-input" v-model="contactForm.name" :placeholder="$t('customer.ui.contactName')" />
              </div>
              <div class="form-group">
                <label class="form-label">{{ $t('customer.ui.identityRole') }}</label>
                <select class="form-input" v-model="contactForm.role">
                  <option value="">{{ $t('customer.ui.unspecified') }}</option>
                  <option value="EB">{{ $t('customer.ui.ebOption') }}</option>
                  <option value="TB">{{ $t('customer.ui.tbOption') }}</option>
                  <option value="UB">{{ $t('customer.ui.ubOption') }}</option>
                  <option value="influencer">{{ $t('customer.ui.influencer') }}</option>
                  <option value="gatekeeper">{{ $t('customer.ui.gatekeeper') }}</option>
                  <option value="coach">{{ $t('customer.ui.coachOption') }}</option>
                </select>
              </div>
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">{{ $t('customer.ui.jobTitle') }}</label>
                <input class="form-input" v-model="contactForm.title" :placeholder="$t('customer.ui.jobTitle')" />
              </div>
              <div class="form-group">
                <label class="form-label">{{ $t('customer.ui.department') }}</label>
                <input class="form-input" v-model="contactForm.department" :placeholder="$t('customer.ui.department')" />
              </div>
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">{{ $t('customer.phone') }}</label>
                <input class="form-input" v-model="contactForm.phone" :placeholder="$t('customer.phone')" />
              </div>
              <div class="form-group">
                <label class="form-label">{{ $t('customer.ui.wechat') }}</label>
                <input class="form-input" v-model="contactForm.wechat" :placeholder="$t('customer.ui.wechatId')" />
              </div>
            </div>
            <div class="form-group">
              <label class="form-label">{{ $t('customer.ui.email') }}</label>
              <input class="form-input" v-model="contactForm.email" placeholder="email@example.com" />
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">{{ $t('common.status') }}</label>
                <select class="form-input" v-model="contactForm.status">
                  <option value="active">{{ $t('customer.ui.active') }}</option>
                  <option value="left">{{ $t('customer.ui.left') }}</option>
                  <option value="transferred">{{ $t('customer.ui.reassigned') }}</option>
                </select>
              </div>
              <div class="form-group" style="display:flex;align-items:center;padding-top:24px">
                <label style="display:flex;align-items:center;gap:6px;cursor:pointer">
                  <input type="checkbox" v-model="contactForm.isKeyContact" />
                  <span style="font-size:13px">{{ $t('customer.keyContacts') }}</span>
                </label>
              </div>
            </div>
            <div class="form-group">
              <label class="form-label">{{ $t('customer.ui.decisionRoles') }}</label>
              <div class="chain-role-checks">
                <label v-for="r in contactRoleOptions" :key="r.key" class="chain-role-check">
                  <input type="checkbox" :value="r.key" v-model="contactForm.roles" />
                  <span>{{ r.label }}</span>
                </label>
              </div>
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">{{ $t('customer.ui.stance') }}</label>
                <select class="form-input" v-model="contactForm.stance">
                  <option value="support">{{ $t('customer.ui.support') }}</option>
                  <option value="neutral">{{ $t('customer.ui.neutral') }}</option>
                  <option value="oppose">{{ $t('customer.ui.oppose') }}</option>
                  <option value="unknown">{{ $t('customer.ui.unknown') }}</option>
                </select>
              </div>
              <div class="form-group">
                <label class="form-label">{{ $t('customer.ui.relationDepth') }}</label>
                <select class="form-input" v-model="contactForm.relationDepth">
                  <option value="strong">{{ $t('customer.ui.strong') }}</option>
                  <option value="medium">{{ $t('customer.ui.medium') }}</option>
                  <option value="weak">{{ $t('customer.ui.weak') }}</option>
                  <option value="none">{{ $t('customer.ui.none') }}</option>
                  <option value="opposed">{{ $t('customer.ui.opposed') }}</option>
                </select>
              </div>
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">{{ $t('customer.ui.birthday') }}</label>
                <input class="form-input" type="date" v-model="contactForm.birthday" />
              </div>
              <div class="form-group">
                <label class="form-label">{{ $t('customer.ui.reportsTo') }}</label>
                <input class="form-input" v-model="contactForm.reportsTo" :placeholder="$t('customer.ui.reportsToName')" />
              </div>
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">{{ $t('customer.ui.successor') }}</label>
                <input class="form-input" v-model="contactForm.successor" :placeholder="$t('customer.ui.successorName')" />
              </div>
              <div class="form-group" style="display:flex;align-items:center;padding-top:24px">
                <label style="display:flex;align-items:center;gap:6px;cursor:pointer">
                  <input type="checkbox" v-model="contactForm.isPrimary" />
                  <span style="font-size:13px">{{ $t('customer.ui.primaryContact') }} ★</span>
                </label>
              </div>
            </div>
            <div class="form-group">
              <label class="form-label">{{ $t('renewal.remark') }}</label>
              <textarea class="form-input" v-model="contactForm.notes" rows="2" :placeholder="$t('customer.ui.notesPlaceholder')"></textarea>
            </div>
            <div class="form-group">
              <label class="form-label">{{ $t('contact.preferences') }} <span style="font-size:11px;color:var(--text-tertiary)">(JSON)</span></label>
              <textarea class="form-input" v-model="contactForm.preferences" rows="2" :placeholder="$t('customer.ui.preferencesExample')" style="font-family:monospace;font-size:12px"></textarea>
            </div>
            <!-- Interactions -->
            <div v-if="editingContact" style="margin-top:4px">
              <label class="form-label">{{ $t('contact.interactions') }}</label>
              <div v-for="(ix, i) in contactForm.interactions" :key="i" class="interact-row">
                <span class="interact-date">{{ ix.date }}</span>
                <span class="interact-type">{{ followUpTypeLabel(ix.type) }}</span>
                <span class="interact-content">{{ ix.content }}</span>
                <button class="btn-ghost btn-sm" style="color:var(--danger)" @click="contactForm.interactions.splice(i, 1)">✕</button>
              </div>
              <div class="interact-add" v-if="editingContact">
                <input class="form-input" type="date" v-model="newInteraction.date" style="width:120px;font-size:12px" />
                <select class="form-input" v-model="newInteraction.type" style="width:80px;font-size:12px">
                  <option value="call">{{ $t('customer.phone') }}</option>
                  <option value="email">{{ $t('customer.ui.mail') }}</option>
                  <option value="wechat">{{ $t('customer.ui.wechat') }}</option>
                  <option value="meeting">{{ $t('customer.ui.meeting') }}</option>
                </select>
                <input class="form-input" v-model="newInteraction.content" :placeholder="$t('customer.ui.interactionContent')" style="flex:1;font-size:12px" @keyup.enter="addInteraction" />
                <button class="btn btn-outline btn-sm" @click="addInteraction" :disabled="!newInteraction.content">+</button>
              </div>
            </div>
            <div v-else style="margin-top:4px;font-size:12px;color:var(--text-tertiary)">{{ $t('customer.ui.saveBeforeInteraction') }}</div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showContactModal = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="handleSaveContact" :disabled="!contactForm.name || submittingContact">
              {{ submittingContact ? '...' : $t('common.save') }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- FollowUp Modal (unchanged) -->
    <Teleport to="body">
      <div v-if="showFollowUpModal" class="modal-overlay" @click.self="showFollowUpModal = false">
        <div class="modal">
          <div class="modal-header">
            <h3>{{ editingFollowUp ? $t('customer.ui.editFollowUp') : $t('customer.ui.newFollowUp') }}</h3>
            <button class="btn-ghost btn-icon" @click="showFollowUpModal = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="form-row">
              <div class="form-group">
                <label class="form-label form-required">{{ $t('common.date') }}</label>
                <input class="form-input" type="date" v-model="followUpForm.date" />
              </div>
              <div class="form-group">
                <label class="form-label form-required">{{ $t('customer.type') }}</label>
                <select class="form-select" v-model="followUpForm.type">
                  <option value="meeting">{{ $t('customer.ui.meeting') }}</option>
                  <option value="call">{{ $t('customer.phone') }}</option>
                  <option value="email">{{ $t('customer.ui.mail') }}</option>
                  <option value="demo">{{ $t('customer.ui.demo') }}</option>
                  <option value="visit">{{ $t('customer.ui.visit') }}</option>
                  <option value="other">{{ $t('common.other') }}</option>
                </select>
              </div>
            </div>
            <div class="form-group">
              <label class="form-label form-required">{{ $t('customer.ui.content') }}</label>
              <textarea class="form-input" v-model="followUpForm.content" rows="4" :placeholder="$t('customer.ui.followUpPlaceholder')"></textarea>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showFollowUpModal = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="handleSaveFollowUp" :disabled="!followUpForm.content || submittingFollowUp">
              {{ submittingFollowUp ? '...' : $t('common.save') }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- Visit Modal -->
    <Teleport to="body">
      <div v-if="showVisitModal" class="modal-overlay" @click.self="showVisitModal = false">
        <div class="modal" style="width:600px">
          <div class="modal-header">
            <h3>{{ editingVisit ? $t('customer.ui.editVisit') : $t('customer.ui.newVisit') }}</h3>
            <button class="btn-ghost btn-icon" @click="showVisitModal = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="form-row">
              <div class="form-group">
                <label class="form-label form-required">{{ $t('common.date') }}</label>
                <input class="form-input" type="date" v-model="visitForm.date" />
              </div>
              <div class="form-group">
                <label class="form-label">{{ $t('customer.type') }}</label>
                <select class="form-input" v-model="visitForm.type">
                  <option value="visit">{{ $t('customer.ui.visit') }}</option>
                  <option value="meeting">{{ $t('customer.ui.meeting') }}</option>
                  <option value="call">{{ $t('customer.phone') }}</option>
                  <option value="demo">{{ $t('customer.ui.demo') }}</option>
                </select>
              </div>
            </div>
            <div class="form-group">
              <label class="form-label form-required">{{ $t('customer.ui.visitPurpose') }}</label>
              <input class="form-input" v-model="visitForm.purpose" :placeholder="$t('customer.ui.visitPurposePlaceholder')" />
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">{{ $t('customer.ui.location') }}</label>
                <input class="form-input" v-model="visitForm.location" :placeholder="$t('customer.ui.visitLocation')" />
              </div>
              <div class="form-group">
                <label class="form-label">{{ $t('customer.ui.participants') }}</label>
                <input class="form-input" v-model="visitForm.participants" :placeholder="$t('customer.ui.commaSeparated')" />
              </div>
            </div>
            <div class="form-group">
              <label class="form-label form-required">{{ $t('customer.ui.contentRecord') }}</label>
              <textarea class="form-input" v-model="visitForm.content" rows="3" :placeholder="$t('customer.ui.discussionPlaceholder')"></textarea>
            </div>
            <div class="form-group">
              <label class="form-label">{{ $t('customer.ui.customerFeedback') }}</label>
              <textarea class="form-input" v-model="visitForm.feedback" rows="2" :placeholder="$t('customer.ui.feedbackPlaceholder')"></textarea>
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">{{ $t('customer.ui.nextPlan') }}</label>
                <input class="form-input" v-model="visitForm.nextStep" :placeholder="$t('customer.ui.nextPlan')" />
              </div>
              <div class="form-group">
                <label class="form-label">{{ $t('customer.ui.nextDate') }}</label>
                <input class="form-input" type="date" v-model="visitForm.nextDate" />
              </div>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showVisitModal = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="handleSaveVisit" :disabled="!visitForm.purpose || submittingVisit">
              {{ submittingVisit ? '...' : $t('common.save') }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- Team Member Modal -->
    <Teleport to="body">
      <div v-if="showTeamModal" class="modal-overlay" @click.self="showTeamModal = false">
        <div class="modal" style="width:440px">
          <div class="modal-header">
            <h3>{{ $t('customer.ui.addMember') }}</h3>
            <button class="btn-ghost btn-icon" @click="showTeamModal = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="form-group">
              <label class="form-label form-required">{{ $t('customer.ui.member') }}</label>
              <select class="form-input" v-model="teamForm.userId">
                <option value="">{{ $t('customer.ui.selectUser') }}</option>
                <option v-for="u in userOptions" :key="u.id" :value="u.id">{{ u.name || u.username }}</option>
              </select>
            </div>
            <div class="form-group">
              <label class="form-label form-required">{{ $t('customer.ui.role') }}</label>
              <select class="form-input" v-model="teamForm.role">
                <option value="sales">{{ $t('customer.ui.sales') }}</option>
                <option value="presales">{{ $t('customer.ui.presales') }}</option>
                <option value="delivery">{{ $t('customer.ui.delivery') }}</option>
                <option value="customer_success">{{ $t('customer.ui.customerSuccess') }}</option>
              </select>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showTeamModal = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="handleAddTeamMember" :disabled="!teamForm.userId || teamSubmitting">
              {{ teamSubmitting ? '...' : $t('common.save') }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- Department Modal -->
    <Teleport to="body">
      <div v-if="showDeptModal" class="modal-overlay" @click.self="showDeptModal = false">
        <div class="modal" style="width:480px">
          <div class="modal-header">
            <h3>{{ $t('customer.ui.addDepartment') }}</h3>
            <button class="btn-ghost btn-icon" @click="showDeptModal = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="form-group">
              <label class="form-label form-required">{{ $t('customer.ui.departmentName') }}</label>
              <input class="form-input" v-model="deptForm.name" :placeholder="$t('customer.ui.departmentName')" />
            </div>
            <div class="form-group">
              <label class="form-label">{{ $t('customer.ui.parentDepartment') }}</label>
              <select class="form-input" v-model="deptForm.parentId">
                <option value="">{{ $t('customer.ui.topDepartment') }}</option>
                <option v-for="d in (customer.departments || [])" :key="d.id" :value="d.id">{{ d.name }}</option>
              </select>
            </div>
            <div class="form-group">
              <label class="form-label">{{ $t('customer.keyContacts') }}</label>
              <input class="form-input" v-model="deptForm.keyContacts" :placeholder="$t('customer.ui.contactNamesPlaceholder')" />
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showDeptModal = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="handleSaveDept" :disabled="!deptForm.name || savingDepts">
              {{ savingDepts ? '...' : $t('common.save') }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 高层互访弹窗（#74） -->
    <Teleport to="body">
      <div v-if="showExecVisitModal" class="modal-overlay" @click.self="showExecVisitModal = false">
        <div class="modal" style="width:600px;">
          <div class="modal-header"><h3>{{ $t('customer.ui.registerExecutiveVisit') }}</h3><button class="btn-ghost btn-icon" @click="showExecVisitModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('common.date') }} *</label><input class="form-input" type="date" v-model="execVisitForm.visitDate" /></div>
              <div class="form-group">
                <label class="form-label">{{ $t('customer.ui.visitFormat') }}</label>
                <select class="form-input" v-model="execVisitForm.visitType">
                  <option value="visit">{{ $t('customer.ui.visitCustomer') }}</option><option value="reception">{{ $t('customer.ui.receiveCustomer') }}</option><option value="meal">{{ $t('customer.ui.meal') }}</option><option value="conference">{{ $t('customer.ui.meeting') }}</option>
                </select>
              </div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('customer.ui.ourExecutive') }}</label><input class="form-input" v-model="execVisitForm.ourExecutive" /></div>
              <div class="form-group"><label class="form-label">{{ $t('customer.ui.ourTitle') }}</label><input class="form-input" v-model="execVisitForm.ourExecutiveTitle" /></div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('customer.ui.theirExecutive') }}</label><input class="form-input" v-model="execVisitForm.theirExecutive" /></div>
              <div class="form-group"><label class="form-label">{{ $t('customer.ui.theirTitle') }}</label><input class="form-input" v-model="execVisitForm.theirExecutiveTitle" /></div>
            </div>
            <div class="form-group"><label class="form-label">{{ $t('customer.ui.purpose') }}</label><input class="form-input" v-model="execVisitForm.purpose" /></div>
            <div class="form-group"><label class="form-label">{{ $t('customer.ui.outcome') }}</label><textarea class="form-input" rows="2" v-model="execVisitForm.outcome"></textarea></div>
            <div class="form-group"><label class="form-label">{{ $t('customer.ui.followAction') }}</label><input class="form-input" v-model="execVisitForm.followAction" /></div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showExecVisitModal = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="saveVisit" :disabled="!execVisitForm.visitDate">{{ $t('common.save') }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 活动邀请弹窗（#75） -->
    <Teleport to="body">
      <div v-if="showInviteModal" class="modal-overlay" @click.self="showInviteModal = false">
        <div class="modal" style="width:540px;">
          <div class="modal-header"><h3>{{ $t('customer.ui.inviteEvent') }}</h3><button class="btn-ghost btn-icon" @click="showInviteModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('customer.ui.eventName') }} *</label><input class="form-input" v-model="inviteForm.eventName" /></div>
              <div class="form-group">
                <label class="form-label">{{ $t('customer.type') }}</label>
                <select class="form-input" v-model="inviteForm.eventType">
                  <option value="salon">{{ $t('customer.ui.salon') }}</option><option value="conference">{{ $t('customer.ui.conference') }}</option><option value="exhibition">{{ $t('customer.ui.exhibition') }}</option><option value="dinner">{{ $t('customer.ui.dinner') }}</option><option value="online">{{ $t('customer.ui.onlineEvent') }}</option>
                </select>
              </div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">{{ $t('customer.ui.eventDate') }}</label><input class="form-input" type="date" v-model="inviteForm.eventDate" /></div>
              <div class="form-group">
                <label class="form-label">{{ $t('customer.ui.inviteContact') }}</label>
                <select class="form-input" v-model="inviteForm.contactId">
                  <option value="">{{ $t('customer.ui.unspecified') }}</option>
                  <option v-for="ct in customer.contacts || []" :key="ct.id" :value="ct.id">{{ ct.name }}{{ ct.title ? '（' + ct.title + '）' : '' }}</option>
                </select>
              </div>
            </div>
            <div class="form-group"><label class="form-label">{{ $t('customer.ui.location') }}</label><input class="form-input" v-model="inviteForm.location" /></div>
            <div class="form-group"><label class="form-label">{{ $t('renewal.remark') }}</label><input class="form-input" v-model="inviteForm.remark" /></div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showInviteModal = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="saveInvite" :disabled="!inviteForm.eventName">{{ $t('common.save') }}</button>
          </div>
        </div>
      </div>
    </Teleport>
    <!-- 档案完善度明细弹窗（#59） -->
    <Teleport to="body">
      <div v-if="showCompleteness" class="modal-overlay" @click.self="showCompleteness = false">
        <div class="modal" style="width:480px;">
          <div class="modal-header"><h3>{{ $t('customer.ui.completenessDetails') }} — {{ completenessData?.score || 0 }}%</h3><button class="btn-ghost btn-icon" @click="showCompleteness = false">✕</button></div>
          <div class="modal-body">
            <div v-if="completenessData" style="display:flex;flex-wrap:wrap;gap:8px;">
              <span v-for="it in completenessData.items" :key="it.field" class="badge" :class="it.filled ? 'badge-success' : 'badge-default'">
                {{ it.label }}{{ it.filled ? ' ✓' : '' }}
              </span>
            </div>
            <div v-if="completenessData?.missing?.length" style="margin-top:12px;font-size:13px;color:var(--text-secondary)">
              {{ $t('customer.ui.missingFields') }}: {{ completenessData.missing.join('、') }}
            </div>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
  <div v-else class="page-view" style="text-align:center;padding:80px">
    <p style="color:var(--text-tertiary)">{{ $t('common.loading') }}</p>
  </div>
</template>

<script setup>
import { ref, computed, reactive, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useI18n } from 'vue-i18n'
import { useDataStore } from '@/stores/data'
import { api } from '@/stores/app'
import { useToast } from '@/composables/useToast'
import AIResultPanel from '@/components/common/AIResultPanel.vue'

const route = useRoute()
const router = useRouter()
const { t } = useI18n()
const dataStore = useDataStore()
const toast = useToast()
const tab = ref('contacts')

const customer = computed(() => dataStore.getCustomerById(route.params.id))

// ── 敏感字段明文查看（字段权限增量3：MASKED/HIDDEN 字段需显式放行并记录审计）──
const revealing = ref(false)
function isMasked(v) {
  return typeof v === 'string' && v.includes('*')
}
async function revealSensitive(field) {
  if (revealing.value) return
  revealing.value = true
  try {
    const { data: resp } = await api.get(`/customers/${route.params.id}/sensitive`, { params: { fields: field } })
    const d = resp.data || {}
    const cust = customer.value
    if (cust && field === 'phone') {
      if (d.phone) cust.phone = d.phone
      for (const cp of d.contactPhones || []) {
        const ct = cust.contacts?.find(x => x.id === cp.id)
        if (ct) ct.phone = cp.phone
      }
    }
    if (cust && field === 'email') {
      for (const ce of d.contactEmails || []) {
        const ct = cust.contacts?.find(x => x.id === ce.id)
        if (ct) ct.email = ce.email
      }
    }
    toast.success(t('customer.revealOk'))
  } catch (e) {
    toast.error(e.response?.data?.message || t('customer.revealFail'))
  } finally {
    revealing.value = false
  }
}
const customerOpps = computed(() => dataStore.opportunities.filter(o => o.customerId === route.params.id))

// ── 工商信息 L1 自动补全（MVP v2 验收场景 1） ──
const completing = ref(false)
async function handleCompleteRegistration() {
  completing.value = true
  try {
    const res = await dataStore.completeCustomerRegistration(route.params.id)
    await dataStore.fetchCustomers()
    const filled = (res?.filled || []).length
    const missing = (res?.missing || []).length
    if (res?.source === 'none') toast.error(t('regComplete.noMatch'))
    else toast.success(t('regComplete.done', { filled, missing }))
  } catch (e) {
    toast.error(e.response?.data?.message || t('regComplete.failed'))
  } finally {
    completing.value = false
  }
}

const levelBadge = computed(() => {
  const l = customer.value?.level
  if (l === 'S') return 'badge-danger'
  if (l === 'A') return 'badge-warning'
  if (l === 'B') return 'badge-info'
  return 'badge-neutral'
})

const tierBadge = computed(() => {
  const tier = customer.value?.tier
  if (tier === 'strategic') return 'badge-danger'
  if (tier === 'key') return 'badge-warning'
  if (tier === 'normal') return 'badge-info'
  return 'badge-neutral'
})

function tierLabel(tier) {
  const map = { strategic: t('customer.tier_strategic'), key: t('customer.tier_key'), normal: t('customer.tier_normal'), small: t('customer.tier_small') }
  return map[tier] || tier
}

function typeLabel(type) {
  const map = { enterprise: t('customer.ui.enterprise'), smb: t('customer.type_smb'), partner: t('customer.partner'), normal: t('customer.tier_normal') }
  return map[type] || type
}

function expansionStatusLabel(status) {
  return { identified: t('renewal.status_identified'), contacted: t('renewal.status_in_contact'), won: t('renewal.status_won'), lost: t('renewal.status_lost') }[status] || status || '-'
}

function lifecycleLabel(s) {
  const map = { new: t('customer.lifecycle_new'), growth: t('customer.lifecycle_growth'), mature: t('customer.lifecycle_mature'), decline: t('customer.lifecycle_decline'), lost: t('customer.lifecycle_lost') }
  return map[s] || s
}

function lifecycleBadge(s) {
  if (s === 'new') return 'badge-info'
  if (s === 'growth') return 'badge-success'
  if (s === 'mature') return 'badge-warning'
  if (s === 'decline' || s === 'lost') return 'badge-danger'
  return 'badge-neutral'
}

function completenessColor(val) {
  if (!val) return ''
  if (val >= 80) return 'fill-green'
  if (val >= 50) return 'fill-yellow'
  return 'fill-red'
}

function completenessBarColor(val) {
  if (!val) return ''
  if (val >= 80) return 'fill-green'
  if (val >= 50) return 'fill-yellow'
  return 'fill-red'
}

const stageLabels = computed(() => ({
  discovery: t('customer.ui.discovery'), qualification: t('common.confirm'), proposal: t('customer.ui.proposal'),
  negotiation: t('customer.ui.negotiation'), closed_won: t('customer.wonOpps'), closed_lost: t('customer.ui.closedLost')
}))
function stageLabel(stage) { return stageLabels.value[stage] || stage }

const followUpTypeLabels = computed(() => ({ meeting: t('customer.ui.meeting'), call: t('customer.phone'), email: t('customer.ui.mail'), wechat: t('customer.ui.wechat'), demo: t('customer.ui.demo'), visit: t('customer.ui.visit'), other: t('common.other') }))
function followUpTypeLabel(type) { return followUpTypeLabels.value[type] || type }

// ── Contact Coverage & Preferences ──
const roleCoverage = computed(() => [
  { key: 'EB', label: t('customer.ui.decisionMaker') },
  { key: 'TB', label: t('customer.ui.technicalApprover') },
  { key: 'UB', label: t('customer.ui.user') },
  { key: 'influencer', label: t('customer.ui.influencer') },
  { key: 'coach', label: t('customer.ui.insider') },
])
const coveredRoles = computed(() => {
  if (!customer.value?.contacts) return []
  return [...new Set(customer.value.contacts.flatMap(c => contactRolesOf(c)))]
})
function roleLabel(role) {
  const r = roleCoverage.value.find(r => r.key === role)
  return r ? r.label : role
}

// ── 决策链/关系图：联系人决策角色、立场、关系深度 ──
const contactRoleOptions = computed(() => [
  { key: 'EB', label: t('customer.ui.ebRole') },
  { key: 'TB', label: t('customer.ui.tbRole') },
  { key: 'UB', label: t('customer.ui.ubRole') },
  { key: 'influencer', label: t('customer.ui.influencer') },
  { key: 'gatekeeper', label: t('customer.ui.approver') },
  { key: 'coach', label: t('customer.ui.coach') },
])
function contactRoleLabel(role) {
  const r = contactRoleOptions.value.find(o => o.key === role)
  return r ? r.label : role
}
// 展示优先用 roles 数组，回退旧单值 role
function contactRolesOf(ct) {
  if (ct.roles?.length) return ct.roles
  return ct.role ? [ct.role] : []
}
const stanceLabels = computed(() => ({ support: t('customer.ui.support'), neutral: t('customer.ui.neutral'), oppose: t('customer.ui.oppose'), unknown: t('customer.ui.unknown') }))
function stanceLabel(s) { return stanceLabels.value[s] || stanceLabels.value.unknown }
const depthLabels = computed(() => ({ strong: t('customer.ui.strong'), medium: t('customer.ui.medium'), weak: t('customer.ui.weak'), none: t('customer.ui.none'), opposed: t('customer.ui.opposed') }))
function depthLabel(d) { return d ? (depthLabels.value[d] || d) : t('customer.ui.unknown') }
const relationTypeLabels = computed(() => ({ superior: t('customer.ui.superior'), colleague: t('customer.ui.colleague'), opposed: t('customer.ui.opposed'), relative: t('customer.ui.relative'), subordinate: t('customer.ui.reporting') }))
function relationTypeLabel(type) { return relationTypeLabels.value[type] || type }

// 决策链层级：基于 reportsTo 构建汇报树（纯 CSS 缩进展示）
const chainRows = computed(() => {
  const contacts = customer.value?.contacts || []
  if (!contacts.length) return []
  const names = new Set(contacts.map(c => c.name))
  const children = new Map()
  for (const c of contacts) {
    if (!c.reportsTo) continue
    if (!children.has(c.reportsTo)) children.set(c.reportsTo, [])
    children.get(c.reportsTo).push(c)
  }
  const roots = contacts.filter(c => !c.reportsTo || !names.has(c.reportsTo))
  const rows = []
  const seen = new Set()
  function walk(c, depth) {
    if (seen.has(c.name)) return
    seen.add(c.name)
    rows.push({ key: c.id || c.name, name: c.name, title: c.title, depth, roles: contactRolesOf(c) })
    for (const child of children.get(c.name) || []) walk(child, depth + 1)
  }
  roots.forEach(r => walk(r, 0))
  contacts.forEach(c => {
    if (!seen.has(c.name)) rows.push({ key: c.id || c.name, name: c.name, title: c.title, depth: 0, roles: contactRolesOf(c) })
  })
  return rows
})

// ── 关系图：联系人关系边维护（整体数组随 updateCustomer 提交）──
const relationForm = reactive({ from: '', to: '', type: 'superior', note: '' })
const savingRelations = ref(false)
async function handleAddRelation() {
  if (!relationForm.from || !relationForm.to) return
  savingRelations.value = true
  try {
    const next = [...(customer.value.contactRelations || [])]
    const rel = { from: relationForm.from, to: relationForm.to, type: relationForm.type }
    if (relationForm.note.trim()) rel.note = relationForm.note.trim()
    next.push(rel)
    await dataStore.updateCustomer(route.params.id, { contactRelations: next })
    toast.success(t('customer.ui.relationAdded'))
    Object.assign(relationForm, { from: '', to: '', type: 'superior', note: '' })
  } catch (e) {
    toast.error(e.response?.data?.message || t('common.saveFailed'))
  } finally {
    savingRelations.value = false
  }
}
async function handleRemoveRelation(idx) {
  if (!confirm(t('customer.ui.deleteRelation'))) return
  savingRelations.value = true
  try {
    const next = (customer.value.contactRelations || []).filter((_, i) => i !== idx)
    await dataStore.updateCustomer(route.params.id, { contactRelations: next })
    toast.success(t('customer.ui.relationDeleted'))
  } catch (e) {
    toast.error(e.response?.data?.message || t('common.deleteFailed'))
  } finally {
    savingRelations.value = false
  }
}

// ── 客户团队 ──
const teamMembers = ref([])
const teamLoading = ref(false)
const showTeamModal = ref(false)
const teamSubmitting = ref(false)
const teamForm = reactive({ userId: '', role: 'sales' })
const userOptions = ref([])
const teamRoleLabels = computed(() => ({ sales: t('customer.ui.sales'), presales: t('customer.ui.presales'), delivery: t('customer.ui.delivery'), customer_success: t('customer.ui.customerSuccess') }))
function teamRoleLabel(r) { return teamRoleLabels.value[r] || r }

async function switchToTeam() {
  tab.value = 'team'
  await loadTeam()
}
async function loadTeam() {
  teamLoading.value = true
  try {
    teamMembers.value = (await dataStore.fetchCustomerTeam(route.params.id)) || []
  } catch (e) {
    toast.error(t('customer.ui.teamLoadFailed'))
    teamMembers.value = []
  } finally {
    teamLoading.value = false
  }
}
async function ensureUsers() {
  if (userOptions.value.length) return
  try { userOptions.value = (await dataStore.fetchUsers()) || [] } catch { userOptions.value = [] }
}
function openTeamModal() {
  teamForm.userId = ''; teamForm.role = 'sales'
  showTeamModal.value = true
  ensureUsers()
}
async function handleAddTeamMember() {
  if (!teamForm.userId) return
  teamSubmitting.value = true
  try {
    const u = userOptions.value.find(x => x.id === teamForm.userId)
    await dataStore.addCustomerTeamMember(route.params.id, {
      userId: teamForm.userId,
      userName: u ? (u.name || u.username) : '',
      role: teamForm.role
    })
    toast.success(t('customer.ui.memberAdded'))
    showTeamModal.value = false
    await loadTeam()
  } catch (e) {
    toast.error(e.response?.data?.message || t('customer.ui.addFailed'))
  } finally {
    teamSubmitting.value = false
  }
}
async function handleRemoveTeamMember(m) {
  if (!confirm(t('customer.ui.removeTeamMember', { name: m.userName || m.userId }))) return
  try {
    await dataStore.removeCustomerTeamMember(route.params.id, m.id)
    toast.success(t('customer.ui.removed'))
    await loadTeam()
  } catch (e) {
    toast.error(e.response?.data?.message || t('customer.ui.removeFailed'))
  }
}

// ── 组织架构 ──
const showDeptModal = ref(false)
const savingDepts = ref(false)
const deptForm = reactive({ name: '', parentId: '', keyContacts: '' })
const orgRows = computed(() => {
  const depts = customer.value?.departments || []
  if (!depts.length) return []
  const rows = []
  function walk(parentId, depth) {
    for (const d of depts.filter(x => (x.parentId || '') === parentId)) {
      rows.push({ dept: d, depth })
      walk(d.id, depth + 1)
    }
  }
  walk('', 0)
  const seen = new Set(rows.map(r => r.dept.id))
  depts.forEach(d => { if (!seen.has(d.id)) rows.push({ dept: d, depth: 0 }) })
  return rows
})
function openDeptModal() {
  deptForm.name = ''; deptForm.parentId = ''; deptForm.keyContacts = ''
  showDeptModal.value = true
}
async function handleSaveDept() {
  if (!deptForm.name.trim()) return
  savingDepts.value = true
  try {
    const next = [...(customer.value.departments || [])]
    next.push({
      id: 'dept-' + Date.now(),
      name: deptForm.name.trim(),
      parentId: deptForm.parentId || '',
      keyContacts: deptForm.keyContacts
        ? deptForm.keyContacts.split(/[,，]/).map(s => s.trim()).filter(Boolean)
        : []
    })
    await dataStore.updateCustomer(route.params.id, { departments: next })
    toast.success(t('customer.ui.departmentAdded'))
    showDeptModal.value = false
  } catch (e) {
    toast.error(e.response?.data?.message || t('common.saveFailed'))
  } finally {
    savingDepts.value = false
  }
}
async function handleDeleteDept(dept) {
  if (!confirm(t('customer.ui.deleteDepartment', { name: dept.name }))) return
  savingDepts.value = true
  try {
    const depts = customer.value.departments || []
    const toDelete = new Set([dept.id])
    let changed = true
    while (changed) {
      changed = false
      for (const d of depts) {
        if (d.parentId && toDelete.has(d.parentId) && !toDelete.has(d.id)) {
          toDelete.add(d.id); changed = true
        }
      }
    }
    const next = depts.filter(d => !toDelete.has(d.id))
    await dataStore.updateCustomer(route.params.id, { departments: next })
    toast.success(t('customer.ui.departmentDeleted'))
  } catch (e) {
    toast.error(e.response?.data?.message || t('common.deleteFailed'))
  } finally {
    savingDepts.value = false
  }
}

// ── 业务洞察 ──
const insightEditing = ref(false)
const savingInsight = ref(false)
const insightForm = reactive({ businessModel: '', painPoints: '', goals: '', matchScore: 0, note: '' })
const insight = computed(() => customer.value?.businessInsight || {})
const hasInsight = computed(() =>
  !!(insight.value.businessModel || insight.value.painPoints || insight.value.goals || insight.value.note || insight.value.matchScore)
)
function openInsightEdit() {
  Object.assign(insightForm, {
    businessModel: insight.value.businessModel || '',
    painPoints: insight.value.painPoints || '',
    goals: insight.value.goals || '',
    matchScore: insight.value.matchScore || 0,
    note: insight.value.note || ''
  })
  insightEditing.value = true
}
async function handleSaveInsight() {
  savingInsight.value = true
  try {
    const score = Math.max(0, Math.min(100, Number(insightForm.matchScore) || 0))
    await dataStore.updateCustomer(route.params.id, {
      businessInsight: {
        businessModel: insightForm.businessModel,
        painPoints: insightForm.painPoints,
        goals: insightForm.goals,
        matchScore: score,
        note: insightForm.note
      }
    })
    toast.success(t('customer.ui.insightSaved'))
    insightEditing.value = false
  } catch (e) {
    toast.error(e.response?.data?.message || t('common.saveFailed'))
  } finally {
    savingInsight.value = false
  }
}
function parsePrefs(prefs) {
  try {
    const p = JSON.parse(prefs)
    return Object.entries(p).map(([k, v]) => ({ k, v }))
  } catch { return [] }
}
function addInteraction() {
  if (!newInteraction.content) return
  contactForm.interactions.push({ ...newInteraction })
  newInteraction.date = ''
  newInteraction.type = 'call'
  newInteraction.content = ''
}

// ── 续约/增购/挽留 Tab ──
const customerRenewals = ref([])
const customerUpsells = ref([])
const customerCrossSells = ref([])
const customerExpansions = ref([])
const customerRetentionPlans = ref([])

async function switchToRenewal() {
  tab.value = 'renewal'
  const cid = route.params.id
  const all = await dataStore.fetchRenewalOpportunities()
  customerRenewals.value = all.filter(r => r.customerId === cid)
}
async function switchToExpansion() {
  tab.value = 'expansion'
  const cid = route.params.id
  customerUpsells.value = await dataStore.fetchUpsellOpportunities(cid)
  customerCrossSells.value = await dataStore.fetchCrossSellOpportunities(cid)
  customerExpansions.value = await dataStore.fetchCustomerExpansionRecords(cid)
}
async function switchToRetention() {
  tab.value = 'retention'
  try {
    const res = await api.get('/retention-plans', { params: { customerId: route.params.id } })
    customerRetentionPlans.value = res.data?.data || []
  } catch { customerRetentionPlans.value = [] }
}

onMounted(async () => {
  if (!dataStore.loaded) {
    try { await dataStore.ensure(['opportunities']) } catch (e) { toast.error(t('common.loadFailed')) }
  }
})

function openEditCustomer() {
  router.push('/customers')
}

// ── Duplicate Check & Merge ──
const dedupResults = ref([])
async function handleCheckDedup(name) {
  if (!name) return
  try {
    const res = await dataStore.checkCustomerDuplicate(name)
    dedupResults.value = (res?.customers || []).filter(d => d.id !== customer.value?.id)
    if (!dedupResults.value.length) toast.success(t('customer.ui.noDuplicates'))
  } catch (e) {
    toast.error(t('customer.ui.dedupFailed'))
  }
}

async function handleMerge(sourceId) {
  if (!confirm(t('customer.ui.mergeConfirm'))) return
  try {
    await dataStore.mergeCustomers(sourceId, customer.value.id)
    toast.success(t('customer.ui.merged'))
    dedupResults.value = []
  } catch (e) {
    toast.error(e.response?.data?.message || t('customer.ui.mergeFailed'))
  }
}

// ── Contact Management ──
const showContactModal = ref(false)
const editingContact = ref(null)
const submittingContact = ref(false)
const contactForm = reactive({
  name: '', title: '', phone: '', email: '', department: '',
  wechat: '', role: '', isKeyContact: false, preferences: '', notes: '', status: 'active',
  roles: [], stance: 'unknown', relationDepth: 'none', isPrimary: false,
  birthday: '', reportsTo: '', successor: '',
  interactions: []
})
const newInteraction = reactive({ date: '', type: 'call', content: '' })

function openContactModal(contact) {
  if (contact) {
    editingContact.value = contact
    contactForm.name = contact.name; contactForm.title = contact.title || ''
    contactForm.phone = contact.phone || ''; contactForm.email = contact.email || ''
    contactForm.department = contact.department || ''; contactForm.wechat = contact.wechat || ''
    contactForm.role = contact.role || ''; contactForm.isKeyContact = contact.isKeyContact || false
    contactForm.preferences = contact.preferences || ''; contactForm.notes = contact.notes || ''
    contactForm.status = contact.status || 'active'
    // 决策链扩展字段：roles 优先，回退旧单值 role
    contactForm.roles = contact.roles?.length ? [...contact.roles] : (contact.role ? [contact.role] : [])
    contactForm.stance = contact.stance || 'unknown'
    contactForm.relationDepth = contact.relationDepth || 'none'
    contactForm.isPrimary = contact.isPrimary || false
    contactForm.birthday = contact.birthday || ''
    contactForm.reportsTo = contact.reportsTo || ''
    contactForm.successor = contact.successor || ''
    contactForm.interactions = contact.interactions ? [...contact.interactions] : []
  } else {
    editingContact.value = null
    Object.assign(contactForm, {
      name: '', title: '', phone: '', email: '', department: '',
      wechat: '', role: '', isKeyContact: false, preferences: '', notes: '', status: 'active',
      roles: [], stance: 'unknown', relationDepth: 'none', isPrimary: false,
      birthday: '', reportsTo: '', successor: '',
      interactions: []
    })
  }
  showContactModal.value = true
}

async function handleSaveContact() {
  if (!contactForm.name) return
  submittingContact.value = true
  try {
    const cid = route.params.id
    // contacts 整体数组提交：PUT /customers/:id 支持整体覆写 contacts，
    // 可完整持久化 roles/stance/relationDepth 等决策链扩展字段
    const contacts = (customer.value.contacts || []).map(c => ({ ...c }))
    const payload = {
      ...contactForm,
      roles: [...contactForm.roles],
      interactions: contactForm.interactions.map(ix => ({ ...ix }))
    }
    if (editingContact.value) {
      const idx = contacts.findIndex(c => c.id === editingContact.value.id)
      const merged = { ...(idx >= 0 ? contacts[idx] : {}), ...payload, id: editingContact.value.id }
      if (idx >= 0) contacts[idx] = merged
      else contacts.push(merged)
      toast.success(t('customer.ui.updated'))
    } else {
      contacts.push({ ...payload, id: 'ct-' + Date.now(), createdAt: new Date().toISOString().slice(0, 10) })
      toast.success(t('customer.ui.created'))
    }
    await dataStore.updateCustomer(cid, { contacts })
    showContactModal.value = false
  } catch (e) {
    toast.error(e.response?.data?.message || t('customer.ui.operationFailed'))
  } finally {
    submittingContact.value = false
  }
}

async function handleDeleteContact(ct) {
  if (!confirm(t('customer.ui.deleteContact', { name: ct.name }))) return
  try {
    await dataStore.deleteContact(route.params.id, ct.id)
    toast.success(t('common.deleteSuccess'))
  } catch (e) {
    toast.error(t('common.deleteFailed'))
  }
}

// ── FollowUp Management ──
const showFollowUpModal = ref(false)
const editingFollowUp = ref(null)
const submittingFollowUp = ref(false)
const followUpForm = reactive({ date: '', type: 'meeting', content: '' })

function openFollowUpModal(fu) {
  if (fu) {
    editingFollowUp.value = fu
    followUpForm.date = fu.date
    followUpForm.type = fu.type
    followUpForm.content = fu.content
  } else {
    editingFollowUp.value = null
    followUpForm.date = new Date().toISOString().split('T')[0]
    followUpForm.type = 'meeting'
    followUpForm.content = ''
  }
  showFollowUpModal.value = true
}

async function handleSaveFollowUp() {
  if (!followUpForm.content) return
  submittingFollowUp.value = true
  try {
    const cid = route.params.id
    if (editingFollowUp.value) {
      await dataStore.updateFollowUp(cid, editingFollowUp.value.id, { ...followUpForm })
      toast.success(t('customer.ui.updated'))
    } else {
      await dataStore.createFollowUp(cid, { ...followUpForm })
      toast.success(t('customer.ui.created'))
    }
    showFollowUpModal.value = false
  } catch (e) {
    toast.error(e.response?.data?.message || t('customer.ui.operationFailed'))
  } finally {
    submittingFollowUp.value = false
  }
}

async function handleDeleteFollowUp(fu) {
  if (!confirm(t('customer.ui.deleteFollowUp'))) return
  try {
    await dataStore.deleteFollowUp(route.params.id, fu.id)
    toast.success(t('common.deleteSuccess'))
  } catch (e) {
    toast.error(t('common.deleteFailed'))
  }
}

// ── Visit Management ──
const visits = ref([])
const showVisitModal = ref(false)
const editingVisit = ref(null)
const submittingVisit = ref(false)
const visitForm = reactive({
  date: '', type: 'visit', purpose: '', location: '',
  participants: '', content: '', feedback: '', nextStep: '', nextDate: ''
})

async function switchToVisits() {
  tab.value = 'visits'
  try {
    visits.value = await dataStore.fetchVisits(route.params.id)
  } catch (e) {
    toast.error(t('customer.ui.visitsLoadFailed'))
    visits.value = []
  }
}

function openVisitModal(v) {
  if (v) {
    editingVisit.value = v
    visitForm.date = v.date; visitForm.type = v.type || 'visit'
    visitForm.purpose = v.purpose || ''; visitForm.location = v.location || ''
    visitForm.participants = v.participants || ''; visitForm.content = v.content || ''
    visitForm.feedback = v.feedback || ''; visitForm.nextStep = v.nextStep || ''
    visitForm.nextDate = v.nextDate || ''
  } else {
    editingVisit.value = null
    Object.assign(visitForm, {
      date: new Date().toISOString().split('T')[0], type: 'visit', purpose: '',
      location: '', participants: '', content: '', feedback: '', nextStep: '', nextDate: ''
    })
  }
  showVisitModal.value = true
}

async function handleSaveVisit() {
  if (!visitForm.purpose) return
  submittingVisit.value = true
  try {
    const cid = route.params.id
    const payload = { ...visitForm, photos: [] }
    if (editingVisit.value) {
      await dataStore.updateVisit(cid, editingVisit.value.id, payload)
      toast.success(t('customer.ui.updated'))
    } else {
      await dataStore.createVisit(cid, payload)
      toast.success(t('customer.ui.created'))
    }
    showVisitModal.value = false
    await switchToVisits()
  } catch (e) {
    toast.error(e.response?.data?.message || t('customer.ui.operationFailed'))
  } finally {
    submittingVisit.value = false
  }
}

async function handleDeleteVisit(v) {
  if (!confirm(t('customer.ui.deleteVisit'))) return
  try {
    await dataStore.deleteVisit(route.params.id, v.id)
    toast.success(t('common.deleteSuccess'))
    await switchToVisits()
  } catch (e) {
    toast.error(t('common.deleteFailed'))
  }
}

const visitTypeLabels = computed(() => ({ visit: t('customer.ui.visit'), meeting: t('customer.ui.meeting'), call: t('customer.phone'), demo: t('customer.ui.demo') }))
function visitTypeLabel(type) { return visitTypeLabels.value[type] || type }

// ═══════════════════════════════════════════
// 阶段三补强：附件 / 关键人 / 变更日志 / 高层互访与活动邀请
// ═══════════════════════════════════════════

// ── 附件（#35） ──
const attachments = ref([])
const uploading = ref(false)
async function loadAttachments() {
  try {
    const res = await api.get('/attachments', { params: { resourceType: 'customer', resourceId: route.params.id } })
    attachments.value = res.data?.data || []
  } catch (e) { toast.error(t('customer.ui.attachmentsLoadFailed')) }
}
async function uploadAttachment(ev) {
  const file = ev.target.files?.[0]
  ev.target.value = ''
  if (!file) return
  const category = prompt(t('customer.ui.attachmentCategoryPrompt'), 'other') || 'other'
  uploading.value = true
  try {
    const fd = new FormData()
    fd.append('file', file)
    fd.append('resourceType', 'customer')
    fd.append('resourceId', route.params.id)
    fd.append('category', category)
    await api.post('/attachments/upload', fd)
    toast.success(t('customer.ui.uploaded'))
    await loadAttachments()
  } catch (e) { toast.error(e.response?.data?.message || t('customer.ui.uploadFailed')) } finally { uploading.value = false }
}
async function deleteAttachment(a) {
  if (!confirm(t('customer.ui.deleteAttachment', { name: a.fileName }))) return
  try { await api.delete(`/attachments/${a.id}`); toast.success(t('common.deleted')); await loadAttachments() }
  catch (e) { toast.error(t('common.deleteFailed')) }
}
function fmtSize(n) {
  if (n >= 1048576) return (n / 1048576).toFixed(1) + ' MB'
  if (n >= 1024) return (n / 1024).toFixed(1) + ' KB'
  return n + ' B'
}

// ── 关键人 EB/TB/UB（#64） ──
const keyCoverage = ref(null)
async function loadKeyContacts() {
  try {
    const res = await api.get(`/customers/${route.params.id}/key-contacts`)
    keyCoverage.value = res.data?.data || null
  } catch (e) { toast.error(t('customer.ui.coverageLoadFailed')) }
}
async function toggleRole(ct, role) {
  try {
    await api.post(`/customers/${route.params.id}/contacts/${ct.id}/toggle-role`, { role })
    await loadKeyContacts()
  } catch (e) { toast.error(t('customer.ui.operationFailed')) }
}

// ── 联系人变更日志（#67-69） ──
const changeLogs = ref([])
// ── 档案完善度（#59） ──
const showCompleteness = ref(false)
const completenessData = ref(null)
async function loadCompleteness() {
  try {
    const res = await api.get(`/customers/${route.params.id}/completeness`)
    completenessData.value = res.data?.data || null
    showCompleteness.value = true
    if (customer.value && completenessData.value) customer.value.completeness = completenessData.value.score
  } catch (e) { toast.error(t('customer.ui.completenessLoadFailed')) }
}

const changeTypeLabel = (type) => ({ created: t('customer.ui.changeCreated'), updated: t('customer.ui.changeUpdated'), deleted: t('common.delete'), status_changed: t('customer.ui.statusChanged'), role_changed: t('customer.ui.roleChanged'), successor_set: t('customer.ui.successorSet') }[type] || type)
const changeTypeBadge = (type) => ({ created: 'badge-success', deleted: 'badge-danger', status_changed: 'badge-warning', successor_set: 'badge-warning', role_changed: 'badge-info' }[type] || 'badge-default')
async function loadChangeLogs() {
  try {
    const res = await api.get(`/customers/${route.params.id}/contact-change-logs`)
    changeLogs.value = res.data?.data || []
  } catch (e) { toast.error(t('customer.ui.changesLoadFailed')) }
}

// ── 高层互访（#74） ──
const execVisits = ref([])
const showExecVisitModal = ref(false)
const execVisitForm = reactive({ visitDate: '', visitType: 'visit', ourExecutive: '', ourExecutiveTitle: '', theirExecutive: '', theirExecutiveTitle: '', purpose: '', outcome: '', followAction: '' })
async function loadExecVisits() {
  try {
    const [v, inv] = await Promise.all([
      api.get('/executive-visits', { params: { customerId: route.params.id } }),
      api.get('/event-invitations', { params: { customerId: route.params.id } }),
    ])
    execVisits.value = v.data?.data || []
    invitations.value = inv.data?.data || []
  } catch (e) { toast.error(t('customer.ui.executiveVisitsLoadFailed')) }
}
function openExecVisitEdit() {
  Object.assign(execVisitForm, { visitDate: '', visitType: 'visit', ourExecutive: '', ourExecutiveTitle: '', theirExecutive: '', theirExecutiveTitle: '', purpose: '', outcome: '', followAction: '' })
  showExecVisitModal.value = true
}
async function saveVisit() {
  try {
    await api.post('/executive-visits', { customerId: route.params.id, ...execVisitForm })
    toast.success(t('customer.ui.visitRegistered'))
    showExecVisitModal.value = false
    await loadExecVisits()
  } catch (e) { toast.error(e.response?.data?.message || t('common.saveFailed')) }
}
async function completeVisit(v) {
  const outcome = prompt(t('customer.ui.outcome'), v.outcome || '')
  if (outcome === null) return
  try { await api.put(`/executive-visits/${v.id}`, { status: 'done', outcome }); await loadExecVisits() }
  catch (e) { toast.error(t('customer.ui.operationFailed')) }
}
async function deleteVisit(v) {
  if (!confirm(t('customer.ui.deleteExecutiveVisit'))) return
  try { await api.delete(`/executive-visits/${v.id}`); toast.success(t('common.deleted')); await loadExecVisits() }
  catch (e) { toast.error(t('common.deleteFailed')) }
}

// ── 活动邀请（#75） ──
const invitations = ref([])
const showInviteModal = ref(false)
const inviteForm = reactive({ eventName: '', eventType: 'salon', eventDate: '', contactId: '', location: '', remark: '' })
const inviteLabel = (s) => ({ invited: t('customer.ui.invited'), confirmed: t('customer.ui.confirmed'), attended: t('customer.ui.attended'), declined: t('customer.ui.declined'), cancelled: t('customer.ui.cancelled') }[s] || s)
const inviteBadge = (s) => ({ invited: 'badge-info', confirmed: 'badge-warning', attended: 'badge-success', declined: 'badge-default', cancelled: 'badge-danger' }[s] || 'badge-default')
function openInviteEdit() {
  Object.assign(inviteForm, { eventName: '', eventType: 'salon', eventDate: '', contactId: '', location: '', remark: '' })
  showInviteModal.value = true
}
async function saveInvite() {
  try {
    const ct = (customer.value?.contacts || []).find((x) => x.id === inviteForm.contactId)
    await api.post('/event-invitations', { customerId: route.params.id, contactName: ct?.name || '', ...inviteForm })
    toast.success(t('customer.ui.invitationCreated'))
    showInviteModal.value = false
    await loadExecVisits()
  } catch (e) { toast.error(e.response?.data?.message || t('common.saveFailed')) }
}
async function updateInvite(inv, status) {
  try { await api.put(`/event-invitations/${inv.id}`, { status }); await loadExecVisits() }
  catch (e) { toast.error(t('customer.ui.operationFailed')) }
}
async function deleteInvite(inv) {
  if (!confirm(t('customer.ui.deleteInvitation'))) return
  try { await api.delete(`/event-invitations/${inv.id}`); toast.success(t('common.deleted')); await loadExecVisits() }
  catch (e) { toast.error(t('common.deleteFailed')) }
}

// ── Sprint12 AI 流失预测 & 价值预测 ──
const aiChurnResult = ref(null)
const aiClvResult = ref(null)
const aiChurnLoading = ref(false)
const aiClvLoading = ref(false)
async function handleAIPredictChurn() {
  aiChurnLoading.value = true
  try {
    aiChurnResult.value = await dataStore.aiPredictChurn(route.params.id)
    toast.success(t('customer.ui.aiChurnDone'))
  } catch (e) { toast.error(t('customer.ui.aiChurnFailed')) }
  finally { aiChurnLoading.value = false }
}
async function handleAIPredictCLV() {
  aiClvLoading.value = true
  try {
    aiClvResult.value = await dataStore.aiPredictCLV(route.params.id)
    toast.success(t('customer.ui.aiValueDone'))
  } catch (e) { toast.error(t('customer.ui.aiValueFailed')) }
  finally { aiClvLoading.value = false }
}
</script>

<style scoped>
.reveal-link {
  background: none; border: none; padding: 0 2px; margin-left: 4px;
  font-size: 11px; color: var(--primary-color, #2563eb); cursor: pointer;
  text-decoration: underline dotted; vertical-align: baseline;
}
.reveal-link:disabled { opacity: .5; cursor: wait; }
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
.form-required::after { content: ' *'; color: var(--danger); }
textarea.form-input { resize: vertical; min-height: 60px; }
.contact-card {
  display: flex; align-items: center; gap: 12px;
  padding: 12px; border-radius: 8px;
  border: 1px solid var(--border-light, #f0f0f0);
  margin-bottom: 8px;
}

/* Completeness bar */
.completeness-inline { display: flex; align-items: center; gap: 8px; }
.progress-bar-inline {
  width: 100px; height: 8px; background: var(--bg-muted, #eee);
  border-radius: 4px; overflow: hidden;
}
.progress-fill-inline {
  height: 100%; border-radius: 4px; background: #6366f1;
  transition: width .3s ease;
}
.progress-fill-inline.fill-green { background: #22c55e; }
.progress-fill-inline.fill-yellow { background: #eab308; }
.progress-fill-inline.fill-red { background: #ef4444; }

/* Progress bar colors for sidebar */
.progress-fill.fill-green { background: #22c55e; }
.progress-fill.fill-yellow { background: #eab308; }
.progress-fill.fill-red { background: #ef4444; }

/* Tags */
.source-chip {
  font-size: 11px; padding: 1px 6px; border-radius: 4px;
  background: var(--primary-light); color: var(--primary);
}

/* Key contact */
.avatar-key { border: 2px solid var(--warning, #f59e0b); }
.key-badge {
  font-size: 10px; padding: 1px 5px; background: #fef3c7; color: #92400e;
  border-radius: 3px; margin-left: 4px; vertical-align: middle;
}
.role-badge {
  font-size: 10px; padding: 1px 5px; background: var(--bg-muted, #f0f0f0);
  color: var(--text-secondary); border-radius: 3px;
  margin-left: 4px; vertical-align: middle;
}
.contact-status-left {
  font-size: 11px; color: var(--danger); margin-top: 2px;
}

/* Duplicate rows */
.dup-row {
  display: flex; justify-content: space-between; align-items: center;
  padding: 8px 0; border-bottom: 1px solid var(--border-light, #f0f0f0);
}
.dup-row:last-child { border-bottom: none; }

/* Lifecycle timeline */
.lifecycle-timeline {
  display: flex; flex-direction: column; gap: 0;
}
.lifecycle-step {
  display: flex; align-items: center; gap: 10px;
  padding: 8px 0; border-left: 2px solid var(--border, #e5e7eb);
  padding-left: 16px; position: relative;
  color: var(--text-tertiary); font-size: 13px;
}
.lifecycle-step.active {
  color: var(--primary); font-weight: 600;
  border-left-color: var(--primary);
}
.lc-dot {
  position: absolute; left: -5px;
  width: 8px; height: 8px; border-radius: 50%;
  background: var(--border, #e5e7eb);
}
.lifecycle-step.active .lc-dot { background: var(--primary); }

/* Visit record styles */
.visit-dot { background: var(--primary) !important; width: 10px; height: 10px; }
.timeline-meta {
  font-size: 12px; color: var(--text-secondary); margin-top: 3px;
}

/* Coverage bar */
.coverage-bar { display: flex; align-items: center; gap: 4px; font-size: 12px; }
.coverage-label { color: var(--text-secondary); }
.coverage-role {
  padding: 1px 5px; border-radius: 3px; background: var(--bg-muted, #f0f0f0);
  color: var(--text-tertiary); font-size: 10px;
}
.coverage-role.filled { background: #dbeafe; color: var(--primary); font-weight: 600; }

/* Preferences */
.pref-bars { display: flex; gap: 4px; margin-top: 3px; flex-wrap: wrap; }
.pref-tag {
  font-size: 10px; padding: 1px 5px; border-radius: 3px;
  background: var(--bg-muted, #f0f0f0); color: var(--text-secondary);
}
.contact-interact-count {
  font-size: 11px; color: var(--text-secondary); margin-top: 2px;
}

/* Contact role colors */
.role-EB { background: #fee2e2; color: #991b1b; }
.role-TB { background: #dbeafe; color: #1e40af; }
.role-UB { background: #d1fae5; color: #065f46; }
.role-influencer { background: #fef3c7; color: #92400e; }
.role-coach { background: #e0e7ff; color: #3730a3; }

/* Interactions */
.interact-row {
  display: flex; align-items: center; gap: 6px;
  padding: 4px 0; font-size: 12px; border-bottom: 1px dashed var(--border-light, #f0f0f0);
}
.interact-date { color: var(--text-secondary); min-width: 90px; }
.interact-type {
  padding: 0 4px; border-radius: 3px; background: var(--bg-muted, #f0f0f0);
  color: var(--text-secondary); font-size: 10px; min-width: 36px; text-align: center;
}
.interact-content { flex: 1; }
.interact-add {
  display: flex; gap: 4px; align-items: center; margin-top: 6px;
}

/* ── 客户团队 ── */
.team-role-tag {
  font-size: 11px; padding: 2px 8px; border-radius: 4px;
  background: #e0e7ff; color: #3730a3;
}

/* ── 决策链/关系图 ── */
.chain-section-title {
  font-size: 13px; font-weight: 600; color: var(--text-secondary);
  margin: 16px 0 8px;
}
.chain-section-title:first-child { margin-top: 0; }
.chain-primary-star {
  color: var(--warning, #f59e0b); font-size: 12px; margin-left: 2px;
}
.chain-stance {
  font-size: 10px; padding: 1px 6px; border-radius: 3px;
  margin-left: 4px; vertical-align: middle;
}
.chain-stance-support { background: #d1fae5; color: #065f46; }
.chain-stance-neutral { background: #e5e7eb; color: #374151; }
.chain-stance-oppose { background: #fee2e2; color: #991b1b; }
.chain-stance-unknown { background: #f3f4f6; color: #9ca3af; }
.role-gatekeeper { background: #fef3c7; color: #92400e; }

.chain-role-checks {
  display: flex; flex-wrap: wrap; gap: 8px 14px;
  padding: 8px 10px; border: 1px solid var(--border-light, #f0f0f0);
  border-radius: 6px;
}
.chain-role-check {
  display: flex; align-items: center; gap: 4px;
  font-size: 12px; color: var(--text-secondary); cursor: pointer;
}

.chain-tree {
  border: 1px solid var(--border-light, #f0f0f0); border-radius: 8px;
  padding: 6px 0;
}
.chain-row {
  display: flex; align-items: center; gap: 6px;
  padding: 5px 12px; font-size: 13px;
}
.chain-row:hover { background: var(--bg-muted, #f8f8f8); }
.chain-arrow { color: var(--text-tertiary); font-size: 11px; }
.chain-name { font-weight: 600; }
.chain-title { color: var(--text-secondary); font-size: 12px; }

.chain-relation-row {
  display: flex; justify-content: space-between; align-items: center;
  padding: 7px 0; border-bottom: 1px dashed var(--border-light, #f0f0f0);
}
.chain-relation-row:last-child { border-bottom: none; }
.chain-relation-text { font-size: 13px; }
.chain-relation-type {
  color: var(--primary); margin: 0 6px; font-size: 12px;
}
.chain-relation-note {
  color: var(--text-secondary); font-size: 12px; margin-left: 8px;
}
.chain-relation-add {
  display: flex; gap: 6px; align-items: center; margin-top: 10px; flex-wrap: wrap;
}
.chain-relation-add .form-input { width: auto; min-width: 110px; flex: 1; font-size: 13px; }

/* ── 组织架构 ── */
.org-tree {
  border: 1px solid var(--border-light, #f0f0f0); border-radius: 8px;
  padding: 6px 0;
}
.org-row {
  display: flex; align-items: center; gap: 6px; flex-wrap: wrap;
  padding: 7px 12px; font-size: 13px;
}
.org-row:hover { background: var(--bg-muted, #f8f8f8); }
.org-name { font-weight: 600; }
.org-kc-chip {
  font-size: 11px; padding: 1px 7px; border-radius: 4px;
  background: #dbeafe; color: #1e40af;
}

/* ── 业务洞察 ── */
.insight-block { margin-bottom: 14px; }
.insight-label {
  font-size: 12px; font-weight: 600; color: var(--text-secondary);
  margin-bottom: 4px;
}
.insight-text {
  font-size: 13px; line-height: 1.6; white-space: pre-wrap;
  padding: 8px 10px; background: var(--bg-muted, #f8f8f8);
  border-radius: 6px;
}
.insight-bar {
  height: 8px; background: var(--bg-muted, #eee);
  border-radius: 4px; overflow: hidden;
}
.insight-bar-fill {
  height: 100%; border-radius: 4px; background: var(--primary, #6366f1);
  transition: width .3s ease;
}
.insight-match-row { display: flex; align-items: center; gap: 10px; }
</style>
