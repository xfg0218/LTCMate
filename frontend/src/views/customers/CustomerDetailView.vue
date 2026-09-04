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
        <button class="btn btn-ai btn-sm" :disabled="aiChurnLoading" @click="handleAIPredictChurn">{{ aiChurnLoading ? '...' : '🤖' }} {{ aiChurnLoading ? '加载中...' : $t('ai.aiPredictChurn') }}</button>
        <AIResultPanel v-if="aiChurnResult" :generated-by="aiChurnResult.generatedBy || 'ai'" @regenerate="handleAIPredictChurn">{{ typeof aiChurnResult === 'string' ? aiChurnResult : JSON.stringify(aiChurnResult, null, 2) }}</AIResultPanel>
        <button class="btn btn-ai btn-sm" :disabled="aiClvLoading" @click="handleAIPredictCLV">{{ aiClvLoading ? '...' : '🤖' }} {{ aiClvLoading ? '加载中...' : $t('ai.aiPredictCLV') }}</button>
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
          <button class="btn btn-outline btn-sm" @click="handleMerge(d.id)">合并到此客户</button>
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
                    <button class="reveal-link" @click="loadCompleteness">明细</button>
                  </div>
                </span>
              </div>
            </div>
            <!-- Tags -->
            <div v-if="customer.tags?.length" style="margin-top:var(--sp-4);display:flex;align-items:center;gap:var(--sp-2);flex-wrap:wrap">
              <span style="font:var(--text-xs);color:var(--text-secondary);margin-right:4px">{{ $t('customer.tags') }}：</span>
              <span v-for="t in customer.tags" :key="t" class="tag tag-secondary">{{ t }}</span>
            </div>
          </div>
        </div>

        <!-- Tabs: Contacts / Follow-ups / Visits / Opportunities / Team / Chain / Org / Insight -->
        <div class="tabs">
          <button class="tab-item" :class="{ active: tab === 'contacts' }" @click="tab = 'contacts'">{{ $t('customer.contacts') }}</button>
          <button class="tab-item" :class="{ active: tab === 'follows' }" @click="tab = 'follows'">{{ $t('customer.followUps') }}</button>
          <button class="tab-item" :class="{ active: tab === 'visits' }" @click="switchToVisits()">{{ $t('customer.visits') }}</button>
          <button class="tab-item" :class="{ active: tab === 'opps' }" @click="tab = 'opps'">{{ $t('customer.opportunities') }}</button>
          <button class="tab-item" :class="{ active: tab === 'team' }" @click="switchToTeam()">客户团队</button>
          <button class="tab-item" :class="{ active: tab === 'chain' }" @click="tab = 'chain'">决策链/关系图</button>
          <button class="tab-item" :class="{ active: tab === 'org' }" @click="tab = 'org'">组织架构</button>
          <button class="tab-item" :class="{ active: tab === 'insight' }" @click="tab = 'insight'">业务洞察</button>
          <button class="tab-item" :class="{ active: tab === 'attachments' }" @click="tab = 'attachments'; loadAttachments()">附件</button>
          <button class="tab-item" :class="{ active: tab === 'keycontacts' }" @click="tab = 'keycontacts'; loadKeyContacts()">关键人</button>
          <button class="tab-item" :class="{ active: tab === 'changelogs' }" @click="tab = 'changelogs'; loadChangeLogs()">变更日志</button>
          <button class="tab-item" :class="{ active: tab === 'execvisits' }" @click="tab = 'execvisits'; loadExecVisits()">互访与邀请</button>
          <button class="tab-item" :class="{ active: tab === 'renewal' }" @click="switchToRenewal()">续约机会</button>
          <button class="tab-item" :class="{ active: tab === 'expansion' }" @click="switchToExpansion()">增购扩展</button>
          <button class="tab-item" :class="{ active: tab === 'retention' }" @click="switchToRetention()">挽留计划</button>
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
                  <span v-if="ct.isKeyContact" class="key-badge">🔑 Key</span>
                  <span v-if="ct.isPrimary" class="chain-primary-star" title="主联系人">★</span>
                  <span v-for="r in contactRolesOf(ct)" :key="r" :class="['role-badge', 'role-' + r]">{{ contactRoleLabel(r) }}</span>
                </div>
                <div class="contact-role">{{ ct.title }}<template v-if="ct.department"> · {{ ct.department }}</template> · {{ ct.phone }}
                  <button v-if="isMasked(ct.phone)" class="reveal-link" :disabled="revealing" @click="revealSensitive('phone')">{{ $t('customer.reveal') }}</button>
                </div>
                <div v-if="ct.email || ct.wechat" class="contact-role">
                  <template v-if="ct.email">{{ ct.email }}
                    <button v-if="isMasked(ct.email)" class="reveal-link" :disabled="revealing" @click="revealSensitive('email')">{{ $t('customer.reveal') }}</button>
                  </template>
                  <template v-if="ct.wechat"> · 微信: {{ ct.wechat }}</template>
                </div>
                <div v-if="ct.preferences" class="pref-bars">
                  <span v-for="p in parsePrefs(ct.preferences)" :key="p.k" class="pref-tag" :title="p.v">{{ p.k }}: {{ p.v }}</span>
                </div>
                <div v-if="ct.interactions?.length" class="contact-interact-count">
                  💬 {{ ct.interactions.length }} {{ $t('contact.interactions') }}
                </div>
                <div v-if="ct.status === 'left'" class="contact-status-left">已离职</div>
              </div>
              <div style="display:flex;gap:4px;margin-left:auto">
                <button class="btn-ghost btn-sm" @click="openContactModal(ct)">✎</button>
                <button class="btn-ghost btn-sm" style="color:var(--danger)" @click="handleDeleteContact(ct)">✕</button>
              </div>
            </div>
            <div v-if="!customer.contacts?.length" style="padding:24px;text-align:center;color:var(--text-tertiary)">暂无联系人</div>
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
            <div v-if="!customer.followUps?.length" style="padding:24px;text-align:center;color:var(--text-tertiary)">暂无跟进记录</div>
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
                  <div v-if="v.feedback" class="timeline-meta">反馈：{{ v.feedback }}</div>
                  <div v-if="v.nextStep" class="timeline-meta">下一步：{{ v.nextStep }}<template v-if="v.nextDate"> ({{ v.nextDate }})</template></div>
                  <div v-if="v.participants" class="timeline-meta">参与人：{{ v.participants }}</div>
                </div>
                <div style="display:flex;gap:4px;flex-shrink:0">
                  <button class="btn-ghost btn-sm" @click="openVisitModal(v)">✎</button>
                  <button class="btn-ghost btn-sm" style="color:var(--danger)" @click="handleDeleteVisit(v)">✕</button>
                </div>
              </div>
            </div>
            <div v-if="!visits.length" style="padding:24px;text-align:center;color:var(--text-tertiary)">暂无拜访记录</div>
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
            <button class="btn btn-outline btn-sm" @click="openTeamModal">+ 添加成员</button>
          </div>
          <div v-if="teamLoading" style="padding:24px;text-align:center;color:var(--text-tertiary)">加载中...</div>
          <template v-else>
            <div class="table-wrap" v-if="teamMembers.length">
              <table class="table">
                <thead>
                  <tr><th>姓名</th><th>角色</th><th>加入时间</th><th></th></tr>
                </thead>
                <tbody>
                  <tr v-for="m in teamMembers" :key="m.id">
                    <td>{{ m.userName || m.userId }}</td>
                    <td><span class="team-role-tag">{{ teamRoleLabel(m.role) }}</span></td>
                    <td>{{ m.joinedAt || m.createdAt || '-' }}</td>
                    <td style="text-align:right">
                      <button class="btn-ghost btn-sm" style="color:var(--danger)" @click="handleRemoveTeamMember(m)">移除</button>
                    </td>
                  </tr>
                </tbody>
              </table>
            </div>
            <div v-else style="padding:24px;text-align:center;color:var(--text-tertiary)">暂无团队成员</div>
          </template>
        </div>

        <!-- Chain Tab 决策链/关系图 -->
        <div v-if="tab === 'chain'">
          <!-- 联系人决策信息卡片 -->
          <div class="chain-section-title">联系人决策信息</div>
          <div class="contact-list">
            <div v-for="ct in customer.contacts" :key="ct.id" class="contact-card">
              <div class="avatar">{{ ct.name.charAt(0) }}</div>
              <div class="contact-info">
                <div class="contact-name">
                  {{ ct.name }}
                  <span v-if="ct.isPrimary" class="chain-primary-star" title="主联系人">★</span>
                  <span v-for="r in contactRolesOf(ct)" :key="r" :class="['role-badge', 'role-' + r]">{{ contactRoleLabel(r) }}</span>
                  <span :class="['chain-stance', 'chain-stance-' + (ct.stance || 'unknown')]">{{ stanceLabel(ct.stance) }}</span>
                </div>
                <div class="contact-role">
                  {{ ct.title || '-' }}<template v-if="ct.department"> · {{ ct.department }}</template>
                  · 关系深度：{{ depthLabel(ct.relationDepth) }}
                  <template v-if="ct.reportsTo"> · → 汇报给 {{ ct.reportsTo }}</template>
                  <template v-if="ct.successor"> · 接替人：{{ ct.successor }}</template>
                  <template v-if="ct.birthday"> · 🎂 {{ ct.birthday }}</template>
                </div>
                <div v-if="ct.status === 'left'" class="contact-status-left">已离职</div>
                <div v-else-if="ct.status === 'transferred'" class="contact-status-left">已调岗</div>
              </div>
              <div style="margin-left:auto">
                <button class="btn-ghost btn-sm" @click="openContactModal(ct)">✎</button>
              </div>
            </div>
            <div v-if="!customer.contacts?.length" style="padding:24px;text-align:center;color:var(--text-tertiary)">暂无联系人</div>
          </div>

          <!-- 决策链层级 -->
          <div class="chain-section-title">决策链（汇报层级）</div>
          <div class="chain-tree" v-if="chainRows.length">
            <div v-for="row in chainRows" :key="row.key" class="chain-row" :style="{ paddingLeft: row.depth * 20 + 12 + 'px' }">
              <span v-if="row.depth > 0" class="chain-arrow">↑</span>
              <span class="chain-name">{{ row.name }}</span>
              <span v-if="row.title" class="chain-title">{{ row.title }}</span>
              <span v-for="r in row.roles" :key="r" :class="['role-badge', 'role-' + r]">{{ contactRoleLabel(r) }}</span>
            </div>
          </div>
          <div v-else style="padding:16px;text-align:center;color:var(--text-tertiary)">暂无决策链数据</div>

          <!-- 关系图 -->
          <div class="chain-section-title">关系图</div>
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
            <div v-if="!customer.contactRelations?.length" style="padding:12px 0;color:var(--text-tertiary);font-size:13px">暂无关系记录</div>
          </div>
          <div class="chain-relation-add">
            <select class="form-input" v-model="relationForm.from">
              <option value="">选择联系人</option>
              <option v-for="ct in customer.contacts" :key="ct.id" :value="ct.name">{{ ct.name }}</option>
            </select>
            <select class="form-input" v-model="relationForm.type">
              <option value="superior">上下级</option>
              <option value="colleague">同事</option>
              <option value="opposed">对立</option>
              <option value="relative">亲属</option>
              <option value="subordinate">汇报</option>
            </select>
            <select class="form-input" v-model="relationForm.to">
              <option value="">选择联系人</option>
              <option v-for="ct in customer.contacts" :key="ct.id" :value="ct.name">{{ ct.name }}</option>
            </select>
            <input class="form-input" v-model="relationForm.note" placeholder="备注" style="flex:1" />
            <button class="btn btn-outline btn-sm" :disabled="!relationForm.from || !relationForm.to || savingRelations" @click="handleAddRelation">
              {{ savingRelations ? '...' : '+ 添加关系' }}
            </button>
          </div>
        </div>

        <!-- Org Tab 组织架构 -->
        <div v-if="tab === 'org'">
          <div style="display:flex;justify-content:flex-end;margin-bottom:var(--sp-3)">
            <button class="btn btn-outline btn-sm" @click="openDeptModal">+ 添加部门</button>
          </div>
          <div class="org-tree" v-if="orgRows.length">
            <div v-for="row in orgRows" :key="row.dept.id" class="org-row" :style="{ paddingLeft: row.depth * 20 + 12 + 'px' }">
              <span class="org-name">{{ row.dept.name }}</span>
              <span v-for="kc in (row.dept.keyContacts || [])" :key="kc" class="org-kc-chip">{{ kc }}</span>
              <button class="btn-ghost btn-sm" style="color:var(--danger);margin-left:auto" @click="handleDeleteDept(row.dept)">✕</button>
            </div>
          </div>
          <div v-else style="padding:24px;text-align:center;color:var(--text-tertiary)">暂无组织架构</div>
        </div>

        <!-- Insight Tab 业务洞察 -->
        <div v-if="tab === 'insight'">
          <template v-if="!insightEditing">
            <div style="display:flex;justify-content:flex-end;margin-bottom:var(--sp-3)">
              <button class="btn btn-outline btn-sm" @click="openInsightEdit">✎ 编辑</button>
            </div>
            <template v-if="hasInsight">
              <div class="insight-block">
                <div class="insight-label">业务模式</div>
                <div class="insight-text">{{ insight.businessModel || '-' }}</div>
              </div>
              <div class="insight-block">
                <div class="insight-label">痛点与挑战</div>
                <div class="insight-text">{{ insight.painPoints || '-' }}</div>
              </div>
              <div class="insight-block">
                <div class="insight-label">战略目标</div>
                <div class="insight-text">{{ insight.goals || '-' }}</div>
              </div>
              <div class="insight-block">
                <div class="insight-label">方案匹配度：{{ insight.matchScore || 0 }}%</div>
                <div class="insight-bar"><div class="insight-bar-fill" :style="{ width: (insight.matchScore || 0) + '%' }"></div></div>
              </div>
              <div class="insight-block" v-if="insight.note">
                <div class="insight-label">备注</div>
                <div class="insight-text">{{ insight.note }}</div>
              </div>
            </template>
            <div v-else style="padding:24px;text-align:center;color:var(--text-tertiary)">暂无业务洞察数据，点击"编辑"完善</div>
          </template>
          <template v-else>
            <div class="form-group">
              <label class="form-label">业务模式</label>
              <textarea class="form-input" v-model="insightForm.businessModel" rows="3" placeholder="客户的业务模式..."></textarea>
            </div>
            <div class="form-group">
              <label class="form-label">痛点与挑战</label>
              <textarea class="form-input" v-model="insightForm.painPoints" rows="3" placeholder="客户当前的痛点与挑战..."></textarea>
            </div>
            <div class="form-group">
              <label class="form-label">战略目标</label>
              <textarea class="form-input" v-model="insightForm.goals" rows="3" placeholder="客户的战略目标..."></textarea>
            </div>
            <div class="form-group">
              <label class="form-label">方案匹配度（0-100）</label>
              <div class="insight-match-row">
                <input class="form-input" type="number" min="0" max="100" v-model.number="insightForm.matchScore" style="width:100px" />
                <div class="insight-bar" style="flex:1"><div class="insight-bar-fill" :style="{ width: (insightForm.matchScore || 0) + '%' }"></div></div>
                <span style="font-size:12px;color:var(--text-secondary);min-width:36px">{{ insightForm.matchScore || 0 }}%</span>
              </div>
            </div>
            <div class="form-group">
              <label class="form-label">备注</label>
              <textarea class="form-input" v-model="insightForm.note" rows="2" placeholder="其他备注..."></textarea>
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
            <h3 style="margin:0">附件（{{ attachments.length }}）</h3>
            <label class="btn btn-primary btn-sm" v-perm="'customer:edit'" style="cursor:pointer">
              + 上传附件
              <input type="file" style="display:none" @change="uploadAttachment" :disabled="uploading" />
            </label>
          </div>
          <div v-if="uploading" style="padding:12px;color:var(--text-secondary)">上传中...</div>
          <div class="table-wrap">
            <table class="table">
              <thead><tr><th>文件名</th><th>分类</th><th>大小</th><th>上传人</th><th>时间</th><th></th></tr></thead>
              <tbody>
                <tr v-if="attachments.length === 0"><td colspan="6" style="text-align:center;padding:24px;color:var(--text-tertiary)">暂无附件</td></tr>
                <tr v-for="a in attachments" :key="a.id">
                  <td>{{ a.fileName }}</td>
                  <td><span class="badge badge-default">{{ { contract: '合同', qualification: '资质', screenshot: '截图', other: '其他' }[a.category] || a.category }}</span></td>
                  <td style="font-size:12px;">{{ fmtSize(a.fileSize) }}</td>
                  <td>{{ a.uploadedByName || '—' }}</td>
                  <td style="font-size:12px;">{{ (a.createdAt || '').replace('T', ' ').slice(0, 16) }}</td>
                  <td style="white-space:nowrap;">
                    <a class="table-link" :href="`/api/attachments/${a.id}/download`" target="_blank">下载</a>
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
                  <div style="font-weight:600;">EB/TB/UB 决策角色覆盖</div>
                  <div style="font-size:12px;color:var(--text-secondary)">已覆盖 {{ keyCoverage.coveredCount }}/{{ keyCoverage.totalRoles }} 类角色 · 关键联系人 {{ keyCoverage.keyContactCount }} 人</div>
                </div>
                <span v-if="keyCoverage.fullCoverage" class="badge badge-success" style="margin-left:auto">覆盖完整</span>
              </div>
              <div v-for="(info, role) in keyCoverage.roles" :key="role" style="margin-bottom:10px;">
                <div style="display:flex;align-items:center;gap:8px;">
                  <span class="badge" :class="info.covered ? 'badge-success' : 'badge-danger'">{{ role }}</span>
                  <span style="font-size:13px;">{{ { EB: '经济买家', TB: '技术买家', UB: '使用买家' }[role] }}</span>
                  <span v-if="!info.covered" style="font-size:12px;color:var(--danger,#ef4444)">未覆盖</span>
                </div>
                <div v-for="ct in info.contacts" :key="ct.id" style="font-size:13px;color:var(--text-secondary);margin-left:20px;">
                  {{ ct.name }}{{ ct.title ? ' · ' + ct.title : '' }}
                  <template v-if="ct.stance"> · 立场：{{ stanceLabel(ct.stance) }}</template>
                </div>
              </div>
              <div v-if="keyCoverage.suggestions?.length" style="border-top:1px solid var(--border);padding-top:10px;">
                <div v-for="(s, i) in keyCoverage.suggestions" :key="i" style="font-size:12px;color:var(--warning,#f59e0b)">💡 {{ s }}</div>
              </div>
            </div>
          </div>
          <div class="table-wrap">
            <table class="table">
              <thead><tr><th>联系人</th><th>角色标记</th><th>状态</th><th></th></tr></thead>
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
                  <td><span class="badge" :class="ct.status === 'left' ? 'badge-danger' : ct.status === 'transferred' ? 'badge-warning' : 'badge-success'">{{ { active: '在职', left: '离职', transferred: '转岗' }[ct.status || 'active'] }}</span></td>
                  <td style="font-size:12px;color:var(--text-secondary)">{{ ct.successor ? '接替人：' + ct.successor : '' }}</td>
                </tr>
              </tbody>
            </table>
          </div>
        </div>

        <!-- Change Logs Tab（#67-69） -->
        <div v-if="tab === 'changelogs'">
          <div class="table-wrap">
            <table class="table">
              <thead><tr><th>时间</th><th>联系人</th><th>变更类型</th><th>字段</th><th>新值</th><th>操作人</th></tr></thead>
              <tbody>
                <tr v-if="changeLogs.length === 0"><td colspan="6" style="text-align:center;padding:24px;color:var(--text-tertiary)">暂无变更记录</td></tr>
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
            <h3 style="margin:0">高层互访</h3>
            <button class="btn btn-primary btn-sm" v-perm="'customer:edit'" @click="openExecVisitEdit">+ 登记互访</button>
          </div>
          <div class="table-wrap" style="margin-bottom:var(--sp-5)">
            <table class="table">
              <thead><tr><th>日期</th><th>我方高管</th><th>对方高管</th><th>形式</th><th>目的</th><th>状态</th><th></th></tr></thead>
              <tbody>
                <tr v-if="execVisits.length === 0"><td colspan="7" style="text-align:center;padding:24px;color:var(--text-tertiary)">暂无高层互访记录</td></tr>
                <tr v-for="v in execVisits" :key="v.id">
                  <td style="white-space:nowrap;">{{ v.visitDate }}</td>
                  <td>{{ v.ourExecutive }}<div style="font-size:12px;color:var(--text-tertiary)">{{ v.ourExecutiveTitle }}</div></td>
                  <td>{{ v.theirExecutive }}<div style="font-size:12px;color:var(--text-tertiary)">{{ v.theirExecutiveTitle }}</div></td>
                  <td>{{ { visit: '拜访', reception: '接待', meal: '宴请', conference: '会议' }[v.visitType] || v.visitType }}</td>
                  <td style="max-width:200px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;" :title="v.purpose">{{ v.purpose || '—' }}</td>
                  <td><span class="badge" :class="v.status === 'done' ? 'badge-success' : v.status === 'cancelled' ? 'badge-default' : 'badge-info'">{{ { planned: '计划中', done: '已完成', cancelled: '已取消' }[v.status] }}</span></td>
                  <td>
                    <button v-if="v.status === 'planned'" class="btn-ghost btn-sm" v-perm="'customer:edit'" @click="completeVisit(v)">完成</button>
                    <button class="btn-ghost btn-sm" v-perm="'customer:edit'" @click="deleteVisit(v)">✕</button>
                  </td>
                </tr>
              </tbody>
            </table>
          </div>
          <div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:var(--sp-3)">
            <h3 style="margin:0">活动邀请</h3>
            <button class="btn btn-primary btn-sm" v-perm="'customer:edit'" @click="openInviteEdit">+ 发起邀请</button>
          </div>
          <div class="table-wrap">
            <table class="table">
              <thead><tr><th>活动</th><th>日期</th><th>联系人</th><th>类型</th><th>状态</th><th></th></tr></thead>
              <tbody>
                <tr v-if="invitations.length === 0"><td colspan="6" style="text-align:center;padding:24px;color:var(--text-tertiary)">暂无活动邀请</td></tr>
                <tr v-for="inv in invitations" :key="inv.id">
                  <td>{{ inv.eventName }}<div style="font-size:12px;color:var(--text-tertiary)">{{ inv.location }}</div></td>
                  <td style="white-space:nowrap;">{{ inv.eventDate }}</td>
                  <td>{{ inv.contactName || '—' }}</td>
                  <td>{{ { salon: '沙龙', conference: '大会', exhibition: '展会', dinner: '晚宴', online: '线上' }[inv.eventType] || inv.eventType }}</td>
                  <td><span class="badge" :class="inviteBadge(inv.status)">{{ inviteLabel(inv.status) }}</span></td>
                  <td style="white-space:nowrap;">
                    <button v-if="inv.status === 'invited'" class="btn-ghost btn-sm" v-perm="'customer:edit'" @click="updateInvite(inv, 'confirmed')">确认</button>
                    <button v-if="inv.status === 'confirmed'" class="btn-ghost btn-sm" v-perm="'customer:edit'" @click="updateInvite(inv, 'attended')">已出席</button>
                    <button v-if="inv.status === 'invited' || inv.status === 'confirmed'" class="btn-ghost btn-sm" v-perm="'customer:edit'" @click="updateInvite(inv, 'declined')">婉拒</button>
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
          <div class="card-header"><h3>续约机会</h3></div>
          <div class="card-body">
            <div class="table-wrap">
              <table class="table">
                <thead><tr><th>编号</th><th>标题</th><th>到期日</th><th>金额</th><th>赢率</th><th>状态</th></tr></thead>
                <tbody>
                  <tr v-for="r in customerRenewals" :key="r.id">
                    <td style="font-family:var(--font-mono);font-size:12px">{{ r.renewalNumber }}</td>
                    <td>{{ r.title }}</td>
                    <td>{{ r.expiryDate || '-' }}</td>
                    <td style="font-weight:600">¥{{ (r.proposedAmount || r.currentAmount || 0).toLocaleString() }}</td>
                    <td><span class="badge" :class="(r.winProbability||0) >= 70 ? 'badge-success' : (r.winProbability||0) >= 40 ? 'badge-warning' : 'badge-danger'">{{ r.winProbability || 0 }}%</span></td>
                    <td><span class="badge" :class="{ identified: 'badge-default', contacted: 'badge-info', quoted: 'badge-warning', negotiating: 'badge-warning', won: 'badge-success', lost: 'badge-danger' }[r.status] || 'badge-default'">{{ { identified: '已识别', contacted: '沟通中', quoted: '已报价', negotiating: '谈判中', won: '赢单', lost: '丢单' }[r.status] || r.status }}</span></td>
                  </tr>
                  <tr v-if="!customerRenewals.length"><td colspan="6" style="text-align:center;color:var(--text-tertiary)">暂无续约机会</td></tr>
                </tbody>
              </table>
            </div>
          </div>
        </div>
      </div>

      <!-- Expansion Tab -->
      <div v-if="tab === 'expansion'">
        <div class="card">
          <div class="card-header"><h3>增购与扩展</h3></div>
          <div class="card-body">
            <div class="table-wrap">
              <table class="table">
                <thead><tr><th>类型</th><th>标题/产品</th><th>预估金额</th><th>赢率</th><th>状态</th></tr></thead>
                <tbody>
                  <tr v-for="u in customerUpsells" :key="u.id">
                    <td><span class="badge badge-info">增购</span></td>
                    <td>{{ u.title || '-' }}</td>
                    <td style="font-weight:600">¥{{ (u.estimatedAmount || 0).toLocaleString() }}</td>
                    <td>{{ u.probability || 0 }}%</td>
                    <td><span class="badge" :class="{ identified: 'badge-default', contacted: 'badge-info', won: 'badge-success', lost: 'badge-danger' }[u.status] || 'badge-default'">{{ { identified: '已识别', contacted: '沟通中', won: '赢单', lost: '丢单' }[u.status] || u.status }}</span></td>
                  </tr>
                  <tr v-for="c in customerCrossSells" :key="c.id">
                    <td><span class="badge badge-warning">交叉</span></td>
                    <td>{{ c.title || c.productLine || '-' }}</td>
                    <td style="font-weight:600">¥{{ (c.estimatedAmount || 0).toLocaleString() }}</td>
                    <td>{{ c.probability || 0 }}%</td>
                    <td><span class="badge" :class="{ identified: 'badge-default', contacted: 'badge-info', won: 'badge-success', lost: 'badge-danger' }[c.status] || 'badge-default'">{{ { identified: '已识别', contacted: '沟通中', won: '赢单', lost: '丢单' }[c.status] || c.status }}</span></td>
                  </tr>
                  <tr v-for="e in customerExpansions" :key="e.id">
                    <td><span class="badge">{{ { upsell: '增购', cross_sell: '交叉', expansion: '扩展', upgrade: '升级', new_unit: '新单元' }[e.expansionType] || e.expansionType }}</span></td>
                    <td>{{ e.targetEntity || e.description || '-' }}</td>
                    <td style="font-weight:600">¥{{ (e.estimatedValue || 0).toLocaleString() }}</td>
                    <td>-</td>
                    <td><span class="badge" :class="{ identified: 'badge-default', contacted: 'badge-info', won: 'badge-success', lost: 'badge-danger' }[e.status] || 'badge-default'">{{ e.status || '-' }}</span></td>
                  </tr>
                  <tr v-if="!customerUpsells.length && !customerCrossSells.length && !customerExpansions.length"><td colspan="5" style="text-align:center;color:var(--text-tertiary)">暂无增购/扩展记录</td></tr>
                </tbody>
              </table>
            </div>
          </div>
        </div>
      </div>

      <!-- Retention Tab -->
      <div v-if="tab === 'retention'">
        <div class="card">
          <div class="card-header"><h3>挽留计划</h3></div>
          <div class="card-body">
            <div class="table-wrap">
              <table class="table">
                <thead><tr><th>计划名称</th><th>流失信号</th><th>状态</th><th>开始日期</th><th>效果</th></tr></thead>
                <tbody>
                  <tr v-for="rp in customerRetentionPlans" :key="rp.id">
                    <td>{{ rp.planName }}</td>
                    <td style="font-size:12px;max-width:200px;overflow:hidden;text-overflow:ellipsis">{{ rp.churnSignal || '-' }}</td>
                    <td><span class="badge" :class="{ open: 'badge-info', in_progress: 'badge-warning', won_back: 'badge-success', cancelled: 'badge-default' }[rp.status] || 'badge-default'">{{ { open: '进行中', in_progress: '执行中', won_back: '已挽回', cancelled: '已取消' }[rp.status] || rp.status }}</span></td>
                    <td>{{ rp.startDate || '-' }}</td>
                    <td style="font-size:12px">{{ rp.effect || '-' }}</td>
                  </tr>
                  <tr v-if="!customerRetentionPlans.length"><td colspan="5" style="text-align:center;color:var(--text-tertiary)">暂无挽留计划</td></tr>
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
            <h3>{{ editingContact ? '编辑联系人' : '新建联系人' }}</h3>
            <button class="btn-ghost btn-icon" @click="showContactModal = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="form-row">
              <div class="form-group">
                <label class="form-label form-required">姓名</label>
                <input class="form-input" v-model="contactForm.name" placeholder="联系人姓名" />
              </div>
              <div class="form-group">
                <label class="form-label">身份角色</label>
                <select class="form-input" v-model="contactForm.role">
                  <option value="">未指定</option>
                  <option value="EB">EB (决策者)</option>
                  <option value="TB">TB (技术把关)</option>
                  <option value="UB">UB (使用者)</option>
                  <option value="influencer">影响者</option>
                  <option value="gatekeeper">守门人</option>
                  <option value="coach">内线Coach</option>
                </select>
              </div>
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">职位</label>
                <input class="form-input" v-model="contactForm.title" placeholder="职位" />
              </div>
              <div class="form-group">
                <label class="form-label">部门</label>
                <input class="form-input" v-model="contactForm.department" placeholder="部门" />
              </div>
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">电话</label>
                <input class="form-input" v-model="contactForm.phone" placeholder="电话" />
              </div>
              <div class="form-group">
                <label class="form-label">微信</label>
                <input class="form-input" v-model="contactForm.wechat" placeholder="微信号" />
              </div>
            </div>
            <div class="form-group">
              <label class="form-label">邮箱</label>
              <input class="form-input" v-model="contactForm.email" placeholder="email@example.com" />
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">状态</label>
                <select class="form-input" v-model="contactForm.status">
                  <option value="active">在职</option>
                  <option value="left">已离职</option>
                  <option value="transferred">已转岗</option>
                </select>
              </div>
              <div class="form-group" style="display:flex;align-items:center;padding-top:24px">
                <label style="display:flex;align-items:center;gap:6px;cursor:pointer">
                  <input type="checkbox" v-model="contactForm.isKeyContact" />
                  <span style="font-size:13px">关键联系人</span>
                </label>
              </div>
            </div>
            <div class="form-group">
              <label class="form-label">决策角色（多选）</label>
              <div class="chain-role-checks">
                <label v-for="r in contactRoleOptions" :key="r.key" class="chain-role-check">
                  <input type="checkbox" :value="r.key" v-model="contactForm.roles" />
                  <span>{{ r.label }}</span>
                </label>
              </div>
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">立场</label>
                <select class="form-input" v-model="contactForm.stance">
                  <option value="support">支持</option>
                  <option value="neutral">中立</option>
                  <option value="oppose">反对</option>
                  <option value="unknown">未知</option>
                </select>
              </div>
              <div class="form-group">
                <label class="form-label">关系深度</label>
                <select class="form-input" v-model="contactForm.relationDepth">
                  <option value="strong">强</option>
                  <option value="medium">中</option>
                  <option value="weak">弱</option>
                  <option value="none">无</option>
                  <option value="opposed">对立</option>
                </select>
              </div>
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">生日</label>
                <input class="form-input" type="date" v-model="contactForm.birthday" />
              </div>
              <div class="form-group">
                <label class="form-label">汇报对象</label>
                <input class="form-input" v-model="contactForm.reportsTo" placeholder="汇报对象姓名" />
              </div>
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">接替人</label>
                <input class="form-input" v-model="contactForm.successor" placeholder="接替人姓名" />
              </div>
              <div class="form-group" style="display:flex;align-items:center;padding-top:24px">
                <label style="display:flex;align-items:center;gap:6px;cursor:pointer">
                  <input type="checkbox" v-model="contactForm.isPrimary" />
                  <span style="font-size:13px">主联系人 ★</span>
                </label>
              </div>
            </div>
            <div class="form-group">
              <label class="form-label">备注</label>
              <textarea class="form-input" v-model="contactForm.notes" rows="2" placeholder="备注信息..."></textarea>
            </div>
            <div class="form-group">
              <label class="form-label">{{ $t('contact.preferences') }} <span style="font-size:11px;color:var(--text-tertiary)">(JSON)</span></label>
              <textarea class="form-input" v-model="contactForm.preferences" rows="2" placeholder='{"commMethod":"微信","commTime":"工作日","focus":"技术","taboo":"价格"}' style="font-family:monospace;font-size:12px"></textarea>
            </div>
            <!-- Interactions -->
            <div v-if="editingContact" style="margin-top:4px">
              <label class="form-label">{{ $t('contact.interactions') }}</label>
              <div v-for="(ix, i) in contactForm.interactions" :key="i" class="interact-row">
                <span class="interact-date">{{ ix.date }}</span>
                <span class="interact-type">{{ ix.type }}</span>
                <span class="interact-content">{{ ix.content }}</span>
                <button class="btn-ghost btn-sm" style="color:var(--danger)" @click="contactForm.interactions.splice(i, 1)">✕</button>
              </div>
              <div class="interact-add" v-if="editingContact">
                <input class="form-input" type="date" v-model="newInteraction.date" style="width:120px;font-size:12px" />
                <select class="form-input" v-model="newInteraction.type" style="width:80px;font-size:12px">
                  <option value="call">电话</option>
                  <option value="email">邮件</option>
                  <option value="wechat">微信</option>
                  <option value="meeting">会议</option>
                </select>
                <input class="form-input" v-model="newInteraction.content" placeholder="互动内容" style="flex:1;font-size:12px" @keyup.enter="addInteraction" />
                <button class="btn btn-outline btn-sm" @click="addInteraction" :disabled="!newInteraction.content">+</button>
              </div>
            </div>
            <div v-else style="margin-top:4px;font-size:12px;color:var(--text-tertiary)">互动记录可在保存后添加</div>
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
            <h3>{{ editingFollowUp ? '编辑跟进记录' : '新建跟进记录' }}</h3>
            <button class="btn-ghost btn-icon" @click="showFollowUpModal = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="form-row">
              <div class="form-group">
                <label class="form-label form-required">日期</label>
                <input class="form-input" type="date" v-model="followUpForm.date" />
              </div>
              <div class="form-group">
                <label class="form-label form-required">类型</label>
                <select class="form-select" v-model="followUpForm.type">
                  <option value="meeting">会议</option>
                  <option value="call">电话</option>
                  <option value="email">邮件</option>
                  <option value="demo">演示</option>
                  <option value="visit">拜访</option>
                  <option value="other">其他</option>
                </select>
              </div>
            </div>
            <div class="form-group">
              <label class="form-label form-required">内容</label>
              <textarea class="form-input" v-model="followUpForm.content" rows="4" placeholder="跟进内容..."></textarea>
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
            <h3>{{ editingVisit ? '编辑拜访记录' : '新建拜访记录' }}</h3>
            <button class="btn-ghost btn-icon" @click="showVisitModal = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="form-row">
              <div class="form-group">
                <label class="form-label form-required">日期</label>
                <input class="form-input" type="date" v-model="visitForm.date" />
              </div>
              <div class="form-group">
                <label class="form-label">类型</label>
                <select class="form-input" v-model="visitForm.type">
                  <option value="visit">拜访</option>
                  <option value="meeting">会议</option>
                  <option value="call">电话</option>
                  <option value="demo">演示</option>
                </select>
              </div>
            </div>
            <div class="form-group">
              <label class="form-label form-required">拜访目的</label>
              <input class="form-input" v-model="visitForm.purpose" placeholder="如：需求沟通、方案汇报..." />
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">地点</label>
                <input class="form-input" v-model="visitForm.location" placeholder="拜访地点" />
              </div>
              <div class="form-group">
                <label class="form-label">参与人</label>
                <input class="form-input" v-model="visitForm.participants" placeholder="逗号分隔" />
              </div>
            </div>
            <div class="form-group">
              <label class="form-label form-required">内容记录</label>
              <textarea class="form-input" v-model="visitForm.content" rows="3" placeholder="讨论内容..."></textarea>
            </div>
            <div class="form-group">
              <label class="form-label">客户反馈</label>
              <textarea class="form-input" v-model="visitForm.feedback" rows="2" placeholder="客户反馈..."></textarea>
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">下一步计划</label>
                <input class="form-input" v-model="visitForm.nextStep" placeholder="下一步计划" />
              </div>
              <div class="form-group">
                <label class="form-label">下次日期</label>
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
            <h3>添加成员</h3>
            <button class="btn-ghost btn-icon" @click="showTeamModal = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="form-group">
              <label class="form-label form-required">成员</label>
              <select class="form-input" v-model="teamForm.userId">
                <option value="">选择用户</option>
                <option v-for="u in userOptions" :key="u.id" :value="u.id">{{ u.name || u.username }}</option>
              </select>
            </div>
            <div class="form-group">
              <label class="form-label form-required">角色</label>
              <select class="form-input" v-model="teamForm.role">
                <option value="sales">销售</option>
                <option value="presales">售前</option>
                <option value="delivery">交付</option>
                <option value="customer_success">客户成功</option>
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
            <h3>添加部门</h3>
            <button class="btn-ghost btn-icon" @click="showDeptModal = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="form-group">
              <label class="form-label form-required">部门名称</label>
              <input class="form-input" v-model="deptForm.name" placeholder="部门名称" />
            </div>
            <div class="form-group">
              <label class="form-label">上级部门</label>
              <select class="form-input" v-model="deptForm.parentId">
                <option value="">无（顶级部门）</option>
                <option v-for="d in (customer.departments || [])" :key="d.id" :value="d.id">{{ d.name }}</option>
              </select>
            </div>
            <div class="form-group">
              <label class="form-label">关键联系人</label>
              <input class="form-input" v-model="deptForm.keyContacts" placeholder="逗号分隔，如：张三, 李四" />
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
          <div class="modal-header"><h3>登记高层互访</h3><button class="btn-ghost btn-icon" @click="showExecVisitModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-row">
              <div class="form-group"><label class="form-label">日期 *</label><input class="form-input" type="date" v-model="execVisitForm.visitDate" /></div>
              <div class="form-group">
                <label class="form-label">形式</label>
                <select class="form-input" v-model="execVisitForm.visitType">
                  <option value="visit">拜访客户</option><option value="reception">客户来访接待</option><option value="meal">宴请</option><option value="conference">会议</option>
                </select>
              </div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">我方高管</label><input class="form-input" v-model="execVisitForm.ourExecutive" /></div>
              <div class="form-group"><label class="form-label">我方职务</label><input class="form-input" v-model="execVisitForm.ourExecutiveTitle" /></div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">对方高管</label><input class="form-input" v-model="execVisitForm.theirExecutive" /></div>
              <div class="form-group"><label class="form-label">对方职务</label><input class="form-input" v-model="execVisitForm.theirExecutiveTitle" /></div>
            </div>
            <div class="form-group"><label class="form-label">目的</label><input class="form-input" v-model="execVisitForm.purpose" /></div>
            <div class="form-group"><label class="form-label">成果/纪要</label><textarea class="form-input" rows="2" v-model="execVisitForm.outcome"></textarea></div>
            <div class="form-group"><label class="form-label">后续动作</label><input class="form-input" v-model="execVisitForm.followAction" /></div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showExecVisitModal = false">取消</button>
            <button class="btn btn-primary" @click="saveVisit" :disabled="!execVisitForm.visitDate">保存</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 活动邀请弹窗（#75） -->
    <Teleport to="body">
      <div v-if="showInviteModal" class="modal-overlay" @click.self="showInviteModal = false">
        <div class="modal" style="width:540px;">
          <div class="modal-header"><h3>发起活动邀请</h3><button class="btn-ghost btn-icon" @click="showInviteModal = false">✕</button></div>
          <div class="modal-body">
            <div class="form-row">
              <div class="form-group"><label class="form-label">活动名称 *</label><input class="form-input" v-model="inviteForm.eventName" /></div>
              <div class="form-group">
                <label class="form-label">类型</label>
                <select class="form-input" v-model="inviteForm.eventType">
                  <option value="salon">沙龙</option><option value="conference">大会</option><option value="exhibition">展会</option><option value="dinner">晚宴</option><option value="online">线上活动</option>
                </select>
              </div>
            </div>
            <div class="form-row">
              <div class="form-group"><label class="form-label">活动日期</label><input class="form-input" type="date" v-model="inviteForm.eventDate" /></div>
              <div class="form-group">
                <label class="form-label">邀请联系人</label>
                <select class="form-input" v-model="inviteForm.contactId">
                  <option value="">未指定</option>
                  <option v-for="ct in customer.contacts || []" :key="ct.id" :value="ct.id">{{ ct.name }}{{ ct.title ? '（' + ct.title + '）' : '' }}</option>
                </select>
              </div>
            </div>
            <div class="form-group"><label class="form-label">地点</label><input class="form-input" v-model="inviteForm.location" /></div>
            <div class="form-group"><label class="form-label">备注</label><input class="form-input" v-model="inviteForm.remark" /></div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showInviteModal = false">取消</button>
            <button class="btn btn-primary" @click="saveInvite" :disabled="!inviteForm.eventName">保存</button>
          </div>
        </div>
      </div>
    </Teleport>
    <!-- 档案完善度明细弹窗（#59） -->
    <Teleport to="body">
      <div v-if="showCompleteness" class="modal-overlay" @click.self="showCompleteness = false">
        <div class="modal" style="width:480px;">
          <div class="modal-header"><h3>档案完善度明细 — {{ completenessData?.score || 0 }}%</h3><button class="btn-ghost btn-icon" @click="showCompleteness = false">✕</button></div>
          <div class="modal-body">
            <div v-if="completenessData" style="display:flex;flex-wrap:wrap;gap:8px;">
              <span v-for="it in completenessData.items" :key="it.field" class="badge" :class="it.filled ? 'badge-success' : 'badge-default'">
                {{ it.label }}{{ it.filled ? ' ✓' : '' }}
              </span>
            </div>
            <div v-if="completenessData?.missing?.length" style="margin-top:12px;font-size:13px;color:var(--text-secondary)">
              待完善：{{ completenessData.missing.join('、') }}
            </div>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
  <div v-else class="page-view" style="text-align:center;padding:80px">
    <p style="color:var(--text-tertiary)">Loading...</p>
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
  const t = customer.value?.tier
  if (t === 'strategic') return 'badge-danger'
  if (t === 'key') return 'badge-warning'
  if (t === 'normal') return 'badge-info'
  return 'badge-neutral'
})

