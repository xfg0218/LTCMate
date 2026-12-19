<template>
  <div class="page-view">
    <!-- 一级 Tab 切换 -->
    <div class="ctabs">
      <button class="ctab-item" :class="{ active: viewTab === 'list' }" @click="viewTab = 'list'">{{ $t('customer.ui.list') }}</button>
      <button class="ctab-item" :class="{ active: viewTab === 'segments' }" @click="switchToSegments()">{{ $t('customer.ui.segments') }}</button>
      <button class="ctab-item" :class="{ active: viewTab === 'churn' }" @click="switchToChurn()">{{ $t('customer.ui.churnAlerts') }}</button>
      <button class="ctab-item" :class="{ active: viewTab === 'ranking' }" @click="switchToRanking()">{{ $t('customer.ui.valueRanking') }}</button>
    </div>

    <template v-if="viewTab === 'list'">
    <div class="page-header">
      <div>
        <h1 class="page-title">{{ $t('customer.title') }}</h1>
        <p class="page-subtitle">{{ $t('customer.subtitle') }}</p>
      </div>
      <div class="page-actions">
        <button class="btn btn-outline" @click="handleExportCustomers" v-perm="'customer:view'" :title="$t('customer.ui.exportCsv')">⬇ {{ $t('common.export') }}</button>
        <button class="btn btn-outline" @click="showImportModal = true" v-perm="'customer:edit'" :title="$t('customer.ui.importCsv')">⬆ {{ $t('common.import') }}</button>
        <button class="btn btn-outline" @click="showDedup = !showDedup" :title="$t('customer.checkDuplicate')">⊞ {{ $t('customer.checkDuplicate') }}</button>
        <button class="btn btn-primary" v-perm="'customer:edit'" @click="openCreate">+ {{ $t('customer.create') }}</button>
      </div>
    </div>

    <!-- Dedup Panel -->
    <div v-if="showDedup" class="dedup-panel card" style="margin-bottom:var(--sp-4)">
      <div class="card-body" style="display:flex;align-items:center;gap:var(--sp-3)">
        <span style="font-weight:600;white-space:nowrap">{{ $t('customer.checkDuplicate') }}：</span>
        <input class="form-input" v-model="dedupName" :placeholder="$t('customer.dedupPlaceholder')" style="flex:1" @keyup.enter="handleCheckDedup" />
        <button class="btn btn-outline btn-sm" @click="handleCheckDedup" :disabled="!dedupName.trim() || deduping">{{ deduping ? '...' : $t('common.search') }}</button>
      </div>
      <div v-if="dedupResults.length" style="padding:0 var(--sp-5) var(--sp-4)">
        <div v-for="d in dedupResults" :key="d.id" class="dedup-row">
          <div>
            <strong>{{ d.name }}</strong>
            <span style="color:var(--text-secondary);margin-left:8px">{{ d.industry }} · {{ d.region }}</span>
          </div>
          <div style="display:flex;align-items:center;gap:8px">
            <span class="badge" :class="d.level === 'S' ? 'badge-danger' : d.level === 'A' ? 'badge-warning' : 'badge-info'">{{ d.level }}</span>
            <button class="btn btn-outline btn-sm" @click="openMergeModal(d)" v-perm="'customer:edit'">{{ $t('customer.merge') }}</button>
          </div>
        </div>
      </div>
      <div v-if="dedupSearched && !dedupResults.length" style="padding:0 var(--sp-5) var(--sp-4);color:var(--success)">✓ {{ $t('customer.ui.noDuplicates') }}</div>
    </div>

    <!-- Filters -->
    <div class="customer-filters">
      <div class="search-box">
        <span class="search-icon">⌕</span>
        <input class="form-input" v-model="search" :placeholder="$t('customer.searchPlaceholder')" />
      </div>
      <div class="filter-chip" :class="{ active: filter === 'all' }" @click="filter = 'all'">{{ $t('customer.all') }}</div>
      <div class="filter-chip" :class="{ active: filter === 'enterprise' }" @click="filter = 'enterprise'">{{ $t('customer.enterprise') }}</div>
      <div class="filter-chip" :class="{ active: filter === 'partner' }" @click="filter = 'partner'">{{ $t('customer.partner') }}</div>
      <div class="filter-chip" :class="{ active: filter === 'strategic' }" @click="filter = 'strategic'">{{ $t('customer.tier_strategic') }}</div>
      <div class="filter-chip" :class="{ active: filter === 'key' }" @click="filter = 'key'">{{ $t('customer.tier_key') }}</div>
    </div>

    <div v-if="loading" style="text-align:center;padding:40px;color:var(--text-tertiary)">{{ $t('common.loading') }}</div>

    <template v-else>
    <!-- Table -->
    <div class="table-wrap">
      <table class="table">
        <thead>
          <tr>
            <th>{{ $t('customer.name') }}</th>
            <th>{{ $t('customer.type') }}</th>
            <th>{{ $t('customer.tier') }}</th>
            <th>{{ $t('customer.industry') }}</th>
            <th>{{ $t('customer.region') }}</th>
            <th>{{ $t('customer.owner') }}</th>
            <th>{{ $t('customer.completeness') }}</th>
            <th>{{ $t('customer.tags') }}</th>
            <th>{{ $t('customer.source') }}</th>
            <th></th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="c in filteredCustomers" :key="c.id">
            <td>
              <router-link :to="`/customers/${c.id}`" class="table-link">{{ c.name }}</router-link>
            </td>
            <td><span class="tag" :class="typeTagClass(c.type)">{{ typeLabel(c.type) }}</span></td>
            <td><span class="tag" :class="tierTagClass(c.tier)">{{ tierLabel(c.tier) || c.level || '-' }}</span></td>
            <td>{{ c.industry || '-' }}</td>
            <td>{{ c.region || '-' }}</td>
            <td>{{ c.owner || '-' }}</td>
            <td>
              <div class="completeness-cell">
                <div class="progress-bar-mini">
                  <div class="progress-fill-mini" :style="{ width: (c.completeness || 0) + '%' }" :class="completenessColor(c.completeness)"></div>
                </div>
                <span style="font-size:11px;color:var(--text-secondary);margin-left:6px">{{ c.completeness || 0 }}%</span>
              </div>
            </td>
            <td>
              <div class="tags-cell" v-if="c.tags?.length">
                <span v-for="tag in c.tags.slice(0, 3)" :key="tag" class="mini-tag">{{ tag }}</span>
                <span v-if="c.tags.length > 3" class="mini-tag more">+{{ c.tags.length - 3 }}</span>
              </div>
              <span v-else style="color:var(--text-tertiary);font-size:12px">-</span>
            </td>
            <td><span v-if="c.source" class="source-text">{{ c.source }}</span><span v-else style="color:var(--text-tertiary)">-</span></td>
            <td>
              <button class="btn-ghost btn-sm" @click="openEdit(c)">✎</button>
              <button class="btn-ghost btn-sm" @click="handleDelete(c)">✕</button>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <div class="pagination">
      <span>{{ $t('common.showing', { count: filteredCustomers.length }) }}</span>
    </div>
    </template>

    <!-- Create/Edit Modal -->
    <Teleport to="body">
      <div v-if="showModal" class="modal-overlay" @click.self="showModal = false">
        <div class="modal" style="width:600px">
          <div class="modal-header">
            <h3>{{ editingId ? $t('common.edit') : $t('customer.create') }}</h3>
            <button class="btn-ghost btn-icon" @click="showModal = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="form-group">
              <label class="form-label">{{ $t('customer.name') }} *</label>
              <input class="form-input" v-model="form.name" :placeholder="$t('customer.name')" />
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">{{ $t('customer.type') }}</label>
                <select class="form-input" v-model="form.type">
                  <option value="enterprise">{{ $t('customer.ui.enterprise') }}</option>
                  <option value="partner">{{ $t('customer.partner') }}</option>
                  <option value="normal">{{ $t('customer.tier_normal') }}</option>
                </select>
              </div>
              <div class="form-group">
                <label class="form-label">{{ $t('customer.tier') }}</label>
                <select class="form-input" v-model="form.tier">
                  <option value="">{{ $t('customer.tier_none') }}</option>
                  <option value="strategic">{{ $t('customer.ui.strategicCustomer') }}</option>
                  <option value="key">{{ $t('customer.ui.keyCustomer') }}</option>
                  <option value="normal">{{ $t('customer.ui.normalCustomer') }}</option>
                  <option value="small">{{ $t('customer.ui.smallCustomer') }}</option>
                </select>
              </div>
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">{{ $t('customer.level') }}</label>
                <select class="form-input" v-model="form.level">
                  <option value="S">S</option>
                  <option value="A">A</option>
                  <option value="B">B</option>
                  <option value="C">C</option>
                </select>
              </div>
              <div class="form-group">
                <label class="form-label">{{ $t('customer.lifecycleStage') }}</label>
                <select class="form-input" v-model="form.lifecycleStage">
                  <option value="">{{ $t('customer.lifecycle_none') }}</option>
                  <option value="new">{{ $t('customer.lifecycle_new') }}</option>
                  <option value="growth">{{ $t('customer.lifecycle_growth') }}</option>
                  <option value="mature">{{ $t('customer.lifecycle_mature') }}</option>
                  <option value="decline">{{ $t('customer.lifecycle_decline') }}</option>
                  <option value="lost">{{ $t('customer.lc_lost') }}</option>
                </select>
              </div>
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">{{ $t('customer.industry') }}</label>
                <input class="form-input" v-model="form.industry" :placeholder="$t('customer.industry')" />
              </div>
              <div class="form-group">
                <label class="form-label">{{ $t('customer.industrySub') }}</label>
                <input class="form-input" v-model="form.industrySub" :placeholder="$t('customer.industrySub')" />
              </div>
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">{{ $t('customer.region') }}</label>
                <input class="form-input" v-model="form.region" :placeholder="$t('customer.region')" />
              </div>
              <div class="form-group">
                <label class="form-label">{{ $t('customer.source') }}</label>
                <input class="form-input" v-model="form.source" :placeholder="$t('customer.ui.sourceChannel')" />
              </div>
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">{{ $t('customer.website') }}</label>
                <input class="form-input" v-model="form.website" :placeholder="$t('customer.website')" />
              </div>
              <div class="form-group">
                <label class="form-label">{{ $t('customer.phone') }}</label>
                <input class="form-input" v-model="form.phone" :placeholder="$t('customer.phone')" />
              </div>
            </div>
            <div class="form-group">
              <label class="form-label">{{ $t('customer.tags') }}</label>
              <input class="form-input" v-model="tagsInput" :placeholder="$t('customer.tagsPlaceholder')" />
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showModal = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="handleSubmit" :disabled="!form.name || submitting">
              {{ submitting ? '...' : $t('common.save') }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>
    </template>

    <!-- 客户分群 Tab -->
    <template v-if="viewTab === 'segments'">
      <div class="seg-toolbar">
        <button class="btn btn-primary btn-sm" @click="openSegmentModal()">+ {{ $t('customer.ui.newSegment') }}</button>
      </div>
      <div v-if="segLoading" class="ctab-empty">{{ $t('common.loading') }}</div>
      <div v-else-if="!segments.length" class="ctab-empty">{{ $t('customer.ui.noSegments') }}</div>
      <div v-else class="seg-grid">
        <div v-for="s in segments" :key="s.id" class="seg-card">
          <div class="seg-card-head">
            <span class="seg-name">{{ s.name }}</span>
            <span class="seg-count">{{ $t('customer.ui.memberCount', { count: s.memberCount || 0 }) }}</span>
          </div>
          <div v-if="s.description" class="seg-desc">{{ s.description }}</div>
          <div v-if="s.rules?.length" class="seg-rules">{{ $t('customer.ui.rules') }}: {{ segRulesSummary(s.rules) }}</div>
          <div v-if="s.strategy" class="seg-strategy"><strong>{{ $t('customer.ui.strategy') }}: </strong>{{ s.strategy }}</div>
          <div class="seg-card-actions">
            <button class="btn-ghost btn-sm" @click="openSegmentMembers(s)">{{ $t('customer.ui.viewMembers') }}</button>
            <button class="btn-ghost btn-sm" @click="openSegmentModal(s)">✎</button>
            <button class="btn-ghost btn-sm" style="color:var(--danger)" @click="handleDeleteSegment(s)">✕</button>
          </div>
        </div>
      </div>
    </template>

    <!-- 流失预警 Tab -->
    <template v-if="viewTab === 'churn'">
      <div v-if="churnLoading" class="ctab-empty">{{ $t('common.loading') }}</div>
      <template v-else>
        <div class="table-wrap" v-if="churnAlerts.length">
          <table class="table">
            <thead>
              <tr><th>{{ $t('renewal.customer') }}</th><th>{{ $t('customer.owner') }}</th><th>{{ $t('customer.health_risk') }}</th><th>{{ $t('customer.ui.churnSignal') }}</th><th></th></tr>
            </thead>
            <tbody>
              <tr v-for="c in churnAlerts" :key="c.id">
                <td><router-link :to="`/customers/${c.id}`" class="table-link">{{ c.name }}</router-link></td>
                <td>{{ c.owner || '-' }}</td>
                <td><span :class="['churn-badge', 'churn-' + c.churnRisk]">{{ c.churnRisk === 'red' ? $t('customer.ui.highRisk') : $t('customer.health_warn') }}</span></td>
                <td>
                  <div class="churn-signals">
                    <span v-for="sig in (c.churnSignals || [])" :key="sig" class="churn-signal-chip">{{ churnSignalLabel(sig) }}</span>
                    <span v-if="!(c.churnSignals || []).length" style="color:var(--text-tertiary);font-size:12px">-</span>
                  </div>
                </td>
                <td style="text-align:right">
                  <button class="btn btn-outline btn-sm" @click="openRetainModal(c)">{{ $t('customer.ui.retainTask') }}</button>
                  <button class="btn btn-outline btn-sm" @click="openRetentionPlanModal(c)">{{ $t('customer.ui.retention') }}</button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <div v-else class="ctab-empty">{{ $t('customer.ui.noChurnAlerts') }}</div>

        <!-- 挽留计划管理（增量5 CS-01 #458） -->
        <div style="display:flex;justify-content:space-between;align-items:center;margin:20px 0 8px">
          <h3 style="font-size:15px;font-weight:600">{{ $t('customer.ui.retention') }}</h3>
          <button class="btn btn-outline btn-sm" @click="openRetentionPlanModal()">+ {{ $t('customer.ui.newRetention') }}</button>
        </div>
        <div class="table-wrap" v-if="retentionPlans.length">
          <table class="table">
            <thead><tr><th>{{ $t('customer.ui.plan') }}</th><th>{{ $t('renewal.customer') }}</th><th>{{ $t('customer.ui.triggerSignal') }}</th><th>{{ $t('common.status') }}</th><th>{{ $t('customer.ui.effectEvaluation') }}</th><th></th></tr></thead>
            <tbody>
              <tr v-for="p in retentionPlans" :key="p.id">
                <td>{{ p.planName }}</td>
                <td>{{ customerNameOf(p.customerId) }}</td>
                <td style="font-size:12px">{{ p.churnSignal ? churnSignalLabel(p.churnSignal) : '-' }}</td>
                <td><span class="badge" :class="retentionBadge(p.status)">{{ retentionStatusLabel(p.status) }}</span></td>
                <td style="max-width:180px;font-size:12px">{{ p.effect || '-' }}</td>
                <td style="text-align:right;white-space:nowrap">
                  <button v-if="p.status === 'open'" class="btn-ghost btn-sm" @click="advanceRetention(p, 'in_progress')">{{ $t('customer.ui.start') }}</button>
                  <button v-if="p.status === 'in_progress'" class="btn-ghost btn-sm" @click="advanceRetention(p, 'won_back')">{{ $t('customer.ui.retentionSuccess') }}</button>
                  <button class="btn-ghost btn-sm" @click="deleteRetention(p.id)">✕</button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
        <div v-else class="ctab-empty">{{ $t('customer.ui.noRetention') }}</div>
      </template>
    </template>

    <!-- 价值排名 Tab -->
    <template v-if="viewTab === 'ranking'">
      <div v-if="rankingLoading" class="ctab-empty">{{ $t('common.loading') }}</div>
      <template v-else>
        <div class="table-wrap" v-if="rankingList.length">
          <table class="table">
            <thead>
              <tr><th>{{ $t('customer.ui.rank') }}</th><th>{{ $t('renewal.customer') }}</th><th>{{ $t('customer.owner') }}</th><th>CLV</th><th>{{ $t('customer.ui.valueTier') }}</th></tr>
            </thead>
            <tbody>
              <tr v-for="(c, idx) in rankingList" :key="c.id">
                <td><span class="rank-num" :class="{ top: idx < 3 }">{{ idx + 1 }}</span></td>
                <td><router-link :to="`/customers/${c.id}`" class="table-link">{{ c.name }}</router-link></td>
                <td>{{ c.owner || '-' }}</td>
                <td>{{ fmtMoney(c.clvValue) }}</td>
                <td><span :class="['clv-level', 'clv-level-' + (c.clvLevel || 'low')]">{{ clvLevelLabel(c.clvLevel) }}</span></td>
              </tr>
            </tbody>
          </table>
        </div>
        <div v-else class="ctab-empty">{{ $t('common.noData') }}</div>
      </template>
    </template>

    <!-- 分群新建/编辑 Modal -->
    <Teleport to="body">
      <div v-if="showSegModal" class="modal-overlay" @click.self="showSegModal = false">
        <div class="modal" style="width:560px">
          <div class="modal-header">
            <h3>{{ editingSegId ? $t('customer.ui.editSegment') : $t('customer.ui.newSegment') }}</h3>
            <button class="btn-ghost btn-icon" @click="showSegModal = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="form-group">
              <label class="form-label form-required">{{ $t('common.name') }}</label>
              <input class="form-input" v-model="segForm.name" :placeholder="$t('customer.ui.segmentName')" />
            </div>
            <div class="form-group">
              <label class="form-label">{{ $t('customer.ui.description') }}</label>
              <input class="form-input" v-model="segForm.description" :placeholder="$t('customer.ui.segmentDescription')" />
            </div>
            <div class="form-group">
              <label class="form-label">{{ $t('customer.ui.rules') }}</label>
              <div v-for="(r, i) in segForm.rules" :key="i" class="seg-rule-row">
                <select class="form-input" v-model="r.field">
                  <option value="industry">{{ $t('customer.industry') }}</option>
                  <option value="tier">{{ $t('customer.ui.customerTier') }}</option>
                  <option value="level">{{ $t('customer.ui.customerLevel') }}</option>
                  <option value="lifecycle_stage">{{ $t('customer.lifecycle') }}</option>
                  <option value="health_score">{{ $t('customer.healthScore') }}</option>
                  <option value="completeness">{{ $t('customer.completeness') }}</option>
                  <option value="tags">{{ $t('customer.tags') }}</option>
                </select>
                <select class="form-input" v-model="r.op">
                  <option value="eq">{{ $t('customer.ui.equals') }}</option>
                  <option value="contains">{{ $t('customer.ui.contains') }}</option>
                  <option value="gte">≥</option>
                  <option value="lte">≤</option>
                </select>
                <input class="form-input" v-model="r.value" :placeholder="$t('customer.ui.value')" />
                <button class="btn-ghost btn-sm" style="color:var(--danger)" @click="segForm.rules.splice(i, 1)">✕</button>
              </div>
              <button class="btn btn-outline btn-sm" @click="segForm.rules.push({ field: 'industry', op: 'eq', value: '' })">+ {{ $t('customer.ui.addRule') }}</button>
            </div>
            <div class="form-group">
              <label class="form-label">{{ $t('customer.ui.strategy') }}</label>
              <textarea class="form-input" v-model="segForm.strategy" rows="3" :placeholder="$t('customer.ui.strategyPlaceholder')"></textarea>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showSegModal = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="handleSaveSegment" :disabled="!segForm.name || segSubmitting">
              {{ segSubmitting ? '...' : $t('common.save') }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 分群成员 Modal -->
    <Teleport to="body">
      <div v-if="showSegMembersModal" class="modal-overlay" @click.self="showSegMembersModal = false">
        <div class="modal" style="width:640px">
          <div class="modal-header">
            <h3>{{ $t('customer.ui.segmentMembers') }}{{ segMembersData?.segment?.name ? '：' + segMembersData.segment.name : '' }}</h3>
            <button class="btn-ghost btn-icon" @click="showSegMembersModal = false">✕</button>
          </div>
          <div class="modal-body">
            <div v-if="segMembersLoading" style="padding:24px;text-align:center;color:var(--text-tertiary)">{{ $t('common.loading') }}</div>
            <template v-else>
              <div class="table-wrap" v-if="(segMembersData?.members || []).length">
                <table class="table">
                  <thead>
                    <tr><th>{{ $t('common.name') }}</th><th>{{ $t('customer.owner') }}</th><th>{{ $t('customer.ui.tier') }}</th><th>{{ $t('customer.industry') }}</th></tr>
                  </thead>
                  <tbody>
                    <tr v-for="m in segMembersData.members" :key="m.id">
                      <td>{{ m.name }}</td>
                      <td>{{ m.owner || '-' }}</td>
                      <td>{{ tierLabel(m.tier) || m.level || '-' }}</td>
                      <td>{{ m.industry || '-' }}</td>
                    </tr>
                  </tbody>
                </table>
              </div>
              <div v-else style="padding:24px;text-align:center;color:var(--text-tertiary)">{{ $t('customer.ui.noMembers') }}</div>
            </template>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showSegMembersModal = false">{{ $t('customer.ui.close') }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 挽留任务 Modal -->
    <Teleport to="body">
      <div v-if="showRetainModal" class="modal-overlay" @click.self="showRetainModal = false">
        <div class="modal" style="width:480px">
          <div class="modal-header">
            <h3>{{ $t('customer.ui.createRetainTask') }}</h3>
            <button class="btn-ghost btn-icon" @click="showRetainModal = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="form-group">
              <label class="form-label form-required">{{ $t('customer.ui.title') }}</label>
              <input class="form-input" v-model="retainForm.title" :placeholder="$t('customer.ui.taskTitle')" />
            </div>
            <div class="form-group">
              <label class="form-label">{{ $t('customer.ui.taskDescription') }}</label>
              <textarea class="form-input" v-model="retainForm.description" rows="3" :placeholder="$t('customer.ui.retainPlanPlaceholder')"></textarea>
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label">{{ $t('customer.owner') }}</label>
                <select class="form-input" v-model="retainForm.assigneeId">
                  <option value="">{{ $t('customer.ui.selectOwner') }}</option>
                  <option v-for="u in userOptions" :key="u.id" :value="u.id">{{ u.name || u.username }}</option>
                </select>
              </div>
              <div class="form-group">
                <label class="form-label">{{ $t('customer.ui.dueDate') }}</label>
                <input class="form-input" type="date" v-model="retainForm.dueDate" />
              </div>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showRetainModal = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="handleCreateRetainTask" :disabled="!retainForm.title || retainSubmitting">
              {{ retainSubmitting ? '...' : $t('common.save') }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 挽留计划弹窗（增量5 CS-01 #458） -->
    <Teleport to="body">
      <div v-if="showRetentionModal" class="modal-overlay" @click.self="showRetentionModal = false">
        <div class="modal" style="width:520px">
          <div class="modal-header">
            <h3>{{ $t('customer.ui.newRetention') }}</h3>
            <button class="btn-ghost btn-icon" @click="showRetentionModal = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="form-group">
              <label class="form-label form-required">{{ $t('customer.ui.planName') }}</label>
              <input class="form-input" v-model="retentionForm.planName" :placeholder="$t('customer.ui.retentionNamePlaceholder')" />
            </div>
            <div class="form-row">
              <div class="form-group">
                <label class="form-label form-required">{{ $t('renewal.customer') }}</label>
                <select class="form-input" v-model="retentionForm.customerId">
                  <option value="" disabled>{{ $t('customer.ui.selectCustomer') }}</option>
                  <option v-for="c in customerOptions" :key="c.id" :value="c.id">{{ c.name }}</option>
                </select>
              </div>
              <div class="form-group">
                <label class="form-label">{{ $t('customer.ui.triggerSignal') }}</label>
                <select class="form-input" v-model="retentionForm.churnSignal">
                  <option value="">{{ $t('customer.ui.none') }}</option>
                  <option v-for="(label, key) in churnSignalLabels" :key="key" :value="key">{{ label }}</option>
                </select>
              </div>
            </div>
            <div class="form-group">
              <label class="form-label">{{ $t('customer.ui.measures') }}</label>
              <textarea class="form-input" v-model="retentionForm.measuresText" rows="3" :placeholder="$t('customer.ui.measuresPlaceholder')"></textarea>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showRetentionModal = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="handleCreateRetentionPlan" :disabled="!retentionForm.planName || !retentionForm.customerId">{{ $t('common.save') }}</button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 客户合并弹窗（#55） -->
    <Teleport to="body">
      <div v-if="showMergeModal" class="modal-overlay" @click.self="showMergeModal = false">
        <div class="modal" style="width:560px">
          <div class="modal-header">
            <h3>{{ $t('customer.ui.mergeCustomers') }}</h3>
            <button class="btn-ghost btn-icon" @click="showMergeModal = false">✕</button>
          </div>
          <div class="modal-body">
            <p style="font-size:13px;color:var(--text-secondary);margin-bottom:16px">
              {{ $t('customer.ui.mergeHint') }}
            </p>
            <div class="merge-compare">
              <div class="merge-option" :class="{ selected: mergeTargetId === mergeSource?.id }" @click="mergeTargetId = mergeSource?.id">
                <div class="merge-radio"><span v-if="mergeTargetId === mergeSource?.id">●</span><span v-else>○</span></div>
                <div>
                  <strong>{{ mergeSource?.name }}</strong>
                  <div style="font-size:12px;color:var(--text-secondary)">{{ mergeSource?.industry }} · {{ mergeSource?.region }} · {{ mergeSource?.level }}</div>
                  <div style="font-size:11px;color:var(--text-tertiary);margin-top:2px">ID: {{ mergeSource?.id?.slice(0, 16) }}...</div>
                </div>
                <span class="merge-badge" v-if="mergeTargetId === mergeSource?.id">{{ $t('customer.ui.primaryCustomer') }}</span>
              </div>
              <div style="text-align:center;color:var(--text-tertiary);font-size:20px;padding:4px 0">⇄</div>
              <div class="merge-option" :class="{ selected: mergeTargetId === mergeDup?.id }" @click="mergeTargetId = mergeDup?.id">
                <div class="merge-radio"><span v-if="mergeTargetId === mergeDup?.id">●</span><span v-else>○</span></div>
                <div>
                  <strong>{{ mergeDup?.name }}</strong>
                  <div style="font-size:12px;color:var(--text-secondary)">{{ mergeDup?.industry }} · {{ mergeDup?.region }} · {{ mergeDup?.level }}</div>
                  <div style="font-size:11px;color:var(--text-tertiary);margin-top:2px">ID: {{ mergeDup?.id?.slice(0, 16) }}...</div>
                </div>
                <span class="merge-badge" v-if="mergeTargetId === mergeDup?.id">{{ $t('customer.ui.primaryCustomer') }}</span>
              </div>
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showMergeModal = false">{{ $t('common.cancel') }}</button>
            <button class="btn btn-primary" @click="handleMerge" :disabled="!mergeTargetId || mergeSubmitting">
              {{ mergeSubmitting ? '...' : $t('customer.ui.confirmMerge') }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>

    <!-- 客户导入弹窗（#56） -->
    <Teleport to="body">
      <div v-if="showImportModal" class="modal-overlay" @click.self="showImportModal = false">
        <div class="modal" style="width:520px">
          <div class="modal-header">
            <h3>{{ $t('customer.ui.importCustomers') }}</h3>
            <button class="btn-ghost btn-icon" @click="showImportModal = false">✕</button>
          </div>
          <div class="modal-body">
            <div class="form-group">
              <label class="form-label">{{ $t('customer.ui.selectCsv') }}</label>
              <input type="file" accept=".csv" ref="importFileInput" @change="handleImportFileChange" class="form-input" style="padding:6px" />
            </div>
            <div v-if="importResult" style="margin-top:12px">
              <div style="padding:12px;border-radius:8px;background:var(--bg-muted,#f5f5f5)">
                <div style="font-weight:600;margin-bottom:6px">{{ $t('customer.ui.importResult') }}</div>
                <i18n-t keypath="customer.ui.importedCount" tag="div"><template #count><strong style="color:var(--success)">{{ importResult.imported }}</strong></template></i18n-t>
                <div v-if="importResult.errors?.length" style="margin-top:8px">
                  <div style="color:var(--danger);font-weight:500">{{ $t('customer.ui.importErrors') }}</div>
                  <div v-for="e in importResult.errors" :key="e.row" style="font-size:12px;color:var(--text-secondary)">
                    {{ $t('customer.ui.importRowError', { row: e.row, message: e.message }) }}
                  </div>
                </div>
              </div>
            </div>
            <div style="margin-top:12px;font-size:12px;color:var(--text-secondary);line-height:1.8">
              <strong>{{ $t('customer.ui.csvFormat') }}</strong>{{ $t('customer.ui.csvHeaderHint') }}<br>
              {{ $t('customer.ui.csvOptionalColumns') }}
            </div>
          </div>
          <div class="modal-footer">
            <button class="btn btn-outline" @click="showImportModal = false">{{ $t('customer.ui.close') }}</button>
            <button class="btn btn-primary" @click="handleImportCustomers" :disabled="!importFile || importSubmitting">
              {{ importSubmitting ? $t('customer.ui.importing') : $t('customer.ui.startImport') }}
            </button>
          </div>
        </div>
      </div>
    </Teleport>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, reactive } from 'vue'
import { useDataStore } from '@/stores/data'
import { useToast } from '@/composables/useToast'
import { api } from '@/stores/app'
import { useI18n } from 'vue-i18n'

const { t, locale } = useI18n()
const dataStore = useDataStore()
const toast = useToast()
const search = ref('')
const filter = ref('all')
const showModal = ref(false)
const editingId = ref(null)
const submitting = ref(false)
const loading = ref(true)
const tagsInput = ref('')
const form = reactive({
  name: '', type: 'enterprise', level: 'A', tier: '', lifecycleStage: '',
  industry: '', industrySub: '', region: '', source: '', website: '', phone: ''
})

// Dedup
const showDedup = ref(false)
const dedupName = ref('')
const deduping = ref(false)
const dedupSearched = ref(false)
const dedupResults = ref([])

onMounted(async () => {
  if (!dataStore.loaded) {
    try { await dataStore.ensure(['customers']) } catch (e) { toast.error(t('common.loadFailed')) }
  }
  loading.value = false
})

const filteredCustomers = computed(() => {
  let list = dataStore.customers
  if (filter.value === 'strategic') list = list.filter(c => c.tier === 'strategic')
  else if (filter.value === 'key') list = list.filter(c => c.tier === 'key')
  else if (filter.value !== 'all') list = list.filter(c => c.type === filter.value)
  if (search.value.trim()) {
    const q = search.value.toLowerCase()
    list = list.filter(c =>
      c.name.toLowerCase().includes(q) ||
      (c.industry || '').toLowerCase().includes(q) ||
      (c.owner || '').toLowerCase().includes(q) ||
      (c.source || '').toLowerCase().includes(q)
    )
  }
  return list
})

function typeLabel(type) {
  if (type === 'enterprise') return t('customer.ui.enterprise')
  if (type === 'partner') return t('customer.partner')
  return type || '-'
}

function typeTagClass(type) {
  if (type === 'enterprise') return 'tag-primary'
  if (type === 'partner') return 'tag-accent'
  return ''
}

function tierLabel(tier) {
  const map = { strategic: t('customer.tier_strategic'), key: t('customer.tier_key'), normal: t('customer.tier_normal'), small: t('customer.tier_small') }
  return tier ? map[tier] || tier : ''
}

function tierTagClass(tier) {
  if (tier === 'strategic') return 'tag-danger'
  if (tier === 'key') return 'tag-warning'
  if (tier === 'normal') return 'tag-info'
  if (tier === 'small') return ''
  return ''
}

function completenessColor(val) {
  if (!val) return ''
  if (val >= 80) return 'fill-green'
  if (val >= 50) return 'fill-yellow'
  return 'fill-red'
}

function resetForm() {
  form.name = ''; form.type = 'enterprise'; form.level = 'A'; form.tier = ''
  form.lifecycleStage = ''; form.industry = ''; form.industrySub = ''
  form.region = ''; form.source = ''; form.website = ''; form.phone = ''
  tagsInput.value = ''
}

function openCreate() {
  editingId.value = null
  resetForm()
  showModal.value = true
}

function openEdit(c) {
  editingId.value = c.id
  form.name = c.name; form.type = c.type; form.level = c.level
  form.tier = c.tier || ''; form.lifecycleStage = c.lifecycleStage || ''
  form.industry = c.industry || ''; form.industrySub = c.industrySub || ''
  form.region = c.region || ''; form.source = c.source || ''
  form.website = c.website || ''; form.phone = c.phone || ''
  tagsInput.value = (c.tags || []).join(', ')
  showModal.value = true
}

async function handleSubmit() {
  if (!form.name) return
  submitting.value = true
  try {
    const payload = { ...form }
    payload.tags = tagsInput.value ? tagsInput.value.split(',').map(tag => tag.trim()).filter(Boolean) : []
    if (editingId.value) {
      await dataStore.updateCustomer(editingId.value, payload)
      toast.success(t('customer.ui.updated'))
    } else {
      await dataStore.createCustomer(payload)
      toast.success(t('customer.ui.created'))
    }
    showModal.value = false
  } catch (e) {
    toast.error(e.response?.data?.message || t('customer.ui.operationFailed'))
  } finally {
    submitting.value = false
  }
}

async function handleDelete(c) {
  if (!confirm(t('customer.ui.deleteCustomer', { name: c.name }))) return
  try {
    await dataStore.deleteCustomer(c.id)
    toast.success(t('common.deleteSuccess'))
  } catch (e) {
    toast.error(t('common.deleteFailed'))
  }
}

async function handleCheckDedup() {
  if (!dedupName.value.trim()) return
  deduping.value = true
  dedupSearched.value = false
  try {
    const res = await dataStore.checkCustomerDuplicate(dedupName.value.trim())
    dedupResults.value = res?.customers || []
    dedupSearched.value = true
  } catch (e) {
    toast.error(t('customer.ui.dedupFailed'))
  } finally {
    deduping.value = false
  }
}

// ── 客户合并（#55）──
const showMergeModal = ref(false)
const mergeSource = ref(null)   // 查重结果中点击"合并"的那条
const mergeDup = ref(null)      // 查重结果中的另一条（用于对比）
const mergeTargetId = ref('')   // 用户选择保留的主客户 ID
const mergeSubmitting = ref(false)

function openMergeModal(d) {
  // d 是查重结果中点击合并的那条；取查重结果中另一条作为对比方
  mergeSource.value = d
  const other = dedupResults.value.find(x => x.id !== d.id)
  mergeDup.value = other || d
  // 默认保留当前点击的那条
  mergeTargetId.value = d.id
  showMergeModal.value = true
}

async function handleMerge() {
  if (!mergeTargetId.value) return
  mergeSubmitting.value = true
  try {
    // sourceId = 被合并方（非主客户），targetId = 主客户（保留方）
    const sourceId = mergeSource.value.id === mergeTargetId.value ? mergeDup.value.id : mergeSource.value.id
    const targetId = mergeTargetId.value
    await api.post('/customers/merge', { sourceId, targetId })
    toast.success(t('customer.ui.merged'))
    showMergeModal.value = false
    // 刷新查重结果和列表
    await handleCheckDedup()
    await dataStore.refresh(['customers'])
  } catch (e) {
    toast.error(e.response?.data?.message || t('customer.ui.mergeFailed'))
  } finally {
    mergeSubmitting.value = false
  }
}

// ── 客户导入导出（#56）──
const showImportModal = ref(false)
const importFile = ref(null)
const importFileInput = ref(null)
const importSubmitting = ref(false)
const importResult = ref(null)

function handleImportFileChange(e) {
  importFile.value = e.target.files?.[0] || null
  importResult.value = null
}

async function handleExportCustomers() {
  try {
    const params = {}
    if (search.value.trim()) params.search = search.value.trim()
    if (filter.value !== 'all') {
      if (['enterprise', 'partner', 'normal'].includes(filter.value)) params.type = filter.value
      else params.tier = filter.value
    }
    const res = await api.get('/customers/export', { params, responseType: 'blob' })
    const blob = new Blob([res.data], { type: 'text/csv;charset=utf-8' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `customers_${new Date().toISOString().slice(0, 10)}.csv`
    a.click()
    URL.revokeObjectURL(url)
    toast.success(t('customer.ui.exported'))
  } catch (e) {
    toast.error(t('customer.ui.exportFailed'))
  }
}

async function handleImportCustomers() {
  if (!importFile.value) return
  importSubmitting.value = true
  importResult.value = null
  try {
    const formData = new FormData()
    formData.append('file', importFile.value)
    const res = await api.post('/customers/import', formData)
    importResult.value = res.data?.data || res.data || {}
    toast.success(t('customer.ui.importedCount', { count: importResult.value.imported || 0 }))
    // 刷新列表
    await dataStore.refresh(['customers'])
  } catch (e) {
    toast.error(e.response?.data?.message || t('customer.ui.importFailed'))
  } finally {
    importSubmitting.value = false
  }
}

// ── 一级 Tab：客户列表 / 客户分群 / 流失预警 / 价值排名 ──
const viewTab = ref('list')
const userOptions = ref([])
async function ensureUsers() {
  if (userOptions.value.length) return
  try { userOptions.value = (await dataStore.fetchUsers()) || [] } catch { userOptions.value = [] }
}
function fmtMoney(v) {
  return '¥' + Math.round(Number(v) || 0).toLocaleString(locale.value)
}
function clvLevelLabel(level) {
  const map = { high: t('customer.ui.highValue'), mid: t('customer.ui.midValue'), low: t('customer.ui.lowValue') }
  return map[level] || t('customer.ui.lowValue')
}

// ── 客户分群（#82）──
const segments = ref([])
const segLoading = ref(false)
const showSegModal = ref(false)
const segSubmitting = ref(false)
const editingSegId = ref(null)
const segForm = reactive({ name: '', description: '', rules: [], strategy: '' })
const showSegMembersModal = ref(false)
const segMembersLoading = ref(false)
const segMembersData = ref(null)

const segFieldLabels = computed(() => ({
  industry: t('customer.industry'), tier: t('customer.ui.customerTier'), level: t('customer.ui.customerLevel'),
  lifecycle_stage: t('customer.lifecycle'), health_score: t('customer.healthScore'), completeness: t('customer.completeness'), tags: t('customer.tags')
}))
const segOpLabels = computed(() => ({ eq: t('customer.ui.equals'), contains: t('customer.ui.contains'), gte: '≥', lte: '≤' }))
function segRulesSummary(rules) {
  return (rules || [])
    .map(r => `${segFieldLabels.value[r.field] || r.field} ${segOpLabels.value[r.op] || r.op} ${r.value}`)
    .join(locale.value === 'zh-CN' ? '、' : ', ')
}

async function switchToSegments() {
  viewTab.value = 'segments'
  await loadSegments()
}
async function loadSegments() {
  segLoading.value = true
  try {
    segments.value = (await dataStore.fetchCustomerSegments()) || []
  } catch (e) {
    toast.error(t('customer.ui.segmentsLoadFailed'))
    segments.value = []
  } finally {
    segLoading.value = false
  }
}
function openSegmentModal(seg) {
  if (seg) {
    editingSegId.value = seg.id
    segForm.name = seg.name || ''
    segForm.description = seg.description || ''
    segForm.rules = (seg.rules || []).map(r => ({ field: r.field, op: r.op, value: r.value }))
    segForm.strategy = seg.strategy || ''
  } else {
    editingSegId.value = null
    segForm.name = ''; segForm.description = ''; segForm.strategy = ''
    segForm.rules = []
  }
  showSegModal.value = true
}
async function handleSaveSegment() {
  if (!segForm.name.trim()) return
  segSubmitting.value = true
  try {
    const payload = {
      name: segForm.name.trim(),
      description: segForm.description,
      rules: segForm.rules.filter(r => r.value !== '' && r.value != null),
      strategy: segForm.strategy
    }
    if (editingSegId.value) {
      await dataStore.updateCustomerSegment(editingSegId.value, payload)
      toast.success(t('customer.ui.updated'))
    } else {
      await dataStore.createCustomerSegment(payload)
      toast.success(t('customer.ui.created'))
    }
    showSegModal.value = false
    await loadSegments()
  } catch (e) {
    toast.error(e.response?.data?.message || t('customer.ui.operationFailed'))
  } finally {
    segSubmitting.value = false
  }
}
async function handleDeleteSegment(seg) {
  if (!confirm(t('customer.ui.deleteSegment', { name: seg.name }))) return
  try {
    await dataStore.deleteCustomerSegment(seg.id)
    toast.success(t('common.deleteSuccess'))
    await loadSegments()
  } catch (e) {
    toast.error(t('common.deleteFailed'))
  }
}
async function openSegmentMembers(seg) {
  showSegMembersModal.value = true
  segMembersLoading.value = true
  segMembersData.value = { segment: seg, members: [] }
  try {
    const res = await dataStore.fetchSegmentMembers(seg.id)
    segMembersData.value = res || { segment: seg, members: [] }
  } catch (e) {
    toast.error(t('customer.ui.membersLoadFailed'))
    segMembersData.value = { segment: seg, members: [] }
  } finally {
    segMembersLoading.value = false
  }
}

// ── 流失预警（#84）──
const churnAlerts = ref([])
const churnLoading = ref(false)
const showRetainModal = ref(false)
const retainSubmitting = ref(false)
const retainTarget = ref(null)
const retainForm = reactive({ title: '', description: '', assigneeId: '', dueDate: '' })

const churnSignalLabels = computed(() => ({
  no_followup_90d: t('customer.ui.noFollowUp90d'),
  low_health: t('customer.ui.lowHealth'),
  lifecycle_decline: t('customer.ui.lifecycleDecline'),
  lifecycle_lost: t('customer.lifecycle_lost'),
  low_nps: 'NPS≤6',
  open_tickets: t('customer.ui.openTickets')
}))
function churnSignalLabel(sig) { return churnSignalLabels.value[sig] || sig }

async function switchToChurn() {
  viewTab.value = 'churn'
  await loadChurn()
  await loadRetentionPlans()
  ensureUsers()
}
async function loadChurn() {
  churnLoading.value = true
  try {
    churnAlerts.value = (await dataStore.fetchCustomerChurnAlerts()) || []
  } catch (e) {
    toast.error(t('customer.ui.churnLoadFailed'))
    churnAlerts.value = []
  } finally {
    churnLoading.value = false
  }
}
function openRetainModal(c) {
  retainTarget.value = c
  retainForm.title = `客户挽留：${c.name}`
  retainForm.description = ''
  retainForm.assigneeId = c.ownerId || ''
  retainForm.dueDate = ''
  showRetainModal.value = true
  ensureUsers()
}
async function handleCreateRetainTask() {
  if (!retainForm.title.trim() || !retainTarget.value) return
  retainSubmitting.value = true
  try {
    const u = userOptions.value.find(x => x.id === retainForm.assigneeId)
    await dataStore.createActionTask({
      title: retainForm.title.trim(),
      description: retainForm.description,
      customerId: retainTarget.value.id,
      assigneeId: retainForm.assigneeId || undefined,
      assigneeName: u ? (u.name || u.username) : (retainTarget.value.owner || ''),
      dueDate: retainForm.dueDate,
      source: 'churn'
    })
    toast.success(t('customer.ui.retainTaskCreated'))
    showRetainModal.value = false
    await loadChurn()
  } catch (e) {
    toast.error(e.response?.data?.message || t('customer.ui.createFailed'))
  } finally {
    retainSubmitting.value = false
  }
}

// ── 挽留计划（增量5 CS-01 #458）──
const retentionPlans = ref([])
const showRetentionModal = ref(false)
const retentionForm = reactive({ planName: '', customerId: '', churnSignal: '', measuresText: '' })
const customerOptions = computed(() => dataStore.customers || [])

function customerNameOf(id) {
  const c = (dataStore.customers || []).find(x => x.id === id)
  return c ? c.name : (id || '-').slice(0, 8)
}
function retentionStatusLabel(s) { return { open: t('customer.ui.pendingStart'), in_progress: t('customer.ui.ongoing'), won_back: t('customer.ui.retentionSuccess'), cancelled: t('customer.ui.cancelled') }[s] || s }
function retentionBadge(s) { return { open: 'badge-warning', in_progress: 'badge-info', won_back: 'badge-success', cancelled: 'badge-default' }[s] || 'badge-default' }
async function loadRetentionPlans() {
  try {
    const res = await api.get('/retention-plans')
    retentionPlans.value = res.data?.data || []
  } catch (e) { retentionPlans.value = [] }
}
function openRetentionPlanModal(c) {
  retentionForm.planName = c ? `客户挽留：${c.name}` : ''
  retentionForm.customerId = c ? c.id : ''
  retentionForm.churnSignal = (c?.churnSignals || [])[0] || ''
  retentionForm.measuresText = ''
  showRetentionModal.value = true
}
async function handleCreateRetentionPlan() {
  const measures = retentionForm.measuresText.split('\n').map(s => s.trim()).filter(Boolean)
    .map(m => ({ measure: m, done: false }))
  try {
    await api.post('/retention-plans', {
      planName: retentionForm.planName,
      customerId: retentionForm.customerId,
      churnSignal: retentionForm.churnSignal,
      measures,
      status: 'open',
    })
    toast.success(t('customer.ui.retentionCreated'))
    showRetentionModal.value = false
    await loadRetentionPlans()
  } catch (e) { toast.error(e.response?.data?.message || t('customer.ui.createFailed')) }
}
async function advanceRetention(p, status) {
  await api.put(`/retention-plans/${p.id}`, { status })
  await loadRetentionPlans()
}
async function deleteRetention(id) {
  if (!confirm(t('customer.ui.deleteRetention'))) return
  await api.delete(`/retention-plans/${id}`)
  await loadRetentionPlans()
}

// ── 价值排名（#80）──
const rankingList = ref([])
const rankingLoading = ref(false)
async function switchToRanking() {
  viewTab.value = 'ranking'
  rankingLoading.value = true
  try {
    rankingList.value = (await dataStore.fetchCustomerValueRanking(20)) || []
  } catch (e) {
    toast.error(t('customer.ui.rankingLoadFailed'))
    rankingList.value = []
  } finally {
    rankingLoading.value = false
  }
}
</script>

<style scoped>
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

/* Completeness bar */
.completeness-cell { display: flex; align-items: center; }
.progress-bar-mini {
  width: 60px; height: 6px; background: var(--bg-muted, #eee);
  border-radius: 3px; overflow: hidden;
}
.progress-fill-mini {
  height: 100%; border-radius: 3px; background: #6366f1;
  transition: width .3s ease;
}
.progress-fill-mini.fill-green { background: #22c55e; }
.progress-fill-mini.fill-yellow { background: #eab308; }
.progress-fill-mini.fill-red { background: #ef4444; }

/* Tags */
.tags-cell { display: flex; gap: 4px; flex-wrap: wrap; }
.mini-tag {
  font-size: 10px; padding: 2px 6px; border-radius: 4px;
  background: var(--bg-muted, #f0f0f0); color: var(--text-secondary);
  white-space: nowrap;
}
.mini-tag.more { background: var(--primary-light); color: var(--primary); }

.source-text { font-size: 12px; color: var(--text-secondary); }

/* Dedup */
.dedup-panel { border: 1px solid var(--border, #e5e7eb); }
.dedup-row {
  display: flex; justify-content: space-between; align-items: center;
  padding: 10px 0; border-bottom: 1px solid var(--border-light, #f0f0f0);
}
.dedup-row:last-child { border-bottom: none; }

/* ── 一级 Tab ── */
.ctabs {
  display: flex; gap: 4px; margin-bottom: var(--sp-4);
  border-bottom: 1px solid var(--border-light, #f0f0f0);
}
.ctab-item {
  padding: 8px 16px; font-size: 14px; font-weight: 500;
  color: var(--text-secondary); background: none; border: none;
  border-bottom: 2px solid transparent; cursor: pointer;
}
.ctab-item:hover { color: var(--primary); }
.ctab-item.active {
  color: var(--primary); border-bottom-color: var(--primary); font-weight: 600;
}
.ctab-empty {
  padding: 40px; text-align: center; color: var(--text-tertiary);
}
.form-required::after { content: ' *'; color: var(--danger); }
textarea.form-input { resize: vertical; min-height: 60px; }

/* ── 客户分群 ── */
.seg-toolbar {
  display: flex; justify-content: flex-end; margin-bottom: var(--sp-3);
}
.seg-grid {
  display: grid; grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 12px;
}
.seg-card {
  border: 1px solid var(--border-light, #f0f0f0); border-radius: 10px;
  padding: 14px; background: var(--bg-card, #fff);
}
.seg-card-head {
  display: flex; justify-content: space-between; align-items: center;
  margin-bottom: 6px;
}
.seg-name { font-weight: 600; font-size: 14px; }
.seg-count {
  font-size: 11px; padding: 2px 8px; border-radius: 10px;
  background: var(--bg-muted, #f0f0f0); color: var(--text-secondary);
  white-space: nowrap;
}
.seg-desc {
  font-size: 12px; color: var(--text-secondary); margin-bottom: 6px;
}
.seg-rules {
  font-size: 12px; color: var(--text-secondary); margin-bottom: 6px;
  line-height: 1.6;
}
.seg-strategy {
  font-size: 12px; color: var(--text-primary); margin-bottom: 6px;
  line-height: 1.6;
}
.seg-card-actions {
  display: flex; gap: 4px; margin-top: 8px;
  border-top: 1px dashed var(--border-light, #f0f0f0); padding-top: 8px;
}
.seg-rule-row {
  display: flex; gap: 6px; align-items: center; margin-bottom: 6px;
}
.seg-rule-row .form-input { flex: 1; font-size: 13px; }

/* ── 流失预警 ── */
.churn-badge {
  font-size: 11px; padding: 2px 8px; border-radius: 4px; white-space: nowrap;
}
.churn-red { background: #fee2e2; color: #991b1b; }
.churn-yellow { background: #fef3c7; color: #92400e; }
.churn-signals { display: flex; gap: 4px; flex-wrap: wrap; }
.churn-signal-chip {
  font-size: 10px; padding: 2px 6px; border-radius: 4px;
  background: var(--bg-muted, #f0f0f0); color: var(--text-secondary);
  white-space: nowrap;
}

/* ── 价值排名 ── */
.rank-num {
  display: inline-flex; align-items: center; justify-content: center;
  width: 22px; height: 22px; border-radius: 50%; font-size: 12px;
  background: var(--bg-muted, #f0f0f0); color: var(--text-secondary);
}
.rank-num.top { background: #fef3c7; color: #92400e; font-weight: 700; }
.clv-level { font-size: 11px; padding: 2px 9px; border-radius: 10px; font-weight: 500; }
.clv-level-high { background: #d1fae5; color: #065f46; }
.clv-level-mid { background: #dbeafe; color: #1e40af; }
.clv-level-low { background: #e5e7eb; color: #374151; }

/* ── 客户合并弹窗 ── */
.merge-compare {
  display: flex; align-items: center; gap: 12px;
}
.merge-option {
  flex: 1; display: flex; align-items: flex-start; gap: 10px;
  padding: 14px; border: 1px solid var(--border, #e5e7eb); border-radius: 10px;
  cursor: pointer; transition: all .2s;
}
.merge-option:hover { border-color: var(--primary); background: var(--primary-light, #f0f0ff); }
.merge-option.selected { border-color: var(--primary); background: var(--primary-light, #eef2ff); }
.merge-radio { font-size: 16px; color: var(--primary); line-height: 1; margin-top: 2px; }
.merge-badge {
  font-size: 10px; padding: 2px 8px; border-radius: 10px;
  background: var(--primary); color: #fff; white-space: nowrap;
  margin-left: auto; align-self: center;
}
</style>