function tierLabel(t) {
  const map = { strategic: '战略', key: '重点', normal: '普通', small: '小微' }
  return map[t] || t
}

function typeLabel(type) {
  const map = { enterprise: '企业', partner: '合作伙伴', normal: '普通' }
  return map[type] || type
}

function lifecycleLabel(s) {
  const map = { new: '新客户', growth: '成长期', mature: '成熟期', decline: '衰退期', lost: '已流失' }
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

const stageLabels = {
  discovery: '发现', qualification: '确认', proposal: '方案',
  negotiation: '谈判', closed_won: '赢单', closed_lost: '输单'
}
function stageLabel(s) { return stageLabels[s] || s }

const followUpTypeLabels = { meeting: '会议', call: '电话', email: '邮件', demo: '演示', visit: '拜访', other: '其他' }
function followUpTypeLabel(t) { return followUpTypeLabels[t] || t }

// ── Contact Coverage & Preferences ──
const roleCoverage = [
  { key: 'EB', label: '决策者' },
  { key: 'TB', label: '技术把关' },
  { key: 'UB', label: '使用者' },
  { key: 'influencer', label: '影响者' },
  { key: 'coach', label: '内线' },
]
const coveredRoles = computed(() => {
  if (!customer.value?.contacts) return []
  return [...new Set(customer.value.contacts.flatMap(c => contactRolesOf(c)))]
})
function roleLabel(role) {
  const r = roleCoverage.find(r => r.key === role)
  return r ? r.label : role
}

// ── 决策链/关系图：联系人决策角色、立场、关系深度 ──
const contactRoleOptions = [
  { key: 'EB', label: 'EB决策者' },
  { key: 'TB', label: 'TB技术决策者' },
  { key: 'UB', label: 'UB使用决策者' },
  { key: 'influencer', label: '影响者' },
  { key: 'gatekeeper', label: '把关者' },
  { key: 'coach', label: '教练' },
]
function contactRoleLabel(role) {
  const r = contactRoleOptions.find(o => o.key === role)
  return r ? r.label : role
}
// 展示优先用 roles 数组，回退旧单值 role
function contactRolesOf(ct) {
  if (ct.roles?.length) return ct.roles
  return ct.role ? [ct.role] : []
}
const stanceLabels = { support: '支持', neutral: '中立', oppose: '反对', unknown: '未知' }
function stanceLabel(s) { return stanceLabels[s] || stanceLabels.unknown }
const depthLabels = { strong: '强', medium: '中', weak: '弱', none: '无', opposed: '对立' }
function depthLabel(d) { return d ? (depthLabels[d] || d) : '未知' }
const relationTypeLabels = { superior: '上下级', colleague: '同事', opposed: '对立', relative: '亲属', subordinate: '汇报' }
function relationTypeLabel(t) { return relationTypeLabels[t] || t }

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
    toast.success('关系已添加')
    Object.assign(relationForm, { from: '', to: '', type: 'superior', note: '' })
  } catch (e) {
    toast.error(e.response?.data?.message || '保存失败')
  } finally {
    savingRelations.value = false
  }
}
async function handleRemoveRelation(idx) {
  if (!confirm('确定删除该关系？')) return
  savingRelations.value = true
  try {
    const next = (customer.value.contactRelations || []).filter((_, i) => i !== idx)
    await dataStore.updateCustomer(route.params.id, { contactRelations: next })
    toast.success('关系已删除')
  } catch (e) {
    toast.error(e.response?.data?.message || '删除失败')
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
const teamRoleLabels = { sales: '销售', presales: '售前', delivery: '交付', customer_success: '客户成功' }
function teamRoleLabel(r) { return teamRoleLabels[r] || r }

async function switchToTeam() {
  tab.value = 'team'
  await loadTeam()
}
async function loadTeam() {
  teamLoading.value = true
  try {
    teamMembers.value = (await dataStore.fetchCustomerTeam(route.params.id)) || []
  } catch (e) {
    toast.error('加载客户团队失败')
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
    toast.success('成员已添加')
    showTeamModal.value = false
    await loadTeam()
  } catch (e) {
    toast.error(e.response?.data?.message || '添加失败')
  } finally {
    teamSubmitting.value = false
  }
}
async function handleRemoveTeamMember(m) {
  if (!confirm(`确定将「${m.userName || m.userId}」移出客户团队？`)) return
  try {
    await dataStore.removeCustomerTeamMember(route.params.id, m.id)
    toast.success('已移除')
    await loadTeam()
  } catch (e) {
    toast.error(e.response?.data?.message || '移除失败')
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
    toast.success('部门已添加')
    showDeptModal.value = false
  } catch (e) {
    toast.error(e.response?.data?.message || '保存失败')
  } finally {
    savingDepts.value = false
  }
}
async function handleDeleteDept(dept) {
  if (!confirm(`确定删除部门「${dept.name}」？其下级部门将一并删除。`)) return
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
    toast.success('部门已删除')
  } catch (e) {
    toast.error(e.response?.data?.message || '删除失败')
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
    toast.success('业务洞察已保存')
    insightEditing.value = false
  } catch (e) {
    toast.error(e.response?.data?.message || '保存失败')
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
    try { await dataStore.fetchAll() } catch (e) { toast.error('加载失败') }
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
    if (!dedupResults.value.length) toast.success('未发现重复客户')
  } catch (e) {
    toast.error('查重失败')
  }
}

async function handleMerge(sourceId) {
  if (!confirm('确定将选中客户合并到当前客户？合并后选中客户的联系人和标签将转移到当前客户。')) return
  try {
    await dataStore.mergeCustomers(sourceId, customer.value.id)
    toast.success('合并成功')
    dedupResults.value = []
  } catch (e) {
    toast.error(e.response?.data?.message || '合并失败')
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
      toast.success('更新成功')
    } else {
      contacts.push({ ...payload, id: 'ct-' + Date.now(), createdAt: new Date().toISOString().slice(0, 10) })
      toast.success('创建成功')
    }
    await dataStore.updateCustomer(cid, { contacts })
    showContactModal.value = false
  } catch (e) {
    toast.error(e.response?.data?.message || '操作失败')
  } finally {
    submittingContact.value = false
  }
}

async function handleDeleteContact(ct) {
  if (!confirm(`确定删除联系人「${ct.name}」？`)) return
  try {
    await dataStore.deleteContact(route.params.id, ct.id)
    toast.success('删除成功')
  } catch (e) {
    toast.error('删除失败')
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
      toast.success('更新成功')
    } else {
      await dataStore.createFollowUp(cid, { ...followUpForm })
      toast.success('创建成功')
    }
    showFollowUpModal.value = false
  } catch (e) {
    toast.error(e.response?.data?.message || '操作失败')
  } finally {
    submittingFollowUp.value = false
  }
}

async function handleDeleteFollowUp(fu) {
  if (!confirm(`确定删除该跟进记录？`)) return
  try {
    await dataStore.deleteFollowUp(route.params.id, fu.id)
    toast.success('删除成功')
  } catch (e) {
    toast.error('删除失败')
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
    toast.error('加载拜访记录失败')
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
      toast.success('更新成功')
    } else {
      await dataStore.createVisit(cid, payload)
      toast.success('创建成功')
    }
    showVisitModal.value = false
    await switchToVisits()
  } catch (e) {
    toast.error(e.response?.data?.message || '操作失败')
  } finally {
    submittingVisit.value = false
  }
}

async function handleDeleteVisit(v) {
  if (!confirm(`确定删除该拜访记录？`)) return
  try {
    await dataStore.deleteVisit(route.params.id, v.id)
    toast.success('删除成功')
    await switchToVisits()
  } catch (e) {
    toast.error('删除失败')
  }
}

const visitTypeLabels = { visit: '拜访', meeting: '会议', call: '电话', demo: '演示' }
function visitTypeLabel(t) { return visitTypeLabels[t] || t }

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
  } catch (e) { toast.error('加载附件失败') }
}
async function uploadAttachment(ev) {
  const file = ev.target.files?.[0]
  ev.target.value = ''
  if (!file) return
  const category = prompt('附件分类（contract=合同 / qualification=资质 / screenshot=截图 / other=其他）', 'other') || 'other'
  uploading.value = true
  try {
    const fd = new FormData()
    fd.append('file', file)
    fd.append('resourceType', 'customer')
    fd.append('resourceId', route.params.id)
    fd.append('category', category)
    await api.post('/attachments/upload', fd)
    toast.success('上传成功')
    await loadAttachments()
  } catch (e) { toast.error(e.response?.data?.message || '上传失败') } finally { uploading.value = false }
}
async function deleteAttachment(a) {
  if (!confirm(`确认删除附件「${a.fileName}」？`)) return
  try { await api.delete(`/attachments/${a.id}`); toast.success('已删除'); await loadAttachments() }
  catch (e) { toast.error('删除失败') }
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
  } catch (e) { toast.error('加载关键人覆盖失败') }
}
async function toggleRole(ct, role) {
  try {
    await api.post(`/customers/${route.params.id}/contacts/${ct.id}/toggle-role`, { role })
    await loadKeyContacts()
  } catch (e) { toast.error('操作失败') }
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
  } catch (e) { toast.error('加载完善度失败') }
}

const changeTypeLabel = (t) => ({ created: '新增', updated: '更新', deleted: '删除', status_changed: '状态变更', role_changed: '角色变更', successor_set: '设置接替人' }[t] || t)
const changeTypeBadge = (t) => ({ created: 'badge-success', deleted: 'badge-danger', status_changed: 'badge-warning', successor_set: 'badge-warning', role_changed: 'badge-info' }[t] || 'badge-default')
async function loadChangeLogs() {
  try {
    const res = await api.get(`/customers/${route.params.id}/contact-change-logs`)
    changeLogs.value = res.data?.data || []
  } catch (e) { toast.error('加载变更日志失败') }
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
  } catch (e) { toast.error('加载互访/邀请失败') }
}
function openExecVisitEdit() {
  Object.assign(execVisitForm, { visitDate: '', visitType: 'visit', ourExecutive: '', ourExecutiveTitle: '', theirExecutive: '', theirExecutiveTitle: '', purpose: '', outcome: '', followAction: '' })
  showExecVisitModal.value = true
}
async function saveVisit() {
  try {
    await api.post('/executive-visits', { customerId: route.params.id, ...execVisitForm })
    toast.success('互访已登记')
    showExecVisitModal.value = false
    await loadExecVisits()
  } catch (e) { toast.error(e.response?.data?.message || '保存失败') }
}
async function completeVisit(v) {
  const outcome = prompt('成果/纪要', v.outcome || '')
  if (outcome === null) return
  try { await api.put(`/executive-visits/${v.id}`, { status: 'done', outcome }); await loadExecVisits() }
  catch (e) { toast.error('操作失败') }
}
async function deleteVisit(v) {
  if (!confirm('确认删除该互访记录？')) return
  try { await api.delete(`/executive-visits/${v.id}`); toast.success('已删除'); await loadExecVisits() }
  catch (e) { toast.error('删除失败') }
}

// ── 活动邀请（#75） ──
const invitations = ref([])
const showInviteModal = ref(false)
const inviteForm = reactive({ eventName: '', eventType: 'salon', eventDate: '', contactId: '', location: '', remark: '' })
const inviteLabel = (s) => ({ invited: '已邀请', confirmed: '已确认', attended: '已出席', declined: '婉拒', cancelled: '已取消' }[s] || s)
const inviteBadge = (s) => ({ invited: 'badge-info', confirmed: 'badge-warning', attended: 'badge-success', declined: 'badge-default', cancelled: 'badge-danger' }[s] || 'badge-default')
function openInviteEdit() {
  Object.assign(inviteForm, { eventName: '', eventType: 'salon', eventDate: '', contactId: '', location: '', remark: '' })
  showInviteModal.value = true
}
async function saveInvite() {
  try {
    const ct = (customer.value?.contacts || []).find((x) => x.id === inviteForm.contactId)
    await api.post('/event-invitations', { customerId: route.params.id, contactName: ct?.name || '', ...inviteForm })
    toast.success('邀请已发起')
    showInviteModal.value = false
    await loadExecVisits()
  } catch (e) { toast.error(e.response?.data?.message || '保存失败') }
}
async function updateInvite(inv, status) {
  try { await api.put(`/event-invitations/${inv.id}`, { status }); await loadExecVisits() }
  catch (e) { toast.error('操作失败') }
}
async function deleteInvite(inv) {
  if (!confirm('确认删除该邀请？')) return
  try { await api.delete(`/event-invitations/${inv.id}`); toast.success('已删除'); await loadExecVisits() }
  catch (e) { toast.error('删除失败') }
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
    toast.success('AI 流失预测完成')
  } catch (e) { toast.error('AI 流失预测失败') }
  finally { aiChurnLoading.value = false }
}
async function handleAIPredictCLV() {
  aiClvLoading.value = true
  try {
    aiClvResult.value = await dataStore.aiPredictCLV(route.params.id)
    toast.success('AI 价值预测完成')
  } catch (e) { toast.error('AI 价值预测失败') }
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
